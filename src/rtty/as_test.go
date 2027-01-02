// SPDX-License-Identifier: GPL-3.0-only
package rtty

import (
	"math"
	"strings"
	"testing"
)

// Dalekopis pogodowy: 50 Bd, 450 Hz, Mark niżej; tekst „RYRYRY” (ITA2, 1,5 bitu stopu).
func TestDecoderAs50Bd(t *testing.T) {
	var x []float32
	ph := 0.0
	bit := func(mark bool, n float64) {
		f := 1725.0
		if mark {
			f = 1275
		}
		for i := 0; i < int(n*320); i++ {
			ph += 2 * math.Pi * f / 16000
			x = append(x, float32(0.3*math.Sin(ph)))
		}
	}
	bit(true, 20)
	for i := 0; i < 20; i++ {
		c := []int{0x0A, 0x15}[i%2] // R, Y
		bit(false, 1)
		for b := 0; b < 5; b++ {
			bit(c>>b&1 == 1, 1)
		}
		bit(true, 1.5)
	}
	d := NewDecoderAs(16000, 1275, 50, 450)
	d.Reverse = true
	if s := d.Push(x); !strings.Contains(s, "RYRYRYRYRYRY") {
		t.Fatalf("%q", s)
	}
}
