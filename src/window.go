// SPDX-License-Identifier: GPL-3.0-only
//
// Okno programu = przeglądarka w trybie aplikacji (Chrome; Edge tylko gdy brak Chrome) z WŁASNYM
// profilem (%LOCALAPPDATA%\sTRXdr\sTRXdr-browser). Dzięki osobnemu profilowi:
//   - proces okna jest nasz – przy zamknięciu programu zamykamy go razem z audio,
//   - po awarii pozostałe procesy z tym profilem są zamykane przy następnym starcie
//     (przyczyna „podwójnego audio” w v0.3: drugie okno/proces Edge grał dalej),
//   - drugie uruchomienie sTRXdr nie otwiera drugiego okna, gdy pierwsze działa.
//
// Zamknięcie okna kończy program (po 8 s bez okna – odświeżenie strony nie zamyka).
package main

import (
	"fmt"
	"log"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

const browserMarker = "sTRXdr-browser"

var (
	winMu      sync.Mutex
	winCmd     *exec.Cmd
	winOwned   bool // program sam otworzył okno -> zamknięcie okna kończy program
	winLastPC  time.Time
	winQuitSet bool
)

func browserProfileDir() string {
	if runtime.GOOS != "windows" {
		return filepath.Join(dataDir(), browserMarker) // Linux: ~/.config/sTRXdr, macOS: ~/Library/Application Support/sTRXdr
	}
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		base = dataDir()
	}
	return filepath.Join(base, "sTRXdr", browserMarker)
}

func findBrowser() string {
	if runtime.GOOS != "windows" {
		return findBrowserUnix()
	}
	var chrome, edge []string
	for _, env := range []string{"ProgramFiles", "ProgramFiles(x86)", "LocalAppData"} {
		if b := os.Getenv(env); b != "" {
			chrome = append(chrome, filepath.Join(b, `Google\Chrome\Application\chrome.exe`))
			edge = append(edge, filepath.Join(b, `Microsoft\Edge\Application\msedge.exe`))
		}
	}
	for _, p := range append(chrome, edge...) {
		if fileExistsAny(p) {
			return p
		}
	}
	return ""
}

// openWindow: okno aplikacji. Zwraca false, gdy nie znaleziono Chrome/Edge (wtedy domyślna przeglądarka).
func openWindow(url string) bool {
	winMu.Lock()
	defer winMu.Unlock()
	if winCmd != nil && winCmd.ProcessState == nil && winCmd.Process != nil && time.Since(winLastPC) < 10*time.Second {
		return true // okno już działa
	}
	exe := findBrowser()
	if exe == "" {
		_ = openDefaultBrowser(url)
		return false
	}
	prof := browserProfileDir()
	os.MkdirAll(prof, 0o755)
	args := []string{"--app=" + url, "--user-data-dir=" + prof, "--window-size=1440,920",
		"--no-first-run", "--no-default-browser-check", "--disable-features=Translate,MediaRouter",
		"--autoplay-policy=no-user-gesture-required", "--disable-background-timer-throttling",
		"--disable-renderer-backgrounding", "--disable-backgrounding-occluded-windows"}
	cmd := exec.Command(exe, args...)
	if runtime.GOOS == "darwin" {
		cmd = exec.Command("open", macOpenArgs(exe, args)...)
	}
	browserProcAttr(cmd) // Linux: osobna grupa procesów (Ctrl+C w terminalu nie zamyka okna przed programem)
	if err := cmd.Start(); err != nil {
		log.Printf("okno: %v", err)
		return false
	}
	winCmd, winOwned = cmd, true
	winLastPC = time.Now()
	go cmd.Wait()
	log.Printf("okno: %s (profil %s)", filepath.Base(exe), prof)
	return true
}

// macOpenArgs: macOS – przeglądarkę uruchamia system (open -n -a …), a nie sTRXdr jako proces potomny.
// Inaczej macOS (TCC) uznaje sTRXdr za „odpowiedzialny proces” przy prośbie Chrome o mikrofon, a sTRXdr nie ma
// podpisu Apple – Chrome był zamykany (SIGABRT), a zgoda na mikrofon się nie zapisywała (zgłoszenia 3.0.2–3.0.4).
// -n: nowa instancja z własnym profilem, nawet gdy zwykły Chrome użytkownika już działa (bez -n argumenty
// trafiłyby do działającego Chrome i zostałyby pominięte).
func macOpenArgs(exe string, args []string) []string {
	app := exe
	if i := strings.Index(exe, ".app/Contents/MacOS/"); i >= 0 {
		app = exe[:i+len(".app")]
	}
	return append([]string{"-n", "-a", app, "--args"}, args...)
}

// killBrowserWindows: zamknij procesy przeglądarki z profilem sTRXdr (okno + procesy audio/GPU).
func killBrowserWindows() {
	winMu.Lock()
	cmd := winCmd
	winCmd = nil
	winMu.Unlock()
	killBrowserExtras(cmd)
}

// pcClientSeen / pcClientGone: śledzenie okna PC (zamknięcie okna => koniec programu).
func pcClientSeen() {
	winMu.Lock()
	winLastPC = time.Now()
	winMu.Unlock()
}

func pcClientGone(stillLocalPC func() bool) {
	winMu.Lock()
	owned := winOwned
	winMu.Unlock()
	if !owned {
		return
	}
	go func() {
		time.Sleep(8 * time.Second)
		if stillLocalPC() {
			return
		}
		log.Printf("okno zamknięte – kończę program")
		shutdown("zamknięcie okna")
		os.Exit(0)
	}()
}

// openSystemURL: otwiera adres w domyślnej przeglądarce systemu (nie w oknie sTRXdr).
// Tylko https://buycoffee.to/sq9tn (zakładka „Kup kawę” i instalator).
func coffeeURLOK(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || strings.ToLower(u.Host) != "buycoffee.to" {
		return false
	}
	return u.Path == "/sq9tn" || u.Path == "/sq9tn/"
}

// 2.0.0: stałe adresy sterowników FTDI (widmo FT-710 przez USB / przyszłe SDR) – tylko z tej listy.
var driverURLs = []string{
	"https://ftdichip.com/drivers/d2xx-drivers/",
	"https://ftdichip.com/wp-content/uploads/2025/06/LibFT4222-v1.4.8.zip",
	"https://ftdichip.com/products/ft4222h/#tab-downloads_tab",
	"https://ftdichip.com/products/ft4222h/",
	"https://ftdichip.com/software-examples/ft4222h-software-examples/",
	// sTRXdr: zewnętrzne SDR i sterownik CP210x (IC-7300/FTDX101D)
	"https://www.rtl-sdr.com/qsg",
	"https://zadig.akeo.ie/",
	"https://osmocom.org/projects/rtl-sdr/wiki",
	"https://www.sdrplay.com/downloads/",
	"https://github.com/SDRplay/RSPTCPServer",
	"https://www.silabs.com/developer-tools/usb-to-uart-bridge-vcp-drivers",
	"https://www.gnu.org/licenses/gpl-3.0.html",
}

func openSystemURL(raw string) error {
	for _, u := range driverURLs {
		if raw == u {
			return openDefaultBrowser(u)
		}
	}
	if !coffeeURLOK(raw) {
		return fmt.Errorf("niedozwolony adres")
	}
	return openDefaultBrowser("https://buycoffee.to/sq9tn")
}
