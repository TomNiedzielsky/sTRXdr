// SPDX-License-Identifier: GPL-3.0-only
//
// 2.1.0: okno mapy DX – położenie korespondenta: lokator (podany, z logu albo z pamięci wyszukiwań),
// a gdy brak – środek kraju z cty.dat. Moja stacja: lokator z ustawień. Bez internetu, bez płatnych map.
package main

import (
	"encoding/json"
	"math"
	"net/http"
	"regexp"
	"strings"
)

var reMapGrid = regexp.MustCompile(`^[A-R]{2}[0-9]{2}([A-X]{2})?$`)

// gridToLatLon: środek pola lokatora (4 lub 6 znaków).
func gridToLatLon(g string) (lat, lon float64, ok bool) {
	g = strings.ToUpper(strings.TrimSpace(g))
	if len(g) > 6 {
		g = g[:6]
	}
	if !reMapGrid.MatchString(g) {
		return 0, 0, false
	}
	lon = float64(g[0]-'A')*20 - 180 + float64(g[2]-'0')*2
	lat = float64(g[1]-'A')*10 - 90 + float64(g[3]-'0')
	if len(g) == 6 {
		lon += float64(g[4]-'A')/12 + 1.0/24
		lat += float64(g[5]-'A')/24 + 1.0/48
	} else {
		lon++
		lat += 0.5
	}
	return lat, lon, true
}

// bearing: azymut (0–359°) z punktu 1 do 2 po kole wielkim (krótka droga).
func bearing(lat1, lon1, lat2, lon2 float64) int {
	const r = math.Pi / 180
	dl := (lon2 - lon1) * r
	y := math.Sin(dl) * math.Cos(lat2*r)
	x := math.Cos(lat1*r)*math.Sin(lat2*r) - math.Sin(lat1*r)*math.Cos(lat2*r)*math.Cos(dl)
	return az360(math.Atan2(y, x) / r)
}

// distKm: odległość po kole wielkim (haversine).
func distKm(lat1, lon1, lat2, lon2 float64) float64 {
	r := math.Pi / 180
	dl, dn := (lat2-lat1)*r, (lon2-lon1)*r
	h := math.Pow(math.Sin(dl/2), 2) + math.Cos(lat1*r)*math.Cos(lat2*r)*math.Pow(math.Sin(dn/2), 2)
	return 2 * 6371.0088 * math.Asin(math.Min(1, math.Sqrt(h)))
}

type mapPoint struct {
	Call    string  `json:"call,omitempty"`
	Lat     float64 `json:"lat"`
	Lon     float64 `json:"lon"`
	Grid    string  `json:"grid,omitempty"`
	Src     string  `json:"src"` // grid | cty
	Country string  `json:"country,omitempty"`
}

// locateCall: lokator (parametr, log, pamięć wyszukiwań) albo kraj z cty.dat.
func locateCall(call, grid string) (mapPoint, bool) {
	call = strings.ToUpper(strings.TrimSpace(call))
	p := mapPoint{Call: call}
	if e, ok := LookupEntity(call); ok {
		p.Country = e.Name
		p.Lat, p.Lon, p.Src = e.Lat, e.Lon, "cty"
	}
	cands := []string{grid}
	if call != "" {
		for _, q := range logbook.Find(func(q QSO) bool { return q.Call == call && q.Grid != "" }) {
			cands = append(cands, q.Grid)
		}
		cands = append(cands, LookupCall(call, false).Grid)
	}
	best := ""
	for _, g := range cands {
		g = strings.ToUpper(strings.TrimSpace(g))
		if _, _, ok := gridToLatLon(g); ok && len(g) > len(best) {
			best = g
		}
	}
	if best != "" {
		p.Lat, p.Lon, _ = gridToLatLon(best)
		p.Grid, p.Src = best, "grid"
	}
	return p, p.Src != ""
}

// lookupNear: odpowiedź „lookup” + przybliżone [km, azymut] do środka kraju, gdy lokatora stacji nie znamy (wiersz pod znakiem w logu).
// Bez podpowiedzi w obrębie własnego kraju, bo kierunek na jego środek nic nie mówi.
type lookupNear struct {
	CallInfo
	Near []int `json:"near,omitempty"`
}

func withNear(ci CallInfo) lookupNear {
	out := lookupNear{CallInfo: ci}
	if _, _, ok := gridToLatLon(ci.Grid); ok {
		return out
	}
	lat, lon, ok := gridToLatLon(getConfig().Station.Grid)
	e, known := LookupEntity(ci.Call)
	if !ok || !known || strings.HasSuffix(ci.Call, "/MM") || strings.HasSuffix(ci.Call, "/AM") { // statek, samolot – nie wiadomo gdzie
		return out
	}
	if my, ok := LookupEntity(myCall()); ok && my.Name == e.Name {
		return out
	}
	out.Near = []int{int(math.Round(distKm(lat, lon, e.Lat, e.Lon))), bearing(lat, lon, e.Lat, e.Lon)}
	return out
}

func handleLocate(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	out := map[string]any{}
	if g := strings.ToUpper(strings.TrimSpace(getConfig().Station.Grid)); g != "" {
		if lat, lon, ok := gridToLatLon(g); ok {
			out["me"] = mapPoint{Call: myCall(), Lat: lat, Lon: lon, Grid: g, Src: "grid"}
		}
	}
	if c := q.Get("call"); c != "" {
		if p, ok := locateCall(cleanStr(c, 20), cleanStr(q.Get("grid"), 8)); ok {
			out["dx"] = p
			if me, ok := out["me"].(mapPoint); ok {
				out["km"] = math.Round(distKm(me.Lat, me.Lon, p.Lat, p.Lon))
				out["az"] = bearing(me.Lat, me.Lon, p.Lat, p.Lon) // rotor (web/rotor.js)
			}
		}
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(out)
}
