// SPDX-License-Identifier: GPL-3.0-only
// Package psk: BPSK31 / BPSK63 (kod Varicode G3PLX) – modulator i demodulator z AFC.
// Próbkowanie jak reszta programu (16 kHz). Bez zależności zewnętrznych.
package psk

import (
	"math"
	"strings"
)

// varicode[c] – słowa kodowe ASCII 0–127 (bez separatora "00").
var varicode = [128]string{
	"1010101011", "1011011011", "1011101101", "1101110111", "1011101011", "1101011111", "1011101111", "1011111101",
	"1011111111", "11101111", "11101", "1101101111", "1011011101", "11111", "1101110101", "1110101011",
	"1011110111", "1011110101", "1110101101", "1110101111", "1101011011", "1101101011", "1101101101", "1101010111",
	"1101111011", "1101111101", "1110110111", "1101010101", "1101011101", "1110111011", "1011111011", "1101111111",
	"1", "111111111", "101011111", "111110101", "111011011", "1011010101", "1010111011", "101111111",
	"11111011", "11110111", "101101111", "111011111", "1110101", "110101", "1010111", "110101111",
	"10110111", "10111101", "11101101", "11111111", "101110111", "101011011", "101101011", "110101101",
	"110101011", "110110111", "11110101", "110111101", "111101101", "1010101", "111010111", "1010101111",
	"1010111101", "1111101", "11101011", "10101101", "10110101", "1110111", "11011011", "11111101",
	"101010101", "1111111", "111111101", "101111101", "11010111", "10111011", "11011101", "10101011",
	"11010101", "111011101", "10101111", "1101111", "1101101", "101010111", "110110101", "101011101",
	"101110101", "101111011", "1010101101", "111110111", "111101111", "111111011", "1010111111", "101101101",
	"1011011111", "1011", "1011111", "101111", "101101", "11", "111101", "1011011",
	"101011", "1101", "111101011", "10111111", "11011", "111011", "1111", "111",
	"111111", "110111111", "10101", "10111", "101", "110111", "1111011", "1101011",
	"11011111", "1011101", "111010101", "1010110111", "110111011", "1010110101", "1011010111", "1110110101",
}

var decodeTab = func() map[string]byte {
	m := make(map[string]byte, 128)
	for i, v := range varicode {
		m[v] = byte(i)
	}
	return m
}()

// Bits: tekst -> ciąg bitów (1 = bez zmiany fazy, 0 = odwrócenie), z separatorem "00".
func Bits(text string) []byte {
	var b []byte
	for _, r := range text {
		if r > 127 {
			r = '?'
		}
		for _, c := range varicode[r] {
			b = append(b, byte(c-'0'))
		}
		b = append(b, 0, 0)
	}
	return b
}

// Modulate: sygnał BPSK (amplituda ≤ 1) na częstotliwości fc. Preambuła 32 odwrócenia, na końcu 32 symbole nośnej i wyciszenie.
func Modulate(text string, fc, fs, baud float64) []float32 {
	bits := make([]byte, 0, 64+len(text)*12)
	for i := 0; i < 32; i++ {
		bits = append(bits, 0)
	}
	bits = append(bits, Bits(text)...)
	for i := 0; i < 32; i++ {
		bits = append(bits, 1)
	}
	n := int(math.Round(fs / baud))
	out := make([]float32, 0, n*(len(bits)+1))
	ph := 0.0
	w := 2 * math.Pi * fc / fs
	sign := 1.0
	for _, bit := range bits {
		rev := bit == 0
		for k := 0; k < n; k++ {
			a := sign
			if rev { // kształtowanie cos: +1 -> -1 w ciągu symbolu
				a = sign * math.Cos(math.Pi*float64(k)/float64(n))
			}
			out = append(out, float32(a*math.Sin(ph)))
			ph += w
		}
		if rev {
			sign = -sign
		}
	}
	for k := 0; k < n; k++ { // wyciszenie
		a := sign * math.Cos(0.5*math.Pi*float64(k)/float64(n))
		out = append(out, float32(a*math.Sin(ph)))
		ph += w
	}
	if ph > 0 {
		_ = ph
	}
	return out
}

// Decoder: demodulator BPSK z AFC i synchronizacją symboli.
type Decoder struct {
	fs, baud float64
	n        int
	freq     float64 // śledzona częstotliwość (Hz)
	center   float64 // częstotliwość kliknięta przez operatora (AFC ±30 Hz)
	ph       float64
	bufI     []float64
	bufQ     []float64
	sumI     float64
	sumQ     float64
	pos      int
	cnt      int64
	bins     [16]float64
	prevI    float64
	prevQ    float64
	bits     strings.Builder
	zeros    int
	lastSym  int64
	sig      float64 // średnia amplituda (blokada przy ciszy)
	noise    float64
	AFC      bool
	zzI, zzQ float64 // z² poprzedniego podpróbkowania (AFC niezależne od modulacji)
	accI     float64
	accQ     float64
	// 2.0.4: blokada szumu – SNR z porównania z kanałami bocznymi (±4·baud) i spójność BPSK
	loPh, hiPh   float64
	loI, loQ     []float64
	hiI, hiQ     []float64
	loSI, loSQ   float64
	hiSI, hiSQ   float64
	pS, pLo, pHi float64 // średnia moc w chwilach próbkowania: kanał, kanał dolny, górny
	qual         float64 // spójność BPSK: średnia cos(2Δφ) (1 = czysty BPSK/nośna, ~0 = szum)
	Squelch      float64 // próg SNR w dB (0 = tylko blokada spójności)
	lastCR       bool
	pzI, pzQ     float64
	pF           float64
	rev          float64 // udział odwróceń fazy (nośna bez modulacji ≈ 0, tekst PSK ≈ 0,3–0,6)
	MinQual      float64
	// 2.0.5: IMD jak w fldigi/DM780 – moc idle ±baud/2 (±15,625 Hz w BPSK31) względem produktów 3. rzędu ±3·baud/2
	imdI, imdQ                [][]float64
	imdSI, imdSQ, imdPh, imdP [4]float64
	idleN                     int
	imdVal                    float64
	imdOK                     bool
}

const sideOff = 4.0 // kanały szumu: ±4·baud od sygnału (125 Hz dla BPSK31)

// odstrojenia w jednostkach baud: tony idle ±1/2, produkty 3. rzędu ±3/2
var imdOff = [4]float64{-1.5, -0.5, 0.5, 1.5}

const (
	imdMinSNR   = 10.0 // poniżej tego pomiar IMD byłby zdominowany przez szum
	imdMinSym   = 16   // symbole idle przed przyjęciem pomiaru
	imdRevMin   = 0.75 // ciągłe odwrócenia fazy (idle), nie tekst i nie sama nośna
	imdNoiseMul = 3.0  // produkty 3. rzędu muszą być wyraźnie nad szumem – inaczej „brak”, nie zmyślona wartość
)

func NewDecoder(fs, baud, freq float64) *Decoder {
	n := int(math.Round(fs / baud))
	d := &Decoder{fs: fs, baud: baud, n: n, freq: freq, center: freq, bufI: make([]float64, n), bufQ: make([]float64, n), AFC: true,
		loI: make([]float64, n), loQ: make([]float64, n), hiI: make([]float64, n), hiQ: make([]float64, n), MinQual: 0.15,
		imdI: make([][]float64, 4), imdQ: make([][]float64, 4)}
	for k := 0; k < 4; k++ {
		d.imdI[k] = make([]float64, n)
		d.imdQ[k] = make([]float64, n)
	}
	return d
}

func (d *Decoder) SetFreq(f float64) {
	d.freq, d.center = f, f
	d.imdOK, d.imdVal, d.idleN = false, 0, 0
}
func (d *Decoder) Freq() float64 { return d.freq }

// Level: stosunek amplitud sygnał/szum w paśmie symbolu (do wskaźnika i squelcha), 0 = sam szum.
// Szum mierzony w dwóch kanałach bocznych (±4·baud), bierzemy mniejszy (obok może być inna stacja).
func (d *Decoder) Level() float64 {
	n := math.Min(d.pLo, d.pHi)
	if n <= 0 || d.pS <= n {
		return 0
	}
	return math.Sqrt((d.pS - n) / n)
}

// SNR: stosunek sygnał/szum w dB (pasmo symbolu); 0 przy samym szumie.
func (d *Decoder) SNR() float64 {
	l := d.Level()
	if l <= 1e-3 {
		return 0
	}
	return 20 * math.Log10(l)
}

// Quality: spójność BPSK 0..1 (szum ≈ 0).
func (d *Decoder) Quality() float64 { return d.qual }

// Idle: stacja na znaczniku nadaje idle (ciągłe odwrócenia), sygnał dostatecznie silny do pomiaru IMD.
func (d *Decoder) Idle() bool {
	return d.rev >= imdRevMin && d.qual >= d.MinQual && d.SNR() >= imdMinSNR
}

// IMD: ostatni wiarygodny wynik w dB (ujemny, jak w fldigi/DM780). ok=false = brak (nie idle albo SNR za niski).
func (d *Decoder) IMD() (float64, bool) { return d.imdVal, d.imdOK }

func (d *Decoder) updateIMD() {
	if !d.Idle() {
		d.idleN = 0
		return
	}
	if d.idleN == 0 {
		for k := 0; k < 4; k++ {
			d.imdP[k] = d.imdSI[k]*d.imdSI[k] + d.imdSQ[k]*d.imdSQ[k]
		}
	}
	d.idleN++
	const a = 0.12
	for k := 0; k < 4; k++ {
		pk := d.imdSI[k]*d.imdSI[k] + d.imdSQ[k]*d.imdSQ[k]
		d.imdP[k] = d.imdP[k]*(1-a) + a*pk
	}
	if d.idleN < imdMinSym {
		return
	}
	pSig := d.imdP[1] + d.imdP[2] // ±baud/2
	pImd := d.imdP[0] + d.imdP[3] // ±3·baud/2
	pN := math.Min(d.pLo, d.pHi)
	if pSig <= 0 || pSig < 3*pN || pImd < imdNoiseMul*pN {
		return
	}
	d.imdVal = 10 * math.Log10(pImd/pSig)
	d.imdOK = true
}

// Open: czy blokada szumu przepuszcza tekst (spójny BPSK i SNR ≥ próg).
func (d *Decoder) Open() bool {
	if d.qual < d.MinQual || d.rev < 0.12 { // szum albo sama nośna (brak odwróceń fazy) / IMD
		return false
	}
	n := math.Min(d.pLo, d.pHi)
	if n > 0 && d.pF < 1.5*n { // chwilowo brak sygnału ponad szum
		return false
	}
	return d.Squelch <= 0 || d.SNR() >= d.Squelch
}

// printable: tylko drukowalne ASCII i nowa linia (CR/LF → jedna nowa linia); reszta (kody sterujące) odpada.
func (d *Decoder) printable(c byte, out *strings.Builder) {
	switch {
	case c == 13:
		out.WriteByte('\n')
		d.lastCR = true
		return
	case c == 10:
		if !d.lastCR {
			out.WriteByte('\n')
		}
	case c >= 32 && c < 127:
		out.WriteByte(c)
	}
	d.lastCR = false
}

// Push: próbki audio -> zdekodowany tekst.
func (d *Decoder) Push(x []float32) string {
	var out strings.Builder
	for _, v := range x {
		w := 2 * math.Pi * d.freq / d.fs
		d.ph += w
		if d.ph > 2*math.Pi {
			d.ph -= 2 * math.Pi
		}
		i := float64(v) * math.Cos(d.ph)
		q := -float64(v) * math.Sin(d.ph)
		// kanały boczne (szum)
		dw := 2 * math.Pi * sideOff * d.baud / d.fs
		d.loPh += w - dw
		d.hiPh += w + dw
		if d.loPh > 2*math.Pi {
			d.loPh -= 2 * math.Pi
		}
		if d.hiPh > 2*math.Pi {
			d.hiPh -= 2 * math.Pi
		}
		li, lq := float64(v)*math.Cos(d.loPh), -float64(v)*math.Sin(d.loPh)
		hi, hq := float64(v)*math.Cos(d.hiPh), -float64(v)*math.Sin(d.hiPh)
		d.loSI += li - d.loI[d.pos]
		d.loSQ += lq - d.loQ[d.pos]
		d.hiSI += hi - d.hiI[d.pos]
		d.hiSQ += hq - d.hiQ[d.pos]
		d.loI[d.pos], d.loQ[d.pos], d.hiI[d.pos], d.hiQ[d.pos] = li, lq, hi, hq
		// 2.0.5: filtry 1-symbolowe na ±baud/2 i ±3·baud/2 (ortogonalne przy oknie 1/baud)
		for k := 0; k < 4; k++ {
			d.imdPh[k] += 2 * math.Pi * (d.freq + imdOff[k]*d.baud) / d.fs
			if d.imdPh[k] > 2*math.Pi {
				d.imdPh[k] -= 2 * math.Pi
			}
			ii := float64(v) * math.Cos(d.imdPh[k])
			qq := -float64(v) * math.Sin(d.imdPh[k])
			d.imdSI[k] += ii - d.imdI[k][d.pos]
			d.imdSQ[k] += qq - d.imdQ[k][d.pos]
			d.imdI[k][d.pos], d.imdQ[k][d.pos] = ii, qq
		}
		// filtr dopasowany: suma bieżąca z jednego symbolu
		d.sumI += i - d.bufI[d.pos]
		d.sumQ += q - d.bufQ[d.pos]
		d.bufI[d.pos], d.bufQ[d.pos] = i, q
		d.pos = (d.pos + 1) % d.n
		d.cnt++
		mag := math.Hypot(d.sumI, d.sumQ)
		if d.cnt%int64(d.n/8) == 0 { // AFC: obrót z² co 1/8 symbolu (zakres ok. ±60 Hz dla BPSK31)
			zi, zq := d.sumI*d.sumI-d.sumQ*d.sumQ, 2*d.sumI*d.sumQ
			d.accI += zi*d.zzI + zq*d.zzQ
			d.accQ += zq*d.zzI - zi*d.zzQ
			d.zzI, d.zzQ = zi, zq
		}
		b := int(d.cnt%int64(d.n)) * 16 / d.n
		d.bins[b] = d.bins[b]*0.995 + mag*0.005
		// najlepsza faza próbkowania = maksimum obwiedni
		best := 0
		for k := 1; k < 16; k++ {
			if d.bins[k] > d.bins[best] {
				best = k
			}
		}
		if b != best || d.cnt-d.lastSym < int64(d.n)*3/4 {
			continue
		}
		d.lastSym = d.cnt
		I, Q := d.sumI, d.sumQ
		dot := I*d.prevI + Q*d.prevQ
		crs := Q*d.prevI - I*d.prevQ
		// spójność BPSK niezależna od odstrojenia: kąt 2Δφ ma być stały (0/π + stały obrót od błędu częstotliwości)
		if m2 := dot*dot + crs*crs; m2 > 0 {
			zi, zq := (dot*dot-crs*crs)/m2, 2*dot*crs/m2 // e^{j2Δφ}
			c := zi*d.pzI + zq*d.pzQ                     // cos(2Δφ_k − 2Δφ_{k−1})
			d.pzI, d.pzQ = zi, zq
			d.qual = d.qual*0.9 + 0.1*c
		}
		const a = 0.06
		d.pS = d.pS*(1-a) + a*(I*I+Q*Q)
		d.pF = d.pF*0.9 + 0.1*(I*I+Q*Q) // szybka moc – blokada zamyka się zaraz po końcu emisji
		d.pLo = d.pLo*(1-a) + a*(d.loSI*d.loSI+d.loSQ*d.loSQ)
		d.pHi = d.pHi*(1-a) + a*(d.hiSI*d.hiSI+d.hiSQ*d.hiSQ)
		d.sig = d.sig*0.9 + mag*0.1
		// poziom szumu: wolno rosnące minimum amplitudy w chwilach próbkowania
		if d.noise == 0 || mag < d.noise {
			d.noise = d.noise*0.8 + mag*0.2
		} else {
			d.noise *= 1.0005
		}
		if d.AFC && (d.accI != 0 || d.accQ != 0) && d.sig > 3*d.noise && d.rev > 0.15 && d.rev < 0.7 { // AFC przy tekście; na idle (dwa tony ±baud/2) pętla wędrowała na jeden ton i psuła IMD
			e := math.Atan2(d.accQ, d.accI) / (2 * 2 * math.Pi * float64(d.n/8) / d.fs) // Hz
			d.freq += e * 0.15
			d.freq = math.Max(d.center-30, math.Min(d.center+30, d.freq))
		}
		d.accI, d.accQ = 0, 0
		d.prevI, d.prevQ = I, Q
		bit := dot > 0
		if bit {
			d.rev *= 0.95
		} else {
			d.rev = d.rev*0.95 + 0.05
		}
		if n := math.Min(d.pLo, d.pHi); (n > 0 && d.pF < 1.5*n) || d.rev < 0.12 { // koniec emisji / sama nośna: spójność od nowa – szum po sygnale nie przejdzie
			d.qual = math.Min(d.qual, 0)
		}
		d.updateIMD()
		if d.sig < 1e-4 {
			continue
		}
		if bit {
			d.bits.WriteByte('1')
			d.zeros = 0
		} else {
			d.zeros++
			if d.zeros >= 2 {
				code := strings.TrimRight(d.bits.String(), "0")
				d.bits.Reset()
				if c, ok := decodeTab[code]; ok && code != "" && d.Open() { // nieznane kody i tekst spod blokady odpadają
					d.printable(c, &out)
				}
				continue
			}
			d.bits.WriteByte('0')
		}
		if d.bits.Len() > 16 {
			d.bits.Reset()
		}
	}
	return out.String()
}
