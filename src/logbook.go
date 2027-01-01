// SPDX-License-Identifier: GPL-3.0-only
//
// Szybki log QSO (zawody SSB): zapis w sTRXdr-log.json obok exe, eksport ADIF 3.1.
// Nagrania keyera głosowego F1–F4: sTRXdr-keyer/f1.wav … f4.wav.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type QSO struct {
	ID     int64  `json:"id"`
	T      int64  `json:"t"` // unix ms UTC
	Call   string `json:"call"`
	Freq   uint32 `json:"f"`             // TX (w SPLIT: VFO-B)
	FreqRx uint32 `json:"frx,omitempty"` // RX w SPLIT (VFO-A)
	Mode   string `json:"mode"`          // SSB / USB / LSB / CW / FM / AM / RTTY / FT8 …
	Band   string `json:"band"`
	RstS   string `json:"rsts"`
	RstR   string `json:"rstr"`
	ExS    string `json:"exs"` // wysłana wymiana (np. numer)
	ExR    string `json:"exr"`
	Name   string `json:"name,omitempty"`
	Note   string `json:"note,omitempty"`
	Power  int    `json:"pwr,omitempty"`
	// v1.0
	Grid     string `json:"grid,omitempty"`
	QTH      string `json:"qth,omitempty"`
	Country  string `json:"country,omitempty"`
	CQZ      int    `json:"cqz,omitempty"`
	ITUZ     int    `json:"ituz,omitempty"`
	Contest  string `json:"contest,omitempty"` // identyfikator zawodów (CONTEST_ID)
	Uploaded bool   `json:"up,omitempty"`      // wysłane do QRZ Logbook
	Exp      bool   `json:"exp,omitempty"`     // 3.6: było już w pliku „tylko nowe”
	Out      uint8  `json:"out,omitempty"`     // wysłane: 1 LoTW, 2 eQSL, 4 Club Log (logsend.go)
	DXCC     int    `json:"dxcc,omitempty"`    // numer kraju z pliku ADIF (dxccnum.go); 0 = nieznany
}

type Logbook struct {
	mu   sync.Mutex
	qsos []QSO
	ver  atomic.Uint64 // atomowo: Ver() jest w migawce okna i nie może czekać na zapis pliku pod l.mu

	textFixed bool // przy starcie naprawiono zapis liter (logtext.go); tylko Load
}

var logbook = &Logbook{}

func logPath() string { return filepath.Join(dataDir(), "sTRXdr-log.json") }

func (l *Logbook) Load() {
	l.mu.Lock()
	defer l.mu.Unlock()
	if b, err := os.ReadFile(logPath()); err == nil {
		json.Unmarshal(b, &l.qsos)
		if n := l.textRepairLocked(); n > 0 { // logtext.go
			if err := textBackup(b); err != nil {
				log.Printf("log: kopia przed naprawą liter: %v", err)
			}
			log.Printf("log: naprawiono zapis liter w polach: %d", n)
			l.textFixed = true
		}
	}
	if l.fixIDsLocked() || l.textFixed {
		l.saveLocked()
	}
}

// 1.0.3: ID QSO muszą być dokładnie reprezentowalne w JavaScript (≤ 2^53). Do 1.0.2 ID = UnixNano (~1,7e18) –
// przeglądarka zaokrąglała je i usuwanie pojedynczych QSO (✕) nie znajdowało wpisu. Stare ID są zamieniane.
const maxSafeID = 1<<53 - 1

var lastID int64

func newIDLocked() int64 {
	id := time.Now().UnixMilli() * 1000 // ~1,8e15 < 2^53
	if id <= lastID {
		id = lastID + 1
	}
	lastID = id
	return id
}

func (l *Logbook) fixIDsLocked() bool {
	changed := false
	seen := map[int64]bool{}
	for i := range l.qsos {
		q := &l.qsos[i]
		if q.ID > lastID && q.ID <= maxSafeID {
			lastID = q.ID
		}
	}
	for i := range l.qsos {
		q := &l.qsos[i]
		if q.ID <= 0 || q.ID > maxSafeID || seen[q.ID] {
			q.ID = newIDLocked()
			changed = true
		}
		seen[q.ID] = true
	}
	return changed
}

// Clear: kopia ADIF (na Pulpit) i wyczyszczenie całego logu. Zwraca ścieżkę kopii.
func (l *Logbook) Clear() (string, error) {
	adif := l.ADIF()
	dir := desktopDir()
	name := filepath.Join(dir, exportBase()+"-log-kopia-"+time.Now().Format("20060102-150405")+".adi")
	if err := os.WriteFile(name, []byte(adif), 0o644); err != nil {
		return "", fmt.Errorf("nie udało się zapisać kopii ADIF (%s): %v – log NIE został wyczyszczony", name, err)
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.qsos = nil
	l.ver.Add(1)
	return name, l.saveLocked()
}

// desktopDirOverride: testy.
var desktopDirOverride string

func (l *Logbook) saveLocked() error {
	b, _ := json.MarshalIndent(l.qsos, "", " ")
	tmp := logPath() + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, logPath())
}

var reLogCall = regexp.MustCompile(`^[A-Z0-9/]{3,15}$`)

func (l *Logbook) Add(q QSO) (QSO, error) {
	q.Call = strings.ToUpper(strings.TrimSpace(q.Call))
	if !reLogCall.MatchString(q.Call) || !strings.ContainsAny(q.Call, "0123456789") {
		return q, errors.New("niepoprawny znak")
	}
	if q.T == 0 {
		q.T = time.Now().UnixMilli()
	}
	if q.Band == "" {
		q.Band = BandOf(float64(q.Freq) / 1000)
	}
	if q.Country == "" || q.CQZ == 0 {
		if e, ok := LookupEntity(q.Call); ok {
			if q.Country == "" {
				q.Country = e.Name
			}
			if q.CQZ == 0 {
				q.CQZ, q.ITUZ = e.CQ, e.ITU
			}
		}
	}
	for _, p := range []*string{&q.Mode, &q.RstS, &q.RstR, &q.ExS, &q.ExR, &q.Name, &q.Note, &q.Grid, &q.QTH, &q.Country, &q.Contest} {
		*p = cleanStr(*p, 60)
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	q.ID = newIDLocked()
	l.qsos = append(l.qsos, q)
	l.ver.Add(1)
	return q, l.saveLocked()
}

func (l *Logbook) Del(id int64) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	for i, q := range l.qsos {
		if q.ID == id {
			l.qsos = append(l.qsos[:i], l.qsos[i+1:]...)
			l.ver.Add(1)
			return l.saveLocked()
		}
	}
	return errors.New("brak QSO")
}

func (l *Logbook) List() []QSO {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := append([]QSO(nil), l.qsos...)
	sort.Slice(out, func(i, j int) bool { return out[i].T > out[j].T })
	return out
}

func (l *Logbook) Ver() uint64 { return l.ver.Load() }

func adifModeSub(mode string) (string, string) {
	m := strings.ToUpper(strings.TrimSpace(mode))
	switch m {
	case "USB", "LSB":
		return "SSB", m
	case "SSB":
		return "SSB", ""
	case "FT4": // ADIF 3.1: FT4 to submode MFSK
		return "MFSK", "FT4"
	default:
		return mode, ""
	}
}

func adifField(name, v string) string {
	if v == "" {
		return ""
	}
	return fmt.Sprintf("<%s:%d>%s ", name, len(v), v)
}

// ADIF 3.1 (adif.org): pola CALL, QSO_DATE, TIME_ON, BAND, MODE, FREQ (MHz), RST_SENT, RST_RCVD, STX_STRING, SRX_STRING.
func (l *Logbook) ADIF() string { return l.adifOf(l.List()) }

func (l *Logbook) adifOf(qs []QSO) string {
	var b strings.Builder
	b.WriteString("sTRXdr log export\n")
	b.WriteString(adifField("ADIF_VER", "3.1.4") + adifField("PROGRAMID", "sTRXdr") + adifField("PROGRAMVERSION", Version) + "<EOH>\n")
	sort.Slice(qs, func(i, j int) bool { return qs[i].T < qs[j].T })
	for _, q := range qs {
		b.WriteString(l.adifRecord(q))
		b.WriteString("\n")
	}
	return b.String()
}

// MarkUploaded: QSO wysłane do QRZ Logbook.
func (l *Logbook) MarkUploaded(id int64) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for i := range l.qsos {
		if l.qsos[i].ID == id {
			l.qsos[i].Uploaded = true
		}
	}
	l.saveLocked()
}

// FindQSO: QSO ze znakiem (do sprawdzania duplikatów w zawodach).
func (l *Logbook) Find(pred func(QSO) bool) []QSO {
	l.mu.Lock()
	defer l.mu.Unlock()
	var out []QSO
	for _, q := range l.qsos {
		if pred(q) {
			out = append(out, q)
		}
	}
	return out
}

// myStation: znak i lokator operatora z ustawień (do eksportów).
type myStationInfo struct{ Call, Grid, Name string }

func myStation() myStationInfo {
	c := getConfig()
	return myStationInfo{Call: myCall(), Grid: strings.ToUpper(strings.TrimSpace(c.Station.Grid)), Name: c.Station.Name}
}

// exportBase: początek nazwy pliku eksportu – znak operatora (bez „/”), albo „sTRXdr”, gdy znak nie jest ustawiony.
func exportBase() string {
	c := myCall()
	if c == "" {
		return "sTRXdr"
	}
	return strings.NewReplacer("/", "-", "\\", "-", ":", "-").Replace(c)
}

func (l *Logbook) adifRecord(q QSO) string {
	st := myStation()
	var b strings.Builder
	{
		t := time.UnixMilli(q.T).UTC()
		mode := q.Mode
		if mode == "" {
			mode = "SSB"
		}
		b.WriteString(adifField("CALL", q.Call))
		b.WriteString(adifField("QSO_DATE", t.Format("20060102")))
		b.WriteString(adifField("TIME_ON", t.Format("150405")))
		b.WriteString(adifField("BAND", strings.ToUpper(q.Band)))
		mode, sub := adifModeSub(mode)
		b.WriteString(adifField("MODE", mode))
		if sub != "" {
			b.WriteString(adifField("SUBMODE", sub))
		}
		if q.Freq > 0 {
			b.WriteString(adifField("FREQ", fmt.Sprintf("%.6f", float64(q.Freq)/1e6)))
		}
		if q.FreqRx > 0 && q.FreqRx != q.Freq {
			b.WriteString(adifField("FREQ_RX", fmt.Sprintf("%.6f", float64(q.FreqRx)/1e6)))
		}
		b.WriteString(adifField("RST_SENT", q.RstS))
		b.WriteString(adifField("RST_RCVD", q.RstR))
		b.WriteString(adifField("STX_STRING", q.ExS))
		b.WriteString(adifField("SRX_STRING", q.ExR))
		b.WriteString(adifField("NAME", q.Name))
		b.WriteString(adifField("COMMENT", q.Note))
		if q.Power > 0 {
			b.WriteString(adifField("TX_PWR", fmt.Sprint(q.Power)))
		}
		// 2.1.0: znak z ustawień użytkownika (Ustawienia → Log/stacja), nie z klastra ani z wartości domyślnej.
		b.WriteString(adifField("STATION_CALLSIGN", st.Call))
		b.WriteString(adifField("OPERATOR", st.Call))
		b.WriteString(adifField("GRIDSQUARE", q.Grid))
		b.WriteString(adifField("QTH", q.QTH))
		b.WriteString(adifField("COUNTRY", q.Country))
		if q.DXCC > 0 {
			b.WriteString(adifField("DXCC", fmt.Sprint(q.DXCC)))
		}
		if q.CQZ > 0 {
			b.WriteString(adifField("CQZ", fmt.Sprint(q.CQZ)))
		}
		if q.ITUZ > 0 {
			b.WriteString(adifField("ITUZ", fmt.Sprint(q.ITUZ)))
		}
		b.WriteString(adifField("CONTEST_ID", q.Contest))
		b.WriteString(adifField("MY_GRIDSQUARE", st.Grid))
		b.WriteString("<EOR>")
	}
	return b.String()
}

func handleADIF(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s-%s.adi"`, exportBase(), time.Now().UTC().Format("20060102-1504")))
	io.WriteString(w, logbook.ADIF())
}

// ---------- keyer F1–F4 ----------

func keyerPath(n int) string { return keyerPathIn(dataDir(), n) }

func keyerPathIn(dir string, n int) string {
	return filepath.Join(dir, "sTRXdr-keyer", fmt.Sprintf("f%d.wav", n))
}

func handleKeyer(w http.ResponseWriter, r *http.Request) {
	var n int
	if _, err := fmt.Sscanf(strings.TrimPrefix(r.URL.Path, "/api/keyer/"), "%d", &n); err != nil || n < 1 || n > 4 {
		http.Error(w, "zły numer", http.StatusBadRequest)
		return
	}
	switch r.Method {
	case http.MethodGet:
		b, err := os.ReadFile(keyerPath(n))
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "audio/wav")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(b)
	case http.MethodPut:
		if !isLocalReq(r) {
			http.Error(w, "tylko z komputera", http.StatusForbidden)
			return
		}
		b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 8<<20))
		if err != nil || len(b) < 44 || string(b[0:4]) != "RIFF" || string(b[8:12]) != "WAVE" {
			http.Error(w, "zły plik WAV", http.StatusBadRequest)
			return
		}
		os.MkdirAll(filepath.Dir(keyerPath(n)), 0o755)
		if err := os.WriteFile(keyerPath(n), b, 0o644); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		keyerInvalidate()
		w.Write([]byte("ok"))
	case http.MethodDelete:
		if !isLocalReq(r) {
			http.Error(w, "tylko z komputera", http.StatusForbidden)
			return
		}
		os.Remove(keyerPath(n))
		keyerInvalidate()
		w.Write([]byte("ok"))
	default:
		http.Error(w, "metoda", http.StatusMethodNotAllowed)
	}
}

func keyerHas() [4]bool { return keyerHasIn(dataDir()) }

func keyerHasIn(dir string) [4]bool {
	var h [4]bool
	for i := range h {
		_, err := os.Stat(keyerPathIn(dir, i+1))
		h[i] = err == nil
	}
	return h
}
