// SPDX-License-Identifier: GPL-3.0-only
//
// Zgłoszenie SQ9PG (18.12.2026): IC-7300MK2 łączy się przez USB-C – w menu radia nie ma „CI-V USB Baud Rate”
// ani „CI-V USB Port Link/Unlink” (IC-7300MK2 CI-V Reference Guide: prędkość tylko dla gniazda [REMOTE]).
// Podpowiedzi dla MK2 nie mogą kazać ustawiać tego, czego w radiu nie ma.
package main

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestIC7300MK2Hints(t *testing.T) {
	bad := []string{"Baud Rate", "Unlink", "94h", "CP210"}
	for _, s := range append([]string{icScopeNoData("ic7300mk2")}, capsOf("ic7300mk2").Notes...) {
		for _, b := range bad {
			if strings.Contains(s, b) {
				t.Errorf("MK2: %q zawiera %q", s, b)
			}
		}
	}
	// IC-7300 i IC-7610 – bez zmian (te menu tam są)
	if !strings.Contains(icScopeNoData("ic7300"), "CI-V USB Baud Rate = 115200") {
		t.Error("IC-7300: komunikat zmieniony", icScopeNoData("ic7300"))
	}
	h, err := os.ReadFile("web/index.html")
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`data-i="catHintIC" data-radio="([^"]*)"`).FindSubmatch(h)
	if m == nil || strings.Contains(string(m[1]), "ic7300mk2") {
		t.Errorf("podpowiedź CAT IC-7300 pokazywana dla MK2: %q", m)
	}
	if !regexp.MustCompile(`data-i="catHintMK2" data-radio="ic7300mk2"`).Match(h) {
		t.Error("brak podpowiedzi CAT dla MK2")
	}
	js, _ := os.ReadFile("web/radio.js")
	if !strings.Contains(string(js), "d.scMk2") {
		t.Error("opis widma dla MK2 (scMk2) nie jest używany")
	}
}
