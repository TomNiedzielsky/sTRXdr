// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"os/exec"
	"syscall"

	"golang.org/x/sys/windows/registry"
)

// hidden: polecenie pomocnicze bez migającego okna konsoli.
func hidden(c *exec.Cmd) *exec.Cmd {
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	return c
}

// installerLang: język wybrany w instalatorze (HKCU\Software\sTRXdr\Lang = pl|en).
func installerLang() string {
	k, err := registry.OpenKey(registry.CURRENT_USER, `Software\sTRXdr`, registry.QUERY_VALUE)
	if err != nil {
		return ""
	}
	defer k.Close()
	v, _, err := k.GetStringValue("Lang")
	if err != nil || (v != "pl" && v != "en") {
		return ""
	}
	return v
}
