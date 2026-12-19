// Próg przerwy między słowami dopasowany do nadawcy (Farnsworth): przy wydłużonych przerwach między literami
// spacja dopiero przy przerwie wyraźnie dłuższej niż typowa przerwa między literami. Przy zwykłym nadawaniu
// próg zostaje 5,5 kropki (jak dawniej).
package cw

import "sort"

const gapHist = 12 // ile ostatnich przerw (po znakach) pamiętamy

// gapSeen: zapamiętaj zakończoną przerwę po znaku (w kropkach).
func (d *Decoder) gapSeen(dits float64) {
	if dits > 40 { // długa pauza (koniec nadawania) – nie mówi nic o tempie
		dits = 40
	}
	d.gaps[d.gapPos] = dits
	d.gapPos = (d.gapPos + 1) % gapHist
	if d.gapN < gapHist {
		d.gapN++
	}
}

// wordGap: próg spacji w kropkach. Typowa przerwa między literami = dolna ćwiartka ostatnich przerw
// (liter jest dużo więcej niż spacji); spacja przy przerwie ≥1,6× dłuższej.
func (d *Decoder) wordGap() float64 {
	if d.gapN < 6 {
		return 5.5
	}
	s := make([]float64, d.gapN)
	copy(s, d.gaps[:d.gapN])
	sort.Float64s(s)
	return max(5.5, 1.6*s[d.gapN/4])
}
