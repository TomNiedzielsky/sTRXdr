// SPDX-License-Identifier: GPL-3.0-only
// Pierwszy start: bez wybranego radia program nie szuka bibliotek FTDI; istniejące ustawienia działają bez zmian.
package main

import (
	"os"
	"testing"
	"time"
)

func pickRadioEnv(t *testing.T) {
	old := getConfig()
	oldDir := dataDirOverride
	dataDirOverride = t.TempDir()
	t.Cleanup(func() {
		dataDirOverride = oldDir
		cfgMu.Lock()
		cfg = old
		cfgMu.Unlock()
		resetDriver()
	})
}

func TestPickRadioFreshInstall(t *testing.T) {
	pickRadioEnv(t)
	loadConfig()
	if _, ok := scopeSource().(PickRadioSource); !ok {
		t.Fatalf("nowa instalacja: źródło %T, chcę prośby o wybór radia", scopeSource())
	}
	loadConfig() // ponowny start bez wyboru radia: dalej prosi
	if !getConfig().RadioAsk {
		t.Fatal("po ponownym starcie program zapomniał, że radio jest niewybrane")
	}
	r := getConfig().Radio
	applyRadioCfg(nil, r) // „Zapisz i zastosuj” z FT-710 (to samo radio co domyślne)
	if _, ok := scopeSource().(RadioSource); !ok {
		t.Fatalf("po wyborze FT-710: źródło %T", scopeSource())
	}
	setConfig(func(c *Config) { c.RadioAsk = true })
	r.Model = "ic7300"
	applyRadioCfg(nil, r)
	loadConfig()
	if _, ok := scopeSource().(ICScopeSource); !ok {
		t.Fatalf("po wyborze IC-7300: źródło %T", scopeSource())
	}
}

func TestPickRadioExistingSettings(t *testing.T) {
	pickRadioEnv(t)
	if err := os.WriteFile(cfgPath(), []byte(`{"v2":true,"radio":{"model":"ft710","civAddr":148,"scope":"builtin"}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	loadConfig()
	if _, ok := scopeSource().(RadioSource); !ok {
		t.Fatalf("istniejące ustawienia FT-710: źródło %T", scopeSource())
	}
}

func TestPickRadioProfileAndCAT(t *testing.T) {
	pickRadioEnv(t)
	c := defaultConfig()
	rigProfSave(&c, "A")
	c.RadioAsk = true
	if e := rigProfUse(&c, "A"); e != "" || c.RadioAsk {
		t.Fatalf("profil: %q, RadioAsk=%v", e, c.RadioAsk)
	}
	loadConfig()
	if !defaultRadioAnswers(true, "0800") || defaultRadioAnswers(true, "0681") || defaultRadioAnswers(true, "") || defaultRadioAnswers(false, "0800") {
		t.Fatal("rozpoznanie FT-710 po odpowiedzi ID")
	}
}

// Na CAT odpowiada FT-710: prośba znika sama i rusza źródło widma z ustawień.
func TestPickRadioCATConfirms(t *testing.T) {
	pickRadioEnv(t)
	loadConfig()
	setConfig(func(c *Config) { c.Radio.Scope = "none" }) // w teście bez bibliotek FTDI
	h := NewHub()
	set := func(on bool, id string) {
		cat.mu.Lock()
		cat.st.Connected, cat.st.ID = on, id
		cat.mu.Unlock()
	}
	old := cat.State()
	t.Cleanup(func() { set(old.Connected, old.ID) })
	code := func() string { h.mu.Lock(); defer h.mu.Unlock(); return h.st.Code }
	wait := func(want string) {
		t.Helper()
		for i := 0; i < 60 && code() != want; i++ {
			time.Sleep(50 * time.Millisecond)
		}
		if code() != want {
			t.Fatalf("stan %q, chcę %q", code(), want)
		}
	}
	set(true, "0681") // inne radio: dalej prośba
	h.StartSource(scopeSource())
	wait("pick_radio")
	time.Sleep(700 * time.Millisecond)
	wait("pick_radio")
	set(true, "0800")
	wait("none")
	if getConfig().RadioAsk {
		t.Fatal("wybór niezapisany")
	}
}
