// SPDX-License-Identifier: GPL-3.0-only
// Okno „Kula DX” zawsze na wierzchu (prośba Tomka 30.12): strona w przeglądarce tego nie potrafi, więc robi to program
// przez Windows. Na Linuksie i macOS niedostępne (config bez pola winTop, okno kuli nie pokazuje przełącznika).
package main

import "strings"

const winTopPrefix = "sTRXdr – " // tylko okna programu, nigdy obce

// winTop: ustawia albo zdejmuje „zawsze na wierzchu” oknu o tym tytule (zmienna: testy podmieniają).
var winTop = sysWinTop

func winTopOK(title string) bool {
	return strings.HasPrefix(title, winTopPrefix) && len(title) > len(winTopPrefix) && len(title) < 200
}
