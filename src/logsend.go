// SPDX-License-Identifier: GPL-3.0-only
// Wysyłanie logu do LoTW, eQSL i Club Log: ręcznie (okno Eksport) i samo po zapisaniu łączności. Ustawienia → Stacja i QRZ.
// Każdy serwis ma własny znacznik w łączności (QSO.Out), więc nic nie idzie dwa razy; poprawiona łączność idzie jeszcze raz.
// Wychodzą tylko dane potrzebne do potwierdzenia (bez imienia, notatki i QTH). Program niczego w serwisach nie kasuje.
// LoTW: podpisuje i wysyła TQSL użytkownika (lotw.go). eQSL: ImportADIF.cfm. Club Log: REST API v1 z kluczem użytkownika.
// QRZ Logbook ma swój, sprawdzony kod: qrzlog.go. UI: web/logsend.js. Testy: logsend_test.go (udawane serwery).
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// LogSend: ustawienia wysyłania. …Auto = chwila włączenia (ms): same idą tylko łączności od tej chwili; 0 = wyłączone.
type LogSend struct {
	LotwLoc  string `json:"lotwLoc,omitempty"` // nazwa „Station Location” z TQSL
	LotwAuto int64  `json:"lotwAuto,omitempty"`
	EqslUser string `json:"eqslUser,omitempty"`
	EqslPass string `json:"eqslPass,omitempty"`
	EqslAuto int64  `json:"eqslAuto,omitempty"`
	ClubKey  string `json:"clubKey,omitempty"`
	ClubAuto int64  `json:"clubAuto,omitempty"`
}

var (
	eqslURL  = "https://www.eqsl.cc/qslcard/ImportADIF.cfm" // zmienne: testy
	clubURL  = "https://clublog.org/api/v1/qso/batch"
	sendHTTP = &http.Client{Timeout: 2 * time.Minute, Transport: offlineRT{http.DefaultTransport}}
	sendGap  = 1200 * time.Millisecond // Club Log: najwyżej 60 zapytań na minutę
)

// sendErr: błąd kończący wysyłanie. Kod tłumaczy okno (web/logsend.js), Text to słowa serwisu.
// Dead = nie próbuj sam, dopóki użytkownik nie zmieni ustawień (złe hasło, brak TQSL).
type sendErr struct {
	Code, Text string
	Dead       bool
}

func (e *sendErr) Error() string { return strings.TrimSpace(e.Code + " " + e.Text) }

type logSvc struct {
	id, name string
	bit      uint8
	chunk    int           // najwięcej łączności w jednej porcji
	gap      time.Duration // przerwa po udanym wysłaniu samo (żeby nie uruchamiać TQSL co minutę)
	key      func(LogSend) string
	auto     func(*LogSend) *int64
	// send: bad = odrzucone łączności z powodem; pozostałe z porcji są w serwisie. Przy błędzie nic z porcji nie jest oznaczane.
	send func(LogSend, []QSO) (bad map[int64]string, err error)
	mu   sync.Mutex
}

var logSvcs = []*logSvc{
	{id: "lotw", name: "LoTW", bit: 1, chunk: 1 << 30, gap: 10 * time.Minute, send: sendLotw,
		key: func(c LogSend) string { return c.LotwLoc }, auto: func(c *LogSend) *int64 { return &c.LotwAuto }},
	{id: "eqsl", name: "eQSL", bit: 2, chunk: 100, gap: time.Minute, send: sendEqsl,
		key: func(c LogSend) string {
			if c.EqslUser == "" || c.EqslPass == "" {
				return ""
			}
			return c.EqslUser + "\n" + c.EqslPass
		}, auto: func(c *LogSend) *int64 { return &c.EqslAuto }},
	{id: "club", name: "Club Log", bit: 4, chunk: 100, send: sendClub,
		key: func(c LogSend) string { return c.ClubKey }, auto: func(c *LogSend) *int64 { return &c.ClubAuto }},
}

func logSvcOf(id string) *logSvc {
	for _, s := range logSvcs {
		if s.id == id {
			return s
		}
	}
	return nil
}

// sendable: łączności z CB (11 m) nie należą do serwisów krótkofalarskich.
func sendable(q QSO) bool {
	return q.Call != "" && q.T > 0 && (q.Freq > 0 || q.Band != "") && !(q.Freq >= 26e6 && q.Freq < 28e6) && !strings.HasPrefix(q.Band, "11")
}

// sendRecord: łączność bez prywatnych pól; MY_GRIDSQUARE pominięte, bo TQSL odrzuca łączność, gdy różni się od jego ustawień.
func sendRecord(q QSO) string {
	r := logbook.adifRecord(QSO{T: q.T, Call: q.Call, Freq: q.Freq, FreqRx: q.FreqRx, Mode: q.Mode, Band: q.Band, RstS: q.RstS, RstR: q.RstR, Grid: q.Grid})
	return strings.Replace(r, adifField("MY_GRIDSQUARE", myStation().Grid), "", 1)
}

func sendFile(qs []QSO) string {
	var b strings.Builder
	b.WriteString("sTRXdr\n" + adifField("ADIF_VER", "3.1.4") + adifField("PROGRAMID", "sTRXdr") + "<EOH>\n")
	for _, q := range qs {
		b.WriteString(sendRecord(q) + "\n")
	}
	return b.String()
}

// markOut: oznacza wysłane. Łączność poprawiona w trakcie wysyłania zostaje niewysłana.
func (l *Logbook) markOut(bit uint8, qs []QSO) error {
	by := map[int64]QSO{}
	for _, q := range qs {
		by[q.ID] = q
	}
	return l.mark(func(q *QSO) bool {
		s, ok := by[q.ID]
		if !ok || q.Out&bit != 0 || s.Call != q.Call || s.T != q.T || s.Freq != q.Freq || s.Mode != q.Mode {
			return false
		}
		q.Out |= bit
		return true
	})
}

// run: wysyła niewysłane łączności spełniające want, porcjami. Zwraca liczbę przyjętych i odrzucone.
func (s *logSvc) run(want func(QSO) bool, each func(done, all int)) (sent int, bad map[int64]string, err error) {
	bad = map[int64]string{}
	c := getConfig().LogSend
	switch {
	case s.key(c) == "":
		return 0, bad, &sendErr{Code: "nokey", Dead: true}
	case myCall() == "":
		return 0, bad, &sendErr{Code: "nocall", Dead: true}
	case netOffline():
		return 0, bad, &sendErr{Code: "net"}
	}
	if !s.mu.TryLock() {
		return 0, bad, &sendErr{Code: "busy"}
	}
	defer s.mu.Unlock()
	qs := logbook.Find(func(q QSO) bool { return q.Out&s.bit == 0 && sendable(q) && want(q) })
	sort.Slice(qs, func(i, j int) bool { return qs[i].T > qs[j].T }) // od najnowszych: patrz eqslDate
	for i := 0; i < len(qs); i += s.chunk {
		if i > 0 {
			time.Sleep(sendGap)
		}
		part := qs[i:min(i+s.chunk, len(qs))]
		no, e := s.send(c, part)
		var se *sendErr
		if errors.As(e, &se) && se.Code == "eqsldate" && sent > 0 { // nowsze przeszły, więc hasło jest dobre, a te są sprzed konta
			no, e = map[int64]string{}, nil
			for _, q := range part {
				no[q.ID] = se.Text
			}
		}
		if e != nil {
			return sent, bad, e
		}
		var ok []QSO
		for _, q := range part {
			if r, is := no[q.ID]; is {
				bad[q.ID] = r
			} else {
				ok = append(ok, q)
			}
		}
		if e := logbook.markOut(s.bit, ok); e != nil {
			return sent, bad, &sendErr{Code: "save", Text: e.Error()}
		}
		sent += len(ok)
		each(i+len(part), len(qs))
	}
	return sent, bad, nil
}

// report: wynik do okien i dziennika (bez haseł i kluczy).
func (s *logSvc) report(sent int, bad map[int64]string, err error, auto bool) {
	m := map[string]any{"type": "logSend", "svc": s.id, "ok": sent, "bad": len(bad), "auto": auto}
	for id, r := range bad {
		for _, q := range logbook.Find(func(q QSO) bool { return q.ID == id }) {
			m["why"] = q.Call + ": " + r
		}
		break
	}
	if err != nil {
		var se *sendErr
		if !errors.As(err, &se) {
			se = &sendErr{Code: "err", Text: err.Error()}
		}
		m["code"], m["text"] = se.Code, se.Text
	}
	log.Printf("%s: wysłano %d, odrzucono %d, błąd: %v, powód: %v", s.name, sent, len(bad), err, m["why"])
	clients.Broadcast(jsonMsg(m))
	if sent > 0 {
		clients.Broadcast(jsonMsg(map[string]any{"type": "logChanged"}))
	}
}

// logSendCmd: przycisk w oknie. what: „all” = wszystkie niewysłane,
// „mark” = nic nie wysyłaj, tylko uznaj wszystkie za wysłane (log był już wgrany innym programem).
func logSendCmd(id, what string) {
	s := logSvcOf(id)
	if s == nil {
		return
	}
	if what == "mark" {
		if err := logbook.markOut(s.bit, logbook.List()); err != nil {
			s.report(0, nil, &sendErr{Code: "save", Text: err.Error()}, false)
		}
		clients.Broadcast(jsonMsg(map[string]any{"type": "logChanged"}))
		return
	}
	sent, bad, err := s.run(func(QSO) bool { return true }, func(done, all int) {
		clients.Broadcast(jsonMsg(map[string]any{"type": "logSend", "svc": s.id, "done": done, "all": all}))
	})
	s.report(sent, bad, err, false)
}

// ---------- wysyłanie samo ----------

type autoSend struct {
	key  string
	bad  map[int64]bool // odrzucone: nie próbuj w kółko (do restartu albo zmiany ustawień)
	dead bool
	next time.Time
	gap  time.Duration
	told string
}

func (a *autoSend) step(s *logSvc, now time.Time) {
	c := getConfig().LogSend
	if k := s.key(c); k != a.key {
		*a = autoSend{key: k}
	}
	since := *s.auto(&c)
	if a.key == "" || since <= 0 || a.dead || netOffline() || now.Before(a.next) {
		return
	}
	due := func(q QSO) bool { // qrzAutoWait: czas na poprawienie pomyłki
		return q.T >= since && q.T <= now.Add(-qrzAutoWait).UnixMilli() && !a.bad[q.ID]
	}
	if len(logbook.Find(func(q QSO) bool { return q.Out&s.bit == 0 && sendable(q) && due(q) })) == 0 {
		return
	}
	sent, bad, err := s.run(due, func(int, int) {})
	if a.bad == nil {
		a.bad = map[int64]bool{}
	}
	for id := range bad {
		a.bad[id] = true
	}
	if err == nil {
		a.gap, a.next, a.told = 0, now.Add(s.gap), ""
		s.report(sent, bad, nil, true)
		return
	}
	var se *sendErr
	if errors.As(err, &se) && se.Code == "busy" {
		return
	}
	a.dead = se != nil && se.Dead
	a.gap = min(max(2*a.gap, time.Minute), 30*time.Minute)
	a.next = now.Add(a.gap)
	if sent > 0 || err.Error() != a.told { // ten sam błąd mów raz
		a.told = err.Error()
		s.report(sent, bad, err, true)
	}
}

func logSendLoop() {
	for _, s := range logSvcs { // osobno: TQSL może trwać minuty i nie wstrzymuje pozostałych
		go func() {
			var a autoSend
			for now := range time.Tick(10 * time.Second) {
				a.step(s, now)
			}
		}()
	}
}

// ---------- eQSL ----------

var (
	reEqslRes = regexp.MustCompile(`(?i)Result:\s*(\d+)\s+out of\s+(\d+)\s+records? added`)
	reEqslErr = regexp.MustCompile(`(?i)Error:\s*([^<\r\n]+)`)
	reEqslBad = regexp.MustCompile(`(?i)Warning:\s*([^<\r\n]+)`)
	// eQSL tak samo odpowiada na złe hasło i na łączność sprzed daty początku konta; wcześniejsze w pliku są już wtedy przyjęte
	reEqslDate = regexp.MustCompile(`(?i)No match on .* for date (\d{8} \d\d:\d\d)`)
)

func sendEqsl(c LogSend, qs []QSO) (map[int64]string, error) {
	var b bytes.Buffer
	w := multipart.NewWriter(&b)
	w.WriteField("EQSL_USER", c.EqslUser)
	w.WriteField("EQSL_PSWD", c.EqslPass)
	f, _ := w.CreateFormFile("Filename", "strxdr.adi")
	io.WriteString(f, sendFile(qs))
	w.Close()
	body, code, err := sendPost(eqslURL, w.FormDataContentType(), "", b.Bytes())
	if err != nil {
		return nil, err
	}
	t := html.UnescapeString(string(body))
	if m := reEqslErr.FindStringSubmatch(t); m != nil {
		if d := reEqslDate.FindStringSubmatch(m[1]); d != nil {
			return eqslDate(c, qs, d[1], strings.TrimSpace(m[1]))
		}
		low := strings.ToLower(m[1])
		if strings.HasPrefix(low, "no match") || strings.HasPrefix(low, "missing") {
			return nil, &sendErr{Code: "auth", Text: strings.TrimSpace(m[1]), Dead: true}
		}
		return nil, &sendErr{Code: "err", Text: strings.TrimSpace(m[1])}
	}
	m := reEqslRes.FindStringSubmatch(t)
	if code != 200 || m == nil {
		return nil, &sendErr{Code: "err", Text: "HTTP " + strconv.Itoa(code)}
	}
	added, _ := strconv.Atoi(m[1])
	dup, why := 0, ""
	for _, x := range reEqslBad.FindAllStringSubmatch(t, -1) {
		if strings.Contains(strings.ToLower(x[1]), "duplicate") {
			dup++
		} else if why == "" {
			why = strings.TrimSpace(x[1])
		}
	}
	switch {
	case added+dup >= len(qs):
		return nil, nil
	case len(qs) == 1:
		if why == "" {
			why = m[0]
		}
		return map[int64]string{qs[0].ID: why}, nil
	}
	// eQSL nie podaje numeru złej łączności: dziel porcję na pół, aż zostanie sama (wysłane wcześniej wrócą jako powtórki)
	bad := map[int64]string{}
	for _, half := range [][]QSO{qs[:len(qs)/2], qs[len(qs)/2:]} {
		time.Sleep(sendGap / 4)
		b, err := sendEqsl(c, half)
		if err != nil {
			return nil, err
		}
		for id, r := range b {
			bad[id] = r
		}
	}
	return bad, nil
}

// eqslDate: porcja (od najnowszych) stanęła na łączności z daty at: nowsze wyślij osobno, ta i starsze odpadają.
// Gdy nie ma nowszych, nie wiadomo, czy winne jest hasło, czy data – rozstrzyga run.
func eqslDate(c LogSend, qs []QSO, at, why string) (map[int64]string, error) {
	t, err := time.Parse("20060102 15:04", at)
	if err != nil {
		return nil, &sendErr{Code: "err", Text: why}
	}
	var newer []QSO
	old := map[int64]string{}
	for _, q := range qs {
		if time.UnixMilli(q.T).UTC().Truncate(time.Minute).After(t) {
			newer = append(newer, q)
		} else {
			old[q.ID] = why
		}
	}
	if len(newer) == 0 || len(old) == 0 {
		return nil, &sendErr{Code: "eqsldate", Text: why, Dead: true}
	}
	bad, err := sendEqsl(c, newer)
	if err != nil {
		return nil, err
	}
	for id, r := range bad {
		old[id] = r
	}
	return old, nil
}

// ---------- Club Log ----------

func sendClub(c LogSend, qs []QSO) (map[int64]string, error) {
	type item struct {
		Call string `json:"call"`
		Adif string `json:"adif"`
	}
	in := struct {
		QSOs []item `json:"qsos"`
	}{}
	for _, q := range qs {
		in.QSOs = append(in.QSOs, item{myCall(), sendRecord(q)})
	}
	b, _ := json.Marshal(in)
	body, code, err := sendPost(clubURL, "application/json", c.ClubKey, b)
	if err != nil {
		return nil, err
	}
	var out map[string]json.RawMessage
	json.Unmarshal(body, &out)
	if code >= 400 {
		var e struct{ Code, Message string }
		json.Unmarshal(out["error"], &e)
		if e.Message == "" {
			e.Message = "HTTP " + strconv.Itoa(code)
		}
		switch code {
		case 401:
			return nil, &sendErr{Code: "auth", Text: e.Message, Dead: true}
		case 403: // znak nie należy do tego konta
			return nil, &sendErr{Code: "call", Text: e.Message, Dead: true}
		case 429:
			return nil, &sendErr{Code: "limit", Text: e.Message}
		}
		return nil, &sendErr{Code: "err", Text: e.Message}
	}
	// Opis nie podaje nazwy listy wyników, więc bierzemy tę, która ma tyle pozycji, ile wysłaliśmy
	type result struct {
		Status, Message string
		Error           json.RawMessage
	}
	var res []result
	for _, v := range out {
		var r []result
		if json.Unmarshal(v, &r) == nil && len(r) == len(qs) && r[0].Status != "" {
			res = r
		}
	}
	if res == nil {
		return nil, &sendErr{Code: "err", Text: fmt.Sprintf("HTTP %d: niezrozumiała odpowiedź", code), Dead: true}
	}
	bad := map[int64]string{}
	for i, r := range res {
		switch r.Status {
		case "created", "duplicate", "updated":
		default:
			bad[qs[i].ID] = strings.TrimSpace(cleanStr(r.Status+" "+r.Message+" "+string(r.Error), 200))
		}
	}
	return bad, nil
}

func sendPost(url, ctype, bearer string, b []byte) ([]byte, int, error) {
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(b))
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Content-Type", ctype)
	req.Header.Set("User-Agent", "sTRXdr/"+Version)
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	r, err := sendHTTP.Do(req)
	if err != nil {
		return nil, 0, &sendErr{Code: "net", Text: err.Error()}
	}
	defer r.Body.Close()
	out, err := io.ReadAll(io.LimitReader(r.Body, 8<<20))
	if err != nil {
		return nil, 0, &sendErr{Code: "net", Text: err.Error()}
	}
	return out, r.StatusCode, nil
}
