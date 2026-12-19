package ft8

import (
	"math/rand"
	"testing"
)

// FT4: nadawanie → odbiór (3.2.0). Kilka stacji w jednym slocie, szum; każda musi się zdekodować,
// bez fałszywych dekodów; częstotliwość i SNR sensowne.
func TestFT4RoundTrip(t *testing.T) {
	msgs := []string{"CQ SQ9TN JO90", "SQ9TN K1ABC FN42", "DL1XYZ SP5ABC -12", "OK1AB SQ9TN RR73"}
	hz := []float64{600, 1000, 1500, 2200}
	sig := make([]float32, FT4Samples)
	rng := rand.New(rand.NewSource(4))
	for i := range sig {
		sig[i] = float32(rng.NormFloat64() * 0.05)
	}
	for k, m := range msgs {
		tn, err := Tones4(m)
		if err != nil || len(tn) != 105 {
			t.Fatalf("Tones4(%q): %v %d", m, err, len(tn))
		}
		for _, v := range tn {
			if v > 3 {
				t.Fatalf("ton FT4 > 3: %d", v)
			}
		}
		w := Synth4(tn, hz[k], SampleRate)
		if n := len(w); n != 105*576 {
			t.Fatalf("długość FT4 %d", n)
		}
		for i, v := range w {
			if 6000+i < len(sig) {
				sig[6000+i] += v * 0.1
			}
		}
	}
	dec := DecodeFT4(sig)
	got := map[string]Decode{}
	for _, d := range dec {
		got[d.Text] = d
	}
	for k, m := range msgs {
		d, ok := got[m]
		if !ok {
			t.Fatalf("brak dekodu %q; jest %v", m, dec)
		}
		if d.Freq < hz[k]-15 || d.Freq > hz[k]+15 {
			t.Errorf("%q: częstotliwość %v, oczekiwano ~%v", m, d.Freq, hz[k])
		}
		if d.DT < -0.3 || d.DT > 0.3 {
			t.Errorf("%q: DT %v", m, d.DT)
		}
	}
	if len(dec) != len(msgs) {
		t.Fatalf("fałszywe dekody: %v", dec)
	}
	// FT8 nie dekoduje FT4 i odwrotnie (osobne protokoły)
	if r := DecodeSlot(append(sig, make([]float32, SampleRate*8)...)); len(r) != 0 {
		t.Fatalf("FT8 zdekodował FT4: %v", r)
	}
}

// Szum bez sygnału: FT4 nie wymyśla dekodów.
func TestFT4NoiseOnly(t *testing.T) {
	rng := rand.New(rand.NewSource(7))
	for trial := 0; trial < 5; trial++ {
		sig := make([]float32, FT4Samples)
		for i := range sig {
			sig[i] = float32(rng.NormFloat64() * 0.1)
		}
		if d := DecodeFT4(sig); len(d) != 0 {
			t.Fatalf("dekod z szumu: %v", d)
		}
	}
}
