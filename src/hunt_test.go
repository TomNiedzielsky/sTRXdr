// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"encoding/json"
	"net/http/httptest"
	"os/exec"
	"slices"
	"strings"
	"testing"
	"time"
)

// huntSetup: czysty log i ustawienia polowania, po teście wszystko wraca.
func huntSetup(t *testing.T, qs []QSO) *[]string {
	oc, os, on := getConfig(), watchSend, watchNow
	logbook.mu.Lock()
	oq := logbook.qsos
	logbook.qsos = qs
	logbook.ver.Add(1)
	logbook.mu.Unlock()
	var got []string
	watchSend = func(b []byte) {
		var m struct {
			C, K, X string
			Nw      bool
		}
		json.Unmarshal(b, &m)
		s := m.C + " " + m.X
		if m.Nw {
			s += " nowy"
		}
		got = append(got, s)
	}
	cfgMu.Lock()
	cfg.Watch, cfg.Hunt = nil, HuntConf{}
	cfgMu.Unlock()
	hunt.mu.Lock()
	hunt.seen = nil
	hunt.mu.Unlock()
	watchSeen = map[string]bool{}
	t.Cleanup(func() {
		watchSend, watchNow = os, on
		logbook.mu.Lock()
		logbook.qsos = oq
		logbook.ver.Add(1)
		logbook.mu.Unlock()
		cfgMu.Lock()
		cfg.Watch, cfg.Hunt = oc.Watch, oc.Hunt
		cfgMu.Unlock()
	})
	return &got
}

func setHunt(h HuntConf) { cfgMu.Lock(); cfg.Hunt = h; cfgMu.Unlock() }

func TestDxccList(t *testing.T) {
	if n := len(dxccNames()); n != 340 {
		t.Errorf("lista DXCC ma 340 pozycji, jest %d", n)
	}
	for call, want := range map[string]string{"SQ9TN": "SP", "EA8ABC": "EA8", "EA6XX": "EA6", "IT9ABC": "I", "IS0FVE": "IS", "IK2ABC": "I", "TA1ABC": "TA",
		"DL/SQ9TN": "DL", "SQ9TN/P": "SP", "SQ9TN/MM": "", "KH6ABC": "KH6", "UA9ABC": "UA9", "4U1UN": "4U1U", "QQQ": ""} {
		if p, _ := dxccOf(call); p != want {
			t.Errorf("%s: %q, ma być %q", call, p, want)
		}
	}
}

func TestHunt(t *testing.T) {
	got := huntSetup(t, nil)
	now := time.Now()
	watchNow = func() time.Time { return now }
	spot := func(call string) {
		huntSpot(Spot{Call: call, Freq: 14195000, Band: "20m", Time: now.UnixMilli()}, getConfig().Hunt)
	}
	take := func() string { s := strings.Join(*got, ";"); *got = nil; return s }

	spot("EA8ABC")
	if s := take(); s != "" {
		t.Errorf("wyłączone, a dzwoni: %s", s)
	}
	setHunt(HuntConf{}.set("on", nil, true))
	spot("EA8ABC")
	if s := take(); s != "" {
		t.Errorf("pusty log – przełącznik ma milczeć: %s", s)
	}
	if _, err := logbook.Add(QSO{Call: "EA1ABC", Freq: 14200000, Mode: "USB", Band: "20m"}); err != nil {
		t.Fatal(err)
	}
	spot("EA3XYZ") // Hiszpania zrobiona
	spot("EA8ABC") // Kanary nie
	spot("EA8XYZ") // ten sam kraj, zaraz potem
	spot("SQ9TN/MM")
	if s := take(); s != "EA8ABC EA8 nowy" {
		t.Errorf("brakujące: %q", s)
	}
	now = now.Add(11 * time.Minute)
	spot("EA8ABC") // ten sam znak: do końca sesji cisza
	spot("EA8XYZ") // inna stacja z brakującego kraju
	if s := take(); s != "EA8XYZ EA8 nowy" {
		t.Errorf("po przerwie: %q", s)
	}
	now = now.Add(61 * time.Minute)
	if _, err := logbook.Add(QSO{Call: "EA8ABC", Freq: 14200000, Mode: "USB", Band: "20m"}); err != nil {
		t.Fatal(err)
	}
	spot("EA8XYZ")
	if s := take(); s != "" {
		t.Errorf("po łączności kraj znika z polowania: %s", s)
	}
	// wskazany kraj, choć zrobiony; po nowej łączności koniec
	setHunt(HuntConf{}.set("bell", []string{"EA", "XXX"}, true))
	if b := getConfig().Hunt.Bell; len(b) != 1 || b["EA"] != 1 {
		t.Errorf("wskazane: %v", b)
	}
	spot("EA3XYZ")
	if s := take(); s != "EA3XYZ EA" {
		t.Errorf("wskazany: %q", s)
	}
	now = now.Add(61 * time.Minute)
	logbook.Add(QSO{Call: "EA5ABC", Freq: 7100000, Mode: "LSB", Band: "40m"})
	spot("EA3XYZ")
	if s := take(); s != "" {
		t.Errorf("po nowej łączności: %q", s)
	}
	// ręczne poprawki
	h := HuntConf{On: true}.set("done", []string{"EA8"}, false).set("done", []string{"JA"}, true)
	setHunt(h)
	spot("EA8ZZ")
	spot("JA1ABC")
	if s := take(); s != "EA8ZZ EA8 nowy" {
		t.Errorf("ręczne: %q", s)
	}
	if h = h.set("done", []string{"EA8"}, true); len(h.Mark) != 1 {
		t.Errorf("poprawka zgodna z logiem ma zniknąć: %v", h.Mark)
	}
	// znak z listy znaków ma swoje powiadomienie, nie dwa
	cfgMu.Lock()
	cfg.Watch, cfg.Hunt = []string{"VK9*"}, HuntConf{On: true}
	cfgMu.Unlock()
	watchSeen = map[string]bool{}
	watchSpot(Spot{Call: "VK9XX", Freq: 14195000, Time: now.UnixMilli()})
	if len(*got) != 1 {
		t.Errorf("znak z listy i nowy kraj: %v", *got)
	}
	w := httptest.NewRecorder()
	handleHunt(w, httptest.NewRequest("GET", "/api/hunt", nil))
	var j struct {
		Names map[string]string
		Wk    map[string]huntWk
		Done  []string
	}
	json.Unmarshal(w.Body.Bytes(), &j)
	slices.Sort(j.Wk["EA"].Bands) // łączności z tej samej milisekundy: kolejność w logu dowolna
	if len(j.Names) != 340 || strings.Join(j.Done, ",") != "EA,EA8" || j.Wk["EA"].N != 2 || strings.Join(j.Wk["EA"].Bands, ",") != "20m,40m" {
		t.Errorf("%v %v", j.Done, j.Wk)
	}
}

// Wybór emisji (Tomek 29.12): odznaczona milczy i nie zużywa przerwy, jedna emisja zawsze zostaje.
func TestHuntModes(t *testing.T) {
	got := huntSetup(t, []QSO{{Call: "EA1ABC", Freq: 14200000, Mode: "USB", Band: "20m"}})
	spot := func(call, md string) string {
		*got = nil
		huntSpot(Spot{Call: call, Freq: 14195000, Mode: md, Band: "20m"}, getConfig().Hunt)
		return strings.Join(*got, ";")
	}
	h := HuntConf{On: true}.set("mode", []string{"CW"}, false).set("mode", []string{"DIGI"}, false)
	setHunt(h)
	if s := spot("EA8ABC", "CW") + spot("EA8ABC", "DIGI"); s != "" {
		t.Errorf("odznaczone emisje dzwonią: %s", s)
	}
	if s := spot("EA8ABC", "PHONE"); s != "EA8ABC EA8 nowy" {
		t.Errorf("fonia po odznaczonym CW: %q", s)
	}
	if s := spot("JA1ABC", ""); s == "" {
		t.Error("spot o nieznanej emisji ma przejść")
	}
	if h = h.set("mode", []string{"PHONE"}, false); len(h.Off) != 2 {
		t.Errorf("ostatnia emisja ma zostać: %v", h.Off)
	}
	if h = h.set("mode", []string{"CW"}, true).set("mode", []string{"DIGI"}, true); len(h.Off) != 0 || !h.On {
		t.Errorf("wszystkie z powrotem: %+v", h)
	}
	w := httptest.NewRecorder()
	handleHunt(w, httptest.NewRequest("GET", "/api/hunt", nil))
	if !strings.Contains(w.Body.String(), `"off":["CW","DIGI"]`) {
		t.Error("okno nie dostaje wyboru emisji")
	}
}

func TestHuntJS(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("brak node")
	}
	if out, err := exec.Command("node", "testdata/hunt_test.js").CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
}
