// SPDX-License-Identifier: GPL-3.0-only
//go:build darwin

package main

import (
	"errors"
	"fmt"
	"log"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

// appBundle: ścieżka sTRXdr.app, z którego działa program (…/sTRXdr.app/Contents/MacOS/sTRXdr); "" poza aplikacją.
func appBundle() string {
	d := exeDir()
	if filepath.Base(d) != "MacOS" || filepath.Base(filepath.Dir(d)) != "Contents" {
		return ""
	}
	if app := filepath.Dir(filepath.Dir(d)); strings.HasSuffix(app, ".app") {
		return app
	}
	return ""
}

// launchInstaller (macOS): pobrany zip (sTRXdr.app w środku) podmienia bieżącą aplikację, a nowa wersja startuje po
// 2 s – gdy ta już się zamknie i zwolni port 8712. Pobranie przez program nie ma atrybutu kwarantanny, więc
// Gatekeeper nie pyta ponownie. Poza sTRXdr.app (np. uruchomienie z terminala) aktualizacja jest niemożliwa.
func launchInstaller(path string) error {
	app := appBundle()
	if app == "" {
		return errors.New("aktualizacja działa tylko w aplikacji sTRXdr.app – pobierz nową wersję ze strony programu")
	}
	const script = `sleep 2; set -e; T=$(mktemp -d); ditto -x -k "$1" "$T"; N=$(find "$T" -maxdepth 2 -name '*.app' | head -1)
[ -n "$N" ] || exit 1; rm -rf "$2"; ditto "$N" "$2"; xattr -dr com.apple.quarantine "$2" 2>/dev/null || true; rm -rf "$T" "$1"; open "$2"`
	c := exec.Command("/bin/sh", "-c", script, "sh", path, app)
	c.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := c.Start(); err != nil {
		return fmt.Errorf("podmiana %s: %v", app, err)
	}
	log.Printf("AKTUALIZACJA: %s zostanie podmieniony, nowa wersja wystartuje za ok. 2 s", app)
	return nil
}
