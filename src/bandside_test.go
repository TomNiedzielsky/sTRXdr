// Kliknięcie pasma ma dawać właściwą wstęgę (zgłoszenie Tomka 28.12.2026: 40 m wracało na USB). Yaesu pamięta emisję osobno
// dla każdego pasma, więc program nie może zostawić USB na 40 m ani przy kliknięciu spotu, ani przy wyjściu z modułu.
package main

import (
	"os/exec"
	"strings"
	"testing"
	"time"
)

// Wyjście z modułu na innym paśmie niż wejście: SSB wraca we wstędze pasma, na którym radio teraz stoi.
func TestExitSidebandFollowsBand(t *testing.T) {
	for _, x := range []struct {
		name, mode, fa, md string
		now                uint32
		want               string
	}{
		{"20 m USB → 40 m", "ft8", "FA014250000", "MD02", 7074000, "MD01"},
		{"40 m LSB → 20 m", "cw", "FA007100000", "MD01", 14020000, "MD02"},
		{"40 m LSB → 60 m", "ft8", "FA007100000", "MD01", 5357000, "MD02"},
		{"to samo pasmo", "ft8", "FA007100000", "MD01", 7074000, "MD01"},
		{"40 → 80 m", "ft8", "FA007100000", "MD01", 3573000, "MD01"},
		{"USB na 40 m z wyboru użytkownika", "ft8", "FA007074000", "MD02", 7074000, "MD02"},
		{"CW bez zmian", "ft8", "FA014020000", "MD03", 7074000, "MD03"},
		{"DATA-U bez zmian", "cw", "FA014074000", "MD0C", 7020000, "MD0C"},
		{"brak odczytu QRG", "ft8", "FA014250000", "MD02", 0, "MD02"},
	} {
		saved := map[string]string{"FA": x.fa, "MD0": x.md}
		if got := exitSaved(x.mode, saved, x.now)["MD0"]; got != x.want {
			t.Errorf("%s: %s, chcę %s", x.name, got, x.want)
		}
		if saved["MD0"] != x.md {
			t.Errorf("%s: zmieniony zapis ustawień", x.name)
		}
	}
	// FM 10 m: częstotliwość sprzed modułu wraca zawsze, więc emisja też bez zmian
	if o := exitSaved("fm", map[string]string{"FA": "FA007100000", "MD0": "MD01"}, 29620000); o["MD0"] != "MD01" {
		t.Errorf("FM: %v", o)
	}
}

// bandRig: program połączony z udawanym FT-710 stojącym na 14,074 MHz.
func bandRig(t *testing.T) *fakeYaesu {
	t.Helper()
	fmTestDir(t)
	loadConfig()
	setConfig(func(c *Config) { c.Radio.Model = "ft710" })
	resetDriver()
	f := newFakeYaesu("ft710")
	f.bands = map[string]string{}
	if err := cat.attach(f, "FAKE", 38400, 2, false, false); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cat.Disconnect()
		waitUntil(2*time.Second, func() bool { return !catRun.Load() }) // czytnik portu kończy się przed następnym testem (wspólny sterownik)
	})
	if !waitUntil(10*time.Second, func() bool { return cat.State().FA == 14074000 }) {
		t.Fatal("brak odczytu FA")
	}
	return f
}

// Częstotliwość, a zaraz po niej emisja (tak wysyła je teraz spotClick): do radia idzie najpierw FA, potem MD.
func TestTuneThenModeOrder(t *testing.T) {
	f := bandRig(t)
	for i, x := range []struct {
		hz uint32
		md string
	}{{7100000, "1"}, {14250000, "2"}, {7110000, "1"}} {
		if err := cat.Tune(x.hz); err != nil {
			t.Fatal(err)
		}
		if err := cat.SetMode(x.md); err != nil {
			t.Fatal(err)
		}
		if !waitUntil(5*time.Second, func() bool { fa, md, _, _, _, _ := f.state(); return fa == x.hz && md == x.md }) {
			t.Fatalf("krok %d: radio nie ustawione", i)
		}
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	var seq []string
	for _, g := range f.Got {
		if strings.HasPrefix(g, "FA") && len(g) > 2 || strings.HasPrefix(g, "MD0") && len(g) > 3 {
			seq = append(seq, g)
		}
	}
	if s := strings.Join(seq, " "); s != "FA007100000 MD01 FA014250000 MD02 FA007110000 MD01" {
		t.Fatalf("kolejność ramek: %s", s)
	}
}

func TestSpotOrderJS(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("brak node")
	}
	if out, err := exec.Command("node", "testdata/spotorder_test.js").CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
}

func (f *fakeYaesu) put(fa uint32, md string) {
	f.mu.Lock()
	f.fa, f.md = fa, md
	f.mu.Unlock()
}

// wantRig: radio ma stanąć na hz z emisją md i tak zostać.
func wantRig(t *testing.T, f *fakeYaesu, name string, hz uint32, md string) {
	t.Helper()
	ok := func() bool { fa, m, _, _, _, _ := f.state(); return fa == hz && m == md }
	if !waitUntil(5*time.Second, ok) {
		fa, m, _, _, _, _ := f.state()
		t.Fatalf("%s: radio %d emisja %s, chcę %d emisja %s", name, fa, m, hz, md)
	}
}

// waitSeen: program odczytał z radia ten stan.
func waitSeen(t *testing.T, hz uint32, md string) {
	t.Helper()
	if !waitUntil(8*time.Second, func() bool { s := cat.State(); return s.FA == hz && s.MD == md }) {
		t.Fatalf("program nie widzi %d %s: %+v", hz, md, cat.State())
	}
}

// Zgłoszenie Tomka 2.01.2027 (z jego dziennika: spot bez emisji z 80 m na 20 m zostawił LSB, rano 20 m wróciło na LSB).
func TestJumpSetsSideband(t *testing.T) {
	f := bandRig(t)
	for _, x := range []struct {
		name   string
		fa     uint32
		md     string
		to     uint32
		wantMD string
	}{
		{"80 → 20 m", 3781000, "1", 14201500, "2"},
		{"20 → 40 m", 14250000, "2", 7145000, "1"},
		{"CW zostaje", 14020000, "3", 7020000, "3"},
		{"DATA-U zostaje", 14074000, "C", 7074000, "C"},
		{"USB wybrane na 40 m zostaje na 40 m", 7074000, "2", 7100000, "2"},
	} {
		f.put(x.fa, x.md)
		waitSeen(t, x.fa, x.md)
		if err := tuneUser(cat, x.to); err != nil {
			t.Fatal(err)
		}
		wantRig(t, f, x.name, x.to, x.wantMD)
		time.Sleep(300 * time.Millisecond)
		wantRig(t, f, x.name+" (po chwili)", x.to, x.wantMD)
	}
}

func TestBandButtonFixesSideband(t *testing.T) {
	f := bandRig(t)
	for _, x := range []struct{ name, code, mem, want string }{
		{"20 m z LSB", "05", "14263000 1", "2"},
		{"40 m z USB", "03", "7143000 2", "1"},
		{"20 m z CW", "05", "14020000 3", "3"},
		{"40 m z DATA-U", "03", "7074000 C", "C"},
	} {
		f.mu.Lock()
		f.fa, f.md = 3700000, "1"
		f.bands = map[string]string{"20": x.mem, "40": x.mem}
		f.mu.Unlock()
		if err := bandUser(cat, x.code); err != nil {
			t.Fatal(err)
		}
		time.Sleep(2 * time.Second)
		if _, md, _, _, _, _ := f.state(); md != x.want {
			t.Errorf("%s: emisja %s, chcę %s", x.name, md, x.want)
		}
	}
	// emisja wybrana zaraz po przycisku pasma ma pierwszeństwo
	f.mu.Lock()
	f.bands = map[string]string{"40": "7143000 1"}
	f.mu.Unlock()
	bandUser(cat, "03")
	time.Sleep(200 * time.Millisecond)
	bandSeq.Add(1)
	cat.SetMode("2")
	time.Sleep(2 * time.Second)
	if _, md, _, _, _, _ := f.state(); md != "2" {
		t.Errorf("wybór użytkownika nadpisany: %s", md)
	}
}

// Powrót z modułu na inne pasmo nie może zostawić jego emisji w pamięci pasma, na którym moduł pracował.
func TestRestoreKeepsBandMemory(t *testing.T) {
	f := bandRig(t)
	for i := range 25 { // kilka prób: kolejność zależała od tego, czy radio zdążyło dostać emisję przed częstotliwością
		cat.WaitIdle(2 * time.Second)
		f.put(7074000, "C")
		cat.Restore(map[string]string{"FA": "FA014250000", "MD0": "MD02", "AO": "AO075", "BC0": "BC00", "PC": "PC050"})
		wantRig(t, f, "powrót", 14250000, "2")
		f.mu.Lock()
		mem := f.bands["40"]
		f.mu.Unlock()
		if mem != "7074000 C" {
			t.Fatalf("próba %d: pamięć 40 m: %q", i, mem)
		}
	}
}

// METEO włączone kliknięciem częstotliwości (Tomek 2.01.2027, 14,217 USB → 7880): program zna jeszcze dawne USB, a moduł wysłał już DATA-U.
// Strojenie nie może przestawić radia na LSB.
func TestTuneInModuleKeepsMode(t *testing.T) {
	f := bandRig(t)
	if err := cat.SetMode("2"); err != nil {
		t.Fatal(err)
	}
	if !waitUntil(5*time.Second, func() bool { return cat.State().MD == "2" }) {
		t.Fatal("brak USB")
	}
	setConfig(func(c *Config) { c.Modes.Active = "wx" })
	defer setConfig(func(c *Config) { c.Modes.Active = "" })
	if err := tuneUser(cat, 7878100); err != nil {
		t.Fatal(err)
	}
	time.Sleep(700 * time.Millisecond)
	if fa, md, _, _, _, _ := f.state(); fa != 7878100 || md != "2" {
		t.Fatalf("radio: %d Hz, emisja %s", fa, md)
	}
}
