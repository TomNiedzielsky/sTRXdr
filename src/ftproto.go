// SPDX-License-Identifier: GPL-3.0-only
//
// ftproto.go: parametry FT8 / FT4 dla wspólnego silnika (ft8engine.go). 3.2.0: moduł FT4 = ten sam automat
// (sekwencja, log, Auto TX, watchdogi), inne sloty (7,5 s), dekoder i sygnał. Slot to nadal liczba całkowitych
// sekund unix (początek slotu zaokrąglony w dół: FT4 ma sloty x:00, x:07.5 → 0 i 7) – wartości są różne dla
// każdego slotu, a slotIdx odtwarza numer slotu.
package main

import (
	"time"

	"sq9tn/strxdr/ft8"
)

type ftProto struct {
	Name   string        // „FT8” / „FT4” (log, komunikaty)
	Mode   string        // moduł: "ft8" / "ft4"
	Per    time.Duration // długość slotu
	Early  int           // próbek 16 kHz od początku slotu do wczesnego dekodu
	Late   time.Duration // późny start: zmiana wiadomości w tym czasie od początku mojego slotu → nadaj od razu
	TxLen  time.Duration // czas trwania emisji (do zgaszenia „NADAJE”)
	Decode func([]float32) []ft8.Decode
	Tones  func(string) ([]byte, error)
	Synth  func([]byte, float64, int) []float32
}

var protoFT8 = &ftProto{Name: "FT8", Mode: "ft8", Per: 15 * time.Second, Early: ft8EarlySamples, Late: ft8LateStart,
	TxLen: 14 * time.Second, Decode: ft8.DecodeSlot, Tones: ft8.Tones, Synth: ft8.Synth}

// FT4: sygnał 0,5 s + 105×48 ms ≈ 5,54 s od początku slotu → wczesny dekod przy 6,0 s, decyzja TX 0,4 s przed slotem.
var protoFT4 = &ftProto{Name: "FT4", Mode: "ft4", Per: 7500 * time.Millisecond, Early: 16000 * 6, Late: time.Second,
	TxLen: 6 * time.Second, Decode: ft8.DecodeFT4, Tones: ft8.Tones4, Synth: ft8.Synth4}

// protoOf: parametry dla modułu ("ft4" → FT4, reszta → FT8).
func protoOf(mode string) *ftProto {
	if mode == "ft4" {
		return protoFT4
	}
	return protoFT8
}

// isFTMode: moduł obsługiwany przez silnik FT8/FT4.
func isFTMode(mode string) bool { return mode == "ft8" || mode == "ft4" }

// pr: bieżący protokół silnika (domyślnie FT8).
func (e *FT8Engine) pr() *ftProto {
	if p := e.proto.Load(); p != nil {
		return p
	}
	return protoFT8
}

// SetProto: wybór FT8/FT4 przed Start (ModeEnter). Zmiana protokołu czyści listę dekodów (FT8 i FT4 się nie mieszają).
func (e *FT8Engine) SetProto(mode string) {
	if old := e.proto.Swap(protoOf(mode)); old != nil && old != protoOf(mode) {
		e.mu.Lock()
		e.recent, e.seen, e.earlySlot = nil, nil, 0
		e.mu.Unlock()
	}
}

func (e *FT8Engine) perMs() int64 { return e.pr().Per.Milliseconds() }

// slotOf: slot (sekundy unix, w dół) zawierający chwilę t.
func (e *FT8Engine) slotOf(t time.Time) int64 {
	ms := t.UnixMilli()
	return (ms - ms%e.perMs()) / 1000
}

// slotIdx: numer slotu od epoki (FT8: slot/15).
func (e *FT8Engine) slotIdx(slot int64) int64 { p := e.perMs(); return (slot*1000 + p - 1) / p }

// slotStart: dokładny początek slotu.
func (e *FT8Engine) slotStart(slot int64) time.Time {
	return time.UnixMilli(e.slotIdx(slot) * e.perMs())
}

// odd: slot nieparzysty (FT8: (slot/15)%2 == 1).
func (e *FT8Engine) odd(slot int64) bool { return e.slotIdx(slot)%2 == 1 }

// slotN: próbek 16 kHz w pełnym slocie.
func (e *FT8Engine) slotN() int { return int(e.perMs() * 16) }
