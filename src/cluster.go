// SPDX-License-Identifier: GPL-3.0-only
//
// DX Cluster: telnet (DXSpider / CC Cluster / AR-Cluster, linie "DX de ...") oraz źródła HTTPS
// jak w naszym Super Cluster (super-cluster/src/core.js): DXSummit (JSON), HamQTH (CSV), Spothole (JSON).
// Źródła można włączać pojedynczo; włączone są łączone (ten sam znak ±1 kHz = jeden spot, lista źródeł).
// Tylko odbiór spotów, nic nie publikujemy.
package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"sort"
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

// ---------- magazyn spotów ----------

func (c *Cluster) Add(s *Spot) {
	khz := float64(s.Freq) / 1000
	if s.Mode == "" {
		s.Mode = ModeOf(khz, s.Comment, "")
	}
	s.Band = BandOf(khz)
	key := fmt.Sprintf("%s|%d", s.Call, (s.Freq+500)/1000)
	if s.Src != foniaSrc {
		watchSpot(*s) // 3.3.0: lista znaków (watch.go)
	}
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

// Near: znaki ze spotów w odległości do ±tol Hz (bez własnych podpisów asystenta fonii).
func (c *Cluster) Near(hz, tol uint32) []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	var out []string
	for _, s := range c.spots {
		if s.Src != foniaSrc && s.Freq+tol >= hz && s.Freq <= hz+tol {
			out = append(out, s.Call)
		}
	}
	sort.Strings(out)
	return out
}

// Del: usuwa podpis asystenta fonii (✕ przy znaku).
func (c *Cluster) Del(call string, src string) {
	c.mu.Lock()
	for k, s := range c.spots {
		if s.Src == src && s.Call == call {
			delete(c.spots, k)
			c.ver++
		}
	}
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
	en := map[string]bool{"telnet": cf.Cluster.Telnet, "dxsummit": cf.Cluster.DXSummit, "hamqth": cf.Cluster.HamQTH, "spothole": cf.Cluster.Spothole,
		foniaSrc: true} // podpisy z asystenta fonii zostają (fonia.go)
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
