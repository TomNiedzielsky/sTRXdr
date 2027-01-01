// SPDX-License-Identifier: GPL-3.0-only
//
// 2.1.0: log jako pełny loger – edycja QSO, automatyczna kopia zapasowa, import ADIF i Cabrillo
// (dopisywanie do logu głównego, duplikaty do decyzji użytkownika).
package main

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// ---------- edycja ----------

// Update: zmiana istniejącego QSO (po ID). Pola jak w Add (walidacja znaku, przycinanie tekstów).
func (l *Logbook) Update(q QSO) (QSO, error) {
	q.Call = strings.ToUpper(strings.TrimSpace(q.Call))
	if !reLogCall.MatchString(q.Call) || !strings.ContainsAny(q.Call, "0123456789") {
		return q, errors.New("niepoprawny znak")
	}
	for _, p := range []*string{&q.Mode, &q.RstS, &q.RstR, &q.ExS, &q.ExR, &q.Name, &q.Note, &q.Grid, &q.QTH, &q.Country, &q.Contest} {
		*p = cleanStr(*p, 60)
	}
	q.Grid = strings.ToUpper(q.Grid)
	l.mu.Lock()
	defer l.mu.Unlock()
	for i := range l.qsos {
		if l.qsos[i].ID != q.ID {
			continue
		}
		old := l.qsos[i]
		if q.T == 0 {
			q.T = old.T
		}
		if q.Freq == 0 {
			q.Freq = old.Freq
		}
		if q.Freq != old.Freq || q.Band == "" {
			if b := BandOf(float64(q.Freq) / 1000); b != "" {
				q.Band = b
			} else if q.Band == "" {
				q.Band = old.Band
			}
		}
		if q.Call != old.Call {
			q.Country, q.CQZ, q.ITUZ, q.DXCC = "", 0, 0, 0
			if e, ok := LookupEntity(q.Call); ok {
				q.Country, q.CQZ, q.ITUZ = e.Name, e.CQ, e.ITU
			}
		} else {
			q.DXCC = old.DXCC
			if q.Country == "" {
				q.Country = old.Country
			}
			if q.CQZ == 0 {
				q.CQZ, q.ITUZ = old.CQZ, old.ITUZ
			}
		}
		if q.FreqRx == 0 {
			q.FreqRx = old.FreqRx
		}
		if q.Power == 0 {
			q.Power = old.Power
		}
		same := q.Call == old.Call && q.T == old.T && q.Freq == old.Freq && q.Mode == old.Mode
		q.Uploaded, q.Exp, q.Out = old.Uploaded && same, old.Exp && same, 0
		if same {
			q.Out = old.Out
		}
		l.qsos[i] = q
		l.ver.Add(1)
		return q, l.saveLocked()
	}
	return q, errors.New("brak QSO")
}

// ---------- kopia zapasowa ----------

const logBackupKeep = 30

func logBackupDir() string { return filepath.Join(dataDir(), "sTRXdr-log-kopie") }

// Backup: kopia logu głównego (JSON + ADIF) w folderze danych. Zwraca ścieżkę pliku ADIF.
// Pusty log nie jest kopiowany. Najstarsze kopie ponad logBackupKeep są usuwane.
func (l *Logbook) Backup(reason string) (string, error) {
	l.mu.Lock()
	n := len(l.qsos)
	b, _ := json.MarshalIndent(l.qsos, "", " ")
	l.mu.Unlock()
	if n == 0 {
		return "", nil
	}
	dir := logBackupDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	base := filepath.Join(dir, "sTRXdr-log-"+time.Now().Format("20060102-150405")+"-"+reason)
	if err := os.WriteFile(base+".json", b, 0o644); err != nil {
		return "", err
	}
	if err := os.WriteFile(base+".adi", []byte(l.ADIF()), 0o644); err != nil {
		return "", err
	}
	pruneBackups(dir)
	return base + ".adi", nil
}

func pruneBackups(dir string) {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	var names []string
	for _, e := range ents {
		if !e.IsDir() && strings.HasPrefix(e.Name(), "sTRXdr-log-") && strings.HasSuffix(e.Name(), ".json") {
			names = append(names, strings.TrimSuffix(e.Name(), ".json"))
		}
	}
	sort.Strings(names) // znacznik czasu w nazwie => kolejność chronologiczna
	for len(names) > logBackupKeep {
		os.Remove(filepath.Join(dir, names[0]+".json"))
		os.Remove(filepath.Join(dir, names[0]+".adi"))
		names = names[1:]
	}
}

// lastBackupTime: czas najnowszej kopii (z nazwy pliku).
func lastBackupTime() time.Time {
	ents, _ := os.ReadDir(logBackupDir())
	var last time.Time
	for _, e := range ents {
		n := e.Name()
		if !strings.HasPrefix(n, "sTRXdr-log-") || len(n) < len("sTRXdr-log-20060102-150405") {
			continue
		}
		if t, err := time.ParseInLocation("20060102-150405", n[11:26], time.Local); err == nil && t.After(last) {
			last = t
		}
	}
	return last
}

// logAutoBackupLoop: kopia przy starcie (gdy ostatnia starsza niż 12 h), potem co godzinę sprawdzenie:
// log zmieniony od ostatniej kopii i ostatnia kopia starsza niż 12 h => nowa kopia.
func logAutoBackupLoop() {
	var done uint64
	first := true
	check := func() {
		v := logbook.Ver()
		if !first && v == done {
			return
		}
		if time.Since(lastBackupTime()) < 12*time.Hour {
			if first {
				done, first = v, false
			}
			return
		}
		first = false
		if p, err := logbook.Backup("auto"); err != nil {
			log.Printf("log: kopia zapasowa nieudana: %v", err)
			return
		} else if p != "" {
			log.Printf("log: kopia zapasowa %s", p)
		}
		done = v
	}
	check()
	for range time.Tick(time.Hour) {
		check()
	}
}

// ---------- import ADIF / Cabrillo ----------

// ImportItem: QSO z pliku + informacja o duplikacie (do decyzji w oknie).
type ImportItem struct {
	QSO QSO    `json:"qso"`
	Dup bool   `json:"dup"`
	Why string `json:"why,omitempty"` // np. „w logu 12:34 20m SSB”
}

var reADIFTag = regexp.MustCompile(`(?i)<([A-Z0-9_]+)(?::(\d+)(?::[A-Z])?)?>`)

// ParseADIF: rekordy ADIF (nagłówek do <EOH> pomijany). Nieznane pola ignorowane.
func ParseADIF(s string) []QSO {
	if i := strings.Index(strings.ToUpper(s), "<EOH>"); i >= 0 {
		s = s[i+5:]
	}
	var out []QSO
	rec := map[string]string{}
	pos := 0
	for pos < len(s) {
		m := reADIFTag.FindStringSubmatchIndex(s[pos:])
		if m == nil {
			break
		}
		name := strings.ToUpper(s[pos+m[2] : pos+m[3]])
		end := pos + m[1]
		if name == "EOR" {
			if q, ok := adifToQSO(rec); ok {
				out = append(out, q)
			}
			rec = map[string]string{}
			pos = end
			continue
		}
		if m[4] < 0 {
			pos = end
			continue
		}
		n, _ := strconv.Atoi(s[pos+m[4] : pos+m[5]])
		if n < 0 || end+n > len(s) {
			n = len(s) - end
		}
		rec[name] = s[end : end+n]
		pos = end + n
	}
	return out
}

func adifToQSO(r map[string]string) (QSO, bool) {
	var q QSO
	q.Call = strings.ToUpper(strings.TrimSpace(r["CALL"]))
	if q.Call == "" {
		return q, false
	}
	d, tm := strings.TrimSpace(r["QSO_DATE"]), strings.TrimSpace(r["TIME_ON"])
	if len(tm) == 4 {
		tm += "00"
	}
	t, err := time.ParseInLocation("20060102150405", d+tm, time.UTC)
	if err != nil {
		return q, false
	}
	q.T = t.UnixMilli()
	if f, err := strconv.ParseFloat(strings.TrimSpace(r["FREQ"]), 64); err == nil && f > 0 {
		q.Freq = uint32(f*1e6 + 0.5)
	}
	if f, err := strconv.ParseFloat(strings.TrimSpace(r["FREQ_RX"]), 64); err == nil && f > 0 {
		q.FreqRx = uint32(f*1e6 + 0.5)
	}
	q.Band = strings.ToLower(strings.TrimSpace(r["BAND"]))
	mode, sub := strings.ToUpper(strings.TrimSpace(r["MODE"])), strings.ToUpper(strings.TrimSpace(r["SUBMODE"]))
	switch {
	case mode == "SSB" && (sub == "USB" || sub == "LSB"):
		mode = sub
	case (mode == "MFSK" || mode == "PSK") && sub != "":
		mode = sub
	}
	q.Mode = mode
	q.RstS, q.RstR = r["RST_SENT"], r["RST_RCVD"]
	q.ExS = firstNonEmpty(r["STX_STRING"], r["STX"])
	q.ExR = firstNonEmpty(r["SRX_STRING"], r["SRX"])
	q.Name = r["NAME"]
	q.Note = firstNonEmpty(r["COMMENT"], r["NOTES"])
	q.Grid = strings.ToUpper(r["GRIDSQUARE"])
	q.QTH, q.Country, q.Contest = r["QTH"], r["COUNTRY"], r["CONTEST_ID"]
	q.CQZ, _ = strconv.Atoi(strings.TrimSpace(r["CQZ"]))
	q.DXCC, _ = strconv.Atoi(strings.TrimSpace(r["DXCC"]))
	q.ITUZ, _ = strconv.Atoi(strings.TrimSpace(r["ITUZ"]))
	if p, err := strconv.ParseFloat(strings.TrimSpace(r["TX_PWR"]), 64); err == nil {
		q.Power = int(p + 0.5)
	}
	return q, true
}

func firstNonEmpty(v ...string) string {
	for _, s := range v {
		if strings.TrimSpace(s) != "" {
			return s
		}
	}
	return ""
}

var cabModes = map[string]string{"PH": "SSB", "SSB": "SSB", "CW": "CW", "RY": "RTTY", "DG": "DATA", "FM": "FM", "AM": "AM", "FT8": "FT8"}
var reRST = regexp.MustCompile(`^[1-5][1-9][1-9]?$`)

// ParseCabrillo: linie „QSO:” (Cabrillo 2/3): częstotliwość, emisja, data, czas, mój znak, wysłane, znak, odebrane.
func ParseCabrillo(s string) []QSO {
	var out []QSO
	for _, line := range strings.Split(strings.ReplaceAll(s, "\r", ""), "\n") {
		f := strings.Fields(line)
		if len(f) < 7 || !strings.EqualFold(f[0], "QSO:") {
			continue
		}
		var q QSO
		khz, err := strconv.ParseFloat(f[1], 64)
		if err != nil {
			continue
		}
		if khz < 1000 { // pasma VHF+: „50”, „144” = MHz
			khz *= 1000
		}
		q.Freq = uint32(khz*1000 + 0.5)
		q.Mode = cabModes[strings.ToUpper(f[2])]
		if q.Mode == "" {
			q.Mode = strings.ToUpper(f[2])
		}
		t, err := time.ParseInLocation("2006-01-021504", f[3]+f[4], time.UTC)
		if err != nil {
			continue
		}
		q.T = t.UnixMilli()
		rest := f[5:] // mój znak, wysłane…, znak, odebrane… (+ ewentualnie numer nadajnika)
		n := len(rest)
		if (n-2)%2 != 0 {
			n--
		}
		if n < 2 {
			continue
		}
		k := (n - 2) / 2
		sent, call, rcvd := rest[1:1+k], rest[1+k], rest[2+k:2+2*k]
		q.Call = strings.ToUpper(call)
		split := func(v []string) (rst, ex string) {
			if len(v) > 0 && reRST.MatchString(v[0]) {
				return v[0], strings.Join(v[1:], " ")
			}
			return "", strings.Join(v, " ")
		}
		q.RstS, q.ExS = split(sent)
		q.RstR, q.ExR = split(rcvd)
		out = append(out, q)
	}
	return out
}

// ParseLogFile: rozpoznaje ADIF albo Cabrillo.
func ParseLogFile(s string) ([]QSO, string, error) {
	up := strings.ToUpper(s)
	switch {
	case strings.Contains(up, "<EOR>"):
		return ParseADIF(s), "ADIF", nil
	case strings.Contains(up, "START-OF-LOG") || strings.Contains(up, "\nQSO:") || strings.HasPrefix(up, "QSO:"):
		return ParseCabrillo(s), "Cabrillo", nil
	}
	return nil, "", errors.New("nieznany format pliku (oczekiwano ADIF albo Cabrillo)")
}

func modeClass(m string) string {
	switch strings.ToUpper(m) {
	case "SSB", "USB", "LSB", "PH":
		return "PH"
	case "CW":
		return "CW"
	case "FM":
		return "FM"
	case "AM":
		return "AM"
	case "":
		return ""
	}
	return "DG"
}

func qsoBand(q QSO) string {
	if q.Freq > 0 {
		if b := BandOf(float64(q.Freq) / 1000); b != "" {
			return b
		}
	}
	return strings.ToLower(q.Band)
}

const dupWindow = 10 * 60 * 1000 // ms

// sameQSO: ten sam korespondent, pasmo, rodzaj emisji i czas ±10 min.
func sameQSO(a, b QSO) bool {
	if !strings.EqualFold(a.Call, b.Call) || qsoBand(a) != qsoBand(b) {
		return false
	}
	if ma, mb := modeClass(a.Mode), modeClass(b.Mode); ma != "" && mb != "" && ma != mb {
		return false
	}
	d := a.T - b.T
	return d <= dupWindow && d >= -dupWindow
}

// PrepareImport: oznacza duplikaty (w logu głównym albo wcześniej w tym samym pliku).
func (l *Logbook) PrepareImport(qs []QSO) []ImportItem {
	main := l.List()
	out := make([]ImportItem, 0, len(qs))
	for i, q := range qs {
		q.Call = strings.ToUpper(strings.TrimSpace(q.Call))
		if q.Band == "" || q.Freq > 0 {
			if b := qsoBand(q); b != "" {
				q.Band = b
			}
		}
		it := ImportItem{QSO: q}
		for _, m := range main {
			if sameQSO(q, m) {
				it.Dup = true
				it.Why = "log " + time.UnixMilli(m.T).UTC().Format("2006-01-02 15:04") + " " + m.Band + " " + m.Mode
				break
			}
		}
		if !it.Dup {
			for _, p := range qs[:i] {
				if sameQSO(q, p) {
					it.Dup, it.Why = true, "plik/file"
					break
				}
			}
		}
		out = append(out, it)
	}
	return out
}

// AddMany: dopisuje QSO z importu (czas i pola z pliku; nowe ID). Zwraca liczbę dodanych i pominiętych.
func (l *Logbook) AddMany(qs []QSO) (int, int, error) {
	added, skipped := 0, 0
	var ready []QSO
	for _, q := range qs {
		q.Call = strings.ToUpper(strings.TrimSpace(q.Call))
		if !reLogCall.MatchString(q.Call) || !strings.ContainsAny(q.Call, "0123456789") || q.T <= 0 {
			skipped++
			continue
		}
		if b := qsoBand(q); b != "" {
			q.Band = b
		}
		if q.Country == "" || q.CQZ == 0 {
			if e, ok := qsoEntity(q); ok {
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
		q.Uploaded, q.Exp, q.Out = false, false, 0
		ready = append(ready, q)
	}
	if len(ready) == 0 {
		return 0, skipped, nil
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, q := range ready {
		q.ID = newIDLocked()
		l.qsos = append(l.qsos, q)
		added++
	}
	l.ver.Add(1)
	return added, skipped, l.saveLocked()
}

// handleLogImport: POST z treścią pliku → lista QSO z oznaczeniem duplikatów (nic nie zapisuje).
func handleLogImport(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost || !isLocalReq(r) {
		http.Error(w, "tylko z komputera (POST)", http.StatusForbidden)
		return
	}
	b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 32<<20))
	if err != nil {
		http.Error(w, "plik za duży", http.StatusBadRequest)
		return
	}
	qs, format, err := ParseLogFile(string(b))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	items := logbook.PrepareImport(qs)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"format": format, "items": items, "qrz": fromQRZ(string(b))})
}

// handleLogImportCommit: POST JSON []QSO (nowe + wybrane duplikaty) → kopia zapasowa, dopisanie do logu.
func handleLogImportCommit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost || !isLocalReq(r) {
		http.Error(w, "tylko z komputera (POST)", http.StatusForbidden)
		return
	}
	var qs []QSO
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<20)).Decode(&qs); err != nil {
		http.Error(w, "zły JSON", http.StatusBadRequest)
		return
	}
	if _, err := logbook.Backup("przed-importem"); err != nil {
		http.Error(w, "kopia zapasowa nieudana – import przerwany: "+err.Error(), 500)
		return
	}
	added, skipped, err := logbook.AddMany(qs)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	log.Printf("log: import %d QSO (pominięto %d)", added, skipped)
	clients.Broadcast(jsonMsg(map[string]any{"type": "logChanged"}))
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"added": added, "skipped": skipped})
}
