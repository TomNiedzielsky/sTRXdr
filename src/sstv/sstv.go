// SPDX-License-Identifier: GPL-3.0-only
//
// SSTV (własny kod sTRXdr, bez cudzych bibliotek): nadajnik i odbiornik trybów Martin M1/M2, Scottie S1/S2/DX,
// Robot 36/72 i PD50/90/120/180. Odbiór: demodulacja FM (mieszanie do pasma podstawowego wokół 1900 Hz, filtr
// dolnoprzepustowy, różnica faz), wykrycie nagłówka VIS → automatyczny wybór trybu, budowanie obrazu linia
// po linii. Taktowanie wg specyfikacji trybów (J. L. Barber N7CXI, „Proposal for SSTV Mode Specifications”,
// Dayton 2000) – wartości liczbowe są faktami technicznymi standardu.
package sstv

import "math"

// Kanały linii.
const (
	chR = iota
	chG
	chB
	chY  // jasność (Robot/PD)
	chY2 // druga linia jasności (PD)
	chV  // R-Y
	chU  // B-Y
	chUV // Robot 36: R-Y w liniach parzystych, B-Y w nieparzystych
)

type seg struct {
	ms  float64
	hz  float64 // >0: ton stały
	ch  int     // gdy hz==0: kanał obrazu
	pix int     // liczba pikseli w kanale
}

// Mode: opis trybu. Linia „Seq” obejmuje LinesPerSeq linii obrazu (PD: 2, pozostałe: 1).
type Mode struct {
	Name        string
	VIS         int
	W, H        int
	Seq         []seg
	LinesPerSeq int
	PreMs       float64 // ton po VIS przed pierwszą linią (Scottie: początkowy synchro 9 ms)
	YUV         bool
}

func (m *Mode) seqMs() float64 {
	t := 0.0
	for _, s := range m.Seq {
		t += s.ms
	}
	return t
}

// DurationSec: czas nadawania (VIS + obraz).
func (m *Mode) DurationSec() float64 {
	return (visMs + m.PreMs + m.seqMs()*float64(m.H/m.LinesPerSeq)) / 1000
}

const visMs = 300 + 10 + 300 + 30*10

func martin(name string, vis int, colorMs float64) *Mode {
	return &Mode{Name: name, VIS: vis, W: 320, H: 256, LinesPerSeq: 1, Seq: []seg{
		{ms: 4.862, hz: 1200}, {ms: 0.572, hz: 1500},
		{ms: colorMs, ch: chG, pix: 320}, {ms: 0.572, hz: 1500},
		{ms: colorMs, ch: chB, pix: 320}, {ms: 0.572, hz: 1500},
		{ms: colorMs, ch: chR, pix: 320}, {ms: 0.572, hz: 1500}}}
}

func scottie(name string, vis int, colorMs float64) *Mode {
	return &Mode{Name: name, VIS: vis, W: 320, H: 256, LinesPerSeq: 1, PreMs: 9, Seq: []seg{
		{ms: 1.5, hz: 1500}, {ms: colorMs, ch: chG, pix: 320},
		{ms: 1.5, hz: 1500}, {ms: colorMs, ch: chB, pix: 320},
		{ms: 9, hz: 1200}, {ms: 1.5, hz: 1500}, {ms: colorMs, ch: chR, pix: 320}}}
}

func pd(name string, vis, w, h int, colorMs float64) *Mode {
	return &Mode{Name: name, VIS: vis, W: w, H: h, LinesPerSeq: 2, YUV: true, Seq: []seg{
		{ms: 20, hz: 1200}, {ms: 2.08, hz: 1500},
		{ms: colorMs, ch: chY, pix: w}, {ms: colorMs, ch: chV, pix: w},
		{ms: colorMs, ch: chU, pix: w}, {ms: colorMs, ch: chY2, pix: w}}}
}

var Modes = []*Mode{
	martin("Martin M1", 44, 146.432),
	martin("Martin M2", 40, 73.216),
	scottie("Scottie S1", 60, 138.24),
	scottie("Scottie S2", 56, 88.064),
	scottie("Scottie DX", 76, 345.6),
	{Name: "Robot 36", VIS: 8, W: 320, H: 240, LinesPerSeq: 1, YUV: true, Seq: []seg{
		{ms: 9, hz: 1200}, {ms: 3, hz: 1500}, {ms: 88, ch: chY, pix: 320},
		{ms: 4.5, hz: -1}, {ms: 1.5, hz: 1900}, {ms: 44, ch: chUV, pix: 160}}},
	{Name: "Robot 72", VIS: 12, W: 320, H: 240, LinesPerSeq: 1, YUV: true, Seq: []seg{
		{ms: 9, hz: 1200}, {ms: 3, hz: 1500}, {ms: 138, ch: chY, pix: 320},
		{ms: 4.5, hz: 1500}, {ms: 1.5, hz: 1900}, {ms: 69, ch: chV, pix: 160},
		{ms: 4.5, hz: 1500}, {ms: 1.5, hz: 1900}, {ms: 69, ch: chU, pix: 160}}},
	pd("PD50", 93, 320, 256, 91.52),
	pd("PD90", 99, 320, 256, 170.24),
	pd("PD120", 95, 640, 496, 121.6),
	pd("PD160", 98, 512, 400, 195.584),
	pd("PD180", 96, 640, 496, 183.04),
	pd("PD240", 97, 640, 496, 244.48),
	pd("PD290", 94, 800, 616, 228.8),
}

func ByName(n string) *Mode {
	for _, m := range Modes {
		if m.Name == n {
			return m
		}
	}
	return nil
}

func ByVIS(v int) *Mode {
	for _, m := range Modes {
		if m.VIS == v {
			return m
		}
	}
	return nil
}

func lvlHz(v float64) float64 { return 1500 + 800*v/255 }

func clamp8(x float64) uint8 {
	if x < 0 {
		return 0
	}
	if x > 255 {
		return 255
	}
	return uint8(x + 0.5)
}

// BT.601 (zakres studyjny) – jak w Robot/PD.
func rgb2yuv(r, g, b float64) (y, u, v float64) {
	y = 16 + (65.738*r+129.057*g+25.064*b)/256
	u = 128 + (-37.945*r-74.494*g+112.439*b)/256
	v = 128 + (112.439*r-94.154*g-18.285*b)/256
	return
}

func yuv2rgb(y, u, v float64) (r, g, b uint8) {
	yy := 1.164 * (y - 16)
	return clamp8(yy + 1.596*(v-128)), clamp8(yy - 0.813*(v-128) - 0.391*(u-128)), clamp8(yy + 2.018*(u-128))
}

// Image: RGB 8 bit, W*H*3.
type Image struct {
	W, H int
	Pix  []uint8
}

func (im *Image) at(x, y int) (float64, float64, float64) {
	if x >= im.W {
		x = im.W - 1
	}
	if y >= im.H {
		y = im.H - 1
	}
	o := (y*im.W + x) * 3
	return float64(im.Pix[o]), float64(im.Pix[o+1]), float64(im.Pix[o+2])
}

// Encode: sygnał (−1..1) z nagłówkiem VIS; obraz musi mieć wymiary trybu.
func Encode(m *Mode, im *Image, fs float64) []float32 {
	est := int(m.DurationSec()*fs) + int(fs)
	out := make([]float32, 0, est)
	var ph, tMs float64
	n := 0
	tone := func(hz, ms float64) {
		tMs += ms
		end := int(math.Round(tMs * fs / 1000))
		for ; n < end; n++ {
			ph += 2 * math.Pi * hz / fs
			if ph > 2*math.Pi {
				ph -= 2 * math.Pi
			}
			out = append(out, float32(math.Sin(ph)))
		}
	}
	// VIS: leader, break, leader, start, 7 bitów (LSB pierwszy, 1=1100, 0=1300), parzystość, stop
	tone(1900, 300)
	tone(1200, 10)
	tone(1900, 300)
	tone(1200, 30)
	ones := 0
	for i := 0; i < 7; i++ {
		if m.VIS>>i&1 == 1 {
			ones++
			tone(1100, 30)
		} else {
			tone(1300, 30)
		}
	}
	if ones%2 == 1 {
		tone(1100, 30)
	} else {
		tone(1300, 30)
	}
	tone(1200, 30)
	if m.PreMs > 0 {
		tone(1200, m.PreMs)
	}
	for y := 0; y < m.H; y += m.LinesPerSeq {
		for _, s := range m.Seq {
			if s.hz > 0 {
				tone(s.hz, s.ms)
				continue
			}
			if s.hz < 0 { // Robot 36: separator 1500 (R-Y, linia parzysta) / 2300 (B-Y, nieparzysta)
				if y%2 == 0 {
					tone(1500, s.ms)
				} else {
					tone(2300, s.ms)
				}
				continue
			}
			px := s.ms / float64(s.pix)
			for i := 0; i < s.pix; i++ {
				x := i * m.W / s.pix
				tone(lvlHz(chanVal(m, im, s.ch, x, y, m.W/s.pix)), px)
			}
		}
	}
	return out
}

func chanVal(m *Mode, im *Image, ch, x, y, xs int) float64 {
	switch ch {
	case chR, chG, chB:
		r, g, b := im.at(x, y)
		return [3]float64{r, g, b}[ch]
	}
	// YUV: chroma z dwóch linii (para) i xs pikseli
	avg := func(f func(r, g, b float64) float64, y0, ny int) float64 {
		s, k := 0.0, 0
		for yy := y0; yy < y0+ny; yy++ {
			for xx := x; xx < x+xs; xx++ {
				r, g, b := im.at(xx, yy)
				s += f(r, g, b)
				k++
			}
		}
		return s / float64(k)
	}
	Y := func(r, g, b float64) float64 { y, _, _ := rgb2yuv(r, g, b); return y }
	U := func(r, g, b float64) float64 { _, u, _ := rgb2yuv(r, g, b); return u }
	V := func(r, g, b float64) float64 { _, _, v := rgb2yuv(r, g, b); return v }
	y0 := y - y%2
	switch ch {
	case chY:
		return avg(Y, y, 1)
	case chY2:
		return avg(Y, y+1, 1)
	case chV:
		return avg(V, y0, 2)
	case chU:
		return avg(U, y0, 2)
	case chUV:
		if y%2 == 0 {
			return avg(V, y0, 2)
		}
		return avg(U, y0, 2)
	}
	return 0
}

// visExt: znacznik 16-bitowego nagłówka MMSSTV (0x23).
const visExt = 0x23

// visNames: tryby, których nie dekodujemy – tylko nazwa do komunikatu.
var visNames = map[int]string{4: "Robot 24", 32: "Martin M4", 36: "Martin M3", 48: "Scottie S4", 52: "Scottie S3",
	55: "Wraase SC2-180", 63: "Wraase SC2-120", visExt: "MMSSTV MP/MR/ML"}

// VISName: nazwa nieobsługiwanego trybu ("" = nieznana).
func VISName(v int) string { return visNames[v] }
