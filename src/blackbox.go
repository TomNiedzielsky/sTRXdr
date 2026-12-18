// SPDX-License-Identifier: GPL-3.0-only
// Czarna skrzynka – zabezpieczone nagrania i pasek czasu (UI: web/blackbox.js).
// Bufor ostatnich 60 s odbioru jest w audio.go (AudioRelay.BlackBox). Tu:
//   - GET    /api/bb/env        – kształt dźwięku z ostatnich 60 s (600 bajtów, co 100 ms; 0 = cisza, 255 = pełna skala)
//   - GET    /api/bb/list       – lista zabezpieczonych nagrań (najnowsze pierwsze)
//   - POST   /api/bb/keep       – zabezpiecz fragment: treść = WAV, ?utc=…&desc=… (tylko z tego komputera)
//   - GET    /api/bb/wav/<id>   – plik nagrania
//   - POST   /api/bb/desc/<id>  – nowy opis (?desc=…, tylko z tego komputera)
//   - DELETE /api/bb/wav/<id>   – usuń nagranie (tylko z tego komputera)
//
// Pliki: <dane>/nagrania/skrzynka/<id>.wav + lista.json (opis, czas UTC, długość).
package main

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	bbEnvN     = 600 // punktów paska (60 s co 100 ms)
	bbDescMax  = 300 // znaków opisu
	bbMaxBytes = 4 << 20
)

// bbItem: jedno zabezpieczone nagranie.
type bbItem struct {
	ID   string  `json:"id"`
	UTC  string  `json:"utc"` // początek fragmentu, RFC3339 UTC
	Desc string  `json:"desc"`
	Sec  float64 `json:"sec"`
}

var (
	bbMu    sync.Mutex
	bbDir   = func() string { return filepath.Join(dataDir(), "nagrania", "skrzynka") }
	bbIDre  = regexp.MustCompile(`^[0-9]{8}-[0-9]{6}(-[0-9]{1,3})?$`)
	bbClock = time.Now
)

// bbEnvelope: szczyt co len(pcm)/n próbek, w skali dB (−60…0 dBFS → 0…255). Krótszy bufor jest dosunięty do prawej
// (prawa krawędź paska = teraz), z lewej cisza.
func bbEnvelope(pcm []int16, total, n int) []byte {
	out := make([]byte, n)
	if total <= 0 || n <= 0 {
		return out
	}
	off := total - len(pcm) // brakujące próbki z lewej
	for i := 0; i < n; i++ {
		a, b := i*total/n-off, (i+1)*total/n-off
		if b <= 0 {
			continue
		}
		if a < 0 {
			a = 0
		}
		if b > len(pcm) {
			b = len(pcm)
		}
		pk := 0
		for _, v := range pcm[a:b] {
			x := int(v)
			if x < 0 {
				x = -x
			}
			if x > pk {
				pk = x
			}
		}
		if pk == 0 {
			continue
		}
		db := 20 * math.Log10(float64(pk)/32768)
		out[i] = byte(math.Max(0, math.Min(255, math.Round((db+60)/60*255))))
	}
	return out
}

// bbWavOK: WAV PCM 16 bit mono 16 kHz (tak zapisuje okno); zwraca długość w sekundach.
func bbWavOK(b []byte) (float64, bool) {
	if len(b) < 46 || string(b[0:4]) != "RIFF" || string(b[8:16]) != "WAVEfmt " || string(b[36:40]) != "data" {
		return 0, false
	}
	if binary.LittleEndian.Uint16(b[20:]) != 1 || binary.LittleEndian.Uint16(b[22:]) != 1 ||
		binary.LittleEndian.Uint32(b[24:]) != 16000 || binary.LittleEndian.Uint16(b[34:]) != 16 {
		return 0, false
	}
	n := int(binary.LittleEndian.Uint32(b[40:]))
	if n <= 0 || n > len(b)-44 {
		return 0, false
	}
	return float64(n/2) / 16000, true
}

func bbLoad() []bbItem {
	var l []bbItem
	if b, err := os.ReadFile(filepath.Join(bbDir(), "lista.json")); err == nil {
		json.Unmarshal(b, &l)
	}
	return l
}

func bbSave(l []bbItem) error {
	sort.SliceStable(l, func(i, j int) bool { return l[i].UTC > l[j].UTC })
	b, _ := json.MarshalIndent(l, "", " ")
	return writeFileAtomic(filepath.Join(bbDir(), "lista.json"), b, 0o644)
}

func bbCleanDesc(s string) string {
	s = strings.Join(strings.Fields(s), " ") // bez nowych linii i podwójnych spacji
	if r := []rune(s); len(r) > bbDescMax {
		s = string(r[:bbDescMax])
	}
	return s
}

// bbKeep: zapis nagrania i wpis na listę. utc = początek fragmentu (z okna); błędny/pusty = teraz.
func bbKeep(wav []byte, utc, desc string) (bbItem, error) {
	sec, ok := bbWavOK(wav)
	if !ok {
		return bbItem{}, fmt.Errorf("zły plik WAV")
	}
	t, err := time.Parse(time.RFC3339, utc)
	if err != nil {
		t = bbClock()
	}
	t = t.UTC()
	bbMu.Lock()
	defer bbMu.Unlock()
	if err := os.MkdirAll(bbDir(), 0o755); err != nil {
		return bbItem{}, err
	}
	id := t.Format("20060102-150405")
	for i := 2; ; i++ {
		if _, err := os.Stat(filepath.Join(bbDir(), id+".wav")); os.IsNotExist(err) {
			break
		}
		id = fmt.Sprintf("%s-%d", t.Format("20060102-150405"), i)
		if i > 999 {
			return bbItem{}, fmt.Errorf("za dużo nagrań w tej sekundzie")
		}
	}
	if err := os.WriteFile(filepath.Join(bbDir(), id+".wav"), wav, 0o644); err != nil {
		return bbItem{}, err
	}
	it := bbItem{ID: id, UTC: t.Format(time.RFC3339), Desc: bbCleanDesc(desc), Sec: math.Round(sec*10) / 10}
	if err := bbSave(append(bbLoad(), it)); err != nil {
		return bbItem{}, err
	}
	return it, nil
}

func bbSetDesc(id, desc string) error {
	bbMu.Lock()
	defer bbMu.Unlock()
	l := bbLoad()
	for i := range l {
		if l[i].ID == id {
			l[i].Desc = bbCleanDesc(desc)
			return bbSave(l)
		}
	}
	return os.ErrNotExist
}

func bbDelete(id string) error {
	bbMu.Lock()
	defer bbMu.Unlock()
	l, out := bbLoad(), []bbItem{}
	for _, it := range l {
		if it.ID != id {
			out = append(out, it)
		}
	}
	if len(out) == len(l) {
		return os.ErrNotExist
	}
	os.Remove(filepath.Join(bbDir(), id+".wav"))
	return bbSave(out)
}

func handleBB(w http.ResponseWriter, r *http.Request) {
	rest := strings.TrimPrefix(r.URL.Path, "/api/bb/")
	kind, id, _ := strings.Cut(rest, "/")
	write := r.Method != http.MethodGet
	if write && !isLocalReq(r) {
		http.Error(w, "tylko z komputera", http.StatusForbidden)
		return
	}
	if id != "" && !bbIDre.MatchString(id) {
		http.Error(w, "zły identyfikator", http.StatusBadRequest)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	switch {
	case kind == "env" && !write:
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Write(bbEnvelope(audio.BlackBox(blackBoxSec), blackBoxSec*16000, bbEnvN))
	case kind == "list" && !write:
		l := bbLoad()
		if l == nil {
			l = []bbItem{}
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(l)
	case kind == "keep" && r.Method == http.MethodPost:
		b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, bbMaxBytes))
		if err != nil {
			http.Error(w, "za duży plik", http.StatusRequestEntityTooLarge)
			return
		}
		it, err := bbKeep(b, r.URL.Query().Get("utc"), r.URL.Query().Get("desc"))
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(it)
	case kind == "wav" && id != "" && r.Method == http.MethodGet:
		b, err := os.ReadFile(filepath.Join(bbDir(), id+".wav"))
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "audio/wav")
		if r.URL.Query().Get("dl") == "1" {
			w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="czarna-skrzynka-%s.wav"`, id))
		}
		w.Write(b)
	case kind == "wav" && id != "" && r.Method == http.MethodDelete:
		if err := bbDelete(id); err != nil {
			http.NotFound(w, r)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	case kind == "desc" && id != "" && r.Method == http.MethodPost:
		if err := bbSetDesc(id, r.URL.Query().Get("desc")); err != nil {
			http.NotFound(w, r)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	default:
		http.Error(w, "nieznane polecenie", http.StatusBadRequest)
	}
}
