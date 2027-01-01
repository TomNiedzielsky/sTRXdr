// SPDX-License-Identifier: GPL-3.0-only
// Ostrzeżenie o burzy w okolicy lokatora (prośba Tomka 1.01.2027): prognoza Open-Meteo na 2 godziny, domyślnie włączone
// (Ustawienia → Stacja i QRZ). To prognoza, nie wykrywanie piorunów: Blitzortung zabrania używać swoich danych do ostrzegania.
// Serwis dostaje samo położenie zaokrąglone do 0,1° i 4 punkty ok. 20 km wokół, bez znaku. Jedna burza = jedno powiadomienie.
// Wiadomość do okien: {"type":"storm","at":ms}, to samo w „config” (okno otwarte później). UI: web/storm.js, web/m/m.js. Testy: storm_test.go.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"strings"
	"sync"
	"time"
)

const (
	stormEvery = 15 * time.Minute
	stormAhead = 2 * time.Hour
	stormGap   = 3 * time.Hour // tyle przerwy w prognozie = następna burza jest już nowa
)

var storm stormSvc

type stormSvc struct {
	mu   sync.Mutex
	grid string
	next time.Time
	at   time.Time // początek burzy, o której powiadomiono
	last time.Time // do kiedy trwa według prognozy
}

// now: początek trwającej lub zbliżającej się burzy w ms; 0 = brak albo wyłączone.
func (s *stormSvc) now(t time.Time) int64 {
	c := getConfig().Station
	s.mu.Lock()
	defer s.mu.Unlock()
	if c.StormOff || c.Grid != s.grid || s.at.IsZero() || t.After(s.last) {
		return 0
	}
	return s.at.UnixMilli()
}

func (s *stormSvc) step(t time.Time) {
	c := getConfig().Station
	lat, lon, ok := gridToLatLon(c.Grid)
	s.mu.Lock()
	due := ok && !c.StormOff && !netOffline() && (c.Grid != s.grid || !t.Before(s.next))
	s.mu.Unlock()
	if !due {
		return
	}
	first, last, err := stormGet(lat, lon, t)
	s.mu.Lock()
	if c.Grid != s.grid { // nowe miejsce: stara burza nieważna
		s.grid, s.at, s.last = c.Grid, time.Time{}, time.Time{}
	}
	s.next = t.Add(stormEvery)
	fresh := err == nil && !first.IsZero() && first.Sub(s.last) > stormGap
	if fresh {
		s.at = first
	}
	if err == nil && last.After(s.last) {
		s.last = last
	}
	s.mu.Unlock()
	if err != nil {
		log.Printf("prognoza burz: %v", err)
	} else if fresh {
		log.Printf("prognoza burz: możliwa burza o %s", first.Format("15:04"))
		clients.Broadcast(jsonMsg(map[string]any{"type": "storm", "at": s.now(t)}))
	}
}

func stormLoop() {
	for t := range time.Tick(3 * time.Second) {
		storm.step(t)
	}
}

// stormGet: początek i koniec burzy w najbliższych 2 h w którymkolwiek z 5 punktów; zero = bez burzy.
func stormGet(lat, lon float64, now time.Time) (first, last time.Time, err error) {
	var la, lo []string
	dLon := math.Min(0.2/math.Max(math.Cos(lat*math.Pi/180), 0.1), 2)
	for _, p := range [][2]float64{{0, 0}, {0.2, 0}, {-0.2, 0}, {0, dLon}, {0, -dLon}} {
		la = append(la, fmt.Sprintf("%.1f", math.Max(-90, math.Min(90, lat+p[0]))))
		lo = append(lo, fmt.Sprintf("%.1f", math.Mod(lon+p[1]+540, 360)-180))
	}
	u := weatherURL + "?latitude=" + strings.Join(la, ",") + "&longitude=" + strings.Join(lo, ",") + "&minutely_15=weather_code&forecast_minutely_15=9&timeformat=unixtime"
	req, err := http.NewRequest(http.MethodGet, u, nil)
	if err != nil {
		return first, last, err
	}
	req.Header.Set("User-Agent", "sTRXdr")
	r, err := httpc.Do(req)
	if err != nil {
		return first, last, err
	}
	defer r.Body.Close()
	if r.StatusCode != http.StatusOK {
		return first, last, fmt.Errorf("HTTP %d", r.StatusCode)
	}
	var x []struct {
		M struct {
			Time []int64 `json:"time"`
			Code []*int  `json:"weather_code"`
		} `json:"minutely_15"`
	}
	if err = json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&x); err != nil {
		return first, last, err
	}
	n := 0
	for _, p := range x {
		for i, c := range p.M.Code {
			if c == nil || i >= len(p.M.Time) {
				continue
			}
			n++
			at := time.Unix(p.M.Time[i], 0)
			if *c < 95 || *c > 99 || at.After(now.Add(stormAhead)) || !at.Add(stormEvery).After(now) { // kody WMO 95–99 = burza
				continue
			}
			if first.IsZero() || at.Before(first) {
				first = at
			}
			if e := at.Add(stormEvery); e.After(last) {
				last = e
			}
		}
	}
	if n == 0 {
		err = fmt.Errorf("brak prognozy w odpowiedzi")
	}
	return first, last, err
}
