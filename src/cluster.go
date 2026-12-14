// SPDX-License-Identifier: GPL-3.0-only
//
// DX Cluster: telnet (DXSpider / CC Cluster / AR-Cluster, linie "DX de ...") oraz źródła HTTPS
// jak w naszym Super Cluster (super-cluster/src/core.js): DXSummit (JSON), HamQTH (CSV), Spothole (JSON).
// Źródła można włączać pojedynczo; włączone są łączone (ten sam znak ±1 kHz = jeden spot, lista źródeł).
// Tylko odbiór spotów, nic nie publikujemy.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Spot struct {
	Freq    uint32   `json:"f"` // Hz
	Call    string   `json:"c"`
	Spotter string   `json:"s"`
	Comment string   `json:"m"`
	Time    int64    `json:"t"` // unix ms (UTC)
	Src     string   `json:"src"`
	Srcs    []string `json:"srcs,omitempty"`
	Mode    string   `json:"md"` // CW | PHONE | DIGI | ""
	Band    string   `json:"b"`
	Country string   `json:"co,omitempty"`
}

type SrcState struct {
	St  string `json:"st"` // off | connecting | ok | error
	Err string `json:"err,omitempty"`
	N   int    `json:"n"`
	At  int64  `json:"at"` // ostatnie udane pobranie (ms)
}

type ClusterState struct {
	Node    string              `json:"node"`
	Telnet  string              `json:"telnet"`
	Srcs    map[string]SrcState `json:"srcs"`
	Summit  string              `json:"summit"` // zgodność z v0.2
	TelnetN int                 `json:"telnetN"`
}

type Cluster struct {
	mu    sync.Mutex
	spots map[string]*Spot
	st    ClusterState
	stop  chan struct{}
	ver   uint64
}

var cluster = &Cluster{spots: map[string]*Spot{}}

// ---------- klasyfikacja emisji (port modeOf z super-cluster/core.js) ----------

var scBands = []struct {
	name    string
	lo, hi  float64
	cwTop   float64
	digiTop float64
}{
	{"160m", 1800, 2000, 1838, 0}, {"80m", 3500, 4000, 3570, 3600}, {"60m", 5250, 5450, 5354, 0}, {"40m", 7000, 7300, 7040, 7060},
	{"30m", 10100, 10150, 10130, 10150}, {"20m", 14000, 14350, 14070, 14099}, {"17m", 18068, 18168, 18095, 18109},
	{"15m", 21000, 21450, 21070, 21149}, {"12m", 24890, 24990, 24915, 24929}, {"10m", 28000, 29700, 28070, 28190},
	{"6m", 50000, 54000, 50100, 0}, {"4m", 70000, 70500, 70100, 0}, {"2m", 144000, 148000, 144150, 0},
}
var scDigi = [][2]float64{{1840, 1843}, {3573, 3576}, {3575, 3578}, {5357, 5358}, {7047, 7049}, {7074, 7077}, {10136, 10139}, {10140, 10142},
	{14074, 14077}, {14080, 14082}, {18100, 18103}, {18104, 18106}, {21074, 21077}, {21140, 21142}, {24915, 24918}, {24919, 24921},
	{28074, 28077}, {28180, 28182}, {50313, 50316}, {50318, 50321}, {144174, 144177}, {14084, 14085}}

var (
	reSrcCW    = regexp.MustCompile(`^(CW)$`)
	reSrcPhone = regexp.MustCompile(`^(SSB|USB|LSB|AM|FM|PHONE|DV|DMR|DSTAR|C4FM)$`)
	reSrcDigi  = regexp.MustCompile(`^(FT8|FT4|FT2|JS8|RTTY|PSK\d*|MSK144|JT65|JT9|Q65|FST4W?|WSPR|OLIVIA|SSTV|DIGI|DATA|VARA|PACKET|MFSK)$`)
	reCmDigi   = regexp.MustCompile(`[^A-Z0-9](FT8|FT4|FT2|JS8|RTTY|PSK\d*|MSK144|JT65|JT9|Q65|FST4W?|WSPR|OLIVIA|SSTV|DIGI|VARA|PACKET|FSK441|MFSK|FT-8)[^A-Z]`)
	reCmCW     = regexp.MustCompile(`[^A-Z0-9](CW|QRS)[^A-Z]|\d+\s*WPM`)
	reCmPhone  = regexp.MustCompile(`[^A-Z0-9](SSB|USB|LSB|AM|FM|PH|PHONE)[^A-Z]`)
)

func BandOf(khz float64) string {
	for _, b := range scBands {
		if khz >= b.lo && khz <= b.hi {
			return b.name
		}
	}
	return ""
}

func ModeOf(khz float64, comment, srcMode string) string {
	sm := strings.ToUpper(strings.TrimSpace(srcMode))
	if sm != "" {
		switch {
		case reSrcCW.MatchString(sm):
			return "CW"
		case reSrcPhone.MatchString(sm):
			return "PHONE"
		case reSrcDigi.MatchString(sm):
			return "DIGI"
		}
	}
	c := " " + strings.ToUpper(comment) + " "
	switch {
	case reCmDigi.MatchString(c):
		return "DIGI"
	case reCmCW.MatchString(c):
		return "CW"
	case reCmPhone.MatchString(c):
		return "PHONE"
	}
	for _, b := range scBands {
		if khz >= b.lo && khz <= b.hi {
			for _, r := range scDigi {
				if khz >= r[0] && khz < r[1] {
					return "DIGI"
				}
			}
			if khz < b.cwTop {
				return "CW"
			}
			if b.digiTop > 0 && khz < b.digiTop {
				return "DIGI"
			}
			return "PHONE"
		}
	}
	return ""
}

var reCall = regexp.MustCompile(`^[A-Z0-9/]{2,20}$`)
var reCallSuffix = regexp.MustCompile(`-(@|#|\d{1,2})$`)

func okCall(s string) string {
	s = strings.ToUpper(strings.TrimSpace(s))
	if len(s) > 24 {
		s = s[:24]
	}
	s = reCallSuffix.ReplaceAllString(s, "")
	if reCall.MatchString(s) && strings.ContainsAny(s, "0123456789") {
		return s
	}
	return ""
}

func cleanStr(s string, max int) string {
	b := []rune(s)
	for i, r := range b {
		if r < 32 || r == 127 {
			b[i] = ' '
		}
	}
	if len(b) > max {
		b = b[:max]
	}
	return strings.TrimSpace(string(b))
}

// ---------- parsery ----------

// "DX de SP9ABC:     3755.0  SQ9XYZ       CQ contest      2152Z"  (opcjonalnie lokator na końcu)
var dxLine = regexp.MustCompile(`^DX de ([A-Za-z0-9/#\-]+)[:\s]+(\d{3,8}(?:\.\d+)?)\s+([A-Za-z0-9/]+)\s+(.*?)\s*(\d{4})Z`)

func ParseDXLine(line string, now time.Time) (*Spot, bool) {
	m := dxLine.FindStringSubmatch(strings.TrimSpace(line))
	if m == nil {
		return nil, false
	}
	khz, err := strconv.ParseFloat(m[2], 64)
	if err != nil || khz < 100 || khz > 75000 {
		return nil, false
	}
	hh, _ := strconv.Atoi(m[5][:2])
	mm, _ := strconv.Atoi(m[5][2:])
	u := now.UTC()
	t := time.Date(u.Year(), u.Month(), u.Day(), hh, mm, 0, 0, time.UTC)
	if t.After(u.Add(5 * time.Minute)) { // spot z poprzedniej doby
		t = t.Add(-24 * time.Hour)
	}
	return &Spot{Freq: uint32(khz*1000 + 0.5), Call: strings.ToUpper(m[3]), Spotter: strings.TrimRight(m[1], "-#:"),
		Comment: strings.TrimSpace(m[4]), Time: t.UnixMilli(), Src: "telnet"}, true
}

func ParseDXSummit(b []byte) ([]*Spot, error) {
	var arr []struct {
		Info      string  `json:"info"`
		DeCall    string  `json:"de_call"`
		Frequency float64 `json:"frequency"`
		Time      string  `json:"time"`
		DxCall    string  `json:"dx_call"`
		DxCountry string  `json:"dx_country"`
	}
	if err := json.Unmarshal(b, &arr); err != nil {
		return nil, fmt.Errorf("DXSummit: zły format: %w", err)
	}
	var out []*Spot
	for i, a := range arr {
		if i >= 2000 {
			break
		}
		dx, de := okCall(a.DxCall), okCall(a.DeCall)
		t, err := time.Parse("2006-01-02T15:04:05", a.Time)
		if dx == "" || de == "" || err != nil || a.Frequency <= 0 {
			continue
		}
		out = append(out, &Spot{Freq: uint32(a.Frequency*1000 + 0.5), Call: dx, Spotter: de, Comment: cleanStr(a.Info, 120),
			Time: t.UTC().UnixMilli(), Src: "dxsummit", Country: cleanStr(a.DxCountry, 40)})
	}
	return out, nil
}

var reHQTime = regexp.MustCompile(`^(\d{2})(\d{2}) (\d{4}-\d{2}-\d{2})$`)

func ParseHamQTH(text string) []*Spot {
	var out []*Spot
	for i, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		if i >= 2000 {
			break
		}
		p := strings.Split(line, "^")
		if len(p) < 10 {
			continue
		}
		de, dx := okCall(p[0]), okCall(p[2])
		f, err := strconv.ParseFloat(p[1], 64)
		m := reHQTime.FindStringSubmatch(p[4])
		if de == "" || dx == "" || err != nil || f <= 0 || m == nil {
			continue
		}
		t, err := time.Parse("2006-01-02T15:04Z", m[3]+"T"+m[1]+":"+m[2]+"Z")
		if err != nil {
			continue
		}
		out = append(out, &Spot{Freq: uint32(f*1000 + 0.5), Call: dx, Spotter: de, Comment: cleanStr(p[3], 120), Time: t.UnixMilli(),
			Src: "hamqth", Country: cleanStr(p[9], 40)})
	}
	return out
}

func ParseSpothole(b []byte) ([]*Spot, error) {
	var arr []struct {
		DxCall    string  `json:"dx_call"`
		DeCall    string  `json:"de_call"`
		Freq      float64 `json:"freq"` // Hz
		Time      float64 `json:"time"` // unix s
		Mode      string  `json:"mode"`
		Comment   string  `json:"comment"`
		Source    string  `json:"source"`
		DxCountry string  `json:"dx_country"`
		Sig       string  `json:"sig"`
		SigRefs   []struct {
			ID string `json:"id"`
		} `json:"sig_refs"`
	}
	if err := json.Unmarshal(b, &arr); err != nil {
		return nil, fmt.Errorf("Spothole: zły format: %w", err)
	}
	var out []*Spot
	for i, a := range arr {
		if i >= 2000 {
			break
		}
		dx, de := okCall(a.DxCall), okCall(a.DeCall)
		if dx == "" || de == "" || a.Freq <= 0 || a.Time <= 0 {
			continue
		}
		cm := a.Comment
		if a.Sig != "" && len(a.SigRefs) > 0 {
			cm = a.Sig + " " + a.SigRefs[0].ID + " " + cm
		}
		if a.Mode != "" {
			cm = strings.TrimSpace(a.Mode + " " + cm)
		}
		s := &Spot{Freq: uint32(a.Freq + 0.5), Call: dx, Spotter: de, Comment: cleanStr(cm, 120), Time: int64(a.Time * 1000),
			Src: "spothole", Country: cleanStr(a.DxCountry, 40)}
		s.Mode = ModeOf(float64(s.Freq)/1000, s.Comment, a.Mode)
		out = append(out, s)
	}
	return out, nil
}

// ---------- magazyn spotów ----------

func (c *Cluster) Add(s *Spot) {
	khz := float64(s.Freq) / 1000
	if s.Mode == "" {
		s.Mode = ModeOf(khz, s.Comment, "")
	}
	s.Band = BandOf(khz)
	key := fmt.Sprintf("%s|%d", s.Call, (s.Freq+500)/1000)
	c.mu.Lock()
	old, ok := c.spots[key]
	switch {
	case !ok:
		s.Srcs = []string{s.Src}
		c.spots[key] = s
		c.ver++
	default:
		srcs := old.Srcs
		has := false
		for _, x := range srcs {
			if x == s.Src {
				has = true
			}
		}
		if !has {
			srcs = append(srcs, s.Src)
			c.ver++
		}
		if old.Time < s.Time {
			if s.Country == "" {
				s.Country = old.Country
			}
			s.Srcs = srcs
			c.spots[key] = s
			c.ver++
		} else {
			old.Srcs = srcs
		}
	}
	c.mu.Unlock()
}

// List: spoty młodsze niż maxAge, posortowane po częstotliwości.
func (c *Cluster) List(maxAgeMin int) []Spot {
	lim := time.Now().Add(-time.Duration(maxAgeMin) * time.Minute).UnixMilli()
	c.mu.Lock()
	defer c.mu.Unlock()
	var out []Spot
	for k, s := range c.spots {
		if s.Time < lim {
			delete(c.spots, k)
			c.ver++
			continue
		}
		out = append(out, *s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Freq < out[j].Freq })
	return out
}

func (c *Cluster) Ver() uint64 { c.mu.Lock(); defer c.mu.Unlock(); return c.ver }

func (c *Cluster) State() ClusterState {
	c.mu.Lock()
	defer c.mu.Unlock()
	s := c.st
	s.Srcs = map[string]SrcState{}
	for k, v := range c.st.Srcs {
		s.Srcs[k] = v
	}
	if t, ok := s.Srcs["telnet"]; ok {
		s.Telnet, s.TelnetN = t.St, t.N
	}
	if t, ok := s.Srcs["dxsummit"]; ok {
		s.Summit = t.St
	}
	return s
}

func (c *Cluster) setSrc(name string, f func(s *SrcState)) {
	c.mu.Lock()
	if c.st.Srcs == nil {
		c.st.Srcs = map[string]SrcState{}
	}
	v := c.st.Srcs[name]
	f(&v)
	c.st.Srcs[name] = v
	c.mu.Unlock()
}

func (c *Cluster) ClearSrc(src string) {
	c.mu.Lock()
	for k, s := range c.spots {
		if s.Src == src {
			delete(c.spots, k)
		}
	}
	c.ver++
	c.mu.Unlock()
}

func (c *Cluster) Restart(cf Config) {
	c.mu.Lock()
	if c.stop != nil {
		close(c.stop)
	}
	c.stop = make(chan struct{})
	stop := c.stop
	c.st = ClusterState{Node: cf.Cluster.Node, Srcs: map[string]SrcState{}}
	for _, n := range []string{"telnet", "dxsummit", "hamqth", "spothole"} {
		c.st.Srcs[n] = SrcState{St: "off"}
	}
	// spoty z wyłączonych źródeł znikają
	en := map[string]bool{"telnet": cf.Cluster.Telnet, "dxsummit": cf.Cluster.DXSummit, "hamqth": cf.Cluster.HamQTH, "spothole": cf.Cluster.Spothole}
	for k, s := range c.spots {
		if !en[s.Src] {
			delete(c.spots, k)
		}
	}
	c.ver++
	c.mu.Unlock()
	if cf.Net.Offline {
		return
	}
	if cf.Cluster.Telnet && cf.Cluster.Node != "" {
		go c.telnet(stop, cf.Cluster.Node, cf.Cluster.Call)
	}
	if cf.Cluster.DXSummit {
		go c.poll(stop, "dxsummit", "https://www.dxsummit.fi/api/v1/spots?limit=500", 30*time.Second, 0, func(b []byte) ([]*Spot, error) { return ParseDXSummit(b) })
	}
	if cf.Cluster.HamQTH {
		go c.poll(stop, "hamqth", "https://www.hamqth.com/dxc_csv.php?limit=500", 45*time.Second, 7*time.Second, func(b []byte) ([]*Spot, error) { return ParseHamQTH(string(b)), nil })
	}
	if cf.Cluster.Spothole {
		go c.poll(stop, "spothole", "https://spothole.app/api/v3/spots?limit=500&max_age=1800", 60*time.Second, 14*time.Second, ParseSpothole)
	}
}

var httpCl = &http.Client{Timeout: 15 * time.Second}

func (c *Cluster) poll(stop chan struct{}, name, url string, every, delay time.Duration, parse func([]byte) ([]*Spot, error)) {
	select {
	case <-stop:
		return
	case <-time.After(delay):
	}
	backoff := every
	for {
		c.setSrc(name, func(s *SrcState) {
			if s.St == "off" {
				s.St = "connecting"
			}
		})
		n, err := func() (int, error) {
			req, _ := http.NewRequest("GET", url, nil)
			req.Header.Set("User-Agent", "sTRXdr/"+Version)
			resp, err := httpCl.Do(req)
			if err != nil {
				return 0, err
			}
			defer resp.Body.Close()
			if resp.StatusCode != 200 {
				return 0, fmt.Errorf("HTTP %d", resp.StatusCode)
			}
			b, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
			if err != nil {
				return 0, err
			}
			sp, err := parse(b)
			if err != nil {
				return 0, err
			}
			for _, s := range sp {
				c.Add(s)
			}
			return len(sp), nil
		}()
		if err != nil {
			c.setSrc(name, func(s *SrcState) { s.St, s.Err = "error", err.Error() })
			if backoff < 10*time.Minute {
				backoff *= 2
			}
		} else {
			c.setSrc(name, func(s *SrcState) { s.St, s.Err, s.N, s.At = "ok", "", n, time.Now().UnixMilli() })
			backoff = every
		}
		select {
		case <-stop:
			return
		case <-time.After(backoff):
		}
	}
}

func (c *Cluster) telnet(stop chan struct{}, addr, call string) {
	if !strings.Contains(addr, ":") {
		addr += ":23"
	}
	backoff := 5 * time.Second
	for !isStopped(stop) {
		c.setSrc("telnet", func(s *SrcState) { s.St, s.Err = "connecting", "" })
		conn, err := net.DialTimeout("tcp", addr, 10*time.Second)
		if err != nil {
			c.setSrc("telnet", func(s *SrcState) { s.St, s.Err = "error", err.Error() })
			log.Printf("cluster %s: %v", addr, err)
		} else {
			log.Printf("cluster: połączono z %s", addr)
			c.telnetSession(stop, conn, call)
			conn.Close()
		}
		select {
		case <-stop:
			return
		case <-time.After(backoff):
		}
		if backoff < 2*time.Minute {
			backoff *= 2
		}
	}
}

func (c *Cluster) telnetSession(stop chan struct{}, conn net.Conn, call string) {
	done := make(chan struct{})
	defer close(done)
	go func() {
		select {
		case <-stop:
		case <-done:
		}
		conn.Close()
	}()
	r := bufio.NewReader(conn)
	loggedIn := false
	start := time.Now()
	got := 0
	var line []byte
	login := func() {
		if !loggedIn && call != "" {
			conn.Write([]byte(call + "\r\n"))
			loggedIn = true
			log.Printf("cluster: login %s", call)
		}
	}
	for {
		conn.SetReadDeadline(time.Now().Add(3 * time.Second))
		b, err := r.ReadByte()
		if err != nil {
			if ne, ok := err.(net.Error); ok && ne.Timeout() {
				if !loggedIn && time.Since(start) > 4*time.Second {
					login() // brak zachęty — wyślij znak i tak
				}
				if time.Since(start) > 10*time.Minute && got == 0 {
					c.setSrc("telnet", func(s *SrcState) { s.St, s.Err = "error", "brak spotów od 10 min" })
					return
				}
				continue
			}
			if !isStopped(stop) {
				c.setSrc("telnet", func(s *SrcState) { s.St, s.Err = "error", err.Error() })
			}
			return
		}
		if b == 255 { // telnet IAC: pomiń komendę (3 bajty) — nic nie negocjujemy
			r.ReadByte()
			r.ReadByte()
			continue
		}
		if b == '\n' || b == '\r' {
			if len(line) > 0 {
				if s, ok := ParseDXLine(string(line), time.Now()); ok {
					c.Add(s)
					got++
					c.setSrc("telnet", func(st *SrcState) { st.St, st.Err, st.At = "ok", "", time.Now().UnixMilli(); st.N++ })
				}
			}
			line = line[:0]
			continue
		}
		if len(line) < 300 {
			line = append(line, b)
		}
		low := strings.ToLower(string(line))
		if !loggedIn && (strings.HasSuffix(low, "login: ") || strings.HasSuffix(low, "login:") || strings.Contains(low, "call:") ||
			strings.Contains(low, "callsign") || strings.HasSuffix(low, "call: ")) {
			login()
			c.setSrc("telnet", func(s *SrcState) { s.St = "ok" })
		}
	}
}
