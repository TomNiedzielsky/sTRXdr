// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"encoding/json"
	"math"
	"net/http/httptest"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// Kula LOG: lokator z łączności, potem znany skądinąd, na końcu znak albo kraj (decyzja Tomka 1.01.2027).
func TestGlobeLogPlace(t *testing.T) {
	near := func(s glogSt, la, lo, d float64) bool { return math.Abs(s.Lat-la) < d && math.Abs(s.Lon-lo) < d }
	if s, ok := glogPlace(QSO{Call: "DL1AAA", Grid: "JO62qm"}, "JN58"); !ok || s.Approx || !near(s, 52.52, 13.38, 0.05) {
		t.Errorf("lokator z łączności: %+v", s)
	}
	if s, ok := glogPlace(QSO{Call: "DL1AAA", Grid: "śmieci"}, "JN58"); !ok || s.Approx || !near(s, 48.5, 11, 0.01) {
		t.Errorf("lokator znany skądinąd: %+v", s)
	}
	if s, ok := glogPlace(QSO{Call: "DL1AAA"}, ""); !ok || !s.Approx || s.D != "DL" || !near(s, 51, 10, 2) {
		t.Errorf("po znaku: %+v", s)
	}
	// dawna wyprawa: kraj z numeru DXCC (Bouvet), nie ze znaku (Antarktyda)
	if s, ok := glogPlace(QSO{Call: "3Y0J", DXCC: 24}, ""); !ok || !s.Approx || s.D != "3Y/b" || !near(s, -54.4, 3.4, 2) {
		t.Errorf("po kraju: %+v", s)
	}
	if s, ok := glogPlace(QSO{Call: "SP9AAA/MM"}, ""); ok {
		t.Errorf("statek bez lokatora nie ma miejsca: %+v", s)
	}
	if s, ok := glogPlace(QSO{Call: "SP9AAA/MM", Grid: "IO20"}, ""); !ok || s.D != "" || s.Approx {
		t.Errorf("statek z lokatorem: %+v", s)
	}
	// zły lokator w logu (log SP7GRV): znak wpisany w pole lokatora, lokator operatora zamiast wyprawy; prawdziwe krańce krajów zostają
	if s, _ := glogPlace(QSO{Call: "RC18SA", DXCC: 54, Grid: "RC18SA"}, ""); !s.Approx || s.Lat < 40 {
		t.Errorf("znak w polu lokatora: %+v", s)
	}
	if s, _ := glogPlace(QSO{Call: "PJ5/SP9FOW", DXCC: 519, Grid: "JO90"}, ""); !s.Approx || s.Lat > 20 {
		t.Errorf("lokator z innego kontynentu: %+v", s)
	}
	for c, g := range map[string]string{"KL7AA": "BP51", "UA0KAA": "AP86", "VY1AA": "CP20", "RI1ANC": "OB31", "W6AA": "CM87", "VK6AA": "OF78"} {
		if s, _ := glogPlace(QSO{Call: c, Grid: g}, ""); s.Approx {
			t.Errorf("%s z %s odrzucony: %+v", c, g, s)
		}
	}
	// każdy kraj z listy DXCC ma miejsce na kuli
	for n, p := range dxccByNum() {
		if e, ok := dxccEntities()[p]; !ok || e.Lat == 0 && e.Lon == 0 {
			t.Errorf("DXCC %d (%s) bez położenia", n, p)
		}
	}
}

func TestGlobeLogHandler(t *testing.T) {
	logbook.mu.Lock()
	old := logbook.qsos
	now := time.Now().UnixMilli()
	logbook.qsos = []QSO{
		{ID: 1, T: now, Call: "K1ABC", Freq: 14025000, Mode: "CW", Grid: "FN42"},
		{ID: 2, T: now, Call: "K1ABC", Freq: 7074000, Mode: "FT8"},               // ten sam punkt, lokator z pierwszej łączności
		{ID: 3, T: now, Call: "K1ABC", Freq: 7074000, Mode: "FT8", Grid: "EM12"}, // ta sama stacja z innego miejsca
		{ID: 4, T: now, Call: "SP9AAA/MM", Band: "20m", Mode: "SSB"},
	}
	logbook.mu.Unlock()
	defer func() { logbook.mu.Lock(); logbook.qsos = old; logbook.mu.Unlock() }()
	get := func(q string) (j struct {
		V    string
		Same bool
		St   []glogSt
		Q    [][5]any
		Bad  int
	}) {
		w := httptest.NewRecorder()
		handleGlobeLog(w, httptest.NewRequest("GET", "/api/globe/log"+q, nil))
		if err := json.Unmarshal(w.Body.Bytes(), &j); err != nil {
			t.Fatal(err)
		}
		return
	}
	j := get("")
	if len(j.St) != 2 || len(j.Q) != 3 || j.Bad != 1 || j.Q[0][0] != j.Q[1][0] || j.Q[1][1] != "40m" || j.Q[1][2] != "DIGI" || j.Q[1][3] != "FT8" || j.St[0].D != "K" {
		t.Fatalf("odpowiedź: %+v", j)
	}
	// karta QSL: miejsce i lokator jednej łączności
	for id, want := range map[string]string{"3": `"grid":"EM12"`, "1": `"grid":"FN42"`, "4": "{"} {
		w := httptest.NewRecorder()
		handleGlobeQSO(w, httptest.NewRequest("GET", "/api/globe/qso?id="+id, nil))
		if b := w.Body.String(); w.Code != 200 || !strings.Contains(b, want) || (id == "4") == strings.Contains(b, `"dx"`) {
			t.Errorf("karta %s: %d %s", id, w.Code, b)
		}
	}
	w := httptest.NewRecorder()
	handleGlobeQSO(w, httptest.NewRequest("GET", "/api/globe/qso?id=99", nil))
	if w.Code != 404 {
		t.Error("nieznana łączność:", w.Code)
	}
	if s := get("?v=" + j.V); !s.Same || len(s.Q) != 0 {
		t.Errorf("bez zmian w logu ma iść sama wersja: %+v", s)
	}
}

func TestGlobeLogJS(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("brak node")
	}
	for _, f := range []string{"globelog", "qslcard"} {
		if out, err := exec.Command(node, "testdata/"+f+"_test.js").CombinedOutput(); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
	}
}
