// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"strings"
	"testing"
	"time"
)

func TestDefaultModeConfHasNoPRAndFT8Is40W(t *testing.T) {
	for name, m := range map[string]map[string]string{
		"ft8":  defaultFT8Conf(),
		"sstv": defaultSSTVConf(),
		"cw":   defaultCWConf(),
	} {
		if _, ok := m["PR0"]; ok {
			t.Fatalf("%s: PR0 w conf", name)
		}
	}
	if defaultFT8Conf()["PC"] != "PC040" {
		t.Fatalf("FT8 moc: %s", defaultFT8Conf()["PC"])
	}
}

func TestStripPRKeysKeepsLevels(t *testing.T) {
	old := getConfig().Radio.Model
	defer func() { setConfig(func(c *Config) { c.Radio.Model = old }); resetDriver() }()
	setConfig(func(c *Config) { c.Radio.Model = "ftdx101d" }) // sTRXdr: PR0 usuwane tylko w FTDX101D
	resetDriver()
	m := stripPRKeys(map[string]string{"PR0": "PR01", "PL": "PL065", "MG": "MG040", "AO": "AO050", "PC": "PC070", "FA": "FA014250000"})
	if _, ok := m["PR0"]; ok {
		t.Fatal("PR0 nie usunięte")
	}
	if m["PL"] != "PL065" || m["MG"] != "MG040" || m["FA"] != "FA014250000" {
		t.Fatalf("%v", m)
	}
}

func TestSnapshotKeysAlwaysIncludeLevelsAndFA(t *testing.T) {
	r := snapshotKeys(defaultFT8Conf())
	want := map[string]bool{"MD0;": true, "PC;": true, "SH0;": true, "PL;": true, "MG;": true, "AO;": true, "FA;": true, "IS0;": true}
	got := map[string]bool{}
	for _, q := range r {
		got[q] = true
		if q == "PR0;" {
			t.Fatal("snapshot czyta PR0")
		}
	}
	for q := range want {
		if !got[q] {
			t.Fatalf("brak %s w %v", q, r)
		}
	}
}

func TestPlanOnEnterForAllModes(t *testing.T) {
	at := uint32(14100000)
	for mode, want := range map[string]uint32{"cw": 14030000, "ft8": 14074000, "psk31": 14070000, "js8": 14078000, "sstv": 14230000} {
		if g := PlanFreq(mode, at); g != want {
			t.Errorf("%s: %d, chcę %d", mode, g, want)
		}
	}
}

// 2.0.3: FT8/PSK31/SSTV wchodzą z PROC LEVEL 1 (PL001; PL000 radio odrzuca), CW bez zmian; stare conf z PL000 są podnoszone do PL001; PR nigdy.
func TestDigitalModesSetPL000(t *testing.T) {
	loadConfig()
	old, oldModes := getConfig().Radio.Model, getConfig().Modes
	defer func() { setConfig(func(c *Config) { c.Radio.Model, c.Modes = old, oldModes }); resetDriver() }()
	setConfig(func(c *Config) { c.Radio.Model = "ftdx101d" })
	resetDriver()
	setConfig(func(c *Config) {
		c.Modes.FT8Conf, c.Modes.SSTVConf, c.Modes.PSKConf = map[string]string{"MD0": "MD0C"}, nil, nil
	})
	for _, m := range []string{"ft8", "psk31", "sstv"} {
		c := modeConf(m)
		if c["PL"] != "PL001" {
			t.Errorf("%s: PL=%q", m, c["PL"])
		}
		for k := range c {
			if strings.HasPrefix(k, "PR") {
				t.Errorf("%s: klucz %s (PR nie wysyłamy)", m, k)
			}
		}
	}
	if _, ok := modeConf("cw")["PL"]; ok {
		t.Error("CW nie powinno ruszać PL")
	}
	if !catAllowedSet("PL001;") {
		t.Error("PL001 poza białą listą")
	}
	if catAllowedSet("PL000;") {
		t.Error("PL000 nie jest w oficjalnym zakresie 001–100")
	}
	// conf zapisane jako PL000 (2.0.1/2.0.2) muszą wejść jako PL001
	setConfig(func(c *Config) { c.Modes.FT8Conf = map[string]string{"MD0": "MD0C", "PL": "PL000"} })
	if modeConf("ft8")["PL"] != "PL001" {
		t.Errorf("stare PL000 w conf: %q", modeConf("ft8")["PL"])
	}
	if g := answerToSet("PL065"); g != "PL065;" { // przywrócenie zapisanego poziomu
		t.Errorf("przywrócenie PL: %q", g)
	}
	found := false
	for _, q := range snapshotKeys(modeConf("ft8")) {
		if q == "PL;" {
			found = true
		}
	}
	if !found {
		t.Error("snapshot nie czyta PL")
	}
}

// 2.0.1 FM 10 m: przy przywracaniu OS/CN/CT/EX010318 idą jeszcze w FM (przed MD0), potem MD0 i FA; PR nigdy.
func TestFMRestoreOrderAndAllowList(t *testing.T) {
	c := &Cat{port: &capPort{}, st: RigState{Width: -1}, ans: map[string]string{}, ansAt: map[string]time.Time{}, setAt: map[string]time.Time{}}
	c.Restore(map[string]string{"MD0": "MD02", "FA": "FA028600000", "OS0": "OS00", "CN00": "CN00012", "CT0": "CT00", "EX010318": "EX0103180100", "PC": "PC100"})
	pos := map[string]int{}
	for i, q := range c.queue {
		pos[q[:2]] = i
	}
	for _, k := range []string{"OS", "CN", "CT", "EX"} {
		if _, ok := pos[k]; !ok {
			t.Fatalf("brak %s w kolejce %v", k, c.queue)
		}
		if pos[k] > pos["MD"] {
			t.Errorf("%s po MD0: %v", k, c.queue)
		}
	}
	for _, q := range c.queue {
		if strings.HasPrefix(q, "PR") {
			t.Errorf("PR w kolejce: %s", q)
		}
	}
	if modeConf("fm")["MD0"] != "MD04" || len(modeConf("fm")) != 1 {
		t.Errorf("conf FM: %v", modeConf("fm"))
	}
}

func TestDigitalModuleKeepsPL001(t *testing.T) {
	setConfig(func(c *Config) { c.Modes.Active = "ft8" })
	t.Cleanup(func() {
		modeExitRestore.Store(false)
		setConfig(func(c *Config) { c.Modes.Active = "" })
	})
	p := &capPort{}
	c := &Cat{port: p, st: RigState{Width: -1}, ans: map[string]string{}, ansAt: map[string]time.Time{}, setAt: map[string]time.Time{}}
	if err := c.Set("PL060;"); err != nil {
		t.Fatal(err)
	}
	for _, q := range c.queue {
		if q == "PL060;" {
			t.Fatalf("w module FT8 wyszło PL060: %v", c.queue)
		}
	}
	if c.ans["PL"] != "PL001" {
		t.Fatalf("ans: %v queue=%v", c.ans, c.queue)
	}
	// odczyt PL060 z radia nie może nadpisać stanu ani zostać zaakceptowany
	c.handle("PL060")
	if c.ans["PL"] != "PL001" {
		t.Fatalf("handle nadpisał PL: %v", c.ans["PL"])
	}
	// przy wyjściu z modułu przywracamy zapisaną wartość
	modeExitRestore.Store(true)
	if err := c.Set("PL060;"); err != nil {
		t.Fatal(err)
	}
	ok := false
	for _, q := range c.queue {
		if q == "PL060;" {
			ok = true
		}
	}
	if !ok {
		t.Fatalf("przy wyjściu PL060 musi przejść: %v", c.queue)
	}
	for _, mode := range []string{"psk31", "sstv"} {
		modeExitRestore.Store(false)
		setConfig(func(c *Config) { c.Modes.Active = mode })
		c.queue = nil
		_ = c.Set("PL060;")
		for _, q := range c.queue {
			if q == "PL060;" {
				t.Fatalf("%s: wyszło PL060", mode)
			}
		}
	}
	if !holdDigitalPL0() {
		t.Fatal("holdDigitalPL0")
	}
	if !catCmdOKWhileKeyOn("PL001;") {
		t.Fatal("w module PL001 ma być dozwolone podczas TX")
	}
	if catCmdOKWhileKeyOn("PL000;") {
		t.Fatal("PL000 nie powinno iść podczas TX")
	}
}
