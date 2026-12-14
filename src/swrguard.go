// SPDX-License-Identifier: GPL-3.0-only
//
// Ochrona SWR (1.0.3): przy każdym nadawaniu z programu (PTT PC/telefon, keyer/głos, FT8, CW, TUNE,
// SWR sweep) odczyt miernika SWR (RM6 READ METER, CAT OM 2306-C s. 19) powyżej limitu
// (Ustawienia → Nadawanie, domyślnie 4,0) przez 2 kolejne odczyty → natychmiastowe przerwanie:
// TX0 (PTT), KY00 (CW), stop sekwencji FT8. Skala RM6 → SWR przybliżona (swrFromRaw).
// SWR sweep: punkt powyżej limitu jest przerywany (TX0), sweep idzie dalej – tylko przy mocy ≤ 5 W.
package main

import (
	"fmt"
	"log"
	"sync"
	"time"
)

const swrDefaultLimit = 4.0

// swrDebounce: tyle kolejnych odczytów powyżej limitu (RM6 co ~150–200 ms przy TX).
const swrDebounce = 2

type swrGuardT struct {
	mu     sync.Mutex
	over   int
	lastAt time.Time
}

var swrGuard = &swrGuardT{}

var swrFeed = make(chan int, 16)

var tuneMu sync.Mutex
var tuneUntil time.Time // TUNE tunera (AC003) – nadawanie przez kilka–kilkanaście s

func markTune() { tuneMu.Lock(); tuneUntil = time.Now().Add(20 * time.Second); tuneMu.Unlock() }
func tuning() bool {
	tuneMu.Lock()
	defer tuneMu.Unlock()
	return time.Now().Before(tuneUntil)
}

func swrLimit() float64 {
	l := getConfig().TX.SWRLimit
	if l < 1.5 || l > 9.9 {
		return swrDefaultLimit
	}
	return l
}

// progTX: czy program nadaje (każde źródło).
func progTX() bool {
	return ptt.State().On || cwSending() || tuning() || swrRunning()
}

func swrRunning() bool { swrMu.Lock(); defer swrMu.Unlock(); return swrRun }

// step: jeden odczyt RM6; true = przerwać nadawanie.
func (g *swrGuardT) step(raw int, active bool, limit float64) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	now := time.Now()
	if !active || raw < 0 {
		g.over = 0
		return false
	}
	if !g.lastAt.IsZero() && now.Sub(g.lastAt) > 700*time.Millisecond {
		g.over = 0 // odczyty nie są „kolejne”
	}
	g.lastAt = now
	if swrFromRaw(raw) > limit {
		g.over++
	} else {
		g.over = 0
	}
	if g.over >= swrDebounce {
		g.over = 0
		return true
	}
	return false
}

// swrGuardHandle: odczyt RM6 przy nadawaniu radia (radioTX = TX; P1≠0 albo klucz z programu).
func swrGuardHandle(raw int, radioTX bool) {
	lim := swrLimit()
	if !swrGuard.step(raw, radioTX && progTX(), lim) {
		return
	}
	// sweep przy 5 W: tylko punkt przerwany (TX0), sweep idzie dalej; inaczej pełna ochrona
	sweep := swrSweepGuardException(swrRunning(), cat.State().Power)
	why := fmt.Sprintf("SWR %.1f > %.1f", swrFromRaw(raw), lim)
	log.Printf("OCHRONA SWR: %s (RM6=%d) – nadawanie przerwane", why, raw)
	ptt.ForceOff(why) // TX0
	if cwSending() {
		cwStop() // KY00
	}
	if sstvSending() {
		sstvTxStop(why) // SSTV: zatrzymaj odtwarzanie w oknie audio
	}
	if sweep {
		return // sweep: punkt przerwany, wynik zapisany przez sweep; bez komunikatu w każdym punkcie
	}
	if swrRunning() {
		SWRStop() // sweep z mocą > 5 W (np. zmieniona gałką) – przerwij cały sweep
	}
	if ft8e != nil {
		ft8e.Halt()
	}
	tuneMu.Lock()
	tuneUntil = time.Time{}
	tuneMu.Unlock()
	clients.Broadcast(toast("tx_swr_err", fmt.Sprintf("%g", lim)))
}

func swrGuardLoop() {
	for raw := range swrFeed {
		cat.mu.Lock()
		on := cat.keyOn || cat.st.RadioTX
		cat.mu.Unlock()
		swrGuardHandle(raw, on)
	}
}
