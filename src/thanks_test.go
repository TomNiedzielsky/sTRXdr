// SPDX-License-Identifier: GPL-3.0-only
// Odpowiedź na słowo od autora (web/thanks.js): zapisuje ją tylko komputer przy radiu i tylko „yes”/„no”;
// telefon nie dostaje pola „thanks”, więc niczego nie pokazuje.
package main

import "testing"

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
	if v, ok := PublicConfig(true)["thanks"]; !ok || v != "" {
		t.Fatalf("okno na komputerze ma dostać puste pole: %v %v", v, ok)
	}
	if g := do(true, "no"); g != "no" {
		t.Fatalf("nie = koniec: %q", g)
	}
	if _, ok := PublicConfig(false)["thanks"]; ok {
		t.Fatal("telefon nie dostaje pola thanks")
	}
}
