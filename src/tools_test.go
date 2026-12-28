// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"os"
	"regexp"
	"slices"
	"testing"
)

// Każdy adres z zakładki „Przydatne narzędzia” musi być na liście dozwolonych, inaczej przycisk nic nie otworzy.
func TestToolsURLs(t *testing.T) {
	b, err := os.ReadFile("web/tools.js")
	if err != nil {
		t.Fatal(err)
	}
	us := regexp.MustCompile(`"https://[^"]+"`).FindAllString(string(b), -1)
	if len(us) != 4 {
		t.Fatalf("adresów: %d", len(us))
	}
	for _, u := range us {
		if !slices.Contains(driverURLs, u[1:len(u)-1]) {
			t.Errorf("brak w driverURLs: %s", u)
		}
	}
}
