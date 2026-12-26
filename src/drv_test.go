// SPDX-License-Identifier: GPL-3.0-only
// Emulator radia: sprawdzenie ramek bajt po bajcie dla każdego sterownika (kanoniczne → protokół radia i z powrotem).
package main

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"strings"
	"testing"
	"time"
)

func hexb(s string) []byte {
	var b []byte
	for _, f := range strings.Fields(s) {
		var x byte
		fmt.Sscanf(f, "%02X", &x)
		b = append(b, x)
	}
	return b
}

func civ(body string) []byte {
	return append(append([]byte{0xFE, 0xFE, 0x94, 0xE0}, hexb(body)...), 0xFD)
}
func civIn(body string) []byte {
	return append(append([]byte{0xFE, 0xFE, 0xE0, 0x94}, hexb(body)...), 0xFD)
}

func decodeAll(d Driver, in []byte) []string {
	var out []string
	d.Decode(in, func(s string) { out = append(out, s) })
	return out
}

func TestFT710Identity(t *testing.T) {
	d := &ft710Drv{}
	for _, c := range []string{"FA014074000;", "MD0C;", "TX1;", "EX0104141;", "KY05;", "SH0023;"} {
		b, err := d.Encode(c)
		if err != nil || string(b) != c {
			t.Fatalf("%s → %q %v", c, b, err)
		}
	}
	if d.Supports("SH0024;") || d.Supports("VT11+0;") {
		t.Fatal("FT-710: SH 24 / VT nie istnieją")
	}
	got := decodeAll(d, []byte("FA014074000;SM0130;"))
	if len(got) != 2 || got[0] != "FA014074000" || got[1] != "SM0130" {
		t.Fatal(got)
	}
}

func TestFTDX101Encode(t *testing.T) {
	d := newFTDX101()
	cases := map[string]string{
		"FT0;": "FT2;", "FT1;": "FT3;", "AC003;": "AC002;", "AC001;": "AC001;",
		"KY05;": "KY5;", "KY13;": "KY8;", "KY15;": "KYA;",
		"CF001+0150;": "RC;RU0150;", "CF001-9999;": "RC;RD9990;", "CF00010000;": "RT1;XT0;", "CF000;": "RT;XT;",
		"EX0104141;": "EX0104131;EX0104141;", "EX0104142;": "EX0104131;EX0104140;", "EX0101140;": "EX0101110;",
		"EX010414;": "EX010413;EX010414;", "EX0202012;": "EX0202012;EX0202032;", "EX0202033;": "",
		"EX03030203;": "EX03030303;", "EX0303016;": "", "EX020210;": "EX020212;", "EX0103180100;": "EX0103150100;",
		"MD0C;": "MD0C;", "FA007074000;": "FA007074000;", "PC100;": "PC100;", "VT11+0;": "VT11+0;",
	}
	delete(cases, "EX0202033;")
	delete(cases, "EX0303016;")
	cases["EX02020333;"] = "EX02020533;"
	for in, want := range cases {
		b, err := d.Encode(in)
		if err != nil || string(b) != want {
			t.Errorf("%s → %q (%v), oczekiwano %q", in, b, err, want)
		}
	}
	for _, c := range []string{"KY00;", "FN2;", "SS050000;", "SH0024;", "EX0104183;", "EX0401081;", "EX0104143;"} {
		if _, err := d.Encode(c); err == nil {
			t.Errorf("%s powinno być pominięte", c)
		}
	}
}

func TestFTDX101Decode(t *testing.T) {
	d := newFTDX101()
	got := decodeAll(d, []byte("TX1;RI00;AC002;EX0104131;EX0104141;EX0202121;EX0202031;EX03030303;XT1;RT0;ID0681;"))
	want := []string{"TX1", "RI00010000", "AC003", "EX0104141", "EX0202101", "EX03030203", "CF000010000"[:10], "ID0681"}
	want[6] = "CF00001000"
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("got  %v\nwant %v", got, want)
	}
	got = decodeAll(d, []byte("EX0101111;EX0101120;"))
	if len(got) != 1 || got[0] != "EX0101142" {
		t.Fatal("MOD SOURCE REAR+DATA → 2 (REAR):", got)
	}
}

func TestIC7300Encode(t *testing.T) {
	d := newIC7300(0x94)
	cases := []struct{ in, want string }{
		{"FA014074000;", "05 00 40 07 14 00"},
		{"FA;", "03"},
		{"FB;", "25 01"},
		{"FB014075000;", "25 01 00 50 07 14 00"},
		{"PC050;", "14 0A 01 28"},
		{"PC100;", "14 0A 02 55"},
		{"TX1;", "1C 00 01"},
		{"TX0;", "1C 00 00"},
		{"RA01;", "11 20"},
		{"RA00;", "11 00"},
		{"PA02;", "16 02 02"},
		{"GT02;", "16 12 02"},
		{"NB01;", "16 22 01"},
		{"NR01;", "16 40 01"},
		{"BC01;", "16 41 01"},
		{"RL015;", "14 06 02 55"},
		{"NL0010;", "14 12 02 55"},
		{"SH0031;", "1A 03 31"},
		{"ST1;", "0F 01"},
		{"SV;", "07 B0"},
		{"AB;", "07 A0"},
		{"KS048;", "14 0C 02 55"},
		{"KS006;", "14 0C 00 00"},
		{"KP30;", "14 09 01 28"},
		{"MG050;", "14 0B 01 28"},
		{"AC003;", "1C 01 02"},
		{"AC001;", "1C 01 01"},
		{"KY00;", "17 FF"},
		{"CF001-0150;", "21 00 50 01 01"},
		{"CF001+1234;", "21 00 34 12 00"},
		{"CN00008;", ""},
		{"EX0104141;", "1A 05 00 67 03"},
		{"EX0101140;", "1A 05 00 66 00"},
		{"EX0104111;", ""},
		{"EX020201;", "1A 05 01 64"},
		{"MC005;", "08 00 05"},
		{"ID;", "19 00"},
		{"SM0;", "15 02"},
		{"RM6;", "15 12"},
		{"PR01;", "16 44 00"},
	}
	for _, c := range cases {
		b, err := d.Encode(c.in)
		if err != nil {
			t.Errorf("%s: %v", c.in, err)
			continue
		}
		var want []byte
		switch c.in {
		case "CN00008;":
			want = append(civ("1B 00 00 08 85"), civ("1B 01 00 08 85")...)
		case "EX0104111;":
			want = civ("1A 05 00 60 00 03") // 1 % → 3/255
		default:
			want = civ(c.want)
		}
		if !bytes.Equal(b, want) {
			t.Errorf("%s → % X, oczekiwano % X", c.in, b, want)
		}
	}
	b, _ := d.Encode("MD0C;")
	if !bytes.Equal(b, append(civ("06 01 01"), civ("1A 06 01 01")...)) {
		t.Errorf("MD0C → % X", b)
	}
	b, _ = d.Encode("MD03;")
	if !bytes.Equal(b, append(civ("06 03 01"), civ("1A 06 00 00")...)) {
		t.Errorf("MD03 → % X", b)
	}
	if b, _ := d.Encode("KM5CQ TEST;"); len(b) != 0 {
		t.Error("KM5 nie wysyła nic")
	}
	b, _ = d.Encode("KY05;")
	if !bytes.Equal(b, append(append([]byte{0xFE, 0xFE, 0x94, 0xE0, 0x17}, []byte("CQ TEST")...), 0xFD)) {
		t.Errorf("KY05 → % X", b)
	}
	d.Encode("FA029620000;")
	b, _ = d.Encode("OS01;")
	if !bytes.Equal(b, append(append(civ("25 01 00 00 72 29 00"), civ("26 01 05 00 01")...), civ("0F 01")...)) { // drugi VFO: częstotliwość i FM
		t.Errorf("OS01 → % X", b)
	}
	for _, c := range []string{"IS00+0100;", "MD0E;", "NA01;", "FT1;", "FN1;", "CO000001;", "SD08;", "GT04;", "GT00;", "PR12;", "KY01;", "SS050000;", "VT11+0;", "EX0104183;", "EX0202100;", "BU0;"} {
		if _, err := d.Encode(c); err != errUnsupported {
			t.Errorf("%s powinno być niedostępne w IC-7300", c)
		}
	}
}

func TestIC7300Decode(t *testing.T) {
	d := newIC7300(0x94)
	in := append(civ("03"), civIn("03 00 40 07 14 00")...) // echo naszej ramki + odpowiedź
	in = append(in, civIn("15 02 01 20")...)
	in = append(in, civIn("15 12 00 80")...)
	in = append(in, civIn("15 11 02 13")...)
	in = append(in, civIn("04 01 01")...)
	in = append(in, civIn("1A 06 01 01")...)
	in = append(in, civIn("19 00 94")...)
	in = append(in, civIn("14 0A 01 28")...)
	in = append(in, civIn("1B 00 00 08 85")...)
	in = append(in, civIn("FA")...)
	in = append(in, []byte{0xFE, 0xFE, 0x00, 0x94, 0x00, 0x00, 0x50, 0x07, 0x14, 0x00, 0xFD}...) // transceive
	got := decodeAll(d, in)
	want := []string{"FA014074000", "SM0130", "RM6080000", "RM5255000", "MD02", "MD0C", "ID0094", "PC050", "CN00008", "?", "FA014075000"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("got  %v\nwant %v", got, want)
	}
	// TX: nasze CAT TX → TX1; po TX0 radio nadaje dalej (≤3 s) → TX1 (program ponowi TX0); później / PTT → TX2
	d.Encode("TX1;")
	if g := decodeAll(d, civIn("1C 00 01")); g[0] != "TX1" || g[1] != "RI00010000" {
		t.Fatal(g)
	}
	d.Encode("TX0;")
	if g := decodeAll(d, civIn("1C 00 01")); g[0] != "TX1" {
		t.Fatal("po TX0", g)
	}
	d.keyOffAt = time.Now().Add(-5 * time.Second)
	if g := decodeAll(d, civIn("1C 00 01")); g[0] != "TX2" {
		t.Fatal("PTT z radia", g)
	}
	if g := decodeAll(d, civIn("21 00 50 01 01")); len(g) != 1 || !strings.HasPrefix(g[0], "IF000014075000-0150") {
		t.Fatal("RIT", g)
	}
	if g := decodeAll(d, civIn("21 01 01")); g[0] != "CF00010000" {
		t.Fatal("RIT on", g)
	}
	if g := decodeAll(d, civIn("16 47 02")); g[0] != "BI1" || g[1] != "EX0201161" {
		t.Fatal("BK-IN FULL", g)
	}
}

func TestIC7300Scope(t *testing.T) {
	d := newIC7300(0x94)
	var gotPts []byte
	var st, en uint32
	done := make(chan struct{})
	setCivScopeSink(func(p []byte, a, b uint32, c bool) { gotPts, st, en = p, a, b; close(done) })
	defer setCivScopeSink(nil)
	// część 1: tryb Center, środek 14 100 000, span ±25 kHz, w zakresie
	in := civIn("27 00 00 01 11 00 00 00 10 14 00 00 50 02 00 00 00")
	pts := 0
	for seq := 2; seq <= 11; seq++ {
		n := 50
		if seq == 11 {
			n = 25
		}
		body := fmt.Sprintf("27 00 00 %02d 11", seq)
		for i := 0; i < n; i++ {
			body += fmt.Sprintf(" %02X", (pts+i)%161)
		}
		pts += n
		in = append(in, civIn(body)...)
	}
	decodeAll(d, in)
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("brak danych widma")
	}
	if len(gotPts) != 475 || st != 14075000 || en != 14125000 {
		t.Fatalf("pts %d, %d–%d", len(gotPts), st, en)
	}
	f := prepFrame([]float64{10, 200, 10}, st, en, true)
	if !f.Prepared || f.EndHz-f.StartHz < 53000 || f.SpanHz != 50000 {
		t.Fatalf("ramka %+v", f.SpanHz)
	}
}

func TestSDRPlanAndFFT(t *testing.T) {
	p := makeSDRPlan(SDRConf{Feed: "if", IFHz: 9005000, OffsetHz: 100}, 14074000, 2048000)
	if p.ref != 9005100 || p.tune != 9005100-512000 {
		t.Fatal(p)
	}
	x := make([]complex128, 64)
	for i := range x {
		x[i] = complex(1, 0)
	}
	fft(x)
	if real(x[0]) != 64 || real(x[1]) > 1e-9 {
		t.Fatal("FFT", x[0], x[1])
	}
}

// PROC w modułach cyfrowych: 2.0.0 – PL001 we wszystkich radiach, PR nigdy.
func TestDigiProcPerRadio(t *testing.T) {
	old := getConfig().Radio.Model
	defer func() { setConfig(func(c *Config) { c.Radio.Model = old }); resetDriver() }()
	for _, tc := range []struct{ model, pr, pl string }{{"ft710", "", "PL001"}, {"ftdx101d", "", "PL001"}, {"ic7300", "PR01", "PL000"}} {
		setConfig(func(c *Config) { c.Radio.Model = tc.model; c.Modes.FT8Conf = nil })
		resetDriver()
		for _, mode := range []string{"ft8", "psk31", "sstv"} {
			m := stripPRKeys(modeConf(mode))
			if m["PR0"] != tc.pr || m["PL"] != tc.pl {
				t.Fatalf("%s %s: PR0=%q PL=%q", tc.model, mode, m["PR0"], m["PL"])
			}
			keys := strings.Join(snapshotKeys(m), "")
			if tc.pr != "" && !strings.Contains(keys, "PR0;") || !strings.Contains(keys, "PL;") {
				t.Fatalf("%s: snapshot %s", tc.model, keys)
			}
		}
	}
}

func TestAccSkeleton(t *testing.T) {
	raw := make([]byte, FrameSize)
	for i := 0; i < WFSize; i++ {
		raw[i], raw[WFSize+i] = 1, 2
	}
	if f := accSubFrame(raw, 1); f[0] != 2 || f[WFSize-1] != 2 || raw[0] != 1 {
		t.Fatal("SUB")
	}
	if _, err := accReadFrame(); err == nil {
		t.Fatal("szkielet powinien zwracać błąd")
	}
}

func TestFT710NoSubMeter(t *testing.T) {
	d := &ft710Drv{}
	if d.Supports("SM1;") || d.Supports("RM2;") {
		t.Fatal("FT-710 nie ma S-metra SUB – SM1/RM2 nie wysyłamy")
	}
	if !d.Supports("SM0;") || !d.Supports("RM1;") || !d.Supports("VS;") {
		t.Fatal("FT-710: SM0/RM1/VS mają działać")
	}
	if !(&ftdx101Drv{}).Supports("SM1;") || !(&ftdx101Drv{}).Supports("RM2;") || !(&ftdx101Drv{}).Supports("VS;") {
		t.Fatal("FTDX101D: SM1/RM2/VS mają być obsługiwane")
	}
}

// 1.0.6: strojenie (widmo, klik, gałka, strzałki) to zawsze FA = MAIN, nie FB/VS.
func TestFTDX101TuneAlwaysFA(t *testing.T) {
	d := newFTDX101()
	b, err := d.Encode("FA014250000;")
	if err != nil || string(b) != "FA014250000;" {
		t.Fatalf("FA: %q %v", b, err)
	}
	if s, _ := FormatFA(14250000); s != "FA014250000;" {
		t.Fatal(s)
	}
	if catAllowedCmd("VS0;") || catAllowedCmd("VS1;") {
		t.Fatal("program nie przełącza VS w radiu")
	}
}

// t506: IC-7300 span i tryb widma – CI-V 27 15 / 27 14 (CI-V Reference s. 19-14).
func TestIC7300SpanCmd(t *testing.T) {
	d := newIC7300(0x94)
	for cmd, want := range map[string]string{
		"SS0570000;": "fefe94e0271500" + "0000100000" + "fd", // ±100 kHz
		"SS0520000;": "fefe94e0271500" + "0025000000" + "fd", // ±2,5 kHz
		"SS0590000;": "fefe94e0271500" + "0000500000" + "fd", // ±500 kHz
		"SS0640000;": "fefe94e0271400" + "00fd",
		"SS06A0000;": "fefe94e0271400" + "01fd",
	} {
		b, err := d.Encode(cmd)
		if err != nil || hex.EncodeToString(b) != want {
			t.Errorf("%s → %x %v, chcę %s", cmd, b, err, want)
		}
	}
	for _, c := range []string{"SS05;", "SS06;", "SS0500000;", "SS0510000;", "SS0670000;"} {
		if d.Supports(c) {
			t.Errorf("%s nie powinno być obsługiwane", c)
		}
	}
}

// PLAN-V2 krok 7: FTDX101D MAIN/SUB – P1 0→1 tylko w komendach MAIN/SUB z instrukcji, FA↔FB, bez VS/FT.
func TestFTDX101SubSelect(t *testing.T) {
	d := newDriver("ftdx101d")
	rxSub.Store(true)
	defer rxSub.Store(false)
	for in, want := range map[string]string{
		"MD03;": "MD03;", "FA014074000;": "FB014074000;", "FB;": "FA;", "NB01;": "NB11;", "SH0010;": "SH1010;",
		"PA01;": "PA11;", "SS0570000;": "SS0570000;", "FT0;": "FT2;", "PC050;": "PC050;", "SM0;": "SM1;",
	} {
		b, err := d.Encode(in)
		if err != nil {
			continue // komendy, których 101D nie ma
		}
		if in == "MD03;" {
			want = string(b) // tryb przechodzi przez tłumaczenie trybów – sprawdzamy tylko P1
			if len(want) < 3 || want[2] != '1' {
				t.Errorf("MD w SUB: %s", b)
			}
			continue
		}
		if string(b) != want {
			t.Errorf("%s → %s, chcę %s", in, b, want)
		}
	}
	var got []string
	d.Decode([]byte("SM1120;IF000014074000+000000C00000;SM0050;FA007074000;"), func(s string) { got = append(got, s) })
	if len(got) != 2 || got[0] != "SM0120" || got[1] != "FB007074000" {
		t.Errorf("odpowiedzi w SUB: %v", got)
	}
	rxSub.Store(false)
	if b, _ := d.Encode("NB01;"); string(b) != "NB01;" {
		t.Errorf("MAIN: %s", b)
	}
}
