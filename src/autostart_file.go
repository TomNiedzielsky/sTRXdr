// SPDX-License-Identifier: GPL-3.0-only
// Autostart na Linuksie i macOS: mały plik startowy w katalogu użytkownika, czytany przez system przy logowaniu.
// Linux: ~/.config/autostart/strxdr.desktop; macOS: ~/Library/LaunchAgents/pl.sq9tn.strxdr.plist.

//go:build !windows

package main

import (
	"errors"
	"html"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// autostartFile: ścieżka i treść pliku startowego dla systemu goos (home, cfg = katalog domowy i ustawień).
func autostartFile(goos, home, cfg, exe string) (path, body string, err error) {
	if goos == "darwin" {
		if strings.Contains(exe, "/AppTranslocation/") { // macOS uruchamia nieprzeniesioną aplikację z folderu tymczasowego
			return "", "", errors.New("– sTRXdr.app → /Applications")
		}
		// Przez „open”: aplikacja startuje jak po kliknięciu ikony (zgoda na mikrofon należy do sTRXdr.app).
		args := []string{exe}
		if i := strings.Index(exe, ".app/Contents/MacOS/"); i > 0 {
			args = []string{"/usr/bin/open", exe[:i+4]}
		}
		for i, a := range args {
			args[i] = "<string>" + html.EscapeString(a) + "</string>"
		}
		return filepath.Join(home, "Library", "LaunchAgents", "pl.sq9tn.strxdr.plist"), `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>Label</key><string>pl.sq9tn.strxdr</string>
<key>ProgramArguments</key><array>` + strings.Join(args, "") + `</array>
<key>RunAtLoad</key><true/>
</dict></plist>
`, nil
	}
	// TryExec: po skasowaniu pliku AppImage system sam pomija wpis. Znaki specjalne wg Desktop Entry Specification.
	q := strings.NewReplacer(`\`, `\\\\`, `"`, `\\"`, "`", "\\\\`", `$`, `\\$`, `%`, `%%`).Replace(exe)
	return filepath.Join(cfg, "autostart", "strxdr.desktop"),
		"[Desktop Entry]\nType=Application\nName=sTRXdr\nTryExec=" + strings.ReplaceAll(exe, `\`, `\\`) + "\nExec=\"" + q + "\"\nTerminal=false\n", nil
}

func sysAutostartFile() (path, body string, err error) {
	exe := os.Getenv("APPIMAGE") // AppImage: plik użytkownika, nie jego rozpakowana kopia w /tmp
	if exe == "" {
		if exe, err = os.Executable(); err != nil {
			return
		}
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return
	}
	cfg, err := os.UserConfigDir()
	if err != nil {
		return
	}
	return autostartFile(runtime.GOOS, home, cfg, exe)
}

// sysAutostartGet: tylko nasz niezmieniony wpis tego programu = włączone (wyłączenie w ustawieniach systemu zmienia plik).
func sysAutostartGet() bool {
	p, body, err := sysAutostartFile()
	if err != nil {
		return false
	}
	b, err := os.ReadFile(p)
	return err == nil && string(b) == body
}

func sysAutostartSet(on bool) error {
	p, body, err := sysAutostartFile()
	if err != nil {
		return err
	}
	if !on {
		if err = os.Remove(p); errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	if err = os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	return os.WriteFile(p, []byte(body), 0o644)
}
