//go:build !windows

// SPDX-License-Identifier: GPL-3.0-only
package main

import "os/exec"

func hidden(c *exec.Cmd) *exec.Cmd { return c }

func installerLang() string { return "" }
