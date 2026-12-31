// SPDX-License-Identifier: GPL-3.0-only
// Hamlib: przyciski ponad podstawy (NB, DNR, AMP, SPLIT…) wg opisu radia z rigctld. testdata/hamlib: prawdziwe wyniki
// \dump_caps z Hamlib 4.7.2 (tę wersję pobiera program) i 4.5.5.
package main

import (
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"
	"time"
)

// hlDrv: sterownik po odebraniu opisu radia z pliku.
func hlDrv(t *testing.T, file string) *hamlibDrv {
	t.Helper()
	old := hamlibCapsChanged
	hamlibCapsChanged = func() {}
	b, err := os.ReadFile("testdata/hamlib/" + file + ".txt")
	if err != nil {
		t.Fatal(err)
	}
	d := &hamlibDrv{}
	d.Reset()
	t.Cleanup(func() { d.Reset(); time.Sleep(10 * time.Millisecond); hamlibCapsChanged = old })
	d.Decode([]byte("dump_caps:\n"+string(b)+"RPRT 0\n"), func(s string) { t.Fatalf("opis radia dał odpowiedź %q", s) })
	if hamlibNow.Load() == nil {
		t.Fatal("opis radia nieodczytany")
	}
	return d
}

func hlEnc(d *hamlibDrv, c string) string {
	b, err := d.Encode(c)
	if err != nil {
		return "-"
	}
	return strings.TrimSuffix(string(b), "\n")
}

func hlDec(d *hamlibDrv, s string) string {
	var got []string
	d.Decode([]byte(s), func(x string) { got = append(got, x) })
	return strings.Join(got, " ")
}

func TestHamlibMoreFT991(t *testing.T) {
	d := hlDrv(t, "ft991-472")
	c := d.Caps()
	if strings.Join(c.Pre, "|") != "OFF|AMP1|AMP2" || strings.Join(c.Att, "|") != "OFF|12 dB" || !slices.Equal(c.AGC, []int{4, 1, 2, 3, 0}) {
		t.Fatalf("AMP %v, ATT %v, AGC %v", c.Pre, c.Att, c.AGC)
	}
	for _, k := range []string{"nb", "nbLevel", "dnr", "dnrLevel", "dnf", "proc", "mic", "atu", "tune", "split", "swap", "copy", "clar", "shift", "width"} {
		if !c.Has[k] {
			t.Errorf("FT-991 bez %s", k)
		}
	}
	if c.Has["nar"] || c.Has["contour"] {
		t.Error("NAR/CONTOUR: Hamlib tego nie ma")
	}
	for _, x := range [][2]string{{"NB01;", "+U NB 1"}, {"NB00;", "+U NB 0"}, {"NB0;", "+u NB"}, {"NR01;", "+U NR 1"}, {"BC01;", "+U ANF 1"},
		{"NL0005;", "+L NB 5.000"}, {"RL008;", "+L NR 0.533"}, {"PA00;", "+L PREAMP 0"}, {"PA02;", "+L PREAMP 20"}, {"RA01;", "+L ATT 12"}, {"RA02;", "-"},
		{"GT00;", "+L AGC 0"}, {"GT01;", "+L AGC 2"}, {"GT02;", "+L AGC 5"}, {"GT03;", "+L AGC 3"}, {"GT04;", "+L AGC 6"}, {"GT0;", "+l AGC"},
		{"PR01;", "+U COMP 0"}, {"PR02;", "+U COMP 1"}, {"PL050;", "+L COMP 0.500"}, {"MG040;", "+L MICGAIN 0.400"}, {"AC001;", "+U TUNER 1"},
		{"AC003;", "+G TUNE"}, {"SV;", "+G XCHG"}, {"AB;", "+G CPY"}, {"BA;", "-"}, {"KS025;", "+L KEYSPD 25"}, {"KP40;", "+L CWPITCH 700"},
		{"BI1;", "+U FBKIN 1"}, {"IS00-0200;", "+L IF -200"}, {"IS0;", "+l IF"}, {"NA01;", "-"}, {"KY05;", "-"}, {"ID;", "-"},
		{"MD02;", "+M USB 0"}, {"SH0013;", "+M USB 2400"}, {"MD0C;", "+M PKTUSB 0"}, {"SH0018;", "+M PKTUSB 3000"}, {"MD05;", "+M AM 0"}, {"SH0010;", "-"}} {
		if g := hlEnc(d, x[0]); g != x[1] {
			t.Errorf("%s → %q, chcę %q", x[0], g, x[1])
		}
	}
	for _, x := range [][2]string{{"get_func: NB\n1", "NB01"}, {"get_func: ANF\n0", "BC00"}, {"get_func: COMP\n1", "PR02"}, {"get_func: TUNER\n1", "AC001"},
		{"get_level: NB\n5", "NL0005"}, {"get_level: NR\n0.533333", "RL008"}, {"get_level: PREAMP\n20", "PA02"}, {"get_level: PREAMP\n0", "PA00"},
		{"get_level: ATT\n12", "RA01"}, {"get_level: AGC\n5", "GT02"}, {"get_level: COMP\n0", "PL001"}, {"get_level: MICGAIN\n0.5", "MG050"},
		{"get_level: IF\n-200", "IS00-0200"}, {"get_level: KEYSPD\n20", "KS020"}, {"get_level: CWPITCH\n700", "KP40"}} {
		if g := hlDec(d, x[0]+"\nRPRT 0\n"); g != x[1] {
			t.Errorf("%q → %q, chcę %q", x[0], g, x[1])
		}
	}
	d.more.mdAt = time.Time{}
	if g := hlDec(d, "get_mode:\nMode: USB\nPassband: 2400\nRPRT 0\n"); g != "MD02 SH0013" && g != "SH0013 MD02" {
		t.Errorf("emisja i szerokość: %q", g)
	}
	// zmiana emisji w programie: spóźniony odczyt starej nie może wrócić przy ustawianiu szerokości
	hlEnc(d, "MD01;")
	hlDec(d, "get_mode:\nMode: USB\nPassband: 2400\nRPRT 0\n")
	if g := hlEnc(d, "SH0013;"); g != "+M LSB 2400" {
		t.Errorf("szerokość po zmianie emisji: %q", g)
	}
}

// Poziom NB: stary Hamlib chce ułamka, nowy (Yaesu) 0–10. Bez tego NB 5 stawałby się maksimum albo zerem.
func TestHamlibNBScale(t *testing.T) {
	d := hlDrv(t, "ft991-455")
	if g := hlEnc(d, "NL0005;"); g != "+L NB 0.500" {
		t.Errorf("4.5.5: %q", g)
	}
	if g := hlDec(d, "get_level: NB\n0.5\nRPRT 0\n"); g != "NL0005" {
		t.Errorf("4.5.5 odczyt: %q", g)
	}
}

func TestHamlibMoreOthers(t *testing.T) {
	c := hlDrv(t, "ic725-472").Caps() // IC-725: przez CAT nie ma żadnej z tych funkcji
	for _, k := range []string{"nb", "dnr", "dnf", "proc", "mic", "atu", "width", "shift"} {
		if c.Has[k] {
			t.Errorf("IC-725 ma %s", k)
		}
	}
	if len(c.Pre) != 1 || len(c.Att) != 1 || len(c.AGC) != 0 {
		t.Errorf("IC-725: %v %v %v", c.Pre, c.Att, c.AGC)
	}
	d := hlDrv(t, "ft450-472")
	if c = d.Caps(); !c.Has["nb"] || c.Has["nbLevel"] || c.Has["dnf"] || len(c.Pre) != 2 || strings.Join(c.Att, "|") != "OFF|20 dB" {
		t.Errorf("FT-450: %v %v %v", c.Has, c.Pre, c.Att)
	}
	if g := hlEnc(d, "RA01;"); g != "+L ATT 20" {
		t.Errorf("FT-450 ATT: %q", g)
	}
	d = hlDrv(t, "ts590-472")
	if g := hlEnc(d, "BC01;"); g != "+U BC 1" {
		t.Errorf("Kenwood DNF: %q", g)
	}
	if d.Supports("SV;") {
		t.Error("TS-590SG nie ma XCHG")
	}
}

// Bez opisu radia (inny serwer rigctld) wszystko jak dawniej: tylko podstawy i pasma.
func TestHamlibNoCaps(t *testing.T) {
	d := &hamlibDrv{}
	d.Reset()
	d.Decode([]byte("dump_caps:\nRPRT -4\n"), func(string) {})
	for _, c := range []string{"NB01;", "PA01;", "ST1;", "SH0;", "IF;", "VS;", "RM5;"} {
		if d.Supports(c) {
			t.Errorf("%s bez opisu radia", c)
		}
	}
	if !d.Supports("RG0;") || !d.Supports("FA;") || hlEnc(d, "BS05;") != "+F 14200000" {
		t.Error("podstawy")
	}
}

func TestHamlibSplitVFOB(t *testing.T) {
	d := hlDrv(t, "ft991-472")
	hlDec(d, "get_freq:\nFrequency: 14195000\nRPRT 0\n")
	if d.Supports("FB;") {
		t.Fatal("VFO-B czytane bez SPLIT (niektóre radia przełączają wtedy VFO)")
	}
	if g := hlEnc(d, "FB014200000;"); g != "" { // bez SPLIT „I” mogłoby przestroić odbiór
		t.Fatalf("VFO-B bez SPLIT wysłane: %q", g)
	}
	if g := hlEnc(d, "ST1;"); g != "+S 1 VFOB\n+I 14200000" {
		t.Fatalf("SPLIT: %q", g)
	}
	if g := hlDec(d, "set_split_vfo: 1 VFOB\nRPRT 0\nset_split_freq: 14200000\nRPRT 0\nget_split_vfo:\nSplit: 1\nTX VFO: VFOB\nRPRT 0\n"); g != "FB014200000 OS00 ST1" {
		t.Fatalf("odpowiedzi: %q", g)
	}
	if g := hlEnc(d, "FB014205000;"); g != "+I 14205000" {
		t.Fatalf("VFO-B przy SPLIT: %q", g)
	}
	if g := hlEnc(d, "FB;"); g != "+i" {
		t.Fatalf("odczyt VFO-B: %q", g)
	}
	hlEnc(d, "ST0;")
	if g := hlEnc(d, "ST1;"); g != "+S 1 VFOB" { // stara wartość nie wraca
		t.Fatalf("drugi SPLIT: %q", g)
	}
}

func TestHamlibRIT(t *testing.T) {
	d := hlDrv(t, "ft991-472")
	if g := hlEnc(d, "CF001+0150;") + "|" + hlEnc(d, "CF00010000;"); g != "+J 150|+U RIT 1" {
		t.Fatalf("RIT: %q", g)
	}
	if g := hlEnc(d, "IF;"); g != "+j\n+u RIT" {
		t.Fatalf("odczyt RIT: %q", g)
	}
	s := hlDec(d, "get_rit:\nRIT: 150\nRPRT 0\nget_func: RIT\n1\nRPRT 0\n")
	c := &Cat{}
	c.handle(s)
	if c.st.Clar != 150 || !c.st.ClarRX || c.st.ClarTX || c.st.MD != "" {
		t.Fatalf("RIT w stanie: %q → %+v", s, c.st)
	}
}

// Miernik, o który pytamy dopiero przy nadawaniu, mógłby wstrzymać rigctld na kilka sekund razem z puszczeniem PTT.
// Dlatego każdy jest najpierw sprawdzany przy odbiorze i czytany przy TX tylko, gdy odpowiedział.
func TestHamlibTXMetersProven(t *testing.T) {
	d := hlDrv(t, "ft991-472")
	if d.Supports("RM5;") {
		t.Fatal("miernik mocy niesprawdzony, a już czytany przy TX")
	}
	for _, w := range []string{"+l RFPOWER_METER", hamlibRawALC, "+l COMP_METER", "-"} {
		if g := hlEnc(d, "VS;"); g != w {
			t.Fatalf("sprawdzanie mierników: %q, chcę %q", g, w)
		}
	}
	if g := hlDec(d, "get_level: RFPOWER_METER\n0.5\nRPRT 0\nsend_cmd: RM4;\nRPRT -5\nget_freq:\nFrequency: 14195000\nRPRT 0\n"); g != "RM5128000 FA014195000" {
		t.Fatalf("miernik mocy: %q", g)
	}
	if !d.Supports("RM5;") || d.Supports("RM4;") || d.Supports("RM3;") {
		t.Fatal("przy TX tylko miernik, który odpowiedział")
	}
}

// Radio odmawia, choć opis obiecuje: przycisk gaśnie, a ton FM (też „set_func”) zostaje nietknięty.
func TestHamlibRefused(t *testing.T) {
	d := hlDrv(t, "ft991-472")
	hlEnc(d, "CT02;")
	hlDec(d, "set_func: ANF 1\nRPRT -11\n")
	if d.Supports("BC01;") || d.Caps().Has["dnf"] || !d.Supports("NB01;") {
		t.Fatal("DNF po odmowie")
	}
	if d.fm.ct != 2 {
		t.Fatal("odmowa DNF skasowała ton FM")
	}
	hlDec(d, "set_func: NB 1\nRPRT -5\n") // błąd chwilowy
	if !d.Supports("NB01;") {
		t.Fatal("NB po błędzie chwilowym")
	}
	hlDec(d, "get_func: NR\nRPRT -9\nget_freq:\nFrequency: 14195000\nRPRT 0\n")
	if d.Supports("NR0;") || !d.Supports("NR01;") {
		t.Fatal("odrzucony odczyt DNR ma nie być ponawiany, a przycisk ma działać")
	}
}

func TestHamlibBands(t *testing.T) {
	d := hlDrv(t, "ft991-472")
	hlDec(d, "get_freq:\nFrequency: 7055000\nRPRT 0\n")
	hlDec(d, "get_freq:\nFrequency: 14195000\nRPRT 0\n")
	if g := hlEnc(d, "BS03;"); g != "+F 7055000" { // wraca na ostatnią częstotliwość pasma
		t.Fatalf("40 m: %q", g)
	}
	if g := hlEnc(d, "BS09;"); g != "+F 28500000" {
		t.Fatalf("10 m: %q", g)
	}
}

func TestVHFOnlyHamlib(t *testing.T) {
	useRadio(t, "hamlib", HamlibConf{})
	for _, hz := range []uint32{145500000, 433000000} {
		if _, err := FormatFA(hz); err != nil {
			t.Errorf("Hamlib %d: %v", hz, err)
		}
	}
	if PlanFreq("ft8", 145500000) != 144174000 || PlanFreq("ft4", 432200000) != 432065000 || PlanFreq("psk31", 145500000) != 0 {
		t.Error("FT8/FT4 na 2 m i 70 cm")
	}
	useRadio(t, "ft710", HamlibConf{})
	if _, err := FormatFA(145500000); err == nil {
		t.Error("FT-710 nie ma 2 m")
	}
}

// Prawdziwy rigctld (model 1 Dummy) przez cały program: opis radia, przełączniki, poziomy, SPLIT i VFO-B.
func TestHamlibMoreRealRigctld(t *testing.T) {
	if _, err := exec.LookPath("rigctld"); err != nil {
		t.Skip("brak rigctld w PATH")
	}
	useRadio(t, "hamlib", HamlibConf{Mode: "local", Model: 1})
	if err := cat.ConnectHamlib(getConfig().Radio.Hamlib); err != nil {
		t.Fatal(err)
	}
	hlWait(t, "opis radia", 5*time.Second, func() bool { return capsOf("hamlib").Has["dnr"] && cat.State().FA > 0 })
	cat.Tune(14195000)
	cat.SetMode("2")
	for _, c := range []string{"NB01;", "NR01;", "BC01;", "PA01;", "RA02;", "RL008;", "FB014200000;", "ST1;"} {
		if err := cat.Set(c); err != nil {
			t.Fatalf("%s: %v", c, err)
		}
	}
	cat.SetWidth(13)
	cat.mu.Lock()
	cat.ans, cat.setAt = map[string]string{}, map[string]time.Time{} // liczą się tylko odczyty z radia
	cat.mu.Unlock()
	hlWait(t, "stan z radia", 15*time.Second, func() bool {
		s := cat.State()
		x := s.X
		return x["NB0"] == "NB01" && x["NR0"] == "NR01" && x["BC0"] == "BC01" && x["PA0"] == "PA01" && x["RA0"] == "RA02" &&
			x["RL0"] == "RL008" && x["ST"] == "ST1" && s.FB == 14200000 && s.FA == 14195000 && s.Width == 13
	})
}
