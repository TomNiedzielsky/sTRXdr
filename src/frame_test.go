// SPDX-License-Identifier: GPL-3.0-only
package main

// Test parsera na PRAWDZIWYCH ramkach z FT-710 (7,074 MHz) z projektu n1mm-scope-bridge
// (GPLv3, N0RC, tests/fixtures/golden, nagrane 2026-10-02 i potwierdzone przez CAT).

import "testing"

func TestGolden(t *testing.T) {
	cases := []struct {
		file       string
		span, vfo  uint32
		fam        byte
		code       byte
		start, end uint32
	}{
		{"testdata/center-span-5.raw", 50000, 7074000, FamCenter, '4', 7049000, 7099000},
		{"testdata/cursor-mode.raw", 20000, 7074000, FamCursor, '7', 7064000, 7084000},
		{"testdata/fixed-mode.raw", 20000, 7074000, FamFixed, 'A', 0, 0},
	}
	for _, c := range cases {
		frames, err := LoadFrames(c.file)
		if err != nil {
			t.Fatalf("%s: %v", c.file, err)
		}
		if len(frames) != 23 {
			t.Errorf("%s: %d ramek, oczekiwano 23", c.file, len(frames))
		}
		f, err := ParseFrame(frames[0])
		if err != nil {
			t.Fatalf("%s: %v", c.file, err)
		}
		if f.SpanHz != c.span || f.VFOA != c.vfo || f.Family != c.fam || f.ScopeCode != c.code {
			t.Errorf("%s: span %d vfo %d fam %d code %c", c.file, f.SpanHz, f.VFOA, f.Family, f.ScopeCode)
		}
		if c.start != 0 && (f.StartHz != c.start || f.EndHz != c.end) {
			t.Errorf("%s: oś %d..%d", c.file, f.StartHz, f.EndHz)
		}
		if f.VFOABin != f.VFOA {
			t.Errorf("%s: VFO binarne %d != BCD %d", c.file, f.VFOABin, f.VFOA)
		}
		mx := 0
		for _, b := range f.Bins {
			if int(b) > mx {
				mx = int(b)
			}
		}
		t.Logf("%s: %s span %d Hz, oś %d..%d, emisja %s, S %d, start@144 %d, max %d",
			c.file, ScopeModeNames[f.ScopeCode], f.SpanHz, f.StartHz, f.EndHz, f.OpModeName(), f.SMeter, f.ScopeStart, mx)
	}
}

func TestDemoRoundTrip(t *testing.T) {
	lv := make([]float64, WFSize)
	for i := range lv {
		lv[i] = float64(i % 256)
	}
	raw := BuildFrame(lv, 14074000, 6, 1, 77)
	f, err := ParseFrame(raw)
	if err != nil {
		t.Fatal(err)
	}
	if f.VFOA != 14074000 || f.SpanHz != 100000 || f.StartHz != 14024000 || f.Bins[100] != 100 || f.SMeter != 77 {
		t.Fatalf("zły wynik: %+v", f)
	}
}
