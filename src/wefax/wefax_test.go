// SPDX-License-Identifier: GPL-3.0-only
package wefax

import (
	"math"
	"math/rand"
	"testing"
)

// fax: jasność w czasie → dźwięk FM 1500–2300 Hz z szumem; clock = odchyłka zegara nadajnika.
type fax struct {
	out []float32
	ph  float64
	r   *rand.Rand
}

func (f *fax) add(sec, noise float64, v func(t float64) float64) {
	for i := 0; i < int(sec*16000); i++ {
		f.ph = math.Mod(f.ph+2*math.Pi*(1500+800*v(float64(i)/16000))/16000, 2*math.Pi)
		f.out = append(f.out, float32(0.3*math.Sin(f.ph)+noise*f.r.NormFloat64()))
	}
}
func square(hz float64) func(float64) float64 {
	return func(t float64) float64 { return math.Round(math.Mod(t*hz, 1)) }
}

// mapa próbna: biała, czarny pas 30–35% szerokości
func pic(t float64) float64 {
	if x := math.Mod(t/LineSec, 1); x > 0.30 && x < 0.35 {
		return 0
	}
	return 1
}

func blackAt(row []uint8) (a, b int) {
	a = -1
	for x, v := range row {
		if v < 128 {
			if a < 0 {
				a = x
			}
			b = x
		}
	}
	return
}

func TestWholeMap(t *testing.T) {
	for _, noise := range []float64{0, 0.08} {
		f := &fax{r: rand.New(rand.NewSource(3))}
		f.add(3.137, 0.1, func(float64) float64 { return 0.5 }) // szum i nośna przed mapą: początek linii w przypadkowym miejscu
		f.add(5, noise, square(300))
		f.add(30, noise, func(t float64) float64 { // impuls biały 5%, środek na początku linii
			if x := math.Mod(t/LineSec, 1); x < 0.025 || x > 0.975 {
				return 1
			}
			return 0
		})
		f.add(100, noise, pic)
		f.add(5, noise, square(450))
		f.add(5, 0.1, func(float64) float64 { return 0 })
		d := NewDecoder(16000)
		var got [][]uint8
		n := 0
		d.OnEnd = func(r [][]uint8, whole bool) {
			if len(r) > MinSave && whole {
				got = r
				n++
			}
		}
		d.Write(f.out)
		if n != 1 || len(got) < 255 || len(got) > 275 {
			t.Fatalf("szum %v: obrazów %d, linii %d", noise, n, len(got))
		}
		if noise == 0 {
			if a, b := blackAt(got[150]); math.Abs(float64(a)-0.30*Width) > 12 || math.Abs(float64(b)-0.35*Width) > 12 {
				t.Fatalf("pas na %d–%d", a, b)
			}
		}
	}
}

// Włączenie w środku mapy: linie idą od razu, lewy brzeg i pochylenie ustawia użytkownik.
func TestShiftSlant(t *testing.T) {
	f := &fax{r: rand.New(rand.NewSource(1))}
	f.add(60, 0, func(t float64) float64 { return pic(t * (1 + 1e-4)) })
	d := NewDecoder(16000)
	d.Write(f.out)
	if len(d.Rows) != 120 {
		t.Fatal(len(d.Rows))
	}
	a0, _ := blackAt(d.Rows[10])
	a1, _ := blackAt(d.Rows[110])
	d.Slant(float64(a1-a0) / 100)
	if a1, _ = blackAt(d.Rows[110]); a1-a0 > 3 || a0-a1 > 3 {
		t.Fatalf("po wyprostowaniu %d, było %d", a1, a0)
	}
	d.Shift(a0)
	if a, _ := blackAt(d.Rows[60]); a > 3 {
		t.Fatalf("brzeg na %d", a)
	}
}

// Sam szum nie udaje tonu startu ani końca.
func TestNoiseNoTone(t *testing.T) {
	f := &fax{r: rand.New(rand.NewSource(5))}
	d := NewDecoder(16000)
	d.OnEnd = func([][]uint8, bool) { t.Fatal("fałszywy koniec obrazu") }
	for i := 0; i < 16000*600; i++ {
		f.out = append(f.out, float32(0.2*f.r.NormFloat64()))
	}
	d.Write(f.out)
}
