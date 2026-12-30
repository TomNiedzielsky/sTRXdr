// SPDX-License-Identifier: GPL-3.0-only
// Wersja z poprawkami, między wydaniami publicznymi (prośba Tomka 30.12): Ustawienia → Wersja → „Sprawdź wersję z poprawkami”.
// Osobny plik fixes.json (zapis jak latest.json) w stałym wydaniu „fixes” na GitHubie. Tylko po kliknięciu – program sam jej
// nie proponuje; pobranie, suma SHA-256 i instalator jak w updater.go. Spis tych wersji: docs/POPRAWKI.md. Test: updfix_test.go.
package main

import "strings"

var fixManifestURL = "https://github.com/TomNiedzielsky/sTRXdr/releases/download/fixes/fixes.json" // podmieniane w testach

// updCheckFix: jak updCheck, ale z wydania „fixes”. Brak pliku lub paczki dla tego systemu = kod „nofix”.
func updCheckFix() (updManifest, bool, error) {
	m, newer, err := updCheckAt(fixManifestURL)
	if updCode(err) == "net" {
		if strings.HasSuffix(err.Error(), "HTTP 404") {
			return m, false, updErrf("nofix", "nie ma teraz wersji z poprawkami")
		}
		return m, false, updErrf("netf", "GitHub: %v", err)
	}
	if err == nil && newer && m.pkgURL() == "" {
		return m, false, updErrf("nofix", "nie ma wersji z poprawkami dla tego systemu")
	}
	return m, newer, err
}
