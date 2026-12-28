// Kula DX: lokator znany z logu albo QRZ jest ważniejszy niż domowe QTH z serwisu spotów
// (zgłoszenie Tomka 28.12.2026: SP9AGB z JO90LS stał pod Katowicami zamiast obok SQ9TN w JO90MT).
package main

import (
	"encoding/json"
	"math"
	"net/http/httptest"
	"testing"
	"time"
)

func TestGlobeKnownGrid(t *testing.T) {
	saved := logbook
	logbook = &Logbook{}
	defer func() { logbook = saved }()
	logbook.qsos = []QSO{{Call: "SP9AGB", Grid: "JO90LS", T: 5}, {Call: "SP9AGB", Grid: "JO90KG", T: 1}, {Call: "SP9AGB", Grid: "JO90", T: 9}, {Call: "DL1AAA", Grid: "JO62", T: 1}}
	g := globeGrids()
	near := func(s globeSt, la, lo float64) bool { return math.Abs(s.Lat-la) < 0.02 && math.Abs(s.Lon-lo) < 0.02 }
	home, _ := globePlace("SP9AGB", &[2]float64{50.26, 18.93})
	if s := globeKnown(home, g["SP9AGB"]); !near(s, 50.77, 18.96) {
		t.Fatalf("lokator z logu ma pierwszeństwo: %+v", s)
	}
	fix := home
	fix.Fix = true
	if s := globeKnown(fix, g["SP9AGB"]); s != fix {
		t.Fatalf("park / PSK Reporter bez zmian: %+v", s)
	}
	if s := globeKnown(home, ""); s != home {
		t.Fatalf("bez lokatora bez zmian: %+v", s)
	}
	dl, _ := globePlace("DL1AAA", &[2]float64{52.4, 13.2})
	if s := globeKnown(dl, g["DL1AAA"]); s != dl {
		t.Fatalf("4 znaki nie psują dokładnego położenia: %+v", s)
	}
	apx, _ := globePlace("DL1AAA", nil)
	if s := globeKnown(apx, g["DL1AAA"]); !near(s, 52.5, 13) || s.Approx {
		t.Fatalf("4 znaki lepsze niż środek kraju: %+v", s)
	}
	// cała droga: spot z serwisu → /api/globe
	old := globe
	globe = &globeSvc{reps: map[string]globeRep{}}
	defer func() { globe = old }()
	globe.add(Spot{Call: "K1ABC", Spotter: "SP9AGB", Band: "20m", Mode: "CW", Freq: 14025000, Time: time.Now().UnixMilli(), DePos: &[2]float64{50.26, 18.93}})
	w := httptest.NewRecorder()
	handleGlobe(w, httptest.NewRequest("GET", "/api/globe?w=30", nil))
	var j struct {
		St []globeSt `json:"st"`
	}
	json.Unmarshal(w.Body.Bytes(), &j)
	for _, x := range j.St {
		if x.Call == "SP9AGB" {
			if !near(x, 50.77, 18.96) {
				t.Fatalf("na kuli: %+v", x)
			}
			return
		}
	}
	t.Fatalf("brak SP9AGB: %s", w.Body)
}
