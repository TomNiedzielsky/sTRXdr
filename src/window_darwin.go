// SPDX-License-Identifier: GPL-3.0-only
//go:build darwin

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

// openDefaultBrowser: domyślna przeglądarka systemu (open) – także zapas, gdy nie ma Chrome/Chromium.
func openDefaultBrowser(u string) error { return exec.Command("open", u).Start() }

// macBrowsers: aplikacje z trybem --app (Chrome, Chromium, Edge, Brave) – w /Applications lub ~/Applications.
var macBrowsers = []string{"Google Chrome.app/Contents/MacOS/Google Chrome", "Chromium.app/Contents/MacOS/Chromium",
	"Microsoft Edge.app/Contents/MacOS/Microsoft Edge", "Brave Browser.app/Contents/MacOS/Brave Browser"}

func browserProcAttr(c *exec.Cmd) { c.SysProcAttr = &syscall.SysProcAttr{Setpgid: true} }

func findBrowserUnix() string {
	home, _ := os.UserHomeDir()
	for _, b := range macBrowsers {
		for _, root := range []string{"/Applications", filepath.Join(home, "Applications")} {
			if p := filepath.Join(root, b); fileExists(p) {
				return p
			}
		}
	}
	return ""
}

// killBrowserExtras: okno + procesy przeglądarki z profilem sTRXdr (po awarii zostają procesy audio/GPU).
// pkill tylko dla tego użytkownika i tylko z markerem profilu w linii poleceń.
func killBrowserExtras(cmd *exec.Cmd) {
	if cmd != nil && cmd.Process != nil {
		_ = cmd.Process.Kill()
	}
	_ = exec.Command("pkill", "-TERM", "-U", fmt.Sprint(os.Getuid()), "-f", "user-data-dir=.*"+browserMarker).Run()
}
