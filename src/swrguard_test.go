// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"testing"
	"time"
)

// Skala: limit 4,0 ≈ RM6 146 (przybliżona skala swrFromRaw).
func TestSWRGuardStep(t *testing.T) {
	g := &swrGuardT{}
	if g.step(200, false, 4) || g.step(200, false, 4) {
		t.Fatal("bez nadawania z programu nie wolno przerywać")
	}
	if g.step(200, true, 4) {
		t.Fatal("pierwszy odczyt nie może przerywać (debounce)")
	}
	if !g.step(200, true, 4) {
		t.Fatal("2 kolejne odczyty > limit muszą przerwać")
	}
	// pojedynczy skok przerwany dobrym odczytem – bez przerwania
	if g.step(200, true, 4) || g.step(60, true, 4) || g.step(200, true, 4) {
		t.Fatal("pojedyncze skoki nie mogą przerywać")
	}
	g = &swrGuardT{}
	if g.step(140, true, 4) || g.step(140, true, 4) { // SWR ≈ 3,65
		t.Fatal("SWR poniżej 4 przerwał nadawanie")
	}
	if g.step(160, true, 3) == false && g.step(160, true, 3) == false {
		t.Fatal("limit konfigurowalny (3,0) nie działa")
	}
	// odczyty zbyt odległe w czasie nie są „kolejne”
	g = &swrGuardT{}
	g.step(200, true, 4)
	g.lastAt = time.Now().Add(-2 * time.Second)
	if g.step(200, true, 4) {
		t.Fatal("odczyty sprzed 2 s liczone jako kolejne")
	}
	if c := defaultConfig(); c.TX.SWRLimit != 4.0 {
		t.Fatalf("domyślny limit %v", c.TX.SWRLimit)
	}
}

// Przerwanie: PTT zwolnione (TX0), CW zatrzymane (KY00).
func TestSWRGuardTrip(t *testing.T) {
	cfg := getConfig()
	setConfig(func(c *Config) { c.Radio.Model = "ft710" })
	resetDriver()
	defer func() { setConfig(func(c *Config) { *c = cfg }); resetDriver() }()
	old := ptt
	defer func() { ptt = old }()
	p, k, _ := newTestPTT(true, 180, false)
	ptt = p
	if err := p.Press("pc", "local"); err != nil || !k.isOn() {
		t.Fatalf("press: %v", err)
	}
	swrGuard = &swrGuardT{}
	swrGuardHandle(220, true)
	if !k.isOn() {
		t.Fatal("przerwane po 1 odczycie")
	}
	swrGuardHandle(220, true)
	if k.isOn() || p.State().On {
		t.Fatal("PTT nie zwolnione przy SWR > 4")
	}
	// CW (bez PTT): KY00
	fr := &fakeRig{}
	setRigOverride(fr)
	defer setRigOverride(nil)
	cwMu.Lock()
	cwActive, cwUntil = true, time.Now().Add(5*time.Second)
	cwMu.Unlock()
	swrGuardHandle(255, true)
	swrGuardHandle(255, true)
	if cwSending() || !contains(fr.sets, "KY00;") {
		t.Fatalf("CW nie zatrzymane: %v", fr.sets)
	}
	// radio nie nadaje (RX) – stare odczyty nie przerywają
	if swrGuard.step(255, false, 4) {
		t.Fatal("RX")
	}
}
