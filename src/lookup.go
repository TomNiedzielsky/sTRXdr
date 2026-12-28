// SPDX-License-Identifier: GPL-3.0-only
//
// Dane korespondenta: kraj/strefy z cty.dat (lokalnie, AD1C – country-files.com),
// imię/QTH z QRZ.com XML (gdy zalogowany) lub HamQTH (opcjonalny login), oraz historia QSO z własnego logu.
// Eksport: ADIF zawsze na Pulpit + wysyłka do QRZ Logbook (API, gdy podano klucz).
package main

import (
	"bufio"
	_ "embed"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed cty.dat
var ctyData string

type Entity struct {
	Name string  `json:"name"`
	CQ   int     `json:"cq"`
	ITU  int     `json:"itu"`
	Cont string  `json:"cont"`
	Lat  float64 `json:"lat"`
	Lon  float64 `json:"lon"` // cty.dat: dodatnia = zachód; tu już zamienione (wschód +)
	Pfx  string  `json:"pfx"`
}

type ctyMatch struct {
	e       *Entity
	cq, itu int
}

var cty struct {
	once  sync.Once
	pfx   map[string]ctyMatch
	exact map[string]ctyMatch
	maxL  int
}

func ctyLoad() {
	cty.pfx, cty.exact = map[string]ctyMatch{}, map[string]ctyMatch{}
	sc := bufio.NewScanner(strings.NewReader(ctyData))
	sc.Buffer(make([]byte, 1<<16), 1<<20)
	var cur *Entity
	for sc.Scan() {
		line := sc.Text()
		if line == "" {
			continue
		}
		if line[0] != ' ' && line[0] != '\t' {
			f := strings.Split(line, ":")
			if len(f) < 8 {
				continue
			}
			e := &Entity{Name: strings.TrimSpace(f[0]), Cont: strings.TrimSpace(f[3]), Pfx: strings.TrimPrefix(strings.TrimSpace(f[7]), "*")}
			e.CQ, _ = strconv.Atoi(strings.TrimSpace(f[1]))
			e.ITU, _ = strconv.Atoi(strings.TrimSpace(f[2]))
			e.Lat, _ = strconv.ParseFloat(strings.TrimSpace(f[4]), 64)
			lon, _ := strconv.ParseFloat(strings.TrimSpace(f[5]), 64)
			e.Lon = -lon
			cur = e
			continue
		}
		if cur == nil {
			continue
		}
		for _, tok := range strings.Split(strings.TrimSpace(line), ",") {
			tok = strings.TrimSuffix(strings.TrimSpace(tok), ";")
			if tok == "" {
				continue
			}
			m := ctyMatch{e: cur, cq: cur.CQ, itu: cur.ITU}
			exact := strings.HasPrefix(tok, "=")
			tok = strings.TrimPrefix(tok, "=")
			// nadpisania (cq) [itu] <lat/lon> {cont} ~tz~
			cut := len(tok)
			for i, ch := range tok {
				if strings.ContainsRune("([<{~", ch) {
					cut = i
					break
				}
			}
			mods := tok[cut:]
			tok = tok[:cut]
			if a := strings.Index(mods, "("); a >= 0 {
				if b := strings.Index(mods[a:], ")"); b > 0 {
					m.cq, _ = strconv.Atoi(mods[a+1 : a+b])
				}
			}
			if a := strings.Index(mods, "["); a >= 0 {
				if b := strings.Index(mods[a:], "]"); b > 0 {
					m.itu, _ = strconv.Atoi(mods[a+1 : a+b])
				}
			}
			if exact {
				cty.exact[tok] = m
			} else {
				cty.pfx[tok] = m
				if len(tok) > cty.maxL {
					cty.maxL = len(tok)
				}
			}
		}
	}
}

// LookupEntity: kraj i strefy dla znaku (najdłuższy pasujący prefiks; znak/P, /M pomijane).
func LookupEntity(call string) (Entity, bool) {
	cty.once.Do(ctyLoad)
	call = strings.ToUpper(strings.TrimSpace(call))
	if m, ok := cty.exact[call]; ok {
		e := *m.e
		e.CQ, e.ITU = m.cq, m.itu
		return e, true
	}
	base := call
	if parts := strings.Split(call, "/"); len(parts) > 1 {
		// prefiks przed/po ukośniku (np. DL/SQ9TN, SQ9TN/P, SQ9TN/9)
		best := parts[0]
		for _, p := range parts {
			switch p {
			case "P", "M", "MM", "AM", "QRP", "A":
				continue
			}
			if len(p) < len(best) && len(p) > 0 {
				best = p
			}
		}
		base = best
	}
	for l := min(len(base), cty.maxL); l > 0; l-- {
		if m, ok := cty.pfx[base[:l]]; ok {
			e := *m.e
			e.CQ, e.ITU = m.cq, m.itu
			return e, true
		}
	}
	return Entity{}, false
}

// ---------- QRZ.com XML / HamQTH ----------

type CallInfo struct {
	Call    string `json:"call"`
	Name    string `json:"name,omitempty"`
	QTH     string `json:"qth,omitempty"`
	Grid    string `json:"grid,omitempty"`
	Country string `json:"country,omitempty"`
	CQ      int    `json:"cq,omitempty"`
	ITU     int    `json:"itu,omitempty"`
	Cont    string `json:"cont,omitempty"`
	Source  string `json:"source,omitempty"` // cty / qrz / hamqth
	QSOs    int    `json:"qsos"`             // ile QSO w moim logu
	Last    int64  `json:"last,omitempty"`   // ostatnie QSO (unix ms)
	Bands   string `json:"bands,omitempty"`
	Err     string `json:"err,omitempty"`
}

var httpc = &http.Client{Timeout: 8 * time.Second}

var lk struct {
	mu        sync.Mutex
	qrzKey    string
	qrzUser   string
	hqID      string
	hqUser    string
	hqAt      time.Time
	cache     map[string]CallInfo
	cacheTime map[string]time.Time
}

type qrzXML struct {
	Session struct {
		Key   string `xml:"Key"`
		Error string `xml:"Error"`
	} `xml:"Session"`
	Callsign struct {
		Call    string `xml:"call"`
		FName   string `xml:"fname"`
		Name    string `xml:"name"`
		Addr2   string `xml:"addr2"`
		Country string `xml:"country"`
		Grid    string `xml:"grid"`
		CQ      string `xml:"cqzone"`
		ITU     string `xml:"ituzone"`
	} `xml:"Callsign"`
}

const qrzURL = "https://xmldata.qrz.com/xml/current/"

func qrzLogin(user, pass string) (string, error) {
	v := url.Values{"username": {user}, "password": {pass}, "agent": {"sTRXdr-" + Version}}
	r, err := httpc.Get(qrzURL + "?" + v.Encode())
	if err != nil {
		return "", err
	}
	defer r.Body.Close()
	var x qrzXML
	if err := xml.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&x); err != nil {
		return "", err
	}
	if x.Session.Key == "" {
		if x.Session.Error == "" {
			x.Session.Error = "brak klucza sesji"
		}
		return "", errors.New("QRZ: " + x.Session.Error)
	}
	return x.Session.Key, nil
}

func qrzDayCount() (int, string) {
	day := time.Now().UTC().Format("20060102")
	b, _ := os.ReadFile(filepath.Join(dataDir(), "qrz-day.txt"))
	n, d := 0, ""
	fmt.Sscanf(string(b), "%s %d", &d, &n)
	if d != day {
		return 0, day
	}
	return n, day
}

func qrzDayOK() bool {
	n, _ := qrzDayCount()
	return n < 100
}

func qrzDayInc() {
	n, day := qrzDayCount()
	_ = os.WriteFile(filepath.Join(dataDir(), "qrz-day.txt"), []byte(fmt.Sprintf("%s %d\n", day, n+1)), 0o600)
}

func qrzLookup(call string) (*CallInfo, error) {
	cf := getConfig()
	if cf.Lookup.QRZUser == "" || cf.Lookup.QRZPass == "" {
		return nil, nil
	}
	if !qrzDayOK() {
		return nil, nil // limit 100/dzień – po prostu nie pobieraj
	}
	lk.mu.Lock()
	key := lk.qrzKey
	if lk.qrzUser != cf.Lookup.QRZUser {
		key = ""
	}
	lk.mu.Unlock()
	for try := 0; try < 2; try++ {
		if key == "" {
			k, err := qrzLogin(cf.Lookup.QRZUser, cf.Lookup.QRZPass)
			if err != nil {
				return nil, err
			}
			key = k
			lk.mu.Lock()
			lk.qrzKey, lk.qrzUser = k, cf.Lookup.QRZUser
			lk.mu.Unlock()
		}
		r, err := httpc.Get(qrzURL + "?" + url.Values{"s": {key}, "callsign": {call}}.Encode())
		if err != nil {
			return nil, err
		}
		var x qrzXML
		err = xml.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&x)
		r.Body.Close()
		if err != nil {
			return nil, err
		}
		if x.Callsign.Call == "" {
			if strings.Contains(strings.ToLower(x.Session.Error), "session") || x.Session.Key == "" {
				key = ""
				continue // sesja wygasła – zaloguj ponownie
			}
			return nil, errors.New("QRZ: " + x.Session.Error)
		}
		ci := &CallInfo{Call: strings.ToUpper(x.Callsign.Call), Name: strings.TrimSpace(x.Callsign.FName + " " + x.Callsign.Name),
			QTH: x.Callsign.Addr2, Grid: x.Callsign.Grid, Country: x.Callsign.Country, Source: "qrz"}
		ci.CQ, _ = strconv.Atoi(x.Callsign.CQ)
		ci.ITU, _ = strconv.Atoi(x.Callsign.ITU)
		qrzDayInc()
		return ci, nil
	}
	return nil, errors.New("QRZ: nie udało się zalogować")
}

type hqXML struct {
	Session struct {
		ID    string `xml:"session_id"`
		Error string `xml:"error"`
	} `xml:"session"`
	Search struct {
		Call    string `xml:"callsign"`
		Nick    string `xml:"nick"`
		QTH     string `xml:"qth"`
		Country string `xml:"country"`
		Grid    string `xml:"grid"`
		CQ      string `xml:"cq"`
		ITU     string `xml:"itu"`
	} `xml:"search"`
}

func hamqthLookup(call string) (*CallInfo, error) {
	cf := getConfig()
	if cf.Lookup.HamQTHUser == "" || cf.Lookup.HamQTHPass == "" {
		return nil, nil
	}
	lk.mu.Lock()
	id := lk.hqID
	if lk.hqUser != cf.Lookup.HamQTHUser || time.Since(lk.hqAt) > 50*time.Minute {
		id = ""
	}
	lk.mu.Unlock()
	get := func(q url.Values) (*hqXML, error) {
		r, err := httpc.Get("https://www.hamqth.com/xml.php?" + q.Encode())
		if err != nil {
			return nil, err
		}
		defer r.Body.Close()
		var x hqXML
		return &x, xml.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&x)
	}
	if id == "" {
		x, err := get(url.Values{"u": {cf.Lookup.HamQTHUser}, "p": {cf.Lookup.HamQTHPass}})
		if err != nil {
			return nil, err
		}
		if x.Session.ID == "" {
			return nil, errors.New("HamQTH: " + x.Session.Error)
		}
		id = x.Session.ID
		lk.mu.Lock()
		lk.hqID, lk.hqUser, lk.hqAt = id, cf.Lookup.HamQTHUser, time.Now()
		lk.mu.Unlock()
	}
	x, err := get(url.Values{"id": {id}, "callsign": {call}, "prg": {"sTRXdr"}})
	if err != nil {
		return nil, err
	}
	if x.Search.Call == "" {
		return nil, errors.New("HamQTH: " + x.Session.Error)
	}
	ci := &CallInfo{Call: strings.ToUpper(x.Search.Call), Name: x.Search.Nick, QTH: x.Search.QTH, Grid: x.Search.Grid, Country: x.Search.Country, Source: "hamqth"}
	ci.CQ, _ = strconv.Atoi(x.Search.CQ)
	ci.ITU, _ = strconv.Atoi(x.Search.ITU)
	return ci, nil
}

// fillGaps: puste pola to uzupełnione z from (to, co już jest, zostaje).
func fillGaps(to *CallInfo, from CallInfo) {
	for _, p := range [][2]*string{{&to.Name, &from.Name}, {&to.QTH, &from.QTH}, {&to.Grid, &from.Grid}, {&to.Country, &from.Country}} {
		if *p[0] == "" {
			*p[0] = *p[1]
		}
	}
	if to.CQ == 0 {
		to.CQ = from.CQ
	}
	if to.ITU == 0 {
		to.ITU = from.ITU
	}
}

// LookupCall: cty.dat + historia natychmiast; online (QRZ, potem HamQTH) gdy online=true.
func LookupCall(call string, online bool) CallInfo {
	call = strings.ToUpper(strings.TrimSpace(call))
	ci := CallInfo{Call: call, Source: "cty"}
	if e, ok := LookupEntity(call); ok {
		ci.Country, ci.CQ, ci.ITU, ci.Cont = e.Name, e.CQ, e.ITU, e.Cont
	}
	bands := map[string]bool{}
	for _, q := range logbook.List() {
		if q.Call == call {
			ci.QSOs++
			if q.T > ci.Last {
				ci.Last = q.T
			}
			if ci.Name == "" && q.Name != "" {
				ci.Name = q.Name
			}
			if ci.Grid == "" && q.Grid != "" {
				ci.Grid = q.Grid
			}
			if ci.QTH == "" && q.QTH != "" {
				ci.QTH = q.QTH
			}
			bands[q.Band] = true
		}
	}
	for b := range bands {
		ci.Bands += b + " "
	}
	ci.Bands = strings.TrimSpace(ci.Bands)
	if !online || len(call) < 3 {
		return ci
	}
	lk.mu.Lock()
	if lk.cache == nil {
		lk.cache, lk.cacheTime = map[string]CallInfo{}, map[string]time.Time{}
	}
	c, ok := lk.cache[call]
	if ok && time.Since(lk.cacheTime[call]) > 6*time.Hour {
		ok = false
	}
	lk.mu.Unlock()
	if !ok {
		var on *CallInfo
		var err error
		if on, err = qrzLookup(call); on == nil {
			if err != nil {
				ci.Err = err.Error()
			}
			on, err = hamqthLookup(call)
			if err != nil && ci.Err == "" {
				ci.Err = err.Error()
			}
		} else if on.Grid == "" { // darmowe konto QRZ nie dostaje lokatora ani stref – uzupełnij z HamQTH
			if hq, _ := hamqthLookup(call); hq != nil {
				fillGaps(on, *hq)
			}
		}
		if on == nil {
			return ci
		}
		c = *on
		lk.mu.Lock()
		lk.cache[call], lk.cacheTime[call] = c, time.Now()
		lk.mu.Unlock()
	}
	if c.Name != "" {
		ci.Name = c.Name
	}
	if c.QTH != "" {
		ci.QTH = c.QTH
	}
	if c.Grid != "" {
		ci.Grid = c.Grid
	}
	if c.Country != "" {
		ci.Country = c.Country
	}
	if c.CQ > 0 {
		ci.CQ = c.CQ
	}
	if c.ITU > 0 {
		ci.ITU = c.ITU
	}
	ci.Source = c.Source
	ci.Err = ""
	return ci
}

// TestLogin: sprawdzenie loginu QRZ / HamQTH z Ustawień.
func TestLogin(svc string) error {
	cf := getConfig()
	switch svc {
	case "qrz":
		_, err := qrzLogin(cf.Lookup.QRZUser, cf.Lookup.QRZPass)
		if err == nil {
			lk.mu.Lock()
			lk.qrzKey = ""
			lk.mu.Unlock()
		}
		return err
	case "hamqth":
		lk.mu.Lock()
		lk.hqID = ""
		lk.mu.Unlock()
		probe := myCall() // 2.1.0: próbne wyszukanie własnego znaku
		if probe == "" {
			probe = "SQ9TN"
		}
		_, err := hamqthLookup(probe)
		return err
	}
	return errors.New("nieznana usługa")
}

// ---------- eksport ----------

// ExportADIFDesktop: zapis ADIF na Pulpicie (zawsze) – zwraca ścieżkę. onlyNew = tylko łączności nowe od ostatniego razu (lognew.go).
func ExportADIFDesktop(onlyNew bool) (string, error) {
	kind, qs := "-log-", logbook.List()
	if onlyNew {
		kind, qs = "-log-nowe-", newQSOs(qs)
	}
	name := filepath.Join(desktopDir(), exportBase()+kind+time.Now().Format("2006-01-02_1504")+".adi")
	if err := os.WriteFile(name, []byte(logbook.adifOf(qs)), 0o644); err != nil || !onlyNew {
		return name, err
	}
	return name, logbook.markExported(qs)
}

// UploadQRZLogbook: wysyła QSO jeszcze niewysłane (API QRZ Logbook: KEY, ACTION=INSERT, ADIF).
func UploadQRZLogbook() (ok, failed int, err error) {
	key := getConfig().Lookup.QRZLogKey
	if key == "" {
		return 0, 0, nil
	}
	for _, q := range logbook.List() {
		if q.Uploaded {
			continue
		}
		rec := logbook.adifRecord(q)
		form := url.Values{"KEY": {key}, "ACTION": {"INSERT"}, "ADIF": {rec}}
		r, e := httpc.PostForm("https://logbook.qrz.com/api", form)
		if e != nil {
			return ok, failed + 1, e
		}
		b, _ := io.ReadAll(io.LimitReader(r.Body, 4096))
		r.Body.Close()
		res, _ := url.ParseQuery(strings.TrimSpace(string(b)))
		switch res.Get("RESULT") {
		case "OK", "REPLACE":
			ok++
			logbook.MarkUploaded(q.ID)
		default:
			if strings.Contains(strings.ToLower(res.Get("REASON")), "duplicate") {
				logbook.MarkUploaded(q.ID)
				continue
			}
			failed++
			err = fmt.Errorf("QRZ Logbook: %s %s", res.Get("RESULT"), res.Get("REASON"))
			if strings.Contains(strings.ToLower(res.Get("REASON")), "key") {
				return ok, failed, err
			}
		}
	}
	if ok > 0 {
		log.Printf("QRZ Logbook: wysłano %d QSO", ok)
	}
	return ok, failed, err
}
