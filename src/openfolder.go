// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// openFolder: folder w Eksploratorze / Finderze / menedżerze plików (zmienna: testy podmieniają).
var openFolder = func(dir string) {
	var c *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		up := raiseFolder(dir)
		_ = exec.Command("explorer", dir).Start()
		go up()
		return
	case "darwin":
		c = exec.Command("open", dir)
	default:
		c = exec.Command("xdg-open", dir)
	}
	_ = c.Start()
}

// openSelected: folder z zaznaczonym plikiem (Windows, macOS); Linux – sam folder (zmienna: testy podmieniają).
var openSelected = func(path string) {
	switch runtime.GOOS {
	case "windows":
		up := raiseFolder(filepath.Dir(path))
		_ = selectCmd(path).Start()
		go up()
	case "darwin":
		_ = exec.Command("open", "-R", path).Start()
	default:
		openFolder(filepath.Dir(path))
	}
}

// pickFolderWindow: okno Eksploratora do podniesienia – nowe albo takie, które właśnie przeszło na ten folder (karta);
// 0 = jeszcze go nie ma. Okna: uchwyt → tytuł. Pierwszeństwo ma okno z nazwą folderu w tytule.
func pickFolderWindow(before, now map[uintptr]string, dir string) uintptr {
	name := strings.ToLower(filepath.Base(dir))
	var other uintptr
	for h, title := range now {
		old, was := before[h]
		if strings.Contains(strings.ToLower(title), name) && (!was || old != title) {
			return h
		}
		if !was {
			other = h
		}
	}
	return other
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
