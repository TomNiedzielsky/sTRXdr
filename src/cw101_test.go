// SPDX-License-Identifier: GPL-3.0-only
package main

// CW: FT-710 bez zmian (KM5/KY05); FTDX101D/FTDX10 od 3.0.2 przez DTR portu CW.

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

// 3.0.2: FTDX101D i FTDX10 nadają CW przez DTR portu CW (cwdtr_test.go); przez CAT nie idzie KM5/KY05 ani BI.
func TestCW101DUsesDTR(t *testing.T) {
	for _, radio := range []string{"ftdx101d", "ftdx10"} {
		f, fl := dtrSetup(t, radio)
		if _, err := CWSend("TEST", 30); err != nil {
			t.Fatalf("%s: CWSend: %v", radio, err)
		}
		waitCWDone(t)
		for _, c := range f.frames() {
			if strings.HasPrefix(c, "KM") || strings.HasPrefix(c, "KY") || strings.HasPrefix(c, "BI") {
				t.Errorf("%s: ramka %s przy CW przez DTR", radio, c)
			}
		}
		if fl.last() {
			t.Errorf("%s: DTR włączony po nadawaniu", radio)
		}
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
