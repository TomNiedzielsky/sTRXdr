// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestParseSegs(t *testing.T) {
	s := parseSegs("\n[00:00:00.000 --> 00:00:04.500]   CQ CQ\n[00:00:04.500 --> 00:00:06.000]  [BLANK_AUDIO]\n[00:01:06.000 --> 00:01:07.250]  (static)\n" +
		"[00:01:08.000 --> 00:01:09.000]  Thank you.\n[00:01:09.000 --> 00:01:10.000]  Thank you.\n[00:01:10.000 --> 00:01:11.000]  Thank you.\nsmieci\n")
	if len(s) != 3 || s[0].T != "CQ CQ" || s[0].B != 4.5 || s[2].A != 69 || s[2].B != 71 {
		t.Fatalf("%+v", s)
	}
}

func testWav(n int) []byte {
	b := make([]byte, 44+2*n)
	copy(b, "RIFF")
	copy(b[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(b[16:], 16)
	binary.LittleEndian.PutUint16(b[20:], 1)
	binary.LittleEndian.PutUint16(b[22:], 1)
	binary.LittleEndian.PutUint32(b[24:], 16000)
	binary.LittleEndian.PutUint16(b[34:], 16)
	copy(b[36:], "data")
	binary.LittleEndian.PutUint32(b[40:], uint32(2*n))
	return b
}

func TestHandleFonia(t *testing.T) {
	old, oc := foniaRunner, cluster
	cluster = &Cluster{spots: map[string]*Spot{}}
	defer func() { foniaRunner, cluster = old, oc }()
	cluster.Add(&Spot{Freq: 14205300, Call: "SQ9TN", Time: time.Now().UnixMilli(), Src: "telnet"})
	foniaRunner = func(wav []byte, model, lang string) (string, error) {
		return "[00:00:01.000 --> 00:00:03.000]  Sierra Quebec nine Tango Mike\n", nil
	}
	req := func(remote string, body []byte) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", "http://127.0.0.1:8712/api/fonia?model=base&lang=en&f=14205000", bytes.NewReader(body))
		r.RemoteAddr = remote
		w := httptest.NewRecorder()
		handleFonia(w, r)
		return w
	}
	w := req("127.0.0.1:5", testWav(1600))
	var j struct {
		Segs  []foniaSeg
		Calls []CallGuess
	}
	if err := json.Unmarshal(w.Body.Bytes(), &j); err != nil || len(j.Segs) != 1 || len(j.Calls) != 1 || j.Calls[0].Call != "SQ9TN" || j.Calls[0].Why != "cluster" {
		t.Fatalf("%v %s", err, w.Body)
	}
	if w := req("192.168.1.5:5", testWav(1600)); w.Code != 403 {
		t.Errorf("zdalnie: %d", w.Code)
	}
	if w := req("127.0.0.1:5", []byte("x")); w.Code != 400 {
		t.Errorf("zły WAV: %d", w.Code)
	}
}

func TestFoniaMark(t *testing.T) {
	oc := cluster
	cluster = &Cluster{spots: map[string]*Spot{}}
	defer func() { cluster = oc }()
	foniaMark("SQ9TN", 14205000)
	foniaMark("sq9tn", 14210000) // przestroiła się: jeden podpis
	foniaMark("QQ9AB", 14210000) // nie ma takiego kraju
	foniaMark("DL1ABC", 13000000)
	l := cluster.List(30)
	if len(l) != 1 || l[0].Freq != 14210000 || l[0].Mode != "PHONE" || l[0].Country != "Poland" {
		t.Fatalf("%+v", l)
	}
	if n := cluster.Near(14210000, foniaTol); len(n) != 0 { // własny podpis nie potwierdza sam siebie
		t.Errorf("near: %v", n)
	}
	cluster.Restart(Config{})
	defer cluster.Restart(Config{})
	if len(cluster.List(30)) != 1 {
		t.Error("zmiana źródeł Clustera skasowała podpis")
	}
	cluster.Del("SQ9TN", foniaSrc)
	if len(cluster.List(30)) != 0 {
		t.Error("✕ nie usunęło podpisu")
	}
}

func TestFoniaLive(t *testing.T) { // znak przecięty między fragmentami tłumacza; bez powtarzania
	foniaPrev.text = ""
	now := time.Now()
	names := func(g []CallGuess) string {
		var s []string
		for _, x := range g {
			s = append(s, x.Call)
		}
		return strings.Join(s, ",")
	}
	if g := names(foniaLive("CQ CQ Delta Lima one", now)); g != "" {
		t.Errorf("1: %s", g)
	}
	if g := names(foniaLive("Alfa Bravo Charlie standing by", now.Add(5*time.Second))); g != "DL1ABC" {
		t.Errorf("2: %s", g)
	}
	if g := names(foniaLive("thank you", now.Add(10*time.Second))); g != "" {
		t.Errorf("3: %s", g)
	}
	if g := names(foniaLive("Alfa Bravo Charlie", now.Add(60*time.Second))); g != "" {
		t.Errorf("4: %s", g)
	}
}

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
	add("SQ9TN", 7100000, 0, foniaSrc)         // własny podpis
	if s := strings.Join(got, ";"); s != "alert SQ9TN/P PHONE;alert 3Y0K CW" {
		t.Errorf("%s", s)
	}
	now = now.Add(31 * time.Minute)
	add("SQ9TN/P", 14205000, 0, "telnet")
	if len(got) != 3 {
		t.Errorf("po 30 min powinno przypomnieć: %v", got)
	}
}
