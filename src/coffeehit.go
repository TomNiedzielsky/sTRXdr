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
	return sendHit(hitURL, "coffee:"+place)
}

// sendHit: jedno anonimowe zgłoszenie do licznika strony (kawa, wersja z poprawkami: fixhit.go); wyłącznik statystyk blokuje.
func sendHit(url, body string) bool {
	if getConfig().Stats.Off {
		return false
	}
	resp, err := statsCl.Post(url, "text/plain", strings.NewReader(body))
	if err != nil {
		return false
	}
	resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		log.Printf("licznik strony (%s): HTTP %d", body, resp.StatusCode)
		return false
	}
	return true
}
