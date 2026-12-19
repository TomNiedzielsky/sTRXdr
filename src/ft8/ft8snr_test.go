// Test raportów SNR: sygnał FT8 o znanym SNR (pasmo 2500 Hz) w szumie – raport ±2 dB w całym zakresie.
package ft8

import (
	"math"
	"math/rand"
	"testing"
)

func TestSNRReport(t *testing.T) {
	tones, err := Tones("CQ SQ9TN KO00")
	if err != nil {
		t.Fatal(err)
	}
	sig := Synth(tones, 1500, SampleRate)
	for _, snr := range []float64{-15, -5, 5, 15} {
		r := rand.New(rand.NewSource(1))
		sigma := 0.05
		pn := sigma * sigma * 2500 / (SampleRate / 2)
		a := math.Sqrt(2 * pn * math.Pow(10, snr/10))
		x := make([]float32, 15*SampleRate)
		for i := range x {
			v := r.NormFloat64() * sigma
			if j := i - SampleRate/2; j >= 0 && j < len(sig) {
				v += a * float64(sig[j])
			}
			x[i] = float32(v)
		}
		d := DecodeSlot(x)
		if len(d) != 1 {
			t.Fatalf("SNR %v: %d dekodów", snr, len(d))
		}
		if math.Abs(d[0].SNR-snr) > 2 { // dawniej mocne stacje zawsze ok. -8 dB
			t.Errorf("SNR %v dB: raport %v dB", snr, d[0].SNR)
		}
	}
}
