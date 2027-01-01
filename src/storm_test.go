// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// Domyślnie włączone; jedna burza = jedno powiadomienie; burza w sąsiednim punkcie też się liczy; bez znaku w zapytaniu.
func TestStorm(t *testing.T) {
	old, oldURL, oldNet := getConfig().Station, weatherURL, getConfig().Net
	var asked []string
	t0 := time.Unix(1798790400, 0) // pełny kwadrans
	now, from, bad := t0, t0, false
	var to time.Time // burza w prognozie od–do
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked = append(asked, r.URL.RawQuery)
		if bad {
			http.Error(w, "", 500)
			return
		}
		var ts, calm, st []string
		for i := 0; i < 9; i++ {
			at := now.Truncate(15 * time.Minute).Add(time.Duration(i) * 15 * time.Minute)
			code := "3"
			if !at.Before(from) && at.Before(to) {
				code = "95"
			}
			ts, calm, st = append(ts, fmt.Sprint(at.Unix())), append(calm, "3"), append(st, code)
		}
		p := func(c []string) string {
			return `{"minutely_15":{"time":[` + strings.Join(ts, ",") + `],"weather_code":[` + strings.Join(c, ",") + `]}}`
		}
		fmt.Fprint(w, "["+p(calm)+","+p(calm)+","+p(calm)+","+p(st)+","+p(calm)+"]")
	}))
	weatherURL = srv.URL
	defer func() {
		srv.Close()
		weatherURL = oldURL
		setConfig(func(c *Config) { c.Station, c.Net = old, oldNet })
	}()
	set := func(stormOff, offline bool, grid string) {
		setConfig(func(c *Config) {
			c.Station.Call, c.Station.StormOff, c.Station.Grid, c.Net.Offline = "SP1XYZ", stormOff, grid, offline
		})
	}
	if defaultConfig().Station.StormOff {
		t.Fatal("domyślnie ma być włączone")
	}
	var s stormSvc
	at := func(d time.Duration) int64 { now = t0.Add(d); s.step(now); return s.now(now) }
	set(true, false, "JO90MT")
	at(0)
	set(false, true, "JO90MT")
	at(0)
	set(false, false, "")
	at(0)
	if len(asked) != 0 {
		t.Fatal("nie wolno pytać:", asked)
	}
	set(false, false, "JO90MT")
	if at(0) != 0 || at(5*time.Minute) != 0 || len(asked) != 1 {
		t.Fatal("bez burzy, pytanie co 15 min:", asked)
	}
	if q := asked[0]; !strings.HasPrefix(q, "latitude=50.8,51.0,50.6,50.8,50.8&longitude=19.0,19.0,19.0,19.4,18.7&") || strings.Contains(q, "SP1XYZ") {
		t.Error("zapytanie:", q)
	}
	from, to = t0.Add(3*time.Hour), t0.Add(4*time.Hour)
	if at(30*time.Minute) != 0 {
		t.Error("dalej niż 2 h: jeszcze cisza")
	}
	first := at(75 * time.Minute)
	if first != from.UnixMilli() {
		t.Fatal("ma ostrzec o", from, "jest", first)
	}
	from = from.Add(-30 * time.Minute) // prognoza się przesuwa: dalej ta sama burza
	if at(90*time.Minute) != first || at(3*time.Hour) != first {
		t.Error("jedna burza = jedno powiadomienie")
	}
	bad = true
	if at(195*time.Minute) != first {
		t.Error("błąd serwisu nie kasuje ostrzeżenia")
	}
	bad = false
	if at(5*time.Hour) != 0 {
		t.Error("po burzy koniec ostrzeżenia")
	}
	from, to = t0.Add(10*time.Hour), t0.Add(11*time.Hour)
	if got := at(9 * time.Hour); got != from.UnixMilli() {
		t.Error("następna burza: nowe powiadomienie", got)
	}
	set(true, false, "JO90MT")
	if s.now(now) != 0 {
		t.Error("wyłączone")
	}
	set(false, false, "KO02")
	from = to
	if at(9*time.Hour+time.Minute) != 0 {
		t.Error("nowy lokator: stara burza nieważna")
	}
}

func TestStormJS(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("brak node")
	}
	if b, err := exec.Command("node", "testdata/storm_test.js").CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, b)
	}
}
