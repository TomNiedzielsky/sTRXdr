// SPDX-License-Identifier: GPL-3.0-only
package main

import "testing"

func TestCoffeeURLOK(t *testing.T) {
	if !coffeeURLOK("https://buymeacoffee.com/strxdr") || !coffeeURLOK("https://buymeacoffee.com/strxdr/") {
		t.Fatal("dozwolony adres odrzucony")
	}
	for _, u := range []string{"http://buymeacoffee.com/strxdr", "https://buycoffee.to/sq9tn", "https://evil.example/sq9tn", "https://buymeacoffee.com/other", "https://buymeacoffee.com.evil/strxdr", ""} {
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
