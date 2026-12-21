// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// 2.2.0: tłumacz – przekład na polski (mock gtx) i powrót do oryginału bez internetu / przy błędzie.
func TestTranslatorPolish(t *testing.T) {
	var gotTL, gotQ string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotTL, gotQ = r.URL.Query().Get("tl"), r.URL.Query().Get("q")
		w.Write([]byte(`[[["Dzień dobry, ","Good morning, ",null],["tu SQ9TN","this is SQ9TN",null]],null,"en"]`))
	}))
	defer srv.Close()
	oldURL, oldRun := trURL, trRunner
	defer func() { trURL, trRunner = oldURL, oldRun }()
	trURL = srv.URL
	trRunner = func(wav []byte, model, lang string, translate, spell bool) (string, error) {
		if translate {
			t.Fatal("dla PL nie wolno używać whisper --translate")
		}
		return "Good morning, this is SQ9TN", nil
	}
	txt, orig, note, err := trChunk(nil, "base", "auto", "pl", false)
	if err != nil || txt != "Dzień dobry, tu SQ9TN" || orig != "Good morning, this is SQ9TN" || note != "" || gotTL != "pl" || gotQ != orig {
		t.Fatalf("PL: %q %q %q %v (tl=%q q=%q)", txt, orig, note, err, gotTL, gotQ)
	}
	// sama transkrypcja – bez zapytań
	gotTL = ""
	if txt, _, _, _ := trChunk(nil, "base", "auto", "", false); txt != "Good morning, this is SQ9TN" || gotTL != "" {
		t.Fatalf("transkrypcja: %q tl=%q", txt, gotTL)
	}
	// tryb bez internetu: oryginał + uwaga trFail
	cfgMu.Lock()
	prev := cfg.Net.Offline
	cfg.Net.Offline = true
	cfgMu.Unlock()
	defer func() { cfgMu.Lock(); cfg.Net.Offline = prev; cfgMu.Unlock() }()
	gotTL = ""
	txt, _, note, err = trChunk(nil, "base", "auto", "pl", false)
	if err != nil || txt != "Good morning, this is SQ9TN" || note != "trFail" || gotTL != "" {
		t.Fatalf("offline: %q %q %v tl=%q", txt, note, err, gotTL)
	}
}

// trSwap: podmiana adresów endpointów na czas testu (zapasowe domyślnie na serwer zwracający 500).
func trSwap(t *testing.T, u1, u2 string) {
	dead := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(500) }))
	o1, o2, o3 := trURL, trURL2, trURL3
	trURL, trURL2, trURL3 = u1, u2, dead.URL
	if u2 == "" {
		trURL2 = dead.URL
	}
	t.Cleanup(func() { trURL, trURL2, trURL3 = o1, o2, o3; dead.Close() })
}

// 2.2.2 (YAE-30): błąd sieciowy głównego endpointu → jedno ponowienie na świeżym połączeniu; nagłówek przeglądarki.
func TestTranslatorRetryNetwork(t *testing.T) {
	n, ua := 0, ""
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n++
		ua = r.Header.Get("User-Agent")
		if n == 1 {
			c, _, err := w.(http.Hijacker).Hijack()
			if err == nil {
				c.Close() // zerwane połączenie
			}
			return
		}
		w.Write([]byte(`[[["Dzień dobry","Good morning",null]],null,"en"]`))
	}))
	defer srv.Close()
	trSwap(t, srv.URL, "")
	got, err := trTranslate("Good morning", "en", "pl")
	if err != nil || got != "Dzień dobry" || n != 2 || !strings.HasPrefix(ua, "Mozilla/5.0") {
		t.Fatalf("ponowienie: %q %v n=%d ua=%q", got, err, n, ua)
	}
}

// 2.2.2 (YAE-30): HTTP 429 z głównego endpointu → zapasowy clients5 (oba formaty: sl=auto i znany sl); bez ponawiania głównego.
func TestTranslatorFallback429(t *testing.T) {
	n := 0
	main := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { n++; w.WriteHeader(429) }))
	defer main.Close()
	back := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("sl") == "auto" {
			w.Write([]byte(`[["Dzień dobry, tu SQ9TN","en"]]`))
		} else {
			w.Write([]byte(`["Dzień dobry, tu SQ9TN"]`))
		}
	}))
	defer back.Close()
	trSwap(t, main.URL, back.URL)
	for _, sl := range []string{"auto", "en"} {
		n = 0
		got, err := trTranslate("Good morning, this is SQ9TN", sl, "pl")
		if err != nil || got != "Dzień dobry, tu SQ9TN" || n != 1 {
			t.Fatalf("fallback sl=%s: %q %v n=%d", sl, got, err, n)
		}
	}
	// oba zawiodły → błąd głównego endpointu
	trURL2 = main.URL
	if _, err := trTranslate("x", "auto", "pl"); err == nil {
		t.Fatal("oczekiwano błędu, gdy zawiodą oba endpointy")
	}
}
