// SPDX-License-Identifier: GPL-3.0-only
//
// 3.1.0: okno Chrome pozwala programowi otworzyć zapamiętane okna modułów przy starcie (bez blokady wyskakujących okien).
package main

import (
	"slices"
	"testing"
)

func TestBrowserArgsPopups(t *testing.T) {
	a := browserArgs("http://127.0.0.1:8712/", "/tmp/prof")
	for _, want := range []string{"--app=http://127.0.0.1:8712/", "--user-data-dir=/tmp/prof", "--disable-popup-blocking",
		"--autoplay-policy=no-user-gesture-required"} {
		if !slices.Contains(a, want) {
			t.Errorf("brak %q w %v", want, a)
		}
	}
}
