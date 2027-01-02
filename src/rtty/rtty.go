// SPDX-License-Identifier: GPL-3.0-only
// Package rtty: RTTY 45,45 Bd, shift 170 Hz (standard krótkofalarski) – kod Baudot/ITA2 (LTRS/FIGS, USOS),
// modulator AFSK z ciągłą fazą i demodulator (dwa filtry kwadraturowe Mark/Space + UART 1 start / 5 danych / 1,5 stop).
// Kod własny (bez zewnętrznych bibliotek i licencji).
package rtty

import (
	"math"
	"strings"
)

const (
	Baud  = 45.45 // szybkość standardowa (bit 22 ms)
	Shift = 170.0 // odstęp Mark–Space (Hz)
	ltrs  = 31    // przełączenie na litery
	figs  = 27    // przełączenie na cyfry/znaki
)

// Tablice ITA2 (indeks = 5-bitowy kod, bit 0 nadawany pierwszy). 0 = brak znaku (NUL, WRU, przełączniki).
var letters = [32]byte{0, 'E', '\n', 'A', ' ', 'S', 'I', 'U', '\r', 'D', 'R', 'J', 'N', 'F', 'C', 'K',
	'T', 'Z', 'L', 'W', 'H', 'Y', 'P', 'Q', 'O', 'B', 'G', 0, 'M', 'X', 'V', 0}
var figures = [32]byte{0, '3', '\n', '-', ' ', '\'', '8', '7', '\r', 0, '4', 0, ',', '!', ':', '(',
	'5', '+', ')', '2', '#', '6', '0', '1', '9', '?', '&', 0, '.', '/', '=', 0}

// Encode: tekst → kody Baudot (z przełącznikami LTRS/FIGS). Na początku zawsze LTRS. usos = odbiorca po spacji
// wraca na litery, więc przed cyfrą po spacji nadajemy ponownie FIGS. Nowa linia = CR LF. Znaki spoza ITA2 są pomijane.
func Encode(text string, usos bool) []byte {
	out := []byte{ltrs}
	fig := false
	for _, r := range strings.ToUpper(text) {
		if r == '\n' {
			out = append(out, 8, 2)
			continue
		}
		if r > 127 {
			continue
		}
		c := byte(r)
		if c == ' ' {
			out = append(out, 4)
			if usos {
				fig = false
			}
			continue
		}
		if i := idx(&letters, c); i >= 0 {
			if fig {
				out, fig = append(out, ltrs), false
			}
			out = append(out, byte(i))
		} else if i := idx(&figures, c); i >= 0 {
			if !fig {
				out, fig = append(out, figs), true
			}
			out = append(out, byte(i))
		}
	}
	return out
}

func idx(t *[32]byte, c byte) int {
	for i, v := range t {
		if v == c && c != 0 {
			return i
		}
	}
	return -1
}

// Modulate: AFSK z ciągłą fazą. lowHz = niższy ton; Mark = wyższy ton (polaryzacja jak na RF: Mark wyżej o 170 Hz –
// tak w DATA-U/USB), reverse zamienia tony. Na początku 0,25 s Marka i 3 × LTRS („diddle”), na końcu 2 × LTRS;
// łagodne narastanie i opadanie obwiedni 5 ms (bez trzasków).
func Modulate(text string, lowHz float64, fs int, usos, reverse bool) []float32 {
	codes := append(append([]byte{ltrs, ltrs}, Encode(text, usos)...), ltrs, ltrs)
	spb := float64(fs) / Baud
	mark, space := lowHz+Shift, lowHz
	if reverse {
		mark, space = space, mark
	}
	var bits []bool    // true = Mark
	var lens []float64 // długość w bitach
	add := func(b bool, l float64) { bits, lens = append(bits, b), append(lens, l) }
	add(true, 0.25*Baud)
	for _, c := range codes {
		add(false, 1)
		for i := 0; i < 5; i++ {
			add(c>>i&1 == 1, 1)
		}
		add(true, 1.5)
	}
	var out []float32
	ph, t, end := 0.0, 0.0, 0.0
	for i, b := range bits {
		end += lens[i] * spb
		f := space
		if b {
			f = mark
		}
		w := 2 * math.Pi * f / float64(fs)
		for ; t < end; t++ {
			out = append(out, float32(math.Sin(ph)))
			ph += w
			if ph > 2*math.Pi {
				ph -= 2 * math.Pi
			}
		}
	}
	ramp := fs / 200
	for i := 0; i < ramp && i < len(out)/2; i++ {
		g := float32(0.5 - 0.5*math.Cos(math.Pi*float64(i)/float64(ramp)))
		out[i] *= g
		out[len(out)-1-i] *= g
	}
	return out
}

// Decoder: demodulator RTTY. Filtry: suma bieżąca iloczynów z nośnymi Mark/Space na oknie 3/170 s
// (zera charakterystyki wypadają dokładnie na drugim tonie – pełne tłumienie sąsiedniego kanału).
type Decoder struct {
	fs       float64
	lowHz    float64
	shift    float64 // odstęp tonów (Hz)
	Reverse  bool
	USOS     bool
	Squelch  float64 // próg jakości 0–1 (udział energii tonów w całym sygnale); 0 = wyłączony
	n, pos   int
	ring     [][5]float64 // ostatnie n iloczynów: Mark I/Q, Space I/Q, energia
	sum      [5]float64   // sumy bieżące tych samych wielkości
	ph, w    [2]float64   // faza i krok nośnych Mark (0) i Space (1)
	spb      float64      // próbek na bit
	state    int          // 0 = czekam na start, 1 = w znaku
	t        float64
	code     byte
	bit      int
	last     float64
	fig      bool
	q        float64
	mpk, spk float64 // ATC: obwiednie tonów Mark i Space (zanik selektywny)
}

// NewDecoder: krótkofalarskie RTTY; fs = częstotliwość próbkowania, lowHz = niższy ton (np. 2125 Hz).
func NewDecoder(fs int, lowHz float64) *Decoder { return NewDecoderAs(fs, lowHz, Baud, Shift) }

// NewDecoderAs: inna szybkość i odstęp tonów (dalekopis pogodowy DWD: 50 Bd, 450 Hz). Okno filtra = pełne okresy
// różnicy tonów, ok. 0,8 bitu (dla 45,45 Bd / 170 Hz wychodzą 3 okresy).
func NewDecoderAs(fs int, lowHz, baud, shift float64) *Decoder {
	d := &Decoder{fs: float64(fs), spb: float64(fs) / baud, shift: shift, USOS: true}
	d.n = int(math.Round(math.Max(1, math.Round(0.8*shift/baud)) * float64(fs) / shift))
	d.ring = make([][5]float64, d.n)
	d.SetFreq(lowHz)
	return d
}

// SetFreq: zmiana niższego tonu (klik na wodospadzie).
func (d *Decoder) SetFreq(lowHz float64) {
	d.lowHz = lowHz
	d.w[0] = 2 * math.Pi * (lowHz + d.shift) / d.fs
	d.w[1] = 2 * math.Pi * lowHz / d.fs
}

// Freq: niższy ton (Hz).
func (d *Decoder) Freq() float64 { return d.lowHz }

// Level: jakość sygnału 0–1 (czysty ton RTTY ≈ 1, szum pasma 3 kHz ≈ 0,04).
func (d *Decoder) Level() float64 { return d.q }

// Push: próbki audio → zdekodowany tekst (tylko drukowalne znaki i \n).
func (d *Decoder) Push(x []float32) string {
	var out strings.Builder
	for _, v := range x {
		s := float64(v)
		nv := [5]float64{s * math.Cos(d.ph[0]), s * math.Sin(d.ph[0]), s * math.Cos(d.ph[1]), s * math.Sin(d.ph[1]), s * s}
		for k := range d.ph {
			d.ph[k] = math.Mod(d.ph[k]+d.w[k], 2*math.Pi)
		}
		for k := range nv {
			d.sum[k] += nv[k] - d.ring[d.pos][k]
		}
		d.ring[d.pos] = nv
		d.pos = (d.pos + 1) % d.n
		pm := d.sum[0]*d.sum[0] + d.sum[1]*d.sum[1]
		ps := d.sum[2]*d.sum[2] + d.sum[3]*d.sum[3]
		d.q = 0
		if d.sum[4] > 1e-9 {
			d.q = math.Min(1, 2*(pm+ps)/(float64(d.n)*d.sum[4]))
		}
		am, as := math.Sqrt(pm), math.Sqrt(ps)
		atk, dec := 80/d.fs, 4/d.fs // ATC: narastanie ~12 ms, opadanie ~0,25 s (niezależnie od próbkowania)
		if am > d.mpk {
			d.mpk += atk * (am - d.mpk)
		} else {
			d.mpk -= dec * d.mpk
		}
		if as > d.spk {
			d.spk += atk * (as - d.spk)
		} else {
			d.spk -= dec * d.spk
		}
		mk := am - as - 0.5*(d.mpk-d.spk) // > 0 = Mark; ATC: próg w połowie między obwiedniami tonów
		if d.Reverse {
			mk = -mk
		}
		if ch := d.step(mk); ch != 0 && (d.Squelch <= 0 || d.q >= d.Squelch) {
			out.WriteByte(ch)
		}
		d.last = mk
	}
	return out.String()
}

// step: automat UART na jednej próbce; zwraca znak (0 = brak).
func (d *Decoder) step(mk float64) byte {
	switch d.state {
	case 0:
		if d.last >= 0 && mk < 0 { // zbocze Mark → Space = początek bitu startu
			d.state, d.t, d.bit, d.code = 1, 0, -1, 0
		}
		return 0
	}
	d.t++
	at := (float64(d.bit+1) + 0.5) * d.spb // środek kolejnego bitu (start = bit -1)
	if d.t < at {
		return 0
	}
	switch {
	case d.bit == -1:
		if mk >= 0 { // to nie był start (zakłócenie)
			d.state = 0
			return 0
		}
	case d.bit < 5:
		if mk >= 0 {
			d.code |= 1 << d.bit
		}
	default: // bit stopu
		d.state = 0
		if mk < 0 {
			return 0 // błąd ramki
		}
		return d.char(d.code)
	}
	d.bit++
	return 0
}

func (d *Decoder) char(c byte) byte {
	switch c {
	case ltrs:
		d.fig = false
		return 0
	case figs:
		d.fig = true
		return 0
	case 4:
		if d.USOS {
			d.fig = false
		}
		return ' '
	case 8: // CR – nową linię daje LF
		return 0
	}
	if d.fig {
		return figures[c]
	}
	return letters[c]
}
