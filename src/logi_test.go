// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"archive/zip"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRedactLog(t *testing.T) {
	s := redactLog("login user=foo pass=secret123 token=abcdef")
	if strings.Contains(s, "secret123") || strings.Contains(s, "abcdef") {
		t.Fatal(s)
	}
}

func TestPackLogs(t *testing.T) {
	resetDiag(t)
	AppLog("cat", "wysłano FA014074000;")
	AppLog("modules", "wejście ft8")
	p, err := packLogs()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(p); err != nil {
		t.Fatal(p, err)
	}
	if !strings.HasSuffix(p, ".zip") {
		t.Fatal(p)
	}
	// jeden log: AppLog trafia do sTRXdr-diag.txt, a paczka go zawiera
	b, err := os.ReadFile(diagPath())
	if err != nil || !strings.Contains(string(b), "wysłano FA014074000") {
		t.Fatalf("AppLog nie trafił do loga diag: %v", err)
	}
	if _, err := os.Stat(filepath.Join(logiDir(), "cat.log")); err == nil {
		t.Fatal("nie powinno być osobnego cat.log")
	}
	zr, err := zip.OpenReader(p)
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()
	found := false
	for _, f := range zr.File {
		found = found || f.Name == filepath.Base(diagPath())
	}
	if !found {
		t.Fatal("brak diag w paczce")
	}
}
