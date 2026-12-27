// SPDX-License-Identifier: GPL-3.0-only
// Nazwy wirtualnych portów (socat) dla testów z udawanym radiem.
package main

import (
	"path/filepath"
	"testing"
)

// ptyPaths: osobne nazwy dla każdego testu. Stałe nazwy w /tmp zostawały po poprzednim teście i mogły wskazywać port
// innego testu działającego obok – udawane radio dostawało wtedy cudze polecenia, a testy raz przechodziły, raz nie.
func ptyPaths(t *testing.T) (a, b string) {
	d := t.TempDir()
	return filepath.Join(d, "a"), filepath.Join(d, "b")
}
