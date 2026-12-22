// SPDX-License-Identifier: GPL-3.0-only
// Wykrywanie spóźnionego widma (scopelag.go): ramki co 90 ms, CAT na bieżąco, widmo przesunięte o podany czas.
package main

import (
	"testing"
	"time"
)

// lagRun: VFO w radiu zmienia się wg vfo(t); CAT czyta co 330 ms, ramki pokazują stan sprzed delay. Zwraca liczbę wykryć.
func lagRun(delay, dur time.Duration, off uint32, tx func(time.Duration) bool, vfo func(time.Duration) uint32) (n int) {
	var l scopeLag
	t0 := time.Unix(1e9, 0)
	var fa uint32
	next := time.Duration(0)
	for t := time.Duration(0); t < dur; t += 90 * time.Millisecond {
		if t >= next {
			fa, next = vfo(t), t+330*time.Millisecond
		}
		if l.late(vfo(max(0, t-delay))+off, fa, !tx(t), t0.Add(t)) > 0 {
			n++
		}
	}
	return
}

func TestScopeLag(t *testing.T) {
	noTX := func(time.Duration) bool { return false }
	step := func(d time.Duration) uint32 { return 3700000 + 1000*uint32(d/(10*time.Second)) } // przestrojenie co 10 s
	knob := func(d time.Duration) uint32 {                                                    // kręcenie gałką przez 3 s, potem 3 s przerwy
		c, r := uint32(d/(6*time.Second)), d%(6*time.Second)
		return 3700000 + c*3000 + uint32(min(r, 3*time.Second)/(100*time.Millisecond))*100
	}
	for name, vfo := range map[string]func(time.Duration) uint32{"skok": step, "gałka": knob} {
		if n := lagRun(100*time.Millisecond, 50*time.Second, 0, noTX, vfo); n != 0 {
			t.Errorf("%s: zdrowe widmo otwarte od nowa %d razy", name, n)
		}
		if n := lagRun(1500*time.Millisecond, 50*time.Second, 0, noTX, vfo); n != 1 {
			t.Errorf("%s: spóźnienie 1,5 s – wykryć %d, ma być 1 (najwyżej raz na minutę)", name, n)
		}
		if n := lagRun(1500*time.Millisecond, 50*time.Second, 700, noTX, vfo); n != 0 && name == "skok" {
			t.Errorf("%s: stałe przesunięcie VFO w ramce to nie spóźnienie (%d)", name, n)
		}
		if n := lagRun(1500*time.Millisecond, 50*time.Second, 0, func(time.Duration) bool { return true }, vfo); n != 0 {
			t.Errorf("%s: przy nadawaniu nie wolno otwierać widma od nowa (%d)", name, n)
		}
	}
	// przerwa w ramkach (radio nie śle widma) kasuje pomiar
	var l scopeLag
	t0 := time.Unix(1e9, 0)
	l.late(100, 100, true, t0)
	l.late(100, 200, true, t0.Add(90*time.Millisecond))
	if d := l.late(200, 200, true, t0.Add(2*time.Second)); d != 0 {
		t.Errorf("przerwa w ramkach uznana za spóźnienie: %s", d)
	}
}
