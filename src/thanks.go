// SPDX-License-Identifier: GPL-3.0-only
// Słowo od autora z pytaniem o kawę (okienko: web/thanks.js). Decyzja Tomka 22.12.2026: samo pokazuje się w każdej
// nieparzystej wersji (3.3, 3.5, 3.7…), w parzystych nigdy. „Tak” / „Nie” = spokój do następnej nieparzystej wersji.
package main

import (
	"strconv"
	"strings"
)

// verSeries: „3.3.1” → „3.3” i czy drugi numer jest nieparzysty.
func verSeries(v string) (series string, odd bool) {
	p := strings.Split(v, ".")
	if len(p) < 2 {
		return v, false
	}
	n, err := strconv.Atoi(p[1])
	return p[0] + "." + p[1], err == nil && n%2 == 1
}

// thanksKey: co zapisać po odpowiedzi w wersji v (zwykle X.Y). Wyjątek (decyzja Tomka 23.12.2026): świąteczna 3.3.5 pyta
// jeszcze raz także tych, którzy odpowiedzieli w 3.3.0 (mają zapisane „3.3”).
func thanksKey(v string) (key string, odd bool) {
	key, odd = verSeries(v)
	if key == "3.3" {
		key = "3.3.5"
	}
	return key, odd
}

// thanksAsk: czy pokazać okienko w wersji v; answered = thanksKey wersji, w której użytkownik ostatnio odpowiedział.
func thanksAsk(v, answered string) bool {
	k, odd := thanksKey(v)
	return odd && k != answered
}
