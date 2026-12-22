// SPDX-License-Identifier: GPL-3.0-only
//
// Zestawy audio (3.2.0): pliki *.sTRXdr z ustawieniami filtrów programu (P.dsp, bez ustawień radia) w folderze
// „zestawy-audio” obok danych programu. Plik nazywa się tak, jak wpisał użytkownik (bez nazwy: data UTC); czas UTC jest w środku; import czyta listę plików
// z folderu (także wrzuconych przez użytkownika – wymiana zestawów między ludźmi). UI: web/zestawy.js.
// 19.12 (prośba Tomka): to samo dla widma 3D – rodzaj „widmo”: folder „zestawy-widma”, typ „zestaw-widma”, pole „widmo”
// (UI web/spec3dui.js). Typ w pliku rozpoznaje rodzaj: plik widma nie wczyta się jako audio i odwrotnie.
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
	"unicode"
)

const (
	zestawExt = ".sTRXdr"
	zestawMax = 64 << 10 // plik zestawu to kilkadziesiąt pozycji – więcej = nie zestaw
)

// Zestaw: zawartość pliku *.sTRXdr.
type Zestaw struct {
	Typ    string          `json:"typ"` // "zestaw-audio" albo "zestaw-widma"
	Wersja string          `json:"wersja"`
	UTC    string          `json:"utc"` // RRRR-MM-DD GG:MM UTC
	Opis   string          `json:"opis"`
	DSP    json.RawMessage `json:"dsp,omitempty"`   // audio: P.dsp
	Widmo  json.RawMessage `json:"widmo,omitempty"` // widmo 3D: ustawienia s3…
}

// zestawRodz: rodzaj zestawu – folder, typ w pliku, początek nazwy pliku.
type zestawRodz struct{ dir, typ, prefix string }

var zestawRodzaje = map[string]zestawRodz{
	"audio": {"zestawy-audio", "zestaw-audio", "audio-"},
	"widmo": {"zestawy-widma", "zestaw-widma", "widmo-"},
}

// dane: ustawienia z pliku dla danego rodzaju
func (z *Zestaw) dane(r string) *json.RawMessage {
	if r == "widmo" {
		return &z.Widmo
	}
	return &z.DSP
}

type zestawPoz struct {
	Plik string `json:"plik"`
	UTC  string `json:"utc"`
	Opis string `json:"opis"`
}

func zestawyDir() string { return zestawyDirR("audio") }

func zestawyDirR(r string) string { return filepath.Join(dataDir(), zestawRodzaje[r].dir) }

// zestawNazwaOK: sama nazwa pliku z rozszerzeniem .sTRXdr (wielkość liter dowolna), bez ścieżki.
func zestawNazwaOK(n string) bool {
	return n != "" && filepath.Base(n) == n && !strings.ContainsAny(n, `/\:`) && n[0] != '.' &&
		strings.EqualFold(filepath.Ext(n), zestawExt)
}

// zestawCzytaj: plik zestawu audio; błąd, gdy to nie zestaw audio sTRXdr.
func zestawCzytaj(n string) (Zestaw, error) { return zestawCzytajR("audio", n) }

// zestawCzytajR: plik zestawu danego rodzaju (audio / widmo); inny typ w pliku = błąd.
func zestawCzytajR(r, n string) (Zestaw, error) {
	var z Zestaw
	if !zestawNazwaOK(n) {
		return z, errors.New("zła nazwa pliku")
	}
	b, err := os.ReadFile(filepath.Join(zestawyDirR(r), n))
	if err != nil {
		return z, err
	}
	d := z.dane(r)
	if len(b) > zestawMax || json.Unmarshal(b, &z) != nil || z.Typ != zestawRodzaje[r].typ || len(*d) == 0 || (*d)[0] != '{' {
		if r == "widmo" {
			return z, errors.New("to nie jest zestaw widma sTRXdr")
		}
		return z, errors.New("to nie jest zestaw audio sTRXdr")
	}
	return z, nil
}

// zestawyLista: zestawy audio z folderu, najnowsze najpierw; pliki, które nie są zestawem tego rodzaju, pomijamy.
func zestawyLista() []zestawPoz { return zestawyListaR("audio") }

func zestawyListaR(r string) []zestawPoz {
	out := []zestawPoz{}
	es, _ := os.ReadDir(zestawyDirR(r))
	for _, e := range es {
		if e.IsDir() {
			continue
		}
		if z, err := zestawCzytajR(r, e.Name()); err == nil {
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

// zestawPlik: nazwa wpisana przez użytkownika → nazwa pliku bez rozszerzenia, dozwolona w Windows, Linuksie i macOS
// ("" = nie ma z czego zrobić nazwy). Znaki zakazane w Windows („40/80 m”) zamieniamy na „-”.
func zestawPlik(opis string) string {
	n := strings.Map(func(c rune) rune {
		if c < ' ' || c == 0x7f || c == unicode.ReplacementChar || strings.ContainsRune(`<>:"/\|?*`, c) {
			return '-'
		}
		return c
	}, opis)
	if strings.EqualFold(filepath.Ext(n), zestawExt) { // ktoś dopisał rozszerzenie sam
		n = n[:len(n)-len(zestawExt)]
	}
	if c := []rune(n); len(c) > 80 {
		n = string(c[:80])
	}
	n = strings.TrimRight(strings.TrimLeft(n, ". "), ". ")
	if strings.Trim(n, "- ") == "" {
		return ""
	}
	// nazwy urządzeń Windows (CON, NUL, COM1…) nie mogą być nazwą pliku, także z kropką po nich
	switch d, _, _ := strings.Cut(strings.ToUpper(n), "."); strings.TrimSpace(d) {
	case "CON", "PRN", "AUX", "NUL", "COM1", "COM2", "COM3", "COM4", "COM5", "COM6", "COM7", "COM8", "COM9",
		"LPT1", "LPT2", "LPT3", "LPT4", "LPT5", "LPT6", "LPT7", "LPT8", "LPT9":
		n = "_" + n
	}
	return n
}

// zestawZapisz: nowy plik z ustawieniami dsp (obiekt JSON), czasem UTC i opisem; zwraca nazwę pliku.
func zestawZapisz(dsp []byte, opis string, now time.Time) (string, error) {
	return zestawZapiszR("audio", dsp, opis, now)
}

func zestawZapiszR(r string, dsp []byte, opis string, now time.Time) (string, error) {
	var m map[string]any
	if len(dsp) > zestawMax || json.Unmarshal(dsp, &m) != nil || len(m) == 0 {
		return "", errors.New("brak ustawień")
	}
	rz := zestawRodzaje[r]
	opis = strings.TrimSpace(opis)
	if r := []rune(opis); len(r) > 300 {
		opis = string(r[:300])
	}
	now = now.UTC()
	z := Zestaw{Typ: rz.typ, Wersja: Version, UTC: now.Format("2006-01-02 15:04") + " UTC", Opis: opis}
	*z.dane(r) = dsp
	b, _ := json.MarshalIndent(z, "", " ")
	dir := zestawyDirR(r)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	base := zestawPlik(opis) // nazwa od użytkownika (prośba Tomka 22.12); bez nazwy – data i godzina UTC
	if base == "" {
		base = rz.prefix + now.Format("2006-01-02_1504") + "UTC"
	}
	for i := 1; ; i++ {
		n := base + zestawExt
		if i > 1 {
			n = fmt.Sprintf("%s-%d%s", base, i, zestawExt)
		}
		f, err := os.OpenFile(filepath.Join(dir, n), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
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
// ?r=widmo – zestawy widma 3D (bez r: audio, jak dotąd).
func handleZestawy(w http.ResponseWriter, r *http.Request) {
	kind, name, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, "/api/zestawy/"), "/")
	rodz := r.URL.Query().Get("r")
	if rodz == "" {
		rodz = "audio"
	}
	if _, ok := zestawRodzaje[rodz]; !ok {
		http.Error(w, "nieznany rodzaj zestawu", http.StatusBadRequest)
		return
	}
	if r.Method != http.MethodGet && !isLocalReq(r) {
		http.Error(w, "tylko z komputera", http.StatusForbidden)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	js := func(v any) { w.Header().Set("Content-Type", "application/json"); json.NewEncoder(w).Encode(v) }
	switch {
	case kind == "lista" && r.Method == http.MethodGet:
		js(zestawyListaR(rodz))
	case kind == "plik" && r.Method == http.MethodGet:
		z, err := zestawCzytajR(rodz, name)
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
		n, err := zestawZapiszR(rodz, b, r.URL.Query().Get("opis"), time.Now())
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		js(map[string]string{"plik": n, "folder": zestawyDirR(rodz)})
	case kind == "folder" && r.Method == http.MethodPost:
		_ = os.MkdirAll(zestawyDirR(rodz), 0o755)
		openFolder(zestawyDirR(rodz))
		w.WriteHeader(http.StatusNoContent)
	default:
		http.Error(w, "nieznane polecenie", http.StatusBadRequest)
	}
}
