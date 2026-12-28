// SPDX-License-Identifier: GPL-3.0-only
// Okno powitalne: w każdej nowej wersji, odpowiedź obowiązuje w tej wersji; odpowiada tylko komputer przy radiu.
package main

import "testing"

func TestThanksAsk(t *testing.T) {
	for _, c := range []struct {
		v, answered string
		want        bool
	}{
		{"3.6.0", "", true}, {"3.6.0", "3.5", true}, {"3.6.0", "3.3.5", true}, // nowa instalacja i odpowiedzi ze starych wersji
		{"3.6.0", "3.6.0", false}, {"3.7.0", "3.6.0", true}, {"3.6.1", "3.6.0", true}, // każda wersja, parzysta też
		{"dev", "", false},
	} {
		if g := thanksAsk(c.v, c.answered); g != c.want {
			t.Errorf("wersja %s, odpowiedź w %q: %v", c.v, c.answered, g)
		}
	}
}

func TestThanksCfg(t *testing.T) {
	cfgMu.Lock()
	old := cfg
	cfg.Thanks = ""
	cfgMu.Unlock()
	defer func() { cfgMu.Lock(); cfg = old; cfgMu.Unlock() }()
	do := func(local bool, v string) string {
		handleCmdX(nil, &Client{Local: local}, &cmdMsg{Cmd: "thanksCfg", Value: v}, []byte("{}"))
		return getConfig().Thanks
	}
	if g := do(false, "no"); g != "" {
		t.Fatalf("telefon nie może odpowiedzieć: %q", g)
	}
	if g := do(true, "later"); g != "" {
		t.Fatalf("„później” nie jest zapisywane: %q", g)
	}
	want := Version
	if v := PublicConfig(true)["thanks"]; v != true {
		t.Fatalf("wersja %s: thanks = %v", Version, v)
	}
	if g := do(true, "no"); g != want {
		t.Fatalf("odpowiedź zapisuje wersję: %q", g)
	}
	if PublicConfig(true)["thanks"] != false {
		t.Fatal("po odpowiedzi nie pokazuj")
	}
	if _, ok := PublicConfig(false)["thanks"]; ok {
		t.Fatal("telefon nie dostaje pola thanks")
	}
}
