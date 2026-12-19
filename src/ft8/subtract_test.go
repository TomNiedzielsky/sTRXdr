// Druga runda FT8: słaba stacja przykryta mocną (prawie ta sama częstotliwość) wychodzi dopiero po odjęciu mocnej.
package ft8

import (
	"math/rand"
	"testing"
)

func TestSecondPassUncoversWeak(t *testing.T) {
	r := rand.New(rand.NewSource(3))
	found := 0
	const trials = 6
	for k := 0; k < trials; k++ {
		sig := make([]float32, 15*SampleRate)
		for i := range sig {
			sig[i] = float32(r.NormFloat64() * 0.02)
		}
		add := func(text string, f0, dt, amp float64) {
			tn, err := Tones(text)
			if err != nil {
				t.Fatal(err)
			}
			for i, v := range Synth(tn, f0, SampleRate) {
				if j := int((0.5+dt)*SampleRate) + i; j < len(sig) {
					sig[j] += float32(amp) * v
				}
			}
		}
		f := 800 + 150*float64(k)
		add("CQ SQ9TN JO90", f, 0.1, 0.3)           // mocna
		add("SQ9TN DL1ABC JO62", f+9.4, 0.25, 0.03) // słaba (−20 dB) prawie na tej samej częstotliwości
		got := DecodeSlot(sig)
		set := map[string]bool{}
		for _, d := range got {
			set[d.Text] = true
		}
		if !set["CQ SQ9TN JO90"] {
			t.Errorf("próba %d: zginęła mocna stacja: %v", k, got)
		}
		if set["SQ9TN DL1ABC JO62"] {
			found++
		}
		for m := range set {
			if m != "CQ SQ9TN JO90" && m != "SQ9TN DL1ABC JO62" {
				t.Errorf("próba %d: fałszywy dekod %q", k, m)
			}
		}
	}
	t.Logf("słaba stacja pod mocną: %d/%d", found, trials)
	if found < trials-1 {
		t.Errorf("druga runda wyciągnęła słabą stację tylko %d/%d razy", found, trials)
	}
}
