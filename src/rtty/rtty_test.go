// SPDX-License-Identifier: GPL-3.0-only
package rtty

import (
	"math/rand"
	"strings"
	"testing"
)

// Pętla zwrotna modulator → demodulator (bez szumu, z szumem, odwrócona polaryzacja, USOS).
func loop(t *testing.T, text string, low float64, usos, rev bool, noise float64, seed int64) string {
	return loop2(t, text, low, usos, rev, rev, noise, seed)
}

func loop2(t *testing.T, text string, low float64, usos, txRev, rxRev bool, noise float64, seed int64) string {
	t.Helper()
	sig := Modulate(text, low, 16000, usos, txRev)
	r := rand.New(rand.NewSource(seed))
	d := NewDecoder(16000, low)
	d.USOS, d.Reverse = usos, rxRev
	var out strings.Builder
	for i := 0; i < len(sig); i += 320 {
		j := min(i+320, len(sig))
		blk := make([]float32, j-i)
		for k := range blk {
			blk[k] = sig[i+k]*0.5 + float32(r.NormFloat64()*noise)
		}
		out.WriteString(d.Push(blk))
	}
	return out.String()
}

func TestLoopback(t *testing.T) {
	for _, tc := range []struct {
		text      string
		usos, rev bool
		noise     float64
	}{
		{"CQ CQ DE SQ9TN 599 599 K", true, false, 0},
		{"UR RST 599 JO90MT", true, false, 0},
		{"UR RST 599 JO90MT", false, false, 0},
		{"CQ CQ DE SQ9TN 599 599 K", true, true, 0},
		{"QTH CZESTOCHOWA, NAME TOM. 73 = TU ?/()+-:'!&#", true, false, 0},
		{"CQ CQ DE SQ9TN 599 599 K", true, false, 0.3}, // SNR ok. 0 dB w paśmie 8 kHz
	} {
		got := loop(t, tc.text, 2125, tc.usos, tc.rev, tc.noise, 7)
		if strings.TrimSpace(got) != tc.text {
			t.Errorf("usos=%v rev=%v noise=%v: %q != %q", tc.usos, tc.rev, tc.noise, got, tc.text)
		}
	}
}

func TestEncodeShifts(t *testing.T) {
	// USOS: po spacji cyfra wymaga ponownego FIGS; bez USOS – nie.
	u, n := Encode("5 5", true), Encode("5 5", false)
	if len(u) != len(n)+1 {
		t.Fatalf("USOS: %v vs %v", u, n)
	}
	if e := Encode("ąA\n", true); len(e) != 4 || e[1] != 3 || e[2] != 8 || e[3] != 2 {
		t.Fatalf("pomijanie spoza ITA2 / CR LF: %v", e)
	}
}

func TestWrongPolarityAndSquelch(t *testing.T) {
	if got := loop2(t, "CQ CQ DE SQ9TN", 2125, true, true, false, 0, 1); strings.Contains(got, "SQ9TN") {
		t.Fatal("odwrócona polaryzacja nie powinna dekodować bez REV")
	}
	// sam szum przy squelchu 0,3 – bez tekstu
	d := NewDecoder(16000, 2125)
	d.Squelch = 0.3
	r := rand.New(rand.NewSource(3))
	x := make([]float32, 16000*3)
	for i := range x {
		x[i] = float32(r.NormFloat64() * 0.2)
	}
	if got := d.Push(x); got != "" {
		t.Fatalf("szum przeszedł przez squelch: %q (q=%.2f)", got, d.Level())
	}
}
