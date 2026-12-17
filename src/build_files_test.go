// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func readRepo(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.FromSlash(p))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// 3.0.5: instalator nazywa się tak, jak oczekują strona i latest.json (sTRXdr-X.Y.Z-setup.exe).
func TestInstallerNameMatchesSite(t *testing.T) {
	nsi, pak := readRepo(t, "../instalator/sTRXdr.nsi"), readRepo(t, "pakuj.sh")
	if !strings.Contains(nsi, `OutFile "..\paczka\sTRXdr-${VER}-setup.exe"`) || strings.Contains(nsi, "instalator.exe") {
		t.Error("sTRXdr.nsi: instalator ma się nazywać sTRXdr-${VER}-setup.exe")
	}
	if !strings.Contains(pak, "OUT=../paczka/sTRXdr-$V-setup.exe") || strings.Contains(pak, "instalator.exe") {
		t.Error("pakuj.sh: instalator ma się nazywać sTRXdr-$V-setup.exe")
	}
	if !strings.Contains(readRepo(t, "../strona/latest.json"), "-setup.exe") {
		t.Error("latest.json: instalator Windows -setup.exe")
	}
}

// 3.0.5: licencje leżą w katalogu głównym repozytorium – skrypty budowania biorą je stamtąd (bez ręcznego kopiowania).
func TestBuildScriptsLicensePaths(t *testing.T) {
	for _, f := range []string{"build-linux.sh", "build-mac.sh", "pakuj.sh"} {
		s := readRepo(t, f)
		if !strings.Contains(s, "../LICENSE") || !strings.Contains(s, "../licencje") {
			t.Errorf("%s: licencje z ../LICENSE i ../licencje", f)
		}
	}
	for _, p := range []string{"../LICENSE", "../licencje/CZYTAJ-LICENCJE.txt"} {
		if _, err := os.Stat(p); err != nil {
			t.Error(err)
		}
	}
}

// 3.0.5: programy SDR dołączone do instalatora (GPL/LGPL) – w licencjach ich opis, źródła i teksty licencji.
func TestSDRLicensesBundled(t *testing.T) {
	s := readRepo(t, "../licencje/SDR-programy.txt")
	for _, w := range []string{"rtl_tcp", "Zadig", "rsp_tcp", "libpthread", "GPL-2.0", "GPL-3.0", "LGPL", "https://"} {
		if !strings.Contains(s, w) {
			t.Errorf("SDR-programy.txt: brak %q", w)
		}
	}
	for _, f := range []string{"GPL-2.0.txt", "LGPL-2.1.txt"} {
		if !strings.Contains(readRepo(t, "../licencje/"+f), "GNU") {
			t.Errorf("brak tekstu licencji %s", f)
		}
	}
}
