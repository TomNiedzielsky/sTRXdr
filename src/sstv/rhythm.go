// SPDX-License-Identifier: GPL-3.0-only
//
// Rozpoznanie trybu bez nagłówka VIS: z rytmu impulsów synchronizacji 1200 Hz (każdy tryb ma inny odstęp i długość
// impulsu). Dzięki temu odbiór rusza także po włączeniu w trakcie obrazu albo gdy nagłówek zniknął w zaniku.
package sstv

import "math"

const (
	rhStepMs = 0.5  // krok przeglądania
	rhWinMs  = 3    // uśrednianie częstotliwości
	rhEdgeHz = 1350 // między impulsem (1200) a czernią (1500)
	rhTolMs  = 2.0  // dokładność trafienia w rytm
	rhKeepMs = 10000
	rhLostMs = 6000 // tyle bez synchronizacji = koniec obrazu rozpoczętego bez nagłówka
	idleKeep = 9000 // bez obrazu trzymamy tyle dźwięku, żeby narysować linie sprzed rozpoznania (Scottie DX: 6 linii)
)

// pulse: impuls ok. 1200 Hz (koniec, długość; próbki).
type pulse struct{ end, dur float64 }

// scanPulses: dopisuje nowe impulsy synchronizacji ze świeżego dźwięku.
func (d *Decoder) scanPulses() {
	step, half := d.ms(rhStepMs), d.ms(rhWinMs)/2
	if d.rhPos < float64(d.base)+half {
		d.rhPos, d.rhStart = float64(d.base)+half, -1
	}
	for ; d.rhPos+half < float64(d.end()); d.rhPos += step {
		low := d.avg(d.rhPos-half, d.rhPos+half) < rhEdgeHz
		if low && d.rhStart < 0 {
			d.rhStart = d.rhPos
		} else if !low && d.rhStart >= 0 {
			p := pulse{d.rhPos, d.rhPos - d.rhStart}
			d.rhStart = -1
			if p.dur < d.ms(2) || p.dur > d.ms(32) || !near(d.avg(p.end-p.dur*0.8, p.end-p.dur*0.2), 1200, 130) {
				continue
			}
			d.pulses = append(d.pulses, p)
			d.rhNew = true
		}
	}
	k := 0
	for k < len(d.pulses) && d.pulses[k].end < float64(d.end())-d.ms(rhKeepMs) {
		k++
	}
	d.pulses = d.pulses[k:]
}

// rhythm: tryb pasujący do ostatnich impulsów i koniec najstarszego impulsu tego rytmu, który jest jeszcze w buforze.
func (d *Decoder) rhythm() (*Mode, float64, bool) {
	if !d.rhNew || len(d.pulses) < 5 {
		return nil, 0, false
	}
	d.rhNew = false
	last := d.pulses[len(d.pulses)-1].end
	var best *Mode
	var anchor float64
	for _, m := range Modes {
		if (d.force != nil && m != d.force) || (best != nil && m.seqMs() >= best.seqMs()) {
			continue // przy kilku pasujących wygrywa najkrótszy odstęp
		}
		n := int(math.Max(6, math.Ceil(3000/m.seqMs())))
		need := int(math.Ceil(0.75 * float64(n)))
		if d.force != nil { // tryb wybrany ręcznie: nie trzeba go odróżniać od innych
			need = int(math.Ceil(0.6 * float64(n)))
		}
		per := d.ms(m.seqMs())
		if last-float64(n-1)*per < d.pulses[0].end-per { // za krótko słuchamy
			continue
		}
		hits, end := d.rhythmHits(m, last, n)
		if hits < need || (d.force == nil && d.shorterFits(m, last)) {
			continue
		}
		best, anchor = m, end
	}
	return best, anchor, best != nil
}

// rhythmHits: ile z n impulsów wstecz od last pasuje do trybu; koniec najstarszego z nich (uśredniony po trafieniach).
func (d *Decoder) rhythmHits(m *Mode, last float64, n int) (hits int, end float64) {
	_, dur, _ := syncSeg(m)
	per, sum, oldest := d.ms(m.seqMs()), 0.0, 0
	for k := 0; k < n; k++ {
		want := last - float64(k)*per
		for _, p := range d.pulses {
			if near(p.end, want, d.ms(rhTolMs)) && p.dur > d.ms(dur*0.5) && p.dur < d.ms(dur*1.6+1) {
				hits++
				sum += p.end - want
				oldest = k
				break
			}
		}
	}
	return hits, last + sum/math.Max(1, float64(hits)) - float64(oldest)*per
}

// shorterFits: odstęp m to wielokrotność krótszego trybu, który też pasuje – to ten krótszy, tylko słabo słyszany
// (Robot 36: 2 linie = Robot 72, 7 linii = Scottie DX).
func (d *Decoder) shorterFits(m *Mode, last float64) bool {
	for _, x := range Modes {
		k := math.Round(m.seqMs() / x.seqMs())
		if k < 2 || !near(k*x.seqMs(), m.seqMs(), rhTolMs) {
			continue
		}
		const n = 14
		all, _ := d.rhythmHits(x, last, n)
		common, _ := d.rhythmHits(m, last, (n-1)/int(k)+1)
		if between := n - (n-1)/int(k) - 1; (all-common)*5 >= between*2 { // liczą się impulsy pomiędzy liniami m
			return true
		}
	}
	return false
}

// tryRhythm: start obrazu z rytmu. W trakcie innego obrazu tylko wtedy, gdy ten od 3 s nie ma synchronizacji.
func (d *Decoder) tryRhythm() bool {
	d.scanPulses()
	if d.mode != nil && !d.lost(3000) {
		return false
	}
	m, end, ok := d.rhythm()
	if !ok {
		return false
	}
	off, dur, _ := syncSeg(m)
	per := d.ms(m.seqMs())
	t0 := end - d.ms(off+dur)
	if d.mode == m { // ten sam rytm w tej samej fazie = ten sam obraz po zaniku
		ph := math.Mod(t0-d.t0, per*d.rate)
		if math.Abs(ph) < d.ms(8) || per*d.rate-math.Abs(ph) < d.ms(8) {
			return false
		}
	}
	for t0 < float64(d.base)+d.ms(5) {
		t0 += per
	}
	if m.VIS == 8 && !d.robotEven(m, t0, per) { // Robot 36: pierwsza musi być linia parzysta (R-Y)
		t0 += per
	}
	d.abort()
	d.begin(m, t0)
	d.noVIS = true
	return true
}

// robotEven: ton rozdzielacza 1500 Hz = linia parzysta, 2300 Hz = nieparzysta (głosowanie z kilku linii).
func (d *Decoder) robotEven(m *Mode, t0, per float64) bool {
	at, vote := 0.0, 0
	for _, s := range m.Seq {
		if s.hz < 0 {
			break
		}
		at += s.ms
	}
	for k := 0; t0+float64(k+1)*per < float64(d.end()); k++ {
		a := t0 + float64(k)*per + d.ms(at)
		if (d.avg(a+d.ms(1), a+d.ms(3.5)) < 1900) == (k%2 == 0) {
			vote++
		} else {
			vote--
		}
	}
	return vote >= 0
}

// lost: w ostatnich ms prawie nie ma synchronizacji (pojedyncze trafienia daje też sam szum).
func (d *Decoder) lost(ms float64) bool {
	n := int(math.Max(3, math.Ceil(ms/d.mode.seqMs())))
	if len(d.syncHit) < n {
		return false
	}
	hits := 0
	for _, h := range d.syncHit[len(d.syncHit)-n:] {
		if h {
			hits++
		}
	}
	return float64(hits) <= 0.35*float64(n)
}

// rhythmLost: obraz bez nagłówka nie ma znanego końca – kończymy, gdy synchronizacja zniknie na dłużej.
func (d *Decoder) rhythmLost() bool {
	return d.mode != nil && d.noVIS && d.lost(rhLostMs)
}

// cutTail: szum narysowany po ostatniej synchronizacji zamieniony na czerń.
func (d *Decoder) cutTail() {
	k := len(d.syncHit) - 1
	for k >= 2 && !(d.syncHit[k] && d.syncHit[k-1] && d.syncHit[k-2]) {
		k--
	}
	y := (k + 1) * d.mode.LinesPerSeq
	if from := y * d.mode.W * 3; from >= 0 && from < len(d.img.Pix) {
		clear(d.img.Pix[from:])
	}
}

// SetMode: ręczny wybór trybu odbioru (nil = Auto). Zmiana na inny tryb przerywa obraz w toku.
func (d *Decoder) SetMode(m *Mode) {
	d.force = m
	if m != nil && d.mode != nil && d.mode != m {
		d.Reset()
	}
	d.rhNew = len(d.pulses) > 0
}
