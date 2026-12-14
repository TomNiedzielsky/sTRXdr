// SPDX-License-Identifier: GPL-3.0-only
//go:build linux

// Linux: podpowiedzi przy braku dostępu do portu CAT (/dev/ttyUSB*, /dev/ttyACM*) i do układu FT4222
// (USB 0403:601C, /dev/bus/usb). Treść idzie do dziennika (sTRXdr-diag.txt) i do okna programu;
// pełny opis kroków: Ustawienia → Problemy (web/prob.js).
package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

// udevRules: reguła dla FT4222 w radiu (widmo FT-710) – do /etc/udev/rules.d/99-strxdr.rules.
const udevRules = `SUBSYSTEM=="usb", ATTRS{idVendor}=="0403", ATTRS{idProduct}=="601c", MODE="0660", GROUP="plugdev", TAG+="uaccess"`

const dialoutHint = "brak dostępu do portu – dodaj użytkownika do grupy dialout: sudo usermod -aG dialout $USER, potem wyloguj się i zaloguj ponownie (Ustawienia → Problemy)"

// serialOpenHint: błąd otwarcia portu CAT z podpowiedzią (EACCES/EPERM = brak grupy dialout).
func serialOpenHint(port string, err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, syscall.EACCES) || errors.Is(err, syscall.EPERM) || strings.Contains(strings.ToLower(err.Error()), "permission denied") {
		log.Printf("CAT: %s – %v; %s", port, err, dialoutHint)
		return fmt.Errorf("%s: %s", port, dialoutHint)
	}
	return err
}

// ardopAudioDev: ardopcf pod Linuksem chce urządzenia ALSA. Karta, której nazwa w /proc/asound/cards
// zawiera podany fragment (np. „USB Audio CODEC”) → plughw:<id>,0; wpisane plughw:/hw:/default zostaje bez zmian.
func ardopAudioDev(name string) string {
	name = strings.TrimSpace(name)
	l := strings.ToLower(name)
	if strings.HasPrefix(l, "plughw:") || strings.HasPrefix(l, "hw:") || l == "default" || l == "" {
		return name
	}
	b, _ := os.ReadFile("/proc/asound/cards")
	if id := alsaCardID(string(b), name); id != "" {
		return "plughw:" + id + ",0"
	}
	log.Printf("WINLINK: nie znaleziono karty ALSA %q w /proc/asound/cards – używam default", name)
	return "default"
}

// alsaCardID: id karty („CODEC”) z treści /proc/asound/cards, której opis zawiera fragment.
func alsaCardID(cards, frag string) string {
	frag = strings.ToLower(frag)
	lines := strings.Split(cards, "\n")
	for i, ln := range lines {
		a, b := strings.Index(ln, "["), strings.Index(ln, "]")
		if a < 0 || b < a {
			continue
		}
		desc := strings.ToLower(ln[b:])
		if i+1 < len(lines) {
			desc += " " + strings.ToLower(lines[i+1])
		}
		if strings.Contains(desc, frag) {
			return strings.TrimSpace(ln[a+1 : b])
		}
	}
	return ""
}

// usbDevNode: /dev/bus/usb/BBB/DDD dla urządzenia VID:PID z sysfs ("" = nie ma).
func usbDevNode(vid, pid string) string {
	ds, _ := filepath.Glob("/sys/bus/usb/devices/*/idVendor")
	for _, f := range ds {
		d := filepath.Dir(f)
		if rd(f) != vid || rd(filepath.Join(d, "idProduct")) != pid {
			continue
		}
		b, e1 := strconv.Atoi(rd(filepath.Join(d, "busnum")))
		n, e2 := strconv.Atoi(rd(filepath.Join(d, "devnum")))
		if e1 == nil && e2 == nil {
			return fmt.Sprintf("/dev/bus/usb/%03d/%03d", b, n)
		}
	}
	return ""
}

func rd(p string) string {
	b, _ := os.ReadFile(p)
	return strings.ToLower(strings.TrimSpace(string(b)))
}

// ftPreOpen: brak FT4222 (0403:601C) w sysfs → dev_none; jest, ale bez prawa zapisu → lin_usb z regułą udev.
func ftPreOpen() (string, string) {
	n := usbDevNode("0403", "601c")
	if n == "" {
		return "dev_none", "brak urządzenia USB 0403:601C (FT4222) w /sys/bus/usb – SCU-LAN10 = ON, restart radia, przepięcie USB"
	}
	if syscall.Access(n, 6 /* R_OK|W_OK */) != nil {
		d := fmt.Sprintf("%s: brak uprawnień do USB – reguła udev: %s", n, udevRules)
		log.Printf("FT4222: %s", d)
		return "lin_usb", d
	}
	return "", ""
}
