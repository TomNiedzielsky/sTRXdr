// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestSemverNewer(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{
		{"2.2.1", "2.2.0", true}, {"2.10.0", "2.9.9", true}, {"3.0.0", "2.99.99", true}, {"v2.2.1", "2.2.0", true},
		{"2.2.0", "2.2.0", false}, {"2.1.9", "2.2.0", false}, {"2.2", "2.1.0", false}, {"2.2.1-beta", "2.2.0", false}, {"x", "1.0.0", false},
	} {
		if got := semverNewer(c.a, c.b); got != c.want {
			t.Errorf("%s > %s = %v, oczekiwano %v", c.a, c.b, got, c.want)
		}
	}
}

func TestTrustedUpdateURL(t *testing.T) {
	ok := []string{"https://strxdr.netlify.app/download/sTRXdr-2.2.1-setup.exe", "https://github.com/x/y/releases/download/v2.2.1/a.exe", "https://objects.githubusercontent.com/a"}
	bad := []string{"http://strxdr.netlify.app/a.exe", "https://strxdr.netlify.app.evil.com/a.exe", "https://evil.com/strxdr.netlify.app", "ftp://github.com/a", "https://user@github.com/a", "", "file:///c:/a.exe"}
	for _, u := range ok {
		if !trustedUpdateURL(u) {
			t.Errorf("odrzucony zaufany %q", u)
		}
	}
	for _, u := range bad {
		if trustedUpdateURL(u) {
			t.Errorf("przyjęty niezaufany %q", u)
		}
	}
}

// updFixture: serwer z latest.json i instalatorem, podmienione uruchamianie/zamykanie (mock).
type updFix struct {
	srv                    *httptest.Server
	launched, shut, exited atomic.Int32
	launchPath             atomic.Value
}

func newUpdFix(t *testing.T, ver string, trusted bool) *updFix {
	f := &updFix{}
	f.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/latest.json":
			u := "http://" + r.Host + "/download/setup.exe"
			fmt.Fprintf(w, `{"version":%q,"url":%q,"notes":"Nowy moduł RTTY","linux":{"url":%q}}`, ver, u, u)
		case "/download/setup.exe":
			w.Write([]byte("MZ fake installer"))
		default:
			http.NotFound(w, r)
		}
	}))
	oldURL, oldTr, oldSh, oldL, oldE, oldD := updateManifestURL, updTrusted, updShutdown, updLaunch, exitFunc, updExitDelay
	updateManifestURL = f.srv.URL + "/latest.json"
	updTrusted = func(u string) bool { return trusted && strings.HasPrefix(u, f.srv.URL) }
	updShutdown = func(string) { f.shut.Add(1) }
	updLaunch = func(p string) error { f.launchPath.Store(p); f.launched.Add(1); return nil }
	exitFunc = func(int) { f.exited.Add(1) }
	updExitDelay = 0
	updState.Lock()
	updState.err, updState.phase = "", ""
	updState.Unlock()
	t.Cleanup(func() {
		f.srv.Close()
		updateManifestURL, updTrusted, updShutdown, updLaunch, exitFunc, updExitDelay = oldURL, oldTr, oldSh, oldL, oldE, oldD
	})
	return f
}

func updCall(t *testing.T, op string) map[string]any {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/update/"+op, nil)
	req.RemoteAddr, req.Host = "127.0.0.1:5000", "127.0.0.1:8713"
	w := httptest.NewRecorder()
	handleUpdate(w, req)
	var m map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &m); err != nil {
		t.Fatalf("%s: %v %s", op, err, w.Body.String())
	}
	return m
}

func waitUpd(t *testing.T) {
	t.Helper()
	for i := 0; i < 200; i++ {
		updState.Lock()
		busy := updState.busy
		updState.Unlock()
		if !busy {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("pobieranie nie skończyło się")
}

// Pełny przepływ: nowa wersja → pobranie .exe do TEMP → instalator uruchomiony → shutdown → wyjście (mock).
func TestUpdateFullFlow(t *testing.T) {
	f := newUpdFix(t, "9.9.9", true)
	m := updCall(t, "install")
	if m["newer"] != true || m["latest"] != "9.9.9" || m["notes"] != "Nowy moduł RTTY" || m["err"] != "" {
		t.Fatalf("install: %v", m)
	}
	waitUpd(t)
	if f.launched.Load() != 1 || f.shut.Load() != 1 || f.exited.Load() != 1 {
		t.Fatalf("launch=%d shutdown=%d exit=%d err=%v", f.launched.Load(), f.shut.Load(), f.exited.Load(), updStatus()["err"])
	}
	p, _ := f.launchPath.Load().(string)
	if p != updDest("9.9.9") || !strings.HasPrefix(p, os.TempDir()) { // Windows: …-setup.exe, Linux bez AppImage: …-x86_64.AppImage
		t.Fatalf("ścieżka instalatora %q", p)
	}
	if b, err := os.ReadFile(p); err != nil || string(b) != "MZ fake installer" {
		t.Fatalf("plik instalatora: %v %q", err, b)
	}
	if _, err := os.Stat(p + ".part"); err == nil {
		t.Fatal("został plik .part")
	}
	os.Remove(p)
}

func TestUpdateUpToDate(t *testing.T) {
	f := newUpdFix(t, Version, true)
	m := updCall(t, "install")
	if m["newer"] != false || m["err"] != "" || m["latest"] != Version || m["current"] != Version {
		t.Fatalf("aktualna: %v", m)
	}
	if f.launched.Load() != 0 {
		t.Fatal("instalator uruchomiony przy aktualnej wersji")
	}
}

func TestUpdateBlockedDuringTX(t *testing.T) {
	f := newUpdFix(t, "9.9.9", true)
	old := ptt
	defer func() { ptt = old }()
	p, _, _ := newTestPTT(true, 180, false)
	ptt = p
	if err := p.Press("pc", "local"); err != nil {
		t.Fatal(err)
	}
	defer p.ForceOff("koniec testu")
	m := updCall(t, "install")
	if m["code"] != "tx" || !strings.Contains(updErr(m), "nadaje") || f.launched.Load() != 0 {
		t.Fatalf("TX: %v", m)
	}
}

func TestUpdateUntrustedURL(t *testing.T) {
	f := newUpdFix(t, "9.9.9", false)
	m := updCall(t, "install")
	if m["code"] != "trust" || !strings.Contains(updErr(m), "niezaufany") || f.launched.Load() != 0 || f.exited.Load() != 0 {
		t.Fatalf("niezaufany: %v", m)
	}
}

func TestUpdateOfflineAnd404(t *testing.T) {
	f := newUpdFix(t, "9.9.9", true)
	updateManifestURL = f.srv.URL + "/brak.json"
	if m := updCall(t, "check"); m["code"] != "net" || !strings.Contains(updErr(m), "404") {
		t.Fatalf("404: %v", m)
	}
	updateManifestURL = "http://127.0.0.1:1/latest.json"
	if m := updCall(t, "check"); !strings.Contains(updErr(m), "brak połączenia") {
		t.Fatalf("offline: %v", m)
	}
	// żądanie spoza komputera – odmowa
	req := httptest.NewRequest(http.MethodPost, "/api/update/check", nil)
	w := httptest.NewRecorder()
	handleUpdate(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("zdalnie: %d", w.Code)
	}
}

func updErr(m map[string]any) string { s, _ := m["err"].(string); return s }
