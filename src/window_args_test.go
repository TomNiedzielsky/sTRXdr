// SPDX-License-Identifier: GPL-3.0-only
//
// 3.1.0: okno Chrome pozwala programowi otworzyć zapamiętane okna modułów przy starcie (bez blokady wyskakujących okien).
package main

import (
	"slices"
	"strings"
	"testing"
)

func TestBrowserArgsPopups(t *testing.T) {
	a := browserArgs("http://127.0.0.1:8712/", "/tmp/prof", nil)
	for _, want := range []string{"--app=http://127.0.0.1:8712/", "--user-data-dir=/tmp/prof", "--disable-popup-blocking",
		"--autoplay-policy=no-user-gesture-required"} {
		if !slices.Contains(a, want) {
			t.Errorf("brak %q w %v", want, a)
		}
	}
}

// Zgłoszenie Tomka 25.12.2026: program po starcie zawsze na monitorze nr 1. Miejsce okna idzie do Chrome w --window-position.
func TestBrowserArgsWindowPos(t *testing.T) {
	for ui, want := range map[string]string{
		`{"winMax":1,"winAt":[-241,-1112]}`: "-241,-1112", // drugi monitor nad pierwszym
		`{"winAt":[1960,40]}`:               "1960,40",
		`{"winAt":[0,0]}`:                   "0,0",
		`{"winAt":[-32000,-32000]}`:         "", // zminimalizowane
		`{"winAt":[5]}`:                     "",
		`{"winAt":"x"}`:                     "",
		`{"winMax":1}`:                      "",
		``:                                  "",
	} {
		got := ""
		for _, a := range browserArgs("http://127.0.0.1:8712/", "/tmp/prof", []byte(ui)) {
			if p, ok := strings.CutPrefix(a, "--window-position="); ok {
				got = p
			}
		}
		if got != want {
			t.Errorf("%s: %q, ma być %q", ui, got, want)
		}
	}
}
