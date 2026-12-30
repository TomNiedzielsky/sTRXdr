package cw

import (
	"math/rand"
	"strings"
	"testing"
)

func pushAll(d *Decoder, x []float32) string {
	s := ""
	for i := 0; i < len(x); i += 640 {
		s += d.Push(x[i:min(i+640, len(x))])
	}
	return s
}

// Zgłoszenie Tomka 30.12.2026: dekoder rozstrojony szumem do 5–12 WPM musi wrócić do tempa mocnej stacji.
func TestTempoRecovers(t *testing.T) {
	for _, weak := range []bool{true, false} {
		for _, start := range []float64{5, 8, 12} {
			for _, wpm := range []int{14, 18, 22, 25, 28, 32} {
				d := New(16000)
				d.Weak = weak
				d.ditF = 1200 / start / frameMs
				d.dahF = 3 * d.ditF
				x := synthR("CQ CQ TEST SQ9TN SQ9TN TEST CQ CQ TEST SQ9TN SQ9TN TEST", wpm, 0.02, 1, 0, 0, 1)
				if s := pushAll(d, x); !strings.HasSuffix(strings.TrimSpace(s), "TEST SQ9TN SQ9TN TEST") {
					t.Errorf("słabe=%v z %.0f WPM, stacja %d WPM: %d WPM %q", weak, start, wpm, d.WPM(), s)
				}
			}
		}
	}
}

// Sam szum nie może wyglądać jak CW.
func TestTempoNoise(t *testing.T) {
	d := New(16000)
	d.Weak = true
	r := rand.New(rand.NewSource(1))
	n := 0
	for i := 0; i < 16000*300/640; i++ {
		x := make([]float32, 640)
		for j := range x {
			x[j] = float32(r.NormFloat64() * 0.1)
		}
		d.Push(x)
		for _, e := range d.Events() {
			if strings.HasPrefix(e, "tempo") {
				n++
			}
		}
	}
	if n > 3 {
		t.Errorf("5 minut szumu: %d fałszywych zmian tempa", n)
	}
}
