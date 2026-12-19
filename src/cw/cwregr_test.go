// Bramka „nie zepsuć”: dekoder CW na stałym zestawie nagrań syntetycznych (szum, tempo, QSB + ręczny klucz,
// Farnsworth, sam szum). Każda komórka ma limit błędów (CER %) = wynik z 19.12.2026 + mały zapas.
// Jeśli zmiana w dekoderze pogorszy którąkolwiek komórkę ponad limit – test nie przechodzi.
// Lepszy wynik niż limit = można zaostrzyć limit (wpisać nową wartość).
package cw

import (
	"fmt"
	"math"
	"math/rand"
	"strings"
	"testing"
)

// synthR: znak 650 Hz, szum sigma, przerwy ×gapK, zanik qsb (okres 4 s), drżenie ręcznego klucza jit.
func synthR(text string, wpm int, sigma, gapK, qsb, jit float64, seed int64) []float32 {
	const rate = 16000
	dit := 1.2 / float64(wpm)
	var out []float32
	r := rand.New(rand.NewSource(seed))
	add := func(on bool, units float64) {
		if jit > 0 {
			units *= 1 + jit*r.NormFloat64()
		}
		for i := 0; i < int(units*dit*rate); i++ {
			t := float64(len(out)) / rate
			v := r.NormFloat64() * sigma
			if on {
				v += 0.5 * (1 - qsb*0.5*(1+math.Sin(2*math.Pi*t/4))) * math.Sin(2*math.Pi*650*t)
			}
			out = append(out, float32(v))
		}
	}
	add(false, 10)
	for _, c := range Encode(text) {
		if c == " " {
			add(false, 4*gapK)
			continue
		}
		for i, e := range c {
			if i > 0 {
				add(false, 1)
			}
			if e == '.' {
				add(true, 1)
			} else {
				add(true, 3)
			}
		}
		add(false, 3*gapK)
	}
	add(false, 10)
	return out
}

func decR(x []float32, weak bool) string {
	d := New(16000)
	d.Weak = weak
	var b strings.Builder
	for i := 0; i < len(x); i += 320 {
		b.WriteString(d.Push(x[i:min(i+320, len(x))]))
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

func TestNoRegression(t *testing.T) {
	if testing.Short() {
		t.Skip("-short")
	}
	text := "CQ CQ DE SQ9TN SQ9TN PSE K TNX FER CALL UR RST 599 NAME TOM QTH KRAKOW"
	type cell struct {
		snr       float64
		wpm       int
		gapK, qsb float64
		jit       float64
		weak      bool
		lim       float64 // maks. CER %
	}
	cells := []cell{
		{10, 12, 1, 0, 0, false, 3},
		{10, 18, 1, 0, 0, false, 3},
		{10, 25, 1, 0, 0, false, 3},
		{10, 35, 1, 0, 0, false, 9},
		{5, 12, 1, 0, 0, false, 3},
		{5, 18, 1, 0, 0, false, 3},
		{5, 25, 1, 0, 0, false, 3},
		{5, 35, 1, 0, 0, false, 9},
		{0, 12, 1, 0, 0, false, 3},
		{0, 18, 1, 0, 0, false, 3},
		{0, 25, 1, 0, 0, false, 3},
		{0, 35, 1, 0, 0, false, 4},
		{-3, 12, 1, 0, 0, false, 4},
		{-3, 18, 1, 0, 0, false, 3},
		{-3, 25, 1, 0, 0, false, 4},
		{-3, 35, 1, 0, 0, false, 6},
		{-6, 12, 1, 0, 0, false, 19},
		{-6, 18, 1, 0, 0, false, 27},
		{-6, 25, 1, 0, 0, false, 13},
		{-6, 35, 1, 0, 0, false, 38},
		{10, 12, 1, 0.7, 0.1, false, 6},
		{10, 18, 1, 0.7, 0.1, false, 4},
		{10, 25, 1, 0.7, 0.1, false, 10},
		{0, 12, 1, 0.7, 0.1, false, 53},
		{0, 18, 1, 0.7, 0.1, false, 34},
		{0, 25, 1, 0.7, 0.1, false, 46},
		{10, 25, 1.5, 0, 0, false, 3},
		{10, 25, 2, 0, 0, false, 3},
		{10, 25, 3, 0, 0, false, 7},
		{10, 25, 4, 0, 0, false, 7},
		{10, 12, 1, 0, 0, true, 7},
		{10, 18, 1, 0, 0, true, 7},
		{10, 25, 1, 0, 0, true, 3},
		{10, 35, 1, 0, 0, true, 9},
		{5, 12, 1, 0, 0, true, 7},
		{5, 18, 1, 0, 0, true, 7},
		{5, 25, 1, 0, 0, true, 3},
		{5, 35, 1, 0, 0, true, 9},
		{0, 12, 1, 0, 0, true, 7},
		{0, 18, 1, 0, 0, true, 7},
		{0, 25, 1, 0, 0, true, 3},
		{0, 35, 1, 0, 0, true, 4},
		{-3, 12, 1, 0, 0, true, 7},
		{-3, 18, 1, 0, 0, true, 7},
		{-3, 25, 1, 0, 0, true, 4},
		{-3, 35, 1, 0, 0, true, 6},
		{-6, 12, 1, 0, 0, true, 14},
		{-6, 18, 1, 0, 0, true, 12},
		{-6, 25, 1, 0, 0, true, 7},
		{-6, 35, 1, 0, 0, true, 20},
		{10, 12, 1, 0.7, 0.1, true, 13},
		{10, 18, 1, 0.7, 0.1, true, 4},
		{10, 25, 1, 0.7, 0.1, true, 10},
		{0, 12, 1, 0.7, 0.1, true, 51},
		{0, 18, 1, 0.7, 0.1, true, 34},
		{0, 25, 1, 0.7, 0.1, true, 43},
		{10, 25, 1.5, 0, 0, true, 3},
		{10, 25, 2, 0, 0, true, 3},
		{10, 25, 3, 0, 0, true, 7},
		{10, 25, 4, 0, 0, true, 7},
	}
	for _, c := range cells {
		sigma := math.Sqrt(0.125 / math.Pow(10, c.snr/10) * 8000 / 2500) // SNR w paśmie 2,5 kHz
		got := decR(synthR(text, c.wpm, sigma, c.gapK, c.qsb, c.jit, 1), c.weak)
		cer := math.Min(100, 100*float64(lev(got, text))/float64(len(text)))
		name := fmt.Sprintf("SNR %+g dB, %d WPM, przerwy ×%g, QSB %g, ręka %g, weak %v", c.snr, c.wpm, c.gapK, c.qsb, c.jit, c.weak)
		if cer > c.lim {
			t.Errorf("%s: CER %.0f%% > limit %.0f%% (%q)", name, cer, c.lim, got)
		} else if testing.Verbose() {
			t.Logf("%s: CER %.0f%% (limit %.0f%%)", name, cer, c.lim)
		}
	}
	// sam szum przez 60 s: śmieci najwyżej kilka znaków
	for _, weak := range []bool{false, true} {
		r := rand.New(rand.NewSource(7))
		x := make([]float32, 16000*60)
		for i := range x {
			x[i] = float32(r.NormFloat64() * 0.3)
		}
		n := len(strings.ReplaceAll(decR(x, weak), " ", ""))
		lim := map[bool]int{false: 3, true: 20}[weak]
		if n > lim {
			t.Errorf("sam szum, weak %v: %d znaków śmieci > %d", weak, n, lim)
		}
	}
}
