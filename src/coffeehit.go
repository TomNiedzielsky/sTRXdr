// SPDX-License-Identifier: GPL-3.0-only
// coffeehit.go: anonimowy licznik kliknięć w kawę (3.3.0, prośba Tomka 22.12.2026). Wysyła na stronę programu tylko
// „kliknięto kawę” i miejsce (okno, program, telefon) – bez numeru instalacji. Ten sam wyłącznik co statystyki (stats.go).
package main

import (
	"log"
	"strings"
)

var hitURL = "https://strxdr.netlify.app/api/hit" // podmieniane w testach

// coffeeHit: true po przyjęciu przez stronę. Brak sieci = klik przepada (nie ponawiamy).
func coffeeHit(place string) bool {
	switch place {
	case "okno", "program", "telefon":
	default:
		return false
	}
	if getConfig().Stats.Off {
		return false
	}
	resp, err := statsCl.Post(hitURL, "text/plain", strings.NewReader("coffee:"+place))
	if err != nil {
		return false
	}
	resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		log.Printf("licznik kawy: HTTP %d", resp.StatusCode)
		return false
	}
	return true
}
