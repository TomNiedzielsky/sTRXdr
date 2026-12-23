// SPDX-License-Identifier: GPL-3.0-only
//
// „Uruchamiaj razem z systemem” (prośba Tomka 23.12): przełącznik w Ustawienia → Wersja, domyślnie wyłączony.
// Jedyne źródło prawdy to wpis w systemie: rejestr Windows (autostart_windows.go) albo plik startowy na Linuksie i macOS
// (autostart_file.go) – program nie trzyma własnej kopii. Drugie uruchomienie programu i tak tylko pokazuje okno (main.go).
package main

// Zmienne: w testach podmieniane.
var (
	autostartGet = sysAutostartGet
	autostartSet = sysAutostartSet
)
