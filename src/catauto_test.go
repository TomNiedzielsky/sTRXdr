// SPDX-License-Identifier: GPL-3.0-only
package main

import "testing"

func TestResolveCatPort(t *testing.T) {
	enh := portInfo{Name: "COM7", VID: "10C4", PID: "EA70", Product: "Silicon Labs Dual CP2105 USB to UART Bridge: Enhanced COM Port (COM7)"}
	std := portInfo{Name: "COM6", VID: "10C4", PID: "EA70", Product: "Silicon Labs Dual CP2105 USB to UART Bridge: Standard COM Port (COM6)"}
	bt := portInfo{Name: "COM3", Product: "Standardowy port szeregowy przez Bluetooth (COM3)"}
	noName1 := portInfo{Name: "COM12", VID: "10c4", PID: "ea70", Product: "CP2105 Dual USB to UART Bridge Controller"}
	noName2 := portInfo{Name: "COM11", VID: "10C4", PID: "EA70", Product: "CP2105 Dual USB to UART Bridge Controller"}
	cases := []struct {
		name, saved string
		ports       []portInfo
		want        string
	}{
		{"zapisany jest", "COM6", []portInfo{bt, std, enh}, "COM6"},
		{"zapisany jest (wielkość liter)", "com7", []portInfo{bt, std, enh}, "COM7"},
		{"inny komputer – inny numer, wybierz Enhanced", "COM4", []portInfo{bt, std, enh}, "COM7"},
		{"pusty zapis – Enhanced", "", []portInfo{std, enh}, "COM7"},
		{"bez nazw – najniższy COM CP2105", "COM4", []portInfo{bt, noName1, noName2}, "COM11"},
		{"port jeszcze niegotowy (brak CP2105)", "COM7", []portInfo{bt}, ""},
		{"tylko Standard – nie wybieraj", "COM7", []portInfo{std}, ""},
		{"pusta lista", "COM7", nil, ""},
	}
	for _, c := range cases {
		if got := resolveCatPort(c.saved, c.ports); got != c.want {
			t.Errorf("%s: %q, chcę %q", c.name, got, c.want)
		}
	}
}

func TestCatAutoNotDisabledByDisconnect(t *testing.T) {
	// „Rozłącz” wstrzymuje autopołączenie tylko w sesji – zapisane AutoConnect zostaje
	dataDirOverride = t.TempDir()
	defer func() { dataDirOverride = "" }()
	setConfig(func(cc *Config) { cc.CAT.AutoConnect = true; cc.CAT.Port = "COM7" })
	catUserDisconnect()
	loadConfig() // jak po restarcie programu
	if !getConfig().CAT.AutoConnect {
		t.Fatal("catDisconnect wyłączył zapisane autopołączenie")
	}
	if !catManualOff.Load() {
		t.Fatal("brak wstrzymania w sesji")
	}
	catManualOff.Store(false)
}

// Samo zaznaczenie „Łącz automatycznie przy starcie” ma przetrwać restart (bez klikania „Połącz CAT”).
func TestCatAutoSavedAtOnce(t *testing.T) {
	dataDirOverride = t.TempDir()
	defer func() { dataDirOverride = "" }()
	setConfig(func(cc *Config) { cc.CAT = CATConf{Port: "COM18", Baud: 38400, StopBits: 1} })
	run := func(local bool, v string) bool {
		raw := []byte(`{"cmd":"catAuto","value":"` + v + `"}`)
		if !handleCmdX(nil, &Client{Local: local, text: make(chan []byte, 4)}, &cmdMsg{Cmd: "catAuto", Value: v}, raw) {
			t.Fatal("polecenie catAuto nieobsłużone")
		}
		loadConfig() // jak po restarcie programu
		return getConfig().CAT.AutoConnect
	}
	if run(false, "on") {
		t.Fatal("zdalnie nie wolno zmieniać")
	}
	if !run(true, "on") {
		t.Fatal("zaznaczenie zginęło po restarcie")
	}
	if c := getConfig().CAT; c.Port != "COM18" || c.Baud != 38400 {
		t.Fatalf("zmieniły się ustawienia portu: %+v", c)
	}
	if run(true, "off") {
		t.Fatal("odznaczenie nie zapisane")
	}
}
