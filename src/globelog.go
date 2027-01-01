// SPDX-License-Identifier: GPL-3.0-only
//
// Kula LOG (po 3.7.0, prośba Tomka 1.01.2027): łączności z logu na kuli ziemskiej (web/globelog.js). Położenie stacji:
// lokator zapisany przy łączności, potem lokator znany programowi (inne łączności, QRZ / HamQTH), na końcu przybliżone po znaku albo kraju.
// Test: globelog_test.go.
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
)

// glogSt: stacja z logu. Ten sam znak z innego miejsca (wyprawa, park) to osobny punkt.
type glogSt struct {
	globeSt
	D string `json:"d,omitempty"` // kraj DXCC (qsoDXCC), do liczenia krajów tak samo jak w Polowaniu
}

// dxccEntities: prefiks kraju → położenie i nazwa, także dla krajów znanych tylko z numeru DXCC.
var dxccEntities = sync.OnceValue(func() map[string]Entity {
	cty.once.Do(ctyLoad)
	out := map[string]Entity{}
	for _, m := range cty.pfx {
		out[m.e.Pfx] = *m.e
	}
	for _, m := range cty.exact {
		out[m.e.Pfx] = *m.e
	}
	return out
})

const glogFar = 6000 // km; największe kraje (Rosja azjatycka, Kanada, USA z Alaską) mieszczą się z zapasem

// glogPlace: miejsce stacji z łączności; grid = lokator znany programowi skądinąd. false = nie wiadomo gdzie (np. statek bez lokatora).
func glogPlace(q QSO, grid string) (glogSt, bool) {
	call := strings.ToUpper(strings.TrimSpace(q.Call))
	s := glogSt{globeSt: globeSt{Call: call}, D: qsoDXCC(q)}
	e, ok := dxccEntities()[s.D]
	if ok {
		s.Cont, s.Name = e.Cont, e.Name
	}
	for _, g := range []string{q.Grid, grid} {
		// lokator dalej niż glogFar od środka kraju to pomyłka w logu (np. znak RC18SA wpisany w pole lokatora = okolice Antarktydy)
		if la, lo, in := gridToLatLon(g); in && (!ok || distKm(la, lo, e.Lat, e.Lon) < glogFar) {
			s.Lat, s.Lon = round2(la), round2(lo)
			return s, true
		}
	}
	if !ok {
		return s, false
	}
	if c, _ := dxccOf(call); c == s.D {
		if p, ok := globePlace(call, nil); ok { // znak mówi więcej niż kraj: okręg, Sycylia
			s.globeSt = p
			return s, true
		}
	}
	s.globeSt = s.near(e)
	return s, true
}

// glogGrid: lokator stacji spoza samej łączności: z innych wpisów i pobranych danych, na końcu z własnej bazy.
func glogGrid(q QSO, known map[string]string) string {
	if g := known[q.Call]; g != "" {
		return g
	}
	return grids.get(q.Call)
}

// handleGlobeQSO: GET /api/globe/qso?id=… – miejsca obu stacji do karty QSL (web/qslcard.js), z &mail=1 adres e-mail z QRZ; bez „me” albo „dx”, gdy nieznane.
func handleGlobeQSO(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(r.URL.Query().Get("id"), 10, 64)
	qs := logbook.Find(func(q QSO) bool { return q.ID == id })
	if len(qs) == 0 {
		http.Error(w, "nie ma takiej łączności", http.StatusNotFound)
		return
	}
	q, m := qs[0], map[string]any{}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	if r.URL.Query().Has("mail") { // osobno, bo QRZ odpowiada z opóźnieniem
		json.NewEncoder(w).Encode(map[string]string{"mail": QSLMail(q.Call)})
		return
	}
	g := glogGrid(q, globeGrids())
	if la, lo, ok := gridToLatLon(getConfig().Station.Grid); ok {
		m["me"] = globeSt{Call: myCall(), Lat: la, Lon: lo}
	}
	if s, ok := glogPlace(q, g); ok {
		m["dx"], m["name"] = s, s.Name
		for _, x := range []string{q.Grid, g} { // na karcie tylko lokator, z którego wzięte jest miejsce
			if la, lo, ok := gridToLatLon(x); ok && round2(la) == s.Lat && round2(lo) == s.Lon {
				m["grid"] = strings.ToUpper(strings.TrimSpace(x))
				break
			}
		}
	}
	json.NewEncoder(w).Encode(m)
}

// handleGlobeLog: GET /api/globe/log; ?v=<wersja z poprzedniej odpowiedzi> = sama wersja, gdy nic się nie zmieniło.
// Stacje w tablicy, łączności jako [stacja, pasmo, rodzaj emisji, emisja, sekundy]; bad = łączności bez znanego położenia.
func handleGlobeLog(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	home := getConfig().Station.Grid
	ver := fmt.Sprintf("%d-%s-%s", logbook.Ver(), myCall(), home)
	if r.URL.Query().Get("v") == ver {
		json.NewEncoder(w).Encode(map[string]any{"v": ver, "same": true})
		return
	}
	idx, known, sts, bad := map[glogSt]int{}, globeGrids(), []glogSt{}, 0
	qs := logbook.List()
	out := make([][5]any, 0, len(qs))
	for _, q := range qs {
		s, ok := glogPlace(q, glogGrid(q, known))
		if !ok {
			bad++
			continue
		}
		i, ok := idx[s]
		if !ok {
			i = len(sts)
			idx[s] = i
			sts = append(sts, s)
		}
		out = append(out, [5]any{i, qsoBand(q), ModeOf(float64(q.Freq)/1000, "", q.Mode), q.Mode, q.T / 1000})
	}
	m := map[string]any{"v": ver, "st": sts, "q": out, "bad": bad}
	if la, lo, ok := gridToLatLon(home); ok {
		m["me"] = globeSt{Call: myCall(), Lat: la, Lon: lo}
	}
	json.NewEncoder(w).Encode(m)
}
