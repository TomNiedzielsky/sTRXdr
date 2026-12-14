// SPDX-License-Identifier: GPL-3.0-only
//go:build linux && cgo

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unsafe"
)

// Prawdziwa libft4222.so (nie w repo – licencja FTDI): STRXDR_FT4222_SO=/ścieżka/libft4222.so go test -run FT4222Linux
func TestFT4222LinuxLoad(t *testing.T) {
	so := os.Getenv("STRXDR_FT4222_SO")
	if so == "" {
		t.Skip("brak STRXDR_FT4222_SO")
	}
	d := t.TempDir()
	dataDirOverride = d
	t.Cleanup(func() { dataDirOverride = ""; loadedLib = nil })
	b, err := os.ReadFile(so)
	if err != nil {
		t.Fatal(err)
	}
	if err := checkFTDISO(b); err != nil {
		t.Fatalf("checkFTDISO: %v", err)
	}
	os.MkdirAll(ftdiLibDir(), 0o755)
	os.WriteFile(filepath.Join(ftdiLibDir(), "libft4222.so"), b, 0o644)
	loadedLib = nil
	l, err := loadFTDI()
	if err != nil {
		t.Fatalf("loadFTDI: %v", err)
	}
	var cnt uint32
	r, _, _ := l.createList.Call(uintptr(unsafe.Pointer(&cnt)))
	t.Logf("biblioteka %s: FT_CreateDeviceInfoList = %d, urządzeń %d", l.f4Path, uint32(r), cnt)
	if uint32(r) > 32 { // FT_STATUS 0…19 – inna wartość = złe wywołanie przez dlProc
		t.Fatalf("FT_CreateDeviceInfoList: nieoczekiwany kod %d", uint32(r))
	}
	if dev, code, detail := l.open(); dev != nil || code != "dev_none" {
		t.Fatalf("bez radia oczekuję dev_none: %v %s %s", dev, code, detail)
	} else {
		t.Logf("open bez radia: %s (%s)", code, detail)
	}
}

func TestLinuxHelpers(t *testing.T) {
	cards := " 0 [PCH            ]: HDA-Intel - HDA Intel PCH\n                      HDA Intel PCH at 0xf1230000 irq 130\n 1 [CODEC          ]: USB-Audio - USB Audio CODEC\n                      Burr-Brown from TI USB Audio CODEC at usb-0000:00:14.0-2\n"
	if id := alsaCardID(cards, "USB Audio CODEC"); id != "CODEC" {
		t.Fatalf("alsaCardID: %q", id)
	}
	if id := alsaCardID(cards, "brak"); id != "" {
		t.Fatalf("alsaCardID brak: %q", id)
	}
	for in, want := range map[string]string{"plughw:1,0": "plughw:1,0", "default": "default"} {
		if g := ardopAudioDev(in); g != want {
			t.Fatalf("ardopAudioDev(%q)=%q", in, g)
		}
	}
	if ftdiName("build-x86_64/libft4222.so.1.4.4.232") != "libft4222.so" || ftdiName("LibFT4222-64.dll") != "LibFT4222-64.dll" || ftdiName("x.so") != "" {
		t.Fatal("ftdiName")
	}
	if checkFTDISO([]byte("MZ...")) == nil {
		t.Fatal("checkFTDISO przyjął nie-ELF")
	}
	if err := serialOpenHint("/dev/ttyUSB0", os.ErrPermission); err == nil || !strings.Contains(err.Error(), "dialout") {
		t.Fatalf("serialOpenHint: %v", err)
	}
	if exeName("pat") != "pat" || !isServerName("rtl", "/usr/bin/rtl_tcp") || !isServerName("rsp", "rsp_tcp") {
		t.Fatal("exeName/isServerName")
	}
}
