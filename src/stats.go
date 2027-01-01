// SPDX-License-Identifier: GPL-3.0-only
// stats.go: anonimowe statystyki użycia (3.0.5). Domyślnie włączone; wyłącznik w zakładce Wersja.
// Raz na dobę wysyła na stronę programu: losowy ID instalacji, wersję, system, model radia i informację,
// czy poprzednie uruchomienie skończyło się awarią (i której wersji). Bez znaku, bez lokatora, bez innych danych osobowych.
package main

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"log"
	"net/http"
	"runtime"
	"strconv"
	"time"
)

var statsURL = "https://strxdr.netlify.app/api/stats" // podmieniane w testach

const statsEvery = 24 * time.Hour

var statsCl = &http.Client{Timeout: 10 * time.Second, Transport: offlineRT{http.DefaultTransport}}

// statsPayload: dokładnie to, co wychodzi z komputera (nic więcej).
func statsPayload(c Config) map[string]string {
	radio := c.Radio.Model
	if radio == "hamlib" {
		radio += ":" + strconv.Itoa(c.Radio.Hamlib.Model)
	}
	return map[string]string{
		"id":    c.Stats.ID,
		"v":     Version,
		"os":    runtime.GOOS + "/" + runtime.GOARCH,
		"radio": radio,
		"err":   c.Stats.Err,
		"errv":  c.Stats.ErrV,
	}
}

func newStatsID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// statsMarkCrash: przy starcie, gdy poprzednie uruchomienie zostawiło ślad awarii lub zawieszenia; ver = wersja, która padła.
func statsMarkCrash(ver string) {
	setConfig(func(c *Config) { c.Stats.Err, c.Stats.ErrV = "crash", ver })
}

// statsTick: wysyła, jeśli włączone i minęła doba od ostatniej udanej wysyłki. Zwraca true po wysłaniu.
func statsTick(now time.Time) bool {
	c := getConfig()
	if c.Stats.Off || now.Sub(time.Unix(c.Stats.Last, 0)) < statsEvery {
		return false
	}
	if c.Stats.ID == "" {
		c = setConfig(func(c *Config) { c.Stats.ID = newStatsID() })
	}
	body, _ := json.Marshal(statsPayload(c))
	resp, err := statsCl.Post(statsURL, "application/json", bytes.NewReader(body))
	if err != nil {
		return false // brak sieci – spróbujemy za godzinę
	}
	resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		log.Printf("statystyki: HTTP %d", resp.StatusCode)
		return false
	}
	setConfig(func(c *Config) { c.Stats.Last = now.Unix(); c.Stats.Err, c.Stats.ErrV = "", "" })
	return true
}

// StatsSet: polecenie „statsCfg” z okna (zakładka Wersja albo jednorazowa informacja).
type StatsSet struct {
	Off  *bool `json:"off"`
	Seen bool  `json:"seen"`
}

func statsApply(s StatsSet) {
	setConfig(func(c *Config) {
		if s.Off != nil {
			c.Stats.Off = *s.Off
		}
		if s.Seen {
			c.Stats.Seen = true
		}
	})
}

// statsLoop: pierwsza próba kilka minut po starcie, potem sprawdzanie co godzinę.
func statsLoop() {
	time.Sleep(3 * time.Minute)
	for {
		fixInstalled() // fixhit.go
		statsTick(time.Now())
		time.Sleep(time.Hour)
	}
}
