// SPDX-License-Identifier: GPL-3.0-only
package sstv

import (
	"math"
	"math/rand"
	"testing"
)

// obraz testowy: gradienty, pasy kolorów, koło (gładkie i ostre krawędzie)
func testImage(w, h int) *Image {
	im := &Image{W: w, H: h, Pix: make([]uint8, w*h*3)}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			o := (y*w + x) * 3
			r := float64(x) * 255 / float64(w)
			g := float64(y) * 255 / float64(h)
			b := 128 + 100*math.Sin(float64(x+y)/40)
			if y > h/3 && y < h/2 { // pasy kolorów
				c := [][3]float64{{255, 0, 0}, {0, 255, 0}, {0, 0, 255}, {255, 255, 0}, {255, 255, 255}, {0, 0, 0}, {0, 255, 255}, {255, 0, 255}}[x*8/w]
				r, g, b = c[0], c[1], c[2]
			}
			dx, dy := float64(x-w*3/4), float64(y-h*3/4)
			if dx*dx+dy*dy < float64(h*h)/64 {
				r, g, b = 250, 250, 250
			}
			im.Pix[o], im.Pix[o+1], im.Pix[o+2] = uint8(r), uint8(g), uint8(b)
		}
	}
	return im
}

func psnr(a, b *Image) float64 {
	var se float64
	for i := range a.Pix {
		d := float64(a.Pix[i]) - float64(b.Pix[i])
		se += d * d
	}
	mse := se / float64(len(a.Pix))
	return 10 * math.Log10(255*255/mse)
}

// Nadanie → odbiór dla każdego trybu: automatyczne rozpoznanie trybu z VIS i PSNR powyżej progu.
func TestRoundTrip(t *testing.T) {
	const fs = 16000
	// Robot 36 i PD120: chrominancja co 2 linie (i co 2 piksele w Robot 36) – ostre pasy kolorów obniżają PSNR
	min := map[string]float64{
		"Martin M1": 28, "Martin M2": 24, "Scottie S1": 28, "Scottie S2": 24, "Scottie DX": 24,
		"Robot 36": 20, "Robot 72": 20, "PD50": 20, "PD90": 20, "PD120": 20, "PD180": 20, "PD160": 20, "PD240": 20, "PD290": 20,
	}
	for _, m := range Modes {
		im := testImage(m.W, m.H)
		sig := Encode(m, im, fs)
		if d := float64(len(sig)) / fs; math.Abs(d-m.DurationSec()) > 0.05 {
			t.Errorf("%s: czas %.2f s, oczekiwano %.2f", m.Name, d, m.DurationSec())
		}
		rng := rand.New(rand.NewSource(1))
		// cisza z szumem przed i po, szum na sygnale (SNR ~ 20 dB), opóźnienie o niecałkowitą liczbę próbek
		in := make([]float32, 0, len(sig)+3*fs)
		for i := 0; i < fs+137; i++ {
			in = append(in, float32(rng.NormFloat64()*0.05))
		}
		for _, v := range sig {
			in = append(in, 0.5*v+float32(rng.NormFloat64()*0.05))
		}
		for i := 0; i < fs; i++ {
			in = append(in, float32(rng.NormFloat64()*0.05))
		}
		d := NewDecoder(fs)
		var got *Image
		var mode *Mode
		lines := 0
		d.OnStart = func(mm *Mode) { mode = mm }
		d.OnLine = func(int, []uint8) { lines++ }
		d.OnEnd = func(mm *Mode, img *Image, ok bool) {
			if ok {
				got = img
			}
		}
		for i := 0; i < len(in); i += 320 {
			e := i + 320
			if e > len(in) {
				e = len(in)
			}
			d.Write(in[i:e])
		}
		if mode != m || got == nil {
			t.Fatalf("%s: nie odebrano (tryb %v)", m.Name, mode)
		}
		if lines != m.H {
			t.Errorf("%s: %d linii, oczekiwano %d", m.Name, lines, m.H)
		}
		p := psnr(im, got)
		t.Logf("%s: VIS %d, %.1f s, PSNR %.1f dB", m.Name, m.VIS, m.DurationSec(), p)
		if p < min[m.Name] {
			t.Errorf("%s: PSNR %.1f dB < %.0f dB", m.Name, p, min[m.Name])
		}
	}
}

// Sam szum nie daje fałszywego obrazu.
func TestNoFalseVIS(t *testing.T) {
	rng := rand.New(rand.NewSource(2))
	d := NewDecoder(16000)
	started := false
	d.OnStart = func(*Mode) { started = true }
	buf := make([]float32, 16000)
	for s := 0; s < 60; s++ {
		for i := range buf {
			buf[i] = float32(rng.NormFloat64() * 0.3)
		}
		d.Write(buf)
	}
	if started {
		t.Fatal("fałszywy VIS z szumu")
	}
}
