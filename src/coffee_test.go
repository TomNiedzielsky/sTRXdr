// SPDX-License-Identifier: GPL-3.0-only
package main

import "testing"

func TestCoffeeURLOK(t *testing.T) {
	// po polsku buycoffee.to (BLIK), inne języki buymeacoffee.com – oba dozwolone, otwierany stały adres
	ok := map[string]string{
		"https://buymeacoffee.com/strxdr": "https://buymeacoffee.com/strxdr", "https://buymeacoffee.com/strxdr/": "https://buymeacoffee.com/strxdr",
		"https://buycoffee.to/sq9tn": "https://buycoffee.to/sq9tn", "https://buycoffee.to/sq9tn/": "https://buycoffee.to/sq9tn",
	}
	for in, want := range ok {
		if got := coffeeURL(in); got != want {
			t.Fatalf("%s → %q, chcę %q", in, got, want)
		}
	}
	for _, u := range []string{"http://buymeacoffee.com/strxdr", "http://buycoffee.to/sq9tn", "https://buycoffee.to/strxdr", "https://buymeacoffee.com/sq9tn", "https://evil.example/sq9tn", "https://buymeacoffee.com/other", "https://buymeacoffee.com.evil/strxdr", "https://buycoffee.to.evil/sq9tn", ""} {
		if coffeeURLOK(u) {
			t.Fatalf("wpuszczono: %s", u)
		}
	}
}

func TestDriverURLsIncludeLibFT4222Zip(t *testing.T) {
	want := []string{
		"https://ftdichip.com/wp-content/uploads/2025/06/LibFT4222-v1.4.8.zip",
		"https://ftdichip.com/products/ft4222h/#tab-downloads_tab",
		"https://ftdichip.com/drivers/d2xx-drivers/",
	}
	have := map[string]bool{}
	for _, u := range driverURLs {
		have[u] = true
	}
	for _, w := range want {
		if !have[w] {
			t.Errorf("brak dozwolonego adresu sterownika: %s", w)
		}
	}
}

// ekran PIN telefonu (login.html) wczytuje supporters.js przed zalogowaniem – link kawy wg języka
func TestSupportersPublic(t *testing.T) {
	if !publicPath("/supporters.js") {
		t.Fatal("supporters.js musi być dostępny bez PIN-u")
	}
}
