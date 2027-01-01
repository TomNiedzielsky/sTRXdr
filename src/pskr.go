// SPDX-License-Identifier: GPL-3.0-only
//
// pskr.go (3.2.0): zakładka PSKR „Kto mnie słyszy” – raporty odbioru Twojego znaku z PSK Reporter (emisje cyfrowe:
// FT8/FT4/PSK/RTTY…, zapytanie co 5 min – tak prosi serwis) i z Reverse Beacon Network (CW, skimmery przez telnet).
// Domyślnie wyłączone; po włączeniu wysyłamy do tych serwisów tylko własny znak (zapytanie / login RBN).
// Tylko odbiór, nic nie publikujemy. Raporty starsze niż 60 min znikają.
package main

import (
	"bufio"
	"encoding/xml"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type PskrConf struct {
	On bool `json:"on"`
}

// HeardRep: jedna stacja odbiorcza (ostatni raport na danym paśmie i emisji).
type HeardRep struct {
	Rx   string `json:"rx"`             // znak odbiorcy (skimmer bez „-#”)
	Grid string `json:"grid,omitempty"` // lokator odbiorcy (z PSK Reporter; RBN: środek kraju)
	Cty  string `json:"cty,omitempty"`
	Band string `json:"b"`
	Mode string `json:"md"`
	SNR  int    `json:"snr"`
	Freq uint32 `json:"f"` // Hz
	T    int64  `json:"t"` // unix ms
	Km   int    `json:"km,omitempty"`
	Src  string `json:"src"` // pskr | rbn
}

type pskrSvc struct {
	mu    sync.Mutex
	reps  map[string]*HeardRep
	st    map[string]SrcState
	stop  chan struct{}
	me    string // znak, o który pytamy
	dirty bool
	bcast func(v any)
}

var pskr = &pskrSvc{reps: map[string]*HeardRep{}, st: map[string]SrcState{}}

const pskrKeep = 60 * time.Minute

func (p *pskrSvc) setSt(src string, f func(s *SrcState)) {
	p.mu.Lock()
	s := p.st[src]
	f(&s)
	p.st[src] = s
	p.dirty = true
	p.mu.Unlock()
}

// add: dopisuje raport (ten sam odbiorca + pasmo + emisja = jeden wiersz, zostaje najnowszy).
func (p *pskrSvc) add(r HeardRep) {
	if r.Rx == "" || r.Band == "" {
		return
	}
	k := r.Rx + "|" + r.Band + "|" + r.Mode
	p.mu.Lock()
	defer p.mu.Unlock()
	if o := p.reps[k]; o != nil && o.T > r.T {
		return
	}
	cp := r
	p.reps[k] = &cp
	p.dirty = true
}

// List: raporty z ostatnich 60 min, najnowsze pierwsze.
func (p *pskrSvc) List() []HeardRep {
	p.mu.Lock()
	defer p.mu.Unlock()
	old := time.Now().Add(-pskrKeep).UnixMilli()
	out := make([]HeardRep, 0, len(p.reps))
	for k, r := range p.reps {
		if r.T < old {
			delete(p.reps, k)
			continue
		}
		out = append(out, *r)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].T != out[j].T {
			return out[i].T > out[j].T
		}
		return out[i].Rx < out[j].Rx
	})
	return out
}

func (p *pskrSvc) msg() map[string]any {
	p.mu.Lock()
	st := map[string]SrcState{}
	for k, v := range p.st {
		st[k] = v
	}
	p.mu.Unlock()
	return map[string]any{"type": "pskr", "on": getConfig().Pskr.On, "call": myCall(), "reps": p.List(), "st": st}
}

// Apply: włącza/wyłącza pobieranie (po zmianie ustawienia albo znaku).
func (p *pskrSvc) Apply() {
	p.mu.Lock()
	if p.stop != nil {
		close(p.stop)
		p.stop = nil
	}
	c := getConfig()
	call := myCall()
	if !c.Pskr.On {
		p.st = map[string]SrcState{}
		p.dirty = true
		p.mu.Unlock()
		return
	}
	stop := make(chan struct{})
	p.stop, p.me = stop, call
	p.st = map[string]SrcState{"pskr": {St: "connecting"}, "rbn": {St: "connecting"}}
	p.dirty = true
	p.mu.Unlock()
	if call == "" {
		for _, s := range []string{"pskr", "rbn"} {
			p.setSt(s, func(x *SrcState) { x.St, x.Err = "error", "brak znaku (Ustawienia → Stacja)" })
		}
		return
	}
	go p.pollPSKR(stop, call)
	go p.rbn(stop, call)
}

func (p *pskrSvc) call() string { p.mu.Lock(); defer p.mu.Unlock(); return p.me }

// loop: rozsyła zmiany najwyżej co 2 s (RBN potrafi dać kilkadziesiąt spotów naraz).
func (p *pskrSvc) loop() {
	for range time.Tick(2 * time.Second) {
		p.mu.Lock()
		d := p.dirty
		p.dirty = false
		p.mu.Unlock()
		if d && p.bcast != nil {
			p.bcast(p.msg())
		}
	}
}

func setupPskr() {
	pskr.bcast = func(v any) { clients.Broadcast(jsonMsg(v)) }
	go pskr.loop()
	pskr.Apply()
}

// ---------- PSK Reporter ----------

func pskrURL(call string) string {
	return "https://retrieve.pskreporter.info/query?senderCallsign=" + url.QueryEscape(call) +
		"&flowStartSeconds=-3600&rronly=1&noactive=1&appcontact=strxdr"
}

func (p *pskrSvc) pollPSKR(stop chan struct{}, call string) {
	every := 5 * time.Minute
	wait := every
	for {
		n, err := func() (int, error) {
			req, _ := http.NewRequest("GET", pskrURL(call), nil)
			req.Header.Set("User-Agent", "sTRXdr/"+Version)
			resp, err := httpCl.Do(req)
			if err != nil {
				return 0, err
			}
			defer resp.Body.Close()
			if resp.StatusCode != 200 {
				return 0, fmt.Errorf("HTTP %d", resp.StatusCode)
			}
			b, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
			if err != nil {
				return 0, err
			}
			reps, err := parsePSKR(b, call, myGrid())
			if err != nil {
				return 0, err
			}
			if isStopped(stop) {
				return 0, nil
			}
			for _, r := range reps {
				p.add(r)
			}
			return len(reps), nil
		}()
		if isStopped(stop) {
			return
		}
		if err != nil {
			p.setSt("pskr", func(s *SrcState) { s.St, s.Err = "error", err.Error() })
			wait = 10 * time.Minute
		} else {
			p.setSt("pskr", func(s *SrcState) { s.St, s.Err, s.N, s.At = "ok", "", n, time.Now().UnixMilli() })
			wait = every
		}
		select {
		case <-stop:
			return
		case <-time.After(wait):
		}
	}
}

type pskrXML struct {
	Reports []struct {
		RxCall string `xml:"receiverCallsign,attr"`
		RxLoc  string `xml:"receiverLocator,attr"`
		TxCall string `xml:"senderCallsign,attr"`
		Freq   string `xml:"frequency,attr"`
		T      int64  `xml:"flowStartSeconds,attr"`
		Mode   string `xml:"mode,attr"`
		SNR    string `xml:"sNR,attr"`
		Cty    string `xml:"receiverDXCC,attr"`
	} `xml:"receptionReport"`
}

// parsePSKR: odpowiedź XML retrieve.pskreporter.info → raporty (tylko dla mojego znaku).
func parsePSKR(b []byte, me, myGrid string) ([]HeardRep, error) {
	var x pskrXML
	if err := xml.Unmarshal(b, &x); err != nil {
		return nil, fmt.Errorf("PSK Reporter: %v", err)
	}
	out := []HeardRep{}
	for _, r := range x.Reports {
		if !sameCall(r.TxCall, me) {
			continue
		}
		hz, _ := strconv.ParseUint(strings.TrimSpace(r.Freq), 10, 32)
		snr, _ := strconv.Atoi(strings.TrimSpace(r.SNR))
		h := HeardRep{Rx: strings.ToUpper(strings.TrimSpace(r.RxCall)), Grid: strings.ToUpper(strings.TrimSpace(r.RxLoc)),
			Cty: r.Cty, Band: BandOf(float64(hz) / 1000), Mode: strings.ToUpper(r.Mode), SNR: snr, Freq: uint32(hz),
			T: r.T * 1000, Src: "pskr"}
		grids.learn(h.Rx, h.Grid, time.UnixMilli(h.T)) // przed fillRep: tam dochodzi środek kraju
		fillRep(&h, myGrid)
		out = append(out, h)
	}
	return out, nil
}

// sameCall: ten sam znak (bez /P, /M, prefiksu kraju – porównujemy część główną).
func sameCall(a, b string) bool {
	base := func(s string) string {
		s = strings.ToUpper(strings.TrimSpace(s))
		best := ""
		for _, p := range strings.Split(s, "/") {
			if len(p) > len(best) {
				best = p
			}
		}
		return best
	}
	return a != "" && base(a) == base(b)
}

// fillRep: kraj, lokator przybliżony (środek kraju z cty.dat, gdy brak) i odległość od mojego lokatora.
func fillRep(h *HeardRep, myGrid string) {
	if e, ok := LookupEntity(h.Rx); ok {
		if h.Cty == "" {
			h.Cty = e.Name
		}
		if len(h.Grid) < 4 {
			h.Grid = latLonToGrid(e.Lat, e.Lon)
		}
	}
	if la1, lo1, ok := gridToLatLon(myGrid); ok {
		if la2, lo2, ok := gridToLatLon(h.Grid); ok {
			h.Km = int(distKm(la1, lo1, la2, lo2) + 0.5)
		}
	}
}

// latLonToGrid: lokator 4-znakowy dla współrzędnych.
func latLonToGrid(lat, lon float64) string {
	lon, lat = lon+180, lat+90
	if lon < 0 || lon >= 360 || lat < 0 || lat >= 180 {
		return ""
	}
	return string([]byte{byte('A' + int(lon/20)), byte('A' + int(lat/10)), byte('0' + int(lon)%20/2), byte('0' + int(lat)%10)})
}

// ---------- Reverse Beacon Network (CW) ----------

const rbnAddr = "telnet.reversebeacon.net:7000"

var reRbnDB = regexp.MustCompile(`(-?\d+)\s*dB`)

// parseRBN: linia „DX de DK9IP-#: 14025.0 SQ9TN CW 12 dB 22 WPM CQ 1234Z” → raport, gdy to mój znak.
func parseRBN(line, me, myGrid string, now time.Time) (HeardRep, bool) {
	s, ok := ParseDXLine(line, now)
	if !ok || !sameCall(s.Call, me) {
		return HeardRep{}, false
	}
	h := HeardRep{Rx: strings.TrimSuffix(strings.TrimSuffix(strings.ToUpper(s.Spotter), "-#"), "-1"), Band: BandOf(float64(s.Freq) / 1000),
		Freq: s.Freq, T: s.Time, Src: "rbn", Mode: "CW"}
	if f := strings.Fields(s.Comment); len(f) > 0 && !strings.ContainsAny(f[0], "0123456789") {
		h.Mode = strings.ToUpper(f[0])
	}
	if m := reRbnDB.FindStringSubmatch(s.Comment); m != nil {
		h.SNR, _ = strconv.Atoi(m[1])
	}
	fillRep(&h, myGrid)
	return h, true
}

func (p *pskrSvc) rbn(stop chan struct{}, call string) {
	backoff := 10 * time.Second
	for !isStopped(stop) {
		p.setSt("rbn", func(s *SrcState) { s.St, s.Err = "connecting", "" })
		conn, err := net.DialTimeout("tcp", rbnAddr, 10*time.Second)
		if err != nil {
			p.setSt("rbn", func(s *SrcState) { s.St, s.Err = "error", err.Error() })
		} else {
			err = p.rbnSession(stop, conn, call)
			conn.Close()
			if err != nil && !isStopped(stop) {
				p.setSt("rbn", func(s *SrcState) { s.St, s.Err = "error", err.Error() })
				log.Printf("RBN: %v", err)
			}
		}
		select {
		case <-stop:
			return
		case <-time.After(backoff):
		}
		if backoff < 5*time.Minute {
			backoff *= 2
		}
	}
}

func (p *pskrSvc) rbnSession(stop chan struct{}, conn net.Conn, call string) error {
	done := make(chan struct{})
	defer close(done)
	go func() {
		select {
		case <-stop:
		case <-done:
		}
		conn.Close()
	}()
	time.Sleep(time.Second)
	if _, err := conn.Write([]byte(call + "\r\n")); err != nil { // RBN pyta o znak („Please enter your call”)
		return err
	}
	p.setSt("rbn", func(s *SrcState) { s.St, s.Err, s.At = "ok", "", time.Now().UnixMilli() })
	sc := bufio.NewScanner(conn)
	sc.Buffer(make([]byte, 4096), 4096)
	for {
		conn.SetReadDeadline(time.Now().Add(5 * time.Minute)) // RBN nadaje spoty całej sieci – cisza 5 min = zerwane
		if !sc.Scan() {
			if err := sc.Err(); err != nil {
				return err
			}
			return fmt.Errorf("RBN zamknął połączenie")
		}
		if h, ok := parseRBN(sc.Text(), call, myGrid(), time.Now()); ok {
			p.add(h)
			p.setSt("rbn", func(s *SrcState) { s.N++; s.At = time.Now().UnixMilli() })
		}
	}
}
