// SPDX-License-Identifier: GPL-3.0-only
//go:build linux

package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"syscall"
)

// launchInstaller (Linux, AppImage): pobrany plik (obok bieżącego, $APPIMAGE.new) podmienia bieżący
// AppImage (rename w tym samym folderze), a nowa wersja startuje po 2 s – gdy ta już się zamknie
// i zwolni port 8712. Poza AppImage (np. uruchomienie z build/) aktualizacja jest niemożliwa.
func launchInstaller(path string) error {
	ai := os.Getenv("APPIMAGE")
	if ai == "" {
		return errors.New("aktualizacja działa tylko w wersji AppImage – pobierz nowy plik ze strony programu")
	}
	if err := os.Chmod(path, 0o755); err != nil {
		return err
	}
	if path != ai {
		if err := os.Rename(path, ai); err != nil {
			return fmt.Errorf("podmiana %s: %v", ai, err)
		}
	}
	c := exec.Command("/bin/sh", "-c", "sleep 2; exec \"$0\"", ai)
	c.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := c.Start(); err != nil {
		return err
	}
	log.Printf("AKTUALIZACJA: AppImage podmieniony (%s), nowa wersja wystartuje za 2 s", ai)
	return nil
}
