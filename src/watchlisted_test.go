// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// 29.12 (zgłoszenie Tomka): znak albo kraj dodany do Polowania, gdy już jest w Clusterze, ma dać powiadomienie od razu.
func TestWatchListed(t *testing.T) {
	os, oc, oq, ol := watchSend, getConfig(), cluster.spots, hunt.seen
	var got []string
	watchSend = func(b []byte) {
		var m struct{ C, X string }
		json.Unmarshal(b, &m)
		got = append(got, strings.TrimSpace(m.C+" "+m.X))
	}
	defer func() {
		watchSend = os
		setConfig(func(cc *Config) { cc.Watch, cc.WatchN, cc.Hunt = oc.Watch, oc.WatchN, oc.Hunt })
		cluster.mu.Lock()
		cluster.spots = oq
		cluster.mu.Unlock()
		hunt.seen = ol
	}()
	watchSeen, hunt.seen = map[string]time.Time{}, nil
	setConfig(func(cc *Config) { cc.Watch, cc.WatchN, cc.Hunt = nil, nil, HuntConf{} })
	cluster.mu.Lock()
	cluster.spots = map[string]*Spot{}
	cluster.mu.Unlock()
	add := func(call string, f uint32, min int) {
		cluster.Add(&Spot{Freq: f, Call: call, Time: time.Now().Add(-time.Duration(min) * time.Minute).UnixMilli(), Src: "telnet"})
	}
	add("HF0PAS", 3773000, 25)
	add("HF0PAS", 3775000, 20) // ten sam znak, nowszy spot
	add("M0KVC", 7150000, 15)
	add("ZL1ABC", 14200000, 12)
	add("DL1ABC", 14210000, 1)
	if len(got) != 0 {
		t.Fatalf("pusta lista milczy: %v", got)
	}
	setConfig(func(cc *Config) { cc.Watch = []string{"M0KVC", "HF0PAS"} })
	watchListed([]string{"M0KVC"}, cluster.List(30)) // M0KVC było na liście wcześniej
	watchListed([]string{"M0KVC", "HF0PAS"}, cluster.List(30))
	if s := strings.Join(got, ";"); s != "HF0PAS" {
		t.Errorf("tylko dopisany znak, raz: %q", s)
	}
	got = nil
	p, _ := dxccOf("ZL1ABC")
	huntCfg("bell", []string{p}, true)
	huntCfg("bell", []string{p}, false)
	if s := strings.Join(got, ";"); s != "ZL1ABC "+p {
		t.Errorf("kraj z dzwonkiem: %q", s)
	}
	var many []Spot
	for _, c := range []string{"A1A", "B1B", "C1C", "D1D", "E1E", "F1F"} {
		many = append(many, Spot{Call: c})
	}
	if n := len(newestSpots(many, func(s Spot) string { return s.Call })); n != watchNowMax {
		t.Errorf("naraz %d", n)
	}
}
