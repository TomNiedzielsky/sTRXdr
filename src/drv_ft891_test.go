package main

// Testy profilu FT-891 (beta) według „FT-891 CAT Operation Reference Book” (docs/FT-891.md).

import (
	"slices"
	"testing"
)

func TestFT891Profile(t *testing.T) {
	if !slices.Contains(radioIDs, "ft891") || !betaRadio("ft891") {
		t.Fatal("FT-891 ma być na liście radiów jako beta")
	}
	d := newDriver("ft891")
	c := d.Caps()
	if d.ID() != "ft891" || c.Scope != "" || !slices.Contains(c.IDs, "0650") || c.Modes != "123456789BCD" {
		t.Fatal("FT-891: ID 0650, MD 1–9 B C D, bez widma", d.ID(), c.Scope, c.IDs, c.Modes)
	}
	if len(c.Pre) != 2 || len(c.Att) != 2 || c.Has["width"] || c.Has["shift"] || c.Has["clar"] || c.Has["ftx"] || c.Has["psk"] {
		t.Fatal("FT-891: IPO/AMP, ATT wł./wył., bez WIDTH/SHIFT/CLAR/FT/PSK", c.Pre, c.Att, c.Has)
	}
	// Komendy z formatem jak w FT-710 – wysyłane bez zmian (FA 9 cyfr).
	checkEnc(t, d, 0, []encCase{
		{"FA014074000;", "FA014074000;"}, {"FB007074000;", "FB007074000;"}, {"MD0C;", "MD0C;"}, {"TX1;", "TX1;"},
		{"SM0;", "SM0;"}, {"RM6;", "RM6;"}, {"PC050;", "PC050;"}, {"PA01;", "PA01;"}, {"RA01;", "RA01;"},
		{"NB01;", "NB01;"}, {"NA01;", "NA01;"}, {"GT01;", "GT01;"}, {"AG0128;", "AG0128;"}, {"AC003;", "AC002;"},
		{"BS05;", "BS05;"}, {"ID;", "ID;"},
	})
	// Zablokowane: inny format/zakres w FT-891 albo brak w radiu. CF000 w FT-891 WYŁĄCZA klarifajer (zamiast odczytu).
	for _, s := range []string{"CF000;", "CF001+0100;", "SH0;", "SH0010;", "IS0;", "SD;", "PR0;", "PR01;", "RG0100;",
		"MD0A;", "MD0E;", "RM8;", "RM9;", "RA02;", "PA02;", "BS02;", "FT1;", "VS;", "FN;", "AO;", "SS05;", "KY01;",
		"EX010111050;", "PC120;"} {
		if b, err := d.Encode(s); err == nil {
			t.Errorf("FT-891: %q nie może iść do radia (wysłano %q)", s, b)
		}
	}
}
