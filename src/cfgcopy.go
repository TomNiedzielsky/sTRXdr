// SPDX-License-Identifier: GPL-3.0-only
// Kopia ustawień programu (3.6, prośba Tomka 28.12): jeden plik ze wszystkimi ustawieniami (radio, profile, wygląd, audio, pamięci, stacja).
// Zapis na Pulpit. Wczytanie działa dopiero przy następnym starcie: plik czeka w folderze danych i loadConfig bierze go zamiast
// bieżących ustawień (w działającym programie połowa modułów miałaby stare, połowa nowe ustawienia).
// Do kopii NIE wchodzą i przy wczytaniu zostają z tego komputera: hasła i klucze, dostęp zdalny (PIN, sesje), zgoda na nadawanie,
// numer statystyk i stan chwilowy modułów. Test: cfgcopy_test.go; okno: web/cfgcopy.js.
package main

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

const cfgCopyTyp = "ustawienia-sTRXdr"

type cfgCopy struct {
	Typ        string          `json:"typ"`
	Wersja     string          `json:"wersja"`
	UTC        string          `json:"utc"`
	Ustawienia json.RawMessage `json:"ustawienia"`
}

func cfgCopyPending() string { return filepath.Join(dataDir(), "sTRXdr-wczytaj.json") }

// cfgCopyKeep: pola, których kopia nie przenosi, przepisane z from do to.
func cfgCopyKeep(to *Config, from Config) {
	src := secretFields(&from)
	for i, p := range secretFields(to) {
		*p = *src[i]
	}
	to.Remote, to.Stats, to.TX.Enabled = from.Remote, from.Stats, from.TX.Enabled
	to.Modes.Active, to.Modes.Saved = from.Modes.Active, from.Modes.Saved
	to.Imported, to.UIImport, to.Thanks = from.Imported, from.UIImport, from.Thanks
	to.Radio.InstStamp = from.Radio.InstStamp
}

func cfgCopyMake(c Config, now time.Time) []byte {
	cfgCopyKeep(&c, Config{})
	u, _ := json.Marshal(c)
	b, _ := json.MarshalIndent(cfgCopy{Typ: cfgCopyTyp, Wersja: Version, UTC: now.UTC().Format("2006-01-02 15:04") + " UTC", Ustawienia: u}, "", " ")
	return b
}

// cfgCopyRead: ustawienia z kopii nałożone na domyślne (starsza kopia nie ma nowych pól), z polami tego komputera z cur.
func cfgCopyRead(b []byte, cur Config) (Config, error) {
	var k cfgCopy
	c := defaultConfig()
	if json.Unmarshal(b, &k) != nil || k.Typ != cfgCopyTyp || len(k.Ustawienia) == 0 || k.Ustawienia[0] != '{' {
		return cur, errors.New("to nie jest kopia ustawień sTRXdr")
	}
	if err := json.Unmarshal(k.Ustawienia, &c); err != nil {
		return cur, errors.New("uszkodzona kopia ustawień")
	}
	cfgCopyKeep(&c, cur)
	c.V2, c.FirstRunDone = true, true
	return c, nil
}

// cfgCopyApply: wołane w loadConfig – gdy czeka wczytana kopia, zastępuje c. Plik znika od razu, więc zła kopia nie zatrzyma kolejnych startów;
// poprzednie ustawienia zostają w sTRXdr-przed-wczytaniem.json.
func cfgCopyApply(c *Config) bool {
	b, err := os.ReadFile(cfgCopyPending())
	if err != nil {
		return false
	}
	_ = os.Remove(cfgCopyPending())
	n, err := cfgCopyRead(b, *c)
	if err != nil {
		log.Printf("kopia ustawień: %v", err)
		return false
	}
	if old, err := os.ReadFile(cfgPath()); err == nil {
		_ = writeFileAtomic(filepath.Join(dataDir(), "sTRXdr-przed-wczytaniem.json"), old, 0o600)
	}
	if len(n.UI) > 0 {
		n.UIImport = time.Now().Format("20060102150405") // okno raz bierze wygląd z pliku zamiast swojej pamięci (web/app.js)
	}
	*c = n
	log.Print("kopia ustawień: wczytana")
	return true
}

// handleCfgCopy: POST /api/cfgcopy/zapisz (plik na Pulpit), POST /api/cfgcopy/wczytaj (treść pliku). Tylko z tego komputera.
func handleCfgCopy(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost || !isLocalReq(r) {
		http.Error(w, "tylko z komputera", http.StatusForbidden)
		return
	}
	fail := func(err error) { http.Error(w, err.Error(), http.StatusBadRequest) }
	out := map[string]string{}
	switch filepath.Base(r.URL.Path) {
	case "zapisz":
		now := time.Now()
		out["plik"] = filepath.Join(desktopDir(), "sTRXdr-ustawienia-"+now.Format("2006-01-02_150405")+".json")
		if err := writeFileAtomic(out["plik"], cfgCopyMake(getConfig(), now), 0o600); err != nil {
			fail(err)
			return
		}
	case "wczytaj":
		b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 4<<20))
		if err == nil {
			_, err = cfgCopyRead(b, getConfig())
		}
		if err == nil {
			err = writeFileAtomic(cfgCopyPending(), b, 0o600)
		}
		if err != nil {
			fail(err)
			return
		}
	default:
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(out)
}
