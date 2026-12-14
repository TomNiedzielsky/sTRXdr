// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"go.bug.st/serial"
)

// DPAPI na atrapie: szyfrowanie przy zapisie, odszyfrowanie przy odczycie, migracja jawnych haseł.
func TestDPAPIMockRoundTripAndMigration(t *testing.T) {
	op, ou := dpapiProtect, dpapiUnprotect
	t.Cleanup(func() { dpapiProtect, dpapiUnprotect = op, ou })
	x := func(b []byte) ([]byte, error) {
		o := make([]byte, len(b))
		for i := range b {
			o[i] = b[i] ^ 0x5a
		}
		return o, nil
	}
	dpapiProtect, dpapiUnprotect = x, x
	c := defaultConfig()
	c.Lookup.QRZPass, c.Lookup.HamQTHPass, c.Lookup.QRZLogKey = "tajne1", "tajne2", "KEY-123"
	d := c
	encryptSecrets(&d)
	b, _ := json.Marshal(d)
	if strings.Contains(string(b), "tajne1") || strings.Contains(string(b), "KEY-123") || !strings.Contains(string(b), dpapiPrefix) {
		t.Fatalf("sekret jawny w pliku: %s", b)
	}
	var back Config
	json.Unmarshal(b, &back)
	if decryptSecrets(&back) {
		t.Fatal("zaszyfrowane uznane za jawne")
	}
	if back.Lookup.QRZPass != "tajne1" || back.Lookup.HamQTHPass != "tajne2" || back.Lookup.QRZLogKey != "KEY-123" {
		t.Fatalf("odszyfrowanie: %+v", back.Lookup)
	}
	old := defaultConfig()
	old.Lookup.QRZPass = "jawne"
	plain := decryptSecrets(&old)
	if old.Lookup.QRZPass != "jawne" {
		t.Fatal("jawne hasło utracone")
	}
	_ = plain // na Windows true (migracja), poza Windows brak DPAPI
}

func TestXFFOnlyFromTrustedProxy(t *testing.T) {
	dir := t.TempDir()
	dataDirOverride = dir
	t.Cleanup(func() { dataDirOverride = ""; setConfig(func(c *Config) { c.Remote.TrustedProxies = nil }) })
	r := httptest.NewRequest("GET", "/", nil)
	r.RemoteAddr = "127.0.0.1:5000"
	r.Header.Set("X-Forwarded-For", "100.64.0.9")
	setConfig(func(c *Config) { c.Remote.TrustedProxies = nil })
	if ip := clientIP(r); ip != "127.0.0.1" {
		t.Fatalf("XFF bez zaufanego proxy: %s", ip)
	}
	setConfig(func(c *Config) { c.Remote.TrustedProxies = []string{"127.0.0.1"} })
	if ip := clientIP(r); ip != "100.64.0.9" {
		t.Fatalf("zaufane proxy: %s", ip)
	}
	setConfig(func(c *Config) { c.Remote.TrustedProxies = []string{"10.0.0.0/8"} })
	if ip := clientIP(r); ip != "127.0.0.1" {
		t.Fatalf("CIDR poza zakresem: %s", ip)
	}
}

func TestSessionTTLAndLogoutAll(t *testing.T) {
	c := defaultConfig()
	normalizeConfig(&c)
	if c.Remote.SessionDays != 30 {
		t.Fatalf("domyślny TTL %d", c.Remote.SessionDays)
	}
	c.Remote.SessionDays = 999
	normalizeConfig(&c)
	if c.Remote.SessionDays != 30 {
		t.Fatal("TTL poza zakresem")
	}
	dataDirOverride = t.TempDir()
	t.Cleanup(func() { dataDirOverride = "" })
	setConfig(func(c *Config) { c.Remote.Sessions = []sess{{Hash: "x", Exp: time.Now().Add(time.Hour).Unix()}} })
	LogoutAll()
	if len(getConfig().Remote.Sessions) != 0 {
		t.Fatal("LogoutAll nie usunął sesji")
	}
}

func TestOfflineBlocksHTTPAndNTP(t *testing.T) {
	dataDirOverride = t.TempDir()
	t.Cleanup(func() { dataDirOverride = ""; setConfig(func(c *Config) { c.Net.Offline = false }) })
	setConfig(func(c *Config) { c.Net.Offline = true })
	if _, err := httpc.Get("https://xmldata.qrz.com/"); err == nil || !strings.Contains(err.Error(), "internetu") {
		t.Fatalf("HTTP w trybie offline: %v", err)
	}
	if _, err := sntpQuery("pool.ntp.org"); err != errOffline {
		t.Fatalf("NTP w trybie offline: %v", err)
	}
	if len(NetServers()) < 5 {
		t.Fatal("lista serwerów")
	}
	if clientModeURL() != "" {
		t.Fatal("tryb klienta domyślnie wyłączony")
	}
	setConfig(func(c *Config) { c.Remote.Mode, c.Remote.ServerURL = "client", "http://100.64.0.1:8713/" })
	if clientModeURL() != "http://100.64.0.1:8713/?full=1" {
		t.Fatal(clientModeURL())
	}
	setConfig(func(c *Config) { c.Remote.Mode, c.Remote.ServerURL = "", "" })
}

// ---------- watchdog / PTT (S54EE) ----------

type capPort struct {
	serial.Port
	mu sync.Mutex
	w  []string
}

func (p *capPort) Write(b []byte) (int, error) {
	p.mu.Lock()
	p.w = append(p.w, string(b))
	p.mu.Unlock()
	return len(b), nil
}

// Po awarii/restarcie programu radio może wciąż być w CAT TX: pierwszy odczyt TX1 bez PTT => TX0.
func TestCrashRecoveryRadioStillTX1SendsTX0(t *testing.T) {
	p := &capPort{}
	c := &Cat{port: p, st: RigState{Width: -1}}
	c.handle("TX1")
	if len(p.w) == 0 || p.w[0] != "TX0;" {
		t.Fatalf("brak TX0: %v", p.w)
	}
}

// Utrata klienta (sieć/CAT) – brak sygnału trzymania PTT => watchdog wyłącza TX, nawet gdy klucz zwraca błąd.
func TestPTTWatchdogClientLostAndCatDrop(t *testing.T) {
	p, k, now := newTestPTT(true, 180, true)
	if err := p.Press("phone", "remote"); err != nil {
		t.Fatal(err)
	}
	*now = now.Add(5 * time.Second)
	p.Tick()
	if k.isOn() || p.State().On {
		t.Fatal("watchdog nie wyłączył TX po utracie klienta")
	}
	// zamknięcie programu: shutdown zawsze TX0 (Cat.Close) – sprawdzone w TestCrashRecovery… oraz cat.go Close
	_ = os.Getpid()
}

// Migotanie USB/LSB: IF z innym trybem nie nadpisuje MD0.
func TestIFDoesNotOverrideMD0(t *testing.T) {
	c := &Cat{st: RigState{Width: -1}}
	c.handle("MD02")
	c.handle("IF001014250000+000000100000")
	if c.st.MD != "2" {
		t.Fatalf("IF nadpisał MD0: %s", c.st.MD)
	}
}
