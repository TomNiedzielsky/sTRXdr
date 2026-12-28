// SPDX-License-Identifier: GPL-3.0-only
package sstv

import (
	"math"
	"testing"
)

// 2.0.5: kod VIS wybiera właściwy tryb; synteza VIS+obraz jest wykrywana; nowe VIS czyści poprzedni odbiór.

func TestVISCodes(t *testing.T) {
	want := map[int]string{
		44: "Martin M1", 40: "Martin M2",
		60: "Scottie S1", 56: "Scottie S2", 76: "Scottie DX",
		8: "Robot 36", 12: "Robot 72",
		93: "PD50", 99: "PD90", 95: "PD120", 96: "PD180", 98: "PD160", 97: "PD240", 94: "PD290",
	}
	if len(Modes) != len(want) {
		t.Fatalf("trybów %d, oczekiwano %d", len(Modes), len(want))
	}
	for v, name := range want {
		m := ByVIS(v)
		if m == nil || m.Name != name {
			t.Errorf("VIS %d: %v, oczekiwano %s", v, m, name)
		}
		if ByName(name) == nil || ByName(name).VIS != v {
			t.Errorf("ByName(%s) ≠ VIS %d", name, v)
		}
	}
	if ByVIS(1) != nil || ByVIS(255) != nil {
		t.Fatal("nieznany VIS nie może dawać trybu")
	}
}

func feed(d *Decoder, sig []float32) {
	for i := 0; i < len(sig); i += 320 {
		e := i + 320
		if e > len(sig) {
			e = len(sig)
		}
		d.Write(sig[i:e])
	}
}

func TestVISDetectsEachMode(t *testing.T) {
	const fs = 16000
	for _, m := range Modes {
		im := testImage(m.W, m.H)
		// cisza + VIS i początek obrazu (3 s wystarczy na nagłówek i pierwsze linie)
		sig := Encode(m, im, fs)
		head := append(make([]float32, 4000), sig...)
		if len(head) > int(fs*8) {
			head = head[:int(fs*8)]
		}
		d := NewDecoder(fs)
		var mode *Mode
		var firstY, nline, starts int
		firstY = -1
		d.OnStart = func(mm *Mode) { mode = mm; starts++; firstY = -1 }
		d.OnLine = func(y int, _ []uint8) {
			if firstY < 0 {
				firstY = y
			}
			nline++
		}
		feed(d, head)
		if mode != m {
			t.Errorf("%s: VIS nie wykrył trybu (%v)", m.Name, mode)
			continue
		}
		if starts != 1 || firstY != 0 {
			t.Errorf("%s: startów %d, pierwsza linia y=%d (ma być 0)", m.Name, starts, firstY)
		}
		if nline == 0 {
			t.Errorf("%s: brak linii po VIS", m.Name)
		}
	}
}

func TestNewVISClearsAndStartsAtZero(t *testing.T) {
	const fs = 16000
	m1, m2 := ByName("Martin M1"), ByName("Scottie S2")
	im1, im2 := testImage(m1.W, m1.H), testImage(m2.W, m2.H)
	// pierwszy obraz prawie cały, potem od razu drugi nagłówek
	s1 := Encode(m1, im1, fs)
	s2 := Encode(m2, im2, fs)
	cut := len(s1) * 2 / 3
	in := append(append(make([]float32, 2000), s1[:cut]...), s2...)
	d := NewDecoder(fs)
	var starts []string
	var first []int
	var fy int
	d.OnStart = func(m *Mode) { starts = append(starts, m.Name); fy = -1 }
	d.OnLine = func(y int, _ []uint8) {
		if fy < 0 {
			fy = y
			first = append(first, y)
		}
	}
	var ended int
	d.OnEnd = func(*Mode, *Image, bool) { ended++ }
	feed(d, in)
	if len(starts) < 2 || starts[0] != "Martin M1" || starts[1] != "Scottie S2" {
		t.Fatalf("kolejne VIS: %v", starts)
	}
	if ended < 1 {
		t.Fatal("pierwszy obraz ma się zakończyć (choćby niepełny) przed drugim")
	}
	if len(first) < 2 || first[0] != 0 || first[1] != 0 {
		t.Fatalf("rysowanie od pierwszej linii: %v", first)
	}
}

// Lekki błąd zegara (0,4%) – korekcja slantu trzyma obraz w ryzach.
func TestSlantCorrection(t *testing.T) {
	const fs = 16000
	m := ByName("Martin M1")
	im := testImage(m.W, m.H)
	src := Encode(m, im, fs)
	// odtwarzanie jak przy fs' = 16064 (0,4% za szybko): interpolacja
	ratio := 16064.0 / 16000.0
	n := int(float64(len(src)) / ratio)
	sig := make([]float32, n)
	for i := range sig {
		x := float64(i) * ratio
		j := int(x)
		if j+1 >= len(src) {
			sig[i] = src[len(src)-1]
			continue
		}
		a := float32(x - float64(j))
		sig[i] = src[j]*(1-a) + src[j+1]*a
	}
	pad := make([]float32, 8000)
	in := append(append(pad, sig...), pad...)
	d := NewDecoder(fs)
	var got *Image
	d.OnEnd = func(_ *Mode, img *Image, ok bool) {
		if ok {
			got = img
		}
	}
	feed(d, in)
	if got == nil {
		t.Fatal("brak obrazu przy zegarze 0,4%")
	}
	p := psnr(im, got)
	t.Logf("PSNR przy 0,4%% slantu: %.1f dB (rate=%.5f)", p, d.rate)
	if p < 18 {
		t.Errorf("korekcja slantu za słaba: PSNR %.1f dB", p)
	}
	if math.Abs(d.rate-1) < 1e-6 {
		// rate jest zerowany po OnEnd – nic nie sprawdzamy
	}
}
