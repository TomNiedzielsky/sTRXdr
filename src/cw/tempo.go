// Wyjście ze zbyt wolnego tempa (zgłoszenie Tomka 30.12.2026: same „_” na mocnych sygnałach).
// Wygładzanie i odrzucanie szpilek w dekoderze zależą od tempa, które sam mierzy. Gdy szum ściągnął je do 5–8 WPM,
// kropki szybkiej stacji znikały, kreski się zlewały i tempo nigdy nie wracało. Tu mierzymy je niezależnie, z surowej
// obwiedni ostatnich sekund, i poprawiamy tylko wtedy, gdy dekoder jest wyraźnie za wolny, a sygnał to czyste CW.
package cw

import "sort"

const (
	tempoWin   = int(3000 / frameMs) // okno pomiaru: 3 s
	tempoEvery = int(250 / frameMs)
	tempoSlow  = 1.5 // poprawiamy dopiero, gdy kropka dekodera jest tyle razy za długa
)

// tempoFrame: kolejna ramka surowej obwiedni.
func (d *Decoder) tempoFrame(env float64) {
	if d.tEnv == nil {
		d.tEnv = make([]float64, tempoWin)
	}
	d.tEnv[d.tPos%tempoWin] = env
	d.tPos++
	if d.tPos < tempoWin || d.tPos%tempoEvery != 0 {
		return
	}
	e := append(append([]float64(nil), d.tEnv[d.tPos%tempoWin:]...), d.tEnv[:d.tPos%tempoWin]...)
	dit := ditOf(e)
	if dit == 0 || d.ditF < tempoSlow*dit {
		return
	}
	d.event("tempo %d → %.0f WPM", d.WPM(), 1200/(dit*frameMs))
	d.ditF, d.dahF = dit, 3*dit
	d.gapN, d.gapPos, d.wordTh = 0, 0, 0
	d.letterReset()
	d.symReset() // zlepek kilku liter
}

// ditOf: długość kropki (ramki) z obwiedni; 0 = to nie jest wyraźne CW (szum, cisza, za mało znaków).
func ditOf(e []float64) float64 {
	s := append([]float64(nil), e...)
	sort.Float64s(s)
	lo, hi := s[len(s)/10], s[len(s)*9/10]
	if hi < 4*lo {
		return 0
	}
	var marks, all []float64
	on, start, first := e[0] > (lo+hi)/2, 0, true
	for i, v := range e {
		if on == (v > lo+(hi-lo)*map[bool]float64{true: 0.35, false: 0.55}[on]) {
			continue
		}
		if !first { // pierwszy odcinek jest ucięty początkiem okna
			all = append(all, float64(i-start))
			if on {
				marks = append(marks, float64(i-start))
			}
		}
		on, start, first = !on, i, false
	}
	if len(marks) < 8 {
		return 0
	}
	sort.Float64s(all)
	q := all[len(all)/4]
	sum, n := 0.0, 0
	for _, v := range all {
		if v >= 0.6*q && v <= 1.5*q {
			sum, n = sum+v, n+1
		}
	}
	dit := sum / float64(n)
	if dit < 24/frameMs { // ponad 50 WPM = szum
		return 0
	}
	ok := 0
	for _, m := range marks { // CW: niemal każdy znak to 1 albo 3 kropki
		if r := m / dit; r > 0.6 && r < 1.5 || r > 2.2 && r < 4 {
			ok++
		}
	}
	if ok*10 < len(marks)*9 {
		return 0
	}
	return dit
}
