// Test przerw Farnswortha: znaki nadawane szybko (25 WPM), ale przerwy między znakami i słowami wydłużone ×2/×3
// (typowe w kursach i u wolniej odbierających). Dawniej każda dłuższa przerwa między literami dawała spację.
package cw

import (
	"math"
	"math/rand"
	"strings"
	"testing"
)

// synthF: jak synth, ale przerwy między znakami (3 kropki) i słowami (7 kropek) mnożone przez gapK.
func synthF(text string, wpm int, rate int, sigma, gapK float64, seed int64) []float32 {
	dit := 1.2 / float64(wpm)
	var out []float32
	r := rand.New(rand.NewSource(seed))
	add := func(on bool, units float64) {
		for i := 0; i < int(units*dit*float64(rate)); i++ {
			t := float64(len(out)) / float64(rate)
			v := r.NormFloat64() * sigma
			if on {
				v += 0.5 * math.Sin(2*math.Pi*650*t)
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

func TestFarnsworth(t *testing.T) {
	text := "CQ CQ DE SQ9TN SQ9TN PSE K TNX FER CALL UR RST 599 NAME TOM QTH KRAKOW"
	for _, k := range []float64{1, 2, 3, 4} {
		for _, weak := range []bool{false, true} {
			d := New(16000)
			d.Weak = weak
			x := synthF(text, 25, 16000, 0.05, k, 1)
			var b strings.Builder
			for i := 0; i < len(x); i += 320 {
				b.WriteString(d.Push(x[i:min(i+320, len(x))]))
			}
			got := strings.Join(strings.Fields(b.String()), " ")
			cer := float64(lev(got, text)) / float64(len(text))
			if cer > 0.05 {
				t.Errorf("Farnsworth ×%g weak=%v: CER %.0f%% %q", k, weak, cer*100, got)
			}
		}
	}
}
