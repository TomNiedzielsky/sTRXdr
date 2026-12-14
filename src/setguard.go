// SPDX-License-Identifier: GPL-3.0-only
//
// 1.1.0: ochrona przed „cofaniem” suwaków. Program ustawia np. MG050; a odpytywanie wysłało chwilę
// wcześniej MG; – radio odpowiada starą wartością PO ustawieniu. Bez ochrony ta stara odpowiedź
// nadpisywała nową wartość w pamięci programu i suwak/wykres wracał. W oknie staleSetWin po ustawieniu
// odpowiedź różna od ustawionej wartości jest traktowana jako nieaktualna; kolejny odczyt (po oknie)
// pokazuje to, co radio naprawdę ma.
package main

import "time"

const staleSetWin = 2500 * time.Millisecond

func staleAnswer(setAt map[string]time.Time, k, ans, cur string, now time.Time) bool {
	if setAt == nil {
		return false
	}
	t, ok := setAt[k]
	if !ok || now.Sub(t) > staleSetWin {
		return false
	}
	return ans != cur
}
