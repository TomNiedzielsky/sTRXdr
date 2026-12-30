// SPDX-License-Identifier: GPL-3.0-only
// Hamlib 3.1.0: moc maksymalna radia z rigctld (radio 200 W i 10 W) oraz komunikat, gdy radio odrzuci PTT.
package main

import (
	"testing"
	"time"
)

func TestHamlibPowerMax(t *testing.T) {
	d := &hamlibDrv{}
	d.Reset()
	defer d.Reset()
	if string(d.Init()) != hamlibPowerQ+hamlibCapsQ || hamlibMaxW() != 100 {
		t.Fatalf("start: init %q, moc %d", d.Init(), hamlibMaxW())
	}
	dec := func(s string) { d.Decode([]byte(s), func(string) {}) }
	enc := func(c string) string { b, _ := d.Encode(c); return string(b) }
	dec("power2mW: 1.0 14200000 USB\nPower mW: 200000\nRPRT 0\n") // radio 200 W (np. FTDX101MP)
	if hamlibMaxW() != 200 || d.Caps().MaxW != 200 {
		t.Fatalf("moc maks. %d, caps %d", hamlibMaxW(), d.Caps().MaxW)
	}
	if e := enc("PC100;"); e != "+L RFPOWER 0.500\n" {
		t.Fatalf("100 W przy radiu 200 W: %q", e)
	}
	if a := hamlibAnswer("get_level: RFPOWER", []string{"0.5"}, false); a != "PC100" {
		t.Fatalf("odczyt 0,5 przy 200 W: %q", a)
	}
	dec("power2mW: 1.0 14200000 USB\nPower mW: 10000\nRPRT 0\n") // radio 10 W
	if d.Supports("PC050;") || enc("PC010;") != "+L RFPOWER 1.000\n" {
		t.Fatalf("radio 10 W: 50 W ma być odrzucone, 10 W = pełna moc (%q)", enc("PC010;"))
	}
	if a := hamlibAnswer("get_level: RFPOWER", []string{"0.5"}, false); a != "PC005" {
		t.Fatalf("odczyt 0,5 przy 10 W: %q", a)
	}
	d.Reset()
	dec("power2mW: 1.0 14200000 USB\nRPRT -4\n") // rigctld bez tej funkcji – zostaje 100 W
	if hamlibMaxW() != 100 || enc("PC040;") != "+L RFPOWER 0.400\n" {
		t.Fatalf("bez odpowiedzi: %d %q", hamlibMaxW(), enc("PC040;"))
	}
}

func TestHamlibPTTRejectedNotify(t *testing.T) {
	got := make(chan string, 2)
	old := hamlibNotify
	hamlibNotify = func(code, detail string) { got <- code + " " + detail }
	defer func() { hamlibNotify = old }()
	d := &hamlibDrv{}
	d.Decode([]byte("set_ptt: 0\nRPRT -1\nset_ptt: 1\nRPRT -1\n"), func(string) {})
	select {
	case s := <-got:
		if s != "hl_ptt_err -1" {
			t.Fatalf("komunikat %q", s)
		}
	case <-time.After(time.Second):
		t.Fatal("brak komunikatu o odrzuconym PTT")
	}
	select {
	case s := <-got:
		t.Fatalf("komunikat także przy wyłączaniu PTT: %q", s)
	case <-time.After(100 * time.Millisecond):
	}
}
