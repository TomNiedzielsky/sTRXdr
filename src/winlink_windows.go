// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"os"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

// wlJob: obiekt zadania Windows z JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE – Pat i ardopcf giną razem z sTRXdr
// (także po awarii), nigdy nie zostają osierocone w tle.
var wlJob struct {
	sync.Once
	h windows.Handle
}

func wlJobAdd(p *os.Process) {
	wlJob.Do(func() {
		h, err := windows.CreateJobObject(nil, nil)
		if err != nil {
			return
		}
		info := windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION{}
		info.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
		if _, err := windows.SetInformationJobObject(h, windows.JobObjectExtendedLimitInformation,
			uintptr(unsafe.Pointer(&info)), uint32(unsafe.Sizeof(info))); err != nil {
			windows.CloseHandle(h)
			return
		}
		wlJob.h = h
	})
	if wlJob.h == 0 || p == nil {
		return
	}
	ph, err := windows.OpenProcess(windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE, false, uint32(p.Pid))
	if err != nil {
		return
	}
	windows.AssignProcessToJobObject(wlJob.h, ph)
	windows.CloseHandle(ph)
}
