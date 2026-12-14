// SPDX-License-Identifier: GPL-3.0-only
package psk

import (
	"math"
	"math/rand"
	"testing"
)

// idlePSK: ciągłe odwrócenia fazy (idle BPSK) z opcjonalnymi produktami 3. rzędu o znanym poziomie imdDB (np. -26).
// Dwa tony idle ±baud/2 mają amplitudę 0,5; tony IMD ±3·baud/2 mają amplitudę 0,5·10^(imdDB/20).
func idlePSK(fc, fs, baud float64, symbols int, imdDB float64) []float32 {
	n := int(math.Round(fs / baud))
	out := make([]float32, n*symbols)
	ph, p3p, p3m := 0.0, 0.0, 0.0
	w := 2 * math.Pi * fc / fs
	half := baud / 2
	w3p := 2 * math.Pi * (fc + 3*half) / fs
	w3m := 2 * math.Pi * (fc - 3*half) / fs
	aImd := 0.5 * math.Pow(10, imdDB/20)
	sign := 1.0
	for s := 0; s < symbols; s++ {
		for k := 0; k < n; k++ {
			a := sign * math.Cos(math.Pi*float64(k)/float64(n))
			out[s*n+k] = float32(a*math.Sin(ph) + aImd*math.Sin(p3p) + aImd*math.Sin(p3m))
			ph += w
			p3p += w3p
			p3m += w3m
		}
		sign = -sign
	}
	return out
}

func TestIMDIdleKnownLevel(t *testing.T) {
	for _, want := range []float64{-26, -20, -30} {
		d := NewDecoder(16000, 31.25, 1500)
		pushAll(d, idlePSK(1500, 16000, 31.25, 250, want))
		got, ok := d.IMD()
		if !ok {
			t.Fatalf("IMD %.0f dB: brak pomiaru (idle z produktami znanego poziomu)", want)
		}
		if math.Abs(got-want) > 3 {
			t.Fatalf("IMD: zmierzono %.1f dB, oczekiwano %.0f dB", got, want)
		}
	}
}

func TestIMDNoiseNone(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	d := NewDecoder(16000, 31.25, 1500)
	pushAll(d, noise(r, 16000*12, 0.1))
	if v, ok := d.IMD(); ok {
		t.Fatalf("sam szum dał pomiar IMD: %.1f dB", v)
	}
}

func TestIMDClearsOnSetFreq(t *testing.T) {
	d := NewDecoder(16000, 31.25, 1500)
	pushAll(d, idlePSK(1500, 16000, 31.25, 250, -26))
	if _, ok := d.IMD(); !ok {
		t.Fatal("oczekiwany pomiar przed zmianą częstotliwości")
	}
	d.SetFreq(1800)
	if _, ok := d.IMD(); ok {
		t.Fatal("po zmianie znacznika IMD ma wrócić do „brak”")
	}
}
