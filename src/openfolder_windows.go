// SPDX-License-Identifier: GPL-3.0-only
// Folder z przycisku 📁 na wierzchu (prośba Tomka 22.12): Windows nie pozwala programowi działającemu w tle wyciągnąć
// okna na wierzch, więc Eksplorator otwierał się pod sTRXdr. Tu: znajdź jego nowe okno i podnieś je ponad inne.
package main

import (
	"os/exec"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32             = windows.NewLazySystemDLL("user32.dll")
	procFindWindowEx   = user32.NewProc("FindWindowExW")
	procGetWindowText  = user32.NewProc("GetWindowTextW")
	procIsVisible      = user32.NewProc("IsWindowVisible")
	procSetWindowPos   = user32.NewProc("SetWindowPos")
	procSetForeground  = user32.NewProc("SetForegroundWindow")
	explorerClass, _   = syscall.UTF16PtrFromString("CabinetWClass")
	hwndTop, hwndNoTop = ^uintptr(0), ^uintptr(1) // HWND_TOPMOST, HWND_NOTOPMOST
)

// explorerWindows: widoczne okna Eksploratora (uchwyt → tytuł).
func explorerWindows() map[uintptr]string {
	m := map[uintptr]string{}
	for h := uintptr(0); len(m) < 200; {
		h, _, _ = procFindWindowEx.Call(0, h, uintptr(unsafe.Pointer(explorerClass)), 0)
		if h == 0 {
			break
		}
		if v, _, _ := procIsVisible.Call(h); v == 0 {
			continue
		}
		var b [512]uint16
		procGetWindowText.Call(h, uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)))
		m[h] = syscall.UTF16ToString(b[:])
	}
	return m
}

// raiseFolder: zapamiętuje okna sprzed otwarcia; zwrócona funkcja czeka (do 5 s) na nowe okno i podnosi je.
func raiseFolder(dir string) func() {
	before := explorerWindows()
	return func() {
		for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(100 * time.Millisecond) {
			if h := pickFolderWindow(before, explorerWindows(), dir); h != 0 {
				raiseWindow(h)
				return
			}
		}
		if h := pickFolderWindow(nil, explorerWindows(), dir); h != 0 { // ten folder był już otwarty
			raiseWindow(h)
		}
	}
}

func raiseWindow(h uintptr) {
	const noSizeNoMove = 0x1 | 0x2 // SWP_NOSIZE | SWP_NOMOVE
	procSetWindowPos.Call(h, hwndTop, 0, 0, 0, 0, noSizeNoMove)
	procSetWindowPos.Call(h, hwndNoTop, 0, 0, 0, 0, noSizeNoMove) // na wierzchu, ale nie „zawsze na wierzchu”
	procSetForeground.Call(h)
}

// selectCmd: Eksplorator z zaznaczonym plikiem. Cudzysłów musi stać tuż przy ścieżce (/select,"C:\…"): zwykłe
// cytowanie Go obejmuje cały argument i przy spacji w ścieżce Eksplorator otwiera inny folder.
func selectCmd(path string) *exec.Cmd {
	c := exec.Command("explorer.exe")
	c.SysProcAttr = &syscall.SysProcAttr{CmdLine: `explorer.exe /select,"` + path + `"`}
	return c
}
