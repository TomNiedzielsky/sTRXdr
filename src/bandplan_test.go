// SPDX-License-Identifier: GPL-3.0-only
package main

import "testing"

func TestBandOfR1AndPlanFreq(t *testing.T) {
	if BandOfR1(7074000) != "40" || BandOfR1(14074000) != "20" {
		t.Fatal(BandOfR1(7074000), BandOfR1(14074000))
	}
	if PlanFreq("ft8", 7150000) != 7074000 {
		t.Fatalf("FT8 40 m: %d", PlanFreq("ft8", 7150000))
	}
	if PlanFreq("cw", 14100000) != 14030000 {
		t.Fatalf("CW 20 m: %d", PlanFreq("cw", 14100000))
	}
	if PlanFreq("sstv", 14200000) != 14230000 {
		t.Fatal(PlanFreq("sstv", 14200000))
	}
	if PlanFreq("psk31", 14020000) != 14070000 || PlanFreq("js8", 14020000) != 14078000 {
		t.Fatal("psk/js8")
	}
	if PlanFreq("ft8", 123456) != 0 {
		t.Fatal("poza pasmem")
	}
	for _, m := range []string{"cw", "ft8", "js8", "psk31", "sstv"} {
		if ModeFreqR1[m] == nil || len(ModeFreqR1[m]) == 0 {
			t.Fatalf("brak tabeli %s", m)
		}
	}
}
