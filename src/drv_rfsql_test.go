// SPDX-License-Identifier: GPL-3.0-only
//
// 3.2.0: RF GAIN i SQL radia (suwaki w zakładce AUDIO). Kanon FT-710 (CAT 2306-C): RG0 000–255, SQ0 000–100.
// Zakresy innych radiów z instrukcji producentów: FTDX101/FTDX10 jak FT-710, FTDX3000 SQ 000–255,
// FT-891 RG 000–030, Icom 14 02 / 14 03 0000–0255, Hamlib poziomy RF / SQL 0–1.
package main

import (
	"slices"
	"strings"
	"testing"
	"time"
)

func TestRFSQLCatRules(t *testing.T) {
	for _, s := range []string{"RG0;", "RG0000;", "RG0128;", "RG0255;", "SQ0;", "SQ0000;", "SQ0050;", "SQ0100;"} {
		if !catAllowedSet(s) {
			t.Errorf("%s ma być dozwolone", s)
		}
	}
	for _, s := range []string{"RG0256;", "RG0300;", "RG1128;", "SQ0101;", "SQ0255;", "SQ1050;", "RG012;"} {
		if catAllowedSet(s) {
			t.Errorf("%s poza instrukcją CAT – ma być zablokowane", s)
		}
	}
	if !slices.Contains(pollSlow, "RG0;") || !slices.Contains(pollSlow, "SQ0;") {
		t.Fatal("RG0; i SQ0; mają być odpytywane (suwak idzie za pokrętłem radia)")
	}
	if ansKey("RG0128") != "RG0" || ansKey("SQ0050") != "SQ0" {
		t.Fatal("klucz odpowiedzi RG0/SQ0 (ochrona suwaka przed cofaniem)")
	}
}

func TestRFSQLYaesu(t *testing.T) {
	// FT-710, FTDX101D, FTDX10: format jak kanon – bez zmian
	for _, id := range []string{"ft710", "ftdx101d", "ftdx10"} {
		d := newDriver(id)
		checkEnc(t, d, 0, []encCase{{"RG0;", "RG0;"}, {"RG0200;", "RG0200;"}, {"SQ0;", "SQ0;"}, {"SQ0040;", "SQ0040;"}})
		if out := decodeAll(d, []byte("RG0200;SQ0040;")); !slices.Equal(out, []string{"RG0200", "SQ0040"}) {
			t.Errorf("%s: odpowiedź %v", id, out)
		}
	}
	// FTDX3000: SQ 000–255
	d := newDriver("ftdx3000")
	checkEnc(t, d, 0, []encCase{{"SQ0;", "SQ0;"}, {"SQ0100;", "SQ0255;"}, {"SQ0050;", "SQ0128;"}, {"SQ0000;", "SQ0000;"},
		{"RG0200;", "RG0200;"}})
	if out := decodeAll(d, []byte("SQ0255;SQ0128;RG0200;")); !slices.Equal(out, []string{"SQ0100", "SQ0050", "RG0200"}) {
		t.Errorf("FTDX3000: odpowiedź %v", out)
	}
	// FT-891: RG 000–030
	d = newDriver("ft891")
	checkEnc(t, d, 0, []encCase{{"RG0;", "RG0;"}, {"RG0255;", "RG0030;"}, {"RG0128;", "RG0015;"}, {"RG0000;", "RG0000;"},
		{"SQ0040;", "SQ0040;"}})
	if out := decodeAll(d, []byte("RG0030;RG0015;SQ0040;")); !slices.Equal(out, []string{"RG0255", "RG0128", "SQ0040"}) {
		t.Errorf("FT-891: odpowiedź %v", out)
	}
}

func TestRFSQLFTDX101Sub(t *testing.T) {
	rxSub.Store(true)
	defer rxSub.Store(false)
	d := newDriver("ftdx101d")
	checkEnc(t, d, 0, []encCase{{"RG0100;", "RG1100;"}, {"SQ0;", "SQ1;"}})
}

func TestRFSQLIcom(t *testing.T) {
	for _, id := range []string{"ic7300", "ic7300mk2", "ic7610"} {
		d := newDriver(id)
		a := d.(*ic7300Drv).addr
		checkEnc(t, d, a, []encCase{{"RG0;", "14 02"}, {"RG0255;", "14 02 02 55"}, {"RG0128;", "14 02 01 28"},
			{"SQ0;", "14 03"}, {"SQ0100;", "14 03 02 55"}, {"SQ0050;", "14 03 01 28"}, {"SQ0000;", "14 03 00 00"}})
		in := append(civInA(a, "14 02 01 28"), civInA(a, "14 03 02 55")...)
		if out := decodeAll(d, in); !slices.Equal(out, []string{"RG0128", "SQ0100"}) {
			t.Errorf("%s: odpowiedź %v", id, out)
		}
	}
}

func TestRFSQLHamlib(t *testing.T) {
	for in, want := range map[string]string{"RG0;": "+l RF", "SQ0;": "+l SQL", "RG0255;": "+L RF 1.000",
		"SQ0050;": "+L SQL 0.500", "RG0000;": "+L RF 0.000"} {
		if l, ok := hamlibLine(in); !ok || l != want {
			t.Errorf("%s → %q, oczekiwano %q", in, l, want)
		}
	}
	for _, c := range []struct{ hdr, v, want string }{
		{"get_level: RF", "0.5", "RG0128"}, {"get_level: SQL", "0.25", "SQ0025"}, {"get_level: SQL", "1.2", "SQ0100"},
	} {
		if got := hamlibAnswer(c.hdr, []string{c.v}, false); got != c.want {
			t.Errorf("%s %s → %q, oczekiwano %q", c.hdr, c.v, got, c.want)
		}
	}
}

// Decyzja Tomka 18.12: RF GAIN / SQL poza kopią ustawień radia (eksport/import) i poza przywracaniem po module.
func TestRFSQLNotInBackupOrRestore(t *testing.T) {
	for _, r := range backupReads() {
		if r == "RG0;" || r == "SQ0;" {
			t.Fatalf("%s w kopii ustawień radia", r)
		}
	}
	c := &Cat{port: &capPort{}, st: RigState{Width: -1}, ans: map[string]string{}, ansAt: map[string]time.Time{}, setAt: map[string]time.Time{}}
	c.Restore(map[string]string{"RG0": "RG0010", "SQ0": "SQ0100", "NB0": "NB01"})
	for _, q := range c.queue {
		if strings.HasPrefix(q, "RG") || strings.HasPrefix(q, "SQ") {
			t.Errorf("przywracanie wysłało %s", q)
		}
	}
	if len(c.queue) == 0 {
		t.Fatal("reszta ustawień (NB0) ma się przywracać")
	}
}
