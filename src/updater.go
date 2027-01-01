// SPDX-License-Identifier: GPL-3.0-only
// 2.2.1 (t646u): auto-aktualizator – zakładka Wersja → „Sprawdź aktualizacje”. Manifest latest.json na stronie
// programu (Netlify); gdy jest nowsza wersja: pobranie instalatora (wspólne dlState/fetchTo z tłumaczem) do TEMP,
// PTT wyłączone, uruchomienie instalatora, zamknięcie programu (shutdown: TX0, przywrócenie radia, zamknięcie CAT/audio).
// Nadawanie blokuje aktualizację. Instalator tylko przez HTTPS z zaufanego hosta.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

var updateManifestURL = "https://strxdr.netlify.app/latest.json" // podmieniane w testach

// updManifest: {"version":"2.2.1","url":"https://strxdr.netlify.app/download/sTRXdr-2.2.1-setup.exe","notes":"..."}
type updManifest struct {
	Version string `json:"version"`
	URL     string `json:"url"`    // instalator Windows
	Sha256  string `json:"sha256"` // 3.0.5: suma SHA-256 instalatora Windows (wymagana)
	Notes   string `json:"notes"`
	Linux   struct {
		URL    string `json:"url"` // AppImage x86_64
		Sha256 string `json:"sha256"`
	} `json:"linux"`
	Mac struct {
		URL    string `json:"url"` // sTRXdr.app w zip (jedna wersja uniwersalna: Intel + Apple M)
		Sha256 string `json:"sha256"`
	} `json:"mac"`
	Android struct { // 3.0.3 (t995u): APK telefonu ma własny numer wersji
		URL     string `json:"url"`
		Version string `json:"version"`
	} `json:"android"`
}

// pkgURL: plik aktualizacji dla tego systemu (Linux: AppImage, macOS: zip z aplikacją, Windows: instalator).
func (m updManifest) pkgURL() string {
	switch runtime.GOOS {
	case "linux":
		return m.Linux.URL
	case "darwin":
		return m.Mac.URL
	}
	return m.URL
}

// pkgSum: suma SHA-256 pliku z pkgURL (małe litery; "" = brak lub zły zapis).
func (m updManifest) pkgSum() string {
	s := m.Sha256
	switch runtime.GOOS {
	case "linux":
		s = m.Linux.Sha256
	case "darwin":
		s = m.Mac.Sha256
	}
	s = strings.ToLower(strings.TrimSpace(s))
	if !reSHA256.MatchString(s) {
		return ""
	}
	return s
}

var reSHA256 = regexp.MustCompile(`^[0-9a-f]{64}$`)

// updDest: gdzie pobrać aktualizację. Linux: obok bieżącego AppImage (podmiana przez rename).
func updDest(version string) string {
	v := strings.TrimPrefix(version, "v")
	if runtime.GOOS == "linux" {
		if ai := os.Getenv("APPIMAGE"); ai != "" {
			return ai + ".new"
		}
		return filepath.Join(os.TempDir(), "sTRXdr-"+v+"-x86_64.AppImage")
	}
	if runtime.GOOS == "darwin" {
		return filepath.Join(os.TempDir(), "sTRXdr-"+v+"-macOS.zip")
	}
	return filepath.Join(os.TempDir(), "sTRXdr-"+v+"-setup.exe")
}

var updState struct {
	dlState
	phase string // "" | downloading | launching
	code  string // kod ostatniego błędu (tłumaczony w UI)
	m     updManifest
}

// updError: błąd z kodem dla UI (PL/ENG): net, bad, tx, trust, busy, dl, run. Tekst PL – do dziennika.
type updError struct{ Code, Msg string }

func (e *updError) Error() string { return e.Msg }

func updErrf(code, format string, a ...any) error { return &updError{code, fmt.Sprintf(format, a...)} }

// updCode: kod błędu ("" = brak/nieznany).
func updCode(err error) string {
	var ue *updError
	if errors.As(err, &ue) {
		return ue.Code
	}
	return ""
}

// Wstrzykiwane w testach.
var (
	updTrusted   = trustedUpdateURL
	updShutdown  = shutdown
	updLaunch    = launchInstaller
	exitFunc     = os.Exit
	updExitDelay = 500 * time.Millisecond // przeglądarka zdąży odebrać ostatni stan
	updCl        = &http.Client{Timeout: 10 * time.Second, Transport: offlineRT{http.DefaultTransport}}
)

var reSemver = regexp.MustCompile(`^v?(\d+)\.(\d+)\.(\d+)$`)

// semverParse: "2.2.1" / "v2.2.1" → [2 2 1]; ok=false dla innego formatu.
func semverParse(v string) ([3]int, bool) {
	var out [3]int
	m := reSemver.FindStringSubmatch(strings.TrimSpace(v))
	if m == nil {
		return out, false
	}
	for i := range out {
		out[i], _ = strconv.Atoi(m[i+1])
	}
	return out, true
}

// semverNewer: true, gdy a > b (oba w formacie X.Y.Z).
func semverNewer(a, b string) bool {
	x, ok1 := semverParse(a)
	y, ok2 := semverParse(b)
	if !ok1 || !ok2 {
		return false
	}
	for i := range x {
		if x[i] != y[i] {
			return x[i] > y[i]
		}
	}
	return false
}

// trustedUpdateURL: instalator tylko przez HTTPS ze strony programu lub z GitHub Releases
// naszego repozytorium (3.0.5: nie z dowolnego repozytorium na GitHubie).
func trustedUpdateURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.User != nil || strings.Contains(u.Path, "..") {
		return false
	}
	switch strings.ToLower(u.Hostname()) {
	case "strxdr.netlify.app":
		return true
	case "github.com":
		return strings.HasPrefix(strings.ToLower(u.Path), "/tomniedzielsky/strxdr/releases/")
	}
	return false
}

// updTxBusy: radio nadaje (PTT, CW, SSTV, PSK31, RTTY, FT8) – aktualizacja zablokowana.
func updTxBusy() bool {
	return ptt.State().On || cwSending() || sstvSending() || pskSending() || rttySending()
}

var errUpdTX = &updError{"tx", "radio nadaje – zakończ nadawanie i spróbuj ponownie"}

// updCheck: pobranie manifestu i porównanie z bieżącą wersją.
func updCheck() (updManifest, bool, error) { return updCheckAt(updateManifestURL) }

func updCheckAt(from string) (updManifest, bool, error) {
	var m updManifest
	resp, err := updCl.Get(from)
	if err != nil {
		return m, false, updErrf("net", "brak połączenia ze stroną programu (%v)", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return m, false, updErrf("net", "strona programu: HTTP %d", resp.StatusCode)
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&m); err != nil {
		return m, false, updErrf("bad", "zły plik informacji o wersji")
	}
	if _, ok := semverParse(m.Version); !ok {
		return m, false, updErrf("bad", "zły numer wersji w pliku informacji")
	}
	newer := semverNewer(m.Version, Version)
	updState.Lock()
	updState.m = m
	updState.Unlock()
	return m, newer, nil
}

// updInstall: w tle – pobranie instalatora, potem uruchomienie i zamknięcie programu.
func updInstall(m updManifest) error {
	if !semverNewer(m.Version, Version) {
		return updErrf("latest", "masz najnowszą wersję (%s)", Version)
	}
	if updTxBusy() {
		return errUpdTX
	}
	if !updTrusted(m.pkgURL()) {
		return updErrf("trust", "niezaufany adres instalatora (dozwolone tylko https://strxdr.netlify.app lub GitHub)")
	}
	sum := m.pkgSum()
	if sum == "" {
		return updErrf("trust", "brak sumy kontrolnej SHA-256 instalatora w latest.json")
	}
	if !updState.begin() {
		return updErrf("busy", "pobieranie już trwa")
	}
	updState.Lock()
	updState.phase, updState.code = "downloading", ""
	updState.Unlock()
	go func() {
		dst := updDest(m.Version)
		err := fetchTo(&updState.dlState, m.pkgURL(), dst, filepath.Base(dst))
		if err == nil && !fileOK(dst, 1) {
			err = errors.New("pusty plik instalatora")
		}
		if err == nil {
			if got, e := fileSHA256(dst); e != nil || got != sum {
				os.Remove(dst)
				err = fmt.Errorf("suma SHA-256 instalatora się nie zgadza (plik uszkodzony lub podmieniony)")
			}
		}
		if err != nil {
			err = &updError{"dl", err.Error()}
		}
		if err == nil && updTxBusy() {
			err = errUpdTX
		}
		if err == nil {
			err = updRun(dst)
		}
		updState.Lock()
		updState.phase, updState.code = "", updCode(err)
		updState.Unlock()
		updState.finish("AKTUALIZACJA", err)
	}()
	return nil
}

// updRun: PTT wyłączone, instalator uruchomiony, potem pełne zamknięcie programu i wyjście procesu.
// Gdy instalatora nie da się uruchomić – program działa dalej (błąd w stanie).
func updRun(path string) error {
	updState.Lock()
	updState.phase = "launching"
	updState.Unlock()
	time.Sleep(updExitDelay) // UI pokazuje „Uruchamianie instalatora…”
	ptt.ForceOff("aktualizacja programu")
	if err := updLaunch(path); err != nil {
		return updErrf("run", "nie udało się uruchomić instalatora: %v", err)
	}
	log.Printf("AKTUALIZACJA: uruchomiono %s – zamykam program", path)
	updShutdown("aktualizacja programu")
	time.Sleep(updExitDelay)
	exitFunc(0)
	return nil
}

func updStatus() map[string]any {
	updState.Lock()
	m, ph, code := updState.m, updState.phase, updState.code
	updState.Unlock()
	return updState.view(map[string]any{"current": Version, "phase": ph, "latest": m.Version, "notes": m.Notes, "code": code})
}

var updMu sync.Mutex // jedno sprawdzenie naraz

// handleUpdate: /api/update/check | status | install – tylko z tego komputera.
func handleUpdate(w http.ResponseWriter, r *http.Request) {
	if !isLocalReq(r) {
		http.Error(w, "tylko lokalnie", http.StatusForbidden)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	enc := json.NewEncoder(w)
	op := strings.TrimPrefix(r.URL.Path, "/api/update/")
	if op != "status" && r.Method != http.MethodPost {
		http.Error(w, "POST", http.StatusMethodNotAllowed)
		return
	}
	switch op {
	case "status":
		enc.Encode(updStatus())
	case "check", "install":
		updMu.Lock()
		chk, fix := updCheck, r.URL.Query().Get("fix") == "1"
		if fix {
			chk = updCheckFix // updfix.go
		}
		m, newer, err := chk()
		updMu.Unlock()
		if fix && op == "check" {
			fixChecked(m, newer) // fixhit.go
		}
		out := updStatus()
		out["newer"] = newer
		if err == nil && newer && op == "install" {
			if err = updInstall(m); err == nil && fix {
				fixAgreed(m)
			}
			out = updStatus()
			out["newer"] = true
		}
		if err != nil {
			out["err"], out["code"] = err.Error(), updCode(err)
		}
		enc.Encode(out)
	default:
		http.NotFound(w, r)
	}
}
