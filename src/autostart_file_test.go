// SPDX-License-Identifier: GPL-3.0-only

//go:build !windows

package main

import (
	"encoding/xml"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestAutostartFileLinux(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip()
	}
	cfg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", cfg)
	t.Setenv("APPIMAGE", "/home/op/Moje radio/sTRXdr-x86_64.AppImage")
	p := filepath.Join(cfg, "autostart", "strxdr.desktop")
	if sysAutostartGet() {
		t.Fatal("domyślnie wyłączone")
	}
	if err := sysAutostartSet(false); err != nil {
		t.Fatalf("wyłączenie bez wpisu: %v", err)
	}
	if err := sysAutostartSet(true); err != nil || !sysAutostartGet() {
		t.Fatalf("włączenie: %v", err)
	}
	b, _ := os.ReadFile(p)
	if !strings.Contains(string(b), "\nExec=\"/home/op/Moje radio/sTRXdr-x86_64.AppImage\"\n") {
		t.Fatalf("Exec: %s", b)
	}
	os.WriteFile(p, append(b, "Hidden=true\n"...), 0o644)
	if sysAutostartGet() {
		t.Fatal("wyłączone w ustawieniach systemu")
	}
	sysAutostartSet(true)
	t.Setenv("APPIMAGE", "/inny/sTRXdr.AppImage")
	if sysAutostartGet() {
		t.Fatal("wpis innej kopii programu")
	}
	if err := sysAutostartSet(false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(p); !os.IsNotExist(err) {
		t.Fatal("wpis nie usunięty")
	}
}

func TestAutostartFileMac(t *testing.T) {
	p, body, err := autostartFile("darwin", "/Users/op", "", "/Applications/Radio & CW/sTRXdr.app/Contents/MacOS/sTRXdr")
	if err != nil || p != "/Users/op/Library/LaunchAgents/pl.sq9tn.strxdr.plist" {
		t.Fatalf("%s %v", p, err)
	}
	if !strings.Contains(body, "<string>/usr/bin/open</string><string>/Applications/Radio &amp; CW/sTRXdr.app</string>") {
		t.Fatal(body)
	}
	for d := xml.NewDecoder(strings.NewReader(body)); ; {
		if _, err := d.Token(); err == io.EOF {
			break
		} else if err != nil {
			t.Fatalf("plist: %v", err)
		}
	}
	if _, _, err := autostartFile("darwin", "/Users/op", "", "/private/var/folders/x/AppTranslocation/Y/d/sTRXdr.app/Contents/MacOS/sTRXdr"); err == nil {
		t.Fatal("folder tymczasowy macOS nie może trafić do autostartu")
	}
}
