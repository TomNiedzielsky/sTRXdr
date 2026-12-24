// SPDX-License-Identifier: GPL-3.0-only
// Testy anonimowych statystyk (stats.go): co wychodzi, kiedy, i że wyłącznik/tryb offline blokują wysyłkę.
package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"testing"
	"time"
)

type statsFix struct {
	got  []map[string]string
	code int
}

func newStatsFix(t *testing.T) *statsFix {
	f := &statsFix{code: 200}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var m map[string]string
		json.NewDecoder(r.Body).Decode(&m)
		f.got = append(f.got, m)
		w.WriteHeader(f.code)
	}))
	oldURL := statsURL
	statsURL = srv.URL
	dataDirOverride = t.TempDir()
	setConfig(func(c *Config) {
		c.Stats = StatsConf{}
		c.Net.Offline = false
		c.Radio.Model = "ft710"
		c.Cluster.Call = "SQ9TN"
	})
	t.Cleanup(func() {
		srv.Close()
		statsURL = oldURL
		setConfig(func(c *Config) { c.Stats = StatsConf{} })
		dataDirOverride = ""
	})
	return f
}

func TestStatsOnlyAnonymousFields(t *testing.T) {
	f := newStatsFix(t)
	statsMarkCrash("3.3.5") // padła starsza wersja, wysyła już nowa
	if !statsTick(time.Now()) || len(f.got) != 1 {
		t.Fatalf("pierwsza wysyłka: %v", f.got)
	}
	m := f.got[0]
	var keys []string
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	if strings.Join(keys, ",") != "err,errv,id,os,radio,v" {
		t.Fatalf("nieoczekiwane pola: %v", keys)
	}
	if m["radio"] != "ft710" || m["v"] != Version || m["err"] != "crash" || m["errv"] != "3.3.5" || len(m["id"]) != 32 {
		t.Fatalf("zła treść: %v", m)
	}
	b, _ := json.Marshal(m)
	if strings.Contains(string(b), "SQ9TN") {
		t.Fatal("znak wyszedł do statystyk")
	}
	if c := getConfig(); c.Stats.Err != "" || c.Stats.ErrV != "" || c.Stats.ID != m["id"] {
		t.Fatalf("po wysyłce: %+v", c.Stats)
	}
}

func TestStatsOncePerDay(t *testing.T) {
	f := newStatsFix(t)
	now := time.Now()
	statsTick(now)
	if statsTick(now.Add(23*time.Hour)) || len(f.got) != 1 {
		t.Fatal("druga wysyłka przed upływem doby")
	}
	if !statsTick(now.Add(25*time.Hour)) || len(f.got) != 2 || f.got[0]["id"] != f.got[1]["id"] {
		t.Fatalf("po dobie: %v", f.got)
	}
}

func TestStatsOffAndOffline(t *testing.T) {
	f := newStatsFix(t)
	setConfig(func(c *Config) { c.Stats.Off = true })
	if statsTick(time.Now()) || len(f.got) != 0 {
		t.Fatal("wysłano mimo wyłączenia")
	}
	setConfig(func(c *Config) { c.Stats.Off = false; c.Net.Offline = true })
	if statsTick(time.Now()) || len(f.got) != 0 {
		t.Fatal("wysłano w trybie bez internetu")
	}
}

func TestStatsServerErrorRetries(t *testing.T) {
	f := newStatsFix(t)
	f.code = 500
	if statsTick(time.Now()) || getConfig().Stats.Last != 0 {
		t.Fatal("błąd serwera potraktowany jak udana wysyłka")
	}
	f.code = 200
	if !statsTick(time.Now()) {
		t.Fatal("brak ponowienia po błędzie")
	}
}

func TestStatsApplyOffAndSeen(t *testing.T) {
	f := newStatsFix(t)
	off := true
	statsApply(StatsSet{Off: &off, Seen: true})
	if c := getConfig(); !c.Stats.Off || !c.Stats.Seen {
		t.Fatalf("po wyłączeniu: %+v", c.Stats)
	}
	if statsTick(time.Now()) || len(f.got) != 0 {
		t.Fatal("wysłano po wyłączeniu w oknie")
	}
	statsApply(StatsSet{}) // samo „seen: false” nie cofa ani wyłączenia, ani informacji
	if c := getConfig(); !c.Stats.Off || !c.Stats.Seen {
		t.Fatalf("puste polecenie zmieniło ustawienia: %+v", c.Stats)
	}
	m := PublicConfig(true)["stats"].(map[string]any)
	if m["off"] != true || m["seen"] != true {
		t.Fatalf("okno nie dostaje stanu: %v", m)
	}
}
