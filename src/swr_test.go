// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"errors"
	"testing"
	"time"
)

// atrapa radia do sweepu (2.2.0 E5): zegar z Sleep, odczyt RM6 co 165 ms (jak pollTX), moc po ~100 ms TX.
type fakeSweep struct {
	ev      []string // zdarzenia: PC5, MD4, TX1, TX0, FA@TX / FA@RX
	power   []int
	modes   []string
	tuned   []uint32
	tunedTX []bool
	keyed   bool
	keyOns  int
	f       uint32
	clock   int // ms
	keyAt   int
	swrAt   func(f uint32) int
	noRF    func(f uint32) bool
	held    int // ile wywołań Held() zwraca true (always = bez limitu)
	always  bool
	lostAt  int // >0: od tej chwili (ms) PTT wyłączony z zewnątrz
	staleN  bool
}

func (s *fakeSweep) Tune(hz uint32) error {
	s.f = hz
	s.tuned = append(s.tuned, hz)
	s.tunedTX = append(s.tunedTX, s.keyed)
	return nil
}
func (s *fakeSweep) SetPower(w int) error   { s.power = append(s.power, w); return nil }
func (s *fakeSweep) SetMode(m string) error { s.modes = append(s.modes, m); return nil }
func (s *fakeSweep) Key(on bool) error {
	if on && !s.keyed {
		s.keyOns++
		s.keyAt = s.clock
	}
	s.keyed = on
	return nil
}
func (s *fakeSweep) TXOn() bool { return s.keyed && (s.lostAt == 0 || s.clock < s.lostAt) }
func (s *fakeSweep) Meter() (int, int, bool, int) {
	n := s.clock / 165
	if s.staleN {
		n = 0
	}
	if !s.TXOn() || s.modes[len(s.modes)-1] != swrSweepMD || s.clock-s.keyAt < 100 || (s.noRF != nil && s.noRF(s.f)) {
		return 0, 0, false, n
	}
	return 40, s.swrAt(s.f), false, n
}
func (s *fakeSweep) Held() bool {
	if s.always {
		return true
	}
	s.held--
	return s.held >= 0
}
func (s *fakeSweep) Sleep(ms int) { s.clock += ms }

func checkRestored(t *testing.T, io *fakeSweep, oldF uint32, oldP int, oldMD string) {
	t.Helper()
	if io.keyed {
		t.Fatal("TX nie został puszczony")
	}
	if io.power[0] != swrSweepW || io.power[len(io.power)-1] != oldP {
		t.Fatalf("moc: %v (oczekiwane 5 W, potem %d W)", io.power, oldP)
	}
	if io.modes[0] != swrSweepMD || io.modes[len(io.modes)-1] != oldMD {
		t.Fatalf("emisja: %v (FM na czas sweepu, potem %s)", io.modes, oldMD)
	}
	if io.tuned[len(io.tuned)-1] != oldF || io.tunedTX[len(io.tunedTX)-1] {
		t.Fatalf("częstotliwość nie przywrócona po TX0: %v", io.tuned[len(io.tuned)-1])
	}
}

// FM 5 W, JEDNO trzymane TX, przestrajanie w trakcie TX, 41 punktów w ≤ 15 s, przywrócenie stanu.
func TestSWRSweepFMSingleHeldTX(t *testing.T) {
	io := &fakeSweep{always: true, swrAt: func(f uint32) int { return 30 + int(f-7000000)/10000 }}
	pts, err := sweepCore(io, bandEdges["40m"], 41, 7074000, 100, "2", 4.0, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(pts) != 41 || pts[0].F != 7000000 || pts[40].F != 7200000 || pts[40].I != 41 {
		t.Fatalf("punkty: %d %+v", len(pts), pts[len(pts)-1])
	}
	if io.keyOns != 1 {
		t.Fatalf("TX wciśnięty %d razy (oczekiwane jedno trzymane TX)", io.keyOns)
	}
	for i := 1; i < 41; i++ {
		if !io.tunedTX[i] {
			t.Fatalf("punkt %d: przestrojenie poza TX", i+1)
		}
	}
	for _, p := range pts {
		if p.NoRF || p.Over || p.SWR <= 1.0 {
			t.Fatalf("punkt: %+v", p)
		}
	}
	if io.clock > 15000 {
		t.Fatalf("sweep 41 punktów trwał %d ms (> 15 s)", io.clock)
	}
	t.Logf("41 punktów: %.1f s (zegar atrapy, RM6 co 165 ms)", float64(io.clock)/1000)
	checkRestored(t, io, 7074000, 100, "2")
}

// Punkt > limit: natychmiast TX0, ponowne TX na następnym punkcie, sweep do końca.
func TestSWRSweepOverLimitRekeys(t *testing.T) {
	io := &fakeSweep{always: true, swrAt: func(f uint32) int {
		if f == 3650000 {
			return 200
		}
		return 40
	}, noRF: func(f uint32) bool { return f == 3515000 }}
	var prog []SWRPoint
	pts, err := sweepCore(io, bandEdges["80m"], 21, 3700000, 50, "1", 4.0, func(p SWRPoint) { prog = append(prog, p) })
	if err != nil {
		t.Fatal(err)
	}
	if len(pts) != 21 || len(prog) != 21 {
		t.Fatalf("punkty %d/%d", len(pts), len(prog))
	}
	if !pts[10].Over || pts[10].SWR <= 4 || pts[9].Over || pts[11].Over {
		t.Fatalf("punkt > limit: %+v", pts[10])
	}
	if !pts[1].NoRF || pts[1].SWR != 0 {
		t.Fatalf("punkt bez mocy: %+v", pts[1])
	}
	if io.keyOns != 2 {
		t.Fatalf("po punkcie > limit oczekiwane jedno ponowne TX, było %d wciśnięć", io.keyOns)
	}
	checkRestored(t, io, 3700000, 50, "1")
}

// Puszczenie przycisku: natychmiastowy koniec, TX0 i przywrócenie stanu.
func TestSWRSweepReleaseRestores(t *testing.T) {
	io := &fakeSweep{held: 30, swrAt: func(uint32) int { return 30 }}
	pts, err := sweepCore(io, bandEdges["40m"], 41, 7100000, 50, "2", 4.0, nil)
	if !errors.Is(err, errSweepReleased) || len(pts) >= 41 {
		t.Fatalf("puszczenie nie przerwało sweepu: %v %d", err, len(pts))
	}
	checkRestored(t, io, 7100000, 50, "2")
}

// TX wyłączony z zewnątrz (ochrona SWR / watchdog / limit PTT / rozłączenie) – koniec sweepu, bez ponownego TX.
func TestSWRSweepTXLostAborts(t *testing.T) {
	io := &fakeSweep{always: true, lostAt: 3000, swrAt: func(uint32) int { return 30 }}
	_, err := sweepCore(io, bandEdges["20m"], 41, 14074000, 100, "C", 4.0, nil)
	if !errors.Is(err, errSweepTXLost) || io.keyOns != 1 {
		t.Fatalf("utrata TX: %v, wciśnięć %d", err, io.keyOns)
	}
	checkRestored(t, io, 14074000, 100, "C")
}

// Twardy limit czasu TX sweepu (radio nie daje świeżych odczytów – punkty czekają do końca okna).
func TestSWRSweepHardTimeLimit(t *testing.T) {
	io := &fakeSweep{always: true, staleN: true, swrAt: func(uint32) int { return 30 }}
	_, err := sweepCore(io, bandEdges["10m"], 61, 28074000, 100, "2", 4.0, nil)
	if !errors.Is(err, errSweepTime) {
		t.Fatalf("limit czasu: %v", err)
	}
	if io.clock-io.keyAt > swrMaxTXms+1000 {
		t.Fatalf("TX trwał %d ms", io.clock-io.keyAt)
	}
	checkRestored(t, io, 28074000, 100, "2")
}

// Strojenie przy TX: odmowa zawsze, poza aktywnym sweepem SWR (Cat.TuneSweep).
func TestCatTuneDuringTXOnlyForSweep(t *testing.T) {
	c := &Cat{port: &capPort{}, wake: make(chan struct{}, 1), keyOn: true, st: RigState{Width: -1}}
	if c.Tune(7100000) != errTXBusy || c.TuneSweep(7100000) != errTXBusy {
		t.Fatal("strojenie przy TX bez sweepu musi być odrzucone")
	}
	swrMu.Lock()
	swrRun = true
	swrMu.Unlock()
	defer func() { swrMu.Lock(); swrRun = false; swrMu.Unlock() }()
	if c.Tune(7100000) != errTXBusy {
		t.Fatal("zwykłe Tune przy TX musi być odrzucone także w czasie sweepu")
	}
	if err := c.TuneSweep(7101000); err != nil || c.pending != 7101000 {
		t.Fatalf("TuneSweep w sweepie: %v pending=%d", err, c.pending)
	}
}

func TestSWRGuardExceptionScope(t *testing.T) {
	if !swrSweepGuardException(true, 5) {
		t.Fatal("sweep 5 W: punkt przerywany, sweep dalej")
	}
	for _, c := range []struct {
		sweep bool
		w     int
	}{{false, 5}, {false, 100}, {true, 10}, {true, 100}, {true, 0}, {true, -1}} {
		if swrSweepGuardException(c.sweep, c.w) {
			t.Fatalf("wyjątek nie może działać: sweep=%v moc=%d", c.sweep, c.w)
		}
	}
}

// Sweep przerwany i zaczęty od nowa po niecałej sekundzie (dziennik Tomka 1.01.2027, 23:30:42): program widzi jeszcze 5 W i FM
// z poprzedniego sweepu, a ma przywrócić moc i emisję użytkownika.
func TestSweepAgainKeepsUserPower(t *testing.T) {
	old := swrPrev
	defer func() { swrPrev = old }()
	now := time.Now()
	swrPrev.end = time.Time{}
	if f, p, md := swrOrig(3716000, 100, "1", now); f != 3716000 || p != 100 || md != "1" {
		t.Fatal(f, p, md)
	}
	for i := 0; i < 3; i++ { // kilka razy pod rząd
		swrPrev.end = now
		now = now.Add(600 * time.Millisecond)
		if f, p, md := swrOrig(3530000, swrSweepW, swrSweepMD, now); f != 3716000 || p != 100 || md != "1" {
			t.Fatalf("po ponownym sweepie wróciłoby %d Hz, %d W, emisja %s", f, p, md)
		}
	}
	swrPrev.end = now
	if f, p, md := swrOrig(29600000, swrSweepW, swrSweepMD, now.Add(time.Minute)); f != 29600000 || p != swrSweepW || md != swrSweepMD { // ktoś naprawdę pracuje 5 W w FM
		t.Fatal(f, p, md)
	}
}

// Szybkie ponowne naciśnięcie: poprzedni sweep kończy się na pewno, a nowy czeka, aż radio wróci, i rusza; puszczenie w trakcie czekania = nic.
func TestSweepQuickPress(t *testing.T) {
	defer func() { swrRun, swrEnd, swrBeat = false, false, time.Time{} }()
	SWRBeat()
	if !swrBegin(time.Second) || !swrHeld() {
		t.Fatal("pierwszy sweep nie ruszył")
	}
	SWRStop()
	SWRBeat() // nowe naciśnięcie, zanim stary sweep zauważył puszczenie
	if swrHeld() {
		t.Fatal("stary sweep trwa dalej po puszczeniu przycisku")
	}
	go func() { time.Sleep(150 * time.Millisecond); swrMu.Lock(); swrRun = false; swrMu.Unlock() }() // stary przywrócił radio
	if !swrBegin(time.Second) || !swrHeld() {
		t.Fatal("ponowne naciśnięcie odrzucone")
	}
	go func() { time.Sleep(60 * time.Millisecond); SWRStop() }()
	if swrBegin(time.Second) {
		t.Fatal("sweep ruszył po puszczeniu przycisku")
	}
}

// METEO tylko odbiera, więc nie zmienia mocy nadawania.
func TestWXKeepsPower(t *testing.T) {
	if v, ok := modeConf("wx")["PC"]; ok {
		t.Fatal("METEO ustawia moc:", v)
	}
	if _, ok := modeConf("psk31")["PC"]; !ok {
		t.Fatal("PSK31 powinno mieć swoją moc")
	}
}
