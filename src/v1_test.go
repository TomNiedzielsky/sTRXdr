package main

import (
	"math"
	"os"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestMain(m *testing.M) {
	if wlHelperMain() || hamlibHelperMain() { // 2.2.0: atrapa Pat/ardopcf (Winlink); 2.2.1: atrapa rigctld (Hamlib)
		return
	}
	d, _ := os.MkdirTemp("", "sTRXdr-test")
	dataDirOverride = d
	code := m.Run()
	os.RemoveAll(d)
	os.Exit(code)
}

// Biała lista v1.0: nowe polecenia z podręcznika CAT przechodzą, nadawanie/nieznane – nie.
func TestCATWhitelistV1(t *testing.T) {
	good := []string{"PA00;", "PA02;", "RA03;", "NB01;", "NL0005;", "NR01;", "RL015;", "BC01;", "NA01;", "GT04;", "ST1;", "FT0;", "SV;", "AB;", "BA;",
		"FB014074000;", "FN2;", "KS022;", "KR1;", "BI1;", "SD10;", "KP30;", "KM5CQ CQ DE SQ9TN K;", "KY05;", "KY00;", "PR02;", "PL050;", "MG050;",
		"SS0570000;", "SS06A0000;", "SS0640000;", "BU0;", "BD0;", "AC000;", "AC001;", "EX0104141;", "EX030303-05;", "EX030303+10;", "EX010414;", "PA0;", "SS06;"}
	for _, c := range good {
		if !catAllowedSet(c) {
			t.Errorf("odrzucono poprawne %q", c)
		}
	}
	bad := []string{"AC003;", "TX1;", "MX1;", "KM5cq;", "KM1CQ;", "KY15;", "GT05;", "RA04;", "RL016;", "EX0104149;", "EX030303+11;", "EX030303-21;",
		"EX0303021;", "EX999999;", "SS0790000;", "PS0;", "FB1;", "NB01;TX1;", "KS061;", "PC004;"}
	for _, c := range bad {
		if catAllowedSet(c) {
			t.Errorf("przepuszczono %q", c)
		}
	}
}

func TestAnswerToSet(t *testing.T) {
	cases := map[string]string{"PA01": "PA01;", "GT06": "GT04;", "GT02": "GT02;", "AC001": "AC001;", "AC003": "", "EX0104141": "EX0104141;", "ST1": "ST1;", "TX1": ""}
	for in, want := range cases {
		if got := answerToSet(in); got != want {
			t.Errorf("%s -> %q, chcę %q", in, got, want)
		}
	}
	keys := map[string]string{"PA01": "PA0", "EX0104141": "EX010414", "SS060000": "SS06", "ST1": "ST", "KS022": "KS", "FA014074000": ""}
	for in, want := range keys {
		if got := ansKey(in); got != want {
			t.Errorf("ansKey(%s)=%q chcę %q", in, got, want)
		}
	}
}

// Kopia ustawień i przywracanie (radio wirtualne przez pty – patrz cat_socat_test.go) – tu logika na DEMO.
func TestDemoSetAndModeConf(t *testing.T) {
	for _, c := range []string{"PA02;", "RA01;", "NB01;", "ST1;"} {
		if err := demoRig.Set(c); err != nil {
			t.Fatal(err)
		}
	}
	x := demoRig.State().X
	if x["PA0"] != "PA02" || x["RA0"] != "RA01" || x["ST"] != "ST1" {
		t.Fatalf("stan DEMO: %v", x)
	}
	if demoRig.Set("TX1;") == nil {
		t.Fatal("DEMO przyjął TX1")
	}
	ft := modeConf("ft8")
	if ft["MD0"] != "MD0C" || ft["EX010414"] != "EX0104141" {
		t.Fatalf("FT8 conf: %v", ft)
	}
	for k, v := range ft {
		if k == "MD0" || k == "PC" {
			continue
		}
		if answerToSet(v) == "" {
			t.Errorf("FT8 conf %s=%s nie przejdzie białej listy", k, v)
		}
	}
	for k, v := range modeConf("cw") {
		if k != "MD0" && answerToSet(v) == "" {
			t.Errorf("CW conf %s=%s nie przejdzie białej listy", k, v)
		}
	}
}

func TestCtyLookup(t *testing.T) {
	cases := map[string]string{"SQ9TN": "Poland", "DL1ABC": "Fed. Rep. of Germany", "K1ABC": "United States", "JA7XYZ": "Japan", "SQ9TN/P": "Poland", "DL/SQ9TN": "Fed. Rep. of Germany"}
	for call, want := range cases {
		e, ok := LookupEntity(call)
		if !ok || e.Name != want {
			t.Errorf("%s -> %q (%v), chcę %q", call, e.Name, ok, want)
		}
	}
	if e, _ := LookupEntity("SP9XYZ"); e.CQ != 15 || e.ITU != 28 {
		t.Errorf("strefy SP: %d/%d", e.CQ, e.ITU)
	}
}

func TestADPCMRoundTrip(t *testing.T) {
	var e adpcmEnc
	pcm := make([]int16, 1600)
	for i := range pcm {
		pcm[i] = int16(8000 * math.Sin(2*math.Pi*700*float64(i)/8000))
	}
	b := e.encode(pcm, 7)
	if len(b) != 8+800 {
		t.Fatalf("rozmiar %d", len(b))
	}
	d := adpcmDecode(b)
	var errS, sig float64
	for i := 100; i < len(pcm); i++ {
		diff := float64(d[i]) - float64(pcm[i])
		errS += diff * diff
		sig += float64(pcm[i]) * float64(pcm[i])
	}
	snr := 10 * math.Log10(sig/errS)
	if snr < 20 {
		t.Fatalf("ADPCM SNR %.1f dB", snr)
	}
	t.Logf("ADPCM: 32 kb/s, SNR %.1f dB", snr)
}

func TestContestDupeCabrillo(t *testing.T) {
	loadConfig()
	setConfig(func(c *Config) { c.Station.Call = "SQ9TN"; c.Contest.ID = "CQWPX-SSB" })
	q := QSO{Call: "DL1ABC", Freq: 14250000, Mode: "SSB", RstS: "59", RstR: "59", ExS: "001", ExR: "123", Contest: "CQWPX-SSB"}
	if _, err := logbook.Add(q); err != nil {
		t.Fatal(err)
	}
	if !IsDupe("CQWPX-SSB", "DL1ABC", "20m", "SSB") {
		t.Fatal("brak duplikatu")
	}
	if IsDupe("CQWPX-SSB", "DL1ABC", "40m", "SSB") {
		t.Fatal("duplikat na innym paśmie")
	}
	if NextSerial("CQWPX-SSB") != 2 {
		t.Fatalf("numer %d", NextSerial("CQWPX-SSB"))
	}
	p, err := ExportCabrillo("CQWPX-SSB", "", "SINGLE-OP ALL LOW")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(p)
	s := string(b)
	for _, want := range []string{"START-OF-LOG: 3.0", "CONTEST: CQ-WPX-SSB", "CALLSIGN: SQ9TN", "QSO: 14250 PH", "DL1ABC", "END-OF-LOG:"} {
		if !strings.Contains(s, want) {
			t.Errorf("Cabrillo bez %q:\n%s", want, s)
		}
	}
	a, err := ExportADIFDesktop(false)
	if err != nil {
		t.Fatal(err)
	}
	ab, _ := os.ReadFile(a)
	if !strings.Contains(string(ab), "<CALL:6>DL1ABC") || !strings.Contains(string(ab), "<CONTEST_ID:9>CQWPX-SSB") || !strings.Contains(string(ab), "<COUNTRY:") {
		t.Errorf("ADIF:\n%s", ab)
	}
}

// Sekwencja FT8: odpowiedź na moje CQ -> raport -> RR73 -> log.
func TestFT8Sequence(t *testing.T) {
	loadConfig()
	setConfig(func(c *Config) {
		c.Station.Call = "SQ9TN"
		c.Station.Grid = "KN09"
		c.FT8.AutoSeq = true
		c.FT8.AutoLog = true
	})
	var logMu sync.Mutex // logQSO idzie w osobnej gorutynie (ft8engine.go)
	var logged []QSO
	ft8e.logQSO = func(q QSO) { logMu.Lock(); logged = append(logged, q); logMu.Unlock() }
	loggedCopy := func() []QSO { logMu.Lock(); defer logMu.Unlock(); return append([]QSO(nil), logged...) }
	ft8e.Start()
	defer ft8e.Stop()
	ft8e.CQ(false)
	if s := ft8e.State(); s.TxMsg != "CQ SQ9TN KN09" {
		t.Fatalf("CQ: %q", s.TxMsg)
	}
	mk := func(text string, snr float64, odd bool) FT8Msg {
		m := FT8Msg{Odd: odd}
		m.Text, m.SNR = text, snr
		parseFT8(&m, "SQ9TN")
		return m
	}
	ft8e.sequence([]FT8Msg{mk("SQ9TN DL1ABC JO62", -12, true)})
	if s := ft8e.State(); s.TxMsg != "DL1ABC SQ9TN -12" || s.DX != "DL1ABC" || s.TxOdd {
		t.Fatalf("raport: %+v", s)
	}
	ft8e.sequence([]FT8Msg{mk("SQ9TN DL1ABC R-08", -10, true)})
	if s := ft8e.State(); s.TxMsg != "DL1ABC SQ9TN RR73" || s.RptR != "-08" {
		t.Fatalf("RR73: %+v", s)
	}
	time.Sleep(50 * time.Millisecond)
	if got := loggedCopy(); len(got) != 1 || got[0].Call != "DL1ABC" || got[0].Mode != "FT8" || got[0].Grid != "JO62" || got[0].RstS != "-12" {
		t.Fatalf("log: %+v", got)
	}
	// kliknięcie CQ innej stacji
	ft8e.Call(mk("CQ K1ABC FN42", 3, false))
	if s := ft8e.State(); s.TxMsg != "K1ABC SQ9TN KN09" || !s.TxOdd {
		t.Fatalf("wywołanie: %+v", s)
	}
	// wiadomości FT8 kodują się (koder ft8_lib)
	for _, m := range []string{"CQ SQ9TN KN09", "DL1ABC SQ9TN -12", "DL1ABC SQ9TN R-08", "DL1ABC SQ9TN RR73", "DL1ABC SQ9TN 73"} {
		if _, err := ft8Tones(m); err != nil {
			t.Errorf("%s: %v", m, err)
		}
	}
}

func TestBlackBox(t *testing.T) {
	a := &AudioRelay{}
	c := &Client{}
	a.SetHost(c)
	frame := make([]byte, 4+640)
	frame[0], frame[1] = 'A', CodecPCM16k
	for i := 0; i < 16000*3/320; i++ {
		a.FromHost(c, frame, nil)
	}
	if n := len(a.BlackBox(10)); n != 16000*3 {
		t.Fatalf("czarna skrzynka: %d próbek", n)
	}
	if n := len(a.BlackBox(2)); n != 32000 {
		t.Fatalf("2 s: %d", n)
	}
}

func TestCatCmdOKWhileKeyOn(t *testing.T) {
	if !catCmdOKWhileKeyOn("KY05;") || !catCmdOKWhileKeyOn("KY00;") || !catCmdOKWhileKeyOn("PC030;") {
		t.Fatal("KY0x/PC powinny być dozwolone przy włączonym TX")
	}
	if catCmdOKWhileKeyOn("KM5CQ;") || catCmdOKWhileKeyOn("FA;") || catCmdOKWhileKeyOn("MD03;") {
		t.Fatal("KM/FA/MD nie powinny przechodzić przy włączonym TX")
	}
}

func TestCWChunks(t *testing.T) {
	if cwLatin("CQ ŁÓDŹ") != "CQ LODZ" {
		t.Fatalf("cwLatin: %q", cwLatin("CQ ŁÓDŹ"))
	}
	parts := cwChunks("CQ CQ DE SQ9TN SQ9TN PSE K AND THEN ENOUGH EXTRA WORDS TO CROSS FIFTY CHARS XX")
	if len(parts) < 2 {
		t.Fatalf("oczekiwałem 2+ kawałków, jest %v", parts)
	}
	for _, p := range parts {
		if len(p) > 50 {
			t.Fatalf("kawałek za długi (%d): %q", len(p), p)
		}
	}
	if got := cwChunks("CQ DE SQ9TN K"); len(got) != 1 || got[0] != "CQ DE SQ9TN K" {
		t.Fatalf("krótki tekst: %v", got)
	}
}

// fakeRig: zapisuje ramki CAT; Key() w CW nie może zostać wywołane.
type fakeRig struct {
	mu   sync.Mutex
	sets []string
	keys []bool
}

func (f *fakeRig) State() RigState         { return RigState{} }
func (f *fakeRig) Tune(uint32) error       { return nil }
func (f *fakeRig) SetMode(string) error    { return nil }
func (f *fakeRig) SetWidth(int) error      { return nil }
func (f *fakeRig) SetPower(int) error      { return nil }
func (f *fakeRig) SetClar(bool, int) error { return nil }
func (f *fakeRig) Band(string) error       { return nil }
func (f *fakeRig) MemRecall(int) error     { return nil }
func (f *fakeRig) Set(cmd string) error {
	f.mu.Lock()
	f.sets = append(f.sets, cmd)
	f.mu.Unlock()
	return nil
}
func (f *fakeRig) Key(on bool) error {
	f.mu.Lock()
	f.keys = append(f.keys, on)
	f.mu.Unlock()
	return nil
}
func (f *fakeRig) frames() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.sets...)
}

func TestCWDuration(t *testing.T) {
	if d := cwDuration("PARIS", 20); d != 43*60*time.Millisecond {
		t.Fatalf("PARIS 20 WPM = %v, chcę 2,58 s", d)
	}
}

// W CW nigdy TX1 (to nośna na stałe): tylko KS/KM5/KY05, kawałki jeden po drugim, Stop = KY00, ptt nietknięte.
func TestCWSendNoTX1(t *testing.T) {
	f := &fakeRig{}
	prevTail, prevQuick := cwTail, cwTestQuick
	defer func() {
		cwStop()
		setRigOverride(nil)
		cwTail, cwTestQuick = prevTail, prevQuick
		setConfig(func(c *Config) { *c = defaultConfig() })
	}()
	setRigOverride(f)
	cwTestQuick = true
	cwTail = 40 * time.Millisecond
	two := 2
	setConfig(func(c *Config) {
		c.TX.Enabled, c.TX.MaxSec = true, 180
		c.CW.LeadSpaces = &two
	})
	ptt.ForceOff("test")

	text := "CQ CQ DE SQ9TN SQ9TN PSE K AND THEN ENOUGH EXTRA WORDS TO CROSS FIFTY CHARS XX"
	d, err := CWSend(text, 22)
	if err != nil {
		t.Fatalf("CWSend: %v", err)
	}
	deadline := time.Now().Add(d + 2*time.Second)
	for cwSending() && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	time.Sleep(100 * time.Millisecond)
	fr := f.frames()
	km, ky := 0, 0
	for _, c := range fr {
		if strings.HasPrefix(c, "TX") {
			t.Fatalf("w CW wysłano %q (nośna na stałe!): %v", c, fr)
		}
		if strings.HasPrefix(c, "KM5") {
			km++
			if len(c) > 3+50+1 {
				t.Fatalf("KM5 za długie: %q", c)
			}
		}
		if c == "KY05;" {
			ky++
		}
	}
	if km < 2 || km != ky {
		t.Fatalf("oczekiwałem >=2 par KM5/KY05, jest KM=%d KY=%d: %v", km, ky, fr)
	}
	if !strings.HasPrefix(fr[1], "KM5  ") { // KS..., potem KM5 z 2 spacjami na początku
		t.Fatalf("brak spacji na początku wiadomości: %v", fr)
	}
	// kolejność: KM5 przed każdym KY05
	last := ""
	for _, c := range fr {
		if c == "KY05;" && !strings.HasPrefix(last, "KM5") {
			t.Fatalf("KY05 bez KM5 przed nim: %v", fr)
		}
		if strings.HasPrefix(c, "KM5") || c == "KY05;" {
			last = c
		}
	}
	f.mu.Lock()
	nk := len(f.keys)
	f.mu.Unlock()
	if nk != 0 || ptt.State().On {
		t.Fatalf("Key()/PTT użyte w CW: keys=%d ptt=%+v", nk, ptt.State())
	}
	if !contains(fr, "KY00;") {
		t.Fatalf("po końcu brak KY00 (stop): %v", fr)
	}
	// Stop w trakcie
	cwTestQuick = false
	f.mu.Lock()
	f.sets = nil
	f.mu.Unlock()
	if _, err := CWSend("CQ DE SQ9TN K", 22); err != nil {
		t.Fatal(err)
	}
	time.Sleep(60 * time.Millisecond)
	cwStop()
	if !contains(f.frames(), "KY00;") || cwSending() {
		t.Fatalf("Stop nie zadziałał: %v", f.frames())
	}
	// limit czasu nadawania
	setConfig(func(c *Config) { c.TX.MaxSec = 10 })
	if _, err := CWSend(strings.Repeat("CQ CQ CQ DE SQ9TN ", 20), 8); err == nil {
		t.Fatal("tekst dłuższy niż limit TX powinien być odrzucony")
	}
}

func contains(l []string, s string) bool {
	for _, x := range l {
		if x == s {
			return true
		}
	}
	return false
}
