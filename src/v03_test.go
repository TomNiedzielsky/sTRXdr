// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"bytes"
	"encoding/json"
	"math"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

// ---------- PTT watchdog ----------

type fakeKey struct {
	mu  sync.Mutex
	log []bool
	on  bool
}

func (f *fakeKey) key(on bool) error {
	f.mu.Lock()
	f.on = on
	f.log = append(f.log, on)
	f.mu.Unlock()
	return nil
}
func (f *fakeKey) isOn() bool { f.mu.Lock(); defer f.mu.Unlock(); return f.on }

func newTestPTT(enabled bool, maxSec int, remote bool) (*PTT, *fakeKey, *time.Time) {
	now := time.Unix(1000, 0)
	k := &fakeKey{}
	p := NewPTT()
	p.Configure(func(h *PTTHooks) {
		h.Now = func() time.Time { return now }
		h.Key = k.key
		h.Settings = func() (bool, int, bool) { return enabled, maxSec, remote }
	})
	return p, k, &now
}

func TestPTTDisabledByDefault(t *testing.T) {
	p, k, _ := newTestPTT(false, 180, false)
	if err := p.Press("a", "local"); err != errTXDisabled {
		t.Fatalf("oczekiwano errTXDisabled, jest %v", err)
	}
	if k.isOn() {
		t.Fatal("nadaje mimo wyłączenia")
	}
	var c Config = defaultConfig()
	if c.TX.Enabled || c.Remote.Enabled || c.Remote.AllowTX {
		t.Fatal("domyślna konfiguracja pozwala nadawać")
	}
}

func TestPTTRemoteNeedsPermission(t *testing.T) {
	p, _, _ := newTestPTT(true, 180, false)
	if err := p.Press("phone", "remote"); err != errTXRemote {
		t.Fatalf("zdalne PTT bez zgody: %v", err)
	}
}

func TestPTTBeatTimeout(t *testing.T) {
	p, k, now := newTestPTT(true, 180, true)
	if err := p.Press("a", "local"); err != nil || !k.isOn() {
		t.Fatalf("press: %v", err)
	}
	for i := 0; i < 10; i++ { // beaty co 150 ms trzymają nadawanie
		*now = now.Add(150 * time.Millisecond)
		p.Beat("a")
		p.Tick()
	}
	if !k.isOn() {
		t.Fatal("wyłączył mimo beatów")
	}
	*now = now.Add(650 * time.Millisecond)
	p.Tick()
	if !k.isOn() {
		t.Fatal("za wcześnie (650 ms)")
	}
	*now = now.Add(100 * time.Millisecond)
	p.Tick()
	if k.isOn() || p.State().On {
		t.Fatal("watchdog nie wyłączył po 750 ms bez beatu")
	}
	if !strings.Contains(p.State().Reason, "watchdog") {
		t.Fatalf("powód: %q", p.State().Reason)
	}
}

func TestPTTMaxTime(t *testing.T) {
	p, k, now := newTestPTT(true, 10, true)
	p.Press("a", "local")
	for i := 0; i < 70; i++ {
		*now = now.Add(150 * time.Millisecond)
		p.Beat("a")
		p.Tick()
	}
	if k.isOn() {
		t.Fatal("limit 10 s nie zadziałał")
	}
	if !strings.Contains(p.State().Reason, "limit") {
		t.Fatalf("powód %q", p.State().Reason)
	}
}

func TestPTTSingleOwnerAndGone(t *testing.T) {
	p, k, _ := newTestPTT(true, 180, true)
	p.Press("a", "local")
	if err := p.Press("b", "remote"); err != errTXBusyPTT {
		t.Fatalf("druga sesja: %v", err)
	}
	p.Release("b", "x") // obcy nie może puścić
	if !k.isOn() {
		t.Fatal("obcy puścił PTT")
	}
	p.Beat("b") // obcy beat nie przedłuża
	p.Gone("a")
	if k.isOn() {
		t.Fatal("rozłączenie nie wyłączyło TX")
	}
	p.ForceOff("test")
	if k.log[len(k.log)-1] != false {
		t.Fatal("ForceOff nie wysłał TX0")
	}
}

// ---------- auth ----------

func TestIsLocalReq(t *testing.T) {
	mk := func(remote, host string, hdr map[string]string) *http.Request {
		r := httptest.NewRequest("GET", "http://"+host+"/", nil)
		r.RemoteAddr = remote
		r.Host = host
		for k, v := range hdr {
			r.Header.Set(k, v)
		}
		return r
	}
	cases := []struct {
		r    *http.Request
		want bool
	}{
		{mk("127.0.0.1:5000", "127.0.0.1:8712", nil), true},
		{mk("127.0.0.1:5000", "localhost:8712", nil), true},
		{mk("127.0.0.1:5000", "pc.tail1234.ts.net", nil), false},                                           // tailscale serve (Host)
		{mk("127.0.0.1:5000", "127.0.0.1:8712", map[string]string{"X-Forwarded-For": "100.1.2.3"}), false}, // proxy
		{mk("127.0.0.1:5000", "127.0.0.1:8712", map[string]string{"Tailscale-User-Login": "a@b"}), false},
		{mk("192.168.1.20:5000", "192.168.1.10:8713", nil), false}, // LAN
	}
	for i, c := range cases {
		if got := isLocalReq(c.r); got != c.want {
			t.Errorf("przypadek %d: %v, oczekiwano %v", i, got, c.want)
		}
	}
}

func TestLimiter(t *testing.T) {
	l := &limiter{fails: map[string][]time.Time{}}
	for i := 0; i < 5; i++ {
		if l.blocked("1.2.3.4") {
			t.Fatal("zablokowany za wcześnie")
		}
		l.fail("1.2.3.4")
	}
	if !l.blocked("1.2.3.4") {
		t.Fatal("brak blokady po 5 błędach")
	}
	if l.blocked("5.6.7.8") {
		t.Fatal("blokada innego IP")
	}
}

// ---------- kodek audio ----------

func TestULawRoundTrip(t *testing.T) {
	for _, v := range []int16{0, 100, -100, 1000, -1000, 12000, -12000, 32000, -32000} {
		d := uLawToLinear(linearToULaw(v))
		e := math.Abs(float64(d - v))
		if e > math.Abs(float64(v))*0.07+16 {
			t.Errorf("μ-law %d -> %d", v, d)
		}
	}
}

func TestDecim2(t *testing.T) {
	var d Decim2
	tone := func(f float64, n, off int) []int16 {
		o := make([]int16, n)
		for i := range o {
			o[i] = int16(10000 * math.Sin(2*math.Pi*f*float64(i+off)/16000))
		}
		return o
	}
	rms := func(x []int16) float64 {
		s := 0.0
		for _, v := range x[20:] {
			s += float64(v) * float64(v)
		}
		return math.Sqrt(s / float64(len(x)-20))
	}
	var out []int16
	for b := 0; b < 10; b++ {
		out = append(out, d.Process(tone(1000, 320, b*320))...)
	}
	if len(out) < 1580 || len(out) > 1600 {
		t.Fatalf("długość %d", len(out))
	}
	if r := rms(out); r < 6000 || r > 8000 { // 1 kHz przechodzi (~7071)
		t.Fatalf("1 kHz rms %.0f", r)
	}
	var d2 Decim2
	var out2 []int16
	for b := 0; b < 10; b++ {
		out2 = append(out2, d2.Process(tone(6000, 320, b*320))...)
	}
	if r := rms(out2); r > 700 { // 6 kHz (alias) mocno stłumione
		t.Fatalf("6 kHz rms %.0f", r)
	}
}

// ---------- klaster ----------

func TestClusterParsersAndMerge(t *testing.T) {
	ds, err := ParseDXSummit([]byte(`[{"info":"CQ CW","de_call":"SP9KR","frequency":7012.5,"time":"2026-11-21T20:10:00","dx_call":"JA1ABC","dx_country":"Japan"}]`))
	if err != nil || len(ds) != 1 || ds[0].Freq != 7012500 {
		t.Fatalf("dxsummit %v %+v", err, ds)
	}
	hq := ParseHamQTH("SP9KR^7012.6^JA1ABC^599^2010 2026-11-21^^^AS^^Japan^^\n")
	if len(hq) != 1 || hq[0].Call != "JA1ABC" {
		t.Fatalf("hamqth %+v", hq)
	}
	sh, err := ParseSpothole([]byte(`[{"dx_call":"OK1RR","de_call":"SQ9TN","freq":3755000,"time":1795000000,"mode":"SSB","comment":"cq"}]`))
	if err != nil || len(sh) != 1 || sh[0].Mode != "PHONE" {
		t.Fatalf("spothole %v %+v", err, sh)
	}
	cl := &Cluster{spots: map[string]*Spot{}}
	cl.Add(ds[0])
	cl.Add(hq[0])
	l := cl.List(1 << 30)
	if len(l) != 1 || len(l[0].Srcs) != 2 {
		t.Fatalf("scalanie: %+v", l)
	}
	if l[0].Mode != "CW" || l[0].Band != "40m" {
		t.Fatalf("tryb/pasmo %q %q", l[0].Mode, l[0].Band)
	}
	for _, c := range []struct {
		khz float64
		cm  string
		md  string
	}{{14074, "", "DIGI"}, {14020, "", "CW"}, {14250, "", "PHONE"}, {3790, "", "PHONE"}, {7040, "FT8", "DIGI"}, {21300, "CW 25 wpm", "CW"}} {
		if g := ModeOf(c.khz, c.cm, ""); g != c.md {
			t.Errorf("ModeOf(%v,%q)=%q, oczekiwano %q", c.khz, c.cm, g, c.md)
		}
	}
}

// ---------- log / ADIF ----------

func TestADIF(t *testing.T) {
	l := &Logbook{}
	l.qsos = []QSO{{ID: 1, T: time.Date(2026, 11, 21, 20, 5, 0, 0, time.UTC).UnixMilli(), Call: "SP9KR", Freq: 3755000, Mode: "SSB", Band: "80m", RstS: "59", RstR: "59", ExS: "001"}}
	a := l.ADIF()
	for _, w := range []string{"<CALL:5>SP9KR", "<QSO_DATE:8>20261121", "<TIME_ON:6>200500", "<BAND:3>80M", "<FREQ:8>3.755000", "<STX_STRING:3>001", "<MODE:3>SSB", "<EOR>"} {
		if !strings.Contains(a, w) {
			t.Errorf("brak %q w ADIF:\n%s", w, a)
		}
	}
	l2 := &Logbook{}
	l2.qsos = []QSO{{ID: 2, T: time.Date(2026, 11, 21, 20, 5, 0, 0, time.UTC).UnixMilli(), Call: "SP9KR", Freq: 14250000, FreqRx: 14200000, Mode: "USB", Band: "20m"}}
	a2 := l2.ADIF()
	for _, w := range []string{"<MODE:3>SSB", "<SUBMODE:3>USB", "<FREQ:9>14.250000", "<FREQ_RX:9>14.200000"} {
		if !strings.Contains(a2, w) {
			t.Errorf("brak %q w ADIF split/USB:\n%s", w, a2)
		}
	}
}

func TestFrameWireV2(t *testing.T) {
	f := &Frame{StartHz: 7000000, EndHz: 7100000, VFOA: 7050000, ScopeStart: 7000000, Raw32: 3, Raw17: 9}
	for i := range f.Bins {
		f.Bins[i] = byte(i)
	}
	w := f.Wire(true, false)
	if len(w) != WireHdr+WFSize || w[0] != 2 || w[1]&2 == 0 || w[32] != 3 || w[33] != 9 {
		t.Fatalf("pełna ramka: len %d hdr %v", len(w), w[:WireHdr])
	}
	l := f.Wire(false, true)
	if len(l) != WireHdr+WFSize/2 || l[1]&8 == 0 || l[WireHdr] != 1 || l[WireHdr+1] != 3 {
		t.Fatalf("ramka lite: len %d", len(l))
	}
}

// ---------- WebSocket: telefon przez „tailscale serve” ----------

type remoteRT struct{ base http.RoundTripper }

// Udajemy tailscale serve: nagłówki pośrednika => połączenie zdalne.
func (r remoteRT) RoundTrip(q *http.Request) (*http.Response, error) {
	q.Header.Set("X-Forwarded-For", "100.64.0.9")
	return r.base.RoundTrip(q)
}

func TestWSRemoteClient(t *testing.T) {
	loadConfig()
	setConfig(func(c *Config) {
		*c = defaultConfig()
		c.TX.Enabled, c.TX.MaxSec = true, 180
		c.Remote.Enabled, c.Remote.AllowTX = true, true
	})
	if err := SetPin("4321"); err != nil {
		t.Fatal(err)
	}
	h := NewHub()
	setupRuntime(h)
	h.StartSource(DemoSource{})
	setRigOverride(demoRig)
	testKeyOff = func() { demoRig.Key(false) }
	defer func() { setRigOverride(nil); testKeyOff = nil }()
	srv := httptest.NewServer(buildMux(h))
	defer srv.Close()
	u, _ := url.Parse(srv.URL)
	wsURL := "ws://" + u.Host + "/ws"

	// 1) bez logowania: odmowa
	hdr := http.Header{"X-Forwarded-For": {"100.64.0.9"}}
	if _, resp, err := websocket.DefaultDialer.Dial(wsURL, hdr); err == nil || resp == nil || resp.StatusCode != 401 {
		t.Fatalf("WS bez PIN-u nie został odrzucony: %v", err)
	}
	// 2) zły PIN, potem dobry
	jar, _ := cookiejar.New(nil)
	hc := &http.Client{Jar: jar, Transport: remoteRT{http.DefaultTransport}}
	r, _ := hc.Post(srv.URL+"/api/login", "application/json", strings.NewReader(`{"pin":"0000"}`))
	if r.StatusCode != 401 {
		t.Fatalf("zły PIN: %d", r.StatusCode)
	}
	r, _ = hc.Post(srv.URL+"/api/login", "application/json", strings.NewReader(`{"pin":"4321","name":"test-phone"}`))
	if r.StatusCode != 200 {
		t.Fatalf("dobry PIN: %d", r.StatusCode)
	}
	for _, ck := range jar.Cookies(u) {
		hdr.Add("Cookie", ck.Name+"="+ck.Value)
	}
	// host audio = lokalne okno PC
	host, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer host.Close()
	host.WriteJSON(map[string]any{"cmd": "hello", "role": "pc", "host": true})
	phone, _, err := websocket.DefaultDialer.Dial(wsURL, hdr)
	if err != nil {
		t.Fatalf("WS z sesją: %v", err)
	}
	phone.WriteJSON(map[string]any{"cmd": "hello", "role": "phone", "audio": true, "codec": CodecULaw8k, "lite": true, "maxFps": 10})

	// telefon dostaje widmo lite i status
	var gotLite, gotStatus, gotAudio bool
	var hostGotMic bool
	var hmu sync.Mutex
	go func() {
		for {
			mt, b, err := host.ReadMessage()
			if err != nil {
				return
			}
			if mt == websocket.BinaryMessage && len(b) > 0 && b[0] == 'M' {
				hmu.Lock()
				hostGotMic = true
				hmu.Unlock()
			}
		}
	}()
	time.Sleep(300 * time.Millisecond)
	// host wysyła 20 ms odbioru (PCM16 16 kHz)
	pcm := make([]byte, 4+640)
	pcm[0], pcm[1] = 'A', CodecPCM16k
	for i := 0; i < 5; i++ {
		host.WriteMessage(websocket.BinaryMessage, pcm)
	}
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) && !(gotLite && gotStatus && gotAudio) {
		phone.SetReadDeadline(time.Now().Add(time.Second))
		mt, b, err := phone.ReadMessage()
		if err != nil {
			break
		}
		if mt == websocket.BinaryMessage {
			if b[0] == 2 && b[1]&8 != 0 && len(b) == WireHdr+WFSize/2 {
				gotLite = true
			}
			if b[0] == 'A' && b[1] == CodecULaw8k && len(b) == 4+160 {
				gotAudio = true
			}
		} else if bytes.Contains(b, []byte(`"type":"status"`)) {
			gotStatus = true
		}
	}
	if !gotLite || !gotStatus || !gotAudio {
		t.Fatalf("telefon: lite %v status %v audio %v", gotLite, gotStatus, gotAudio)
	}
	// mikrofon bez PTT nie idzie do hosta
	mic := make([]byte, 4+160)
	mic[0], mic[1] = 'M', CodecULaw8k
	phone.WriteMessage(websocket.BinaryMessage, mic)
	time.Sleep(200 * time.Millisecond)
	hmu.Lock()
	if hostGotMic {
		t.Fatal("mikrofon przeszedł bez PTT")
	}
	hmu.Unlock()
	// telefon: tylko-PC polecenia odrzucone
	phone.WriteJSON(map[string]any{"cmd": "txEnable", "on": true, "confirm": true})
	// PTT z telefonu
	phone.WriteJSON(map[string]any{"cmd": "ptt", "on": true})
	time.Sleep(150 * time.Millisecond)
	if !ptt.State().On || demoRig.State().TX != 1 {
		t.Fatalf("PTT telefonu nie zadziałało: %+v", ptt.State())
	}
	phone.WriteJSON(map[string]any{"cmd": "beat"})
	phone.WriteMessage(websocket.BinaryMessage, mic)
	time.Sleep(150 * time.Millisecond)
	hmu.Lock()
	if !hostGotMic {
		t.Fatal("mikrofon nie dotarł do hosta przy PTT")
	}
	hmu.Unlock()
	// zerwanie połączenia telefonu => TX0 w < 1 s
	t0 := time.Now()
	phone.UnderlyingConn().Close()
	for ptt.State().On && time.Since(t0) < 2*time.Second {
		time.Sleep(10 * time.Millisecond)
	}
	el := time.Since(t0)
	if ptt.State().On || demoRig.State().TX != 0 || el > time.Second {
		t.Fatalf("PTT po zerwaniu: on=%v po %v", ptt.State().On, el)
	}
	t.Logf("TX0 po zerwaniu połączenia telefonu: %v (%s)", el.Round(time.Millisecond), ptt.State().Reason)

	// beat ustaje (telefon zamarł, połączenie wisi) => watchdog
	phone2, _, err := websocket.DefaultDialer.Dial(wsURL, hdr)
	if err != nil {
		t.Fatal(err)
	}
	defer phone2.Close()
	phone2.WriteJSON(map[string]any{"cmd": "ptt", "on": true})
	time.Sleep(100 * time.Millisecond)
	if !ptt.State().On {
		t.Fatal("PTT 2 nie ruszyło")
	}
	t0 = time.Now()
	for ptt.State().On && time.Since(t0) < 2*time.Second {
		time.Sleep(10 * time.Millisecond)
	}
	if el := time.Since(t0); ptt.State().On || el > 1700*time.Millisecond { // v1.0: zdalny watchdog 1,5 s (słabe łącze)
		t.Fatalf("watchdog po %v", el)
	}
	// wyłączenie zdalnego nadawania => odmowa
	setConfig(func(c *Config) { c.Remote.AllowTX = false })
	phone2.WriteJSON(map[string]any{"cmd": "ptt", "on": true})
	time.Sleep(100 * time.Millisecond)
	if ptt.State().On {
		t.Fatal("nadaje mimo wyłączenia zdalnego TX")
	}
	var m map[string]any
	_ = json.Unmarshal([]byte(`{}`), &m)
	setConfig(func(c *Config) { *c = defaultConfig() })
}
