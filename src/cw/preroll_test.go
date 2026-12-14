// SPDX-License-Identifier: GPL-3.0-only
package cw

import (
	"strings"
	"testing"
)

// 2.2.0 (t607): ton złapany z opóźnieniem (sygnał słabszy niż próg auto-tonu na starcie) – pre-roll
// dekoduje bufor wstecz, więc pierwsze znaki nie giną; tryb słabych sygnałów dekoduje słaby sygnał.
func TestPreRollAndWeak(t *testing.T) {
	text := "CQ CQ DE SQ9TN K"
	for _, weak := range []bool{false, true} {
		x := synth(text, 20, 700, 16000, 0.05, 3)
		d := New(16000)
		d.Weak = weak
		var b strings.Builder
		for i := 0; i < len(x); i += 320 {
			b.WriteString(d.Push(x[i:min(i+320, len(x))]))
		}
		got := strings.Join(strings.Fields(b.String()), " ")
		if !strings.HasPrefix(got, "CQ CQ") {
			t.Errorf("weak=%v: początek zgubiony: %q", weak, got)
		}
	}
	// słaby sygnał (amplituda 0,5, szum 0,35): tryb słabych sygnałów nie może być gorszy
	x := synth(text, 18, 650, 16000, 0.35, 5)
	errs := map[bool]int{}
	for _, weak := range []bool{false, true} {
		d := New(16000)
		d.Weak = weak
		var b strings.Builder
		for i := 0; i < len(x); i += 320 {
			b.WriteString(d.Push(x[i:min(i+320, len(x))]))
		}
		got := strings.Join(strings.Fields(b.String()), " ")
		errs[weak] = lev(got, text)
		t.Logf("weak=%v: %q", weak, got)
	}
	if errs[true] > errs[false]+2 {
		t.Errorf("tryb słabych sygnałów gorszy: %v", errs)
	}
}
