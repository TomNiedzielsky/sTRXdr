// SPDX-License-Identifier: GPL-3.0-only
//go:build linux

package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"
)

// openDefaultBrowser: domyślna przeglądarka (xdg-open) – także zapas, gdy nie ma Chrome/Chromium.
func openDefaultBrowser(u string) error {
	c := exec.Command("xdg-open", u)
	c.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	return c.Start()
}

// linuxBrowsers: Chrome/Chromium/Edge (tryb --app) – z PATH albo ze stałych miejsc (snap).
var linuxBrowsers = []string{"google-chrome", "google-chrome-stable", "chromium", "chromium-browser",
	"microsoft-edge", "microsoft-edge-stable", "brave-browser", "/snap/bin/chromium"}

func browserProcAttr(c *exec.Cmd) { c.SysProcAttr = &syscall.SysProcAttr{Setpgid: true} }

func findBrowserUnix() string {
	for _, n := range linuxBrowsers {
		if p, err := exec.LookPath(n); err == nil {
			return p
		}
	}
	return ""
}

// killBrowserExtras: okno + wszystkie procesy przeglądarki z profilem sTRXdr (jak w Windows: po awarii
// zostają procesy audio/GPU). Tylko procesy tego użytkownika z markerem profilu w linii poleceń.
func killBrowserExtras(cmd *exec.Cmd) {
	if cmd != nil && cmd.Process != nil {
		_ = cmd.Process.Kill()
	}
	me := os.Getpid()
	want := []byte(browserMarker)
	ds, _ := filepath.Glob("/proc/[0-9]*/cmdline")
	for _, f := range ds {
		pid, err := strconv.Atoi(filepath.Base(filepath.Dir(f)))
		if err != nil || pid == me {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil || !bytes.Contains(b, want) || !bytes.Contains(b, []byte("--user-data-dir")) {
			continue
		}
		_ = syscall.Kill(pid, syscall.SIGTERM)
	}
}
