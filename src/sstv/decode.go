// SPDX-License-Identifier: GPL-3.0-only
package sstv

import "math"

// Decoder: odbiór strumieniowy. Write() z próbkami audio; zdarzenia przez OnStart/OnLine/OnEnd.
type Decoder struct {
	fs       float64
	taps     []float64
	hi, hq   []float64 // historia I/Q (bufor kołowy)
	hp       int
	ph       float64
	prevI    float64
	prevQ    float64
	freq     []float32 // częstotliwość chwilowa od indeksu base
	sum      []float64 // sumy prefiksowe freq (sum[i] = Σ freq[0..i-1])
	base     int64
	scan     int64 // następna pozycja do szukania VIS
	mode     *Mode
	t0       float64 // start obrazu (indeks bezwzględny, ułamkowy)
	seqDone  int
	img      *Image
	pend     []float64 // Robot 36: Y i V linii parzystej
	pendV    []float64
	rate     float64 // 2.0.5: skala czasu (slant); 1 = nominalna
	sync0    float64 // czas pierwszego zmierzonego impulsu sync (ujemny = brak)
	sync0seq int
	OnStart  func(m *Mode)
	OnLine   func(y int, row []uint8)
	OnEnd    func(m *Mode, img *Image, complete bool)
	// 2.0.0: OnIdle – bez obrazu (przed VIS) ciągły podgląd „szumu”: wiersz jasności 0–255 co IdleLineMs.
	OnIdle  func(row []uint8)
	idlePos int64
	// OnUnknown: poprawny nagłówek VIS trybu, którego nie znamy (kod).
	OnUnknown func(vis int)
	unkAt     float64
	force     *Mode   // tryb wybrany ręcznie (nil = Auto)
	pulses    []pulse // rhythm.go: impulsy synchronizacji
	rhPos     float64
	rhStart   float64
	rhNew     bool
	noVIS     bool   // obraz rozpoczęty z rytmu, bez nagłówka
	syncHit   []bool // czy w kolejnych sekwencjach trafiono synchronizację
}

// IdleW, IdleLineMs: podgląd swobodny (bez synchronizacji).
const (
	IdleW      = 320
	IdleLineMs = 300.0
)

func (d *Decoder) idle() {
	n := int64(d.ms(IdleLineMs))
	if d.idlePos < d.base {
		d.idlePos = d.base
	}
	for d.idlePos+n <= d.end() {
		row := make([]uint8, IdleW)
		px := float64(n) / IdleW
		for x := 0; x < IdleW; x++ {
			a := float64(d.idlePos) + float64(x)*px
			v := (d.avg(a, a+px) - 1500) / 800 * 255
			if v < 0 {
				v = 0
			} else if v > 255 {
				v = 255
			}
			row[x] = uint8(v)
		}
		d.OnIdle(row)
		d.idlePos += n
	}
}

func NewDecoder(fs float64) *Decoder {
	const n = 31
	d := &Decoder{fs: fs, taps: make([]float64, n), hi: make([]float64, n), hq: make([]float64, n)}
	fc := 1200 / fs
	s := 0.0
	for i := 0; i < n; i++ {
		k := float64(i - (n-1)/2)
		v := 2 * fc
		if k != 0 {
			v = math.Sin(2*math.Pi*fc*k) / (math.Pi * k)
		}
		v *= 0.54 - 0.46*math.Cos(2*math.Pi*float64(i)/float64(n-1))
		d.taps[i] = v
		s += v
	}
	for i := range d.taps {
		d.taps[i] /= s
	}
	d.sum = []float64{0}
	d.rate, d.sync0 = 1, -1
	d.rhStart, d.unkAt = -1, -1e18
	return d
}

// Busy: trwa odbiór obrazu.
func (d *Decoder) Busy() bool { return d.mode != nil }

// Reset: przerwij bieżący obraz (zdarzenie OnEnd z complete=false).
func (d *Decoder) Reset() {
	if d.mode != nil && d.OnEnd != nil {
		d.OnEnd(d.mode, d.img, false)
	}
	d.mode, d.img = nil, nil
	d.rate, d.sync0 = 1, -1
	d.pulses = nil
	d.scan = d.base + int64(len(d.freq))
}

func (d *Decoder) Write(x []float32) {
	w := 2 * math.Pi * 1900 / d.fs
	n := len(d.taps)
	for _, v := range x {
		d.ph += w
		if d.ph > 2*math.Pi {
			d.ph -= 2 * math.Pi
		}
		d.hi[d.hp] = float64(v) * math.Cos(d.ph)
		d.hq[d.hp] = -float64(v) * math.Sin(d.ph)
		d.hp = (d.hp + 1) % n
		var I, Q float64
		for k := 0; k < n; k++ {
			j := (d.hp + k) % n
			I += d.hi[j] * d.taps[k]
			Q += d.hq[j] * d.taps[k]
		}
		// różnica faz: z * conj(zprev)
		re := I*d.prevI + Q*d.prevQ
		im := Q*d.prevI - I*d.prevQ
		d.prevI, d.prevQ = I, Q
		f := 1900 + math.Atan2(im, re)*d.fs/(2*math.Pi)
		d.freq = append(d.freq, float32(f))
		d.sum = append(d.sum, d.sum[len(d.sum)-1]+f)
	}
	d.process()
	if d.mode != nil {
		d.idlePos = d.end()
	} else if d.OnIdle != nil {
		d.idle()
	}
	d.trim()
}

func (d *Decoder) end() int64 { return d.base + int64(len(d.freq)) }

func (d *Decoder) ms(v float64) float64 { return v * d.fs / 1000 }

// avg: średnia częstotliwość w [a, b) (indeksy bezwzględne).
func (d *Decoder) avg(a, b float64) float64 {
	ia, ib := int64(math.Round(a))-d.base, int64(math.Round(b))-d.base
	if ib <= ia {
		ib = ia + 1
	}
	if ia < 0 {
		ia = 0
	}
	if ib > int64(len(d.freq)) {
		ib = int64(len(d.freq))
	}
	if ib <= ia {
		return 0
	}
	return (d.sum[ib] - d.sum[ia]) / float64(ib-ia)
}

func near(v, c, tol float64) bool { return math.Abs(v-c) <= tol }

func (d *Decoder) process() {
	for {
		if m, end, ok := d.detectVIS(); ok {
			d.abort()
			d.startMode(m, end)
			continue
		}
		if d.tryRhythm() {
			continue
		}
		if d.mode == nil || !d.lines() {
			if d.rhythmLost() {
				d.cutTail()
				d.abort() // nie Reset(): nagłówek następnego obrazu mógł się już zacząć
				d.pulses = nil
			}
			return
		}
	}
}

// abort: nowy obraz w trakcie poprzedniego – zapisz to, co jest.
func (d *Decoder) abort() {
	if d.mode == nil {
		return
	}
	img, m := d.img, d.mode
	d.mode, d.img = nil, nil
	if d.OnEnd != nil {
		d.OnEnd(m, img, false)
	}
}

// begin: nowy pusty obraz, pierwsza linia od t0.
func (d *Decoder) begin(m *Mode, t0 float64) {
	d.mode, d.t0, d.seqDone, d.noVIS = m, t0, 0, false
	d.rate, d.sync0, d.sync0seq = 1, -1, 0
	d.syncHit, d.pulses = nil, nil
	d.img = &Image{W: m.W, H: m.H, Pix: make([]uint8, m.W*m.H*3)}
	d.pend, d.pendV = nil, nil
	if d.OnStart != nil {
		d.OnStart(m)
	}
}

// startMode: po VIS – nowy pusty obraz, rysowanie od pierwszej linii.
func (d *Decoder) startMode(m *Mode, visEnd float64) {
	t0 := visEnd + d.ms(m.PreMs)
	if m.PreMs > 0 { // Scottie: początkowy impuls 1200 Hz tuż po VIS (nie zapisujemy jako sync0 – inna faza niż sync w linii)
		if got, ok := d.findSyncPulse(visEnd, m.PreMs, 12); ok {
			t0 = got + d.ms(m.PreMs)
		}
	}
	d.scan = int64(t0)
	d.begin(m, t0)
}

// detectVIS: nagłówek VIS (leader 1900, break 1200, leader, start 1200, 7 bitów+parzystość 30 ms, 1100/1300).
// Kalibracja częstotliwości z tonu leader. ok=false – nic nowego.
func (d *Decoder) detectVIS() (*Mode, float64, bool) {
	need := int64(d.ms(330))
	lead := d.ms(150)
	if d.scan < d.base+int64(lead)+2 {
		d.scan = d.base + int64(lead) + 2
	}
	if d.mode != nil { // nie przeglądamy całego obrazu – tylko świeży dźwięk, z zapasem na pełny VIS
		floor := d.end() - int64(d.ms(1200))
		if d.scan < floor {
			d.scan = floor
		}
	}
	for ; d.scan+need < d.end(); d.scan++ {
		p := float64(d.scan)
		i := d.scan - d.base
		if i < 1 || !(d.freq[i-1] >= 1550 && d.freq[i] < 1550) {
			continue
		}
		leadHz := d.avg(p-lead, p-d.ms(5))
		if !near(leadHz, 1900, 120) {
			continue
		}
		off := leadHz - 1900 // przesunięcie audio (radio / karta) – bity też o tyle
		if !near(d.avg(p+d.ms(4), p+d.ms(26)), 1200+off, 120) {
			continue
		}
		// pełny wzorzec, jeśli jest historia: pierwszy leader + break 10 ms przed drugim leaderem
		if p-d.ms(520) >= float64(d.base) {
			if !near(d.avg(p-d.ms(500), p-d.ms(350)), 1900+off, 120) {
				continue
			}
			if !near(d.avg(p-d.ms(308), p-d.ms(302)), 1200+off, 150) {
				continue
			}
		}
		v, ones, ok := 0, 0, true
		for k := 1; k <= 8; k++ {
			c := p + d.ms(30*float64(k)+15)
			f := d.avg(c-d.ms(10), c+d.ms(10))
			if !near(f, 1100+off, 120) && !near(f, 1300+off, 120) {
				ok = false
				break
			}
			if f < 1200+off {
				ones++
				if k <= 7 {
					v |= 1 << (k - 1)
				}
			}
		}
		if ones%2 != 0 && v == visExt { // MMSSTV: 16-bitowy nagłówek (MP/MR/ML) – pierwszy bajt 0x23 bez parzystości
			ones++
		}
		if v == 0 || v == 127 { // same jednakowe bity = zwykły ton ok. 1200 Hz po szumie, nie nagłówek
			continue
		}
		if !ok || ones%2 != 0 || !near(d.avg(p+d.ms(275), p+d.ms(295)), 1200+off, 120) {
			continue
		}
		m := ByVIS(v)
		if m == nil && p-d.unkAt > d.ms(1000) {
			d.unkAt = p
			if d.OnUnknown != nil {
				d.OnUnknown(v)
			}
		}
		if d.force != nil { // tryb wybrany ręcznie: nagłówek daje tylko chwilę startu
			m = d.force
		}
		if m == nil {
			continue
		}
		d.scan = int64(p + d.ms(300))
		return m, p + d.ms(300), true
	}
	return nil, 0, false
}

// syncSeg: położenie impulsu 1200 Hz w sekwencji linii (ms od jej początku).
func syncSeg(m *Mode) (off, dur float64, ok bool) {
	t := 0.0
	for _, s := range m.Seq {
		if s.hz == 1200 {
			return t, s.ms, true
		}
		t += s.ms
	}
	return 0, 0, false
}

// findSyncPulse: początek impulsu 1200 Hz – ze zbocza wyjścia do porczu (~1500 Hz).
// Szukanie okna o średniej 1200 psuło pierwszą linię Martina (stop VIS 1200 łączy się z sync).
func (d *Decoder) findSyncPulse(expect, durMs, winMs float64) (float64, bool) {
	dur := d.ms(durMs)
	if dur < 1 {
		dur = 1
	}
	expectEnd := expect + dur
	win := d.ms(winMs)
	lo := int64(math.Floor(expectEnd - win))
	hi := int64(math.Ceil(expectEnd + win))
	if lo < d.base+1 {
		lo = d.base + 1
	}
	if hi > d.end()-1 {
		hi = d.end() - 1
	}
	best, bestI := 1e99, int64(0)
	found := false
	for i := lo; i < hi; i++ {
		k := i - d.base
		if k < 1 || k >= int64(len(d.freq)) {
			continue
		}
		if !(d.freq[k-1] < 1400 && d.freq[k] >= 1400) {
			continue
		}
		if !near(d.avg(float64(i)-dur, float64(i)), 1200, 100) {
			continue
		}
		dev := math.Abs(float64(i) - expectEnd)
		if dev < best {
			best, bestI, found = dev, i, true
		}
	}
	if !found {
		return 0, false
	}
	return float64(bestI) - dur, true
}

// lockSync: kotwica linii i korekcja slantu z impulsów 1200 Hz.
func (d *Decoder) lockSync(seq int) {
	d.syncHit = append(d.syncHit, false) // wywołanie raz na sekwencję, po kolei
	off, dur, ok := syncSeg(d.mode)
	if !ok {
		return
	}
	seqLen := d.ms(d.mode.seqMs())
	expect := d.t0 + float64(seq)*seqLen*d.rate + d.ms(off)
	win := 8.0
	if d.sync0 < 0 {
		win = 16
	}
	got, found := d.findSyncPulse(expect, dur, win)
	if !found {
		return
	}
	delta := got - expect
	d.syncHit[seq] = math.Abs(delta) < d.ms(3)
	if d.sync0 < 0 {
		d.sync0, d.sync0seq = got, seq
	} else if n := seq - d.sync0seq; n >= 2 {
		r := (got - d.sync0) / (float64(n) * seqLen)
		if r > 0.98 && r < 1.02 {
			d.rate = d.rate*0.8 + r*0.2
		}
	}
	lim := d.ms(2)
	if delta > lim {
		delta = lim
	} else if delta < -lim {
		delta = -lim
	}
	d.t0 += 0.5 * delta
}

func lvl(f float64) float64 { return (f - 1500) * 255 / 800 }

// lines: dekoduje kolejne gotowe sekwencje; false = trzeba więcej próbek.
func (d *Decoder) lines() bool {
	m := d.mode
	seqLen := d.ms(m.seqMs())
	nseq := m.H / m.LinesPerSeq
	for d.seqDone < nseq {
		st := d.t0 + float64(d.seqDone)*seqLen*d.rate
		if st+seqLen*d.rate+d.ms(1) > float64(d.end()) {
			return false
		}
		d.lockSync(d.seqDone)
		st = d.t0 + float64(d.seqDone)*seqLen*d.rate
		ch := map[int][]float64{}
		t := st
		for _, s := range m.Seq {
			dur := d.ms(s.ms) * d.rate
			if s.hz == 0 {
				px := dur / float64(s.pix)
				v := make([]float64, s.pix)
				for i := range v {
					a := t + float64(i)*px
					v[i] = lvl(d.avg(a, a+px))
				}
				ch[s.ch] = v
			}
			t += dur
		}
		d.emit(d.seqDone*m.LinesPerSeq, ch)
		d.seqDone++
	}
	img := d.img
	d.scan = int64(d.t0 + float64(nseq)*seqLen*d.rate)
	d.mode, d.img, d.pulses = nil, nil, nil
	d.rate, d.sync0 = 1, -1
	if d.OnEnd != nil {
		d.OnEnd(m, img, true)
	}
	return true
}

func sampleAt(v []float64, x, w int) float64 { return v[x*len(v)/w] }

func (d *Decoder) emit(y int, ch map[int][]float64) {
	m, im := d.mode, d.img
	put := func(yy int, row []uint8) {
		copy(im.Pix[yy*m.W*3:], row)
		if d.OnLine != nil {
			d.OnLine(yy, row)
		}
	}
	row := func(f func(x int) (uint8, uint8, uint8)) []uint8 {
		r := make([]uint8, m.W*3)
		for x := 0; x < m.W; x++ {
			r[3*x], r[3*x+1], r[3*x+2] = f(x)
		}
		return r
	}
	switch {
	case !m.YUV:
		put(y, row(func(x int) (uint8, uint8, uint8) {
			return clamp8(sampleAt(ch[chR], x, m.W)), clamp8(sampleAt(ch[chG], x, m.W)), clamp8(sampleAt(ch[chB], x, m.W))
		}))
	case ch[chU] != nil && ch[chV] != nil && m.LinesPerSeq == 1: // Robot 72: Y, R-Y i B-Y w jednej linii
		put(y, row(func(x int) (uint8, uint8, uint8) {
			return yuv2rgb(sampleAt(ch[chY], x, m.W), sampleAt(ch[chU], x, m.W), sampleAt(ch[chV], x, m.W))
		}))
	case m.LinesPerSeq == 2: // PD
		for k, yc := range []int{chY, chY2} {
			put(y+k, row(func(x int) (uint8, uint8, uint8) {
				return yuv2rgb(sampleAt(ch[yc], x, m.W), sampleAt(ch[chU], x, m.W), sampleAt(ch[chV], x, m.W))
			}))
		}
	default: // Robot 36: para linii
		if y%2 == 0 {
			d.pend, d.pendV = ch[chY], ch[chUV]
			return
		}
		y0, v := d.pend, d.pendV
		if y0 == nil {
			y0, v = ch[chY], ch[chUV]
		}
		u := ch[chUV]
		for k, yv := range [][]float64{y0, ch[chY]} {
			put(y-1+k, row(func(x int) (uint8, uint8, uint8) {
				return yuv2rgb(sampleAt(yv, x, m.W), sampleAt(u, x, m.W), sampleAt(v, x, m.W))
			}))
		}
		d.pend, d.pendV = nil, nil
	}
}

// trim: zwalnia stare próbki (bez obrazu: ostatnie 9 s; w trakcie: od bieżącej linii).
func (d *Decoder) trim() {
	keep := d.end() - int64(d.ms(idleKeep))
	if d.mode != nil {
		keep = int64(d.t0+float64(d.seqDone)*d.ms(d.mode.seqMs())*d.rate) - int64(d.ms(50))
		// zostaw 1,2 s historii – nowy nagłówek VIS musi się zmieścić, zanim go wytniemy jako „starą linię”
		if visKeep := d.end() - int64(d.ms(1200)); keep > visKeep {
			keep = visKeep
		}
	}
	if keep > d.scan-int64(d.ms(200)) && d.mode == nil {
		keep = d.scan - int64(d.ms(200))
	}
	if keep < d.base {
		keep = d.base
	}
	if keep > d.end()-1 {
		return
	}
	cut := keep - d.base
	if cut < int64(d.fs) || cut >= int64(len(d.freq)) || cut >= int64(len(d.sum)-1) { // tnij partiami ≥ 1 s
		return
	}
	d.freq = append(d.freq[:0:0], d.freq[cut:]...)
	off := d.sum[cut]
	ns := make([]float64, len(d.sum)-int(cut))
	for i := range ns {
		ns[i] = d.sum[int(cut)+i] - off
	}
	d.sum = ns
	d.base += cut
}
