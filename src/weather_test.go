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

func TestWeatherText(t *testing.T) {
	for _, c := range []struct {
		code int
		t    float64
		day  bool
		want string
	}{{0, 5.4, true, "SUNNY 5C"}, {1, 5, false, "CLEAR 5C"}, {3, 1.6, true, "CLOUDY 2C"}, {48, 0, true, "FOG 0C"}, {63, 8, true, "RAIN 8C"},
		{81, 8, true, "RAIN 8C"}, {75, -3.2, true, "SNOW MINUS 3C"}, {86, -0.4, true, "SNOW 0C"}, {95, 21, true, "STORM 21C"}, {-1, 7, true, "7C"}} {
		if got := weatherText(c.code, c.t, c.day); got != c.want {
			t.Errorf("%+v: %q", c, got)
		}
	}
}

func TestWeatherAuto(t *testing.T) {
	old, oldURL, oldNet := getConfig().Station, weatherURL, getConfig().Net
	var asked []string
	bad := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked = append(asked, r.URL.RawQuery)
		if bad {
			http.Error(w, "", 500)
			return
		}
		fmt.Fprint(w, `{"current":{"time":"2026-12-28T22:00","temperature_2m":2.3,"weather_code":3,"is_day":0}}`)
	}))
	weatherURL = srv.URL
	defer func() {
		srv.Close()
		weatherURL = oldURL
		setConfig(func(c *Config) { c.Station, c.Net = old, oldNet })
	}()
	set := func(on, off bool, grid string) {
		setConfig(func(c *Config) {
			c.Station.Call, c.Station.WXAuto, c.Station.Grid, c.Net.Offline = "SP1XYZ", on, grid, off
		})
	}
	var s weatherSvc
	t0 := time.Now()
	set(false, false, "JO90MT")
	s.step(t0)
	set(true, true, "JO90MT") // bez internetu
	s.step(t0)
	set(true, false, "")
	s.step(t0)
	if len(asked) != 0 {
		t.Fatal("nie wolno pytać:", asked)
	}
	set(true, false, "JO90MT")
	s.step(t0)
	s.step(t0.Add(30 * time.Minute))
	if len(asked) != 1 || s.now(t0) != "CLOUDY 2C" {
		t.Fatal(asked, s.now(t0))
	}
	if q := asked[0]; !strings.HasPrefix(q, "latitude=50.8&longitude=19.0&") || strings.Contains(q, "SP1XYZ") {
		t.Error("zapytanie:", q)
	}
	bad = true
	s.step(t0.Add(61 * time.Minute))
	s.step(t0.Add(62 * time.Minute)) // odstęp po błędzie
	if len(asked) != 2 || s.now(t0.Add(2*time.Hour)) != "CLOUDY 2C" || s.now(t0.Add(3*time.Hour+time.Minute)) != "" {
		t.Error("po błędzie:", len(asked), s.now(t0.Add(2*time.Hour)))
	}
	set(true, false, "KO02") // nowe miejsce: stara pogoda nieważna
	s.step(t0.Add(63 * time.Minute))
	if len(asked) != 3 || s.now(t0.Add(63*time.Minute)) != "" {
		t.Error("po zmianie lokatora")
	}
}

func TestSetKeepJS(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("brak node")
	}
	if b, err := exec.Command("node", "testdata/setkeep_test.js").CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, b)
	}
}

func TestWeatherJS(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("brak node")
	}
	if b, err := exec.Command("node", "testdata/wxauto_test.js").CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, b)
	}
}
