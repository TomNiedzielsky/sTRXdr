// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"encoding/json"
	"errors"
	"os/exec"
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
	watchSeen = map[string]bool{}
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
	now = now.Add(5 * time.Hour)
	add("SQ9TN/P", 7105000, 0, "telnet") // inne pasmo, długo później – ten sam znak już nie dzwoni
	if n := getConfig().WatchN; watchNote(getConfig().Watch, n, "SQ9TN/P") != "" {
		t.Errorf("komentarz bez wpisu: %v", n)
	}
	if len(got) != 2 {
		t.Errorf("ten sam znak ma dzwonić raz na uruchomienie programu: %v", got)
	}
}

// 3.6: komentarze do znaków i zapis listy z okna.
func TestWatchNotes(t *testing.T) {
	l := cleanWatch([]string{"3y*", "3Y0J", "SQ9TN", "sq9tn"})
	n := cleanNotes(l, map[string]string{"3Y*": "wyprawa", "3Y0J": "  Bouvet \n pilne ", "XX1X": "spoza listy", "SQ9TN": strings.Repeat("ż", 80)})
	if len(l) != 3 || len(n) != 3 || n["3Y0J"] != "Bouvet pilne" || len([]rune(n["SQ9TN"])) != watchNoteMax {
		t.Fatalf("%v %v", l, n)
	}
	if a, b, c := watchNote(l, n, "3Y0J"), watchNote(l, n, "3Y0K"), watchNote(l, n, "DL1ABC"); a != "Bouvet pilne" || b != "wyprawa" || c != "" {
		t.Errorf("%q %q %q", a, b, c)
	}
	os, oc := watchSend, getConfig()
	var msg string
	watchSend = func(b []byte) { msg = string(b) }
	watchSeen = map[string]bool{}
	cfgMu.Lock()
	cfg.Watch, cfg.WatchN = l, n
	cfgMu.Unlock()
	defer func() {
		watchSend = os
		cfgMu.Lock()
		cfg.Watch, cfg.WatchN = oc.Watch, oc.WatchN
		cfgMu.Unlock()
	}()
	watchSpot(Spot{Call: "3Y0J", Freq: 14195000, Band: "20m", Mode: "PHONE", Time: time.Now().UnixMilli()})
	if !strings.Contains(msg, `"n":"Bouvet pilne"`) || !strings.Contains(msg, `"b":"20m"`) {
		t.Errorf("wiadomość: %s", msg)
	}
	if out, err := exec.Command("node", "testdata/watch_test.js").CombinedOutput(); err != nil && !errors.Is(err, exec.ErrNotFound) {
		t.Errorf("%v %s", err, out)
	}
}
