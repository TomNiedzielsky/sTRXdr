package main

import (
	"testing"
	"time"
)

// 3.0.3: pomocnicze funkcje sweepu i zegara radia
func TestSweepHelpers303(t *testing.T) {
	for _, w := range []uint32{10000, 50000, 100000, 500000, 1000000} {
		s := sweepAutoStep(w)
		if n := w / uint32(s); n < 20 || n > 250 {
			t.Errorf("auto krok %d dla %d: %d punktów", s, w, n)
		}
	}
	var c SweepConf
	c.norm()
	if c.Dwell < 40 || c.Dwell > 200 || c.Avg < 0 || c.Avg > 9 {
		t.Errorf("norm: %+v", c)
	}
	c.Dwell, c.Avg = 1000, 99
	c.norm()
	if c.Dwell > 200 || c.Avg > 9 {
		t.Errorf("norm clamp: %+v", c)
	}
	got := rigClockCmds(time.Date(2026, 12, 15, 18, 5, 9, 0, time.FixedZone("x", 3600)))
	if len(got) != 2 || got[0] != "DT020261215;" || got[1] != "DT1170509;" {
		t.Errorf("DT: %v", got)
	}
	for _, s := range got {
		if !catAllowedSet(s) {
			t.Errorf("biała lista odrzuca %s", s)
		}
	}
}
