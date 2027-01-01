// SPDX-License-Identifier: GPL-3.0-only
// QRZ Logbook przez klucz API (Ustawienia → Stacja i QRZ; wymaga abonamentu XML na QRZ): wysyłanie łączności (ręcznie z eksportu
// i samo po zapisaniu) oraz pobieranie całego logu do okna importu. Program niczego na QRZ nie kasuje ani nie nadpisuje.
// Format odpowiedzi sprawdzony tylko z opisem QRZ i innymi programami, nie na żywym koncie. Testy: qrzlog_test.go.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

var (
	qrzLogURL   = "https://logbook.qrz.com/api" // zmienne: testy
	qrzLogHTTP  = &http.Client{Timeout: 60 * time.Second, Transport: offlineRT{http.DefaultTransport}}
	qrzPage     = 250                                                                            // tyle zaleca QRZ na jedno zapytanie
	reQRZField  = regexp.MustCompile(`(?:^|&)(RESULT|REASON|COUNT|LOGIDS?|ADIF|EXTENDED|DATA)=`) // „&” bywa też w treści (&lt;)
	reQRZLogID  = regexp.MustCompile(`(?i)<app_qrzlog_logid:\d+[^>]*>\s*(\d+)`)
	qrzUpMu     sync.Mutex // jedna wysyłka naraz
	errQRZNoKey = errors.New("brak klucza API QRZ Logbook (Ustawienia → Stacja i QRZ)")
)

// qrzCall: jedno zapytanie; wynik „FAIL” nie jest błędem połączenia (RESULT i REASON sprawdza wołający).
func qrzCall(key, action string, extra url.Values) (map[string]string, error) {
	form := url.Values{"KEY": {key}, "ACTION": {action}}
	for k, v := range extra {
		form[k] = v
	}
	req, err := http.NewRequest(http.MethodPost, qrzLogURL, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", "sTRXdr/"+Version)
	r, err := qrzLogHTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer r.Body.Close()
	b, err := io.ReadAll(io.LimitReader(r.Body, 32<<20))
	if err != nil {
		return nil, err
	}
	res := qrzParse(string(b))
	if res["RESULT"] == "" {
		return nil, fmt.Errorf("QRZ Logbook: niezrozumiała odpowiedź (HTTP %d)", r.StatusCode)
	}
	return res, nil
}

// qrzParse: „RESULT=OK&COUNT=2&ADIF=&lt;call:6&gt;…” → pola. Treść ADIF ma encje HTML, dlatego nie url.ParseQuery.
func qrzParse(s string) map[string]string {
	out := map[string]string{}
	s = strings.TrimSpace(s)
	ix := reQRZField.FindAllStringSubmatchIndex(s, -1)
	for i, m := range ix {
		end := len(s)
		if i+1 < len(ix) {
			end = ix[i+1][0]
		}
		v := html.UnescapeString(s[m[1]:end])
		if !strings.Contains(v, "<") && strings.Contains(v, "%") {
			if u, err := url.QueryUnescape(v); err == nil {
				v = u
			}
		}
		out[s[m[2]:m[3]]] = strings.ToValidUTF8(strings.TrimSpace(v), "")
	}
	return out
}

func qrzErr(res map[string]string) error {
	return errors.New(strings.TrimSpace("QRZ Logbook: " + res["RESULT"] + " " + res["REASON"]))
}

// qrzKeyBad: zły klucz albo brak abonamentu – dalsze próby nie mają sensu.
func qrzKeyBad(res map[string]string) bool {
	r := strings.ToLower(res["REASON"])
	return res["RESULT"] == "AUTH" || strings.Contains(r, "key") || strings.Contains(r, "subscri")
}

// FetchQRZLogbook: cały log z QRZ, stronami. Błąd w połowie = błąd (nigdy cichy, niepełny log).
func FetchQRZLogbook() ([]QSO, error) {
	key := getConfig().Lookup.QRZLogKey
	if key == "" {
		return nil, errQRZNoKey
	}
	var out []QSO
	for after := int64(0); ; {
		res, err := qrzCall(key, "FETCH", url.Values{"OPTION": {fmt.Sprintf("MAX:%d,AFTERLOGID:%d", qrzPage, after)}})
		if err != nil {
			return nil, err
		}
		if res["RESULT"] != "OK" {
			if res["COUNT"] == "0" && !qrzKeyBad(res) { // nic (więcej) nie ma
				return out, nil
			}
			return nil, qrzErr(res)
		}
		ids := reQRZLogID.FindAllStringSubmatch(res["ADIF"], -1)
		if len(ids) == 0 {
			if res["COUNT"] == "0" || res["COUNT"] == "" && len(out) > 0 {
				return out, nil
			}
			return nil, errors.New("QRZ Logbook: niezrozumiała odpowiedź (brak łączności w treści)")
		}
		out = append(out, ParseADIF(res["ADIF"])...)
		next := after
		for _, m := range ids {
			if id, _ := strconv.ParseInt(m[1], 10, 64); id >= next {
				next = id + 1
			}
		}
		if len(ids) < qrzPage {
			return out, nil
		}
		if next == after {
			return nil, errors.New("QRZ Logbook: pobieranie stanęło w miejscu")
		}
		after = next
	}
}

// uploadQRZ: wysyła wskazane łączności. bad = numery odrzucone przez QRZ; stop = zły klucz, abonament albo brak połączenia.
func uploadQRZ(want func(QSO) bool) (sent []QSO, bad map[int64]bool, stop bool, err error) {
	qrzUpMu.Lock()
	defer qrzUpMu.Unlock()
	bad = map[int64]bool{}
	key := getConfig().Lookup.QRZLogKey
	if key == "" {
		return
	}
	for _, q := range logbook.List() {
		if q.Uploaded || !want(q) {
			continue
		}
		res, e := qrzCall(key, "INSERT", url.Values{"ADIF": {logbook.adifRecord(q)}})
		if e != nil {
			return sent, bad, true, e
		}
		switch {
		case res["RESULT"] == "OK" || res["RESULT"] == "REPLACE":
			sent = append(sent, q)
			logbook.MarkUploaded(q.ID)
		case strings.Contains(strings.ToLower(res["REASON"]), "duplicate"): // już tam jest
			logbook.MarkUploaded(q.ID)
		default:
			bad[q.ID] = true
			err = fmt.Errorf("%s: %w", q.Call, qrzErr(res))
			if qrzKeyBad(res) {
				return sent, bad, true, err
			}
		}
	}
	if len(sent) > 0 {
		log.Printf("QRZ Logbook: wysłano %d QSO", len(sent))
	}
	return sent, bad, false, err
}

// UploadQRZLogbook: wszystkie jeszcze niewysłane (przycisk Eksport).
func UploadQRZLogbook() (ok, failed int, err error) {
	sent, bad, stop, err := uploadQRZ(func(QSO) bool { return true })
	failed = len(bad)
	if stop && failed == 0 {
		failed = 1
	}
	return len(sent), failed, err
}

// ---------- wysyłanie samo po zapisaniu łączności ----------

const qrzAutoWait = 60 * time.Second // tyle jest na poprawienie pomyłki, zanim łączność wyjdzie

// qrzAuto: Lookup.QRZAuto = chwila włączenia (ms); starsze łączności wysyła tylko przycisk Eksport.
// Bez internetu próbuje dalej (coraz rzadziej, do 10 min), także po ponownym uruchomieniu programu.
type qrzAuto struct {
	bad  map[int64]bool // odrzucone: nie wysyłaj w kółko (do restartu, poprawienia łączności lub zmiany klucza)
	key  string
	dead bool // zły klucz: czekaj na nowy
	next time.Time
	gap  time.Duration
	told string
}

func (a *qrzAuto) step(now time.Time) {
	c := getConfig().Lookup
	if c.QRZLogKey != a.key {
		*a = qrzAuto{key: c.QRZLogKey}
	}
	if c.QRZLogKey == "" || c.QRZAuto <= 0 || a.dead || netOffline() || now.Before(a.next) {
		return
	}
	due := func(q QSO) bool {
		return q.T >= c.QRZAuto && q.T <= now.Add(-qrzAutoWait).UnixMilli() && !a.bad[q.ID] && !(c.QRZNoTest && q.Contest != "")
	}
	if len(logbook.Find(func(q QSO) bool { return !q.Uploaded && due(q) })) == 0 {
		return
	}
	sent, bad, stop, err := uploadQRZ(due)
	if a.bad == nil {
		a.bad = map[int64]bool{}
	}
	for id := range bad {
		a.bad[id] = true
	}
	if stop {
		a.dead = len(bad) > 0
		a.gap = min(max(2*a.gap, time.Minute), 10*time.Minute)
		a.next = now.Add(a.gap)
	} else {
		a.gap, a.next = 0, time.Time{}
	}
	clients.Broadcast(jsonMsg(map[string]any{"type": "logChanged"}))
	if len(sent) > 0 {
		a.told = ""
		t := sent[0].Call
		if len(sent) > 1 {
			t = strconv.Itoa(len(sent))
		}
		clients.Broadcast(toast("qrz_upload", t))
	}
	if err != nil {
		log.Printf("QRZ Logbook (samo): %v", err)
		if err.Error() != a.told { // ten sam błąd mów raz
			a.told = err.Error()
			clients.Broadcast(toast("qrz_err", a.told))
		}
	}
}

func qrzAutoLoop() {
	var a qrzAuto
	for now := range time.Tick(10 * time.Second) {
		a.step(now)
	}
}

// handleQRZFetch: POST → log z QRZ w tej samej postaci co plik w handleLogImport (nic nie zapisuje; użytkownik zatwierdza w oknie).
func handleQRZFetch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost || !isLocalReq(r) {
		http.Error(w, "tylko z komputera (POST)", http.StatusForbidden)
		return
	}
	qs, err := FetchQRZLogbook()
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"format": "QRZ", "items": logbook.PrepareImport(qs), "qrz": true})
}
