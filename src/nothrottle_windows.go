// SPDX-License-Identifier: GPL-3.0-only
//go:build windows

// Windows 11 spowalnia programy działające w tle (EcoQoS, zgrubne zegary) – sTRXdr odbiera wtedy nadal widmo i CAT,
// więc prosi system, żeby go nie spowalniał (SetProcessInformation, ProcessPowerThrottling). Starszy Windows: odmowa bez skutków.
package main

import (
	"log"
	"unsafe"

	"golang.org/x/sys/windows"
)

func noThrottle() {
	const processPowerThrottling = 4
	st := struct{ version, control, state uint32 }{1, 0x1 | 0x4, 0} // EXECUTION_SPEED | IGNORE_TIMER_RESOLUTION, oba wyłączone
	p := windows.NewLazySystemDLL("kernel32.dll").NewProc("SetProcessInformation")
	if p.Find() != nil {
		return
	}
	if r, _, err := p.Call(uintptr(windows.CurrentProcess()), processPowerThrottling, uintptr(unsafe.Pointer(&st)), unsafe.Sizeof(st)); r == 0 {
		log.Printf("Windows: nie udało się wyłączyć spowalniania w tle: %v", err)
	}
}
