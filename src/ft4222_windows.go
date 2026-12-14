// SPDX-License-Identifier: GPL-3.0-only
//go:build windows

// Ładowanie bibliotek FTDI pod Windows: ftd2xx.dll najpierw, potem LibFT4222-64.dll (bez cgo).
// Odczyt widma (wspólny): ft4222.go.
package main

import (
	"errors"
	"fmt"
	"strings"
	"syscall"
)

type ftProc = *syscall.Proc

// ftdiSearchRoots: gdzie szukać bibliotek poza kopią „Wskaż folder”.
func ftdiSearchRoots() []string { return []string{exeDir(), mustWd()} }

func findLocalDLL(name string) string {
	return findLocalLib(name, func(n string) bool { return n == strings.ToLower(name) })
}

func errnoOf(err error) syscall.Errno {
	var de *syscall.DLLError
	if errors.As(err, &de) {
		if e, ok := de.Err.(syscall.Errno); ok {
			return e
		}
	}
	if e, ok := err.(syscall.Errno); ok {
		return e
	}
	return 0
}

func loadFTDI() (*ftdiLib, error) {
	if loadedLib != nil {
		return loadedLib, nil
	}
	l := &ftdiLib{}
	// 1) ftd2xx.dll najpierw (lokalna kopia z paczki FTDI albo systemowa ze sterownika D2XX),
	//    żeby LibFT4222 przy ładowaniu użyła TEJ SAMEJ instancji D2XX.
	var d2 *syscall.DLL
	var d2err error
	if p := findLocalDLL("ftd2xx.dll"); p != "" {
		d2, d2err = syscall.LoadDLL(p)
		l.d2xxPath = p
	} else {
		d2, d2err = syscall.LoadDLL("ftd2xx.dll")
		l.d2xxPath = "ftd2xx.dll (systemowa)"
	}
	// 2) LibFT4222-64.dll
	var f4 *syscall.DLL
	var err error
	local := findLocalDLL("LibFT4222-64.dll")
	if local != "" {
		f4, err = syscall.LoadDLL(local)
		l.f4Path = local
	} else {
		f4, err = syscall.LoadDLL("LibFT4222-64.dll")
		l.f4Path = "LibFT4222-64.dll"
	}
	if err != nil {
		switch errnoOf(err) {
		case 193: // ERROR_BAD_EXE_FORMAT
			return nil, libErr{"dll_32bit", fmt.Sprintf("%s: %v", l.f4Path, err)}
		case 126: // ERROR_MOD_NOT_FOUND: brak pliku albo brak jego zależności (ftd2xx.dll)
			if local != "" && d2err != nil {
				return nil, libErr{"d2xx_missing", fmt.Sprintf("%s jest, ale nie ładuje się bez ftd2xx.dll: %v; ftd2xx: %v", local, err, d2err)}
			}
		}
		return nil, libErr{"dll_missing", fmt.Sprintf("%s: %v", l.f4Path, err)}
	}
	// Funkcje D2XX: z ftd2xx.dll, a jeśli LibFT4222 sama je eksportuje i ftd2xx się nie załadował — z niej.
	dd := d2
	if d2err != nil {
		if _, e := f4.FindProc("FT_OpenEx"); e == nil {
			dd = f4
			l.d2xxPath = "wbudowane w LibFT4222"
		} else {
			return nil, libErr{"d2xx_missing", fmt.Sprintf("%s: %v", l.d2xxPath, d2err)}
		}
	}
	pd, pf := l.procs()
	for _, g := range []struct {
		d  *syscall.DLL
		ps []ftNamedProc
	}{{dd, pd}, {f4, pf}} {
		for _, x := range g.ps {
			p, e := g.d.FindProc(x.n)
			if e != nil {
				return nil, libErr{"dll_bad", fmt.Sprintf("brak funkcji %s: %v", x.n, e)}
			}
			*x.p = p
		}
	}
	loadedLib = l
	return l, nil
}
