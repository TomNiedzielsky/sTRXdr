// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"bytes"
	"testing"
)

// 2.2.0 (t607): moduł CW nie zmienia QRG przy wejściu (opcja domyślnie wyłączona), wyjście nie cofa QRG,
// gdy wejście jej nie zmieniło albo użytkownik przestroił radio w module.
func TestV220PlanAndExitFA(t *testing.T) {
	if planOnEnter("cw") {
		t.Fatal("CW: QRG z bandplanu domyślnie wyłączone")
	}
	if !planOnEnter("ft8") || !planOnEnter("psk31") {
		t.Fatal("FT8/PSK31: QRG z bandplanu jak dotąd")
	}
	saved := map[string]string{"FA": "FA003506500", "MD0": "MD03"}
	if _, ok := exitFA(saved, 3506500)["FA"]; ok {
		t.Fatal("wejście nie zmieniło QRG – wyjście nie może jej cofać")
	}
	saved[planFAKey] = "14074000"
	out := exitFA(saved, 14074000)
	if out["FA"] == "" || out[planFAKey] != "" {
		t.Fatalf("radio na QRG planu – wyjście wraca na QRG sprzed modułu: %v", out)
	}
	if _, ok := exitFA(saved, 14080000)["FA"]; ok {
		t.Fatal("użytkownik przestroił radio w module – QRG zostaje")
	}
	if saved["MD0"] != "MD03" || exitFA(saved, 0)["MD0"] != "MD03" {
		t.Fatal("emisja i reszta ustawień zawsze wracają")
	}
}

func TestV220MigratePSKConf(t *testing.T) {
	m := migratePSKConf(map[string]string{"MD0": "MD0C", "PL": "PL000", "PR0": "PR01", "PC": "PC030"})
	if m["PL"] != "PL001" || m["PR0"] != "" || m["SH0"] != "SH0018" || m["EX010420"] != "EX0104201500" || m["PC"] != "PC030" {
		t.Fatalf("migracja PSK: %v", m)
	}
}

func TestV220IC7300BandSideband(t *testing.T) {
	d := newIC7300(0x94)
	d.modeOK, d.icMode, d.icFil = true, 0x01, 1 // USB
	b, err := d.Encode("BS03;")                 // 40 m → LSB
	if err != nil || !bytes.Contains(b, []byte{0x06, 0x00, 0x01, 0xFD}) {
		t.Fatalf("40 m: % X %v", b, err)
	}
	if len(civFrames(b)) != 2 {
		t.Fatalf("dwie osobne ramki CI-V: % X", b)
	}
	d.icMode = 0x00
	b, _ = d.Encode("BS05;") // 20 m → USB
	if !bytes.Contains(b, []byte{0x06, 0x01, 0x01, 0xFD}) {
		t.Fatalf("20 m: % X", b)
	}
	d.icMode = 0x03 // CW – bez zmiany emisji
	if b, _ = d.Encode("BS03;"); len(civFrames(b)) != 1 {
		t.Fatalf("CW: tylko QRG: % X", b)
	}
}

func TestV220FTDX101DataShift(t *testing.T) {
	d := newFTDX101()
	b, err := d.Encode("EX0104201500;")
	if err != nil || string(b) != "EX0104051500;" {
		t.Fatalf("DATA SHIFT FTDX101D: %q %v", b, err)
	}
}

// Odstrojenie o 800 Hz (strojenie skrzynki) nie wraca przy wyłączaniu FT8/FT4; dalsza częstotliwość wraca jak dotąd.
func TestExitFTStaysNearPlan(t *testing.T) {
	for _, c := range []struct {
		mode, fa string
		back     bool
	}{{"ft8", "FA014074800", false}, {"ft4", "FA014073200", false}, {"ft8", "FA014195000", true}, {"ft8", "FA014070900", true}, {"psk31", "FA014074800", true}} {
		out := exitSaved(c.mode, map[string]string{"FA": c.fa, "MD0": "MD02", planFAKey: "14074000"}, 14074000)
		if (out["FA"] != "") != c.back || out["MD0"] != "MD02" {
			t.Errorf("%s po %s: %v", c.mode, c.fa, out)
		}
	}
}
