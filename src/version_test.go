// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"os"
	"strings"
	"testing"
)

// 1.0.10: wersja ma jedno źródło (main.go); build.sh przepisuje ją do zasobów exe.
func TestVersionSingleSource(t *testing.T) {
	b, err := os.ReadFile("winres/sTRXdr.rc")
	if err != nil {
		t.Skip(err)
	}
	if !strings.Contains(string(b), `"FileVersion", "`+Version+`"`) {
		t.Fatalf("winres/sTRXdr.rc nie ma wersji %s – uruchom build.sh", Version)
	}
	if buildDate() == "" {
		t.Fatal("brak daty zbudowania")
	}
}
