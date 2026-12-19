// Odejmowanie zdekodowanego sygnału FT8 z nagrania (3.2, druga runda dekodowania – jak w WSJT-X):
// 1) dokładny czas i częstotliwość: korelacja z wzorcem GFSK w paśmie podstawowym (200 Hz), interpolacja szczytu,
// 2) zespolona amplituda c(t) = 2·LPF(x·z*) śledzi zanik i dryf fazy, 3) x -= Re(c·z).
package ft8

import (
	"math"
	"math/cmplx"
)

// gfskPhase: faza modulacji (bez nośnej) próbka po próbce, jak w Synth (BT=2, h=1).
func gfskPhase(tones []byte, rate int) []float64 {
	const symT, bt = 0.16, 2.0
	nsps := int(0.5 + float64(rate)*symT)
	nsym := len(tones)
	nwave := nsym * nsps
	pulse := make([]float64, 3*nsps)
	k := math.Pi * math.Sqrt(2/math.Log(2)) * bt
	for i := range pulse {
		t := float64(i)/float64(nsps) - 1.5
		pulse[i] = (math.Erf(k*(t+0.5)) - math.Erf(k*(t-0.5))) / 2
	}
	peak := 2 * math.Pi / float64(nsps)
	dphi := make([]float64, nwave+2*nsps)
	for i := 0; i < nsym; i++ {
		for j := 0; j < 3*nsps; j++ {
			dphi[j+i*nsps] += peak * float64(tones[i]) * pulse[j]
		}
	}
	for j := 0; j < 2*nsps; j++ {
		dphi[j] += peak * pulse[j+nsps] * float64(tones[0])
		dphi[j+nsym*nsps] += peak * pulse[j] * float64(tones[nsym-1])
	}
	ph := make([]float64, nwave)
	p := 0.0
	for i := range ph {
		ph[i] = p
		p += dphi[i+nsps]
	}
	return ph
}

const decim = 60 // 12 kHz → 200 Hz

// refine: najlepsze przesunięcie czasu (s) i częstotliwości (Hz) wokół (f0, t0) – szukanie ±80 ms, ±2,5 Hz.
func refine(x []float32, ph []float64, f0, t0 float64) (float64, float64) {
	const fsb = SampleRate / decim
	// x w paśmie podstawowym (nośna f0), dwukrotne uśrednianie po 60 próbek, co 60 próbek
	s0 := int(t0*SampleRate) - int(0.12*SampleRate)
	nb := (len(ph) + int(0.24*SampleRate)) / decim
	y := make([]complex128, nb)
	w := 2 * math.Pi * f0 / SampleRate
	rot, step := cmplx.Rect(1, -w*float64(s0-decim+1)), cmplx.Rect(1, -w)
	mix := make([]complex128, nb*decim+2*decim) // x·e^(−jωk) od próbki s0−decim+1
	for i := range mix {
		if k := s0 - decim + 1 + i; k >= 0 && k < len(x) {
			mix[i] = complex(float64(x[k]), 0) * rot
		}
		rot *= step
		if i%1024 == 0 {
			rot /= complex(cmplx.Abs(rot), 0)
		}
	}
	for n := range y {
		var acc complex128
		for i := -decim + 1; i < decim; i++ { // trójkąt = dwa uśrednienia
			acc += mix[n*decim+i+decim-1] * complex(float64(decim-abs(i)), 0)
		}
		y[n] = acc
	}
	ref := make([]complex128, len(ph)/decim)
	for n := range ref {
		ref[n] = cmplx.Rect(1, -ph[n*decim+decim/2])
	}
	off0 := int(0.12 * fsb) // y[off0] ≈ początek sygnału
	score := func(lag int, df float64) float64 {
		var acc complex128
		r, st := complex(1, 0), cmplx.Rect(1, -2*math.Pi*df/fsb)
		for n, q := range ref {
			if j := off0 + lag + n; j >= 0 && j < len(y) {
				acc += y[j] * q * r
			}
			r *= st
		}
		return cmplx.Abs(acc)
	}
	bl, bf, bs := 0, 0.0, -1.0
	for lag := -12; lag <= 12; lag++ { // ±60 ms (siatka kandydatów ft8_lib: 80 ms / 2)
		for df := -2.5; df <= 2.5001; df += 0.5 {
			if v := score(lag, df); v > bs {
				bl, bf, bs = lag, df, v
			}
		}
	}
	for df := bf - 0.375; df <= bf+0.3751; df += 0.125 { // dokładniej w częstotliwości
		if v := score(bl, df); v > bs {
			bf, bs = df, v
		}
	}
	// interpolacja paraboliczna szczytu w czasie i częstotliwości
	para := func(a, b, c float64) float64 {
		d := a - 2*b + c
		if d >= 0 {
			return 0
		}
		return math.Max(-0.5, math.Min(0.5, 0.5*(a-c)/d))
	}
	dl := para(score(bl-1, bf), bs, score(bl+1, bf))
	dd := para(score(bl, bf-0.125), bs, score(bl, bf+0.125))
	return t0 + (float64(bl)+dl)/fsb, f0 + bf + dd*0.125
}

func abs(i int) int {
	if i < 0 {
		return -i
	}
	return i
}

// subtract: odejmuje z x sygnał o tonach tones, częstotliwości tonu 0 f0 (Hz) i początku t0 (s od początku x).
func subtract(x []float32, tones []byte, f0, t0 float64) {
	ph := gfskPhase(tones, SampleRate)
	t0, f0 = refine(x, ph, f0, t0)
	s0 := int(math.Round(t0 * SampleRate))
	n := len(ph)
	// z = wzorzec zespolony; p = x·z*
	z := make([]complex128, n)
	p := make([]complex128, n)
	w := 2 * math.Pi * f0 / SampleRate
	for i := range z {
		k := s0 + i
		z[i] = cmplx.Rect(1, w*float64(k)+ph[i])
		if k >= 0 && k < len(x) {
			p[i] = complex(float64(x[k]), 0) * cmplx.Conj(z[i])
		}
	}
	// c(t) = 2·LPF(p): dwa uśrednienia po jednym symbolu (1920 próbek – zera filtra co 6,25 Hz), na brzegach normowane
	box(p)
	box(p)
	nrm := boxNorm(n)
	for i := range z {
		k := s0 + i
		if k < 0 || k >= len(x) {
			continue
		}
		a := 2 * p[i] / complex(nrm[i], 0)
		x[k] -= float32(real(a * z[i]))
	}
}

const boxL = 1920

// box: średnia krocząca (suma ±boxL/2) w miejscu
func box(a []complex128) {
	cs := make([]complex128, len(a)+1)
	for i, v := range a {
		cs[i+1] = cs[i] + v
	}
	for i := range a {
		a[i] = cs[min(len(a), i+boxL/2)] - cs[max(0, i-boxL/2)]
	}
}

var nrmCache []float64

// boxNorm: to samo podwójne uśrednianie dla jedynek (normowanie na brzegach); n jest zawsze 79 symboli – liczone raz
func boxNorm(n int) []float64 {
	if len(nrmCache) == n {
		return nrmCache
	}
	one := make([]complex128, n)
	for i := range one {
		one[i] = 1
	}
	box(one)
	box(one)
	nrmCache = make([]float64, n)
	for i, v := range one {
		nrmCache[i] = real(v)
	}
	return nrmCache
}
