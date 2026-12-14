// SPDX-License-Identifier: GPL-3.0-only
//go:build windows

package main

import (
	"reflect"

	"go.bug.st/serial"
	"golang.org/x/sys/windows"
)

// escapeRTS: dodatkowo EscapeCommFunction(SETRTS/CLRRTS) na uchwycie portu. go.bug.st/serial ustawia RTS tylko przez
// SetCommState (DCB); sterowniki VCP (CP210x) potrafią wtedy nie wysłać żądania USB do mostka, więc linia nie zmienia stanu.
// Uchwyt jest polem prywatnym biblioteki – odczyt przez reflect (bez zapisu). Zwraca opis do dziennika diagnostycznego.
func escapeRTS(p serial.Port, on bool) string {
	v := reflect.ValueOf(p)
	if v.Kind() != reflect.Ptr || v.IsNil() {
		return "escape: brak uchwytu"
	}
	f := v.Elem().FieldByName("handle")
	if !f.IsValid() || f.Kind() != reflect.Uintptr {
		return "escape: brak pola handle"
	}
	h := windows.Handle(f.Uint())
	if h == 0 {
		return "escape: uchwyt 0"
	}
	fn := uint32(windows.CLRRTS)
	if on {
		fn = windows.SETRTS
	}
	if err := windows.EscapeCommFunction(h, fn); err != nil {
		return "EscapeCommFunction: " + err.Error()
	}
	return "EscapeCommFunction ok"
}
