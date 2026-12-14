// SPDX-License-Identifier: GPL-3.0-only
package psk

import (
	"math"
	"math/rand"
	"strings"
	"testing"
)

// 2.0.4: blokada szumu, wykrywanie nośnej, filtr znaków i pętla modulator → szum → demodulator.

func pushAll(d *Decoder, x []float32) string {
	var b strings.Builder
	for i := 0; i < len(x); i += 320 {
		e := i + 320
		if e > len(x) {
			e = len(x)
		}
		b.WriteString(d.Push(x[i:e]))
	}
	return b.String()
}

func noise(r *rand.Rand, n int, sd float64) []float32 {
	x := make([]float32, n)
	for i := range x {
		x[i] = float32(r.NormFloat64() * sd)
	}
	return x
}

func TestSquelchPureNoiseSilent(t *testing.T) {
	for seed := int64(1); seed <= 3; seed++ {
		r := rand.New(rand.NewSource(seed))
		d := NewDecoder(16000, 31.25, 1500)
		d.Squelch = 6
		if out := pushAll(d, noise(r, 16000*180, 0.1)); out != "" {
			t.Fatalf("szum (seed %d) dał tekst: %q", seed, out)
		}
		if d.SNR() > 6 {
			t.Errorf("SNR szumu %.1f dB", d.SNR())
		}
	}
}

func TestSquelchCarrierSilent(t *testing.T) {
	r := rand.New(rand.NewSource(4))
	x := noise(r, 16000*120, 0.05)
	for i := range x {
		x[i] += float32(0.2 * math.Sin(2*math.Pi*1512*float64(i)/16000))
	}
	d := NewDecoder(16000, 31.25, 1500)
	d.Squelch = 6
	if out := pushAll(d, x); out != "" {
		t.Fatalf("nośna bez modulacji dała tekst: %q", out)
	}
}

func TestLoopbackNoiseWithSquelch(t *testing.T) {
	msg := "CQ CQ DE SQ9TN SQ9TN PSE K"
	for _, off := range []float64{0, 12, -18} {
		r := rand.New(rand.NewSource(2))
		sig := Modulate(msg, 1500+off, 16000, 31.25)
		x := noise(r, 16000*2+len(sig), 0.1)
		for i, v := range sig {
			x[16000+i] += v * 0.05
		}
		d := NewDecoder(16000, 31.25, 1500) // klik obok sygnału – AFC dociąga
		d.Squelch = 6
		got := pushAll(d, x)
		if !strings.Contains(got, "DE SQ9TN SQ9TN PSE K") {
			t.Fatalf("odstrojenie %+.0f Hz: %q", off, got)
		}
		if strings.ContainsAny(got, "\x00\x01\x02\x07\x7f") {
			t.Fatalf("znaki sterujące: %q", got)
		}
	}
}

func TestControlCharsDropped(t *testing.T) {
	sig := Modulate("AB\x01\x02\x1bCD\r\nEF", 1500, 16000, 31.25)
	d := NewDecoder(16000, 31.25, 1500)
	got := pushAll(d, append(append(make([]float32, 8000), sig...), make([]float32, 8000)...))
	if !strings.Contains(got, "ABCD\nEF") {
		t.Fatalf("filtr znaków: %q", got)
	}
}

func TestModulatorShape(t *testing.T) {
	sig := Modulate("E", 1000, 16000, 31.25)
	// 32 symbole preambuły + "E" (1110111) + "00" + 32 nośnej + wyciszenie, 512 próbek / symbol (31,25 Bd)
	if len(sig) != 512*(32+9+32+1) {
		t.Fatalf("długość %d", len(sig))
	}
	for _, v := range sig {
		if v > 1 || v < -1 {
			t.Fatal("amplituda > 1")
		}
	}
	if math.Abs(float64(sig[len(sig)-1])) > 0.02 {
		t.Fatal("brak łagodnego wyciszenia na końcu")
	}
}
