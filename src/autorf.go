// SPDX-License-Identifier: GPL-3.0-only
//
// Auto RF Gain (prośba Tomka 23.12.2026, etap A): jednorazowe ustawienie RF GAIN do poziomu szumu.
// Skręcanie RF GAIN podnosi spoczynkowe wskazanie S-metra. Program mierzy szum przy pełnym RF, skręca małymi krokami,
// aż S-metr zacznie rosnąć, i zostaje krok wcześniej. Ponowne kliknięcie przywraca poprzednie ustawienie.
// Ruch gałki = jej wartość zostaje, tryb się wyłącza. Moduł emisji, zmiana trybu na cyfrowy, sweep albo zmiana pasma
// = powrót do poprzedniego ustawienia (niski RF z hałaśliwego pasma tłumiłby odbiór na cichym).
// Nic nie nadaje; używa tylko RG0 z białej listy (catx.go). W czasie nadawania niczego nie wysyła.
package main

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	arfFull   = 255 // RF GAIN na maksimum (kanon FT-710: 000–255)
	arfStep   = 13  // krok ok. 5%
	arfMin    = 76  // niżej niż ok. 30% nie schodzimy
	arfRise   = 8   // o tyle (S-metr 0–255) ma wzrosnąć wskazanie, ok. pół stopnia S
	arfLoud   = 130 // ok. S9: to raczej stacja niż szum
	arfTol    = 6   // zaokrąglenia radia (FT-891 ma 30 stopni) to nie ruch gałki
	arfRetry  = 3   // tyle fałszywych wzrostów (ktoś zaczął mówić) wolno
	arfErrSt  = "arf_err_st"
	arfErrSql = "arf_err_sql"
	arfErrSig = "arf_err_sig"
	arfErrNo  = "arf_err_flat"
	arfErrBrk = "arf_err_stop"
)

// arfTimes: czasy pomiaru (testy skracają).
type arfTimes struct{ settle, short, long, tick, watch time.Duration }

var arfNormal = arfTimes{500 * time.Millisecond, 600 * time.Millisecond, 2 * time.Second, 50 * time.Millisecond, 500 * time.Millisecond}

// AutoRFState: stan dla okna (Status.autoRF; brak = wyłączone).
type AutoRFState struct {
	Busy bool `json:"busy"` // trwa pomiar albo przywracanie
}

type autoRF struct {
	mu   sync.Mutex
	t    arfTimes
	stop chan struct{} // nil = wyłączone
	busy bool
	quit bool // stop już zamknięty (czekamy na przywrócenie)
}

var autoRFc = &autoRF{t: arfNormal}

func (a *autoRF) State() *AutoRFState {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.stop == nil {
		return nil
	}
	return &AutoRFState{Busy: a.busy}
}

// Toggle: włącz albo wyłącz (z przywróceniem). notify dostaje kod komunikatu i szczegół.
func (a *autoRF) Toggle(notify func(code, detail string)) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.stop != nil {
		if !a.quit {
			a.quit, a.busy = true, true
			close(a.stop)
		}
		return
	}
	stop := make(chan struct{})
	a.stop, a.busy, a.quit = stop, true, false
	go func() {
		r := arfRun{t: a.t, stop: stop, notify: notify}
		r.run(func() { a.setBusy(false) }, func() { a.setBusy(true) })
		a.mu.Lock()
		a.stop, a.busy = nil, false
		a.mu.Unlock()
	}()
}

// setBusy: po kliknięciu „wyłącz” stan zostaje „zajęty” do końca przywracania.
func (a *autoRF) setBusy(v bool) {
	a.mu.Lock()
	a.busy = v || a.quit
	a.mu.Unlock()
}

// arfNum: wartość z odpowiedzi radia („RG0128” → 128); -1 = radio nie podało.
func arfNum(st RigState, key string) int {
	v, err := strconv.Atoi(strings.TrimPrefix(st.X[key], key))
	if st.X[key] == "" || err != nil {
		return -1
	}
	return v
}

func arfTX(st RigState) bool {
	return st.TX != 0 || st.RadioTX || st.Tuning || ptt.State().On || cwSending() || swrRunning()
}

// arfPlace: warunki, w których Auto RF ma sens (S-metr to zawsze MAIN; tylko SSB, CW i AM; bez modułów i sweepu).
func arfPlace(st RigState) bool {
	return !rxSub.Load() && st.MD != "" && strings.Contains("12375D", st.MD) &&
		getConfig().Modes.Active == "" && sweep.State() == nil
}

// Powody przerwania: "" = wszystko w porządku.
const (
	arfGone = "gone" // brak radia albo ruszono gałkę: niczego nie przywracamy
	arfBack = "back" // przywróć poprzednie RF
)

type arfRun struct {
	t      arfTimes
	stop   chan struct{}
	notify func(code, detail string)
	prev   int    // RF GAIN sprzed włączenia
	want   int    // ostatnio ustawiony przez nas
	fa     uint32 // częstotliwość i tryb pomiaru
	md     string
}

// moved: czy użytkownik (gałka, suwak, inny program) zmienił RF GAIN.
func (r *arfRun) moved(st RigState) bool {
	v := arfNum(st, "RG0")
	return v >= 0 && (v-r.want > arfTol || r.want-v > arfTol)
}

func (r *arfRun) check(measuring bool) string {
	st := rigState()
	switch {
	case curRig() == nil || rxSub.Load():
		return arfGone
	case isStopped(r.stop):
		return arfBack
	case arfTX(st):
		if measuring {
			return arfBack
		}
		return ""
	case r.moved(st):
		return arfGone
	case !arfPlace(st):
		return arfBack
	case measuring && (st.FA != r.fa || st.MD != r.md), bandOf(st.FA) != bandOf(r.fa):
		return arfBack
	}
	return ""
}

func (r *arfRun) set(v int) error {
	rig := curRig()
	if rig == nil {
		return errNoRig
	}
	err := rig.Set(fmt.Sprintf("RG0%03d;", v))
	if err == nil {
		r.want = v
	}
	return err
}

// low: najniższe wskazanie S-metra w czasie d (przerwy w mowie i zanikach = szum), po odczekaniu na ustalenie.
func (r *arfRun) low(d time.Duration) (int, string) {
	lo := -1
	start := time.Now()
	for time.Since(start) < r.t.settle+d {
		if why := r.check(true); why != "" {
			return 0, why
		}
		if sm := rigState().SM; time.Since(start) >= r.t.settle && sm >= 0 && (lo < 0 || sm < lo) {
			lo = sm
		}
		time.Sleep(r.t.tick)
	}
	if lo < 0 {
		return 0, arfBack
	}
	return lo, ""
}

// at: ustaw RF GAIN i zmierz.
func (r *arfRun) at(v int, d time.Duration) (int, string) {
	if r.set(v) != nil {
		return 0, arfBack
	}
	return r.low(d)
}

// find: szuka ustawienia tuż przed wzrostem S-metra. Zwraca kod błędu dla użytkownika i powód przerwania.
func (r *arfRun) find() (code, why string) {
	floor, why := r.at(arfFull, r.t.long)
	if why != "" {
		return arfErrBrk, why
	}
	if floor >= arfLoud {
		return arfErrSig, arfBack
	}
	ok, miss := arfFull, 0 // ok = ostatnie RF bez wzrostu
	for v := arfFull - arfStep; v >= arfMin; {
		sm, why := r.at(v, r.t.short)
		if why == "" && sm > floor+arfRise { // potwierdź dłuższym pomiarem: tu wyżej, krok wcześniej cicho
			if sm, why = r.low(r.t.long); why == "" && sm > floor+arfRise {
				if sm, why = r.at(ok, r.t.long); why == "" {
					if sm <= floor+arfRise {
						log.Printf("Auto RF: szum %d, RF %d (było %d)", floor, ok, r.prev)
						return "", ""
					}
					if miss++; miss >= arfRetry {
						return arfErrSig, arfBack
					}
					continue // ktoś nadaje – ten sam krok jeszcze raz
				}
			}
		}
		if why != "" {
			return arfErrBrk, why
		}
		ok = v
		v -= arfStep
	}
	log.Printf("Auto RF: szum %d, S-metr nie rośnie do RF %d", floor, ok)
	return arfErrNo, arfBack
}

func (r *arfRun) run(done, busy func()) {
	st := rigState()
	r.prev, r.fa, r.md = arfNum(st, "RG0"), st.FA, st.MD
	r.want = r.prev
	switch {
	case curRig() == nil || r.prev < 0 || arfTX(st) || !arfPlace(st):
		r.notify(arfErrSt, "")
		return
	case arfNum(st, "SQ0") > 0:
		r.notify(arfErrSql, "")
		return
	}
	code, why := r.find()
	if code == "" {
		r.notify("arf_ok", fmt.Sprintf("%d%%", (r.want*100+127)/255))
		done()
		for why == "" {
			select {
			case <-r.stop:
			case <-time.After(r.t.watch):
			}
			why = r.check(false)
		}
		busy()
	} else if !isStopped(r.stop) {
		r.notify(code, "")
	}
	log.Printf("Auto RF: koniec (%s %s)", why, code)
	if why == arfBack {
		r.restore()
	}
}

// restore: poprzednie RF GAIN; w czasie nadawania czeka na odbiór, ruszonej w tym czasie gałki nie nadpisuje.
func (r *arfRun) restore() {
	for curRig() != nil && !rxSub.Load() {
		st := rigState()
		if r.moved(st) {
			return
		}
		if !arfTX(st) && r.set(r.prev) == nil {
			return
		}
		time.Sleep(r.t.watch)
	}
}
