// SPDX-License-Identifier: GPL-3.0-only
//
// Port dla Ham Radio Deluxe Logbook (TCP 127.0.0.1:7809, domyślnie wyłączony; prośba Scotta Zimmermana 1.01.2027).
// HRD Logbook nie łączy się z radiem sam, tylko pyta program HRD Rig Control; sTRXdr odpowiada zamiast niego.
// Tylko częstotliwość i emisja (odczyt i ustawienie, klik w spot). Żadnego nadawania ani przycisków radia.
//
// Opis wiadomości: program Yaesu Web Control (mm5agm, GPL-3.0), sprawdzony tam z prawdziwym HRD Logbook v6.
// Wiadomość: długość całości, 0x1234ABCD, 0xABCD1234, 0 (po 4 bajty, little endian), potem tekst UTF-16LE z zerem na końcu.
// Dawnego formatu tekstowego HRD v4 nie ma celowo: bez znaczników w nagłówku rozmawiałaby z nami też strona WWW.
package main

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"net"
	"strings"
	"sync/atomic"
	"time"
	"unicode/utf16"
)

const (
	hrdPort   = 7809 // port HRD Rig Control
	hrdMagic1 = 0x1234ABCD
	hrdMagic2 = 0xABCD1234
	hrdMaxMsg = 64 << 10
)

var hrdSrv = srvSlot{name: "HRD Logbook", def: hrdPort, talk: talkHRD}

// hrdModes: kod emisji sTRXdr → nazwa w HRD, dalej inne nazwy, które przyjmujemy.
var hrdModes = []struct {
	code  string
	names []string
}{
	{"1", []string{"LSB"}}, {"2", []string{"USB"}},
	{"3", []string{"CW", "CW-U", "CWU", "CW-USB"}}, {"7", []string{"CW-L", "CW-R", "CWR", "CWL", "CW-LSB"}},
	{"5", []string{"AM"}}, {"D", []string{"AM-N", "AMN"}}, {"4", []string{"FM"}}, {"B", []string{"FM-N", "FMN", "NFM"}},
	{"6", []string{"RTTY-LSB", "RTTY", "RTTY-L", "FSK"}}, {"9", []string{"RTTY-USB", "RTTY-U", "RTTY-R", "FSK-R"}},
	{"8", []string{"DATA-L", "DATA-LSB", "PKT-L", "PKTLSB", "LSB-D", "DIGL"}},
	{"C", []string{"DATA-U", "DATA-USB", "DATA", "PKT-U", "PKTUSB", "USB-D", "DIGU"}},
	{"A", []string{"DATA-FM", "PKT-FM", "PKTFM", "FM-D"}}, {"F", []string{"DATA-FM-N"}}, {"E", []string{"PSK"}},
}

// hrdModeName: nazwa emisji dla HRD; nieznana (brak radia) = USB, bo HRD musi coś dostać.
func hrdModeName(code string) string {
	for _, m := range hrdModes {
		if m.code == code {
			return m.names[0]
		}
	}
	return "USB"
}

// hrdModeCode: nazwa z HRD → kod emisji sTRXdr ("" = nieznana).
func hrdModeCode(name string) string {
	name = strings.ToUpper(strings.TrimSpace(strings.ReplaceAll(name, "~", " ")))
	for _, m := range hrdModes {
		for _, n := range m.names {
			if n == name {
				return m.code
			}
		}
	}
	return ""
}

func hrdModeList() string {
	l := make([]string, len(hrdModes))
	for i, m := range hrdModes {
		l[i] = m.names[0]
	}
	return strings.Join(l, ",")
}

// hrdEncode: odpowiedź w formacie HRD v5/v6.
func hrdEncode(text string) []byte {
	u := append(utf16.Encode([]rune(text)), 0)
	b := make([]byte, 16, 16+2*len(u))
	binary.LittleEndian.PutUint32(b, uint32(16+2*len(u)))
	binary.LittleEndian.PutUint32(b[4:], hrdMagic1)
	binary.LittleEndian.PutUint32(b[8:], hrdMagic2)
	for _, c := range u {
		b = binary.LittleEndian.AppendUint16(b, c)
	}
	return b
}

// hrdRead: jedna wiadomość od HRD; coś innego niż HRD = błąd (rozłączamy).
func hrdRead(r io.Reader) (string, error) {
	var h [16]byte
	if _, err := io.ReadFull(r, h[:]); err != nil {
		return "", err
	}
	size := binary.LittleEndian.Uint32(h[:])
	if binary.LittleEndian.Uint32(h[4:]) != hrdMagic1 || binary.LittleEndian.Uint32(h[8:]) != hrdMagic2 || size < 16 || size > hrdMaxMsg {
		return "", errors.New("to nie jest wiadomość HRD v5/v6")
	}
	b := make([]byte, size-16)
	if _, err := io.ReadFull(r, b); err != nil {
		return "", err
	}
	u := make([]uint16, len(b)/2)
	for i := range u {
		u[i] = binary.LittleEndian.Uint16(b[2*i:])
	}
	return strings.TrimRight(string(utf16.Decode(u)), "\x00"), nil
}

// hrdConnect: połączenie z radiem, gdy zgłasza się HRD Logbook (w testach podmieniane).
var (
	hrdConnect = func() (string, error) { return catConnectSaved("HRD Logbook") }
	hrdJoining atomic.Bool
	hrdJoinMax = 2 * time.Second // tyle HRD czeka na pierwszą odpowiedź; łączenie trwa dalej w tle
)

// hrdJoin: bez radia HRD dostaje częstotliwość 0 i wygląda na niepołączony (zgłoszenie Scotta 2.01.2027), więc radio
// łączymy sami, raz na zgłoszenie HRD. Nie, gdy użytkownik kliknął „Rozłącz” albo radio łączy już co innego.
func hrdJoin() {
	cf := getConfig()
	if cat.isOpen() || curRig() != nil || catManualOff.Load() || catProbing.Load() || cf.CAT.AutoConnect || cf.Remote.Mode == "client" || !hrdJoining.CompareAndSwap(false, true) {
		return
	}
	done := make(chan struct{})
	go func() {
		defer hrdJoining.Store(false)
		defer close(done)
		log.Printf("HRD Logbook: radio niepołączone – łączę")
		if p, err := hrdConnect(); err != nil {
			log.Printf("HRD Logbook: radio (%s) nie połączyło się: %v", p, err)
			return
		}
		for end := time.Now().Add(hrdJoinMax); rigState().FA == 0 && time.Now().Before(end); { // pierwsza częstotliwość z radia
			time.Sleep(20 * time.Millisecond)
		}
	}()
	select {
	case <-done:
	case <-time.After(hrdJoinMax):
	}
}

// talkHRD: rozmowa z jednym programem. Nieznane pytania zapisujemy w dzienniku po razie (co jeszcze HRD chce wiedzieć).
func talkHRD(_ *catServer, c net.Conn, _ int) {
	log.Printf("HRD Logbook: program połączony")
	hrdJoin()
	seen := map[string]bool{}
	note := func(what, cmd string) {
		if k := what + cmd; len(seen) < 200 && !seen[k] {
			seen[k] = true
			log.Printf("HRD Logbook: %s %q", what, cmd)
		}
	}
	for {
		msg, err := hrdRead(c)
		if err != nil {
			if !errors.Is(err, io.EOF) && !errors.Is(err, net.ErrClosed) {
				log.Printf("HRD Logbook: %v", err)
			}
			log.Printf("HRD Logbook: program rozłączony")
			return
		}
		// HRD Logbook v6 łączy kilka pytań tabulatorami i tak samo czeka na odpowiedzi
		parts := strings.Split(msg, "\t")
		for i, p := range parts {
			parts[i] = hrdAnswer(p, note)
		}
		if _, err := c.Write(hrdEncode(strings.Join(parts, "\t"))); err != nil {
			return
		}
	}
}

// hrdAnswer: jedno pytanie → odpowiedź; nieznane = pusta.
func hrdAnswer(raw string, note func(what, cmd string)) string {
	cmd := strings.TrimSpace(raw)
	if i := strings.Index(cmd, "]"); strings.HasPrefix(cmd, "[") && i > 0 { // „[1] get frequency”: numer radia pomijamy
		cmd = strings.TrimSpace(cmd[i+1:])
	}
	f := strings.Fields(cmd)
	if len(f) < 2 {
		note("nieznane polecenie", cmd)
		return ""
	}
	arg := func(i int) string {
		if len(f) > i+2 {
			return strings.Trim(f[i+2], "{}")
		}
		return ""
	}
	isMode := func() bool {
		switch strings.ToLower(strings.ReplaceAll(arg(0), "~", " ")) {
		case "mode", "main mode", "mode a":
			return true
		}
		return false
	}
	st := RigState{} // bez radia: częstotliwość 0
	if r := curRig(); r != nil {
		st = r.State()
	}
	mode := hrdModeName(st.MD)
	result := func(err error) string {
		if err != nil {
			log.Printf("HRD Logbook: %q odrzucone: %v", cmd, err)
			return "ERROR"
		}
		return "OK"
	}
	switch strings.ToLower(f[0] + " " + f[1]) {
	case "get context":
		return "1"
	case "get id":
		return "Ham Radio Deluxe"
	case "get version":
		return "v6.8.0.0"
	case "get radios":
		return "1:" + hrdRadioName()
	case "get radio":
		return hrdRadioName()
	case "get vfo-count":
		return "2"
	case "get buttons", "get sliders":
		return ""
	case "get button-select":
		return "0"
	case "get dropdowns":
		return "Mode"
	case "get dropdown-list":
		if isMode() {
			return hrdModeList()
		}
		return ""
	case "get dropdown-text":
		if isMode() {
			return "Mode:" + mode
		}
		return ""
	case "get frequency":
		return fmt.Sprint(st.FA)
	case "get frequencies":
		return fmt.Sprintf("%d-%d", st.FA, st.FB)
	case "get freqx", "get freqt": // VFO A, VFO B, ?, emisja A, lista, emisja B, lista, ? (tak odpowiada HRD Rig Control 6.10)
		s := fmt.Sprintf("%d$%d$0$%s$%s$%[3]s$%[4]s$0", st.FA, st.FB, mode, hrdModeList())
		if strings.EqualFold(f[1], "freqt") {
			s += "$XML-ordered"
		}
		return s
	case "set frequency-hz":
		if hz, ok := csHz(arg(0)); ok {
			note("ustaw", cmd)
			return result(hrdTune(hz))
		}
	case "set frequencies-hz":
		a, okA := csHz(arg(0))
		b, okB := csHz(arg(1))
		if okA && okB {
			note("ustaw", cmd)
			err := hrdTune(a)
			if r := curRig(); err == nil && r != nil && b != st.FB {
				err = r.Set(fmt.Sprintf("FB%09d;", b))
			}
			return result(err)
		}
	case "set spot-hz": // klik w spot, HRD Logbook v6: „set spot-hz 7155000 0 LSB normal”
		if hz, ok := csHz(arg(0)); ok {
			note("ustaw", cmd)
			return result(hrdSpot(hz, hrdModeCode(arg(2))))
		}
	case "set dropdown": // „set dropdown {Mode} {USB} 1”
		if isMode() {
			note("ustaw", cmd)
			code := hrdModeCode(arg(1))
			if code == "" {
				return result(errors.New("nieznana emisja"))
			}
			return result(hrdSetMode(code))
		}
	case "set button-select":
		note("przycisk odrzucony (ten port nie nadaje i nie naciska przycisków)", cmd)
		return "ERROR"
	}
	note("nieznane polecenie", cmd)
	return ""
}

// hrdRadioName: nazwa radia bez znaków, którymi HRD rozdziela pola.
func hrdRadioName() string {
	return strings.NewReplacer(",", " ", ":", " ", "$", " ").Replace(curDriver().Caps().Model)
}

func hrdTune(hz uint32) error {
	r := curRig()
	if r == nil {
		return errNoRig
	}
	if r.State().FA == hz {
		return nil
	}
	return r.Tune(hz)
}

func hrdSetMode(code string) error {
	r := curRig()
	if r == nil {
		return errNoRig
	}
	if r.State().MD == code {
		return nil
	}
	return r.SetMode(code)
}

// hrdModeWait: tyle czasu dostaje zmiana emisji, zanim wrócimy na częstotliwość spotu (strojenie wyprzedza kolejkę CAT).
var hrdModeWait = 300 * time.Millisecond

// hrdSpot: najpierw częstotliwość (jak spotClick w oknie), potem emisja i jeszcze raz częstotliwość, bo zmiana wstęgi
// potrafi przesunąć radio (FTDX10: 1,4 kHz). Gdy w tym czasie ktoś przestroił radio dalej, zostawiamy je w spokoju.
func hrdSpot(hz uint32, code string) error {
	if err := hrdTune(hz); err != nil {
		return err
	}
	if code == "" || rigState().MD == code {
		return nil
	}
	if err := hrdSetMode(code); err != nil {
		return err
	}
	time.Sleep(hrdModeWait)
	r := curRig()
	if r == nil || math.Abs(float64(r.State().FA)-float64(hz)) > 3000 {
		return nil
	}
	return r.Tune(hz)
}
