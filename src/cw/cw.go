// SPDX-License-Identifier: GPL-3.0-only
//
// Package cw: strumieniowy dekoder CW (port klasycznej ścieżki „ours” z cw-lab):
// wykrycie tonu 300–1200 Hz, demodulacja I/Q + obwiednia, próg adaptacyjny z histerezą,
// śledzenie długości kropki (WPM), klasyfikacja kropka/kreska, przerwy znak/słowo.
package cw

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

var morse = map[string]string{
	".-": "A", "-...": "B", "-.-.": "C", "-..": "D", ".": "E", "..-.": "F", "--.": "G", "....": "H", "..": "I", ".---": "J",
	"-.-": "K", ".-..": "L", "--": "M", "-.": "N", "---": "O", ".--.": "P", "--.-": "Q", ".-.": "R", "...": "S", "-": "T",
	"..-": "U", "...-": "V", ".--": "W", "-..-": "X", "-.--": "Y", "--..": "Z",
	"-----": "0", ".----": "1", "..---": "2", "...--": "3", "....-": "4", ".....": "5", "-....": "6", "--...": "7", "---..": "8", "----.": "9",
	".-.-.-": ".", "--..--": ",", "..--..": "?", "-..-.": "/", "-...-": "=", ".-.-.": "+", "-....-": "-", "...-.-": "<SK>", ".-...": "<AS>",
	"-.--.": "(", "-.--.-": ")", ".----.": "'", "---...": ":", "-.-.--": "!", ".--.-.": "@",
}

// Encode: tekst -> elementy (do testów i generatora).
func Encode(text string) []string {
	rev := map[string]string{}
	for k, v := range morse {
		rev[v] = k
	}
	var out []string
	for _, w := range strings.Fields(strings.ToUpper(text)) {
		for _, ch := range w {
			if c, ok := rev[string(ch)]; ok {
				out = append(out, c)
			}
		}
		out = append(out, " ")
	}
	return out
}

type Decoder struct {
	Rate     int
	FixedHz  float64 // >0: stały ton (np. pitch radia); 0 = auto
	Weak     bool    // 2.2.0: tryb słabych sygnałów (niższe progi względem SNR, szerszy zakres tonu)
	tone     float64
	phase    float64
	lpI, lpQ float64
	l2I, l2Q float64
	envS     float64
	pend     int // ramki kandydata na zmianę stanu (odporność na szum)
	frameN   int
	acc      float64
	accN     int
	// obwiednia (ramki 2 ms)
	floor, peak float64
	on          bool
	run         int // długość bieżącego stanu w ramkach
	ditF        float64
	dahF        float64
	sym         strings.Builder
	out         strings.Builder
	spaceSent   bool
	gaps        [gapHist]float64 // ostatnie przerwy po znakach (kropki), gaps.go
	gapPos      int
	gapN        int
	wordTh      float64 // bieżący próg spacji (kropki)
	// auto-ton
	hist    []float64
	histPos int
	tick    int
	marks   int
	// 2.2.0 (t607): pre-roll – ostatnie ~1,5 s audio; po złapaniu tonu dekodujemy je wstecz (pierwsze znaki nie giną)
	pre    []float32
	prePos int
	preN   int
	locked bool
	chars  int     // liczba wypisanych znaków
	lockCh int     // chars w chwili utraty tonu (pre-roll tylko, gdy od tego czasu nic nie wypisano)
	cand   float64 // kandydat na nowy ton (szybka zmiana przy QSY)
	candN  int
	fast   int // liczba szybkich analiz tonu po zmianie
	ev     []string
	hold   int // >0: próbki do zebrania po złapaniu tonu przed dekodowaniem pre-rollu
	held   int
	tEnv   []float64 // surowa obwiednia ostatnich 3 s – niezależny pomiar tempa (tempo.go)
	tPos   int
	lGaps  []float64 // ostatnie przerwy (ramki) i próg litery z nich wyliczony (letter.go)
	letTh  float64
	symG   []float64 // przerwy wewnątrz bieżącego znaku
}

const (
	preRollSec = 1.5
	holdSec    = 0.6 // jednorazowe opóźnienie po złapaniu tonu (poziomy szumu i znaku z prawdziwego sygnału)
)

const frameMs = 2.0

func New(rate int) *Decoder {
	d := &Decoder{Rate: rate, ditF: 60 / frameMs, dahF: 180 / frameMs, floor: 1e-4, peak: 1e-3, tone: 700}
	d.frameN = int(float64(rate) * frameMs / 1000)
	return d
}

// WPM: bieżąca szacowana prędkość.
func (d *Decoder) WPM() int { return int(math.Round(1200 / (d.ditF * frameMs))) }

// Tone: bieżąca częstotliwość tonu.
func (d *Decoder) Tone() float64 { return d.tone }

// SNR: stosunek poziomu znaku do szumu (dB) – do dziennika.
func (d *Decoder) SNR() float64 { return 20 * math.Log10(d.peak/math.Max(d.floor, 1e-9)) }

// Events: zdarzenia dekodera od ostatniego wywołania (CW-DEC w dzienniku).
func (d *Decoder) Events() []string {
	e := d.ev
	d.ev = nil
	return e
}

func (d *Decoder) event(f string, a ...any) {
	if len(d.ev) < 16 {
		d.ev = append(d.ev, fmt.Sprintf(f, a...))
	}
}

// Push: próbki (±1). Zwraca nowo zdekodowany tekst.
func (d *Decoder) Push(x []float32) string {
	if d.FixedHz > 0 {
		d.tone = d.FixedHz
	} else if d.autoTone(x) {
		d.hold = int(holdSec * float64(d.Rate)) // ton złapany: chwilę buforujemy, potem dekodujemy bufor od początku
	}
	d.keep(x)
	if d.hold > 0 {
		d.held += len(x)
		if d.held < d.hold {
			return ""
		}
		d.replay(d.held)
		d.hold, d.held = 0, 0
	} else {
		d.demod(x, d.frame)
	}
	if d.locked && !d.on && float64(d.run) > 3000/frameMs { // 3 s ciszy – następny sygnał łapiemy od nowa (z pre-rollem)
		d.locked, d.lockCh = false, d.chars
	}
	s := d.out.String()
	d.out.Reset()
	return s
}

// keep: pierścień pre-rollu (ostatnie preRollSec audio, bez bieżącego bloku w chwili replay).
func (d *Decoder) keep(x []float32) {
	if d.pre == nil {
		d.pre = make([]float32, int(preRollSec*float64(d.Rate)))
	}
	for _, v := range x {
		d.pre[d.prePos] = v
		d.prePos = (d.prePos + 1) % len(d.pre)
	}
	d.preN = min(d.preN+len(x), len(d.pre))
}

// replay: po złapaniu tonu – poziomy szumu/znaku z buforowanego audio, potem dekodowanie bufora od początku.
// held = próbki zebrane po złapaniu tonu (jeszcze nie dekodowane).
func (d *Decoder) replay(held int) {
	if d.preN == 0 {
		return
	}
	buf := make([]float32, 0, d.preN)
	for i := 0; i < d.preN; i++ {
		buf = append(buf, d.pre[(d.prePos-d.preN+i+len(d.pre))%len(d.pre)])
	}
	d.gapN, d.gapPos, d.wordTh = 0, 0, 0 // nowy sygnał – tempo przerw uczymy się od nowa
	var envs []float64
	d.phase, d.lpI, d.lpQ, d.l2I, d.l2Q, d.acc, d.accN = 0, 0, 0, 0, 0, 0, 0
	d.demod(buf, func(e float64) { envs = append(envs, e) })
	s := append([]float64(nil), envs...)
	sort.Float64s(s)
	if len(s) < 20 || s[len(s)*95/100] <= s[len(s)/5]*d.minRatio() {
		// w buforze brak wyraźnego znaku – dekodujemy tylko część zebraną po złapaniu tonu (bez dublowania)
		k := len(envs) - held*len(envs)/len(buf)
		for _, e := range envs[max(k, 0):] {
			d.frame(e)
		}
		return
	}
	fl, pk := s[len(s)/5], s[len(s)*95/100]
	d.floor, d.peak, d.envS, d.on, d.run, d.pend = fl, pk, fl, false, 0, 0
	d.symReset()
	d.letterReset()
	mk := d.marks
	for _, e := range envs {
		d.frame(e)
	}
	d.event("pre-roll %.1f s: ton %.0f Hz, SNR %.1f dB, %d elementów", float64(len(buf))/float64(d.Rate), d.tone, d.SNR(), d.marks-mk)
}

// demod: I/Q wokół tonu + obwiednia w ramkach frameMs.
func (d *Decoder) demod(x []float32, out func(float64)) {
	w := 2 * math.Pi * d.tone / float64(d.Rate)
	// filtr I/Q: dwa stopnie dolnoprzepustowe ~ 50 Hz (wąskie pasmo wokół tonu)
	a := 1 - math.Exp(-2*math.Pi*50/float64(d.Rate))
	for _, v := range x {
		d.phase += w
		if d.phase > 2*math.Pi {
			d.phase -= 2 * math.Pi
		}
		i, q := float64(v)*math.Cos(d.phase), float64(v)*math.Sin(d.phase)
		d.lpI += a * (i - d.lpI)
		d.lpQ += a * (q - d.lpQ)
		d.l2I += a * (d.lpI - d.l2I)
		d.l2Q += a * (d.lpQ - d.l2Q)
		d.acc += d.l2I*d.l2I + d.l2Q*d.l2Q
		d.accN++
		if d.accN >= d.frameN {
			out(math.Sqrt(d.acc / float64(d.accN)))
			d.acc, d.accN = 0, 0
		}
	}
}

// autoTone: zwraca true, gdy ton został właśnie złapany (pierwszy raz albo po ciszy) i warto zdekodować pre-roll.
func (d *Decoder) autoTone(x []float32) bool {
	// co ~0,5 s: widmo 2048 próbek, szczyt 300–1200 Hz uśredniany wykładniczo
	if d.hist == nil {
		d.hist = make([]float64, 4096)
	}
	for _, v := range x {
		d.hist[d.histPos%len(d.hist)] = float64(v)
		d.histPos++
	}
	d.tick += len(x)
	period := d.Rate / 2
	if d.marks < 8 || !d.locked || d.fast > 0 {
		period = d.Rate / 8 // na starcie, po ciszy i po zmianie tonu szybciej łapiemy ton
	}
	if d.tick < period || d.histPos < len(d.hist)/2 {
		return false
	}
	if d.fast > 0 {
		d.fast--
	}
	d.tick = 0
	n := len(d.hist)
	if d.histPos < n {
		n = d.histPos
	}
	best, bestP := d.tone, 0.0
	var ps []float64
	lo, hi, ratio := 300.0, 1200.0, 20.0
	if d.Weak {
		lo, hi, ratio = 250, 1400, 12
	}
	for f := lo; f <= hi; f += 5 {
		// Goertzel
		k := 2 * math.Cos(2*math.Pi*f/float64(d.Rate))
		var s1, s2 float64
		for i := 0; i < n; i++ {
			v := d.hist[(d.histPos-n+i+len(d.hist))%len(d.hist)] * (0.5 - 0.5*math.Cos(2*math.Pi*float64(i)/float64(n)))
			s0 := v + k*s1 - s2
			s2, s1 = s1, s0
		}
		p := s1*s1 + s2*s2 - k*s1*s2
		ps = append(ps, p)
		if p > bestP {
			best, bestP = f, p
		}
	}
	// aktualizuj tylko przy wyraźnym tonie (w przerwach szum przesuwałby filtr)
	sorted := append([]float64(nil), ps...)
	sort.Float64s(sorted)
	if med := sorted[len(sorted)/2]; bestP < ratio*med {
		return false
	}
	if !d.locked {
		d.locked = true
		d.tone = best
		d.candN = 0
		d.event("ton złapany %.0f Hz (słabe: %v)", best, d.Weak)
		return d.chars == d.lockCh // od utraty tonu nie wypisano znaku – pre-roll nie zdubluje tekstu
	}
	if math.Abs(best-d.tone) > 40 {
		// 2.2.0: zmiana QRG – ten sam nowy ton w dwóch kolejnych analizach = od razu przeskok (wcześniej ~0,3 na 0,5 s)
		if math.Abs(best-d.cand) <= 15 {
			d.candN++
		} else {
			d.cand, d.candN = best, 1
		}
		if d.candN >= 2 {
			d.event("zmiana tonu %.0f → %.0f Hz", d.tone, best)
			d.tone, d.candN, d.fast = best, 0, 6
		}
		return false
	}
	d.candN = 0
	d.tone = 0.8*d.tone + 0.2*best
	return false
}

func (d *Decoder) frame(env float64) {
	d.tempoFrame(env)
	// wygładzenie obwiedni dopasowane do prędkości (~1/5 kropki)
	d.envS += (env - d.envS) / (1 + d.ditF/5)
	env = d.envS
	// śledzenie poziomów
	if env > d.peak {
		d.peak += 0.04 * (env - d.peak) // średni poziom znaku, nie szpilki szumu
	} else {
		d.peak *= 0.998
	}
	if env < d.floor || (!d.on && env < d.floor+0.32*(d.peak-d.floor)) {
		d.floor += 0.02 * (env - d.floor)
	}
	if d.peak < d.floor*1.5 {
		d.peak = d.floor * 1.5
	}
	thOn := d.floor + 0.45*(d.peak-d.floor)
	thOff := d.floor + 0.32*(d.peak-d.floor)
	state := d.on
	if d.on && env < thOff {
		state = false
	} else if !d.on && env > thOn && d.peak > d.floor*d.minRatio() {
		state = true
	}
	if state == d.on {
		d.pend = 0
		d.run++
		if !d.on {
			d.checkGap(false)
		}
		return
	}
	// zmiana stanu dopiero, gdy trwa kilka ramek (krótkie szpilki szumu nie psują kropek/kresek)
	d.pend++
	deb := int(0.3 * d.ditF)
	if deb < 2 {
		deb = 2
	}
	if d.pend < deb {
		d.run++
		if !d.on {
			d.checkGap(false)
		}
		return
	}
	prev := d.run - (d.pend - 1)
	if d.on {
		d.mark(float64(prev))
	} else {
		d.run = prev
		d.checkGap(true)
	}
	d.on = state
	d.run = d.pend
	d.pend = 0
}

// minRatio: minimalny stosunek znak/szum do kluczowania (tryb słabych sygnałów: ~4 dB zamiast ~8 dB).
func (d *Decoder) minRatio() float64 {
	if d.Weak {
		return 2.2
	}
	return 2.5
}

func (d *Decoder) symReset() { d.sym.Reset(); d.symG = d.symG[:0] }

func (d *Decoder) mark(n float64) {
	if n < 0.3*d.ditF { // trzask
		return
	}
	d.marks++
	th := math.Sqrt(d.ditF * d.dahF) // granica między skupiskami kropek i kresek
	if n < th {
		d.sym.WriteByte('.')
		d.ditF = 0.8*d.ditF + 0.2*n
		d.dahF = 0.8*d.dahF + 0.2*(3*d.ditF) // same kropki => kreska też się skraca (szybsze tempo)
	} else {
		d.sym.WriteByte('-')
		d.dahF = 0.8*d.dahF + 0.2*n
	}
	// stosunek kreska/kropka w granicach 2–4,5
	if d.dahF < 2*d.ditF {
		d.dahF = 2 * d.ditF
	}
	if d.dahF > 4.5*d.ditF {
		d.ditF = d.dahF / 4.5
	}
	if d.ditF < 20/frameMs/2 { // 60 WPM
		d.ditF = 20 / frameMs / 2
	}
	if d.ditF > 240/frameMs { // 5 WPM
		d.ditF = 240 / frameMs
	}
	if d.dahF < 2*d.ditF {
		d.dahF = 2 * d.ditF
	}
	d.spaceSent = false
}

// checkGap: przy przerwie – koniec znaku (letterGap, zwykle 2,2 kropki) lub słowa (>wordTh, zwykle 5,5 kropki; gaps.go).
func (d *Decoder) checkGap(ended bool) {
	n := float64(d.run)
	if ended && d.marks > 0 {
		d.letterSeen(n)
		if d.sym.Len() > 0 && n <= d.letterGap() {
			d.symG = append(d.symG, n)
		}
	}
	if ended && d.marks > 0 && n > d.letterGap() {
		d.gapSeen(n / d.ditF)
		d.wordTh = d.wordGap()
		if w := d.wordShort(); w > 0 && w < d.wordTh && d.wordTh == 5.5 {
			d.wordTh = w
		}
	}
	if d.wordTh == 0 {
		d.wordTh = 5.5
	}
	if d.sym.Len() > 0 && n > d.letterGap() {
		d.chars++
		d.out.WriteString(decodeSym(d.sym.String(), d.symG))
		d.symReset()
	}
	if !d.spaceSent && d.sym.Len() == 0 && n > d.wordTh*d.ditF && d.marks > 0 {
		d.out.WriteByte(' ')
		d.spaceSent = true
	}
}
