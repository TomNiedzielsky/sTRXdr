// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"testing"
	"time"
)

// suwak: ustawienie -> stary odczyt z kolejki -> wartość zostaje; po oknie odczyt radia znów obowiązuje
func TestSetGuardSliderStays(t *testing.T) {
	c := &Cat{ans: map[string]string{"MG": "MG030"}, ansAt: map[string]time.Time{}, setAt: map[string]time.Time{}}
	c.mu.Lock()
	c.ans["MG"] = "MG070" // to samo co Set (optymistycznie)
	c.setAt["MG"] = time.Now()
	c.mu.Unlock()
	c.handle("MG030") // spóźniona odpowiedź na odczyt sprzed ustawienia
	if c.ans["MG"] != "MG070" {
		t.Fatalf("stary odczyt cofnął suwak: %s", c.ans["MG"])
	}
	c.handle("MG070") // radio potwierdza
	if c.ans["MG"] != "MG070" {
		t.Fatal(c.ans["MG"])
	}
	c.setAt["MG"] = time.Now().Add(-3 * time.Second)
	c.handle("MG055") // po oknie – zmiana z gałki radia ma być widoczna
	if c.ans["MG"] != "MG055" {
		t.Fatalf("zmiana z radia nie widoczna: %s", c.ans["MG"])
	}
	// EQ (menu EX): to samo
	c.ans["EX030303"] = "EX030303+05"
	c.setAt["EX030303"] = time.Now()
	c.handle("EX030303-03")
	if c.ans["EX030303"] != "EX030303+05" {
		t.Fatal("EQ cofnięty")
	}
}
