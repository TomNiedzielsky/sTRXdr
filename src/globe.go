// SPDX-License-Identifier: GPL-3.0-only
// Kula DX z doradcą pasm (3.6, prośba Tomka 28.12): dane dla okna web/globe.html – kto kogo słyszy na świecie w ostatnich 3 godzinach.
// Źródło: spoty klastra (hak w cluster.Add), a dla mojego znaku także PSK Reporter / RBN (pskr.go). Spot to zgłoszenie „słyszę”, nie potwierdzona łączność.
// Położenie: z serwisu Spothole, z lokatora, a gdy ich brak – środek kraju albo okręgu (stacja oznaczona jako przybliżona).
// Dane o Słońcu i zorzy: spacewx.go. Test: globe_test.go.
package main

import (
	"encoding/json"
	"hash/fnv"
	"math"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	globeKeep = 3 * time.Hour
	globeMax  = 6000
	globeSlot = 15 * 60_000 // ms: ta sama para na tym samym paśmie liczy się raz na kwadrans
)

// globeSt: stacja na kuli.
type globeSt struct {
	Call   string  `json:"c"`
	Lat    float64 `json:"la"`
	Lon    float64 `json:"lo"`
	Cont   string  `json:"k,omitempty"`
	Name   string  `json:"n,omitempty"`
	Approx bool    `json:"x,omitempty"` // położenie przybliżone (kraj / okręg)
	Fix    bool    `json:"-"`           // miejsce tej pracy podane przez stację (park, PSK Reporter) – lokator z logu go nie zmienia
}

// globeRep: Dx nadaje, De odbiera.
type globeRep struct {
	Dx, De globeSt
	F      uint32
	Mode   string
	Band   string
	T      int64
}

type globeSvc struct {
	mu   sync.Mutex
	reps map[string]globeRep
	ver  uint64
}

var globe = &globeSvc{reps: map[string]globeRep{}}

func (g *globeSvc) add(s Spot) {
	if s.Band == "" || s.Call == s.Spotter {
		return
	}
	if s.Time < time.Now().Add(-globeKeep).UnixMilli() {
		return
	}
	k := s.Call + "|" + s.Spotter + "|" + s.Band + "|" + strconv.FormatInt(s.Time/globeSlot, 10)
	g.mu.Lock()
	old, have := g.reps[k]
	g.mu.Unlock()
	if have && (s.DxPos == nil || !old.Dx.Approx) && (s.DePos == nil || !old.De.Approx) {
		return // to samo zgłoszenie z innego źródła, bez lepszego położenia
	}
	dx, ok1 := globePlace(s.Call, s.DxPos)
	de, ok2 := globePlace(s.Spotter, s.DePos)
	if !ok1 || !ok2 {
		return
	}
	dx.Fix = s.DxPos != nil && !s.DxHome
	g.mu.Lock()
	defer g.mu.Unlock()
	g.reps[k] = globeRep{Dx: dx, De: de, F: s.Freq, Mode: s.Mode, Band: s.Band, T: s.Time}
	g.ver++
	if len(g.reps) > globeMax+500 {
		g.pruneLocked()
	}
}

func (g *globeSvc) pruneLocked() {
	lim := time.Now().Add(-globeKeep).UnixMilli()
	ks := make([]string, 0, len(g.reps))
	for k, r := range g.reps {
		if r.T < lim {
			delete(g.reps, k)
		} else {
			ks = append(ks, k)
		}
	}
	if len(ks) > globeMax {
		sort.Slice(ks, func(i, j int) bool { return g.reps[ks[i]].T < g.reps[ks[j]].T })
		for _, k := range ks[:len(ks)-globeMax] {
			delete(g.reps, k)
		}
	}
}

// List: zgłoszenia od najnowszych.
func (g *globeSvc) List() ([]globeRep, uint64) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.pruneLocked()
	out := make([]globeRep, 0, len(g.reps))
	for _, r := range g.reps {
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].T != out[j].T {
			return out[i].T > out[j].T
		}
		return out[i].Dx.Call+out[i].De.Call < out[j].Dx.Call+out[j].De.Call
	})
	return out, g.ver
}

// Okręgi dużych krajów (cyfra w znaku → środek okręgu). Bez tego wszystkie stacje np. z USA stałyby w jednym punkcie.
var globeDistricts = map[string]map[byte][2]float64{
	"United States":  {'1': {43.5, -71.5}, '2': {42.5, -75}, '3': {40.3, -77}, '4': {34.5, -83}, '5': {32.5, -96}, '6': {36.5, -119.5}, '7': {44.5, -115}, '8': {40.5, -82.5}, '9': {41.5, -88.5}, '0': {41.5, -97.5}},
	"Canada":         {'1': {45.5, -63.5}, '2': {47, -72}, '3': {45, -79.5}, '4': {50.5, -97.5}, '5': {51.5, -105.5}, '6': {52.5, -113.8}, '7': {50, -122}, '8': {63, -115}, '9': {46.3, -66.3}},
	"Australia":      {'1': {-35.3, 149.1}, '2': {-33, 149}, '3': {-37, 144.8}, '4': {-25, 150.5}, '5': {-33.8, 138.4}, '6': {-31.5, 117}, '7': {-42.3, 147}, '8': {-14, 132}},
	"Japan":          {'1': {35.8, 139.6}, '2': {35.1, 137.2}, '3': {34.7, 135.4}, '4': {34.5, 133}, '5': {33.7, 133.5}, '6': {32.6, 130.8}, '7': {39, 140.7}, '8': {43.2, 142.5}, '9': {36.5, 136.8}, '0': {37, 138.4}},
	"Brazil":         {'1': {-22.5, -43}, '2': {-22.5, -48.5}, '3': {-29.7, -53}, '4': {-19, -44.5}, '5': {-26, -50.5}, '6': {-12.5, -41}, '7': {-7.5, -37}, '8': {-3.5, -52}, '9': {-15, -56}},
	"China":          {'1': {39.9, 116.4}, '2': {44.5, 126}, '3': {38.5, 115}, '4': {34, 118}, '5': {28.5, 119}, '6': {31, 114}, '7': {24.5, 111}, '8': {29.5, 104.5}, '9': {36, 103}, '0': {42.5, 87}},
	"Asiatic Russia": {'8': {56, 62}, '9': {55.5, 70}, '0': {54, 110}},
}

// globeDigit: cyfra okręgu – ostatnia cyfra przedrostka znaku bez dodatków po „/” („K1ABC/6” = okręg 6).
func globeDigit(call string) byte {
	base, suf, _ := strings.Cut(call, "/")
	if len(suf) == 1 && suf[0] >= '0' && suf[0] <= '9' {
		return suf[0]
	}
	if len(suf) > len(base) { // „W6/SQ9TN”
		return globeLast(base)
	}
	for i := 1; i < len(base); i++ {
		if base[i] >= '0' && base[i] <= '9' {
			return base[i]
		}
	}
	return 0
}

func globeLast(s string) byte {
	if s != "" && s[len(s)-1] >= '0' && s[len(s)-1] <= '9' {
		return s[len(s)-1]
	}
	return 0
}

// globePlace: położenie stacji. Przybliżone rozsuwamy o ułamek stopnia według znaku (zawsze tak samo), żeby punkty nie leżały jeden na drugim.
func globePlace(call string, pos *[2]float64) (globeSt, bool) {
	call = strings.ToUpper(strings.TrimSpace(call))
	s := globeSt{Call: call}
	e, ok := LookupEntity(call)
	if ok {
		s.Cont, s.Name = e.Cont, e.Name
	}
	if pos != nil {
		s.Lat, s.Lon = round2(pos[0]), round2(pos[1])
		return s, true
	}
	if !ok {
		return s, false
	}
	return s.near(e), true
}

// near: położenie przybliżone – środek kraju albo okręgu, rozsunięty według znaku.
func (s globeSt) near(e Entity) globeSt {
	s.Lat, s.Lon, s.Approx = e.Lat, e.Lon, true
	if p, ok := globeDistricts[e.Name][globeDigit(s.Call)]; ok {
		s.Lat, s.Lon = p[0], p[1]
	}
	h := fnv.New32a()
	h.Write([]byte(s.Call))
	v := h.Sum32()
	s.Lat = round2(math.Max(-89, math.Min(89, s.Lat+(float64(v&0xffff)/65535-0.5)*1.2)))
	s.Lon = round2(s.Lon + (float64(v>>16)/65535-0.5)*1.2)
	return s
}

func round2(x float64) float64 { return math.Round(x*100) / 100 }

// globeMine: zgłoszenia mojego znaku z PSK Reporter / RBN (kto mnie słyszy).
func globeMine(me globeSt) []globeRep {
	var out []globeRep
	for _, h := range pskr.List() {
		var pos *[2]float64
		if la, lo, ok := gridToLatLon(h.Grid); ok {
			pos = &[2]float64{la, lo}
		}
		if de, ok := globePlace(h.Rx, pos); ok {
			de.Fix = len(h.Grid) >= 6
			out = append(out, globeRep{Dx: me, De: de, F: h.Freq, Mode: ModeOf(float64(h.Freq)/1000, "", h.Mode), Band: h.Band, T: h.T})
		}
	}
	return out
}

// globeGrids: lokatory, które program już zna: z logu (najnowsza łączność) i z pobranych danych QRZ / HamQTH.
func globeGrids() map[string]string {
	m, at := map[string]string{}, map[string]int64{}
	for _, q := range logbook.List() {
		if g := strings.TrimSpace(q.Grid); len(g) >= 4 && (m[q.Call] == "" || len(g) > len(m[q.Call]) || len(g) == len(m[q.Call]) && q.T > at[q.Call]) {
			m[q.Call], at[q.Call] = g, q.T
		}
	}
	lk.mu.Lock()
	defer lk.mu.Unlock()
	for c, i := range lk.cache {
		if len(i.Grid) >= 6 {
			m[c] = i.Grid
		}
	}
	return m
}

// globeKnown: serwisy spotów miewają nieaktualne domowe QTH – lokator, który znamy sami, jest ważniejszy (4 znaki tylko zamiast przybliżenia).
func globeKnown(s globeSt, grid string) globeSt {
	if la, lo, ok := gridToLatLon(grid); ok && !s.Fix && (len(grid) >= 6 || s.Approx) {
		s.Lat, s.Lon, s.Approx = round2(la), round2(lo), false
	}
	return s
}

// handleGlobe: GET /api/globe; ?w=<minuty> = tylko świeże zgłoszenia, bez zorzy (kolory pod pasmami, web/bandprop.js). Stacje w tablicy, zgłoszenia jako [nadaje, odbiera, pasmo, emisja, Hz, sekundy].
func handleGlobe(w http.ResponseWriter, r *http.Request) {
	win, _ := strconv.Atoi(r.URL.Query().Get("w"))
	spaceWx.touch(win == 0)
	reps, ver := globe.List()
	cf := getConfig()
	me, hasMe := globeSt{Call: myCall()}, false
	if la, lo, ok := gridToLatLon(cf.Station.Grid); ok {
		me.Lat, me.Lon, hasMe = la, lo, true
		if e, ok := LookupEntity(me.Call); ok {
			me.Cont, me.Name = e.Cont, e.Name
		}
		reps = append(globeMine(me), reps...)
	}
	idx, known := map[string]int{}, globeGrids()
	sts := []globeSt{}
	id := func(s globeSt) int {
		if hasMe && sameCall(s.Call, me.Call) {
			s = me
		} else {
			s = globeKnown(s, known[s.Call])
			if s.Approx {
				s = globeKnown(s, grids.get(s.Call))
			}
		}
		i, ok := idx[s.Call]
		if !ok {
			i = len(sts)
			idx[s.Call] = i
			sts = append(sts, s)
		} else if sts[i].Approx && !s.Approx {
			sts[i] = s
		}
		return i
	}
	out := make([][6]any, 0, len(reps))
	for _, x := range reps {
		if win > 0 && x.T < time.Now().Add(-time.Duration(win)*time.Minute).UnixMilli() {
			continue
		}
		out = append(out, [6]any{id(x.Dx), id(x.De), x.Band, x.Mode, x.F, x.T / 1000})
	}
	m := map[string]any{"v": ver, "now": time.Now().Unix(), "st": sts, "reps": out, "wx": spaceWx.info(), "offline": cf.Net.Offline, "src": cluster.State().Srcs}
	if hasMe {
		m["me"] = me
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(m)
}
