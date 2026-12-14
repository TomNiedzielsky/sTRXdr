// SPDX-License-Identifier: GPL-3.0-only
package psk

import (
	"math"
	"math/rand"
	"strings"
	"testing"
)

func TestVaricodeUnique(t *testing.T) {
	seen := map[string]bool{}
	for i, v := range varicode {
		if seen[v] || strings.Contains(v, "00") || v[0] != '1' || v[len(v)-1] != '1' {
			t.Fatalf("zły kod %d %q", i, v)
		}
		seen[v] = true
	}
}

func loop(t *testing.T, baud, fc, off, snrNoise float64) string {
	msg := "CQ CQ DE SQ9TN SQ9TN PSE K"
	sig := Modulate(msg, fc+off, 16000, baud)
	r := rand.New(rand.NewSource(1))
	pad := make([]float32, 8000)
	all := append(append(append([]float32{}, pad...), sig...), pad...)
	for i := range all {
		all[i] = all[i]*0.3 + float32(r.NormFloat64()*snrNoise)
	}
	d := NewDecoder(16000, baud, fc)
	var got strings.Builder
	fEnd := 0.0
	for i := 0; i < len(all); i += 320 {
		e := i + 320
		if e > len(all) {
			e = len(all)
		}
		got.WriteString(d.Push(all[i:e]))
		if e <= len(pad)+len(sig)-2000 {
			fEnd = d.Freq()
		}
	}
	if math.Abs(fEnd-(fc+off)) > 3 {
		t.Errorf("AFC: %.1f Hz, sygnał %.1f Hz", fEnd, fc+off)
	}
	return got.String()
}

func TestLoopbackBPSK31(t *testing.T) {
	if g := loop(t, 31.25, 1000, 0, 0.02); !strings.Contains(g, "DE SQ9TN SQ9TN PSE K") {
		t.Fatalf("BPSK31: %q", g)
	}
}

func TestLoopbackBPSK31WithOffsetAndNoise(t *testing.T) {
	if g := loop(t, 31.25, 1500, 4, 0.08); !strings.Contains(g, "SQ9TN PSE K") {
		t.Fatalf("BPSK31 AFC+szum: %q", g)
	}
	if g := loop(t, 31.25, 1500, -20, 0.2); !strings.Contains(g, "SQ9TN PSE K") { // klik 20 Hz obok
		t.Fatalf("BPSK31 AFC+szum: %q", g)
	}
}

func TestLoopbackBPSK63(t *testing.T) {
	if g := loop(t, 62.5, 1200, 0, 0.02); !strings.Contains(g, "DE SQ9TN SQ9TN PSE K") {
		t.Fatalf("BPSK63: %q", g)
	}
}
