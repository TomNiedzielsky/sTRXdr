// SPDX-License-Identifier: GPL-3.0-only
// Lista znaków (3.3.0): powiadomienie, gdy stacja z listy pojawi się w DX Clusterze – na komputerze, telefonie, zegarku i w aucie.
// Wpis = znak („SQ9TN”) albo początek z gwiazdką („3Y*”). Ta sama stacja na tym samym paśmie i emisji – najwyżej raz na 30 min.
// Wiadomość do wszystkich okien: {"type":"alert","c":znak,"f":Hz,"md":emisja,"b":pasmo,"n":komentarz}. UI: web/watch.js, okno listy web/watchwin.js, web/m/m.js, android RadioCore.
package main

import (
	"cmp"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
)

const (
	watchMax     = 200 // tyle samo w web/watchwin.js
	watchNoteMax = 60
	watchRepeat  = 30 * time.Minute
	watchFresh   = 10 * time.Minute // starsze spoty (pierwsze pobranie listy po starcie) nie dzwonią
)

var (
	watchRe   = regexp.MustCompile(`^[A-Z0-9/]{2,14}\*?$`)
	watchMu   sync.Mutex
	watchSeen = map[string]time.Time{}
	watchSend = func(b []byte) { clients.Broadcast(b) } // podmieniane w testach
	watchNow  = time.Now
)

// cleanWatch: porządkuje listę wpisaną przez użytkownika (wielkie litery, bez powtórek i śmieci).
func cleanWatch(in []string) []string {
	var out []string
	seen := map[string]bool{}
	for _, c := range in {
		c = strings.ToUpper(strings.TrimSpace(c))
		if watchRe.MatchString(c) && !seen[c] && len(out) < watchMax {
			seen[c] = true
			out = append(out, c)
		}
	}
	return out
}

// cleanNotes: komentarze tylko do znaków z listy, w jednej linii i niedługie.
func cleanNotes(list []string, in map[string]string) map[string]string {
	out := map[string]string{}
	for _, c := range list {
		n := []rune(strings.Join(strings.Fields(in[c]), " "))
		if len(n) > watchNoteMax {
			n = n[:watchNoteMax]
		}
		if len(n) > 0 {
			out[c] = string(n)
		}
	}
	return out
}

// watchHit: znak pasuje do jednego wpisu. „SQ9TN” pasuje też do SQ9TN/P i DL/SQ9TN.
func watchHit(w, call string) bool {
	if p, ok := strings.CutSuffix(w, "*"); ok {
		return strings.HasPrefix(call, p)
	}
	return w == call || slices.Contains(strings.Split(call, "/"), w)
}

// watchMatch: znak pasuje do listy.
func watchMatch(list []string, call string) bool {
	return slices.ContainsFunc(list, func(w string) bool { return watchHit(w, call) })
}

// watchNote: komentarz do znaku; dokładny wpis („3Y0J”) ma pierwszeństwo przed gwiazdką („3Y*”).
func watchNote(list []string, notes map[string]string, call string) string {
	star := ""
	for _, w := range list {
		if n := notes[w]; n != "" && watchHit(w, call) {
			if !strings.HasSuffix(w, "*") {
				return n
			}
			if star == "" {
				star = n
			}
		}
	}
	return star
}

// watchSpot: nowy spot z Clustera (cluster.Add).
func watchSpot(s Spot) {
	cf := getConfig()
	list := cf.Watch
	now := watchNow()
	if now.UnixMilli()-s.Time > watchFresh.Milliseconds() {
		return
	}
	if !watchMatch(list, s.Call) {
		huntSpot(s, cf.Hunt) // kraje DXCC (hunt.go)
		return
	}
	watchRing(s, cf, now)
}

// watchRing: powiadomienie o znaku z listy, ten sam znak na paśmie i emisji raz na watchRepeat.
func watchRing(s Spot, cf Config, now time.Time) {
	list := cf.Watch
	key := s.Call + "|" + s.Band + "|" + s.Mode
	watchMu.Lock()
	for k, t := range watchSeen {
		if now.Sub(t) >= watchRepeat {
			delete(watchSeen, k)
		}
	}
	_, had := watchSeen[key]
	if !had {
		watchSeen[key] = now
	}
	watchMu.Unlock()
	if !had {
		watchSend(jsonMsg(map[string]any{"type": "alert", "c": s.Call, "f": s.Freq, "md": s.Mode, "b": s.Band, "n": watchNote(list, cf.WatchN, s.Call)}))
	}
}

const watchNowMax = 4 // tyle powiadomień naraz mieści okno (web/watch.js)

// watchListed: znaki dopisane do listy (nie ma ich w old), które już są w Clusterze – powiadom od razu,
// od najnowszego spotu, każdy znak raz.
func watchListed(old []string, spots []Spot) {
	cf, now := getConfig(), watchNow()
	var add []string
	for _, w := range cf.Watch {
		if !slices.Contains(old, w) {
			add = append(add, w)
		}
	}
	for _, s := range newestSpots(spots, func(s Spot) string {
		if watchMatch(add, s.Call) {
			return s.Call
		}
		return ""
	}) {
		watchRing(s, cf, now)
	}
}

// newestSpots: najnowszy spot dla każdego klucza ("" = pomiń), najwyżej watchNowMax, od najnowszego.
func newestSpots(spots []Spot, key func(Spot) string) []Spot {
	spots = slices.Clone(spots)
	slices.SortStableFunc(spots, func(a, b Spot) int { return cmp.Compare(b.Time, a.Time) })
	seen := map[string]bool{}
	var out []Spot
	for _, s := range spots {
		if k := key(s); k != "" && !seen[k] && len(out) < watchNowMax {
			seen[k] = true
			out = append(out, s)
		}
	}
	return out
}
