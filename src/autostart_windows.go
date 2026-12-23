// SPDX-License-Identifier: GPL-3.0-only
// Autostart w Windows: wpis „sTRXdr” w kluczu Run bieżącego użytkownika (bez uprawnień administratora). Menedżer zadań
// (karta „Aplikacje startowe”) wyłącza taki wpis osobnym znacznikiem w StartupApproved – też go uwzględniamy.
package main

import (
	"errors"
	"os"
	"strings"

	"golang.org/x/sys/windows/registry"
)

const (
	runKey      = `Software\Microsoft\Windows\CurrentVersion\Run`
	approvedKey = `Software\Microsoft\Windows\CurrentVersion\Explorer\StartupApproved\Run`
	runName     = "sTRXdr" // tę samą nazwę usuwa odinstalowanie (instalator/sTRXdr.nsi)
)

func autostartCmd() (string, error) {
	exe, err := os.Executable()
	return `"` + exe + `"`, err
}

// sysAutostartGet: włączone tylko, gdy wpis wskazuje ten program i Menedżer zadań go nie wyłączył.
func sysAutostartGet() bool {
	want, err := autostartCmd()
	if err != nil {
		return false
	}
	k, err := registry.OpenKey(registry.CURRENT_USER, runKey, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	v, _, err := k.GetStringValue(runName)
	if err != nil || !strings.EqualFold(v, want) {
		return false
	}
	if a, err := registry.OpenKey(registry.CURRENT_USER, approvedKey, registry.QUERY_VALUE); err == nil {
		defer a.Close()
		if b, _, err := a.GetBinaryValue(runName); err == nil && len(b) > 0 && b[0]&1 == 1 { // nieparzyste = wyłączone
			return false
		}
	}
	return true
}

func sysAutostartSet(on bool) error {
	cmd, err := autostartCmd()
	if err != nil {
		return err
	}
	k, _, err := registry.CreateKey(registry.CURRENT_USER, runKey, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	if a, err := registry.OpenKey(registry.CURRENT_USER, approvedKey, registry.SET_VALUE); err == nil {
		_ = a.DeleteValue(runName) // zdejmij ewentualną blokadę z Menedżera zadań
		a.Close()
	}
	if on {
		return k.SetStringValue(runName, cmd)
	}
	if err := k.DeleteValue(runName); err != nil && !errors.Is(err, registry.ErrNotExist) {
		return err
	}
	return nil
}
