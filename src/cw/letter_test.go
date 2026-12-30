package cw

import (
	"strings"
	"testing"
)

// Zgłoszenie Tomka 30.12.2026 (FT-710, 20 m): stacje z przerwą między literami ok. 2,3 kropki i między słowami ok. 5,3
// dawały „_” i sklejone słowa („RK3QDE”).
func TestShortLetterGaps(t *testing.T) {
	for _, weak := range []bool{true, false} {
		for _, wpm := range []int{18, 22, 26, 30} {
			x := synthR("CQ CQ RT27NY RT27NY CQ RT27NY F6GLZ 5NN HNY TU RK3Q DE SQ9TN", wpm, 0.02, 0.76, 0, 0, 1)
			s := decR(x, weak)
			if !strings.HasSuffix(s, "RT27NY F6GLZ 5NN HNY TU RK3Q DE SQ9TN") || strings.Count(s, "_") > 1 {
				t.Errorf("słabe=%v %d WPM: %q", weak, wpm, s)
			}
		}
	}
}

func TestDecodeSymSplit(t *testing.T) {
	// „RT” sklejone w jeden znak (.-.-): przerwa 100 między literami, 48 w znaku
	if s := decodeSym(".-.-", []float64{48, 48, 100}); s != "RT" {
		t.Errorf("chcę RT, jest %q", s)
	}
	if s := decodeSym(".-.-", []float64{48, 48, 50}); s != "_" { // równe przerwy: naprawdę nieznany znak
		t.Errorf("chcę _, jest %q", s)
	}
}
