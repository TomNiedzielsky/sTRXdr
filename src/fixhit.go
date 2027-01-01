// SPDX-License-Identifier: GPL-3.0-only
// fixhit.go: anonimowy licznik wersji z poprawkami (po 3.7.2, prośba Tomka 1.01.2027): ile razy ktoś kliknął „Sprawdź wersję
// z poprawkami” (klik), dostał propozycję (jest), zgodził się na pobranie (tak) i działa już na tej wersji (ok).
// Wychodzi tylko krok i numer wersji, bez numeru instalacji. Wyłącznik wspólny ze statystykami. Test: fixhit_test.go.
package main

import (
	"sync"
	"time"
)

var fixSeen struct {
	sync.Mutex
	day  string
	done map[string]bool
}

// fixHit: w tle; ten sam krok i wersja najwyżej raz na dobę (do zamknięcia programu), żeby liczba była bliska liczbie osób.
func fixHit(step, ver string) {
	body, day := "fix:"+step+":"+ver, time.Now().UTC().Format(time.DateOnly)
	fixSeen.Lock()
	if fixSeen.day != day {
		fixSeen.day, fixSeen.done = day, map[string]bool{}
	}
	dup := fixSeen.done[body]
	fixSeen.done[body] = true
	fixSeen.Unlock()
	if !dup {
		go sendHit(hitURL, body)
	}
}

// fixChecked: po kliknięciu sprawdzenia. fixAgreed: po zgodzie, gdy ruszyło pobieranie – zapamiętuje wersję dla fixInstalled.
func fixChecked(m updManifest, newer bool) {
	fixHit("klik", m.Version)
	if newer {
		fixHit("jest", m.Version)
	}
}

func fixAgreed(m updManifest) {
	fixHit("tak", m.Version)
	setConfig(func(c *Config) { c.Stats.Fix = m.Version })
}

// fixInstalled: wołane z statsLoop (co godzinę). Działa wersja, na którą użytkownik się zgodził = instalacja się udała; liczone raz.
func fixInstalled() bool {
	c := getConfig()
	if c.Stats.Fix == "" || c.Stats.Fix != Version {
		return false
	}
	sent := sendHit(hitURL, "fix:ok:"+Version)
	if sent || c.Stats.Off { // bez internetu: następna próba za godzinę
		setConfig(func(c *Config) { c.Stats.Fix = "" })
	}
	return sent
}
