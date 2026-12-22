// SPDX-License-Identifier: GPL-3.0-only
// Licznik kliknięć w kawę (coffeehit.go): co wychodzi, z jakich miejsc, i że wyłącznik statystyk / tryb offline go blokują.
package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestCoffeeHit(t *testing.T) {
	newStatsFix(t) // czyste ustawienia statystyk, przywracane po teście
	got := make(chan string, 9)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		got <- string(b)
		w.WriteHeader(204)
	}))
	old := hitURL
	hitURL = srv.URL
	defer func() { srv.Close(); hitURL = old }()

	for _, p := range []string{"okno", "program", "telefon"} {
		if !coffeeHit(p) {
			t.Fatalf("%s: nie wysłano", p)
		}
		if g := <-got; g != "coffee:"+p { // tylko klik i miejsce, bez numeru instalacji
			t.Fatalf("wysłano %q", g)
		}
	}
	// polecenie z telefonu (nie-lokalny klient) też liczy
	handleCmdX(nil, &Client{}, &cmdMsg{Cmd: "coffeeHit", Value: "telefon"}, []byte("{}"))
	select {
	case g := <-got:
		if g != "coffee:telefon" {
			t.Fatalf("polecenie: %q", g)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("polecenie coffeeHit nic nie wysłało")
	}

	if coffeeHit("strona") || coffeeHit("cokolwiek") {
		t.Fatal("przyjęto obce miejsce")
	}
	setConfig(func(c *Config) { c.Stats.Off = true })
	if coffeeHit("okno") {
		t.Fatal("wysłano mimo wyłączonych statystyk")
	}
	setConfig(func(c *Config) { c.Stats.Off = false; c.Net.Offline = true })
	defer setConfig(func(c *Config) { c.Net.Offline = false })
	if coffeeHit("okno") {
		t.Fatal("wysłano w trybie bez internetu")
	}
	if len(got) != 0 {
		t.Fatalf("nadmiarowe zgłoszenie: %q", <-got)
	}
}
