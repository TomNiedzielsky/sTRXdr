// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"fmt"
	"time"

	"go.bug.st/serial"
)

// diagModem: stan linii modemu (CTS/DSR/DCD/RI to wejścia widziane przez komputer; CTS = RTS radia przy CAT RTS=ENABLE).
func diagModem(p serial.Port, when string, rts bool) {
	b, err := p.GetModemStatusBits()
	if err != nil {
		diagf("LINIE (%s): zamierzone RTS=%v DTR=false; odczyt wejść: %v", when, rts, err)
		return
	}
	diagf("LINIE (%s): zamierzone RTS=%v DTR=false; wejścia CTS=%v DSR=%v DCD=%v RI=%v", when, rts, b.CTS, b.DSR, b.DCD, b.RI)
}

// catRTSKeep: radio z CAT RTS=ENABLE (FTDX101D, fabrycznie) milczy, dopóki nie zobaczy aktywnego RTS. Po otwarciu portu
// ponawiamy RTS (SetCommState + na Windows EscapeCommFunction) po 150 ms, 600 ms i 2 s i zapisujemy stan linii w dzienniku.
// DTR zostaje zawsze wyłączony (nie PTT).
func catRTSKeep(p serial.Port, stop chan struct{}, rts bool) {
	for i, d := range []time.Duration{150 * time.Millisecond, 450 * time.Millisecond, 1400 * time.Millisecond} {
		select {
		case <-stop:
			return
		case <-time.After(d):
		}
		note := ""
		if rts {
			p.SetDTR(false)
			p.SetRTS(true)
			note = escapeRTS(p, true)
		}
		diagModem(p, "ponowienie "+string(rune('1'+i))+" "+note, rts)
	}
}

// catSelfTest: 2,5 s po połączeniu jednorazowo pyta radio o to, czego odpytywanie nie robi albo robi rzadko (AI, VS, RS, FB, S-meter SUB,
// RM2/RM9). Odpowiedzi (albo „?;” / cisza) widać w sTRXdr-diag.txt – to rozstrzyga, czy radio odpowiada na SM/RM.
func catSelfTest(c *Cat, stop chan struct{}) {
	select {
	case <-stop:
		return
	case <-time.After(7 * time.Second): // po kopii ustawień radia (kolejka CAT ma limit)
	}
	if d := curDriver(); d == nil || d.ID() == "ft710" {
		return // FT-710: bez dodatkowych odczytów – ruch CAT identyczny z s710dr
	}
	diagf("TEST CAT: jednorazowe odczyty AI; VS; RS; FB; SM0; SM1; RM1; RM2; RM9; (odpowiedzi poniżej)")
	for _, q := range []string{"AI;", "VS;", "RS;", "FB;", "SM0;", "SM1;", "RM1;", "RM2;", "RM9;"} {
		if isStopped(stop) {
			return
		}
		if err := c.enqueue(q); err != nil {
			diagf("TEST CAT: %s nie wysłano: %v", q, err)
		}
		time.Sleep(120 * time.Millisecond)
	}
	time.Sleep(1500 * time.Millisecond)
	diag.mu.Lock()
	sumSM := fmt.Sprintf("wysłano SM=%d RM=%d FA=%d | odpowiedzi SM=%d RM=%d FA=%d ?=%d", diag.txN["SM"], diag.txN["RM"], diag.txN["FA"], diag.rxN["SM"], diag.rxN["RM"], diag.rxN["FA"], diag.qN)
	diag.mu.Unlock()
	if sumSM != "" {
		diagf("TEST CAT: %s", sumSM)
	}
	st := c.State()
	diagf("TEST CAT: stan po odczytach: ID=%q FA=%d FB=%d MD=%q SM=%d TX=%d radioTX=%v err=%q idNote=%q", st.ID, st.FA, st.FB, st.MD, st.SM, st.TX, st.RadioTX, st.Err, st.IDNote)
}
