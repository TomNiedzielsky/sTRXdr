// SPDX-License-Identifier: GPL-3.0-only
// Spójność dokumentacji: README i instrukcje mają numer ostatniej wersji publicznej (strona/latest.json),
// a README nie wymienia wersji, której jeszcze nie wydano.
package main

import (
	"encoding/json"
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestDokumentyWersja(t *testing.T) {
	read := func(f string) string {
		b, err := os.ReadFile("../" + f)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	var pub struct{ Version string }
	if err := json.Unmarshal([]byte(read("strona/latest.json")), &pub); err != nil || pub.Version == "" {
		t.Fatalf("strona/latest.json: wersja %q, błąd %v", pub.Version, err)
	}
	for f, want := range map[string]string{
		"README.md":             "\nVersion " + pub.Version + " ",
		"README-PL.md":          "\nWersja " + pub.Version + " ",
		"docs/INSTRUKCJA-PL.md": "# sTRXdr " + pub.Version + " ",
		"docs/INSTRUKCJA-EN.md": "# sTRXdr " + pub.Version + " ",
	} {
		if !strings.Contains(read(f), want) {
			t.Errorf("%s: brak %q – numer ma być taki jak w strona/latest.json", f, strings.TrimSpace(want))
		}
	}
	for _, f := range []string{"README.md", "README-PL.md"} {
		for _, v := range regexp.MustCompile(`\b\d+\.\d+\.\d+\b`).FindAllString(read(f), -1) {
			if semverNewer(v, pub.Version) {
				t.Errorf("%s wymienia wersję %s, a publiczna to %s", f, v, pub.Version)
			}
		}
	}
}
