// SPDX-License-Identifier: GPL-3.0-only
//go:build windows

package main

import (
	"fmt"
	"path/filepath"
	"syscall"
	"unsafe"
)

var procShellExecuteW = syscall.NewLazyDLL("shell32.dll").NewProc("ShellExecuteW")

const swShowNormal = 1

// launchInstaller: 2.2.2 – instalator NSIS wymaga uprawnień administratora (RequestExecutionLevel admin),
// a CreateProcess (exec.Command) odrzuca taki plik błędem 740 (ERROR_ELEVATION_REQUIRED).
// ShellExecuteW „open” pokazuje okno UAC i uruchamia instalator bez czekania.
func launchInstaller(path string) error {
	verb, err1 := syscall.UTF16PtrFromString("open")
	file, err2 := syscall.UTF16PtrFromString(path)
	dir, err3 := syscall.UTF16PtrFromString(filepath.Dir(path))
	for _, err := range []error{err1, err2, err3} {
		if err != nil {
			return err
		}
	}
	r, _, callErr := procShellExecuteW.Call(0, uintptr(unsafe.Pointer(verb)), uintptr(unsafe.Pointer(file)), 0, uintptr(unsafe.Pointer(dir)), swShowNormal)
	if r <= 32 {
		return fmt.Errorf("ShellExecuteW: kod %d (%v)", r, callErr)
	}
	return nil
}
