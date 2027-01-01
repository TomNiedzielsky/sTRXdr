// SPDX-License-Identifier: GPL-3.0-only
// Polowanie na kraje DXCC (3.6, pomysł Tomka 28.12.2026): co już zrobione (liczone z logu, log nie jest zmieniany),
// czego brakuje i powiadomienie, gdy taka stacja pojawi się w Clusterze. Kraj = prefiks z cty.dat, np. „EA8”.
// Znaki z listy (osobne powiadomienie): watch.go. Okno: web/huntwin.js, nazwy krajów: web/huntdx.js. Testy: hunt_test.go.
// Polecenie huntCfg: value = on | bell | done | mode; ps = kraje (mode: emisje), on = włącz/wyłącz. Odczyt: GET /api/hunt.
package main

import (
	"encoding/json"
	"log"
	"maps"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"
)

// HuntConf: tylko wybory użytkownika; zrobione kraje wynikają z logu.
type HuntConf struct {
	On   bool            `json:"on,omitempty"`   // powiadamiaj o wszystkich brakujących
	Bell map[string]int  `json:"bell,omitempty"` // wskazane kraje → liczba łączności w chwili wskazania (nowa łączność = koniec polowania)
	Mark map[string]bool `json:"mark,omitempty"` // ręczna poprawka: true = zrobiony, false = brakuje
	Off  []string        `json:"off,omitempty"`  // emisje bez powiadomień; puste = wszystkie
}

var huntModes = []string{"PHONE", "CW", "DIGI"} // jak Spot.Mode; spot o nieznanej emisji przechodzi zawsze

type huntWk struct {
	N     int      `json:"n"`
	Bands []string `json:"b"`
}

const huntGap = 10 * time.Minute // przerwa między różnymi stacjami z tego samego kraju (ten sam znak: watchOnce)

// obszary z cty.dat, które w DXCC należą do innego kraju (gwiazdka w pliku)
var dxccParent = map[string]string{"IG9": "I", "IT9": "I", "4U1V": "OE", "GM/s": "GM", "JW/b": "JW", "TA1": "TA"}

// dxccOf: kraj DXCC znaku; "" = nieznany albo stacja na morzu lub w powietrzu (/MM, /AM – nie liczy się do żadnego).
func dxccOf(call string) (string, string) {
	call = strings.ToUpper(strings.TrimSpace(call))
	if strings.HasSuffix(call, "/MM") || strings.HasSuffix(call, "/AM") {
		return "", ""
	}
	e, ok := LookupEntity(call)
	if !ok {
		return "", ""
	}
	if p := dxccParent[e.Pfx]; p != "" {
		return p, dxccNames()[p]
	}
	return e.Pfx, e.Name
}

// dxccNames: prefiks → angielska nazwa, wszystkie pozycje listy DXCC.
var dxccNames = sync.OnceValue(func() map[string]string {
	cty.once.Do(ctyLoad)
	out := map[string]string{}
	for _, m := range cty.pfx {
		if dxccParent[m.e.Pfx] == "" {
			out[m.e.Pfx] = m.e.Name
		}
	}
	for _, m := range cty.exact { // np. 4U1U i wyspy bez własnego prefiksu
		if dxccParent[m.e.Pfx] == "" {
			out[m.e.Pfx] = m.e.Name
		}
	}
	return out
})

var hunt struct {
	mu   sync.Mutex
	ok   bool
	ver  uint64
	wk   map[string]huntWk
	seen map[string]time.Time
}

// huntWorked: zrobione kraje z logu; liczone od nowa tylko po zmianie logu.
func huntWorked() map[string]huntWk {
	hunt.mu.Lock()
	defer hunt.mu.Unlock()
	v := logbook.Ver()
	if hunt.ok && hunt.ver == v {
		return hunt.wk
	}
	wk := map[string]huntWk{}
	for _, q := range logbook.List() {
		p := qsoDXCC(q)
		if p == "" {
			continue
		}
		w := wk[p]
		w.N++
		if b := qsoBand(q); b != "" && !slices.Contains(w.Bands, b) {
			w.Bands = append(slices.Clip(w.Bands), b)
		}
		wk[p] = w
	}
	hunt.ok, hunt.ver, hunt.wk = true, v, wk
	return wk
}

func (h HuntConf) done(wk map[string]huntWk, p string) bool {
	if m, ok := h.Mark[p]; ok {
		return m
	}
	return wk[p].N > 0
}

// wants: czy powiadamiać o tym kraju; nw = kraju jeszcze nie ma.
func (h HuntConf) wants(p string) (want, nw bool) {
	if p == "" || !h.On && len(h.Bell) == 0 {
		return false, false
	}
	wk := huntWorked()
	nw = !h.done(wk, p)
	if n, ok := h.Bell[p]; ok && wk[p].N <= n {
		return true, nw
	}
	// bez logu brakuje wszystkiego – wtedy przełącznik „brakujące” milczy
	return h.On && nw && (len(wk) > 0 || len(h.Mark) > 0), nw
}

// huntSpot: nowy spot z Clustera, którego nie ma na liście znaków (watchSpot).
func huntSpot(s Spot, h HuntConf) {
	if slices.Contains(h.Off, s.Mode) {
		return
	}
	p, name := dxccOf(s.Call)
	want, nw := h.wants(p)
	if !want {
		return
	}
	now := watchNow()
	hunt.mu.Lock()
	t, had := hunt.seen[p]
	if had && now.Sub(t) < huntGap || !watchOnce(s.Call) { // pominięta w przerwie zadzwoni przy następnym spocie
		hunt.mu.Unlock()
		return
	}
	if hunt.seen == nil {
		hunt.seen = map[string]time.Time{}
	}
	hunt.seen[p] = now
	hunt.mu.Unlock()
	watchSend(jsonMsg(map[string]any{"type": "alert", "c": s.Call, "f": s.Freq, "md": s.Mode, "b": s.Band, "x": p, "k": name, "nw": nw}))
	log.Printf("polowanie: powiadomienie %s %d Hz (%s)", s.Call, s.Freq, name)
}

// set: jedna zmiana z okna; zwraca nowe ustawienia (mapy zawsze kopiowane – inni czytają stare bez blokady).
func (h HuntConf) set(what string, ps []string, on bool) HuntConf {
	h.Bell, h.Mark = maps.Clone(h.Bell), maps.Clone(h.Mark)
	if h.Bell == nil {
		h.Bell = map[string]int{}
	}
	if h.Mark == nil {
		h.Mark = map[string]bool{}
	}
	if what == "on" {
		h.On = on
		return h
	}
	if what == "mode" {
		off := []string{}
		for _, m := range huntModes {
			if x := slices.Contains(h.Off, m); slices.Contains(ps, m) && !on || !slices.Contains(ps, m) && x {
				off = append(off, m)
			}
		}
		if len(off) < len(huntModes) { // choć jedna emisja musi zostać
			h.Off = off
		}
		return h
	}
	wk, names := huntWorked(), dxccNames()
	for _, p := range ps {
		if names[p] == "" {
			continue
		}
		switch what {
		case "bell":
			delete(h.Bell, p)
			if on {
				h.Bell[p] = wk[p].N
			}
		case "done":
			delete(h.Mark, p)
			if on != (wk[p].N > 0) { // poprawka tylko wtedy, gdy log mówi co innego
				h.Mark[p] = on
			}
		}
	}
	return h
}

func huntCfg(what string, ps []string, on bool) {
	setConfig(func(cc *Config) { cc.Hunt = cc.Hunt.set(what, ps, on) })
	clients.Broadcast(jsonMsg(map[string]any{"type": "hunt"}))
	if what == "bell" && on { // kraj już jest w Clusterze – powiedz od razu, jak przy znakach (watchListed)
		cf := getConfig()
		for _, s := range newestSpots(cluster.List(cf.Cluster.MaxAge), func(s Spot) string {
			if p, _ := dxccOf(s.Call); slices.Contains(ps, p) {
				return p
			}
			return ""
		}) {
			huntSpot(s, cf.Hunt)
		}
	}
}

// handleHunt: stan dla okna „Polowanie”.
func handleHunt(w http.ResponseWriter, r *http.Request) {
	h, wk, names := getConfig().Hunt, huntWorked(), dxccNames()
	bell, done := []string{}, []string{}
	for p := range names {
		if n, ok := h.Bell[p]; ok && wk[p].N <= n {
			bell = append(bell, p)
		}
		if h.done(wk, p) {
			done = append(done, p)
		}
	}
	slices.Sort(bell)
	slices.Sort(done)
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(map[string]any{"names": names, "wk": wk, "done": done, "bell": bell, "on": h.On, "off": append([]string{}, h.Off...)})
}
