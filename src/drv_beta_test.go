// SPDX-License-Identifier: GPL-3.0-only
// 2.2.2: profile beta FTDX10, FTDX3000, IC-7300MK2, IC-7610 (ramki wg oficjalnych instrukcji CAT / CI-V Reference Guide)
// + jawna regresja: FT-710, FTDX101D, IC-7300 bez zmian bajt w bajt.
package main

import (
	"bytes"
	"slices"
	"strings"
	"testing"
)

func civA(a byte, body string) []byte {
	return append(append([]byte{0xFE, 0xFE, a, 0xE0}, hexb(body)...), 0xFD)
}
func civInA(a byte, body string) []byte {
	return append(append([]byte{0xFE, 0xFE, 0xE0, a}, hexb(body)...), 0xFD)
}

type encCase struct{ in, want string }

// checkEnc: Icom – want to treść ramek CI-V rozdzielona „|”; Yaesu – dosłowny tekst.
func checkEnc(t *testing.T, d Driver, civAddr byte, cases []encCase) {
	t.Helper()
	for _, c := range cases {
		b, err := d.Encode(c.in)
		var want []byte
		if civAddr != 0 {
			for _, f := range strings.Split(c.want, "|") {
				want = append(want, civA(civAddr, f)...)
			}
		} else {
			want = []byte(c.want)
		}
		if err != nil || !bytes.Equal(b, want) {
			t.Errorf("%s %s → % X (%v), oczekiwano % X", d.ID(), c.in, b, err, want)
		}
	}
}

func checkUnsup(t *testing.T, d Driver, cmds ...string) {
	t.Helper()
	for _, c := range cmds {
		if b, err := d.Encode(c); err != errUnsupported || d.Supports(c) {
			t.Errorf("%s: %s powinno być pominięte (% X)", d.ID(), c, b)
		}
	}
}

// wspólne dla wszystkich transceiverów CI-V: strojenie, PTT, S-metr/SWR/PO, tryb
var civCommon = []encCase{
	{"FA014074000;", "05 00 40 07 14 00"}, {"FA;", "03"}, {"TX1;", "1C 00 01"}, {"TX0;", "1C 00 00"},
	{"SM0;", "15 02"}, {"RM6;", "15 12"}, {"PC100;", "14 0A 02 55"}, {"RA00;", "11 00"},
	{"MD03;", "06 03 01|1A 06 00 00"}, {"MD0C;", "06 01 01|1A 06 01 01"}, {"SV;", "07 B0"},
}

func TestIC7300MK2Profile(t *testing.T) {
	const a = 0xB6
	d := newIcom(icProfs["ic7300mk2"], a)
	if d.ID() != "ic7300mk2" || civDefault("ic7300mk2") != a {
		t.Fatal("ID / domyślny adres CI-V B6h", d.ID(), civDefault("ic7300mk2"))
	}
	checkEnc(t, d, a, civCommon)
	checkEnc(t, d, a, []encCase{
		{"RA01;", "11 20"}, {"AB;", "07 A0"},
		{"EX0104111;", "1A 05 00 70 00 03"}, // AF Output Level (USB) 00 70
		{"EX0101140;", "1A 05 00 84 00"},    // DATA OFF MOD 00 84 = MIC
		{"EX0104141;", "1A 05 00 85 01"},    // DATA MOD 00 85, 01 = USB
		{"EX020201;", "1A 05 02 24"},        // Keyer type 02 24
		{"KR1;", "1A 05 02 24 02"},
	})
	checkUnsup(t, d, "RA02;", "SS050000;", "VT11+0;", "FT1;")
	if bytes.Contains(d.Init(), hexb("1A 05")) { // (27 10/27 11 = widmo, zależnie od ustawień)
		t.Errorf("MK2 nie ma pozycji CI-V USB Link – Init nie czyta 1A 05: % X", d.Init())
	}
	got := decodeAll(d, append(append(civInA(a, "03 00 40 07 14 00"), civInA(a, "15 02 01 20")...), civInA(a, "1C 00 01")...))
	if len(got) < 3 || got[0] != "FA014074000" || got[1] != "SM0130" || !strings.HasPrefix(got[2], "TX") {
		t.Fatal("MK2 decode", got)
	}
}

func TestIC7610Profile(t *testing.T) {
	const a = 0x98
	d := newIcom(icProfs["ic7610"], a)
	if d.ID() != "ic7610" || civDefault("ic7610") != a || d.Caps().Scope != "civ" {
		t.Fatal("ID / adres 98h / widmo CI-V", d.ID(), civDefault("ic7610"), d.Caps().Scope)
	}
	checkEnc(t, d, a, civCommon)
	checkEnc(t, d, a, []encCase{
		{"RA01;", "11 06"}, {"RA02;", "11 12"}, {"RA03;", "11 18"}, // ATT w dB (BCD)
		{"AB;", "07 B1"}, {"BA;", "07 B0|07 B1"}, // brak 07 A0: B1 = MAIN→SUB
		{"EX0104111;", "1A 05 00 82 00 03"}, // AF Output Level (USB) 00 82
		{"EX0101140;", "1A 05 00 91 00"},    // DATA OFF MOD 00 91
		{"EX0104141;", "1A 05 00 92 03"},    // DATA1 MOD 00 92, 03 = USB
		{"EX020201;", "1A 05 02 31"},        // Key Type 02 31
	})
	if !bytes.HasPrefix(d.Init(), civA(a, "1A 05 01 15")) {
		t.Errorf("IC-7610 Init: odczyt CI-V USB Port 01 15, jest % X", d.Init())
	}
	if g := decodeAll(d, civInA(a, "11 12")); len(g) != 1 || g[0] != "RA02" {
		t.Error("ATT 12 dB → RA02", g)
	}
}

func TestFTDX10Profile(t *testing.T) {
	d := newYaesu(prof10)
	c := d.Caps()
	if d.ID() != "ftdx10" || c.Scope != "" || !slices.Contains(c.IDs, "0761") || capsOf("ftdx10").Scope != "" {
		t.Fatal("FTDX10: ID 0761, brak widma po USB CAT", d.ID(), c.Scope, c.IDs)
	}
	checkEnc(t, d, 0, []encCase{
		{"FA014074000;", "FA014074000;"}, {"TX1;", "TX1;"}, {"TX0;", "TX0;"}, {"SM0;", "SM0;"}, {"RM6;", "RM6;"},
		{"MD0C;", "MD0C;"}, {"PC100;", "PC100;"}, {"SH0023;", "SH0023;"}, {"CF001+0150;", "CF001+0150;"},
		{"FT1;", "FT3;"}, {"AC003;", "AC002;"}, {"KY05;", "KY5;"},
		{"EX0104141;", "EX0104151;EX0104161;"}, {"EX0101140;", "EX0101130;"},
	})
	// żadnych komend widma FT-710 / SUB / VC-TUNE
	checkUnsup(t, d, "SS050000;", "SH0024;", "VT11+0;", "SM1;", "RM2;")
	if len(d.Init()) != 0 {
		t.Error("FTDX10 Init", d.Init())
	}
}

func TestFTDX3000Profile(t *testing.T) {
	d := newYaesu(prof3000)
	c := d.Caps()
	if d.ID() != "ftdx3000" || c.Scope != "" || !slices.Contains(c.IDs, "0462") {
		t.Fatal("FTDX3000: ID 0462, brak widma", d.ID(), c.Scope, c.IDs)
	}
	// FA/FB: 8 cyfr (Hz), IF z 8-cyfrową częstotliwością → kanoniczne 9 cyfr
	checkEnc(t, d, 0, []encCase{
		{"FA014074000;", "FA14074000;"}, {"FB007074000;", "FB07074000;"}, {"FA;", "FA;"},
		{"TX1;", "TX1;"}, {"TX0;", "TX0;"}, {"SM0;", "SM0;"}, {"RM6;", "RM6;"}, {"PC100;", "PC100;"},
		{"MD0C;", "MD0C;"}, {"FT1;", "FT3;"}, {"AC003;", "AC002;"},
	})
	checkUnsup(t, d, "FA100000000;", "MD0E;", "BS02;", "SS050000;", "SH0023;", "VT11+0;", "EX0104141;", "KY05;")
	got := decodeAll(d, []byte("FA14074000;FB07074000;IF00114074000+000000C00000;TX1;"))
	want := []string{"FA014074000", "FB007074000", "IF001014074000+000000C00000", "TX1"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("got  %v\nwant %v", got, want)
	}
}

// Regresja: istniejące profile nadal dają identyczne ramki (adresy, kolejność, pozycje menu).
func TestRegressionLegacyFrames(t *testing.T) {
	ic := newIC7300(0x94)
	if ic.ID() != "ic7300" || !bytes.HasPrefix(ic.Init(), civ("1A 05 00 74")) || civDefault("ic7300") != 0x94 {
		t.Fatal("IC-7300 ID/Init/adres", ic.ID(), ic.Init())
	}
	checkEnc(t, ic, 0x94, civCommon)
	checkEnc(t, ic, 0x94, []encCase{
		{"RA01;", "11 20"}, {"RA02;", "11 20"}, {"AB;", "07 A0"}, {"BA;", "07 B0|07 A0"},
		{"EX0104111;", "1A 05 00 60 00 03"}, {"EX0101140;", "1A 05 00 66 00"}, {"EX0104141;", "1A 05 00 67 03"},
		{"EX020201;", "1A 05 01 64"}, {"KR1;", "1A 05 01 64 02"},
	})
	y := newFTDX101()
	if y.ID() != "ftdx101d" || len(y.Init()) != 0 {
		t.Fatal("FTDX101D ID/Init")
	}
	checkEnc(t, y, 0, []encCase{
		{"FA014074000;", "FA014074000;"}, {"VT11+0;", "VT11+0;"}, {"CF001+0150;", "RC;RU0150;"},
		{"EX0104141;", "EX0104131;EX0104141;"}, {"EX0101140;", "EX0101110;"}, {"BS02;", "BS02;"}, {"MD0E;", "MD0E;"},
	})
	checkUnsup(t, y, "SH0022;", "SS050000;")
	f := newDriver("ft710")
	for _, c := range []string{"FA014074000;", "SS050000;", "TX1;", "TX0;", "EX0104141;", "PL001;"} {
		if b, err := f.Encode(c); err != nil || string(b) != c {
			t.Errorf("FT-710 %s → %q %v", c, b, err)
		}
	}
	for _, id := range []string{"ft710", "ftdx101d", "ic7300", "hamlib"} {
		if newRadio(id) {
			t.Error(id, "nie jest nowym profilem")
		}
	}
	for _, id := range []string{"ftdx10", "ftdx3000", "ic7300mk2", "ic7610"} {
		if !newRadio(id) || newDriver(id).ID() != id {
			t.Error(id, "powinno być nowym profilem z własnym sterownikiem")
		}
	}
}

// 3.2.0: beta zdjęta – lista radiów w oknie nie ma pola „beta”, opisy profili bez „(beta)”.
func TestNoBetaLabels(t *testing.T) {
	for _, id := range radioIDs {
		if strings.Contains(strings.Join(newDriver(id).Caps().Notes, " "), "(beta)") {
			t.Error(id, "opis z „(beta)”")
		}
	}
}
