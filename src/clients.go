// SPDX-License-Identifier: GPL-3.0-only
//
// Połączeni klienci WebSocket: okno na komputerze (lokalne, może być hostem audio) i telefony/zdalne.
package main

import (
	"net"
	"net/http"
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

type Client struct {
	ID    string
	Local bool
	IP    string
	Name  string

	mu        sync.Mutex
	kind      string // pc | phone
	wantAudio bool
	codec     byte
	lite      bool
	maxFps    float64
	lastFrame time.Time
	host      bool

	text  chan []byte
	frame chan []byte
	aud   chan []byte
	ctl   chan []byte // ważne ramki binarne (sygnał FT8 do hosta) – nie gubione
	quit  chan struct{}
	slowW int     // licznik wolnych zapisów (adaptacja jakości przy słabym łączu)
	fpsAd float64 // adaptacyjny limit FPS widma
	once  sync.Once
}

var clientSeq atomic.Uint64

func newClient(r *http.Request) *Client {
	ip, _, _ := net.SplitHostPort(r.RemoteAddr)
	c := &Client{
		ID:     "c" + itoa(int(clientSeq.Add(1))) + "-" + randHex(3),
		Local:  isLocalReq(r),
		IP:     clientIP(r),
		kind:   "pc",
		codec:  CodecPCM16k,
		maxFps: 60,
		text:   make(chan []byte, 96),
		frame:  make(chan []byte, 4),
		aud:    make(chan []byte, 40),
		ctl:    make(chan []byte, 4),
		quit:   make(chan struct{}),
	}
	if !c.Local && getConfig().Remote.AudioU8 {
		c.codec = CodecULaw8k
	}
	if c.IP == "" {
		c.IP = ip
	}
	return c
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	return string(b)
}

func (c *Client) Close() { c.once.Do(func() { close(c.quit) }) }

func (c *Client) WantAudio() bool { c.mu.Lock(); defer c.mu.Unlock(); return c.wantAudio }
func (c *Client) Codec() byte     { c.mu.Lock(); defer c.mu.Unlock(); return c.codec }

func (c *Client) SendText(b []byte) {
	select {
	case c.text <- b:
	default: // klient nie nadąża
	}
}

// SendCtl: ramka binarna, której nie wolno zgubić (czeka do 2 s).
func (c *Client) SendCtl(b []byte) bool {
	select {
	case c.ctl <- b:
		return true
	case <-time.After(2 * time.Second):
		return false
	}
}

// SendBin: audio (gubimy najstarsze przy zatorze) albo widmo (gubimy nowe).
func (c *Client) SendBin(b []byte, isAudio bool) {
	if b == nil {
		return
	}
	if isAudio {
		select {
		case c.aud <- b:
		default:
			select {
			case <-c.aud:
			default:
			}
			select {
			case c.aud <- b:
			default:
			}
		}
		return
	}
	select {
	case c.frame <- b:
	default:
	}
}

type Clients struct {
	mu sync.Mutex
	m  map[*Client]struct{}
}

var clients = &Clients{m: map[*Client]struct{}{}}

func (cs *Clients) Add(c *Client)    { cs.mu.Lock(); cs.m[c] = struct{}{}; cs.mu.Unlock() }
func (cs *Clients) Remove(c *Client) { cs.mu.Lock(); delete(cs.m, c); cs.mu.Unlock() }

// HasLocalPC: czy jest otwarte okno programu na tym komputerze.
func (cs *Clients) HasLocalPC() bool {
	cs.mu.Lock()
	defer cs.mu.Unlock()
	for c := range cs.m {
		if c.Local && c.kind == "pc" {
			return true
		}
	}
	return false
}

func (cs *Clients) List() []*Client {
	cs.mu.Lock()
	defer cs.mu.Unlock()
	out := make([]*Client, 0, len(cs.m))
	for c := range cs.m {
		out = append(out, c)
	}
	return out
}

func (cs *Clients) Broadcast(b []byte) {
	for _, c := range cs.List() {
		c.SendText(b)
	}
}

// KickRemote: rozłącz zdalnych (np. po wyłączeniu dostępu zdalnego albo zmianie PIN-u).
func (cs *Clients) KickRemote() {
	for _, c := range cs.List() {
		if !c.Local {
			c.Close()
		}
	}
}

// Frame: rozsyłanie ramki widma – pełna dla okna PC, zmniejszona (lite) i z limitem FPS dla telefonów.
func (cs *Clients) Frame(f *Frame, sim bool) {
	var full, lite []byte
	now := time.Now()
	for _, c := range cs.List() {
		c.mu.Lock()
		l, mf, last := c.lite, c.maxFps, c.lastFrame
		if c.fpsAd > 0 && (mf == 0 || c.fpsAd < mf) {
			mf = c.fpsAd
		}
		if len(c.aud) > 3 { // audio ma pierwszeństwo: przy zatorze pomijamy widmo
			c.mu.Unlock()
			continue
		}
		if mf > 0 && now.Sub(last) < time.Duration(float64(time.Second)/mf)-5*time.Millisecond {
			c.mu.Unlock()
			continue
		}
		c.lastFrame = now
		c.mu.Unlock()
		if l {
			if lite == nil {
				lite = f.Wire(sim, true)
			}
			c.SendBin(lite, false)
		} else {
			if full == nil {
				full = f.Wire(sim, false)
			}
			c.SendBin(full, false)
		}
	}
}

type RemoteClient struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Kind  string `json:"kind"`
	Local bool   `json:"local"`
	IP    string `json:"ip"`
	Host  bool   `json:"host"`
	Audio bool   `json:"audio"`
}

type RemoteInfo struct {
	Enabled bool           `json:"enabled"`
	AllowTX bool           `json:"allowTx"`
	LAN     bool           `json:"lan"`
	LANAddr []string       `json:"lanAddr"`
	PinSet  bool           `json:"pinSet"`
	Clients []RemoteClient `json:"clients"`
	Remote  int            `json:"remoteN"`
}

func (cs *Clients) Info() RemoteInfo {
	cf := getConfig()
	ri := RemoteInfo{Enabled: cf.Remote.Enabled, AllowTX: cf.Remote.AllowTX, LAN: cf.Remote.LAN, PinSet: cf.Remote.PinHash != ""}
	if cf.Remote.LAN {
		ri.LANAddr = lanAddrs(cf.Remote.LANPort)
	}
	for _, c := range cs.List() {
		c.mu.Lock()
		rc := RemoteClient{ID: c.ID, Name: c.Name, Kind: c.kind, Local: c.Local, IP: c.IP, Host: c.host, Audio: c.wantAudio}
		c.mu.Unlock()
		ri.Clients = append(ri.Clients, rc)
		if !c.Local {
			ri.Remote++
		}
	}
	sort.Slice(ri.Clients, func(i, j int) bool { return ri.Clients[i].ID < ri.Clients[j].ID })
	return ri
}

var (
	lanCache   asyncCache[int, []string]
	lanListing = func(port int) []string { // wolne wywołanie systemowe – tylko przez lanCache (poza blokadami)
		var out []string
		ifs, _ := net.InterfaceAddrs()
		for _, a := range ifs {
			if ipn, ok := a.(*net.IPNet); ok && !ipn.IP.IsLoopback() && ipn.IP.To4() != nil {
				out = append(out, "http://"+ipn.IP.String()+":"+itoa(port)+"/m/")
			}
		}
		return out
	}
)

func lanAddrs(port int) []string { return lanCache.get(port, 10*time.Second, time.Second, lanListing) }

var keyerCache asyncCache[string, [4]bool] // klucz = katalog danych

func keyerHasCached() [4]bool {
	return keyerCache.get(dataDir(), 2*time.Second, 200*time.Millisecond, keyerHasIn)
}

// keyerInvalidate: następny odczyt przeliczy listę keyerów (w tle; do tego czasu stara wartość).
func keyerInvalidate() { keyerCache.mu.Lock(); keyerCache.t = time.Time{}; keyerCache.mu.Unlock() }
