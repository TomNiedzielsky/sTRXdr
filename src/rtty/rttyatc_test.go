// SPDX-License-Identifier: GPL-3.0-only
// Test ATC: zanik selektywny (jeden z tonów okresowo słabnie do 10%) przy dobrym SNR – tekst ma przejść bez błędów.
package rtty

import (
	"math"
	"math/rand"
	"strings"
	"testing"
)

// fskFade: sygnał RTTY, w którym ton Mark (mark=true) albo Space okresowo słabnie do (1-depth) z okresem 2,5 s.
func fskFade(text string, fs float64, depth float64, mark bool) []float32 {
	var out []float32
	ph, spb := 0.0, fs/Baud
	bit := func(m bool, n float64) {
		f := 2125.0
		if m {
			f += Shift
		}
		for k := 0; k < int(n*spb); k++ {
			a := 1.0
			if m == mark {
				a = 1 - depth*0.5*(1+math.Sin(2*math.Pi*float64(len(out))/fs/2.5))
			}
			out = append(out, float32(0.5*a*math.Sin(ph)))
			ph += 2 * math.Pi * f / fs
		}
	}
	bit(true, 10)
	for _, c := range Encode(text, true) {
		bit(false, 1)
		for i := 0; i < 5; i++ {
			bit(c>>i&1 == 1, 1)
		}
		bit(true, 1.5)
	}
	bit(true, 10)
	return out
}

func TestSelectiveFadeATC(t *testing.T) {
	text := "CQ CQ DE SQ9TN SQ9TN PSE K RST 599 599 NAME TOM QTH KRAKOW 73"
	for _, mark := range []bool{true, false} {
		x := fskFade(text, 8000, 0.9, mark)
		r := rand.New(rand.NewSource(1))
		for i := range x {
			x[i] += float32(r.NormFloat64() * 0.1) // ok. +10 dB w 2,5 kHz
		}
		got := strings.Join(strings.Fields(NewDecoder(8000, 2125).Push(x)), " ")
		if got != text {
			t.Errorf("zanik (Mark=%v): %q", mark, got)
		}
	}
}
