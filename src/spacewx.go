// SPDX-License-Identifier: GPL-3.0-only
// Pogoda kosmiczna dla kuli DX (globe.go): Kp i SFI z NOAA SWPC oraz mapa zorzy OVATION. Kp i SFI pobierane, gdy program jest otwarty
// (kolory pod pasmami), duża mapa zorzy tylko przy otwartej kuli; nic, gdy internet jest wyłączony w ustawieniach. Brak danych = pusto (niczego nie zgadujemy). Test: spacewx_test.go.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"sync"
	"time"
)

var noaaBase = "https://services.swpc.noaa.gov"

const (
	auroraW, auroraH = 360, 181 // stopień na punkt: długość 0–359, szerokość -90…90
	wxEvery          = 15 * time.Minute
)

type wxInfo struct {
	Kp     float64 `json:"kp"`  // -1 = brak danych
	SFI    float64 `json:"sfi"` // 0 = brak danych
	T      int64   `json:"t"`   // unix s, kiedy pobrane
	Aurora int64   `json:"au"`  // wersja mapy zorzy (0 = brak)
	Err    string  `json:"err,omitempty"`
}

type spaceWxSvc struct {
	mu     sync.Mutex
	in     wxInfo
	aurora []byte
	next   time.Time // Kp i SFI
	nextAu time.Time // zorza
	busy   bool
}

var spaceWx = &spaceWxSvc{in: wxInfo{Kp: -1}}

func (s *spaceWxSvc) info() wxInfo { s.mu.Lock(); defer s.mu.Unlock(); return s.in }

// touch: okno pyta o dane – odśwież w tle, gdy są stare; au = potrzebna też mapa zorzy (kula).
func (s *spaceWxSvc) touch(au bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.busy || getConfig().Net.Offline || (time.Now().Before(s.next) && !(au && time.Now().After(s.nextAu))) {
		return
	}
	s.busy = true
	go s.fetch(au)
}

func (s *spaceWxSvc) fetch(withAu bool) {
	var kp, sfi float64
	var au []byte
	var errs [3]error
	var wg sync.WaitGroup
	for i, f := range []func() error{
		func() (e error) { kp, e = wxGet("/products/noaa-planetary-k-index.json", parseKp); return },
		func() (e error) { sfi, e = wxGet("/json/f107_cm_flux.json", parseSFI); return },
		func() (e error) {
			if withAu {
				au, e = wxGet("/json/ovation_aurora_latest.json", parseAurora)
			}
			return
		},
	} {
		wg.Add(1)
		go func() { defer wg.Done(); errs[i] = f() }()
	}
	wg.Wait()
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	s.busy, s.next = false, now.Add(wxEvery)
	err := errors.Join(errs[:]...)
	if err != nil {
		s.next = now.Add(2 * time.Minute)
		diagf("pogoda kosmiczna: %v", err)
	}
	if withAu {
		s.nextAu = s.next
	}
	old := now.Unix()-s.in.T > 3*3600 // starsze niż 3 h nie udają bieżących
	if errs[0] == nil {
		s.in.Kp = kp
	} else if old {
		s.in.Kp = -1
	}
	if errs[1] == nil {
		s.in.SFI = sfi
	} else if old {
		s.in.SFI = 0
	}
	if errs[2] == nil && withAu {
		s.aurora, s.in.Aurora = au, now.Unix()
	} else if withAu && old {
		s.aurora, s.in.Aurora = nil, 0
	}
	s.in.Err = ""
	if err != nil {
		s.in.Err = "NOAA"
	}
	if errs[0] == nil || errs[1] == nil || errs[2] == nil {
		s.in.T = now.Unix()
	}
}

func wxGet[T any](path string, parse func([]byte) (T, error)) (out T, err error) {
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "GET", noaaBase+path, nil)
	if err != nil {
		return out, err
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return out, err
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return out, fmt.Errorf("%s: HTTP %d", path, res.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(res.Body, 8<<20))
	if err != nil {
		return out, err
	}
	return parse(b)
}

// wxRows: NOAA podaje tablicę obiektów albo tablicę tablic z nagłówkiem w pierwszym wierszu.
func wxRows(b []byte) ([]map[string]any, error) {
	var raw []json.RawMessage
	if err := json.Unmarshal(b, &raw); err != nil {
		return nil, err
	}
	var out []map[string]any
	var head []string
	for _, r := range raw {
		m := map[string]any{}
		if json.Unmarshal(r, &m) == nil {
			out = append(out, m)
			continue
		}
		var a []any
		if json.Unmarshal(r, &a) != nil {
			continue
		}
		if head == nil {
			for _, x := range a {
				head = append(head, fmt.Sprint(x))
			}
			continue
		}
		for i, x := range a {
			if i < len(head) {
				m[head[i]] = x
			}
		}
		out = append(out, m)
	}
	return out, nil
}

func wxNum(v any) (float64, bool) {
	switch x := v.(type) {
	case float64:
		return x, true
	case string:
		f, err := strconv.ParseFloat(x, 64)
		return f, err == nil
	}
	return 0, false
}

func wxTime(v any) time.Time {
	s, _ := v.(string)
	for _, l := range []string{"2006-01-02T15:04:05Z", "2006-01-02T15:04:05", "2006-01-02 15:04:05.000", "2006-01-02 15:04:05"} {
		if t, err := time.Parse(l, s); err == nil {
			return t
		}
	}
	return time.Time{}
}

// wxLast: najnowsza wartość pola z zakresu lo–hi.
func wxLast(b []byte, lo, hi float64, keep func(map[string]any) bool, keys ...string) (float64, error) {
	rows, err := wxRows(b)
	if err != nil {
		return 0, err
	}
	var best time.Time
	val, lim := 0.0, time.Now().Add(time.Hour)
	for _, r := range rows {
		t := wxTime(r["time_tag"])
		if t.IsZero() || t.After(lim) || !t.After(best) || (keep != nil && !keep(r)) {
			continue
		}
		for _, k := range keys {
			if v, ok := wxNum(r[k]); ok && v >= lo && v <= hi {
				best, val = t, v
				break
			}
		}
	}
	if best.IsZero() {
		return 0, errors.New("brak danych")
	}
	return val, nil
}

func parseKp(b []byte) (float64, error) { return wxLast(b, 0, 9, nil, "Kp", "kp_index") }

func parseSFI(b []byte) (float64, error) {
	return wxLast(b, 30, 500, func(r map[string]any) bool { f, ok := wxNum(r["frequency"]); return !ok || f == 2800 }, "flux")
}

func parseAurora(b []byte) ([]byte, error) {
	var j struct {
		Coordinates [][3]float64 `json:"coordinates"`
	}
	if err := json.Unmarshal(b, &j); err != nil {
		return nil, err
	}
	if len(j.Coordinates) < auroraW*auroraH/2 {
		return nil, errors.New("zorza: niepełne dane")
	}
	out := make([]byte, auroraW*auroraH)
	for _, c := range j.Coordinates {
		lon, lat := (int(c[0])%360+360)%360, int(c[1])+90
		if lat < 0 || lat >= auroraH {
			continue
		}
		out[lat*auroraW+lon] = byte(max(0, min(100, c[2])))
	}
	return out, nil
}

// handleAurora: GET /api/globe/aurora – 360×181 bajtów (0–100 %), wiersze od bieguna południowego.
func handleAurora(w http.ResponseWriter, r *http.Request) {
	spaceWx.mu.Lock()
	b := spaceWx.aurora
	spaceWx.mu.Unlock()
	if b == nil {
		http.Error(w, "brak danych", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Write(b)
}
