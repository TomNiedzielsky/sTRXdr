// SPDX-License-Identifier: GPL-3.0-only
// Port dla HRD Logbook (hrdsrv.go): pytania i odpowiedzi jak HRD Rig Control, klik w spot, żadnego nadawania.
package main

import (
	"fmt"
	"io"
	"net"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func hrdDial(t *testing.T) (net.Conn, func(string) string) {
	t.Helper()
	s, err := startSrv("127.0.0.1:0", talkHRD)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.close)
	c, err := net.Dial("tcp", fmt.Sprintf("127.0.0.1:%d", s.port()))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	return c, func(q string) string {
		t.Helper()
		c.SetDeadline(time.Now().Add(5 * time.Second))
		c.Write(hrdEncode(q))
		a, err := hrdRead(c)
		if err != nil {
			t.Fatalf("%q: %v", q, err)
		}
		return a
	}
}

func TestHRDEncode(t *testing.T) {
	want := "\x16\x00\x00\x00\xcd\xab\x34\x12\x34\x12\xcd\xab\x00\x00\x00\x00O\x00K\x00\x00\x00"
	if got := string(hrdEncode("OK")); got != want {
		t.Fatalf("%q, oczekiwano %q", got, want)
	}
}

func TestHRDCommands(t *testing.T) {
	old := hrdModeWait
	hrdModeWait = time.Millisecond
	t.Cleanup(func() { hrdModeWait = old })
	rig := newCsRig()
	csTestPTT(t, rig, true) // nadawanie w Ustawieniach włączone, a przez ten port i tak się nie da
	_, ask := hrdDial(t)
	list := hrdModeList()
	for _, c := range [][2]string{
		{"get id", "Ham Radio Deluxe"}, {"get context", "1"}, {"[1] get radios", "1:" + hrdRadioName()},
		{"[1] get frequency", "14074000"}, {"get frequencies", "14074000-14074000"},
		{"[1] get dropdowns\t[1] get buttons\t[1] get sliders", "Mode\t\t"},
		{"get dropdown-text {Mode}", "Mode:USB"},
		{"[1] get freqx", "14074000$14074000$0$USB$" + list + "$USB$" + list + "$0"},
		{"get freqt", "14074000$14074000$0$USB$" + list + "$USB$" + list + "$0$XML-ordered"},
		{"[1] set spot-hz 7155000 0 LSB normal", "OK"}, {"get dropdown-text Main~Mode", "Mode:LSB"},
		{"set spot-hz 7155000 0 LSB normal", "OK"},   // już tam stoi – nic do radia
		{"set spot-hz 14080000 0 C4FM normal", "OK"}, // nieznana emisja – sama częstotliwość
		{"set dropdown {Mode} {CW} 2", "OK"}, {"set dropdown Mode WFM 5", "ERROR"},
		{"set frequency-hz 7012500", "OK"}, {"set frequencies-hz 7012500 7020000", "OK"}, {"get frequencies", "7012500-7020000"},
		{"set button-select TX 1", "ERROR"}, {"set button-select {Tune} 1", "ERROR"},
		{"set frequency-hz abc", ""}, {"get slider-pos Volume", ""}, {"nonsense", ""},
	} {
		if got := ask(c[0]); got != c[1] {
			t.Errorf("%q → %q, oczekiwano %q", c[0], got, c[1])
		}
	}
	rig.mu.Lock()
	defer rig.mu.Unlock()
	if fmt.Sprint(rig.tunes, rig.modes, rig.cmds) != "[7155000 7155000 14080000 7012500] [1 3] [FB007020000;]" || len(rig.keys) != 0 {
		t.Fatalf("do radia: %v %v %v, PTT %v", rig.tunes, rig.modes, rig.cmds, rig.keys)
	}
}

func TestHRDModeNames(t *testing.T) {
	for _, m := range hrdModes {
		for _, n := range m.names {
			if hrdModeCode(n) != m.code {
				t.Errorf("%s → %q, oczekiwano %q", n, hrdModeCode(n), m.code)
			}
		}
	}
}

// Strona WWW w przeglądarce nie może sterować radiem przez ten port.
func TestHRDRejectsWeb(t *testing.T) {
	rig := newCsRig()
	csTestPTT(t, rig, true)
	c, _ := hrdDial(t)
	c.SetDeadline(time.Now().Add(5 * time.Second))
	c.Write([]byte("POST / HTTP/1.1\r\n\r\nset frequency-hz 7000000\r"))
	if b, _ := io.ReadAll(c); len(b) != 0 {
		t.Fatalf("odpowiedź na HTTP: %q", b)
	}
	if n, _, _ := rig.counts(); n != 0 {
		t.Fatal("strona WWW przestroiła radio")
	}
}

// Prawdziwa droga CAT: po zmianie emisji częstotliwość musi pójść do radia jeszcze raz, ZA poleceniem emisji.
func TestHRDSpotOrder(t *testing.T) {
	r := startRadio101(t)
	until := time.Now().Add(5 * time.Second)
	for cat.State().MD != "2" && time.Now().Before(until) {
		time.Sleep(20 * time.Millisecond)
	}
	if err := hrdSpot(7155000, "1"); err != nil {
		t.Fatal(err)
	}
	var got []string
	for until = time.Now().Add(3 * time.Second); len(got) < 3 && time.Now().Before(until); time.Sleep(20 * time.Millisecond) {
		got = slices.DeleteFunc(r.sent(), func(s string) bool { return s != "MD01;" && !strings.HasPrefix(s, "FA0") })
	}
	if fmt.Sprint(got) != "[FA007155000; MD01; FA007155000;]" {
		t.Fatalf("do radia poszło %v", got)
	}
}

// Scott 2.01.2027 (FTDX10): HRD Logbook się zgłosił, a radio nie było połączone – dostał częstotliwość 0 i „nie działa”.
// Teraz program łączy radio sam i już pierwsza odpowiedź jest dobra; po „Rozłącz” niczego nie otwiera.
func TestHRDConnectsRadio(t *testing.T) {
	dataDirOverride = t.TempDir()
	oldC, auto := hrdConnect, getConfig().CAT.AutoConnect
	setRigOverride(nil)
	catManualOff.Store(false)
	setConfig(func(c *Config) { c.CAT.AutoConnect = false })
	var tries atomic.Int32
	rig := newCsRig()
	hrdConnect = func() (string, error) { tries.Add(1); setRigOverride(rig); return "COM4", nil }
	t.Cleanup(func() {
		hrdConnect = oldC
		setRigOverride(nil)
		catManualOff.Store(false)
		setConfig(func(c *Config) { c.CAT.AutoConnect = auto })
		dataDirOverride = ""
	})
	c, ask := hrdDial(t)
	if got := ask("get frequency"); got != "14074000" || tries.Load() != 1 {
		t.Fatalf("częstotliwość %q, prób %d", got, tries.Load())
	}
	c.Close()
	_, ask = hrdDial(t) // radio już jest – bez ponownego łączenia
	if ask("get frequency"); tries.Load() != 1 {
		t.Fatal("łączy połączone radio")
	}
	setRigOverride(nil)
	catManualOff.Store(true)
	_, ask = hrdDial(t)
	if got := ask("get frequency"); got != "0" || tries.Load() != 1 {
		t.Fatalf("po „Rozłącz”: %q, prób %d", got, tries.Load())
	}
}
