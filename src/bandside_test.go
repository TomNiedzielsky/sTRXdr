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

// Częstotliwość, a zaraz po niej emisja (tak wysyła je teraz spotClick): do radia idzie najpierw FA, potem MD.
func TestTuneThenModeOrder(t *testing.T) {
	fmTestDir(t)
	loadConfig()
	setConfig(func(c *Config) { c.Radio.Model = "ft710" })
	resetDriver()
	f := newFakeYaesu("ft710")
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
