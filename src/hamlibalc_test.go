// SPDX-License-Identifier: GPL-3.0-only
// Mierniki przy nadawaniu przez Hamlib (Leszek 31.12, FT-991A: radio pokazywało ALC, program wcale; PO i COMP też nie).
package main

import (
	"fmt"
	"slices"
	"testing"
	"time"
)

// Program ma naprawdę pytać radio o mierniki. Pozycja VS (przy Hamlib: sprawdzanie
// mierników PO, ALC i COMP) zawsze wypadała na podmianę na pollMid/pollSlow i pytania nigdy nie szły.
func TestHamlibMeterProbePolled(t *testing.T) {
	d := hlDrv(t, "ft991-472")
	if p := pollPlanFor(d); !slices.Contains(p.list, "VS;") || !p.keep["VS;"] {
		t.Fatal("VS nigdy nie idzie do radia, mierniki przy nadawaniu nie ruszą")
	}
	for range hlMeters {
		hlEnc(d, "VS;")
	}
	if pollPlanFor(d).keep["VS;"] {
		t.Fatal("po sprawdzeniu mierników VS dalej zabiera miejsce odczytom przycisków")
	}
}

// Każde radio czyta przy nadawaniu PO, SWR, ALC i COMP.
func TestTXMetersAllRigs(t *testing.T) {
	for _, id := range []string{"ft710", "ftdx101d", "ftdx10", "ftdx3000", "ft891", "ic7300", "ic7300mk2", "ic7610"} {
		d := newDriver(id)
		if d.ID() != id {
			t.Fatalf("%s: nieznane radio", id)
		}
		for _, c := range []string{"RM3;", "RM4;", "RM5;", "RM6;"} {
			if !d.Supports(c) || !slices.Contains(pollTX, c) {
				t.Errorf("%s: brak odczytu %s przy nadawaniu", id, c)
			}
		}
	}
}

// Yaesu, Hamlib 4.7: ALC bez umownej tabeli Hamlib; FT-991A ma pełną skalę przy ok. 69 (pomiar Leszka 31.12).
func TestHamlibRawALC(t *testing.T) {
	d := hlDrv(t, "ft991-472")
	for i, w := range []string{"+l RFPOWER_METER", hamlibRawALC, "+l COMP_METER", "-"} {
		if g := hlEnc(d, "VS;"); g != w {
			t.Fatalf("pytanie %d: %q, chcę %q", i, g, w)
		}
	}
	if d.Supports("RM4;") {
		t.Fatal("ALC niesprawdzone, a już czytane przy TX")
	}
	// odpowiedź prawdziwego rigctld 4.7.2: bajt 0 zamiast końca linii
	if g := hlDec(d, "send_cmd: RM4;\nReply: RM4034;\x00RPRT 0\nget_freq:\nFrequency: 14195000\nRPRT 0\n"); g != "RM4126000 FA014195000" {
		t.Fatalf("ALC: %q", g)
	}
	if g := hlEnc(d, "RM4;"); g != hamlibRawALC {
		t.Fatalf("ALC przy TX: %q", g)
	}
	if g := hlDec(d, "send_cmd: RM4;\nReply: RM4255000;\x00RPRT 0\n"); g != "RM4255000" {
		t.Fatalf("ALC 6 cyfr: %q", g)
	}
	for raw, w := range map[string]string{"005": "018", "034": "126", "038": "140", "069": "255"} { // głośność 11%, połowa, 13% i 33–100%
		if g := hlDec(d, "send_cmd: RM4;\nReply: RM4"+raw+";\x00RPRT 0\n"); g != "RM4"+w+"000" {
			t.Errorf("FT-991A, z radia %s: %q, chcę %s", raw, g, w)
		}
	}
	hamlibNow.Load().alcMax = 0 // inne radia Yaesu: bez zmian
	if g := hlDec(d, "send_cmd: RM4;\nReply: RM4127;\x00RPRT 0\n"); g != "RM4127000" {
		t.Errorf("bez własnej skali: %q", g)
	}
}

// Radio nie odpowiada na surowe pytanie → zwykły odczyt Hamlib. Starszy Hamlib i inne marki: od razu zwykły.
func TestHamlibRawALCFallback(t *testing.T) {
	for i, r := range []string{"Reply: RPRT 0\n", "Reply: ?;\x00RPRT 0\n", "RPRT -5\n"} {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			d := hlDrv(t, "ft991-472")
			hlEnc(d, "VS;")
			hlEnc(d, "VS;")
			if g := hlDec(d, "send_cmd: RM4;\n"+r); g != "" {
				t.Fatalf("pusta odpowiedź dała %q", g)
			}
			if g := hlEnc(d, "VS;"); g != "+l ALC" {
				t.Fatalf("po nieudanej próbie: %q", g)
			}
			hlDec(d, "get_level: ALC\n0.5\nRPRT 0\n")
			if g := hlEnc(d, "RM4;"); g != "+l ALC" {
				t.Fatalf("ALC przy TX: %q", g)
			}
		})
	}
	for _, f := range []string{"ft991-455", "ts590-472"} {
		d := hlDrv(t, f)
		hlEnc(d, "VS;")
		if g := hlEnc(d, "VS;"); g != "+l ALC" {
			t.Errorf("%s: %q", f, g)
		}
	}
}

// Nadawanie z mikrofonu radia (nie z programu): mierniki też mają być pytane, inaczej SWR, PO i ALC stoją na „—”.
func TestHamlibMicTXMeters(t *testing.T) {
	m := newMockRig(14195000)
	m.noSWR = false
	useRadio(t, "hamlib", HamlibConf{Mode: "external", Host: "127.0.0.1", TCPPort: mockListen(t, m)})
	if err := cat.ConnectHamlib(getConfig().Radio.Hamlib); err != nil {
		t.Fatal(err)
	}
	defer cat.Disconnect()
	hlWait(t, "odczyt FA", 3*time.Second, func() bool { return cat.State().FA == 14195000 })
	set := func(v int) { m.mu.Lock(); m.ptt = v; m.mu.Unlock() }
	set(1)
	hlWait(t, "SWR przy nadawaniu z mikrofonu radia", 4*time.Second, func() bool { s := cat.State(); return s.TX == 2 && s.RadioTX && s.SWR == 48 })
	set(0)
	hlWait(t, "powrót do odbioru", 3*time.Second, func() bool { s := cat.State(); return s.TX == 0 && !s.RadioTX })
	if m.count("T 1") != 0 {
		t.Fatal("program sam włączył nadawanie")
	}
}

// Operator odstroił się o 800 Hz do skrzynki, wrócił gałką i od razu włączył FT8: program widzi jeszcze 14.074.800. Ma zapamiętać
// to, gdzie radio stoi naprawdę – inaczej wyłączenie modułu przesuwa je o 800 Hz (Leszek 31.12, FT-991A).
func TestFT8EnterRemembersRealFreq(t *testing.T) {
	m := newMockRig(14074800)
	useRadio(t, "hamlib", HamlibConf{Mode: "external", Host: "127.0.0.1", TCPPort: mockListen(t, m)})
	if err := cat.ConnectHamlib(getConfig().Radio.Hamlib); err != nil {
		t.Fatal(err)
	}
	defer cat.Disconnect()
	hlWait(t, "odczyt FA", 3*time.Second, func() bool { return cat.State().FA == 14074800 })
	m.mu.Lock()
	m.freq = 14074000 // gałka
	m.mu.Unlock()
	if err := ModeEnter("ft8"); err != nil {
		t.Fatal(err)
	}
	saved := getConfig().Modes.Saved["FA"]
	ModeExit()
	if saved != "FA014074000" {
		t.Errorf("zapamiętano %q", saved)
	}
	if hz, _, _, _ := m.get(); hz != 14074000 {
		t.Errorf("po wyłączeniu modułu radio na %d", hz)
	}
}

// Gałka ruszona tuż przed włączeniem FT8: program widzi jeszcze 14.074.000, a radio stoi na 14.074.800 (Leszek 31.12).
func TestFT8EnterSendsFreqAlways(t *testing.T) {
	m := newMockRig(14074000)
	useRadio(t, "hamlib", HamlibConf{Mode: "external", Host: "127.0.0.1", TCPPort: mockListen(t, m)})
	if err := cat.ConnectHamlib(getConfig().Radio.Hamlib); err != nil {
		t.Fatal(err)
	}
	defer cat.Disconnect()
	hlWait(t, "odczyt FA", 3*time.Second, func() bool { return cat.State().FA == 14074000 })
	if err := ModeEnter("ft8"); err != nil {
		t.Fatal(err)
	}
	defer ModeExit()
	hlWait(t, "FA wysłane mimo tej samej częstotliwości", 3*time.Second, func() bool { return m.count("F 14074000") > 0 })
}

// Każdy odczyt ALC ma swój numer, także gdy wartość jest ta sama – AUTO odróżnia po nim świeży odczyt od powtórzonego stanu.
func TestALCReadingNumber(t *testing.T) {
	c := &Cat{}
	c.handle("RM4100000")
	c.handle("RM4100000")
	if s := c.st; s.ALC != 100 || s.ALCN != 2 {
		t.Fatalf("ALC %d, odczyt nr %d", s.ALC, s.ALCN)
	}
}
