package main

import (
	"testing"
	"time"
)

func TestRealSourceIncludesSweepSDRNone(t *testing.T) {
	for _, n := range []string{"radio", "icscope", "sdr", "sweep", "none"} {
		if !realSource(n) {
			t.Errorf("realSource(%q) = false, chcemy true", n)
		}
		if isSimSource(n) {
			t.Errorf("isSimSource(%q) = true, chcemy false", n)
		}
	}
	if realSource("replay") || !isSimSource("replay") || isSimSource("demo") {
		t.Error("replay = symulacja, demo nie istnieje (2.0.0)")
	}
}

// FTDX101D nie ma widma po USB: builtin → none (sweep tylko po świadomym wyborze; 1.0.1 przestrajał VFO). Nigdy DemoSource na Windows.
func TestScopeSourceNotDemoForFTDX101D(t *testing.T) {
	oldM, oldS := getConfig().Radio.Model, getConfig().Radio.Scope
	defer setConfig(func(c *Config) { c.Radio.Model = oldM; c.Radio.Scope = oldS })

	setConfig(func(c *Config) { c.RadioAsk = false }) // radio wybrane (wcześniejszy test mógł zostawić stan nowej instalacji)
	setConfig(func(c *Config) { c.Radio.Model = "ftdx101d"; c.Radio.Scope = "builtin" })
	if got := getConfig().Radio.Scope; got != "none" {
		t.Fatalf("normalizeRadio: FTDX101D builtin → %q, chcemy none", got)
	}
	if n := scopeSource().Name(); n == "demo" {
		t.Fatalf("scopeSource() dla FTDX101D = demo — ma być none/sdr/sweep")
	} else if n != "none" {
		t.Fatalf("scopeSource() dla FTDX101D builtin = %q, chcemy none", n)
	}

	// zapis z 1.0.0/1.0.1 (sweep bez zgody) → none; sweep dopiero z SweepOK
	setConfig(func(c *Config) { c.Radio.Model = "ftdx101d"; c.Radio.Scope = "sweep"; c.Radio.SweepOK = false })
	if got := getConfig().Radio.Scope; got != "none" {
		t.Fatalf("sweep bez SweepOK → %q, chcemy none", got)
	}
	setConfig(func(c *Config) { c.Radio.Scope = "sweep"; c.Radio.SweepOK = true })
	if got := getConfig().Radio.Scope; got != "sweep" {
		t.Fatalf("sweep ze zgodą → %q", got)
	}
	old := getConfig()
	t.Cleanup(func() { setConfig(func(c *Config) { *c = old }) })
	setConfig(func(c *Config) { c.Radio.Model = "ftdx101d"; c.Radio.Scope = "none"; c.Radio.SweepOK = false })
	if n := scopeSource().Name(); n != "none" {
		t.Fatalf("scopeSource() none = %q", n)
	}
	setConfig(func(c *Config) { c.Radio.Model = "ftdx101d"; c.Radio.Scope = "sdr" })
	if n := scopeSource().Name(); n != "sdr" {
		t.Fatalf("scopeSource() sdr = %q", n)
	}
}

// 2.0.0: DEMO usunięte – start zawsze ze źródła z ustawień, FTDX101D bez SDR = none.
func TestStartSourceNoDemo(t *testing.T) {
	oldM, oldS := getConfig().Radio.Model, getConfig().Radio.Scope
	defer setConfig(func(c *Config) { c.Radio.Model = oldM; c.Radio.Scope = oldS })
	setConfig(func(c *Config) { c.Radio.Model = "ftdx101d"; c.Radio.Scope = "builtin" })
	if n := scopeSource().Name(); n != "none" {
		t.Fatalf("FTDX101D builtin = %q, chcemy none", n)
	}
	if isSimSource("demo") || !isSimSource("replay") {
		t.Fatal("isSimSource: tylko replay")
	}
}

// 1.0.6: przy widmie none częstotliwość i S-metr z CAT są w statusie (UI nie potrzebuje ramek widma).
func TestSnapshotFAAndSMWithScopeNone(t *testing.T) {
	old := getConfig()
	setConfig(func(c *Config) { c.Radio.Model = "ftdx101d"; c.Radio.Scope = "none"; c.Radio.SweepOK = false })
	if n := scopeSource().Name(); n != "none" {
		t.Fatalf("źródło=%q", n)
	}
	cat.mu.Lock()
	cat.st = RigState{Src: "cat", Connected: true, FA: 28244100, FB: 3718100, SM: 2, SMSub: 103, VS: 1, MD: "2"}
	cat.lastRx = time.Now()
	cat.mu.Unlock()
	t.Cleanup(func() {
		cat.mu.Lock()
		cat.st = RigState{Src: "cat", SM: -1, SMSub: -1, VS: -1}
		cat.lastRx = time.Time{}
		cat.mu.Unlock()
		setConfig(func(c *Config) { *c = old })
		resetDriver()
	})
	h := NewHub()
	st := h.Snapshot()
	if !st.Rig.Connected || st.Rig.FA != 28244100 {
		t.Fatalf("FA nie doszło do statusu: %+v", st.Rig)
	}
	if st.Rig.VS != 1 || st.Rig.SM != 2 {
		t.Fatalf("S-metr przy VS=1 ma zostać MAIN=2 (SM=%d VS=%d)", st.Rig.SM, st.Rig.VS)
	}
}
