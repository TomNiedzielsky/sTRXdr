package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"
)

// Jeden dziennik programu: sTRXdr-diag.txt w katalogu danych (diag.go, rotacja ~2 MB, poprzedni sTRXdr-diag-1.txt).
// To plik, który użytkownik wysyła autorowi (Ustawienia → Diagnostyka / Kontakt). Trafia tu wszystko:
// ramki CAT, log.Printf programu (start, połączenia klientów, audio, zmiany ustawień, powód wyjścia), STAT,
// zdarzenia, ślad awarii z poprzedniego uruchomienia (crashlog.go) i raport zawieszenia (hang.go).
// Osobnych plików sTRXdr.log / -crash.log / -hang.log już nie ma (zapis na os.Stdout przy -H windowsgui
// kończył się błędem i dawał pusty sTRXdr.log; teraz zapis do pliku jest niezależny od konsoli).

// setupRunLog kieruje log.Printf do wspólnego dziennika i sprząta pozostałości po starych plikach dziennika.
func setupRunLog(dir string) {
	log.SetOutput(diag)
	log.SetFlags(0) // czas dopisuje dziennik (z milisekundami)
	removeLegacyLogs(dir)
}

// removeLegacyLogs: puste sTRXdr.log (od 5.12.2026 przez błąd zapisu zostawał 0 B) mylą przy wysyłaniu logu – usuwamy je.
func removeLegacyLogs(dir string) {
	for _, n := range []string{"sTRXdr.log", "sTRXdr-1.log"} {
		p := filepath.Join(dir, n)
		if st, err := os.Stat(p); err == nil && st.Size() == 0 {
			os.Remove(p)
		}
	}
}

// ---- zmiany ustawień (bez PIN-u, haseł i kluczy) ----

var secretKeyRe = regexp.MustCompile("(?i)pass|pin|token|key|secret|sesid|session")

func cfgFlat(c Config) map[string]string {
	out := map[string]string{}
	b, _ := json.Marshal(c)
	var m map[string]any
	json.Unmarshal(b, &m)
	var walk func(p string, v any)
	walk = func(p string, v any) {
		if mm, ok := v.(map[string]any); ok {
			for k, vv := range mm {
				walk(strings.TrimPrefix(p+"."+k, "."), vv)
			}
			return
		}
		out[p] = fmt.Sprint(v)
	}
	walk("", m)
	return out
}

func isSecretKey(k string) bool {
	for _, part := range strings.Split(k, ".") {
		if secretKeyRe.MatchString(part) {
			return true
		}
	}
	return false
}

// logConfigDiff zapisuje zmienione ustawienia; wartości poufne są ukryte, układ UI (klucz "ui") pomijany.
func logConfigDiff(before, after Config) {
	a, b := cfgFlat(before), cfgFlat(after)
	keys := map[string]bool{}
	for k := range a {
		keys[k] = true
	}
	for k := range b {
		keys[k] = true
	}
	ks := make([]string, 0, len(keys))
	for k := range keys {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	var ch []string
	for _, k := range ks {
		if a[k] == b[k] || k == "ui" || strings.HasPrefix(k, "ui.") || k == "stats.last" || k == "stats.id" {
			continue
		}
		if isSecretKey(k) {
			ch = append(ch, k+" zmienione")
		} else {
			ch = append(ch, fmt.Sprintf("%s: %s → %s", k, a[k], b[k]))
		}
	}
	if len(ch) > 0 {
		log.Printf("ustawienia: %s", strings.Join(ch, "; "))
	}
}

var (
	cfgLogMu  sync.Mutex
	cfgLogged *Config
)

// logConfigChange porównuje z ostatnio zapisanym stanem (wołane po setConfig).
func logConfigChange(c Config) {
	cfgLogMu.Lock()
	defer cfgLogMu.Unlock()
	if cfgLogged != nil {
		logConfigDiff(*cfgLogged, c)
	}
	cp := c
	cfgLogged = &cp
}

// ---- audio (stan toru odbioru zgłaszany przez okno PC) ----

var audioKvRe = regexp.MustCompile("(?:^| )([A-Za-z]+)=([^ ]*)")

var (
	audioLogMu sync.Mutex
	audioLast  map[string]string
)

func logAudioDiag(t string) {
	f := map[string]string{}
	for _, m := range audioKvRe.FindAllStringSubmatch(t, -1) {
		f[m[1]] = m[2]
	}
	cur := map[string]string{"rx": f["rx"], "in": f["in"], "out": f["out"]}
	audioLogMu.Lock()
	defer audioLogMu.Unlock()
	if audioLast == nil || cur["rx"] != audioLast["rx"] || cur["in"] != audioLast["in"] || cur["out"] != audioLast["out"] {
		log.Printf("audio: rx=%s in=%s out=%s", cur["rx"], cur["in"], cur["out"])
	}
	audioLast = cur
}

// ---- cykliczny STAT ----

var (
	startedAt = time.Now()
	hubRef    *Hub
)

func statLine() string {
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	cs := cat.State()
	frames, fps := hubRef.Counters()
	return fmt.Sprintf("STAT: praca %s, pamięć %d MB (system %d MB), gorutyny %d, CAT %v (%s), widmo ramek %d, fps %.1f, klienci %d",
		time.Since(startedAt).Round(time.Second), ms.Alloc>>20, ms.Sys>>20, runtime.NumGoroutine(),
		cs.Connected, cs.Port, frames, fps, len(clients.List()))
}

func statLoop(every time.Duration) {
	for range time.Tick(every) {
		log.Print(statLine())
	}
}

// handleStacks: GET /api/stacks (tylko lokalnie) – zrzut stosów gorutyn na żądanie, do dziennika (to samo co przy zawieszeniu).
func handleStacks(w http.ResponseWriter, r *http.Request) {
	if !isLocalReq(r) {
		http.Error(w, "tylko lokalnie", http.StatusForbidden)
		return
	}
	diagBlock(stackReport("zrzut na żądanie (/api/stacks)"))
	fmt.Fprintln(w, "ok – zrzut zapisany w dzienniku diagnostycznym")
}
