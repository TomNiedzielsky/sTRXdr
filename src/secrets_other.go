// SPDX-License-Identifier: GPL-3.0-only
//go:build !windows

package main

// Poza Windows (testy) brak DPAPI: wartości zostają jawne (plik 0600).
func sysProtect(b []byte) ([]byte, error)   { return nil, nil }
func sysUnprotect(b []byte) ([]byte, error) { return b, nil }
func dpapiAvailable() bool                  { return false }
