// SPDX-License-Identifier: GPL-3.0-only
// Pogoda w QTH dla asystenta QSO CW, np. „CLOUDY 2C” (3.6, prośba Tomka 28.12.2026): Open-Meteo.com, bez klucza, na początku wyłączone
// (Ustawienia → Stacja i QRZ). Serwis dostaje samo położenie z lokatora zaokrąglone do 0,1°, bez znaku. Pogoda starsza niż 3 h znika.
// UI: web/wxauto.js. Testy: weather_test.go.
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
	weatherEvery = time.Hour
	weatherOld   = 3 * time.Hour
)

var (
	weatherURL = "https://api.open-meteo.com/v1/forecast" // zmienna: testy
	weather    weatherSvc
)

type weatherSvc struct {
	mu   sync.Mutex
	txt  string
	at   time.Time // kiedy pobrana
	grid string    // dla jakiego lokatora
	next time.Time
	sent string // co ostatnio dostały okna
}

// now: pogoda do pokazania; "" = wyłączona, brak albo za stara.
func (s *weatherSvc) now(t time.Time) string {
	c := getConfig().Station
	s.mu.Lock()
	defer s.mu.Unlock()
	if !c.WXAuto || c.Grid != s.grid || t.Sub(s.at) > weatherOld {
		return ""
	}
	return s.txt
}

func (s *weatherSvc) step(t time.Time) {
	c := getConfig().Station
	s.mu.Lock()
	due := c.WXAuto && !netOffline() && (c.Grid != s.grid || !t.Before(s.next))
	s.mu.Unlock()
	if lat, lon, ok := gridToLatLon(c.Grid); due && ok {
		txt, err := weatherGet(lat, lon)
		s.mu.Lock()
		if c.Grid != s.grid { // nowe miejsce: stara pogoda nieważna
			s.grid, s.txt, s.at = c.Grid, "", time.Time{}
		}
		if err == nil {
			s.txt, s.at, s.next = txt, t, t.Add(weatherEvery)
		} else {
			s.next = t.Add(5 * time.Minute)
			log.Printf("pogoda: %v", err)
		}
		s.mu.Unlock()
	}
	txt := s.now(t)
	s.mu.Lock()
	changed := txt != s.sent
	s.sent = txt
	s.mu.Unlock()
	if changed {
		clients.Broadcast(jsonMsg(map[string]any{"type": "wx", "wx": txt}))
	}
}

func weatherLoop() {
	for t := range time.Tick(3 * time.Second) {
		weather.step(t)
	}
}

func weatherGet(lat, lon float64) (string, error) {
	req, err := http.NewRequest(http.MethodGet, fmt.Sprintf("%s?latitude=%.1f&longitude=%.1f&current=temperature_2m,weather_code,is_day", weatherURL, lat, lon), nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "sTRXdr")
	r, err := httpc.Do(req)
	if err != nil {
		return "", err
	}
	defer r.Body.Close()
	if r.StatusCode != http.StatusOK {
		return "", fmt.Errorf("HTTP %d", r.StatusCode)
	}
	var x struct {
		Current struct {
			T    *float64 `json:"temperature_2m"`
			Code *int     `json:"weather_code"`
			Day  int      `json:"is_day"`
		} `json:"current"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&x); err != nil {
		return "", err
	}
	if x.Current.T == nil {
		return "", fmt.Errorf("brak temperatury w odpowiedzi")
	}
	code := -1
	if x.Current.Code != nil {
		code = *x.Current.Code
	}
	return weatherText(code, *x.Current.T, x.Current.Day == 1), nil
}

// weatherText: kod WMO i temperatura → słowa używane na CW; nieznany kod = sama temperatura.
func weatherText(code int, temp float64, day bool) string {
	w := ""
	switch {
	case code == 0 || code == 1:
		w = "CLEAR"
		if day {
			w = "SUNNY"
		}
	case code == 2 || code == 3:
		w = "CLOUDY"
	case code == 45 || code == 48:
		w = "FOG"
	case code >= 51 && code <= 67 || code >= 80 && code <= 82:
		w = "RAIN"
	case code >= 71 && code <= 77 || code == 85 || code == 86:
		w = "SNOW"
	case code >= 95 && code <= 99:
		w = "STORM"
	}
	t := int(math.Round(temp))
	s := fmt.Sprintf("%dC", t)
	if t < 0 {
		s = fmt.Sprintf("MINUS %dC", -t)
	}
	return strings.TrimSpace(w + " " + s)
}
