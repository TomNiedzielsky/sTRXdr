// Testy dekodera przy szumie i zaniku (QSB): wolne tempo przy umiarkowanym szumie oraz zanik 70% z okresem 4 s.
// Dawniej poziom szumu „podciągały” wybrzmienia znaku w przerwach, a szczyt opadał za wolno przy QSB.
package cw

import (
	"math"
	"math/rand"
	"testing"
)

// synthQSB: jak synth, ale amplituda znaku spada okresowo o qsb (0..1, okres 4 s).
func synthQSB(text string, wpm int, f0 float64, rate int, sigma, qsb float64, seed int64) []float32 {
	dit := 1.2 / float64(wpm)
	var out []float32
	r := rand.New(rand.NewSource(seed))
	add := func(on bool, units float64) {
		for i := 0; i < int(units*dit*float64(rate)); i++ {
			t := float64(len(out)) / float64(rate)
			v := r.NormFloat64() * sigma
			if on {
				v += 0.5 * (1 - qsb*0.5*(1+math.Sin(2*math.Pi*t/4))) * math.Sin(2*math.Pi*f0*t)
			}
			out = append(out, float32(v))
		}
	}
	add(false, 10)
	for _, c := range Encode(text) {
		if c == " " {
			add(false, 4)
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
		add(false, 3)
	}
	add(false, 10)
	return out
}

func TestNoiseAndQSB(t *testing.T) {
	text := "CQ CQ DE SQ9TN SQ9TN PSE K"
	for _, c := range []struct {
		name     string
		wpm      int
		snr, qsb float64
	}{{"12 WPM, SNR 5 dB", 12, 5, 0}, {"18 WPM, QSB 70%", 18, 10, 0.7}} {
		sigma := math.Sqrt(0.125 / math.Pow(10, c.snr/10) * 8000 / 2500) // SNR w paśmie 2,5 kHz
		got := decodeAll(synthQSB(text, c.wpm, 650, 16000, sigma, c.qsb, 1), 16000)
		if cer := float64(lev(got, text)) / float64(len(text)); cer > 0.05 {
			t.Errorf("%s: %q (CER %.0f%%)", c.name, got, cer*100)
		}
	}
}
