// SPDX-License-Identifier: GPL-3.0-only
package main

// 2.0.0 (PLAN-V2 krok 5, t510): własny, dołączony rtl_tcp (RTL-SDR Blog V1.4.1, GPL-2.0) uruchamiany przez sTRXdr.
// - zawsze pełna ścieżka <folder programu>\rtl\rtl_tcp.exe (nigdy PATH – obce instalacje nie przeszkadzają),
// - przed startem: port zajęty → nazwa procesu (jeśli da się ustalić) i własny rtl_tcp na wolnym porcie,
// - wyjście rtl_tcp rozpoznawane: model/tuner, zły sterownik (BDA / usb_open error -12) → kreator Zadig,
//   urządzenie zajęte → które programy SDR zamknąć; sterownika nigdy nie zmieniamy automatycznie,
// - restart z limitem, zamykany przy zatrzymaniu widma i przy wyjściu z programu.
// Komendy do rtl_tcp: nigdy 0x0a (offset tuning – w sterowniku Blog dla R820T/R828D włącza bias-T), zawsze 0x0e = 0.

import (
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

// rtlKind: wynik rozpoznania linii wyjścia rtl_tcp.
const (
	rtlNone       = ""
	rtlListening  = "listening"
	rtlWrongDrv   = "wrongdriver" // sterownik DVB-T (BDA) zamiast WinUSB
	rtlNoDevice   = "nodevice"    // „No supported devices found”
	rtlBusy       = "busy"        // urządzenie zajęte przez inny program
	rtlBindFail   = "bind"        // port zajęty
	rtlOpenFail   = "openfail"    // inny błąd otwarcia
	rtlInfoTuner  = "tuner"
	rtlInfoV4     = "v4"
	rtlInfoDevice = "device"
	sdrNoAPI      = "noapi"   // SDRplay API (usługa) nie zainstalowane / nie działa
	sdrOldAPI     = "oldapi"  // za stare SDRplay API (RSP1B wymaga 3.14+, rsp_tcp 1.1 – 3.15)
	sdrNoVC       = "novc"    // brak bibliotek Visual C++ (VCRUNTIME140.dll)
	sdrMissing    = "missing" // brak serwera (ani dołączonego, ani znalezionego)
)

// classifyRTL: rozpoznanie jednej linii wyjścia rtl_tcp / librtlsdr (Blog V1.4.1, libusb 1.0).
// Kody libusb: -3 ACCESS, -4 NO_DEVICE, -6 BUSY, -12 NOT_SUPPORTED (Windows: urządzenie bez sterownika WinUSB).
func classifyRTL(line string) string {
	l := strings.ToLower(strings.TrimSpace(line))
	switch {
	case l == "":
		return rtlNone
	case strings.Contains(l, "listening"):
		return rtlListening
	case strings.Contains(l, "usb_open error -12"), strings.Contains(l, "libusb_error_not_supported"),
		strings.Contains(l, "not_supported"), strings.Contains(l, "bda"):
		return rtlWrongDrv
	case strings.Contains(l, "no supported devices"):
		return rtlNoDevice
	case strings.Contains(l, "usb_claim_interface error"), strings.Contains(l, "usb_open error -3"),
		strings.Contains(l, "usb_open error -6"), strings.Contains(l, "resource busy"), strings.Contains(l, "access denied"):
		return rtlBusy
	case strings.Contains(l, "bind"), strings.Contains(l, "address already in use"), strings.Contains(l, "wsaeaddrinuse"):
		return rtlBindFail
	case strings.Contains(l, "failed to open rtlsdr device"), strings.Contains(l, "usb_open error"):
		return rtlOpenFail
	case strings.Contains(l, "cannot connect to api service"), strings.Contains(l, "cannot lock the api"):
		return sdrNoAPI
	case strings.Contains(l, "api library must be version"):
		return sdrOldAPI
	case strings.Contains(l, "no rsp devices available"):
		return rtlNoDevice
	case strings.Contains(l, "failed to set device index"), strings.Contains(l, "failed to start the rsp device"):
		return rtlBusy
	case strings.Contains(l, "rtl-sdr blog v4"):
		return rtlInfoV4
	case strings.HasPrefix(l, "found ") && strings.Contains(l, "tuner"):
		return rtlInfoTuner
	case strings.HasPrefix(l, "using device"), strings.HasPrefix(l, "found ") && strings.Contains(l, "device"):
		return rtlInfoDevice
	}
	return rtlNone
}

// knownSDRApps: programy, które często trzymają RTL-SDR (nazwa procesu → opis).
var knownSDRApps = map[string]string{
	"sdrsharp.exe": "SDR# (SDRSharp)", "sdrpp.exe": "SDR++", "hdsdr.exe": "HDSDR", "rtl_tcp.exe": "rtl_tcp (inny)",
	"cubicsdr.exe": "CubicSDR", "rtl_fm.exe": "rtl_fm", "rtl_sdr.exe": "rtl_sdr", "rtl_power.exe": "rtl_power",
	"rtl_test.exe": "rtl_test", "rtl_adsb.exe": "rtl_adsb", "dump1090.exe": "dump1090", "sdrconsole.exe": "SDR Console",
	"gqrx.exe": "Gqrx", "sdr-j.exe": "SDR-J", "welle-io.exe": "welle.io", "rtl_433.exe": "rtl_433", "spektrum.exe": "Spektrum",
}

// rtlMessage: komunikat po polsku dla użytkownika.
func rtlMessage(kind string, apps []string, port int, owner string) string {
	switch kind {
	case rtlWrongDrv:
		return "RTL-SDR ma sterownik DVB-T (RTL2832U/BDA) zamiast WinUSB – otwieram kreator Zadig (krok po kroku). Sterownika nie zmieniam sam."
	case rtlNoDevice:
		return "Nie widzę RTL-SDR: podłącz go do USB. Jeśli jest podłączony, ma zły sterownik – kreator Zadig (krok po kroku)."
	case rtlBusy:
		if len(apps) > 0 {
			return "RTL-SDR jest zajęty przez inny program – zamknij: " + strings.Join(apps, ", ") + ", potem „Sprawdź ponownie”."
		}
		return "RTL-SDR jest zajęty przez inny program (SDR#, SDR++, HDSDR, inny rtl_tcp) – zamknij go, potem „Sprawdź ponownie”."
	case rtlBindFail:
		if owner != "" {
			return fmt.Sprintf("Port %d zajęty przez %s – zamknij ten program albo zmień port.", port, owner)
		}
		return fmt.Sprintf("Port %d zajęty przez inny program – zamknij go albo zmień port.", port)
	case rtlOpenFail:
		return "Serwer SDR nie wystartował – odłącz i podłącz odbiornik; program ponawia start co 10 s."
	case sdrNoAPI:
		return "Brak SDRplay API (albo usługa SDRplay nie działa) – zainstaluj SDRplay API 3.15 ze strony sdrplay.com/api; program sam ponowi start po instalacji."
	case sdrOldAPI:
		return "Za stare SDRplay API – zainstaluj SDRplay API 3.15 (RSP1B wymaga co najmniej 3.14); program sam ponowi start."
	case sdrNoVC:
		return "Brak bibliotek Microsoft Visual C++ (VCRUNTIME140.dll) – zainstaluj „VC++ Redistributable x64” ze strony Microsoft; program sam ponowi start."
	}
	return "rtl_tcp: nieznany błąd"
}

// rtlInfo: co rtl_tcp napisał o odbiorniku (do logu diagnostycznego i ustawień).
type rtlInfo struct {
	V4    bool
	Tuner string
	Lines []string // pierwsze linie wyjścia (log diagnostyczny)
}

type rtlFatal struct{ kind, msg string }

func (e *rtlFatal) Error() string { return e.msg }

var rtlExe = func() string { return filepath.Join(exeDir(), "rtl", exeName("rtl_tcp")) }

func rtlPidFile() string { return filepath.Join(dataDir(), "rtl_tcp.pid") }

var rtlMu sync.Mutex
var rtlCur *exec.Cmd
var rtlCurDone chan error // koniec procesu (cmd.Wait wołane raz, w gorutynie startRTL)
var rtlCurInfo rtlInfo

// stopRTL: zamyka własny rtl_tcp (przy zatrzymaniu widma i wyjściu z programu).
func stopRTL() {
	rtlMu.Lock()
	c, done := rtlCur, rtlCurDone
	rtlCur, rtlCurDone = nil, nil
	rtlMu.Unlock()
	if c != nil && c.Process != nil {
		c.Process.Kill()
		select {
		case <-done:
		case <-time.After(3 * time.Second):
		}
		os.Remove(rtlPidFile())
	}
}

func portFree(port int) bool {
	l, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return false
	}
	l.Close()
	return true
}

// killOwnOrphan: rtl_tcp z poprzedniego uruchomienia sTRXdr (PID zapisany przez nas) – tylko on może być zamknięty.
func killOwnOrphan(port int) {
	b, err := os.ReadFile(rtlPidFile())
	if err != nil {
		return
	}
	pid, _ := strconv.Atoi(strings.TrimSpace(string(b)))
	name, owner := portOwner(port)
	if pid > 0 && owner == pid && (isServerName("rtl", name) || isServerName("rsp", name)) {
		if p, err := os.FindProcess(pid); err == nil {
			p.Kill()
			sdrLogf("SDR: zamknięto pozostawiony własny serwer %s (PID %d)", name, pid)
			time.Sleep(300 * time.Millisecond)
		}
	}
	os.Remove(rtlPidFile())
}

// startRTL: zgodność (testy) – serwer RTL-SDR dla modelu „nie wiem”.
func startRTL(want int) (int, rtlInfo, error) { return startSDRServer("rtl", "", want) }

// runningSDRApps: znane programy SDR uruchomione w systemie (opisy).
func runningSDRApps() []string {
	var out []string
	names := processNames()
	if testProcNames != nil {
		names = testProcNames
	}
	for _, n := range names {
		if d, ok := knownSDRApps[strings.ToLower(n)]; ok {
			out = append(out, d)
		}
	}
	return out
}

// testProcNames: lista procesów w testach.
var testProcNames []string

// rtlRestarts: limit restartów własnego rtl_tcp (3 na minutę).
type rtlRestarts struct{ t []time.Time }

func (r *rtlRestarts) allow(now time.Time) bool {
	k := r.t[:0]
	for _, x := range r.t {
		if now.Sub(x) < time.Minute {
			k = append(k, x)
		}
	}
	r.t = k
	if len(r.t) >= 3 {
		return false
	}
	r.t = append(r.t, now)
	return true
}

var errRTLLimit = errors.New("rtl_tcp kończy się co chwilę – zatrzymano (limit restartów); sprawdź odbiornik i kliknij „Sprawdź ponownie”")
