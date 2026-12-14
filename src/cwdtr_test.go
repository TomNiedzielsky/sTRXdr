// SPDX-License-Identifier: GPL-3.0-only
package main

// 3.0.2: CW na FTDX101D/FTDX10 przez DTR portu CW – atrapa portu zapisuje zmiany DTR z czasem.

import (
	"errors"
	"strings"
	"sync"
	"testing"
	"time"
)

type fakeLine struct {
	mu   sync.Mutex
	ev   []fakeEv
	fail bool
}

type fakeEv struct {
	on bool
	t  time.Time
}

func (f *fakeLine) SetDTR(on bool) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.fail {
		return errors.New("port zniknął")
	}
	f.ev = append(f.ev, fakeEv{on, time.Now()})
	return nil
}
func (f *fakeLine) Close() error { return f.SetDTR(false) }

func (f *fakeLine) last() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.ev) > 0 && f.ev[len(f.ev)-1].on
}

// dtrSetup: radio + atrapa portu CW; zwraca atrapę radia i portu.
func dtrSetup(t *testing.T, radio string) (*cwFake, *fakeLine) {
	t.Helper()
	oldR, oldPort := getConfig().Radio, getConfig().CW.Port
	fl := &fakeLine{}
	oldOpen := cwPortOpen
	cwPortOpen = func(string) (cwLine, error) { return fl, nil }
	f := &cwFake{}
	setConfig(func(c *Config) {
		switchRadio(c, radio)
		c.TX.Enabled, c.TX.MaxSec = true, 180
		c.CW.Port = "TESTCW"
	})
	resetDriver()
	setRigOverride(f)
	cwPort.Lock()
	cwPort.p, cwPort.name, cwPort.err = fl, "TESTCW", ""
	cwPort.Unlock()
	t.Cleanup(func() {
		cwStop()
		cwPortClose()
		cwPortOpen = oldOpen
		setRigOverride(nil)
		setConfig(func(c *Config) { c.Radio = oldR; c.CW.Port = oldPort })
		resetDriver()
	})
	return f, fl
}

func waitCWDone(t *testing.T) {
	t.Helper()
	for i := 0; i < 2000 && !cwAborted(); i++ {
		time.Sleep(5 * time.Millisecond)
	}
	if !cwAborted() {
		t.Fatal("CW nie zakończyło się")
	}
	time.Sleep(20 * time.Millisecond)
}

func TestCWDTRElements(t *testing.T) {
	got := cwElems(" E E")
	// spacja początkowa 7, E = kropka, odstęp między znakami 3, spacja słowa 7, E
	want := [][2]int{{0, 7}, {1, 1}, {0, 7}, {1, 1}}
	if len(got) != len(want) {
		t.Fatalf("odcinki %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("odcinki %v, oczekiwano %v", got, want)
		}
	}
	got = cwElems("AN") // A .- : 1,1,3 ; odstęp 3 ; N -. : 3,1,1
	want = [][2]int{{1, 1}, {0, 1}, {1, 3}, {0, 3}, {1, 3}, {0, 1}, {1, 1}}
	for i := range want {
		if i >= len(got) || got[i] != want[i] {
			t.Fatalf("AN: %v, oczekiwano %v", got, want)
		}
	}
}

func TestCWDTRTimingAndNoKM(t *testing.T) {
	for _, radio := range []string{"ftdx101d", "ftdx10"} {
		f, fl := dtrSetup(t, radio)
		if _, err := CWSend("EE", 20); err != nil { // dit 60 ms
			t.Fatal(err)
		}
		waitCWDone(t)
		for _, c := range f.frames() {
			if strings.HasPrefix(c, "KM") || strings.HasPrefix(c, "KY") || strings.HasPrefix(c, "BI") || strings.HasPrefix(c, "KS") || c == "TX1;" {
				t.Errorf("%s: niepotrzebna ramka %s", radio, c)
			}
		}
		fl.mu.Lock()
		ev := append([]fakeEv(nil), fl.ev...)
		fl.mu.Unlock()
		// E (on 1) 3 E (on 1) → zmiany: on, off, on, off
		var seq []fakeEv
		for _, e := range ev {
			if len(seq) == 0 || seq[len(seq)-1].on != e.on {
				seq = append(seq, e)
			}
		}
		for len(seq) > 0 && !seq[0].on {
			seq = seq[1:] // początkowe DTR OFF przy otwarciu portu
		}
		if len(seq) != 4 || !seq[0].on || seq[1].on || !seq[2].on || seq[3].on {
			t.Fatalf("%s: przebieg DTR %+v", radio, seq)
		}
		d1 := seq[1].t.Sub(seq[0].t)
		gap := seq[2].t.Sub(seq[1].t)
		if d1 < 45*time.Millisecond || d1 > 90*time.Millisecond || gap < 150*time.Millisecond || gap > 230*time.Millisecond {
			t.Errorf("%s: czasy kropka %v (60 ms), przerwa między znakami %v (180 ms)", radio, d1, gap)
		}
		if fl.last() {
			t.Errorf("%s: DTR został włączony po nadawaniu", radio)
		}
	}
}

func TestCWDTRAbortReleases(t *testing.T) {
	_, fl := dtrSetup(t, "ftdx101d")
	if _, err := CWSend("TEST TEST TEST", 10); err != nil {
		t.Fatal(err)
	}
	time.Sleep(150 * time.Millisecond)
	cwStop()
	time.Sleep(100 * time.Millisecond)
	if fl.last() {
		t.Fatal("STOP: DTR nie został puszczony")
	}
	n := len(fl.ev)
	time.Sleep(300 * time.Millisecond)
	fl.mu.Lock()
	defer fl.mu.Unlock()
	for _, e := range fl.ev[n:] {
		if e.on {
			t.Fatal("po STOP DTR znów włączony")
		}
	}
}

func TestCWDTRPortErrorReleases(t *testing.T) {
	_, fl := dtrSetup(t, "ftdx10")
	if _, err := CWSend("TTTT", 15); err != nil {
		t.Fatal(err)
	}
	time.Sleep(80 * time.Millisecond)
	fl.mu.Lock()
	fl.fail = true // port zniknął
	fl.mu.Unlock()
	waitCWDone(t)
	cwPortClose()
	if cwPortReady() {
		t.Fatal("port zamknięty, a uznany za gotowy")
	}
}

func TestCWDTRNoPortError(t *testing.T) {
	_, _ = dtrSetup(t, "ftdx101d")
	cwPortClose()
	setConfig(func(c *Config) { c.CW.Port = "" })
	if _, err := CWSend("TEST", 20); err == nil {
		t.Fatal("bez portu CW nadawanie powinno być odrzucone")
	}
}

func TestCWDTREXMapping(t *testing.T) {
	if !catAllowedSet("EX0201153;") {
		t.Fatal("EX0201153 powinno być dozwolone")
	}
	for id, want := range map[string]string{"ftdx101d": "EX0201153;", "ftdx10": "EX0201163;"} {
		d := newDriver(id)
		b, err := d.Encode("EX0201153;")
		if err != nil || string(b) != want {
			t.Errorf("%s: EX0201153 → %q (%v), oczekiwano %s", id, b, err, want)
		}
	}
}
