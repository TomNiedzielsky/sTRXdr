// SPDX-License-Identifier: GPL-3.0-only
//
// 3.0.2: CW na FTDX101D i FTDX10 – kluczowanie linią DTR drugiego portu USB radia (Standard COM Port).
// Radio odrzuca odtwarzanie pamięci keyera przez CAT (KY5 → „?”), dlatego program sam odmierza kropki i kreski
// (PARIS, prędkość = WPM z modułu CW), a radio przełącza nadawanie swoim BK-IN (menu PC KEYING = DTR).
// PC KEYING: FTDX101D EX020115, FTDX10 EX020116 (obie instrukcje CAT, Table 2 MENU Chart, CW SETTING → MODE CW):
// 0 OFF, 1 DAKY, 2 RTS, 3 DTR. W programie numer kanoniczny FT-710 EX020115 (sterownik tłumaczy go dla FTDX10).
// Przy włączeniu modułu CW program zapamiętuje PC KEYING i ustawia DTR, przy wyłączeniu przywraca (Modes.Saved).
// 3.0.3: FTDX101D odrzuca zapis PC KEYING („?”), gdy radio stoi na emisji CW (log testera 15.12.2026: zapis w CW – „?”,
// zapis po powrocie na USB – przyjęty). Dlatego PC KEYING ustawiamy przed MD03, a przywracamy po zmianie emisji;
// gdy radio i tak jest na CW, na czas zapisu przełączamy na USB i wracamy (cwPCKeyWrite).
// FT-710 i pozostałe radia: bez zmian (KM5/KY05).
package main

import (
	"errors"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"go.bug.st/serial"
)

const cwPCKey = "EX020115" // PC KEYING (kanoniczny numer FT-710/FTDX101D)

// cwDTRRadio: radia kluczowane przez DTR drugiego portu.
func cwDTRRadio() bool { return cwPicky(curDriver().ID()) }

// cwLine: port z linią DTR (serial.Port albo atrapa w testach).
type cwLine interface {
	SetDTR(bool) error
	Close() error
}

var cwPort struct {
	sync.Mutex
	p    cwLine
	name string
	dtr  bool   // zamierzony stan DTR
	hook func() // testy: obserwacja zmian DTR
	err  string // ostatni błąd przygotowania (kod komunikatu)
}

// cwPortOpen: otwarcie portu CW (podmieniane w testach).
var cwPortOpen = func(name string) (cwLine, error) {
	mode := &serial.Mode{BaudRate: 9600, DataBits: 8, Parity: serial.NoParity, StopBits: serial.OneStopBit,
		InitialStatusBits: &serial.ModemOutputBits{RTS: false, DTR: false}}
	p, err := serial.Open(name, mode)
	if err != nil && strings.Contains(err.Error(), "modem bits") {
		mode.InitialStatusBits = nil
		p, err = serial.Open(name, mode)
	}
	if err != nil {
		return nil, err
	}
	p.SetRTS(false)
	p.SetDTR(false)
	return p, nil
}

// cwDTRSet: ustawia DTR; włączenie tylko, gdy nadawanie CW trwa (po STOP/watchdogu DTR nigdy nie wraca na ON).
func cwDTRSet(on bool) error {
	cwPort.Lock()
	defer cwPort.Unlock()
	if on && cwAborted() {
		on = false
	}
	if cwPort.p == nil {
		if on {
			return errors.New("port CW zamknięty")
		}
		return nil
	}
	err := cwPort.p.SetDTR(on)
	cwPort.dtr = on && err == nil
	if cwPort.hook != nil {
		cwPort.hook()
	}
	return err
}

func cwDTROff() { _ = cwDTRSet(false) }

// cwPortClose: DTR wyłączony i port zamknięty.
func cwPortClose() {
	cwDTROff()
	cwPort.Lock()
	defer cwPort.Unlock()
	if cwPort.p != nil {
		cwPort.p.Close()
		log.Printf("CW: port CW %s zamknięty", cwPort.name)
	}
	cwPort.p, cwPort.name = nil, ""
}

func cwPortReady() bool {
	cwPort.Lock()
	defer cwPort.Unlock()
	return cwPort.p != nil && cwPort.err == ""
}

// cwPortMsg: komunikat dla okna PC (kod → tekst PL/EN w v1.js).
func cwPortMsg(code, detail string) {
	cwPort.Lock()
	cwPort.err = code
	cwPort.Unlock()
	if code != "" {
		log.Printf("CW: port CW – %s %s", code, detail)
		cwToast(code, detail)
	}
}

// cwPortSetup: włączenie modułu CW na 101D/FTDX10 – sprawdza Port CW, ustawia PC KEYING = DTR (z kontrolą odczytu)
// i otwiera port. md – bieżąca emisja radia (odpowiedź MD0, np. "MD02"). Zwraca zapamiętane PC KEYING do przywrócenia
// przy wyłączeniu (nil = brak odczytu).
func cwPortSetup(md string) map[string]string {
	cwPortClose()
	name := strings.TrimSpace(getConfig().CW.Port)
	if name == "" {
		cwPortMsg("cw_port_none", "")
		return nil
	}
	if strings.EqualFold(name, cat.State().Port) {
		cwPortMsg("cw_port_open", name)
		return nil
	}
	var saved map[string]string
	if cat.State().Connected {
		if _, had := getConfig().Modes.Saved[cwPCKey]; !had { // ponowne przygotowanie w module: zostaje wartość sprzed modułu
			if v := cwPCKeyRead(); len(v) == len(cwPCKey)+1 {
				saved = map[string]string{cwPCKey: v}
			}
		}
		if !cwPCKeyWrite('3', md) {
			cwPortMsg("cw_pckey", "")
			return saved
		}
	}
	p, err := cwPortOpen(name)
	if err != nil {
		cwPortMsg("cw_port_open", name)
		return saved
	}
	cwPort.Lock()
	cwPort.p, cwPort.name, cwPort.err = p, name, ""
	cwPort.Unlock()
	cwDTROff()
	log.Printf("CW: port CW %s otwarty, PC KEYING = DTR (poprzednio %v)", name, saved)
	return saved
}

// cwPCKeyRead: odczyt PC KEYING z radia. Pomija ochronę przed „starym odczytem” (setguard, 2,5 s): inaczej odpowiedź
// radia z poprzednią wartością była odrzucana, a w pamięci zostawała wartość ustawiona przez program.
func cwPCKeyRead() string {
	cat.mu.Lock()
	delete(cat.setAt, cwPCKey)
	cat.mu.Unlock()
	return cat.ReadNow([]string{cwPCKey + ";"}, 2*time.Second)[cwPCKey]
}

// cwInCW: emisja CW-U/CW-L (odpowiedź MD0).
func cwInCW(md string) bool { return md == "MD03" || md == "MD07" }

// cwPCKeyWrite: ustawia PC KEYING = v ('0'…'3') i sprawdza odczytem; gdy radio nie przyjęło – jedno ponowienie.
// Wartość już ustawiona – bez zapisu. Radio na CW (md) – zapis na USB (MD02), potem powrót do md.
func cwPCKeyWrite(v byte, md string) bool {
	want := cwPCKey + string(v)
	if cwPCKeyRead() == want {
		return true
	}
	if cwInCW(md) {
		_ = cat.Set("MD02;")
		waitCatIdle(cat, 600*time.Millisecond)
		time.Sleep(300 * time.Millisecond) // radio kończy zmianę emisji (zapis 63 ms po MD02 – „?”, 96 ms – przyjęty)
		defer cat.Set(md + ";")
	}
	for try := 0; try < 2; try++ {
		_ = cat.Set(want + ";")
		waitCatIdle(cat, 600*time.Millisecond)
		if cwPCKeyRead() == want {
			return true
		}
		log.Printf("CW: radio nie potwierdziło PC KEYING = %c (próba %d)", v, try+1)
		time.Sleep(200 * time.Millisecond)
	}
	return false
}

// cwPCKeyRestore: przy wyjściu z modułu – PC KEYING sprzed modułu (saved) po przywróceniu emisji md.
func cwPCKeyRestore(saved, md string) bool {
	if len(saved) != len(cwPCKey)+1 || !strings.HasPrefix(saved, cwPCKey) {
		return false
	}
	if !cwPCKeyWrite(saved[len(cwPCKey)], md) {
		log.Printf("CW: radio nie przyjęło przywrócenia %s", saved)
		return false
	}
	return true
}

// cwPortChanged: zmiana Portu CW przy włączonym module – przygotowanie od nowa.
func cwPortChanged() {
	if cwDTRRadio() && getConfig().Modes.Active == "cw" {
		cwStop()
		cwPortSetup(cat.ReadNow([]string{"MD0;"}, time.Second)["MD0"])
	}
}

// cwElems: tekst → kolejne odcinki (DTR włączony?, długość w jednostkach dit) wg PARIS:
// kropka 1, kreska 3, przerwa w znaku 1, między znakami 3, między słowami 7.
// cwElems: tekst → kolejne odcinki (DTR włączony? 1/0, długość w jednostkach dit) wg PARIS:
// kropka 1, kreska 3, przerwa w znaku 1, między znakami 3, między słowami 7.
func cwElems(text string) [][2]int {
	var out [][2]int
	gap := 0    // przerwa do wystawienia przed następnym znakiem
	spaces := 0 // spacje od ostatniego znaku
	for _, ch := range text {
		if ch == ' ' {
			spaces++
			continue
		}
		code, ok := cwMorse[ch]
		if !ok {
			continue
		}
		switch {
		case len(out) == 0:
			gap = 7 * spaces // spacje początkowe
		case spaces > 0:
			gap = 7
		default:
			gap = 3
		}
		if gap > 0 {
			out = append(out, [2]int{0, gap})
		}
		for i, e := range code {
			if i > 0 {
				out = append(out, [2]int{0, 1})
			}
			n := 1
			if e == '-' {
				n = 3
			}
			out = append(out, [2]int{1, n})
		}
		spaces = 0
	}
	return out
}

// cwRunDTR: kluczowanie DTR; zawsze kończy się wyłączonym DTR.
func cwRunDTR(text string, wpm int) {
	defer func() {
		if e := recover(); e != nil {
			log.Printf("CW: błąd kluczowania DTR: %v", e)
		}
		cwDTROff()
		cwStop()
	}()
	if wpm < 4 || wpm > 60 {
		wpm = 20
	}
	dit := time.Duration(1200.0/float64(wpm)*1000) * time.Microsecond
	for _, e := range cwElems(text) {
		if e[0] == 1 {
			if err := cwDTRSet(true); err != nil {
				cwPortMsg("cw_port_open", getConfig().CW.Port)
				return
			}
		} else {
			cwDTROff()
		}
		if !cwWait(time.Duration(e[1]) * dit) {
			return
		}
	}
	cwDTROff()
	cwWait(cwTail)
}

// cwWait: jak cwSleep, ale sprawdzanie przerwania co 2 ms (krótkie kropki przy dużym WPM).
func cwWait(d time.Duration) bool {
	deadline := time.Now().Add(d)
	for {
		if cwAborted() {
			return false
		}
		left := time.Until(deadline)
		if left <= 0 {
			return true
		}
		if left > 2*time.Millisecond {
			left = 2 * time.Millisecond
		}
		time.Sleep(left)
	}
}

// cwDTRCheck: przed nadawaniem – port gotowy; inaczej komunikat z ostatnim błędem (albo brak portu).
func cwDTRCheck() error {
	if !cwPortReady() {
		cwPort.Lock()
		code := cwPort.err
		cwPort.Unlock()
		if code == "" {
			code = "cw_port_none"
		}
		detail := ""
		if code == "cw_port_open" {
			detail = getConfig().CW.Port
		}
		cwToast(code, detail)
		return fmt.Errorf("port CW: %s", code)
	}
	return nil
}
