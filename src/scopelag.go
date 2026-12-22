// SPDX-License-Identifier: GPL-3.0-only
//
// Spóźnione widmo FT-710 (zgłoszenie Tomka 22.12): po minimalizacji okna ramki przez FT4222 potrafią iść stale 1–2 s
// za radiem (kolejka USB), choć CAT jest na bieżąco; pomaga ponowne otwarcie układu. scopeLag mierzy opóźnienie:
// ile po zmianie VFO-A w CAT ta sama częstotliwość pojawia się w ramce widma. readLoop (ft4222.go) otwiera wtedy
// FT4222 od nowa.
package main

import "time"

const (
	scopeLagMin  = 800 * time.Millisecond // zdrowe widmo zgadza się z CAT w ułamku sekundy
	scopeLagMax  = 5 * time.Second        // dłużej = nie kolejka, tylko np. stałe przesunięcie VFO w ramce
	scopeLagGap  = 500 * time.Millisecond // przerwa w ramkach (nadawanie, zawieszenie) unieważnia pomiar
	scopeLagRest = time.Minute            // nie częściej niż raz na minutę
)

type scopeLag struct {
	fa      uint32    // ostatnia VFO-A z CAT
	moved   time.Time // kiedy się zmieniła; zero = pomiar zakończony
	frameAt time.Time // poprzednia ramka
	fixed   time.Time // ostatnie wykrycie
}

// late: wołane przy każdej ramce; opóźnienie, gdy widmo trzeba otworzyć od nowa, inaczej 0. ok = CAT działa i radio nie nadaje.
func (l *scopeLag) late(frameVFO, fa uint32, ok bool, now time.Time) time.Duration {
	gap := now.Sub(l.frameAt) > scopeLagGap
	l.frameAt = now
	if !ok || fa == 0 || gap || l.fa == 0 {
		l.fa, l.moved = fa, time.Time{}
		return 0
	}
	if fa != l.fa {
		l.fa, l.moved = fa, now
	}
	if l.moved.IsZero() || frameVFO != fa {
		return 0
	}
	d := now.Sub(l.moved)
	l.moved = time.Time{}
	if d < scopeLagMin || d > scopeLagMax || now.Sub(l.fixed) < scopeLagRest {
		return 0
	}
	l.fixed = now
	return d
}
