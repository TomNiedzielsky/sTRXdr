// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"sort"
	"strings"
	"testing"
	"time"
)

// Licznik wersji z poprawkami: każdy krok raz, bez danych osobowych; zwykła aktualizacja i wyłączone statystyki nic nie wysyłają.
func TestFixHitSteps(t *testing.T) {
	newStatsFix(t)
	f, oldM := newUpdFix(t, "9.9.9", true), fixManifestURL
	fixManifestURL = f.srv.URL + "/latest.json"
	got := make(chan string, 20)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		got <- string(b)
		w.WriteHeader(204)
	}))
	oldU, oldV := hitURL, Version
	hitURL = srv.URL
	reset := func() { fixSeen.Lock(); fixSeen.day = ""; fixSeen.Unlock() }
	defer func() { srv.Close(); hitURL, fixManifestURL = oldU, oldM; reset(); os.Remove(updDest("9.9.9")) }()
	take := func(n int) string {
		var a []string
		for i := 0; i < n; i++ {
			select {
			case g := <-got:
				a = append(a, g)
			case <-time.After(10 * time.Second):
				t.Fatalf("doszło tylko %v", a)
			}
		}
		time.Sleep(50 * time.Millisecond)
		if len(got) != 0 {
			t.Fatalf("nadmiarowe zgłoszenie %q", <-got)
		}
		sort.Strings(a)
		return strings.Join(a, " ")
	}
	reset()
	updCall(t, "check") // zwykłe sprawdzenie nie jest liczone
	updCall(t, "check?fix=1")
	updCall(t, "check?fix=1") // drugi klik tego samego dnia też nie
	if g := take(2); g != "fix:jest:9.9.9 fix:klik:9.9.9" {
		t.Fatal(g)
	}
	updCall(t, "install?fix=1")
	waitUpd(t)
	if g := take(1); g != "fix:tak:9.9.9" {
		t.Fatal(g)
	}
	if fixInstalled() { // dalej działa stara wersja (np. instalator przerwany)
		t.Fatal("policzono instalację, której nie było")
	}
	setConfig(func(c *Config) { c.Stats.Fix = Version })
	if !fixInstalled() || take(1) != "fix:ok:"+oldV || fixInstalled() || getConfig().Stats.Fix != "" {
		t.Fatal("instalacja ma być policzona dokładnie raz")
	}
	setConfig(func(c *Config) { c.Stats.Off, c.Stats.Fix = true, Version })
	reset()
	updCall(t, "check?fix=1")
	if fixInstalled() || getConfig().Stats.Fix != "" {
		t.Fatal("wyłączone statystyki")
	}
	take(0)
}
