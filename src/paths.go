// SPDX-License-Identifier: GPL-3.0-only
//
// Dane programu: %APPDATA%\sTRXdr (ustawienia, log, nagrania, kopie ustawień radia).
// Wersja przenośna: plik "portable.txt" obok sTRXdr.exe => dane w folderze programu.
package main

import (
	"encoding/json"
	"io"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

var dataDirOnce sync.Once
var dataDirPath string

// dataDirOverride: testy ustawiają katalog tymczasowy.
var dataDirOverride string

func dataDir() string {
	if dataDirOverride != "" {
		return dataDirOverride
	}
	dataDirOnce.Do(func() {
		ex := exeDir()
		dataDirPath = ex
		if !fileExistsAny(filepath.Join(ex, "portable.txt")) {
			switch runtime.GOOS {
			case "windows":
				if ad := os.Getenv("APPDATA"); ad != "" {
					dataDirPath = filepath.Join(ad, "sTRXdr")
				}
			case "linux", "darwin": // ~/.config/sTRXdr (XDG_CONFIG_HOME) / ~/Library/Application Support/sTRXdr; AppImage i .app tylko do odczytu
				if cd, err := os.UserConfigDir(); err == nil {
					dataDirPath = filepath.Join(cd, "sTRXdr")
				}
			}
		}
		os.MkdirAll(dataDirPath, 0o755)
		migrateOld(ex, dataDirPath)
		importS710dr(dataDirPath)
		importS710drOnce(dataDirPath)
	})
	return dataDirPath
}

// migrateOld: przenieś ustawienia/log ze starej wersji (dane obok exe), jeśli w nowym miejscu ich brak.
func migrateOld(from, to string) {
	if from == to {
		return
	}
	for _, n := range []string{"sTRXdr.json", "sTRXdr-log.json"} {
		src, dst := filepath.Join(from, n), filepath.Join(to, n)
		if fileExistsAny(src) && !fileExistsAny(dst) {
			copyFile(src, dst)
		}
	}
	for i := 1; i <= 4; i++ {
		n := filepath.Join("sTRXdr-keyer", "f"+string(rune('0'+i))+".wav")
		src, dst := filepath.Join(from, n), filepath.Join(to, n)
		if fileExistsAny(src) && !fileExistsAny(dst) {
			os.MkdirAll(filepath.Dir(dst), 0o755)
			copyFile(src, dst)
		}
	}
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	if e := out.Close(); err == nil {
		err = e
	}
	return err
}

// exeName: nazwa pliku programu w tym systemie (Windows: z .exe).
func exeName(base string) string {
	if runtime.GOOS == "windows" {
		return base + ".exe"
	}
	return base
}

// desktopDir: Pulpit użytkownika (eksport ADIF / Cabrillo).
func desktopDir() string {
	if desktopDirOverride != "" {
		return desktopDirOverride
	}
	home, _ := os.UserHomeDir()
	if runtime.GOOS == "windows" {
		if up := os.Getenv("USERPROFILE"); up != "" {
			home = up
		}
		for _, n := range []string{"Desktop", "Pulpit", `OneDrive\Desktop`, `OneDrive\Pulpit`} {
			p := filepath.Join(home, n)
			if st, err := os.Stat(p); err == nil && st.IsDir() {
				return p
			}
		}
	}
	p := filepath.Join(home, "Desktop")
	if st, err := os.Stat(p); err == nil && st.IsDir() {
		return p
	}
	if dataDirOverride != "" {
		return dataDirOverride
	}
	return home
}

// importS710dr: pierwsze uruchomienie sTRXdr – kopia ustawień, logu i nagrań keyera z %APPDATA%\s710dr (jeśli są).
// Pliki s710dr zostają nietknięte. W zaimportowanych ustawieniach radio = FT-710, port LAN 8711 → 8713.
func importS710dr(to string) {
	if fileExistsAny(filepath.Join(to, "sTRXdr.json")) {
		return
	}
	ad := os.Getenv("APPDATA")
	if ad == "" {
		return
	}
	from := filepath.Join(ad, "s710dr")
	src := filepath.Join(from, "s710dr.json")
	if !fileExistsAny(src) {
		return
	}
	b, err := os.ReadFile(src)
	if err != nil {
		return
	}
	var m map[string]any
	if json.Unmarshal(b, &m) != nil {
		return
	}
	if r, ok := m["remote"].(map[string]any); ok {
		if p, ok := r["lanPort"].(float64); ok && int(p) == 8711 {
			r["lanPort"] = 8713
		}
	}
	m["radio"] = map[string]any{"model": "ft710", "civAddr": 0x94, "scope": "builtin"}
	m["imported"] = src
	out, _ := json.MarshalIndent(m, "", "  ")
	if os.WriteFile(filepath.Join(to, "sTRXdr.json"), out, 0o600) != nil {
		return
	}
	if l := filepath.Join(from, "s710dr-log.json"); fileExistsAny(l) && !fileExistsAny(filepath.Join(to, "sTRXdr-log.json")) {
		copyFile(l, filepath.Join(to, "sTRXdr-log.json"))
	}
	for i := 1; i <= 4; i++ {
		f := "f" + string(rune('0'+i)) + ".wav"
		if s := filepath.Join(from, "s710dr-keyer", f); fileExistsAny(s) {
			os.MkdirAll(filepath.Join(to, "sTRXdr-keyer"), 0o755)
			copyFile(s, filepath.Join(to, "sTRXdr-keyer", f))
		}
	}
	log.Printf("sTRXdr: zaimportowano ustawienia z %s", src)
}

// importS710drOnce: 2.0.0 (t535) – jednorazowo także wtedy, gdy sTRXdr ma już ustawienia (wcześniejsze wersje importowały
// tylko przy pierwszym starcie): ustawienia użytkownika z %APPDATA%\s710dr\s710dr.json – stacja i QRZ/HamQTH (puste pola),
// klaster (bez znaku – znak jest tylko w „Stacja i QRZ”), QMB, moduły FT-710 (CW/FT8/PSK/SSTV), ustawienia okna (bez wyboru
// urządzeń audio – identyfikatory Chrome są inne dla każdego programu), log i nagrania keyera, jeśli w sTRXdr ich brak.
// Nadawanie (tx.enabled) i dostęp zdalny NIE są przenoszone. s710dr – tylko odczyt. Znacznik: s710dr-import.done.
func importS710drOnce(to string) {
	mark := filepath.Join(to, "s710dr-import.done")
	if fileExistsAny(mark) {
		return
	}
	ad := os.Getenv("APPDATA")
	if ad == "" {
		return
	}
	from := filepath.Join(ad, "s710dr")
	if n := mergeS710dr(filepath.Join(from, "s710dr.json"), filepath.Join(to, "sTRXdr.json")); n != "" {
		log.Printf("sTRXdr: przeniesiono z s710dr: %s", n)
	}
	if l := filepath.Join(from, "s710dr-log.json"); fileExistsAny(l) {
		dst := filepath.Join(to, "sTRXdr-log.json")
		if st, err := os.Stat(dst); err != nil || st.Size() < 8 {
			copyFile(l, dst)
		}
	}
	for i := 1; i <= 4; i++ {
		f := "f" + string(rune('0'+i)) + ".wav"
		if s := filepath.Join(from, "s710dr-keyer", f); fileExistsAny(s) && !fileExistsAny(filepath.Join(to, "sTRXdr-keyer", f)) {
			os.MkdirAll(filepath.Join(to, "sTRXdr-keyer"), 0o755)
			copyFile(s, filepath.Join(to, "sTRXdr-keyer", f))
		}
	}
	os.WriteFile(mark, []byte(time.Now().Format(time.RFC3339)), 0o644)
}

// mergeS710dr: scalenie JSON (mapy) – zwraca opis przeniesionych części ("" = nic).
func mergeS710dr(src, dst string) string {
	b, err := os.ReadFile(src)
	if err != nil {
		return ""
	}
	var s map[string]any
	if json.Unmarshal(b, &s) != nil {
		return ""
	}
	db, err := os.ReadFile(dst)
	if err != nil {
		return "" // brak sTRXdr.json – obsługuje importS710dr (pełna kopia)
	}
	var d map[string]any
	if json.Unmarshal(db, &d) != nil {
		return ""
	}
	var done []string
	obj := func(m map[string]any, k string) map[string]any {
		if v, ok := m[k].(map[string]any); ok {
			return v
		}
		return nil
	}
	empty := func(v any) bool {
		switch x := v.(type) {
		case nil:
			return true
		case string:
			return strings.TrimSpace(x) == ""
		case float64:
			return x == 0
		case bool:
			return !x
		}
		return false
	}
	// pola puste w sTRXdr ← s710dr
	fill := func(k string, skip ...string) {
		so, do := obj(s, k), obj(d, k)
		if so == nil {
			return
		}
		if do == nil {
			do = map[string]any{}
			d[k] = do
		}
		n := 0
	next:
		for f, v := range so {
			for _, x := range skip {
				if f == x {
					continue next
				}
			}
			if empty(do[f]) && !empty(v) {
				do[f] = v
				n++
			}
		}
		if n > 0 {
			done = append(done, k)
		}
	}
	fill("station")
	fill("lookup")
	fill("cluster", "call")
	fill("contest")
	fill("cw")
	fill("ft8")
	fill("sstv")
	if q, ok := s["qmb"].([]any); ok {
		allEmpty := true
		if dq, ok := d["qmb"].([]any); ok {
			for _, e := range dq {
				if m, ok := e.(map[string]any); ok && !empty(m["f"]) {
					allEmpty = false
				}
			}
		}
		if allEmpty {
			d["qmb"] = q
			done = append(done, "qmb")
		}
	}
	// moduły FT-710 (CW/FT8/PSK/SSTV) – tylko brakujące
	if sm := obj(s, "modes"); sm != nil {
		mb := obj(d, "modesBy")
		if mb == nil {
			mb = map[string]any{}
			d["modesBy"] = mb
		}
		ft := obj(mb, "ft710")
		if ft == nil {
			ft = map[string]any{}
			mb["ft710"] = ft
		}
		n := 0
		for _, k := range []string{"cwConf", "ft8Conf", "sstvConf", "pskConf"} {
			if v, ok := sm[k].(map[string]any); ok && len(v) > 0 {
				if cur, ok := ft[k].(map[string]any); !ok || len(cur) == 0 {
					ft[k] = v
					n++
				}
			}
		}
		if model, _ := obj(d, "radio")["model"].(string); model == "" || model == "ft710" {
			dm := obj(d, "modes")
			if dm == nil {
				dm = map[string]any{}
				d["modes"] = dm
			}
			for _, k := range []string{"cwConf", "ft8Conf", "sstvConf", "pskConf"} {
				if v, ok := sm[k].(map[string]any); ok && len(v) > 0 {
					if cur, ok := dm[k].(map[string]any); !ok || len(cur) == 0 {
						dm[k] = v
						n++
					}
				}
			}
		}
		if n > 0 {
			done = append(done, "modes")
		}
	}
	// ustawienia okna: s710dr nadpisuje, oprócz urządzeń audio (inne ID w każdym programie)
	if su := obj(s, "ui"); len(su) > 0 {
		du := obj(d, "ui")
		if du == nil {
			du = map[string]any{}
		}
		for k, v := range su {
			switch k {
			case "aIn", "aOut", "txMic", "txOut":
				continue
			}
			du[k] = v
		}
		d["ui"] = du
		d["uiImport"] = time.Now().Format("20060102150405")
		done = append(done, "ui")
	}
	if len(done) == 0 {
		return ""
	}
	d["imported"] = src
	out, err := json.MarshalIndent(d, "", "  ")
	if err != nil || os.WriteFile(dst, out, 0o600) != nil {
		return ""
	}
	return strings.Join(done, ", ")
}
