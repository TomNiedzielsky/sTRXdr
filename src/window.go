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
	"encoding/json"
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
	cmd := exec.Command(exe, browserArgs(url, prof, getConfig().UI)...)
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
// Tylko dwie strony kawy (zakładka „Kup kawę”): po polsku buycoffee.to/sq9tn (BLIK), inne języki buymeacoffee.com/strxdr.
var coffeeURLs = map[string]string{"buycoffee.to": "/sq9tn", "buymeacoffee.com": "/strxdr"}

// coffeeURL: adres do otwarcia albo "" (niedozwolony). Otwieramy stały adres z listy, nie tekst od klienta.
func coffeeURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" {
		return ""
	}
	h := strings.ToLower(u.Host)
	p, ok := coffeeURLs[h]
	if !ok || (u.Path != p && u.Path != p+"/") {
		return ""
	}
	return "https://" + h + p
}

func coffeeURLOK(raw string) bool { return coffeeURL(raw) != "" }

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
	// strony SQ9TN (Ustawienia → Przydatne narzędzia, web/tools.js)
	"https://cw-sq9tn.netlify.app/",
	"https://sq9tn-cluster.netlify.app/",
	"https://feeder-trace-sq9tn.netlify.app/",
	"https://anteny.netlify.app/",
	"https://strxdr.netlify.app/", // Ustawienia → Wersja: „Wersja publiczna” (web/updfix.js)
}

func openSystemURL(raw string) error {
	for _, u := range driverURLs {
		if raw == u {
			return openDefaultBrowser(u)
		}
	}
	c := coffeeURL(raw)
	if c == "" {
		return fmt.Errorf("niedozwolony adres")
	}
	return openDefaultBrowser(c)
}

// browserArgs: parametry okna Chrome (--app). 3.1.0: --disable-popup-blocking – po starcie program sam otwiera
// zapamiętane okna odczepionych modułów (web/modwin.js), bez kliknięcia; to własny profil okna sTRXdr na 127.0.0.1.
// ui = ustawienia okna (Config.UI): zapamiętane miejsce i rozmiar, bo Chrome sam otwiera okno zawsze na pierwszym monitorze.
func browserArgs(url, prof string, ui json.RawMessage) []string {
	a := []string{"--app=" + url, "--user-data-dir=" + prof, "--window-size=" + windowSize(ui),
		"--no-first-run", "--no-default-browser-check", "--disable-features=Translate,MediaRouter",
		"--autoplay-policy=no-user-gesture-required", "--disable-background-timer-throttling",
		"--disable-renderer-backgrounding", "--disable-backgrounding-occluded-windows", "--disable-popup-blocking"}
	if p := windowPos(ui); p != "" {
		a = append(a, "--window-position="+p)
	}
	return a
}

// windowPos: „x,y” z ustawienia winAt (zapisuje web/modwin.js) albo "" (brak, zły zapis, okno zminimalizowane = -32000).
// Odłączony monitor obsługuje okno samo (modRescue).
func windowPos(ui json.RawMessage) string {
	var u struct {
		WinAt []float64 `json:"winAt"`
	}
	if json.Unmarshal(ui, &u) != nil || len(u.WinAt) != 2 {
		return ""
	}
	x, y := int(u.WinAt[0]), int(u.WinAt[1])
	if max(x, -x, y, -y) > 20000 {
		return ""
	}
	return fmt.Sprintf("%d,%d", x, y)
}

// windowSize: „szer,wys” okna z ramką z ustawienia winSz (zapisuje web/modwin.js); brak albo bzdura = 1440,920.
func windowSize(ui json.RawMessage) string {
	var u struct {
		WinSz []float64 `json:"winSz"`
	}
	if json.Unmarshal(ui, &u) != nil || len(u.WinSz) != 2 {
		return "1440,920"
	}
	w, h := int(u.WinSz[0]), int(u.WinSz[1])
	if min(w, h) < 200 || max(w, h) > 20000 {
		return "1440,920"
	}
	return fmt.Sprintf("%d,%d", w, h)
}
