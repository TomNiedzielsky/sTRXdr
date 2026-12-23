// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

// TestSerialOverlappedNaStercie: struktura Overlapped, do której Windows zapisuje wynik po czasie, nie może leżeć na
// stosie gorutyny (awarie 22 i 23.12.2026). Pytamy kompilator Go, gdzie ją umieścił w wersji dla Windows.
func TestSerialOverlappedNaStercie(t *testing.T) {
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
	if !heap {
		t.Errorf("kompilator nie potwierdził Overlapped na stercie:\n%s", out)
	}
}
