// SPDX-License-Identifier: GPL-3.0-only
//
// SWR Sweep: krzywa SWR całego bieżącego pasma. Działa TYLKO gdy przycisk jest trzymany (beat co
// 250 ms, jak PTT; puszczenie = natychmiast TX0 i przywrócenie stanu), po potwierdzeniu.
// 2.2.0 (PLAN-T607 E5) – szybki sweep: zapamiętaj częstotliwość, emisję i moc → moc 5 W (PC005, CAT OM s. 17;
// IC-7300: 14 0A) → emisja FM (MD04; IC-7300: 06 05 – stała nośna bez modulacji) → JEDNO wciśnięcie TX
// (kontroler PTT „keyer”: watchdog, limit czasu) → dla każdego punktu przestrojenie FA W TRAKCIE TX
// (Cat.TuneSweep – wyjątek od blokady strojenia tylko dla aktywnego sweepu), krótka pauza i świeży odczyt
// SWR (RM6; IC-7300: 15 12) → TX0 → przywrócenie emisji, częstotliwości i mocy (defer – także po błędzie).
// ~41 punktów w ok. 10–15 s. Twardy limit TX sweepu: swrMaxTXms (niezależnie od limitu PTT z ustawień).
// Punkt bez mocy w.cz. (PO nie wzrosło) NIE jest wliczany (wcześniej dawał fałszywe „SWR 1,00”).
// Punkt z SWR powyżej limitu: natychmiast TX0, oznaczony „> limit”, sweep idzie dalej (ponowne TX na kolejnym
// punkcie) – wyjątek od ochrony SWR obowiązuje tylko w sweepie przy mocy ≤ 5 W (swrSweepGuardException).
// Nadawanie przerwane z zewnątrz (ochrona, watchdog, limit, rozłączenie) = koniec całego sweepu.
package main

import (
	"errors"
	"sync"
	"time"
)

type SWRPoint struct {
	I    int     `json:"i"`
	N    int     `json:"n"`
	F    uint32  `json:"f"`
	Raw  int     `json:"raw"`
	SWR  float64 `json:"swr"`
	Over bool    `json:"over,omitempty"` // SWR > limit – punkt przerwany
	NoRF bool    `json:"norf,omitempty"` // brak mocy – punkt pominięty
}

const swrSweepW = 5      // moc sweepu (W) – minimum FT-710
const swrSweepMD = "4"   // FM (MD04): FT-710, FTDX101D i IC-7300 – stała nośna przy TX1 bez modulacji
const swrPoRF = 5        // RM5 (PO, 0–255; skala jak w oknie: 255 = 100 W) > 5 ≈ 2 W = jest moc w.cz.
const swrRFWait = 1500   // ms: czekanie na moc po wciśnięciu TX
const swrFreshWait = 600 // ms: czekanie na świeży odczyt SWR po przestrojeniu
const swrSettleMs = 60   // ms: pauza po przestrojeniu (radio i miernik się ustalają)
const swrStepMs = 25     // ms: krok pętli (beat PTT, sprawdzanie przycisku)
const swrMaxTXms = 30000 // ms: twardy limit nadawania całego sweepu
const swrDefaultPoints = 41

var errSweepReleased = errors.New("przycisk puszczony – sweep przerwany")
var errSweepTime = errors.New("przekroczony limit czasu nadawania sweepu SWR")
var errSweepTXLost = errors.New("nadawanie przerwane (ochrona / watchdog / limit) – sweep przerwany")

var swrMu sync.Mutex
var swrBeat time.Time
var swrRun bool
var swrEnd bool // przycisk puszczony: trwający sweep ma się skończyć, nawet gdy zaraz przyjdzie nowe naciśnięcie

// swrPrev: częstotliwość, moc i emisja sprzed ostatniego sweepu. Ponowny sweep zaraz po przerwanym widziałby jeszcze sweepowe 5 W i FM
// (moc czytamy z radia co ok. 1 s) i „przywróciłby” je na stałe (Tomek 1.01.2027: radio zostało na 5 W).
var swrPrev struct {
	end time.Time
	f   uint32
	p   int
	md  string
}

// swrOrig: prawdziwa częstotliwość, moc i emisja do przywrócenia po sweepie zaczynanym teraz.
func swrOrig(f uint32, p int, md string, now time.Time) (uint32, int, string) {
	if now.Sub(swrPrev.end) < time.Second && swrPrev.f > 0 {
		f = swrPrev.f
	}
	if now.Sub(swrPrev.end) < 5*time.Second {
		if p == swrSweepW {
			p = swrPrev.p
		}
		if md == swrSweepMD {
			md = swrPrev.md
		}
	}
	swrPrev.f, swrPrev.p, swrPrev.md = f, p, md
	return f, p, md
}

// bandEdges: zakresy pasm (IARU R1) do sweepu.
var bandEdges = map[string][2]uint32{
	"160m": {1810000, 2000000}, "80m": {3500000, 3800000}, "60m": {5351500, 5366500}, "40m": {7000000, 7200000},
	"30m": {10100000, 10150000}, "20m": {14000000, 14350000}, "17m": {18068000, 18168000}, "15m": {21000000, 21450000},
	"12m": {24890000, 24990000}, "10m": {28000000, 29700000}, "11m": {26965000, 27405000}, "6m": {50000000, 52000000},
}

// swrScale: przybliżenie skali miernika SWR FT-710 (1.0 przy 0, 1.5 ≈ 48, 2.0 ≈ 80, 3.0 ≈ 128, ∞ ≈ 255).
var swrScale = [][2]float64{{0, 1.0}, {48, 1.5}, {80, 2.0}, {128, 3.0}, {255, 9.9}}

func swrFromRaw(raw int) float64 { return interp(float64(raw), swrScale) }

func SWRBeat() { swrMu.Lock(); swrBeat = time.Now(); swrMu.Unlock() }

// SWRStop: przycisk puszczony – natychmiast koniec (bez czekania na brak beatów).
func SWRStop() { swrMu.Lock(); swrBeat, swrEnd = time.Time{}, true; swrMu.Unlock() }

func swrHeld() bool {
	swrMu.Lock()
	defer swrMu.Unlock()
	return swrRun && !swrEnd && time.Since(swrBeat) < 700*time.Millisecond
}

// swrSweepGuardException: ochrona SWR nie przerywa CAŁEGO sweepu (tylko punkt) – wyłącznie gdy sweep trwa
// i moc ≤ 5 W. W każdym innym przypadku (zwykłe nadawanie, sweep z większą mocą) pełna ochrona.
func swrSweepGuardException(sweep bool, powerW int) bool {
	return sweep && powerW > 0 && powerW <= swrSweepW
}

// sweepIO: radio widziane przez sweep (prawdziwe: catSweepIO; testy: atrapa).
type sweepIO interface {
	Tune(hz uint32) error // w sweepie także w trakcie TX (Cat.TuneSweep)
	SetPower(w int) error
	SetMode(code string) error               // MD0x
	Key(on bool) error                       // PTT keyer
	TXOn() bool                              // czy kontroler PTT nadal trzyma TX sweepu
	Meter() (po, swr int, hiSWR bool, n int) // + beat PTT; n – licznik odczytów RM6 (świeżość)
	Held() bool
	Sleep(ms int)
}

// sweepCore: cała logika sweepu (FM 5 W, jedno TX, przestrajanie w TX, limit, przywrócenie). Testowalna.
func sweepCore(io sweepIO, edges [2]uint32, points int, oldF uint32, oldP int, oldMD string, limit float64, progress func(SWRPoint)) (out []SWRPoint, err error) {
	if points < 5 || points > 61 {
		points = swrDefaultPoints
	}
	if e := io.SetPower(swrSweepW); e != nil {
		return nil, e
	}
	defer func() { // zawsze (też po błędzie/przerwaniu): TX off, emisja, częstotliwość i moc jak przed sweepem
		io.Key(false)
		io.Sleep(150)
		if oldMD != "" && oldMD != swrSweepMD {
			io.SetMode(oldMD)
		}
		if oldF > 0 {
			io.Tune(oldF)
		}
		if oldP > 0 {
			io.SetPower(oldP)
		}
	}()
	if e := io.SetMode(swrSweepMD); e != nil {
		return nil, e
	}
	io.Sleep(400)
	keyed, txMs := false, 0
	// until: czeka do maxMs (krokami, z beatem PTT) na cond; przerywa przy puszczeniu, limicie TX i utracie TX.
	until := func(maxMs int, cond func(po, raw int, hi bool, n int) bool) (bool, error) {
		for t := 0; ; t += swrStepMs {
			if !io.Held() {
				return false, errSweepReleased
			}
			if keyed && !io.TXOn() {
				return false, errSweepTXLost
			}
			if keyed && txMs >= swrMaxTXms {
				return false, errSweepTime
			}
			po, raw, hi, n := io.Meter()
			if cond != nil && cond(po, raw, hi, n) {
				return true, nil
			}
			if t >= maxMs {
				return false, nil
			}
			io.Sleep(swrStepMs)
			if keyed {
				txMs += swrStepMs
			}
		}
	}
	for i := 0; i < points; i++ {
		f := edges[0] + uint32(uint64(edges[1]-edges[0])*uint64(i)/uint64(points-1))
		f = f / 1000 * 1000
		if e := io.Tune(f); e != nil {
			return out, e
		}
		if _, e := until(swrSettleMs, nil); e != nil {
			return out, e
		}
		wait := swrFreshWait
		if !keyed { // pierwszy punkt albo po punkcie > limit: jedno wciśnięcie TX
			if e := io.Key(true); e != nil {
				return out, e
			}
			keyed, wait = true, swrRFWait
		}
		_, _, _, n0 := io.Meter()
		p := SWRPoint{I: i + 1, N: points, F: f, Raw: -1}
		var hi bool
		rf, e := until(wait, func(po, raw int, h bool, n int) bool { // świeży odczyt (po przestrojeniu) z mocą w.cz.
			if n > n0 && po > swrPoRF && raw >= 0 {
				p.Raw, hi = raw, h
				return true
			}
			return false
		})
		if e != nil {
			return out, e
		}
		switch {
		case !rf:
			p.NoRF, p.SWR = true, 0
		case hi || swrFromRaw(p.Raw) > limit: // powyżej limitu: natychmiast TX0, sweep dalej
			io.Key(false)
			keyed = false
			p.Over, p.SWR = true, swrFromRaw(p.Raw)
			if p.SWR <= limit {
				p.SWR = 9.9 // HiSWR z radia
			}
		default:
			p.SWR = swrFromRaw(p.Raw)
		}
		out = append(out, p)
		if progress != nil {
			progress(p)
		}
	}
	return out, nil
}

// catSweepIO: prawdziwe radio (CAT) + PTT „keyer” (TX1/TX0 z limitem i watchdogiem PTT).
type catSweepIO struct{}

func (catSweepIO) Tune(hz uint32) error   { return cat.TuneSweep(hz) }
func (catSweepIO) SetPower(w int) error   { return cat.SetPower(w) }
func (catSweepIO) SetMode(m string) error { return cat.SetMode(m) }
func (catSweepIO) Key(on bool) error {
	if on {
		return ptt.Press("keyer", "keyer")
	}
	ptt.Release("keyer", "SWR sweep")
	return nil
}
func (catSweepIO) TXOn() bool {
	s := ptt.State()
	return s.On && s.Owner == "keyer"
}
func (catSweepIO) Meter() (int, int, bool, int) {
	ptt.Beat("keyer")
	cat.mu.Lock()
	s, n := cat.st, cat.swrN
	cat.mu.Unlock()
	return s.PO, s.SWR, s.HiSWR, n
}
func (catSweepIO) Held() bool   { return swrHeld() }
func (catSweepIO) Sleep(ms int) { time.Sleep(time.Duration(ms) * time.Millisecond) }

// swrBegin: zajmuje sweep. Poprzedni po puszczeniu przycisku jeszcze ok. 0,2 s przywraca radio – wtedy chwilę czekamy,
// zamiast odrzucać szybkie ponowne naciśnięcie; puszczenie przycisku w tym czasie rezygnuje.
func swrBegin(max time.Duration) bool {
	for t0 := time.Now(); ; time.Sleep(20 * time.Millisecond) {
		swrMu.Lock()
		held := time.Since(swrBeat) < 700*time.Millisecond
		if !swrRun && held {
			swrRun, swrEnd = true, false
		} else if held && time.Since(t0) < max {
			swrMu.Unlock()
			continue
		} else {
			held = false
		}
		swrMu.Unlock()
		return held
	}
}

// SWRSweep: blokuje do końca; progress wywoływane po każdym punkcie.
func SWRSweep(band string, points int, progress func(SWRPoint)) ([]SWRPoint, error) {
	edges, ok := bandEdges[band]
	if !ok {
		return nil, errors.New("nieznane pasmo")
	}
	if !getConfig().TX.Enabled {
		return nil, errTXDisabled
	}
	if !cat.State().Connected {
		return nil, errNoRig
	}
	if !swrBegin(1500 * time.Millisecond) {
		return nil, errors.New("sweep już trwa")
	}
	st := cat.State() // dopiero teraz: w trakcie poprzedniego sweepu radio stoi na jego częstotliwości
	swrMu.Lock()
	oldF, oldP, oldMD := swrOrig(st.FA, st.Power, st.MD, time.Now())
	swrMu.Unlock()
	defer func() { swrMu.Lock(); swrRun, swrPrev.end = false, time.Now(); swrMu.Unlock() }()
	defer ptt.ForceOff("koniec SWR sweep") // TX0 zawsze, także po panice
	return sweepCore(catSweepIO{}, edges, points, oldF, oldP, oldMD, swrLimit(), progress)
}
