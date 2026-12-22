// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestWatch(t *testing.T) {
	os, on, ow := watchSend, watchNow, getConfig().Watch
	now := time.Now()
	var got []string
	watchSend = func(b []byte) {
		var m struct{ Type, C, Md string }
		json.Unmarshal(b, &m)
		got = append(got, m.Type+" "+m.C+" "+m.Md)
	}
	watchNow = func() time.Time { return now }
	watchSeen = map[string]time.Time{}
	cfgMu.Lock()
	cfg.Watch = cleanWatch([]string{" sq9tn", "3Y*", "SQ9TN", "<x>", ""})
	cfgMu.Unlock()
	defer func() {
		watchSend, watchNow = os, on
		cfgMu.Lock()
		cfg.Watch = ow
		cfgMu.Unlock()
	}()
	if l := getConfig().Watch; len(l) != 2 {
		t.Fatalf("lista: %v", l)
	}
	c := &Cluster{spots: map[string]*Spot{}}
	add := func(call string, f uint32, age time.Duration, src string) {
		c.Add(&Spot{Freq: f, Call: call, Time: now.Add(-age).UnixMilli(), Src: src})
	}
	add("SQ9TN/P", 14205000, 0, "telnet")
	add("SQ9TN/P", 14205000, 0, "hamqth")      // to samo z drugiego źródła
	add("SQ9TN/P", 14207000, 0, "telnet")      // obok, to samo pasmo
	add("3Y0K", 14010000, 0, "telnet")         // gwiazdka, CW
	add("DL1ABC", 14205000, 0, "telnet")       // spoza listy
	add("3Y0K", 21010000, time.Hour, "telnet") // stary spot
	if s := strings.Join(got, ";"); s != "alert SQ9TN/P PHONE;alert 3Y0K CW" {
		t.Errorf("%s", s)
	}
	now = now.Add(31 * time.Minute)
	add("SQ9TN/P", 14205000, 0, "telnet")
	if len(got) != 3 {
		t.Errorf("po 30 min powinno przypomnieć: %v", got)
	}
}
