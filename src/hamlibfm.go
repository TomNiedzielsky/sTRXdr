// SPDX-License-Identifier: GPL-3.0-only
//
// FM 10 m przez przemiennik w profilu „Inne radio (Hamlib)”: przesunięcie przez SPLIT (nadawanie na VFO-B, jak w Icomach)
// i ton CTCSS. rigctld: S/s split, I/X częstotliwość i emisja nadawania, C/c ton (dziesiąte Hz), U/u TONE i TSQL.
// Nie każde radio to umie: gdy odmówi, program wyłącza SPLIT, wraca na częstotliwość odbioru i mówi, co ustawić ręcznie.
package main

import (
	"fmt"
	"log"
	"strings"
	"time"
)

// hamlibFM: stan panelu FM 10 m (pod hamlibDrv.mu).
type hamlibFM struct {
	fa      uint32 // częstotliwość odbioru
	faSetAt time.Time
	off     int    // odstęp w Hz (EX010318)
	os      byte   // 0 = simplex, 1 = +, 2 = −
	rx      uint32 // częstotliwość odbioru z chwili ustawienia przesunięcia
	tone    int    // indeks CTCSS wybrany w programie
	toneSet bool   // ton wysłany do radia – przy wyłączeniu wraca też jego numer
	ct      byte   // 0 = wył., 1 = TSQL, 2 = TONE
	local   []string
}

// hamlibFMCmd: polecenia panelu FM 10 m.
func hamlibFMCmd(b string) bool {
	switch {
	case b == "OS0" || b == "CT0" || b == "CN00" || b == "EX010318":
		return true
	case len(b) == 4 && (b[:3] == "OS0" || b[:3] == "CT0"):
		return b[3] >= '0' && b[3] <= '2'
	case len(b) == 7 && b[:4] == "CN00" && isDigits(b[4:]):
		return atoiDef(b[4:], 0) < len(ctcssTones)
	}
	return len(b) == 12 && b[:8] == "EX010318" && isDigits(b[8:])
}

// encode: polecenie panelu → linie rigctld ("" = tylko zapamiętane w programie).
func (m *hamlibFM) encode(b string) (string, error) {
	switch {
	case b == "OS0":
		return "+s\n", nil
	case b == "CN00":
		return "+c\n", nil
	case b == "CT0":
		return "+u TONE\n", nil
	case b == "EX010318":
		m.local = append(m.local, fmt.Sprintf("EX010318%04d", m.off/1000))
	case b[:2] == "EX":
		m.off = atoiDef(b[8:], 100) * 1000
	case b == "OS00":
		m.os = 0
		return "+S 0 VFOA\n", nil
	case b[:2] == "OS":
		tx := int64(m.fa) + int64(m.off)
		if b[3] == '2' {
			tx = int64(m.fa) - int64(m.off)
		}
		if m.fa == 0 || tx <= 0 {
			return "", errUnsupported
		}
		m.os, m.rx = b[3]-'0', m.fa
		return fmt.Sprintf("+S 1 VFOB\n+I %d\n+X FM 0\n", tx), nil
	case b[:2] == "CN": // do radia dopiero z CT0x: w Yaesu samo „C” włącza ton
		m.tone = atoiDef(b[4:], 0)
	case b[:2] == "CT":
		m.ct = b[3] - '0'
		out := ""
		if m.ct != 0 || m.toneSet {
			out = fmt.Sprintf("+C %d\n", ctcssTones[m.tone])
		}
		m.toneSet = m.ct != 0
		switch m.ct {
		case 1:
			return out + "+U TSQL 1\n", nil
		case 2:
			return out + "+U TONE 1\n", nil
		}
		return out + "+U TONE 0\n", nil
	}
	return "", nil
}

// setFA: częstotliwość ustawiona przez program (baza przesunięcia).
func (m *hamlibFM) setFA(hz uint32) { m.fa, m.faSetAt = hz, time.Now() }

// readFA: częstotliwość z radia; spóźniony odczyt tuż po strojeniu nie może przesunąć nadawania.
func (m *hamlibFM) readFA(hz uint32) {
	if time.Since(m.faSetAt) > 2*time.Second {
		m.fa = hz
	}
}

// answer: odpowiedź rigctld na odczyt; handled=false → nie nasza.
func (m *hamlibFM) answer(hdr string, v []string) (s string, handled bool) {
	name, arg, _ := strings.Cut(hdr, ":")
	arg = strings.TrimSpace(arg)
	if len(v) == 0 {
		return "", false
	}
	switch {
	case name == "get_split_vfo":
		if v[0] == "0" {
			return "OS00", true
		}
		return fmt.Sprintf("OS0%d", m.os), true
	case name == "get_ctcss_tone":
		for i, x := range ctcssTones {
			if x == atoiDef(v[0], -1) {
				return fmt.Sprintf("CN00%03d", i), true
			}
		}
		return "", true
	case name == "get_func" && arg == "TONE":
		if v[0] == "1" {
			return "CT02", true
		}
		return "CT00", true
	}
	return "", false
}

// fail: radio odrzuciło polecenie. Odczyt → stan znany programowi (moduł po wyjściu i tak wyłączy split i ton);
// ustawienie → komunikat, co zrobić ręcznie.
func (m *hamlibFM) fail(hdr string, code int) (s string, handled bool) {
	name, arg, _ := strings.Cut(hdr, ":")
	arg = strings.TrimSpace(arg)
	switch name {
	case "get_split_vfo":
		return fmt.Sprintf("OS0%d", m.os), true
	case "get_ctcss_tone":
		return fmt.Sprintf("CN00%03d", m.tone), true
	case "get_func":
		return fmt.Sprintf("CT0%d", m.ct), arg == "TONE"
	case "set_split_vfo", "set_split_freq", "set_split_mode":
		if m.os == 0 { // wyłączanie albo dalszy ciąg już zgłoszonej odmowy
			return "", true
		}
		rx := m.rx
		m.os = 0
		log.Printf("Hamlib: radio odrzuciło przesunięcie (%s, RPRT %d)", hdr, code)
		go func() { // bez SPLIT polecenie „I” mogło przestroić odbiór
			cat.Set("OS00;")
			cat.Tune(rx)
			hamlibNotify("hl_split_err", "")
		}()
		return "", true
	case "set_ctcss_tone", "set_func":
		if name == "set_func" && !strings.HasPrefix(arg, "TONE") && !strings.HasPrefix(arg, "TSQL") {
			return "", false // NB, DNR… (hamlibmore.go)
		}
		if m.ct == 0 {
			return "", true
		}
		m.ct = 0
		log.Printf("Hamlib: radio odrzuciło ton CTCSS (%s, RPRT %d)", hdr, code)
		go hamlibNotify("hl_tone_err", "")
		return "", true
	}
	return "", false
}
