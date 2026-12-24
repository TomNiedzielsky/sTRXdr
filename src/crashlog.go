// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"fmt"
	"os"
	"runtime/debug"
	"strings"
	"time"
)

// crashLogFile: plik pomocniczy na ślad awarii (panika, fatal error). Środowisko Go zapisuje go bezpośrednio do pliku
// (debug.SetCrashOutput wymaga *os.File), więc nie może iść wprost do dziennika. Program ma -H windowsgui
// (brak stderr), więc bez tego po awarii nie zostawał żaden ślad. Przy następnym starcie zawartość jest DOŁĄCZANA do
// wspólnego dziennika (mergeCrashLog) i plik jest czyszczony – użytkownik wysyła tylko sTRXdr-diag.txt.
// Ten sam plik jest zapasowym miejscem raportu zawieszenia, gdy sam dziennik stoi (hang.go, hangEmit).
const crashLogFile = "sTRXdr-crash.log"

const crashStartMark = "=== start "

// crashFallbackPath: ścieżka pliku pomocniczego ustawiona przez enableCrashLog.
var crashFallbackPath string

// enableCrashLog kieruje ślad awarii środowiska Go (stos wszystkich gorutyn) do pliku path
// (dopisywanie). Zwraca plik albo nil, gdy się nie udało – wtedy program działa jak dotąd.
func enableCrashLog(path, version string) *os.File {
	crashFallbackPath = path
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return nil
	}
	// Linia startowa: ślad awarii jest wtedy opisany wersją i czasem startu sesji, która padła.
	fmt.Fprintf(f, "%s%s sTRXdr %s\n", crashStartMark, time.Now().Format("2006-01-02 15:04:05"), version)
	if err := debug.SetCrashOutput(f, debug.CrashOptions{}); err != nil {
		f.Close()
		return nil
	}
	return f
}

// crashFallbackWrite: dopisz linie do pliku pomocniczego (awaryjnie, gdy dziennik nie odpowiada).
func crashFallbackWrite(lines []string) {
	if crashFallbackPath == "" {
		return
	}
	f, err := os.OpenFile(crashFallbackPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	fmt.Fprintf(f, "%s %s\n", time.Now().Format("2006-01-02 15:04:05"), strings.Join(lines, "\n"))
}

const crashMergeMaxLines = 3000

// mergeCrashLog dołącza do dziennika to, co poprzednie uruchomienie zostawiło w pliku pomocniczym (ślad awarii albo
// raport zawieszenia zapisany awaryjnie) i czyści plik. Zwraca liczbę dołączonych linii i wersję programu, która padła
// („” = nieznana); po aktualizacji to inna wersja niż działająca teraz.
func mergeCrashLog(path string) (int, string) {
	b, err := os.ReadFile(path)
	if err != nil || len(b) == 0 {
		return 0, ""
	}
	hdr := ""
	var body []string
	for _, l := range strings.Split(strings.ReplaceAll(string(b), "\r", ""), "\n") {
		if strings.HasPrefix(l, crashStartMark) {
			hdr = strings.TrimPrefix(l, "=== ")
			continue
		}
		body = append(body, l)
	}
	for len(body) > 0 && strings.TrimSpace(body[len(body)-1]) == "" {
		body = body[:len(body)-1]
	}
	if len(body) > 0 {
		if len(body) > crashMergeMaxLines {
			body = append(body[:crashMergeMaxLines], "… (obcięto)")
		}
		when := ""
		if st, err := os.Stat(path); err == nil {
			when = ", ostatni zapis " + st.ModTime().Format("2006-01-02 15:04:05")
		}
		blk := append([]string{fmt.Sprintf("=== ŚLAD AWARII / ZAWIESZENIA Z POPRZEDNIEGO URUCHOMIENIA (%s%s) ===", hdr, when)}, body...)
		diagBlock(append(blk, "=== koniec śladu z poprzedniego uruchomienia ==="))
	}
	os.Truncate(path, 0)
	_, ver, _ := strings.Cut(hdr, " sTRXdr ")
	return len(body), strings.TrimSpace(ver)
}
