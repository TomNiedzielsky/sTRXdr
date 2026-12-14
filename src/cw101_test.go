// SPDX-License-Identifier: GPL-3.0-only
package main

// FTDX101D: nadawanie CW z pamięci keyera – KM5 z „}”, odczyt KM5;, ponowienie KY05 po „?” (atrapa radia).

import (
	"strings"
	"sync"
	"testing"
	"time"
)

// cwFake: fakeRig + cwRig. rejectKY: tyle pierwszych KY05 radio odrzuca („?”); km: odpowiedź na KM5; (nil = ostatni zapis).
type cwFake struct {
	fakeRig
	rmu      sync.Mutex
	rejectKY int
	rej      int64
	stored   string
	readAs   *string // wymuszona odpowiedź na KM5; (np. stary tekst)
	noAnswer bool
	tx       bool
}

func (f *cwFake) Set(cmd string) error {
	f.rmu.Lock()
	switch {
	case strings.HasPrefix(cmd, "KM5"):
		f.stored = strings.TrimSuffix(strings.TrimPrefix(cmd, "KM5"), ";")
	case cmd == "KY05;" && f.rejectKY > 0:
		f.rejectKY--
		f.rej++
	}
	f.rmu.Unlock()
	return f.fakeRig.Set(cmd)
}
func (f *cwFake) State() RigState { f.rmu.Lock(); defer f.rmu.Unlock(); return RigState{RadioTX: f.tx} }
func (f *cwFake) Rejects() int64  { f.rmu.Lock(); defer f.rmu.Unlock(); return f.rej }
func (f *cwFake) ReadKM(time.Duration) (string, bool) {
	f.rmu.Lock()
	defer f.rmu.Unlock()
	f.fakeRig.mu.Lock()
	f.fakeRig.sets = append(f.fakeRig.sets, "KM5;")
	f.fakeRig.mu.Unlock()
	if f.noAnswer {
		return "", false
	}
	if f.readAs != nil {
		return *f.readAs, true
	}
	return f.stored, true
}

func (f *cwFake) count(prefix string) (n int) {
	for _, c := range f.frames() {
		if strings.HasPrefix(c, prefix) {
			n++
		}
	}
	return
}

// cwRunFake: nadaje "TEST" na atrapie dla podanego radia; zwraca ramki po zakończeniu.
func cwRunFake(t *testing.T, radio string, f *cwFake) []string {
	t.Helper()
	oldR := getConfig().Radio
	prev := [4]any{cwTail, cwTestQuick, cwKYGaps, cwKYWatch}
	defer func() {
		cwStop()
		setRigOverride(nil)
		cwTail, cwTestQuick, cwKYGaps, cwKYWatch = prev[0].(time.Duration), prev[1].(bool), prev[2].([]time.Duration), prev[3].(time.Duration)
		setConfig(func(c *Config) { c.Radio = oldR })
		resetDriver()
	}()
	setConfig(func(c *Config) { switchRadio(c, radio); c.TX.Enabled, c.TX.MaxSec = true, 180 })
	resetDriver()
	setRigOverride(f)
	cwTestQuick, cwTail = true, 20*time.Millisecond
	cwKYGaps = []time.Duration{0, 10 * time.Millisecond, 20 * time.Millisecond}
	cwKYWatch = 20 * time.Millisecond
	if _, err := CWSend("TEST", 22); err != nil {
		t.Fatalf("CWSend: %v", err)
	}
	for i := 0; i < 300 && !cwAborted(); i++ {
		time.Sleep(10 * time.Millisecond)
	}
	if !cwAborted() {
		t.Fatal("CW nie zakończyło się")
	}
	time.Sleep(50 * time.Millisecond)
	return f.frames()
}

func TestCW101DBraceAndRetry(t *testing.T) {
	f := &cwFake{rejectKY: 2}
	fr := cwRunFake(t, "ftdx101d", f)
	if f.count("KM5 ") != 1 || !contains(fr, "KM5 TEST};") {
		t.Fatalf("oczekiwałem jednego KM5 z „}”: %v", fr)
	}
	if f.count("KY05;") != 3 || f.count("TX") != 0 {
		t.Fatalf("2 odrzucenia → 3 próby KY05, jest %d: %v", f.count("KY05;"), fr)
	}
	if !contains(fr, "KM5;") {
		t.Fatalf("brak odczytu KM5; przed KY: %v", fr)
	}
	for i, c := range fr { // odczyt KM5; przed pierwszym KY05
		if c == "KY05;" {
			if !contains(fr[:i], "KM5;") {
				t.Fatalf("KY05 przed odczytem KM5;: %v", fr)
			}
			break
		}
	}
}

func TestCW101DFallbackWithoutBrace(t *testing.T) {
	f := &cwFake{rejectKY: 3} // wszystkie 3 próby z „}” odrzucone, potem sam tekst przechodzi
	fr := cwRunFake(t, "ftdx101d", f)
	if !contains(fr, "KM5 TEST};") || !contains(fr, "KM5 TEST;") {
		t.Fatalf("oczekiwałem zapisu z „}” i bez: %v", fr)
	}
	if f.count("KY05;") != 4 {
		t.Fatalf("3 próby + 1 po zapisie bez „}”, jest %d: %v", f.count("KY05;"), fr)
	}
}

func TestCW101DAllRejected(t *testing.T) {
	f := &cwFake{rejectKY: 100}
	fr := cwRunFake(t, "ftdx101d", f)
	if f.count("KY05;") != 6 || f.count("KM5 ") != 2 {
		t.Fatalf("2 warianty × 3 próby: %v", fr)
	}
}

func TestCW101DReadBackMismatch(t *testing.T) {
	old := "STARY"
	f := &cwFake{readAs: &old}
	fr := cwRunFake(t, "ftdx101d", f)
	// odczyt zawsze STARY: jeden ponowny zapis, potem i tak KY05 (nie blokujemy nadawania z powodu odczytu)
	if f.count("KM5 TEST};") != 2 || f.count("KY05;") != 1 {
		t.Fatalf("niezgodny odczyt: 2 zapisy, 1 KY05: %v", fr)
	}
}

// FTDX10 (ta sama pamięć keyera wg CAT): jak FTDX101D – „}” od razu, odczyt KM5;, ponowienie KY po „?”, sam tekst jako zapas.
func TestCWFTDX10RetryAndFallback(t *testing.T) {
	f := &cwFake{rejectKY: 1}
	fr := cwRunFake(t, "ftdx10", f)
	if f.count("KM5 ") != 1 || !contains(fr, "KM5 TEST};") || !contains(fr, "KM5;") || f.count("KY05;") != 2 {
		t.Fatalf("FTDX10: jedno KM5 z „}”, odczyt KM5;, 2×KY05: %v", fr)
	}
	f = &cwFake{rejectKY: 3}
	fr = cwRunFake(t, "ftdx10", f)
	if !contains(fr, "KM5 TEST};") || !contains(fr, "KM5 TEST;") || f.count("KY05;") != 4 {
		t.Fatalf("FTDX10: po 3 odrzuceniach wariant bez „}”: %v", fr)
	}
}

func TestCW101DNoAnswerAndTX(t *testing.T) {
	f := &cwFake{noAnswer: true, rejectKY: 5, tx: true}
	fr := cwRunFake(t, "ftdx101d", f)
	if f.count("KY05;") != 1 || f.count("KM5 ") != 1 {
		t.Fatalf("brak odpowiedzi KM5; nie blokuje, radio w TX = przyjęte (bez ponowień): %v", fr)
	}
}

// FT-710: dokładnie jak dotąd – jedno KM5 bez „}”, bez odczytu, jedno KY05 nawet przy „?”.
func TestCWFT710Unchanged(t *testing.T) {
	f := &cwFake{rejectKY: 5}
	fr := cwRunFake(t, "ft710", f)
	if f.count("KM5 ") != 1 || !contains(fr, "KM5 TEST;") || contains(fr, "KM5;") || f.count("KY05;") != 1 {
		t.Fatalf("FT-710 powinien nadawać bez zmian: %v", fr)
	}
}

func TestCWKMAnswerCompare(t *testing.T) {
	if !cwSameKM(" TEST}   ", " TEST}") || !cwSameKM("TEST", " TEST}") || cwSameKM("STARY", " TEST}") {
		t.Fatal("cwSameKM")
	}
	if !catAllowedSet("KM5 TEST};") || !catAllowedSet("KM5;") || catAllowedSet("KM5 TE{ST;") {
		t.Fatal("białe listy KM5")
	}
	if ansKey("KM5 TEST}") != "KM5" || ansKey("KM5") != "" {
		t.Fatal("ansKey KM")
	}
}
