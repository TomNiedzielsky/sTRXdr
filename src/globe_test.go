// SPDX-License-Identifier: GPL-3.0-only
// Kula DX: jeden raport na parę stacji, pasmo i kwadrans, kilku słuchaczy tej samej stacji osobno, położenie z serwisu lepsze niż środek kraju;
// dane NOAA w obu znanych formatach.
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestGlobeReports(t *testing.T) {
	old := globe
	globe = &globeSvc{reps: map[string]globeRep{}}
	t.Cleanup(func() { globe = old })
	now := time.Now().UnixMilli() / globeSlot * globeSlot // początek kwadransa
	s := func(dx, de string) Spot {
		return Spot{Call: dx, Spotter: de, Freq: 14025000, Band: "20m", Mode: "CW", Time: now}
	}
	globe.add(s("K1ABC", "SP9PG"))
	globe.add(s("K1ABC", "SP9PG")) // powtórka
	globe.add(s("K1ABC", "DL1XYZ"))
	o := s("K1ABC", "G3AAA")
	o.Time -= int64(4 * time.Hour / time.Millisecond)
	globe.add(o)                   // za stary
	globe.add(s("K1ABC", "K1ABC")) // sam siebie
	l, _ := globe.List()
	if len(l) != 2 {
		t.Fatalf("%d raportów, mają być 2: %+v", len(l), l)
	}
	if d := l[0].Dx; !d.Approx || d.Cont != "NA" || d.Lat < 42 || d.Lat > 45 || d.Lon > -70 || d.Lon < -73 {
		t.Fatalf("K1ABC ma stać w 1. okręgu USA: %+v", d)
	}
	x := s("K1ABC", "SP9PG")
	x.DxPos = &[2]float64{42.36, -71.06}
	globe.add(x)
	l, _ = globe.List()
	ok := false
	for _, r := range l {
		ok = ok || (!r.Dx.Approx && r.Dx.Lat == 42.36)
	}
	if len(l) != 2 || !ok {
		t.Fatal("dokładne położenie ma zastąpić przybliżone")
	}
	w := httptest.NewRecorder()
	handleGlobe(w, httptest.NewRequest("GET", "/api/globe", nil))
	var j struct {
		St   []globeSt `json:"st"`
		Reps [][]any   `json:"reps"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &j); err != nil || len(j.Reps) != 2 || len(j.St) != 3 {
		t.Fatalf("%v %s", err, w.Body)
	}
	o.Spotter, o.Time = "G4AAA", now-int64(time.Hour/time.Millisecond)
	globe.add(o)
	for q, n := range map[string]int{"/api/globe": 3, "/api/globe?w=30": 2} { // kreski pod pasmami biorą tylko świeże
		w = httptest.NewRecorder()
		handleGlobe(w, httptest.NewRequest("GET", q, nil))
		if json.Unmarshal(w.Body.Bytes(), &j); len(j.Reps) != n {
			t.Fatalf("%s: %d zgłoszeń, ma być %d", q, len(j.Reps), n)
		}
	}
	for i := 0; i < globeMax+900; i++ {
		globe.add(s(fmt.Sprintf("K1%c%c%c", 'A'+i%26, 'A'+i/26%26, 'A'+i/676%26), "SP9PG"))
	}
	if l, _ = globe.List(); len(l) > globeMax {
		t.Fatalf("limit: %d", len(l))
	}
}

func TestGlobeDigit(t *testing.T) {
	for c, d := range map[string]byte{"K1ABC": '1', "K1ABC/6": '6', "W6/SQ9TN": '6', "W0AIH": '0', "7K1ABC": '1', "KP": 0} {
		if g := globeDigit(c); g != d {
			t.Errorf("%s: %c, ma być %c", c, g, d)
		}
	}
}

func TestSpotholePositions(t *testing.T) {
	l, err := ParseSpothole([]byte(`[{"dx_call":"K1ABC","de_call":"SP9PG","freq":14025000,"time":1,"dx_location_good":true,"dx_location_source":"HOME QTH","dx_latitude":42.3,"dx_longitude":-71,"de_latitude":null},
	 {"dx_call":"K2ABC","de_call":"SP9PG","freq":14025000,"time":1,"dx_location_good":true,"dx_location_source":"DXCC","dx_latitude":40,"dx_longitude":-90,"de_latitude":50,"de_longitude":19}]`))
	if err != nil || len(l) != 2 || l[0].DxPos == nil || l[0].DePos != nil || l[1].DxPos != nil || l[1].DePos == nil {
		t.Fatalf("%v %+v", err, l)
	}
}

func TestSpaceWx(t *testing.T) {
	if k, err := parseKp([]byte(`[["time_tag","Kp","a"],["2026-12-27 21:00:00.000","3.33","1"],["2026-12-28 00:00:00.000","4.67","1"],["2099-01-01 00:00:00.000","9","1"]]`)); err != nil || k != 4.67 {
		t.Fatal(k, err)
	}
	if k, err := parseKp([]byte(`[{"time_tag":"2026-12-28T00:00:00","Kp":2.0}]`)); err != nil || k != 2 {
		t.Fatal(k, err)
	}
	if f, err := parseSFI([]byte(`[{"time_tag":"2026-12-27T20:00:00","frequency":2800,"flux":151},{"time_tag":"2026-12-27T21:00:00","frequency":1415,"flux":90}]`)); err != nil || f != 151 {
		t.Fatal(f, err)
	}
	if _, err := parseKp([]byte(`[]`)); err == nil {
		t.Fatal("puste dane mają dać błąd, nie zero")
	}
	var b strings.Builder
	for lon := 0; lon < 360; lon++ {
		for lat := -90; lat <= 90; lat++ {
			v := 0
			if lat == 65 && lon == 20 {
				v = 77
			}
			fmt.Fprintf(&b, ",[%d,%d,%d]", lon, lat, v)
		}
	}
	js := `{"Observation Time":"x","coordinates":[` + b.String()[1:] + `]}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "ovation") {
			w.Write([]byte(js))
		} else if strings.Contains(r.URL.Path, "k-index") {
			w.Write([]byte(`[{"time_tag":"2026-12-28T00:00:00","Kp":5}]`))
		} else {
			w.WriteHeader(500)
		}
	}))
	defer srv.Close()
	old := noaaBase
	noaaBase = srv.URL
	defer func() { noaaBase = old }()
	s := &spaceWxSvc{in: wxInfo{Kp: -1}}
	s.fetch(false)
	if i := s.info(); i.Kp != 5 || i.Aurora != 0 || !s.nextAu.IsZero() {
		t.Fatalf("kolory pod pasmami nie pobierają zorzy: %+v", i)
	}
	s.fetch(true)
	if i := s.info(); i.Kp != 5 || i.SFI != 0 || i.Aurora == 0 || i.Err == "" || s.aurora[(65+90)*360+20] != 77 {
		t.Fatalf("%+v", i)
	}
}
