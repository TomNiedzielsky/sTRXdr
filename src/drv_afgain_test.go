// SPDX-License-Identifier: GPL-3.0-only
//
// 3.2.0: głośność radia (AF GAIN) – suwaki w panelu „Odbiornik (radio)”. Kanon AG P1 P2: P1 0 MAIN / 1 SUB,
// P2 000–255 (instrukcje CAT FT-710, FTDX101, FT-891: AG). SUB (AG1) tylko FTDX101D. Icom 14 01 0000–0255,
// Hamlib poziom AF 0–1.
package main

import (
	"slices"
	"strings"
	"testing"
	"time"
)

func TestAFGainCatRules(t *testing.T) {
	for _, s := range []string{"AG0;", "AG1;", "AG0000;", "AG0128;", "AG1255;"} {
		if !catAllowedSet(s) {
			t.Errorf("%s ma być dozwolone", s)
		}
	}
	for _, s := range []string{"AG0256;", "AG2100;", "AG012;", "AG;"} {
		if catAllowedSet(s) {
			t.Errorf("%s poza instrukcją CAT – ma być zablokowane", s)
		}
	}
	if !slices.Contains(pollMid, "AG0;") || !slices.Contains(pollMid, "AG1;") {
		t.Fatal("AG0;/AG1; mają być odpytywane (suwak idzie za pokrętłem radia)")
	}
	if ansKey("AG0128") != "AG0" || ansKey("AG1050") != "AG1" {
		t.Fatal("osobne klucze odpowiedzi MAIN i SUB")
	}
}

func TestAFGainYaesu(t *testing.T) {
	for _, id := range []string{"ft710", "ftdx101d", "ftdx10", "ftdx3000", "ft891"} {
		d := newDriver(id)
		checkEnc(t, d, 0, []encCase{{"AG0;", "AG0;"}, {"AG0200;", "AG0200;"}})
		if out := decodeAll(d, []byte("AG0200;")); !slices.Equal(out, []string{"AG0200"}) {
			t.Errorf("%s: odpowiedź %v", id, out)
		}
	}
	// SUB tylko w radiach z odbiornikiem SUB
	for _, id := range []string{"ftdx101d"} {
		checkEnc(t, newDriver(id), 0, []encCase{{"AG1;", "AG1;"}, {"AG1050;", "AG1050;"}})
	}
	for _, id := range []string{"ft710", "ftdx10", "ftdx3000", "ft891"} {
		checkUnsup(t, newDriver(id), "AG1;", "AG1100;")
	}
}

// Przycisk MAIN/SUB w programie nie zmienia, którą głośnością steruje dany suwak.
func TestAFGainFTDX101SubMode(t *testing.T) {
	rxSub.Store(true)
	defer rxSub.Store(false)
	d := newDriver("ftdx101d")
	checkEnc(t, d, 0, []encCase{{"AG0100;", "AG0100;"}, {"AG1030;", "AG1030;"}, {"RG0100;", "RG1100;"}})
	if out := decodeAll(d, []byte("AG0100;AG1030;")); !slices.Equal(out, []string{"AG0100", "AG1030"}) {
		t.Errorf("odpowiedź w trybie SUB: %v", out)
	}
}

func TestAFGainIcom(t *testing.T) {
	for _, id := range []string{"ic7300", "ic7300mk2", "ic7610"} {
		d := newDriver(id)
		a := d.(*ic7300Drv).addr
		checkEnc(t, d, a, []encCase{{"AG0;", "14 01"}, {"AG0255;", "14 01 02 55"}, {"AG0128;", "14 01 01 28"}})
		if out := decodeAll(d, civInA(a, "14 01 01 28")); !slices.Equal(out, []string{"AG0128"}) {
			t.Errorf("%s: odpowiedź %v", id, out)
		}
		checkUnsup(t, d, "AG1;", "AG1100;")
	}
}

func TestAFGainHamlib(t *testing.T) {
	for in, want := range map[string]string{"AG0;": "+l AF", "AG0255;": "+L AF 1.000", "AG0000;": "+L AF 0.000"} {
		if l, ok := hamlibLine(in); !ok || l != want {
			t.Errorf("%s → %q, oczekiwano %q", in, l, want)
		}
	}
	if _, ok := hamlibLine("AG1;"); ok {
		t.Error("AG1 (SUB) nie idzie do rigctld")
	}
	if got := hamlibAnswer("get_level: AF", []string{"0.5"}, false); got != "AG0128" {
		t.Errorf("get_level AF → %q", got)
	}
}

// Głośność to ustawienie użytkownika: poza kopią ustawień radia i przywracaniem po module.
func TestAFGainNotInBackupOrRestore(t *testing.T) {
	for _, r := range backupReads() {
		if strings.HasPrefix(r, "AG") {
			t.Fatalf("%s w kopii ustawień radia", r)
		}
	}
	c := &Cat{port: &capPort{}, st: RigState{Width: -1}, ans: map[string]string{}, ansAt: map[string]time.Time{}, setAt: map[string]time.Time{}}
	c.Restore(map[string]string{"AG0": "AG0000", "AG1": "AG1000", "NB0": "NB01"})
	for _, q := range c.queue {
		if strings.HasPrefix(q, "AG") {
			t.Errorf("przywracanie wysłało %s", q)
		}
	}
}

// 3.1.1 (zgłoszenie Tomka): suwak AF nie szedł za pokrętłem radia – odczyt był w pollSlow (~10 s).
// Teraz w pollMid: każdy odczyt co najwyżej ~2,5 s (pozycja pollMid co 6. cykl po 55 ms).
// 19.12 (decyzja Tomka): RF GAIN / SQL wyrzucone – program ich nie czyta i nie ustawia (jedna gałka RF/SQL w wielu radiach).
func TestKnobPollFast(t *testing.T) {
	for _, c := range []string{"RG0;", "SQ0;"} {
		if slices.Contains(pollSlow, c) || slices.Contains(pollMid, c) || slices.Contains(backupReads(), c) {
			t.Errorf("%s nie może być odpytywane", c)
		}
	}
	for _, s := range []string{"RG0100;", "SQ0050;", "RG0;", "SQ0;"} {
		if catAllowedSet(s) {
			t.Errorf("%s – RF GAIN / SQL nie mogą iść do radia", s)
		}
	}
	for _, c := range []string{"AG0;", "AG1;"} {
		if slices.Contains(pollSlow, c) || !slices.Contains(pollMid, c) {
			t.Errorf("%s ma być w pollMid (szybko), nie w pollSlow", c)
		}
	}
	if per := time.Duration(len(pollMid)*6) * 55 * time.Millisecond; per > 2500*time.Millisecond {
		t.Errorf("odczyt pokrętła co %v – za rzadko", per)
	}
}
