// SPDX-License-Identifier: GPL-3.0-only
//go:build windows || ((linux || darwin) && cgo)

// Awaria 3.3.1 (22.12): błąd w odbiorze widma wyłączał cały program; pamięć dla biblioteki FTDI (ft4222.go).
package main

import (
	"runtime"
	"testing"
)

func TestScopeGuard(t *testing.T) {
	var p *ftIO
	if !scopeGuard(func() bool { return p.buf[0] == 1 }) {
		t.Fatal("po awarii odbioru widmo ma być otwarte od nowa")
	}
	for _, v := range []bool{true, false} {
		if scopeGuard(func() bool { return v }) != v {
			t.Fatal("bez awarii wynik pętli bez zmian")
		}
	}
}

// Pamięć oddana bibliotece FTDI nie może wrócić do programu – także po zamknięciu urządzenia.
func TestFtIOKept(t *testing.T) {
	freed := make(chan struct{}, 1)
	io := newFtIO()
	runtime.SetFinalizer(io, func(*ftIO) { freed <- struct{}{} })
	a := newFtIO()
	if a == io {
		t.Fatal("każde otwarcie ma mieć własną pamięć")
	}
	io = nil
	for range 5 {
		runtime.GC()
	}
	select {
	case <-freed:
		t.Fatal("pamięć po zamknięciu została zwolniona")
	default:
	}
}
