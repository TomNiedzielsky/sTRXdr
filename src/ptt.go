// SPDX-License-Identifier: GPL-3.0-only
//
// Kontroler PTT – jedyne miejsce, które może kluczować nadajnik (TX1;/TX0; przez Rig.Key).
// Zasady (../ARCHITEKTURA.md, rozdz. 12): PTT tylko przytrzymaniem (klient musi co ~150 ms wysyłać „beat”),
// watchdog: brak beatu > BeatTimeout, rozłączenie klienta, przekroczenie limitu czasu albo błąd => TX0.
// Jedna sesja TX naraz. Nadawanie wyłączone, dopóki użytkownik nie włączy go w ustawieniach.
package main

import (
	"errors"
	"log"
	"sync"
	"sync/atomic"
	"time"
)

type PTTState struct {
	On       bool   `json:"on"`
	Owner    string `json:"owner"`
	Kind     string `json:"kind"` // local | remote | keyer
	Since    int64  `json:"since"`
	MaxSec   int    `json:"maxSec"`
	Reason   string `json:"reason"` // powód ostatniego wyłączenia
	Enabled  bool   `json:"enabled"`
	RemoteTX bool   `json:"remoteTx"`
}

type PTT struct {
	mu       sync.Mutex
	st       PTTState
	lastBeat time.Time
	since    time.Time
	// hooks: powiązania z resztą programu (kluczowanie, zegar, ustawienia). Podmieniane całą migawką
	// (Configure), czytane bez blokady – watchdog (Run) i klienci nie ścigają się z ich ustawianiem.
	hooks atomic.Pointer[PTTHooks]

	// snap: migawka stanu dla State() – odczyt bez blokady. p.mu bywa trzymane w trakcie zapisu TX0/TX1 do portu
	// (Key), a State() woła migawka okna co 250 ms; zawieszony zapis do portu nie może zamrozić okna.
	snap atomic.Pointer[PTTState]
}

// publish: odśwież migawkę (wołać z trzymanym p.mu po każdej zmianie p.st).
func (p *PTT) publish() {
	s := p.st
	p.snap.Store(&s)
}

var (
	errTXDisabled = errors.New("nadawanie jest wyłączone (Ustawienia → Nadawanie)")
	errTXRemote   = errors.New("nadawanie z telefonu nie jest dozwolone (Ustawienia → Zdalny dostęp)")
	errTXBusyPTT  = errors.New("nadaje już inna sesja")
	errNoKey      = errors.New("brak radia do kluczowania")
)

// PTTHooks: zależności kontrolera PTT (ustawiane przy starcie przez Configure).
type PTTHooks struct {
	Key         func(on bool) error
	Now         func() time.Time
	BeatTimeout time.Duration
	Settings    func() (enabled bool, maxSec int, remoteTX bool)
	OnChange    func(PTTState)
}

func NewPTT() *PTT {
	p := &PTT{}
	p.hooks.Store(&PTTHooks{Now: time.Now, BeatTimeout: 700 * time.Millisecond})
	return p
}

// h: bieżąca migawka powiązań (niezmienna – zmiana tylko przez Configure).
func (p *PTT) h() *PTTHooks { return p.hooks.Load() }

// Configure: atomowa zmiana powiązań; zwraca poprzednie (do przywrócenia przez SetHooks).
func (p *PTT) Configure(f func(h *PTTHooks)) PTTHooks {
	for {
		old := p.hooks.Load()
		n := *old
		f(&n)
		if p.hooks.CompareAndSwap(old, &n) {
			return *old
		}
	}
}

// SetHooks: przywrócenie powiązań zwróconych przez Configure.
func (p *PTT) SetHooks(h PTTHooks) { p.hooks.Store(&h) }

// settings: (nadawanie włączone, limit s, TX z telefonu); bez ustawień – wartości bezpieczne domyślne.
func (p *PTT) settings() (bool, int, bool) {
	if s := p.h().Settings; s != nil {
		return s()
	}
	return true, 180, false
}

func (p *PTT) State() PTTState {
	var s PTTState
	if sp := p.snap.Load(); sp != nil {
		s = *sp
	}
	if p.h().Settings != nil {
		s.Enabled, s.MaxSec, s.RemoteTX = p.settings()
	}
	return s
}

func (p *PTT) notify() {
	if f := p.h().OnChange; f != nil {
		go f(p.State())
	}
}

// Press: wciśnięcie PTT przez klienta (kind: local / remote / keyer).
func (p *PTT) Press(owner, kind string) error {
	enabled, _, remoteTX := p.settings()
	h := p.h()
	if !enabled {
		return errTXDisabled
	}
	if kind == "remote" && !remoteTX {
		return errTXRemote
	}
	p.mu.Lock()
	if p.st.On {
		same := p.st.Owner == owner
		if same {
			p.lastBeat = p.h().Now()
		}
		p.mu.Unlock()
		if same {
			return nil
		}
		return errTXBusyPTT
	}
	if h.Key == nil {
		p.mu.Unlock()
		return errNoKey
	}
	p.mu.Unlock()
	ensureDigitalPL0() // przed TX1, żeby PROC 1 zdążył wyjść
	p.mu.Lock()
	if p.st.On {
		p.mu.Unlock()
		return errTXBusyPTT
	}
	if err := h.Key(true); err != nil {
		h.Key(false)
		p.mu.Unlock()
		return err
	}
	now := p.h().Now()
	p.st.On, p.st.Owner, p.st.Kind, p.st.Reason = true, owner, kind, ""
	p.since, p.lastBeat = now, now
	p.st.Since = now.UnixMilli()
	p.publish()
	p.mu.Unlock()
	log.Printf("PTT ON (%s, %s)", kind, owner)
	p.notify()
	return nil
}

func (p *PTT) Beat(owner string) {
	p.mu.Lock()
	if p.st.On && p.st.Owner == owner {
		p.lastBeat = p.h().Now()
	}
	p.mu.Unlock()
}

func (p *PTT) offLocked(reason string) {
	if k := p.h().Key; k != nil {
		if err := k(false); err != nil {
			log.Printf("PTT: błąd TX0: %v", err)
		}
	}
	if p.st.On {
		log.Printf("PTT OFF (%s) po %.1f s", reason, p.h().Now().Sub(p.since).Seconds())
	}
	p.st.On, p.st.Owner, p.st.Kind, p.st.Reason = false, "", "", reason
	p.publish()
}

// Release: puszczenie przez właściciela.
func (p *PTT) Release(owner, reason string) {
	p.mu.Lock()
	if !p.st.On || p.st.Owner != owner {
		p.mu.Unlock()
		return
	}
	p.offLocked(reason)
	p.mu.Unlock()
	ensureDigitalPL0()
	p.notify()
}

// Gone: klient się rozłączył.
func (p *PTT) Gone(owner string) { p.Release(owner, "rozłączenie") }

// ForceOff: zawsze wysyła TX0 (także gdy program myśli, że nie nadaje).
func (p *PTT) ForceOff(reason string) {
	p.mu.Lock()
	was := p.st.On
	p.offLocked(reason)
	p.mu.Unlock()
	if was {
		p.notify()
	}
	ensureDigitalPL0()
}

// beatLimitLocked: zdalny klient (telefon/laptop przez słabe łącze) ma dłuższy margines (1,5 s),
// ale nigdy mniej niż BeatTimeout; FT8/keyer i lokalny – BeatTimeout.
func (p *PTT) beatLimitLocked() time.Duration {
	bt := p.h().BeatTimeout
	if p.st.Kind == "remote" && bt < 1500*time.Millisecond && bt >= 700*time.Millisecond {
		return 1500 * time.Millisecond
	}
	return bt
}

// Tick: krok watchdoga (wywoływany co ~50 ms).
func (p *PTT) Tick() {
	_, maxSec, _ := p.settings()
	p.mu.Lock()
	if !p.st.On {
		p.mu.Unlock()
		return
	}
	now := p.h().Now()
	reason := ""
	switch {
	case now.Sub(p.lastBeat) > p.beatLimitLocked():
		reason = "watchdog: brak sygnału trzymania PTT"
	case now.Sub(p.since) > time.Duration(maxSec)*time.Second:
		reason = "limit czasu nadawania"
	}
	if reason != "" {
		p.offLocked(reason)
	}
	p.mu.Unlock()
	if reason != "" {
		p.notify()
	}
}

func (p *PTT) Run(stop <-chan struct{}) {
	t := time.NewTicker(50 * time.Millisecond)
	defer t.Stop()
	for {
		select {
		case <-stop:
			return
		case <-t.C:
			p.Tick()
		}
	}
}
