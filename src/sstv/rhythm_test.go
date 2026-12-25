// SPDX-License-Identifier: GPL-3.0-only
package sstv

import (
	"math"
	"math/rand"
	"testing"
)

// Zgłoszenie Tomka 25.12.2026: bez nagłówka VIS (wejście w trakcie obrazu, zanik) odbiór nie ruszał wcale.

type rxLog struct {
	starts  []string
	ends    []bool
	last    *Image
	lines   int
	unknown []int
}

func logDec() (*Decoder, *rxLog) {
	d, l := NewDecoder(16000), &rxLog{}
	d.OnStart = func(m *Mode) { l.starts = append(l.starts, m.Name); l.lines = 0 }
	d.OnLine = func(int, []uint8) { l.lines++ }
	d.OnEnd = func(_ *Mode, im *Image, ok bool) { l.ends = append(l.ends, ok); l.last = im }
	d.OnUnknown = func(v int) { l.unknown = append(l.unknown, v) }
	return d, l
}

// noisy: sygnał z szumem o podanym SNR w paśmie 2500 Hz i ciszą (szumem) przed i po.
func noisy(sig []float32, snr, before, after float64, seed int64) []float32 {
	rng := rand.New(rand.NewSource(seed))
	sigma := math.Sqrt(0.5 / math.Pow(10, snr/10) * 8000 / 2500)
	b := int(before * 16000)
	out := make([]float32, b+len(sig)+int(after*16000))
	for i := range out {
		out[i] = float32(rng.NormFloat64() * sigma * 0.2)
	}
	for i, v := range sig {
		out[b+i] += 0.2 * v
	}
	return out
}

// Wejście w trakcie obrazu: każdy tryb rozpoznany z rytmu, dokładnie raz, w kilka–kilkanaście sekund.
func TestJoinMidImage(t *testing.T) {
	for _, m := range Modes {
		for _, snr := range []float64{30, 10} {
			t.Run(m.Name, func(t *testing.T) {
				t.Parallel()
				sig := Encode(m, testImage(m.W, m.H), 16000)
				from := len(sig)/5 + 1234
				d, l := logDec()
				feed(d, noisy(sig[from:min(from+14*16000, len(sig))], snr, 1, 0, 3))
				if len(l.starts) != 1 || l.starts[0] != m.Name || l.lines < 5 {
					t.Fatalf("SNR %.0f: start %v, linii %d", snr, l.starts, l.lines)
				}
			})
		}
	}
}

// Obraz od środka ma właściwe kolory i położenie, a po końcu nadawania odbiór kończy się sam.
func TestJoinMidImagePicture(t *testing.T) {
	for _, n := range []string{"Martin M2", "Scottie S2", "Robot 36", "Robot 72", "PD50"} {
		t.Run(n, func(t *testing.T) {
			t.Parallel()
			m := ByName(n)
			im := testImage(m.W, m.H)
			seq, skip := m.seqMs()*16, 41 // wejście w połowie 41. sekwencji (Robot 36: nieparzysta)
			from := int((visMs+m.PreMs)*16 + (float64(skip)+0.5)*seq)
			d, l := logDec()
			feed(d, noisy(Encode(m, im, 16000)[from:], 30, 1, 9, 4))
			if len(l.starts) != 1 || len(l.ends) != 1 || l.ends[0] || d.Busy() {
				t.Fatalf("start %v, koniec %v, trwa %v", l.starts, l.ends, d.Busy())
			}
			best, at := 0.0, 0
			for first := skip * m.LinesPerSeq; first < (skip+4)*m.LinesPerSeq; first++ {
				rows := m.H - first - 2*m.LinesPerSeq
				a := &Image{Pix: im.Pix[first*m.W*3 : (first+rows)*m.W*3]}
				if p := psnr(a, &Image{Pix: l.last.Pix[:rows*m.W*3]}); p > best {
					best, at = p, first
				}
			}
			t.Logf("PSNR %.1f dB, pierwsza linia %d", best, at)
			if best < 19 {
				t.Errorf("PSNR %.1f dB", best)
			}
			for _, v := range l.last.Pix[(m.H-m.LinesPerSeq)*m.W*3:] {
				if v != 0 {
					t.Fatal("ogon obrazu ma być czarny, nie szum")
				}
			}
		})
	}
}

// Zanik w samym nagłówku: obraz i tak rusza (wcześniej nic).
func TestVISLostInFade(t *testing.T) {
	m := ByName("Scottie S1")
	sig := Encode(m, testImage(m.W, m.H), 16000)[:12*16000]
	clear(sig[250*16 : 800*16])
	d, l := logDec()
	feed(d, noisy(sig, 20, 1, 0, 5))
	if len(l.starts) != 1 || l.starts[0] != m.Name {
		t.Fatalf("start %v", l.starts)
	}
}

// Nowa stacja bez nagłówka, gdy poprzedni obraz zanikł: czyste okno i nowy tryb. Krótki zanik obrazu nie przerywa.
func TestFadeAndTakeover(t *testing.T) {
	a, b := ByName("Martin M1"), ByName("Scottie S1")
	sa := Encode(a, testImage(a.W, a.H), 16000)
	sb := Encode(b, testImage(b.W, b.H), 16000)
	d, l := logDec()
	feed(d, noisy(append(append([]float32{}, sa[:15*16000]...), sb[20*16000:35*16000]...), 20, 1, 0, 6))
	if len(l.starts) != 2 || l.starts[1] != b.Name {
		t.Fatalf("przejęcie: %v", l.starts)
	}
	fade := append([]float32{}, sa[:40*16000]...)
	clear(fade[12*16000 : 20*16000])
	d, l = logDec()
	feed(d, noisy(fade, 20, 1, 0, 7))
	if len(l.starts) != 1 {
		t.Fatalf("zanik 8 s: %v", l.starts)
	}
}

// Szum, mowa zastąpiona zmiennymi tonami i stały ton nie dają obrazu – także przy trybie wybranym ręcznie.
func TestNoFalseRhythm(t *testing.T) {
	for _, force := range []string{"", "Robot 36", "Martin M1", "PD120"} {
		t.Run(force, func(t *testing.T) {
			t.Parallel()
			d, l := logDec()
			d.SetMode(ByName(force))
			rng := rand.New(rand.NewSource(8))
			buf, ph, hz := make([]float32, 1600), 0.0, 1200.0
			for s := 0; s < 3000; s++ { // 5 min: szum, potem skaczące tony
				if s > 1500 {
					hz = 300 + rng.Float64()*2400
				}
				for i := range buf {
					buf[i] = float32(rng.NormFloat64() * 0.2)
					if s > 1200 {
						ph += 2 * math.Pi * hz / 16000
						buf[i] = 0.3*float32(math.Sin(ph)) + buf[i]*0.2
					}
				}
				d.Write(buf)
			}
			if len(l.starts) != 0 || len(l.unknown) != 0 {
				t.Fatalf("fałszywy start: %v, kody %v", l.starts, l.unknown)
			}
		})
	}
}

// Ręczny wybór trybu: nagłówek nieznanego kodu startuje wybrany tryb; w Auto idzie komunikat z kodem.
func TestUnknownVISAndForcedMode(t *testing.T) {
	m := ByName("Martin M1")
	x := *m
	x.VIS = 36 // Martin M3: ta sama linia co M1, nieznany kod
	sig := noisy(Encode(&x, testImage(m.W, m.H), 16000)[:2*16000], 30, 1, 0, 9)
	d, l := logDec()
	feed(d, sig)
	if len(l.unknown) != 1 || l.unknown[0] != 36 || len(l.starts) != 0 || VISName(36) != "Martin M3" {
		t.Fatalf("Auto: kody %v, start %v", l.unknown, l.starts)
	}
	d, l = logDec()
	d.SetMode(m)
	feed(d, sig)
	if len(l.starts) != 1 || l.starts[0] != m.Name || l.lines == 0 {
		t.Fatalf("ręcznie: start %v, linii %d", l.starts, l.lines)
	}
	d.SetMode(ByName("PD120"))
	if d.Busy() || len(l.ends) != 1 {
		t.Fatal("zmiana trybu ma przerwać obraz w innym trybie")
	}
}

// Słaby Robot 36: gubi co drugą linię, ale nie może zostać wzięty za Robot 72 ani Scottie DX (7 linii ≈ 1 linia DX).
func TestWeakRobotNotScottieDX(t *testing.T) {
	m := ByName("Robot 36")
	sig := Encode(m, testImage(m.W, m.H), 16000)
	for k := range 8 {
		d, l := logDec()
		from := len(sig)/6 + k*7777
		feed(d, noisy(sig[from:from+15*16000], 4, 0, 0, int64(k)))
		for _, s := range l.starts {
			if s != m.Name {
				t.Errorf("próba %d: %v", k, l.starts)
			}
		}
	}
}
