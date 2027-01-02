// SPDX-License-Identifier: GPL-3.0-only
// Package wefax: mapy pogody nadawane dźwiękiem (radiofaks, IOC 576, 120 linii/min): czerń 1500 Hz, biel 2300 Hz.
// Kolejność nadawania: ton startu (przełączanie 300 razy/s), ok. 30 s linii fazujących (wąski impuls = początek linii),
// mapa, ton końca (450 razy/s). Odbiór działa też od środka mapy: wtedy lewy brzeg ustawia się ręcznie (Shift).
package wefax

import (
	"math"
	"slices"
)

const (
	Width    = 1810 // punktów w linii (π · 576)
	LineSec  = 0.5  // 120 linii/min
	MaxLines = 2400 // 20 min; dłuższy odbiór zaczyna nowy obraz
	MinSave  = 120  // krótszych obrazów nie zapisujemy (1 min)
	center   = 1900.0
	half     = 400.0
	nTaps    = 31
)

// Decoder: Write() z próbkami audio; zdarzenia OnStart (nowy, pusty obraz), OnLine, OnPhase (obraz przesunięty w całości),
// OnEnd (koniec; real = na pewno mapa: był ton startu z fazowaniem albo ton końca; sam szum i przerwy między mapami nie).
type Decoder struct {
	OnStart func()
	OnLine  func(y int, row []uint8)
	OnPhase func()
	OnEnd   func(rows [][]uint8, real bool)
	Rows    [][]uint8

	fs, spl  float64 // próbek na linię
	slant    float64 // poprawka pochylenia: punktów na linię
	taps     [nTaps]float64
	hi, hq   [nTaps]float64
	hp       int
	ph       float64
	pi, pq   float64
	pos      float64 // położenie w linii, 0..spl
	sum, cnt [Width]float64

	high       bool // tony startu i końca: zbocza i odstępy między nimi
	gap        int
	win, edges int
	good       [2]int
	run        [2]int

	phasing int  // ile linii fazujących jeszcze czekamy; 0 = już nie
	phased  bool // początek linii znaleziony, czyli to na pewno mapa
	found   []float64
}

func NewDecoder(fs float64) *Decoder {
	d := &Decoder{fs: fs, spl: fs * LineSec}
	fc, s := 900/fs, 0.0
	for i := range d.taps {
		k := float64(i - (nTaps-1)/2)
		v := 2 * fc
		if k != 0 {
			v = math.Sin(2*math.Pi*fc*k) / (math.Pi * k)
		}
		d.taps[i] = v * (0.54 - 0.46*math.Cos(2*math.Pi*float64(i)/(nTaps-1)))
		s += d.taps[i]
	}
	for i := range d.taps {
		d.taps[i] /= s
	}
	return d
}

func (d *Decoder) Write(x []float32) {
	for _, v := range x {
		d.sample(d.demod(float64(v)))
	}
}

// demod: próbka → jasność 0 (czerń) – 1 (biel) z częstotliwości chwilowej.
func (d *Decoder) demod(v float64) float64 {
	d.ph = math.Mod(d.ph+2*math.Pi*center/d.fs, 2*math.Pi)
	d.hi[d.hp], d.hq[d.hp] = v*math.Cos(d.ph), -v*math.Sin(d.ph)
	d.hp = (d.hp + 1) % nTaps
	var i, q float64
	for k := range d.taps {
		j := (d.hp + k) % nTaps
		i += d.hi[j] * d.taps[k]
		q += d.hq[j] * d.taps[k]
	}
	f := math.Atan2(q*d.pi-i*d.pq, i*d.pi+q*d.pq) * d.fs / (2 * math.Pi)
	d.pi, d.pq = i, q
	return min(1, max(0, 0.5+f/(2*half)))
}

func (d *Decoder) sample(v float64) {
	p := min(Width-1, int(d.pos/d.spl*Width))
	d.sum[p] += v
	d.cnt[p]++
	if d.pos++; d.pos >= d.spl {
		d.pos -= d.spl
		d.line()
	}
	d.tones(v)
}

func (d *Decoder) line() {
	row := make([]uint8, Width)
	last := 0.0
	for p := range row {
		if d.cnt[p] > 0 {
			last = d.sum[p] / d.cnt[p]
		}
		row[p] = uint8(last*255 + 0.5)
	}
	d.sum, d.cnt = [Width]float64{}, [Width]float64{}
	if d.phasing > 0 {
		d.phase(row)
	}
	rotate(row, d.slant*float64(len(d.Rows)))
	if len(d.Rows) == 0 && d.OnStart != nil {
		d.OnStart()
	}
	d.Rows = append(d.Rows, row)
	if d.OnLine != nil {
		d.OnLine(len(d.Rows)-1, row)
	}
	if len(d.Rows) >= MaxLines {
		d.End(false)
	}
}

// phase: linia fazująca jest prawie jednolita, z jednym wąskim impulsem przeciwnego koloru. Gdy linie fazujące się skończą,
// środek impulsu (mediana) staje się początkiem linii.
func (d *Decoder) phase(row []uint8) {
	d.phasing--
	mean := 0.0
	for _, v := range row {
		mean += float64(v) / 255 / Width
	}
	var re, im, e float64
	for p, v := range row {
		b := float64(v) / 255
		if mean > 0.5 {
			b = 1 - b
		}
		if b > 0.5 {
			s, c := math.Sincos(2 * math.Pi * float64(p) / Width)
			re, im, e = re+c, im+s, e+1
		}
	}
	ok := e > 0.02*Width && e < 0.12*Width && math.Hypot(re, im) > 0.9*e
	if ok {
		at := math.Mod(math.Atan2(im, re)/(2*math.Pi)*Width+Width, Width)
		if len(d.found) > 0 { // wszystkie położenia względem pierwszego, żeby mediana działała też na brzegu linii
			at = d.found[0] + math.Remainder(at-d.found[0], Width)
		}
		d.found = append(d.found, at)
	}
	if len(d.found) >= 10 && (!ok || d.phasing == 0) {
		slices.Sort(d.found)
		at := d.found[len(d.found)/2]
		d.phasing, d.phased = 0, true
		d.Shift(int(at + 0.5))
	}
}

// Shift: punkt px staje się lewym brzegiem – także w już odebranych liniach.
func (d *Decoder) Shift(px int) {
	px = ((px % Width) + Width) % Width
	d.pos = math.Mod(d.pos-float64(px)/Width*d.spl+d.spl, d.spl)
	for _, r := range d.Rows {
		rotate(r, float64(px))
	}
	if d.OnPhase != nil {
		d.OnPhase()
	}
}

// Slant: poprawka pochylenia obrazu (różnica zegarów nadajnika i karty dźwiękowej), punktów na linię; prostuje też to,
// co już odebrane.
func (d *Decoder) Slant(perLine float64) {
	for y, r := range d.Rows {
		rotate(r, math.Round(perLine*float64(y))-math.Round(d.slant*float64(y)))
	}
	d.slant = perLine
	if d.OnPhase != nil {
		d.OnPhase()
	}
}

func rotate(r []uint8, by float64) {
	n := len(r)
	k := ((int(math.Round(by)) % n) + n) % n
	if k == 0 {
		return
	}
	t := append(slices.Clone(r[k:]), r[:k]...)
	copy(r, t)
}

// End: koniec obrazu (ton końca, przycisk albo wyłączenie modułu).
func (d *Decoder) End(stopTone bool) {
	rows, real := d.Rows, stopTone || d.phased
	d.Rows, d.phasing, d.phased, d.found = nil, 0, false, nil
	if len(rows) > 0 && d.OnEnd != nil {
		d.OnEnd(rows, real)
	}
}

// tones: co 0,25 s liczy zbocza czerń → biel. Ton startu i końca to równe odstępy, szum i mapa takich nie dają.
func (d *Decoder) tones(v float64) {
	d.gap++
	if !d.high && v > 0.65 {
		d.high = true
		d.edges++
		for i, hz := range [2]float64{300, 450} {
			if math.Abs(float64(d.gap)*hz/d.fs-1) < 0.15 {
				d.good[i]++
			}
		}
		d.gap = 0
	} else if d.high && v < 0.35 {
		d.high = false
	}
	if d.win++; float64(d.win) < d.fs/4 {
		return
	}
	for i, want := range [2]int{75, 112} {
		if d.good[i] > want*7/10 && d.edges < want*12/10 {
			d.run[i]++
		} else {
			d.run[i] = 0
		}
	}
	d.win, d.edges, d.good = 0, 0, [2]int{}
	if d.run[0] == 4 { // 1 s tonu startu: poprzedni obraz kończymy, zaczynamy nowy
		d.End(false)
		d.phasing = 90
	}
	if d.run[1] == 4 {
		d.End(true)
	}
}
