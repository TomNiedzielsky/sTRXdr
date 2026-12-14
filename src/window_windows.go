// SPDX-License-Identifier: GPL-3.0-only
//go:build windows

package main

import (
	"os/exec"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

// openDefaultBrowser: domyślna przeglądarka przez ShellExecute (bez rundll32 / cmd).
func openDefaultBrowser(u string) error {
	verb, err := windows.UTF16PtrFromString("open")
	if err != nil {
		return err
	}
	file, err := windows.UTF16PtrFromString(u)
	if err != nil {
		return err
	}
	return windows.ShellExecute(0, verb, file, nil, nil, windows.SW_SHOWNORMAL)
}

func findBrowserUnix() string     { return "" }
func browserProcAttr(c *exec.Cmd) {}

func killBrowserExtras(cmd *exec.Cmd) {
	if cmd != nil && cmd.Process != nil {
		_ = cmd.Process.Kill()
	}
	killProcessesWithMarker(browserMarker)
}

const processCommandLineInformation = 60

// killProcessesWithMarker zamyka tylko chrome/msedge z profilem sTRXdr (to samo co dawniej
// ukryty PowerShell + taskkill, bez uruchamiania obcych interpreterów).
func killProcessesWithMarker(marker string) {
	if marker == "" {
		return
	}
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return
	}
	defer windows.CloseHandle(snap)
	var pe windows.ProcessEntry32
	pe.Size = uint32(unsafe.Sizeof(pe))
	if err := windows.Process32First(snap, &pe); err != nil {
		return
	}
	want := strings.ToLower(marker)
	var pids []uint32
	for {
		name := windows.UTF16ToString(pe.ExeFile[:])
		if strings.EqualFold(name, "chrome.exe") || strings.EqualFold(name, "msedge.exe") {
			if processCmdContains(pe.ProcessID, want) {
				pids = append(pids, pe.ProcessID)
			}
		}
		if err := windows.Process32Next(snap, &pe); err != nil {
			break
		}
	}
	for _, pid := range pids {
		terminatePID(pid)
	}
}

func processCmdContains(pid uint32, markerLower string) bool {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return false
	}
	defer windows.CloseHandle(h)
	return strings.Contains(strings.ToLower(processCommandLine(h)), markerLower)
}

func processCommandLine(h windows.Handle) string {
	ntdll := windows.NewLazySystemDLL("ntdll.dll")
	ntQuery := ntdll.NewProc("NtQueryInformationProcess")
	var need uint32
	_, _, _ = ntQuery.Call(uintptr(h), processCommandLineInformation, 0, 0, uintptr(unsafe.Pointer(&need)))
	if need < 16 || need > 1<<20 {
		return ""
	}
	buf := make([]byte, need)
	r, _, _ := ntQuery.Call(uintptr(h), processCommandLineInformation, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)), uintptr(unsafe.Pointer(&need)))
	if r != 0 {
		return ""
	}
	type unicodeString struct {
		Length        uint16
		MaximumLength uint16
		_             uint32
		Buffer        *uint16
	}
	us := (*unicodeString)(unsafe.Pointer(&buf[0]))
	n := int(us.Length / 2)
	if us.Buffer == nil || n <= 0 || n > 32768 {
		return ""
	}
	return windows.UTF16ToString(unsafe.Slice(us.Buffer, n))
}

func terminatePID(pid uint32) {
	h, err := windows.OpenProcess(windows.PROCESS_TERMINATE, false, pid)
	if err != nil {
		return
	}
	defer windows.CloseHandle(h)
	_ = windows.TerminateProcess(h, 1)
}
