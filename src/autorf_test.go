// SPDX-License-Identifier: GPL-3.0-only
//
// Auto RF Gain na udawanym radiu: S-metr = większe z (szum albo sygnał, wskazanie od skręconego RF GAIN).
package main

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

type arfRig struct {
	fakeRig
	m      sync.Mutex
	st     RigState
	rg     int
	noise  int
	flat   bool // S-metr nie reaguje na RF GAIN
	coarse bool // jak FT-891: 30 stopni
	n      int
	onSet  func(r *arfRig, v int)
}

func (r *arfRig) State() RigState {
	r.m.Lock()
	defer r.m.Unlock()
	st := r.st
	r.n++
	st.SM = r.noise + r.n%4 // szum lekko faluje
	if b := (255 - r.rg) * 2 / 3; !r.flat && b > st.SM {
		st.SM = b
	}
	st.X = map[string]string{"RG0": fmt.Sprintf("RG0%03d", r.rg), "SQ0": r.st.X["SQ0"]}
	return st
}

func (r *arfRig) Set(cmd string) error {
	if !catAllowedSet(cmd) || !strings.HasPrefix(cmd, "RG0") {
		return fmt.Errorf("nieoczekiwane %q", cmd)
	}
	v, _ := strconv.Atoi(cmd[3:6])
	r.m.Lock()
	defer r.m.Unlock()
	if r.st.TX != 0 {
		return errTXBusy
	}
	if r.rg = v; r.coarse {
		r.rg = (v*30 + 127) / 255 * 255 / 30
	}
	if r.onSet != nil {
		r.onSet(r, v)
	}
	return nil
}

func (r *arfRig) change(f func(r *arfRig)) { r.m.Lock(); f(r); r.m.Unlock() }
func (r *arfRig) gain() int                { r.m.Lock(); defer r.m.Unlock(); return r.rg }

func arfSetup(t *testing.T, rg int) (*arfRig, *autoRF, chan string) {
	t.Helper()
	old := getConfig().Modes.Active
	setConfig(func(c *Config) { c.Modes.Active = "" })
	r := &arfRig{rg: rg, noise: 40, st: RigState{FA: 7100000, MD: "1", X: map[string]string{}}}
	setRigOverride(r)
	ms := time.Millisecond
	a := &autoRF{t: arfTimes{4 * ms, 8 * ms, 16 * ms, ms, 4 * ms}}
	t.Cleanup(func() {
		if a.State() != nil {
			a.Toggle(nil)
		}
		arfWait(t, "koniec", func() bool { return a.State() == nil })
		setRigOverride(nil)
		setConfig(func(c *Config) { c.Modes.Active = old })
	})
	return r, a, make(chan string, 8)
}

func arfWait(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(time.Millisecond) {
		if ok() {
			return
		}
	}
	t.Fatalf("nie doczekano się: %s", what)
}

func arfStart(a *autoRF, msg chan string) { a.Toggle(func(c, _ string) { msg <- c }) }

func arfGot(t *testing.T, msg chan string, want string) {
	t.Helper()
	select {
	case c := <-msg:
		if c != want {
			t.Fatalf("komunikat %q, oczekiwano %q", c, want)
		}
	case <-time.After(5 * time.Second):
		t.Fatalf("brak komunikatu %q", want)
	}
}

// Ustawia RF tuż przed wzrostem S-metra (szum 40 → próg wzrostu przy RF ok. 180), ponowny klik przywraca.
func TestAutoRFSetAndRestore(t *testing.T) {
	for _, coarse := range []bool{false, true} {
		r, a, msg := arfSetup(t, 230)
		r.change(func(r *arfRig) { r.coarse = coarse })
		arfStart(a, msg)
		arfGot(t, msg, "arf_ok")
		if g := r.gain(); g < 175 || g > 205 {
			t.Fatalf("coarse=%v: RF %d, oczekiwano tuż przed progiem", coarse, g)
		}
		arfWait(t, "włączone", func() bool { s := a.State(); return s != nil && !s.Busy })
		a.Toggle(nil)
		arfWait(t, "wyłączone", func() bool { return a.State() == nil })
		if g := r.gain(); g < 224 || g > 236 {
			t.Fatalf("coarse=%v: po wyłączeniu RF %d, było 230", coarse, g)
		}
	}
}

func TestAutoRFRefuses(t *testing.T) {
	for name, c := range map[string]struct {
		f    func(r *arfRig)
		code string
	}{
		"nadawanie":    {func(r *arfRig) { r.st.TX = 2 }, arfErrSt},
		"FM":           {func(r *arfRig) { r.st.MD = "4" }, arfErrSt},
		"DATA-U":       {func(r *arfRig) { r.st.MD = "C" }, arfErrSt},
		"squelch":      {func(r *arfRig) { r.st.X["SQ0"] = "SQ0020" }, arfErrSql},
		"silna stacja": {func(r *arfRig) { r.noise = 150 }, arfErrSig},
		"brak reakcji": {func(r *arfRig) { r.flat = true }, arfErrNo},
	} {
		t.Run(name, func(t *testing.T) {
			r, a, msg := arfSetup(t, 230)
			r.change(c.f)
			arfStart(a, msg)
			arfGot(t, msg, c.code)
			arfWait(t, "koniec", func() bool { return a.State() == nil })
			if g := r.gain(); g != 230 {
				t.Fatalf("RF %d, miało zostać 230", g)
			}
		})
	}
	r, a, msg := arfSetup(t, 230)
	setConfig(func(c *Config) { c.Modes.Active = "ft8" })
	arfStart(a, msg)
	arfGot(t, msg, arfErrSt)
	if r.gain() != 230 {
		t.Fatal("moduł FT8: RF bez zmian")
	}
}

// Ktoś zaczyna mówić w trakcie: chwilowy wzrost S-metra to nie próg RF.
func TestAutoRFSpeech(t *testing.T) {
	r, a, msg := arfSetup(t, 255)
	hit := false
	r.change(func(r *arfRig) {
		r.onSet = func(r *arfRig, v int) {
			if v == arfFull-arfStep && !hit {
				hit, r.noise = true, 110
			} else if v == arfFull && hit { // powrót o krok: jeszcze mówi, potem przestaje
				go func() { time.Sleep(25 * time.Millisecond); r.change(func(r *arfRig) { r.noise = 40 }) }()
			}
		}
	})
	arfStart(a, msg)
	arfGot(t, msg, "arf_ok")
	if g := r.gain(); g < 175 || g > 205 {
		t.Fatalf("RF %d – mowa wzięta za próg", g)
	}
}

// PTT w czasie pomiaru: nic nie wysyłamy przy nadawaniu, po powrocie na odbiór wraca stare RF.
func TestAutoRFPTT(t *testing.T) {
	r, a, msg := arfSetup(t, 230)
	r.change(func(r *arfRig) {
		r.onSet = func(r *arfRig, v int) {
			if v < 230 {
				r.st.TX = 2
			}
		}
	})
	arfStart(a, msg)
	arfGot(t, msg, arfErrBrk)
	time.Sleep(20 * time.Millisecond)
	if r.gain() == 230 || a.State() == nil {
		t.Fatal("przy nadawaniu ma czekać z przywróceniem")
	}
	r.change(func(r *arfRig) { r.onSet, r.st.TX = nil, 0 })
	arfWait(t, "przywrócone", func() bool { return a.State() == nil })
	if r.gain() != 230 {
		t.Fatalf("RF %d po PTT, było 230", r.gain())
	}
}

// Po ustawieniu: gałka = zostaje jej wartość; moduł / zmiana pasma / tryb cyfrowy = stare RF; PTT i strojenie w paśmie = bez zmian.
func TestAutoRFAfter(t *testing.T) {
	on := func(t *testing.T) (*arfRig, *autoRF) {
		r, a, msg := arfSetup(t, 230)
		arfStart(a, msg)
		arfGot(t, msg, "arf_ok")
		arfWait(t, "włączone", func() bool { s := a.State(); return s != nil && !s.Busy })
		return r, a
	}
	for name, c := range map[string]struct {
		f    func(r *arfRig)
		want int
	}{
		"gałka":  {func(r *arfRig) { r.rg = 100 }, 100},
		"pasmo":  {func(r *arfRig) { r.st.FA = 28500000 }, 230},
		"DATA-U": {func(r *arfRig) { r.st.MD = "C" }, 230},
	} {
		t.Run(name, func(t *testing.T) {
			r, a := on(t)
			r.change(c.f)
			arfWait(t, "wyłączone", func() bool { return a.State() == nil })
			if r.gain() != c.want {
				t.Fatalf("RF %d, oczekiwano %d", r.gain(), c.want)
			}
		})
	}
	t.Run("moduł", func(t *testing.T) {
		r, a := on(t)
		setConfig(func(c *Config) { c.Modes.Active = "ft8" })
		arfWait(t, "wyłączone", func() bool { return a.State() == nil })
		if r.gain() != 230 {
			t.Fatalf("RF %d po włączeniu modułu", r.gain())
		}
	})
	t.Run("PTT i strojenie", func(t *testing.T) {
		r, a := on(t)
		g := r.gain()
		r.change(func(r *arfRig) { r.st.TX = 2 })
		time.Sleep(20 * time.Millisecond)
		r.change(func(r *arfRig) { r.st.TX, r.st.FA = 0, 7150000 })
		time.Sleep(20 * time.Millisecond)
		if a.State() == nil || r.gain() != g {
			t.Fatal("PTT i strojenie w paśmie nie wyłączają Auto RF")
		}
	})
}
