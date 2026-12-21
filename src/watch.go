// SPDX-License-Identifier: GPL-3.0-only
// Lista znaków (3.3.0): powiadomienie, gdy stacja z listy pojawi się w DX Clusterze – na komputerze, telefonie, zegarku i w aucie.
// Wpis = znak („SQ9TN”) albo początek z gwiazdką („3Y*”). Ta sama stacja na tym samym paśmie i emisji – najwyżej raz na 30 min.
// Wiadomość do wszystkich okien: {"type":"alert","c":znak,"f":Hz,"md":emisja,"b":pasmo}. UI: web/fonia.js, web/m/m.js, android RadioCore.
package main

import (
	"regexp"
	"strings"
	"sync"
	"time"
)

const (
	watchMax    = 50
	watchRepeat = 30 * time.Minute
	watchFresh  = 10 * time.Minute // starsze spoty (pierwsze pobranie listy po starcie) nie dzwonią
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

// watchMatch: znak pasuje do listy. „SQ9TN” pasuje też do SQ9TN/P i DL/SQ9TN.
func watchMatch(list []string, call string) bool {
	for _, w := range list {
		if p, ok := strings.CutSuffix(w, "*"); ok {
			if strings.HasPrefix(call, p) {
				return true
			}
			continue
		}
		if w == call {
			return true
		}
		for _, part := range strings.Split(call, "/") {
			if part == w {
				return true
			}
		}
	}
	return false
}

// watchSpot: nowy spot z Clustera (cluster.Add).
func watchSpot(s Spot) {
	list := getConfig().Watch
	if len(list) == 0 || !watchMatch(list, s.Call) {
		return
	}
	now := watchNow()
	if now.UnixMilli()-s.Time > watchFresh.Milliseconds() {
		return
	}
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
		watchSend(jsonMsg(map[string]any{"type": "alert", "c": s.Call, "f": s.Freq, "md": s.Mode, "b": s.Band}))
	}
}
