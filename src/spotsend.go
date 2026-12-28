// SPDX-License-Identifier: GPL-3.0-only
// Wysłanie własnego spotu do klastra (3.6, prośba Tomka 28.12): przycisk „Spot” przy logu, zawsze po potwierdzeniu w oknie, tylko z komputera
// przy radiu. Idzie połączeniem Telnet, które program i tak ma (cluster.go), poleceniem „DX <kHz> <znak> <komentarz>”.
// Węzeł nie potwierdza spotu osobno: gdy odpisze zwykłym tekstem (np. „nie jesteś zarejestrowany”), pokazujemy to użytkownikowi.
// Test: spotsend_test.go; okno: web/spotsend.js.
package main

import (
	"errors"
	"fmt"
	"net"
	"strings"
	"sync"
	"time"
)

const (
	spotEvery  = 5 * time.Second // najkrótsza przerwa między spotami
	spotRepeat = 5 * time.Minute // ten sam znak na tym samym paśmie
	spotReplyT = 6 * time.Second // tak długo odpowiedź węzła dotyczy naszego spotu
)

var spotTx struct {
	mu    sync.Mutex
	conn  net.Conn // zalogowane połączenie z węzłem (nil = brak)
	last  time.Time
	sent  map[string]time.Time
	reply func(string) // odpowiedź węzła do okna
}

// spotConn: cluster.go podaje połączenie po zalogowaniu i nil po rozłączeniu.
func spotConn(c net.Conn) { spotTx.mu.Lock(); spotTx.conn = c; spotTx.mu.Unlock() }

// spotLine: polecenie dla węzła. Komentarz tylko ASCII bez znaków sterujących (nie da się dopisać drugiego polecenia).
func spotLine(call string, hz uint32, comment string) (string, error) {
	c := okCall(call)
	if c == "" {
		return "", errors.New("wpisz poprawny znak stacji")
	}
	if BandOf(float64(hz)/1000) == "" {
		return "", errors.New("częstotliwość poza pasmami amatorskimi")
	}
	cm := strings.Join(strings.Fields(strings.Map(func(r rune) rune {
		if r < ' ' || r > '~' {
			return ' '
		}
		return r
	}, plASCII.Replace(comment))), " ")
	if len(cm) > 30 {
		cm = strings.TrimSpace(cm[:30])
	}
	return strings.TrimSpace(fmt.Sprintf("DX %.1f %s %s", float64(hz)/1000, c, cm)), nil
}

var plASCII = strings.NewReplacer("ą", "a", "ć", "c", "ę", "e", "ł", "l", "ń", "n", "ó", "o", "ś", "s", "ź", "z", "ż", "z",
	"Ą", "A", "Ć", "C", "Ę", "E", "Ł", "L", "Ń", "N", "Ó", "O", "Ś", "S", "Ź", "Z", "Ż", "Z")

func spotSend(call string, hz uint32, comment string, now time.Time, reply func(string)) error {
	line, err := spotLine(call, hz, comment)
	if err != nil {
		return err
	}
	cf := getConfig()
	if okCall(cf.Cluster.Call) == "" {
		return errors.New("wpisz swój znak w ustawieniach klastra")
	}
	if strings.Contains(strings.ToLower(cf.Cluster.Node), "reversebeacon") {
		return errors.New("Reverse Beacon Network nie przyjmuje spotów – wybierz inny węzeł")
	}
	s := &spotTx
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.conn == nil {
		return errors.New("brak połączenia z węzłem – włącz źródło Telnet w zakładce DX")
	}
	key := okCall(call) + "|" + BandOf(float64(hz)/1000)
	if now.Sub(s.sent[key]) < spotRepeat {
		return errors.New("ten znak na tym paśmie był wysłany przed chwilą")
	}
	if now.Sub(s.last) < spotEvery {
		return errors.New("poczekaj kilka sekund przed następnym spotem")
	}
	s.conn.SetWriteDeadline(now.Add(5 * time.Second))
	if _, err := s.conn.Write([]byte(line + "\r\n")); err != nil {
		return err
	}
	if s.sent == nil {
		s.sent = map[string]time.Time{}
	}
	s.last, s.sent[key], s.reply = now, now, reply
	diagf("klaster: wysłany spot %s", line)
	return nil
}

// spotNodeLine: zwykła linia od węzła tuż po naszym spocie. Pomija ogłoszenia (To…, WWV, WCY) i znak zachęty węzła.
func spotNodeLine(line string, now time.Time) {
	t := cleanStr(strings.TrimSpace(line), 160)
	low := strings.ToLower(t)
	if t == "" || strings.HasSuffix(t, ">") || strings.HasPrefix(low, "to ") || strings.HasPrefix(low, "wwv") || strings.HasPrefix(low, "wcy") || strings.HasPrefix(low, "dx ") {
		return
	}
	spotTx.mu.Lock()
	f := spotTx.reply
	if now.Sub(spotTx.last) > spotReplyT {
		f = nil
	}
	spotTx.reply = nil
	spotTx.mu.Unlock()
	if f != nil {
		f(t)
	}
}
