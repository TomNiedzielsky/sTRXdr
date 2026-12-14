package main

import (
	"crypto/rand"
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"go.bug.st/serial"
)

// ---- Disconnect: zapis/Close portu poza c.mu ----

type stuckPort struct {
	serial.Port // nieużywane metody: nil → panika (test ich nie woła)
	release     chan struct{}
	closed      atomic.Bool
}

func (p *stuckPort) Write(b []byte) (int, error) { <-p.release; return len(b), nil }
func (p *stuckPort) Close() error                { <-p.release; p.closed.Store(true); return nil }

// Zawieszony sterownik USB (Write/Close nie wracają): Disconnect ma wrócić po limicie, a w tym czasie State() ma działać
// (okno pobiera go co 250 ms – wcześniej c.mu było trzymane przez cały zapis/Close i okno zamarzało).
func TestDisconnectStuckPortDoesNotFreezeState(t *testing.T) {
	old := portCloseTimeout
	portCloseTimeout = 300 * time.Millisecond
	defer func() { portCloseTimeout = old }()
	dataDirOverride = t.TempDir()
	defer func() { dataDirOverride = "" }()
	c := &Cat{wake: make(chan struct{}, 1), keyReq: -1}
	sp := &stuckPort{release: make(chan struct{})}
	defer close(sp.release)
	c.port, c.stop, c.keyOn, c.drv = sp, make(chan struct{}), true, curDriver()
	c.st.Connected = true
	done := make(chan struct{})
	go func() { c.Disconnect(); close(done) }()
	time.Sleep(60 * time.Millisecond) // Disconnect utknął na zapisie TX0
	got := make(chan RigState, 1)
	go func() { got <- c.State() }()
	select {
	case st := <-got:
		if st.Connected {
			t.Error("po Disconnect stan ma być rozłączony")
		}
	case <-time.After(time.Second):
		t.Fatal("State() zablokowane, gdy Disconnect czeka na port")
	}
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Disconnect nie wrócił mimo limitu czasu")
	}
}

// ---- PTT: State() bez blokady, gdy zapis TX do portu stoi ----

func TestPTTStateNotBlockedByStuckKey(t *testing.T) {
	p := NewPTT()
	gate := make(chan struct{})
	p.Configure(func(h *PTTHooks) {
		h.Settings = func() (bool, int, bool) { return true, 180, true }
		h.Key = func(on bool) error { <-gate; return nil }
	})
	go p.Press("c1", "local")
	time.Sleep(80 * time.Millisecond) // Press trzyma p.mu w Key()
	got := make(chan PTTState, 1)
	go func() { got <- p.State() }()
	select {
	case <-got:
	case <-time.After(time.Second):
		t.Fatal("PTT.State() zablokowane przez zapis TX do portu")
	}
	close(gate)
	time.Sleep(80 * time.Millisecond)
	if st := p.State(); !st.On || st.Owner != "c1" {
		t.Errorf("migawka po Press: %+v", st)
	}
	p.Release("c1", "koniec")
	if p.State().On {
		t.Error("migawka po Release nadal On")
	}
}

// ---- asyncCache: wolne wywołanie (net.InterfaceAddrs) nie blokuje ----

func TestAsyncCacheNeverBlocksLong(t *testing.T) {
	var c asyncCache[int, []string]
	gate := make(chan struct{})
	var calls atomic.Int32
	compute := func(k int) []string { calls.Add(1); <-gate; return []string{"x"} }
	t0 := time.Now()
	if v := c.get(1, time.Hour, 100*time.Millisecond, compute); v != nil || time.Since(t0) > time.Second {
		t.Fatalf("pierwszy odczyt przy zawieszonym compute: %v po %s", v, time.Since(t0))
	}
	for i := 0; i < 5; i++ { // kolejne wywołania: bez nowych gorutyn, bez czekania poza "first"
		c.get(1, time.Hour, 20*time.Millisecond, compute)
	}
	if calls.Load() != 1 {
		t.Errorf("compute uruchomione %d razy (ma być jedno naraz)", calls.Load())
	}
	close(gate)
	time.Sleep(50 * time.Millisecond)
	if v := c.get(1, time.Hour, time.Second, compute); len(v) != 1 {
		t.Errorf("po odblokowaniu: %v", v)
	}
	// przeterminowana wartość jest zwracana od razu, odświeżenie w tle
	c2 := asyncCache[int, int]{}
	c2.get(1, time.Nanosecond, time.Second, func(int) int { return 7 })
	block := make(chan struct{})
	defer close(block)
	t0 = time.Now()
	if v := c2.get(1, time.Nanosecond, time.Second, func(int) int { <-block; return 8 }); v != 7 || time.Since(t0) > 500*time.Millisecond {
		t.Errorf("stara wartość: %d po %s", v, time.Since(t0))
	}
}

// Migawka stanu (clients.Info → lanAddrs) nie czeka na zawieszone net.InterfaceAddrs.
func TestInfoNotBlockedBySlowInterfaceListing(t *testing.T) {
	dataDirOverride = t.TempDir()
	defer func() { dataDirOverride = "" }()
	old := lanListing
	gate := make(chan struct{})
	lanListing = func(int) []string { <-gate; return nil }
	defer func() { lanListing = old; close(gate) }()
	loadConfig()
	setConfig(func(c *Config) { c.Remote.LAN = true; c.Remote.LANPort = 18711 })
	lanCache = asyncCache[int, []string]{}
	done := make(chan struct{})
	go func() { clients.Info(); close(done) }()

	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("clients.Info() czeka na zawieszone net.InterfaceAddrs")
	}
}

// ---- zapis ustawień: szeregowany i atomowy ----

func TestSetConfigConcurrentWritesAtomicAndLatest(t *testing.T) {
	dataDirOverride = t.TempDir()
	defer func() { dataDirOverride = "" }()
	loadConfig()
	var wg sync.WaitGroup
	for i := 0; i < 40; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			setConfig(func(c *Config) { c.CAT.Baud = 1000 + i })
		}(i)
	}
	wg.Wait()
	b, err := os.ReadFile(cfgPath())
	if err != nil {
		t.Fatal(err)
	}
	var disk Config
	if err := json.Unmarshal(b, &disk); err != nil {
		t.Fatalf("plik ustawień uszkodzony: %v\n%.200s", err, b)
	}
	if want := getConfig().CAT.Baud; disk.CAT.Baud != want {
		t.Errorf("na dysku stary stan: %d, w pamięci %d (zapisy nie są szeregowane)", disk.CAT.Baud, want)
	}
	if _, err := os.Stat(cfgPath() + ".tmp"); err == nil {
		t.Error("został plik tymczasowy")
	}
	if err := writeFileAtomic(filepath.Join(dataDir(), "brak-katalogu", "x.json"), []byte("{}"), 0o600); err == nil {
		t.Error("zapis do nieistniejącego katalogu miał się nie udać")
	}
}

// ---- nagranie WAV: zapis poza AudioRelay.mu, równolegle z zamknięciem ----

func TestWavWriterWriteCloseRace(t *testing.T) {
	w, err := newWav(filepath.Join(t.TempDir(), "r.wav"), 16000)
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := 0; i < 200; i++ {
			w.write(make([]int16, 160))
		}
	}()
	go func() {
		defer wg.Done()
		time.Sleep(time.Millisecond)
		w.close()
		w.close() // podwójne zamknięcie jest bezpieczne
	}()
	wg.Wait()
	if n := w.samples(); n > 200*160 {
		t.Errorf("próbek %d", n)
	}
}

// ---- wolny klient WebSocket nie blokuje rozsyłania ----

var (
	rtOnce sync.Once
	rtHub  *Hub
)

// testRuntime: jeden Hub na cały przebieg (bez setupRuntime, który startuje gorutynę PTT i ustawia globalne uchwyty – wyścig z innymi testami).
func testRuntime() *Hub {
	rtOnce.Do(func() { rtHub = NewHub(); hubRef = rtHub })
	return rtHub
}

func dialLocal(t *testing.T, base string) *websocket.Conn {
	t.Helper()
	u, _ := url.Parse(base)
	c, _, err := websocket.DefaultDialer.Dial("ws://"+u.Host+"/ws", nil)
	if err != nil {
		t.Fatal(err)
	}
	c.WriteJSON(map[string]any{"cmd": "hello", "role": "phone", "lite": true})
	return c
}

// Klient, który przestał czytać (zawieszona przeglądarka, telefon bez zasięgu): rozsyłanie i migawka stanu nie czekają,
// zdrowy klient dostaje dane, a zablokowane połączenie jest zamykane po limicie zapisu (3 s), nie wisi w nieskończoność.
func TestSlowWSClientDoesNotBlockBroadcast(t *testing.T) {
	dataDirOverride = t.TempDir()
	defer func() { dataDirOverride = "" }()
	loadConfig()
	h := testRuntime()
	srv := httptest.NewServer(buildMux(h))
	defer srv.Close()
	before := len(clients.List())

	slow := dialLocal(t, srv.URL) // nigdy nie czyta
	defer slow.Close()
	good := dialLocal(t, srv.URL)
	defer good.Close()
	var goodN atomic.Int64
	go func() {
		for {
			if _, _, err := good.ReadMessage(); err != nil {
				return
			}
			goodN.Add(1)
		}
	}()
	deadline := time.Now().Add(5 * time.Second)
	for len(clients.List()) < before+2 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if len(clients.List()) < before+2 {
		t.Fatal("klienci się nie połączyli")
	}
	big := make([]byte, 256<<10)
	var worst time.Duration
	removed := false
	for i := 0; i < 1500 && !removed; i++ {
		rand.Read(big)
		t0 := time.Now()
		clients.Broadcast(append([]byte(nil), big...))
		clients.Frame(&Frame{}, false)
		h.Snapshot()
		if d := time.Since(t0); d > worst {
			worst = d
		}
		time.Sleep(4 * time.Millisecond)
		removed = len(clients.List()) <= before+1
	}
	if worst > 500*time.Millisecond {
		t.Errorf("rozsyłanie/migawka zablokowane przez wolnego klienta: %s", worst)
	}
	if !removed {
		t.Error("wolny klient nie został rozłączony po przekroczeniu limitu zapisu")
	}
	if goodN.Load() < 10 {
		t.Errorf("zdrowy klient dostał tylko %d wiadomości", goodN.Load())
	}
	slow.Close()
	good.Close()
	waitUntil(3*time.Second, func() bool { return len(clients.List()) <= before }) // obsługa połączeń kończy się przed sprzątaniem katalogu danych
}

// Martwe połączenie (cisza) jest zamykane po wsReadIdle, a żyjące (odpowiada pongiem) – nie.
func TestWSIdleTimeoutAndPing(t *testing.T) {
	dataDirOverride = t.TempDir()
	defer func() { dataDirOverride = "" }()
	loadConfig()
	oldP, oldR := wsPingNs.Load(), wsIdleNs.Load()
	wsPingNs.Store(int64(200 * time.Millisecond))
	wsIdleNs.Store(int64(700 * time.Millisecond))
	defer func() { wsPingNs.Store(oldP); wsIdleNs.Store(oldR) }()
	h := testRuntime()
	srv := httptest.NewServer(buildMux(h))
	defer srv.Close()
	before := len(clients.List())
	alive := dialLocal(t, srv.URL)
	defer alive.Close()
	go func() { // czyta (gorilla odpowiada na ping pongiem wewnątrz ReadMessage)
		for {
			if _, _, err := alive.ReadMessage(); err != nil {
				return
			}
		}
	}()
	dead := dialLocal(t, srv.URL) // nie czyta, więc nie odpowiada pongiem – ale wysłał hello (jeden ruch)
	defer dead.Close()
	time.Sleep(2 * time.Second)
	if n := len(clients.List()) - before; n != 1 {
		t.Fatalf("po ciszy zostało %d klientów (ma być 1: żywy)", n)
	}
	alive.Close()
	dead.Close()
	waitUntil(3*time.Second, func() bool { return len(clients.List()) <= before })
}
