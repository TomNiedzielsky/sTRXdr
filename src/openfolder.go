// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"os/exec"
	"runtime"
)

// openFolder: folder w Eksploratorze / Finderze / menedżerze plików (zmienna: testy podmieniają).
var openFolder = func(dir string) {
	var c *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		c = exec.Command("explorer", dir)
	case "darwin":
		c = exec.Command("open", dir)
	default:
		c = exec.Command("xdg-open", dir)
	}
	_ = c.Start()
}

// openTextFile: Notatnik na Windows (plik .txt), na innych systemach domyślny program.
func openTextFile(path string) {
	var c *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		c = exec.Command("notepad.exe", path)
	case "darwin":
		c = exec.Command("open", "-t", path)
	default:
		c = exec.Command("xdg-open", path)
	}
	_ = c.Start()
}
