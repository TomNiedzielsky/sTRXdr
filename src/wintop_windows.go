// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"log"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

const winTopCan = true

// sysWinTop: okno bywa jeszcze nieotwarte albo bez tytułu, więc szuka go do 5 s.
func sysWinTop(title string, on bool) {
	go func() {
		for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(200 * time.Millisecond) {
			if h := windowTitled(title); h != 0 {
				after := hwndNoTop
				if on {
					after = hwndTop
				}
				const flags = 0x1 | 0x2 | 0x10 // SWP_NOSIZE | SWP_NOMOVE | SWP_NOACTIVATE
				if r, _, err := procSetWindowPos.Call(h, after, 0, 0, 0, 0, flags); r == 0 {
					log.Printf("okno na wierzchu: %v", err)
				}
				return
			}
		}
		log.Printf("okno na wierzchu: nie znaleziono okna %q", title)
	}()
}

// windowTitled: widoczne okno, którego tytuł zaczyna się od title (przeglądarka bez trybu aplikacji dopisuje swoją nazwę).
func windowTitled(title string) uintptr {
	for h, n := uintptr(0), 0; n < 5000; n++ {
		if h, _, _ = procFindWindowEx.Call(0, h, 0, 0); h == 0 {
			break
		}
		if v, _, _ := procIsVisible.Call(h); v == 0 {
			continue
		}
		var b [512]uint16
		procGetWindowText.Call(h, uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)))
		if strings.HasPrefix(syscall.UTF16ToString(b[:]), title) {
			return h
		}
	}
	return 0
}
