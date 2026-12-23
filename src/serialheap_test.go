// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

// TestSerialOverlappedNaStercie: struktura Overlapped i bufor danych, do których Windows zapisuje wynik po czasie, nie mogą leżeć na
// stosie gorutyny (awarie 22 i 23.12.2026). Pytamy kompilator Go, gdzie je umieścił w wersji dla Windows.
func TestSerialOverlappedNaStercie(t *testing.T) {
	// otwarcie pliku: „go test” nie bierze wtedy starego wyniku z pamięci po zmianie biblioteki
	if _, err := os.ReadFile("third_party/serial/serial_windows.go"); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "build", "-gcflags=go.bug.st/serial=-m", "go.bug.st/serial")
	cmd.Env = append(os.Environ(), "GOOS=windows", "GOARCH=amd64", "CGO_ENABLED=0")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("budowa biblioteki portu COM dla Windows: %v\n%s", err, out)
	}
	heap := false
	for _, l := range strings.Split(string(out), "\n") {
		if !strings.Contains(l, "windows.Overlapped{") {
			continue
		}
		if strings.Contains(l, "does not escape") {
			t.Errorf("Overlapped na stosie: %s", l)
		}
		heap = heap || strings.Contains(l, "escapes to heap")
	}
	// bufor p w Read i Write: „leaking param: p” = u wołającego zawsze na stercie
	leak := 0
	for _, l := range strings.Split(string(out), "\n") {
		if strings.Contains(l, "serial_windows.go") && strings.HasSuffix(l, "leaking param: p") {
			leak++
		}
	}
	if leak != 3 { // Read, Write, naSterte
		t.Errorf("bufor danych może leżeć na stosie (leaking param: p ×%d, ma być 3)", leak)
	}
	if !heap {
		t.Errorf("kompilator nie potwierdził Overlapped na stercie:\n%s", out)
	}
}
