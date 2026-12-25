// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"strings"
	"testing"

	"sq9tn/strxdr/sstv"
)

// 25.12.2026: moduł SSTV ustawia pełny filtr radia (przy 500 Hz nagłówek obrazu nie przechodzi) – jak PSK31,
// także przy ustawieniach zapisanych wcześniej; poprzednia szerokość jest zapamiętana do przywrócenia.
func TestSSTVPassband(t *testing.T) {
	loadConfig()
	old, oldModes := getConfig().Radio.Model, getConfig().Modes
	defer func() { setConfig(func(c *Config) { c.Radio.Model, c.Modes = old, oldModes }); resetDriver() }()
	for _, conf := range []map[string]string{nil, {"MD0": "MD0C", "PC": "PC025"}} {
		setConfig(func(c *Config) { c.Radio.Model, c.Modes.SSTVConf = "ft710", conf })
		resetDriver()
		c := modeConf("sstv")
		if c["SH0"] != "SH0018" || c["EX010420"] != "EX0104201500" {
			t.Fatalf("SSTV bez pełnego filtra: %v", c)
		}
		if q := strings.Join(snapshotKeys(c), ""); !strings.Contains(q, "SH0;") || !strings.Contains(q, "EX010420;") {
			t.Fatalf("filtr nie zapamiętany do przywrócenia: %s", q)
		}
	}
	setConfig(func(c *Config) { c.Modes.SSTVConf = map[string]string{"SH0": "SH0016"} })
	if modeConf("sstv")["SH0"] != "SH0016" {
		t.Fatal("własna szerokość użytkownika ma zostać")
	}
}

// Na 160/80/40 m SSTV jest na LSB (DATA-L), wyżej i na 60 m USB; własna emisja z ustawień zostaje.
func TestSSTVSideband(t *testing.T) {
	loadConfig()
	for hz, want := range map[uint32]string{1890000: "MD08", 3735000: "MD08", 7074000: "MD08", 5357000: "MD0C", 14230000: "MD0C", 28680000: "MD0C", 0: "MD0C"} {
		c := map[string]string{"MD0": "MD0C"}
		if sstvSideband(c, hz); c["MD0"] != want {
			t.Errorf("%d Hz: %s, ma być %s", hz, c["MD0"], want)
		}
	}
	c := map[string]string{"MD0": "MD02"}
	if sstvSideband(c, 7165000); c["MD0"] != "MD02" {
		t.Error("własna emisja zmieniona")
	}
	if PlanFreq("sstv", 7074000) != 7165000 || PlanFreq("sstv", 3600000) != 3735000 {
		t.Error("częstotliwości SSTV 40/80 m")
	}
}

// Ręczny tryb odbioru z okna; po ponownym włączeniu modułu znów Auto.
func TestSSTVRxModeCmd(t *testing.T) {
	sstvRxStart()
	defer sstvRxStop()
	cl := &Client{Local: true, text: make(chan []byte, 4)}
	head := func() []int16 { // nagłówek Martin M1 i kilka linii
		m := sstv.ByName("Martin M1")
		sig := sstv.Encode(m, &sstv.Image{W: m.W, H: m.H, Pix: make([]uint8, m.W*m.H*3)}, 16000)[:3*16000]
		out := make([]int16, 8000, 8000+len(sig))
		for _, v := range sig {
			out = append(out, int16(v*9000))
		}
		return out
	}
	mode := func() string { sstvState.Lock(); defer sstvState.Unlock(); return sstvState.rxMode }
	handleSSTV(cl, "sstvRxMode", []byte(`{"mode":"Scottie S1"}`))
	if sstvPush(head()); mode() != "Scottie S1" {
		t.Fatalf("ręcznie: %s", mode())
	}
	sstvRxStart()
	if sstvPush(head()); mode() != "Martin M1" {
		t.Fatalf("po włączeniu modułu ma być Auto: %s", mode())
	}
}
