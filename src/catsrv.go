// SPDX-License-Identifier: GPL-3.0-only
//
// 3.2.0: serwer CAT – sTRXdr udaje rigctld (Hamlib NET rigctl, TCP, domyślnie 127.0.0.1:4532).
// JTDX, WSJT-X, Log4OM i inne programy wybierają radio „Hamlib NET rigctl” i sterują radiem PRZEZ sTRXdr,
// a sTRXdr dalej trzyma port COM, widmo i wodospad.
// Polecenia: catsrvcmd.go. Zasady (obietnica dla użytkowników 19.12.2026):
//   - wielu klientów naraz; odczyty z pamięci stanu (bez dodatkowego ruchu CAT – widmo bez przerw),
//   - częstotliwość, emisja, split (Fake It i Rig: ST / VFO B),
//   - PTT wyłącznie przez kontroler PTT (ptt.go: nadawanie włączone w Ustawieniach, limit czasu, watchdog),
//   - żadnych innych ustawień radia (szerokość filtra z polecenia M pomijamy, poziomy/funkcje – „nieobsługiwane”),
//   - nic nie wysyłamy do radia, gdy wartość już jest taka sama.
//
// Tylko 127.0.0.1 – z sieci nikt nie wejdzie.
package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"strings"
	"sync"
	"time"
)

const (
	catSrvOwner       = "catsrv" // właściciel PTT w kontrolerze PTT
	catSrvDefaultPort = 4532     // domyślny port rigctld (JTDX/WSJT-X: „localhost:4532”)
)

// catSrvMaxKey: twarde TX0, gdyby klient zawiesił się z PTT (dłużej niż najdłuższa sensowna sesja TX).
var catSrvMaxKey = 3 * time.Minute

// CatSrvConf: ustawienia serwera CAT (Config.CatSrv).
type CatSrvConf struct {
	On   bool `json:"on"`
	Port int  `json:"port,omitempty"` // 0 = 4532
}

func (c CatSrvConf) port() int { return c.portOr(catSrvDefaultPort) }

func (c CatSrvConf) portOr(def int) int {
	if c.Port <= 0 || c.Port > 65535 {
		return def
	}
	return c.Port
}

// CatSrvState: stan serwera dla okna (Status.CatSrv, Status.HRD).
type CatSrvState struct {
	On      bool   `json:"on"`
	Port    int    `json:"port"`
	Clients int    `json:"clients"`
	Err     string `json:"err,omitempty"`
}

type catServer struct {
	ln      net.Listener
	talk    func(s *catServer, c net.Conn, id int) // rozmowa z jednym klientem
	stop    chan struct{}
	wg      sync.WaitGroup
	mu      sync.Mutex
	clients int
	keyer   int // numer połączenia, które trzyma PTT (0 = nikt)
	since   time.Time
	nextID  int
}

// srvSlot: jeden serwer dla innych programów, włączany w Ustawieniach (rigctld w tym pliku, HRD w hrdsrv.go).
type srvSlot struct {
	sync.Mutex
	name string // do dziennika
	def  int    // domyślny port
	talk func(s *catServer, c net.Conn, id int)
	s    *catServer
	port int
	err  string
}

var catSrv = srvSlot{name: "serwer CAT", def: catSrvDefaultPort, talk: talkRigctl}

// apply: włącz/wyłącz serwer zgodnie z ustawieniami (start programu i zmiana w Ustawieniach).
func (v *srvSlot) apply(c CatSrvConf) {
	v.Lock()
	defer v.Unlock()
	port := c.portOr(v.def)
	if v.s != nil && (!c.On || v.port != port) {
		v.s.close()
		v.s = nil
	}
	v.err = ""
	if !c.On || v.s != nil {
		return
	}
	s, err := startSrv(fmt.Sprintf("127.0.0.1:%d", port), v.talk)
	if err != nil {
		v.err = err.Error()
		log.Printf("%s: nie mogę otworzyć portu %d: %v", v.name, port, err)
		return
	}
	v.s, v.port = s, port
	log.Printf("%s: nasłuch 127.0.0.1:%d", v.name, port)
}

// state: nil, gdy serwer wyłączony w Ustawieniach.
func (v *srvSlot) state(conf CatSrvConf) *CatSrvState {
	if !conf.On {
		return nil
	}
	v.Lock()
	defer v.Unlock()
	st := &CatSrvState{On: v.s != nil, Port: conf.portOr(v.def), Err: v.err}
	if s := v.s; s != nil {
		s.mu.Lock()
		st.Clients = s.clients
		s.mu.Unlock()
	}
	return st
}

// catSrvIsSelf: czy adres to nasz własny serwer CAT (Hamlib „zewnętrzny rigctld” nie może łączyć się sam ze sobą).
func catSrvIsSelf(host string, port int) bool {
	catSrv.Lock()
	on, p := catSrv.s != nil, catSrv.port
	catSrv.Unlock()
	if !on || port != p {
		return false
	}
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && (ip.IsLoopback() || ip.IsUnspecified())
}

func startCatServer(addr string) (*catServer, error) { return startSrv(addr, talkRigctl) }

func startSrv(addr string, talk func(*catServer, net.Conn, int)) (*catServer, error) {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, err
	}
	s := &catServer{ln: ln, talk: talk, stop: make(chan struct{})}
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			s.mu.Lock()
			s.nextID++
			id := s.nextID
			s.clients++
			s.mu.Unlock()
			s.wg.Add(1)
			go func() { defer s.wg.Done(); s.serve(c, id) }()
		}
	}()
	return s, nil
}

func (s *catServer) port() int { return s.ln.Addr().(*net.TCPAddr).Port }

// close: koniec serwera – rozłącza klientów, PTT zawsze puszczone.
func (s *catServer) close() {
	select {
	case <-s.stop:
	default:
		close(s.stop)
	}
	s.ln.Close()
	s.release(0, "serwer CAT wyłączony")
	s.wg.Wait()
}

func (s *catServer) serve(c net.Conn, id int) {
	defer func() {
		s.release(id, "serwer CAT: klient rozłączony") // zerwane połączenie = puść PTT
		s.mu.Lock()
		s.clients--
		s.mu.Unlock()
		c.Close()
	}()
	done := make(chan struct{})
	defer close(done)
	go func() {
		select {
		case <-s.stop:
			c.Close()
		case <-done:
		}
	}()
	s.talk(s, c, id)
}

// talkRigctl: polecenia rigctld, po jednym w linii (catsrvcmd.go).
func talkRigctl(s *catServer, c net.Conn, id int) {
	sc := bufio.NewScanner(c)
	for first := true; sc.Scan(); first = false {
		if first && fromBrowser(sc.Text()) {
			log.Printf("serwer CAT: odrzucone połączenie z przeglądarki (strona WWW)")
			return
		}
		resp, quit := s.exec(sc.Text(), id)
		if quit {
			return
		}
		if _, err := io.WriteString(c, resp+"\n"); err != nil {
			return
		}
	}
}

// fromBrowser: pierwsza linia od przeglądarki – „GET / HTTP/1.1” albo dane binarne (https, WebRTC). Strona WWW otwarta na tym
// komputerze mogłaby tak przysłać polecenia dla radia, także PTT. Okno sTRXdr i telefon używają innego portu.
func fromBrowser(line string) bool {
	return strings.Contains(line, " HTTP/") || line != "" && line[0] < ' ' && line[0] != '\t' && line[0] != '\r'
}

func (s *catServer) keyed(id int) bool {
	s.mu.Lock()
	k := s.keyer
	s.mu.Unlock()
	st := ptt.State()
	return k != 0 && (id == 0 || k == id) && st.On && st.Owner == catSrvOwner
}

// setPTT: kluczowanie przez kontroler PTT sTRXdr. Serwer sam podtrzymuje „beat”, dopóki klient trzyma PTT.
// Drugi klient nie przejmie nadawania, dopóki pierwszy nie puści.
func (s *catServer) setPTT(id int, on bool) error {
	if !on {
		s.release(id, "serwer CAT: PTT puszczone")
		return nil
	}
	select {
	case <-s.stop:
		return errors.New("serwer CAT wyłączony")
	default:
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if p := ptt.State(); s.keyer != 0 && !(p.On && p.Owner == catSrvOwner) {
		s.keyer = 0 // PTT wyłączył ktoś inny (watchdog, SWR, operator) – zaczynamy od nowa
	}
	if s.keyer != 0 && s.keyer != id {
		return errTXBusyPTT
	}
	if err := ptt.Press(catSrvOwner, "keyer"); err != nil {
		return err
	}
	if s.keyer == id {
		return nil
	}
	s.keyer, s.since = id, time.Now()
	go s.hold(id, s.since)
	return nil
}

// release: puść PTT, jeśli trzyma je to połączenie (id 0 = każde).
func (s *catServer) release(id int, why string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.keyer == 0 || (id != 0 && s.keyer != id) {
		return
	}
	s.keyer = 0
	ptt.Release(catSrvOwner, why)
}

// hold: beat co 150 ms jednej sesji TX; koniec przy T 0, rozłączeniu, wyłączeniu serwera albo po catSrvMaxKey.
func (s *catServer) hold(id int, since time.Time) {
	t := time.NewTicker(150 * time.Millisecond)
	defer t.Stop()
	for {
		select {
		case <-s.stop:
			return
		case <-t.C:
		}
		s.mu.Lock()
		same := s.keyer == id && s.since.Equal(since)
		s.mu.Unlock()
		if !same {
			return
		}
		if time.Since(since) > catSrvMaxKey {
			log.Printf("serwer CAT: PTT dłużej niż %v – wyłączam nadawanie", catSrvMaxKey)
			s.release(id, "serwer CAT: limit kluczowania")
			return
		}
		ptt.Beat(catSrvOwner)
	}
}
