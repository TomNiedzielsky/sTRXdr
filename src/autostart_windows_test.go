// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"testing"

	"golang.org/x/sys/windows/registry"
)

// Prawdziwy rejestr bieżącego użytkownika; wpis testowy wskazuje program testowy, a na końcu wraca poprzedni.
func TestAutostartRegistry(t *testing.T) {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, runKey, registry.ALL_ACCESS)
	if err != nil {
		t.Fatal(err)
	}
	defer k.Close()
	if old, _, err := k.GetStringValue(runName); err == nil {
		defer k.SetStringValue(runName, old)
	}
	is := func(want bool, what string) {
		t.Helper()
		if on := sysAutostartGet(); on != want {
			t.Fatalf("%s: on=%v", what, on)
		}
	}
	set := func(on bool) {
		t.Helper()
		if err := sysAutostartSet(on); err != nil {
			t.Fatal(err)
		}
	}
	set(false)
	is(false, "wyłączone")
	set(false) // drugi raz bez błędu
	set(true)
	is(true, "włączone")
	a, _, err := registry.CreateKey(registry.CURRENT_USER, approvedKey, registry.ALL_ACCESS)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	a.SetBinaryValue(runName, []byte{3, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0})
	is(false, "wyłączone w Menedżerze zadań")
	set(true)
	is(true, "włączone ponownie")
	k.SetStringValue(runName, `"C:\inny\sTRXdr.exe"`)
	is(false, "wpis innej kopii programu")
	set(false)
	is(false, "po wyłączeniu")
}
