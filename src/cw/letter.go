// Granica między literami dopasowana do nadawcy (zgłoszenie Tomka 30.12.2026: „_” na mocnych sygnałach).
// Wiele kluczy elektronicznych i programów robi przerwę między literami krótszą niż książkowe 3 kropki (np. 2,4),
// więc stały próg 2,2 kropki sklejał litery w jeden nieznany znak.
package cw

import (
	"math"
	"sort"
	"strings"
)

const (
	letterTh   = 2.2 // próg stały (kropki), gdy przerwy nadawcy nie dzielą się wyraźnie na dwie grupy
	letterHist = 16
)

// letterSeen: zapamiętaj zakończoną przerwę (ramki) i policz próg litery z ostatnich przerw. Próg może tylko zmaleć.
func (d *Decoder) letterSeen(n float64) {
	if n < 0.4*d.ditF || n > 5*d.ditF { // drgnięcie albo odstęp między słowami
		return
	}
	d.lGaps = append(d.lGaps, n)
	if len(d.lGaps) > letterHist {
		d.lGaps = d.lGaps[1:]
	}
	d.letTh = 0
	s := append([]float64(nil), d.lGaps...)
	sort.Float64s(s)
	at, best := 0, 1.5 // wyraźna dziura między grupami
	for i := 3; i+3 < len(s); i++ {
		if r := s[i+1] / s[i]; r >= best {
			at, best = i, r
		}
	}
	if at > 0 && s[at] <= 1.4*s[0] { // przerwy w znaku równe = klucz elektroniczny
		d.letTh = math.Sqrt(s[at] * s[at+1])
	}
}

// letterGap: przerwa (ramki), od której kończy się litera.
func (d *Decoder) letterGap() float64 {
	if d.letTh > 0 {
		return min(d.letTh, letterTh*d.ditF)
	}
	return letterTh * d.ditF
}

// wordShort: próg spacji (kropki) dla nadawcy z krótkimi przerwami: 1,7 jego przerwy między literami, najwyżej 5,5.
// Bez tego „RK3Q DE” wychodziło jako „RK3QDE”. 0 = brak wyuczonego rytmu.
func (d *Decoder) wordShort() float64 {
	if d.letTh == 0 {
		return 0
	}
	var l []float64
	for _, g := range d.lGaps {
		if g > d.letTh {
			l = append(l, g)
		}
	}
	sort.Float64s(l)
	return max(3.2, 1.7*l[len(l)/2]/d.ditF)
}

func (d *Decoder) letterReset() { d.lGaps, d.letTh = nil, 0 }

// decodeSym: znak z kropek i kresek; g = przerwy między elementami. Nieznany znak to zwykle sklejone litery –
// dzielimy go w najdłuższej przerwie, jeśli wyraźnie odstaje od pozostałych.
func decodeSym(sym string, g []float64) string {
	if c, ok := morse[sym]; ok {
		return c
	}
	if len(g) == len(sym)-1 && len(g) > 2 {
		at := 0
		for i := range g {
			if g[i] > g[at] {
				at = i
			}
		}
		s := append([]float64(nil), g...)
		sort.Float64s(s)
		if g[at] >= 1.5*s[len(s)/4] {
			l, r := decodeSym(sym[:at+1], g[:at]), decodeSym(sym[at+1:], g[at+1:])
			if !strings.Contains(l+r, "_") {
				return l + r
			}
		}
	}
	return "_"
}
