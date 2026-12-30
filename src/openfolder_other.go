// SPDX-License-Identifier: GPL-3.0-only
//go:build !windows

package main

import "os/exec"

// raiseFolder: poza Windows menedżer plików sam otwiera się na wierzchu.
func raiseFolder(string) func() { return func() {} }

// selectCmd: tylko Windows (openfolder_windows.go).
func selectCmd(path string) *exec.Cmd { return exec.Command("true") }
