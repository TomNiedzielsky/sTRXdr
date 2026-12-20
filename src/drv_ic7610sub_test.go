// SPDX-License-Identifier: GPL-3.0-only
//
// IC-7610: przełącznik MAIN/SUB (3.2.0) – ramki zgodne z IC-7610 CI-V Reference Guide (29 01 …, 25 00/01, 26 01).
// Przy MAIN ramki bez zmian; przy SUB odpowiedzi bez przedrostka (aktywny odbiornik) pomijane.
package main

import (
	"fmt"
	"reflect"
	"testing"
)

func civ98(body string) []byte {
	return append(append([]byte{0xFE, 0xFE, 0x98, 0xE0}, hexb(body)...), 0xFD)
}
func civ98In(body string) []byte {
	return append(append([]byte{0xFE, 0xFE, 0xE0, 0x98}, hexb(body)...), 0xFD)
}

func TestIC7610SubEncode(t *testing.T) {
	defer rxSub.Store(false)
	d := newIcom(icProf7610, 0x98)
	enc := func(c string) string {
		b, err := d.Encode(c)
		if err != nil {
			return "ERR"
		}
		return fmt.Sprintf("% X", b)
	}
	frames := func(bodies ...string) string {
		var o []byte
		for _, b := range bodies {
			o = append(o, civ98(b)...)
		}
		return fmt.Sprintf("% X", o)
	}
	// MAIN: jak dotąd
	rxSub.Store(false)
	mainCases := map[string]string{
		"FA;": frames("03"), "SM0;": frames("15 02"), "RG0128;": frames("14 02 01 28"), "NB01;": frames("16 22 01"),
		"FA014200000;": frames("05 00 00 20 14 00"),
	}
	for c, w := range mainCases {
		if g := enc(c); g != w {
			t.Errorf("MAIN %s: %s, chcę %s", c, g, w)
		}
	}
	// SUB
	rxSub.Store(true)
	subCases := map[string]string{
		"FA;":          frames("25 01"),
		"FB;":          frames("25 00"),
		"FA014200000;": frames("25 01 00 00 20 14 00"),
		"FB007100000;": frames("25 00 00 00 10 07 00"),
		"MD0;":         frames("26 01"),
		"MD02;":        frames("26 01 01 00 01"), // USB, DATA OFF, FIL1
		"SM0;":         frames("29 01 15 02"),
		"RG0128;":      frames("29 01 14 02 01 28"),
		"AG0;":         frames("29 01 14 01"),
		"SQ0;":         frames("29 01 14 03"),
		"NB01;":        frames("29 01 16 22 01"),
		"NR0;":         frames("29 01 16 40"),
		"GT0;":         frames("29 01 16 12"),
		"PA01;":        frames("29 01 16 02 01"),
		"RA01;":        frames("29 01 11 06"),
		"SH0;":         frames("29 01 1A 03"),
		"PC050;":       frames("14 0A 01 28"), // moc: nie dotyczy odbiornika
		"TX1;":         frames("1C 00 01"),
		"OS01;":        "ERR",
	}
	for c, w := range subCases {
		if g := enc(c); g != w {
			t.Errorf("SUB %s: %s, chcę %s", c, g, w)
		}
	}
	// po SUB wraca zwykłe kodowanie (bez zaległego przedrostka)
	rxSub.Store(false)
	if g := enc("SM0;"); g != frames("15 02") {
		t.Errorf("po SUB: %s", g)
	}
}

func TestIC7610SubDecode(t *testing.T) {
	defer rxSub.Store(false)
	d := newIcom(icProf7610, 0x98)
	rxSub.Store(true)
	in := func(bodies ...string) []string {
		var b []byte
		for _, x := range bodies {
			b = append(b, civ98In(x)...)
		}
		return decodeAll(d, b)
	}
	cases := []struct {
		in   []string
		want []string
	}{
		{[]string{"25 01 00 00 20 14 00"}, []string{"FA014200000"}},
		{[]string{"25 00 00 00 10 07 00"}, []string{"FB007100000"}},
		{[]string{"26 01 01 00 01"}, []string{"MD02"}},
		{[]string{"29 01 15 02 01 20"}, []string{"SM0130"}},
		{[]string{"29 01 16 22 01"}, []string{"NB01"}},
		{[]string{"29 00 15 02 01 20"}, nil},                // MAIN przez 29 – pomiń
		{[]string{"15 02 00 00", "00 00 00 10 07 00"}, nil}, // aktywny odbiornik bez przedrostka – pomiń
		{[]string{"03 00 00 10 07 00", "04 01 01"}, nil},    // częstotliwość/emisja aktywnego – pomiń
		{[]string{"FB"}, nil},                               // OK bez przedrostka (s. 15)
		{[]string{"14 0A 01 28"}, []string{"PC050"}},        // moc bez zmian
	}
	for _, c := range cases {
		if g := in(c.in...); !reflect.DeepEqual(g, c.want) {
			t.Errorf("SUB %v → %v, chcę %v", c.in, g, c.want)
		}
	}
	// MAIN: bez zmian (03 → FA, 25 01 → FB)
	rxSub.Store(false)
	if g := in("03 00 00 10 07 00", "25 01 00 00 20 14 00", "15 02 01 20"); !reflect.DeepEqual(g, []string{"FA007100000", "FB014200000", "SM0130"}) {
		t.Errorf("MAIN: %v", g)
	}
}

// Tylko IC-7610 i FTDX101D mają przełącznik; IC-7300 w trybie „SUB” (stan z innego radia) się nie zmienia.
func TestIC7610SubOnlyModel(t *testing.T) {
	defer rxSub.Store(false)
	if !subModel("ic7610") || !subModel("ftdx101d") || subModel("ic7300") || subModel("ft710") {
		t.Fatal("subModel")
	}
	rxSub.Store(true)
	d := newIcom(icProf7300, 0x94)
	if b, _ := d.Encode("SM0;"); string(b) != string(civ("15 02")) {
		t.Fatalf("IC-7300 przy rxSub: % X", b)
	}
}
