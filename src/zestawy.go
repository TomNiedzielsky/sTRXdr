// SPDX-License-Identifier: GPL-3.0-only
//
// Zestawy audio (3.2.0): pliki *.sTRXdr z ustawieniami filtrów programu (P.dsp, bez ustawień radia) w folderze
// „zestawy-audio” obok danych programu. Eksport dopisuje datę i godzinę UTC oraz opis; import czyta listę plików
// z folderu (także wrzuconych przez użytkownika – wymiana zestawów między ludźmi). UI: web/zestawy.js.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const (
	zestawExt = ".sTRXdr"
	zestawMax = 64 << 10 // plik zestawu to kilkadziesiąt pozycji – więcej = nie zestaw
)

// Zestaw: zawartość pliku *.sTRXdr.
type Zestaw struct {
	Typ    string          `json:"typ"` // zawsze "zestaw-audio"
	Wersja string          `json:"wersja"`
	UTC    string          `json:"utc"` // RRRR-MM-DD GG:MM UTC
	Opis   string          `json:"opis"`
	DSP    json.RawMessage `json:"dsp"`
}

type zestawPoz struct {
	Plik string `json:"plik"`
	UTC  string `json:"utc"`
	Opis string `json:"opis"`
}

func zestawyDir() string { return filepath.Join(dataDir(), "zestawy-audio") }

// zestawNazwaOK: sama nazwa pliku z rozszerzeniem .sTRXdr (wielkość liter dowolna), bez ścieżki.
func zestawNazwaOK(n string) bool {
	return n != "" && filepath.Base(n) == n && !strings.ContainsAny(n, `/\:`) && n[0] != '.' &&
		strings.EqualFold(filepath.Ext(n), zestawExt)
}

// zestawCzytaj: plik zestawu; błąd, gdy to nie zestaw audio sTRXdr.
func zestawCzytaj(n string) (Zestaw, error) {
	var z Zestaw
	if !zestawNazwaOK(n) {
		return z, errors.New("zła nazwa pliku")
	}
	b, err := os.ReadFile(filepath.Join(zestawyDir(), n))
	if err != nil {
		return z, err
	}
	if len(b) > zestawMax || json.Unmarshal(b, &z) != nil || z.Typ != "zestaw-audio" || len(z.DSP) == 0 || z.DSP[0] != '{' {
		return z, errors.New("to nie jest zestaw audio sTRXdr")
	}
	return z, nil
}

// zestawyLista: zestawy z folderu, najnowsze najpierw; pliki, które nie są zestawem, pomijamy.
func zestawyLista() []zestawPoz {
	out := []zestawPoz{}
	es, _ := os.ReadDir(zestawyDir())
	for _, e := range es {
		if e.IsDir() {
			continue
		}
		if z, err := zestawCzytaj(e.Name()); err == nil {
			out = append(out, zestawPoz{Plik: e.Name(), UTC: z.UTC, Opis: z.Opis})
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].UTC != out[j].UTC {
			return out[i].UTC > out[j].UTC
		}
		return out[i].Plik < out[j].Plik
	})
	return out
}

// zestawZapisz: nowy plik z ustawieniami dsp (obiekt JSON), czasem UTC i opisem; zwraca nazwę pliku.
func zestawZapisz(dsp []byte, opis string, now time.Time) (string, error) {
	var m map[string]any
	if len(dsp) > zestawMax || json.Unmarshal(dsp, &m) != nil || len(m) == 0 {
		return "", errors.New("brak ustawień audio")
	}
	opis = strings.TrimSpace(opis)
	if r := []rune(opis); len(r) > 300 {
		opis = string(r[:300])
	}
	now = now.UTC()
	z := Zestaw{Typ: "zestaw-audio", Wersja: Version, UTC: now.Format("2006-01-02 15:04") + " UTC", Opis: opis, DSP: dsp}
	b, _ := json.MarshalIndent(z, "", " ")
	if err := os.MkdirAll(zestawyDir(), 0o755); err != nil {
		return "", err
	}
	base := "audio-" + now.Format("2006-01-02_1504") + "UTC"
	for i := 1; ; i++ {
		n := base + zestawExt
		if i > 1 {
			n = fmt.Sprintf("%s-%d%s", base, i, zestawExt)
		}
		f, err := os.OpenFile(filepath.Join(zestawyDir(), n), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if errors.Is(err, os.ErrExist) && i < 100 {
			continue
		}
		if err != nil {
			return "", err
		}
		_, err = f.Write(b)
		if cerr := f.Close(); err == nil {
			err = cerr
		}
		return n, err
	}
}

// handleZestawy: /api/zestawy/lista (GET), /api/zestawy/plik/<nazwa> (GET), /api/zestawy/zapisz?opis= (POST, treść = dsp),
// /api/zestawy/folder (POST – otwiera folder w systemie). Zapis i folder tylko z tego komputera.
func handleZestawy(w http.ResponseWriter, r *http.Request) {
	kind, name, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, "/api/zestawy/"), "/")
	if r.Method != http.MethodGet && !isLocalReq(r) {
		http.Error(w, "tylko z komputera", http.StatusForbidden)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	js := func(v any) { w.Header().Set("Content-Type", "application/json"); json.NewEncoder(w).Encode(v) }
	switch {
	case kind == "lista" && r.Method == http.MethodGet:
		js(zestawyLista())
	case kind == "plik" && r.Method == http.MethodGet:
		z, err := zestawCzytaj(name)
		if err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		js(z)
	case kind == "zapisz" && r.Method == http.MethodPost:
		b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, zestawMax))
		if err != nil {
			http.Error(w, "za duży zestaw", http.StatusRequestEntityTooLarge)
			return
		}
		n, err := zestawZapisz(b, r.URL.Query().Get("opis"), time.Now())
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		js(map[string]string{"plik": n, "folder": zestawyDir()})
	case kind == "folder" && r.Method == http.MethodPost:
		_ = os.MkdirAll(zestawyDir(), 0o755)
		openFolder(zestawyDir())
		w.WriteHeader(http.StatusNoContent)
	default:
		http.Error(w, "nieznane polecenie", http.StatusBadRequest)
	}
}
