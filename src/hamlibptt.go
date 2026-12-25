// SPDX-License-Identifier: GPL-3.0-only
//
// PTT linią RTS/DTR portu COM w profilu „Inne radio (Hamlib)” – dla radiów bez PTT przez CAT (np. IC-725).
// Linię przełącza rigctld (-P/-p); program dalej kluczuje tylko poleceniem T przez ptt.go (watchdog, limit czasu).
// Hamlib sam opuszcza linię przy otwarciu i zamknięciu portu (rig.c: rig_open, rig_close).
package main

import (
	"errors"
	"io"
	"log"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
)

// hamlibPTTNorm: RTS / DTR, wszystko inne = "" (PTT przez CAT, jak dotąd).
func hamlibPTTNorm(s string) string {
	if s = strings.ToUpper(strings.TrimSpace(s)); s == "RTS" || s == "DTR" {
		return s
	}
	return ""
}

// hamlibPTTArgs: dodatkowe argumenty rigctld; nil przy PTT przez CAT.
// Ten sam port co CAT = bez -p: Hamlib porównuje nazwy dosłownie, więc „com3” i „COM3” otwierałby dwa razy.
func hamlibPTTArgs(h HamlibConf) []string {
	line := hamlibPTTNorm(h.PTT)
	if line == "" {
		return nil
	}
	a := []string{"-P", line}
	if h.PTTPort != "" && !strings.EqualFold(h.PTTPort, h.Port) {
		return append(a, "-p", h.PTTPort)
	}
	if line == "RTS" { // sprzętowe sterowanie przepływem samo podnosi RTS, czyli włączałoby nadawanie
		a = append(a, "-C", "serial_handshake=None")
	}
	return a
}

// hamlibPTTCheck: RTS/DTR wymaga portu COM.
func hamlibPTTCheck(h HamlibConf) error {
	if hamlibPTTNorm(h.PTT) != "" && h.PTTPort == "" && h.Port == "" {
		return errors.New("Hamlib: PTT przez RTS/DTR wymaga portu COM (Ustawienia → Radio) / PTT via RTS/DTR needs a COM port (Settings → Radio)")
	}
	return nil
}

// hamlibPTTGuard: Linux i macOS – gdyby program padł w trakcie nadawania, rigctld zostałby z podniesioną linią PTT.
// Pomocniczy sh czeka na zamknięcie potoku (= koniec sTRXdr) i zamyka rigctld, a system opuszcza wtedy linie portu.
// Windows: robi to obiekt zadania (wlJobAdd). done = koniec rigctld, strażnik już niepotrzebny.
func hamlibPTTGuard(h HamlibConf, pid int, done <-chan struct{}) {
	if runtime.GOOS == "windows" || hamlibPTTNorm(h.PTT) == "" {
		return
	}
	g, w, err := hamlibGuardStart(pid)
	if err != nil {
		log.Printf("Hamlib: strażnik PTT: %v", err)
		return
	}
	go func() {
		<-done
		g.Process.Kill() // przed zamknięciem potoku – żeby nie zdążył nic zabić
		g.Wait()
		w.Close()
	}()
}

func hamlibGuardStart(pid int) (*exec.Cmd, io.Closer, error) {
	p := strconv.Itoa(pid)
	g := exec.Command("sh", "-c", "read x; kill -INT "+p+"; sleep 1; kill -KILL "+p)
	w, err := g.StdinPipe()
	if err != nil {
		return nil, nil, err
	}
	return g, w, g.Start()
}
