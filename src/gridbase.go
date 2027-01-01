// SPDX-License-Identifier: GPL-3.0-only
// Własna baza lokatorów (Tomek 28.12.2026): program zapamiętuje znak, lokator i datę wszędzie, gdzie przy znaku pojawi się lokator:
// FT8/FT4, PSK Reporter, QRZ, HamQTH, log (też import), komentarze spotów, rozmowy PSK31/RTTY/CW. Zostaje na komputerze użytkownika.
// Używana na końcu, gdy lokatora nie dał internet ani log, przed samym środkiem kraju (LookupCall, kula DX, Kula LOG).
// Plik: sTRXdr-lokatory.txt („ZNAK LOKATOR dzień”, zwykły tekst). Test: gridbase_test.go.
package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

const gridMax = 100_000 // najstarsze wypadają

type gridRec struct {
	G string
	D int32 // dzień od 1970 (UTC)
}

type gridBase struct {
	mu    sync.Mutex
	m     map[string]gridRec
	dirty bool
	logV  uint64
	smu   sync.Mutex // jeden zapis naraz
}

var grids = &gridBase{m: map[string]gridRec{}}

var (
	reGridCall = regexp.MustCompile(`^[A-Z0-9]{3,11}$`) // bez „/”: praca z drogi i z parku to nie dom
	// „JO90MT<TR>KO00” = lokator dającego spot, rodzaj propagacji, lokator stacji
	reGridPair = regexp.MustCompile(`(?i)\b([A-R]{2}\d{2}(?:[A-X]{2})?)\s*<[A-Z0-9]*>\s*([A-R]{2}\d{2}(?:[A-X]{2})?)\b`)
	// w rozmowie: ostatnie „DE ZNAK”, a po nim „LOC JO90MT” (sam 6-znakowy, żeby zakłócenia nie udawały lokatora)
	reGridTalk = regexp.MustCompile(`\b(?:LOC|LOCATOR|LOKATOR|GRID|QRA|WWL|WW LOC|QTH LOC)[ .:=-]+(?:IS )?([A-R]{2}\d{2}[A-X]{2})\b`)
	reGridDe   = regexp.MustCompile(`\bDE ([A-Z0-9]{3,11})\b`)
)

func gridDay(t time.Time) int32 { return int32(t.Unix() / 86400) }

// learn: lokator usłyszany albo przeczytany w chwili t. Starszy nie zastępuje nowszego, a krótki dokładniejszego z tego samego pola.
func (b *gridBase) learn(call, grid string, t time.Time) {
	call, grid = strings.ToUpper(strings.TrimSpace(call)), strings.ToUpper(strings.TrimSpace(grid))
	if len(grid) > 6 {
		grid = grid[:6]
	}
	d := gridDay(t)
	b.mu.Lock()
	o, had := b.m[call]
	b.mu.Unlock()
	if had && (d < o.D || d == o.D && strings.HasPrefix(o.G, grid)) {
		return
	}
	la, lo, ok := gridToLatLon(grid)
	if !ok || grid == "RR73" || !reGridCall.MatchString(call) || !strings.ContainsAny(call, "0123456789") {
		return
	}
	if e, ok := LookupEntity(call); !ok || distKm(la, lo, e.Lat, e.Lon) > glogFar { // pomyłka albo zły odczyt
		return
	}
	if had && strings.HasPrefix(o.G, grid) {
		grid = o.G
	}
	b.mu.Lock()
	b.m[call], b.dirty = gridRec{grid, d}, true
	b.mu.Unlock()
}

func (b *gridBase) get(call string) string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.m[strings.ToUpper(strings.TrimSpace(call))].G
}

func (b *gridBase) count() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return len(b.m)
}

// spot: lokatory z komentarza spotu (para „mój<PROP>jego”).
func (b *gridBase) spot(s Spot) {
	if m := reGridPair.FindStringSubmatch(s.Comment); m != nil {
		b.learn(s.Spotter, m[1], time.UnixMilli(s.Time))
		b.learn(s.Call, m[2], time.UnixMilli(s.Time))
	}
}

// gridTalk: tekst odbierany po kawałku (PSK31, RTTY, CW); pamięta ostatnie znaki rozmowy.
type gridTalk struct {
	mu  sync.Mutex
	buf string
}

var talkPSK, talkRTTY, talkCW gridTalk

func (g *gridTalk) hear(txt string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.buf += strings.ToUpper(txt)
	if n := len(g.buf); n > 800 {
		g.buf = g.buf[n-800:]
	}
	m := reGridTalk.FindStringSubmatchIndex(g.buf)
	if m == nil || m[1] == len(g.buf) { // koniec tekstu: lokator może być jeszcze w połowie
		return
	}
	if de := reGridDe.FindAllStringSubmatch(g.buf[:m[0]], -1); de != nil {
		if c := de[len(de)-1][1]; c != myCall() {
			grids.learn(c, g.buf[m[2]:m[3]], time.Now())
		}
	}
	g.buf = g.buf[m[1]:]
}

func gridPath() string { return filepath.Join(dataDir(), "sTRXdr-lokatory.txt") }

func (b *gridBase) load() {
	t, err := os.ReadFile(gridPath())
	if err != nil {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, l := range strings.Split(string(t), "\n") {
		var c string
		var r gridRec
		if n, _ := fmt.Sscan(l, &c, &r.G, &r.D); n == 3 && reGridCall.MatchString(c) && reMapGrid.MatchString(r.G) {
			b.m[c] = r
		}
	}
}

// save: dopisuje lokatory z logu, gdy się zmienił, i zapisuje plik, gdy jest co.
func (b *gridBase) save() {
	b.smu.Lock()
	defer b.smu.Unlock()
	if v := logbook.Ver() + 1; v != b.logV { // +1: log wczytany, a jeszcze niezmieniony ma wersję 0
		b.logV = v
		for _, q := range logbook.List() {
			if q.Grid != "" {
				b.learn(q.Call, q.Grid, time.UnixMilli(q.T))
			}
		}
	}
	b.mu.Lock()
	if !b.dirty {
		b.mu.Unlock()
		return
	}
	b.dirty = false
	type row struct {
		c string
		gridRec
	}
	rows := make([]row, 0, len(b.m))
	for c, r := range b.m {
		rows = append(rows, row{c, r})
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].D > rows[j].D || rows[i].D == rows[j].D && rows[i].c < rows[j].c })
	for len(rows) > gridMax {
		delete(b.m, rows[len(rows)-1].c)
		rows = rows[:len(rows)-1]
	}
	b.mu.Unlock()
	var s strings.Builder
	for _, r := range rows {
		fmt.Fprintf(&s, "%s %s %d\n", r.c, r.G, r.D)
	}
	if err := writeFileAtomic(gridPath(), []byte(s.String()), 0o644); err != nil {
		log.Printf("baza lokatorów: %v", err)
	}
}

func gridLoop() {
	grids.save()
	for range time.Tick(5 * time.Minute) {
		grids.save()
	}
}
