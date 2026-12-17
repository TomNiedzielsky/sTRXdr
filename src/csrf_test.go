// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// 3.0.5: obca strona w przeglądarce nie może wysłać polecenia do programu (CSRF), choć żądanie idzie z 127.0.0.1.
// Okno programu, telefon (ta sama strona) i programy bez przeglądarki działają jak dotąd.
func TestCrossOriginBlocked(t *testing.T) {
	ok := authMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) }))
	try := func(method string, hdr map[string]string) int {
		r := httptest.NewRequest(method, "http://127.0.0.1:8712/api/ftdilib", nil)
		r.RemoteAddr = "127.0.0.1:50000"
		for k, v := range hdr {
			r.Header.Set(k, v)
		}
		w := httptest.NewRecorder()
		ok.ServeHTTP(w, r)
		return w.Code
	}
	evil := map[string]string{"Origin": "https://zla.example", "Sec-Fetch-Site": "cross-site"}
	if c := try("POST", evil); c != http.StatusForbidden {
		t.Fatal("POST z obcej strony przepuszczony:", c)
	}
	if c := try("POST", map[string]string{"Origin": "https://zla.example"}); c != http.StatusForbidden {
		t.Fatal("POST z obcym Origin (stara przeglądarka) przepuszczony:", c)
	}
	for name, h := range map[string]map[string]string{
		"okno programu":         {"Origin": "http://127.0.0.1:8712", "Sec-Fetch-Site": "same-origin"},
		"bez przeglądarki":      nil,
		"stara przeglądarka":    {"Origin": "http://127.0.0.1:8712"},
		"adres wpisany ręcznie": {"Sec-Fetch-Site": "none"},
	} {
		if c := try("POST", h); c != http.StatusNoContent {
			t.Errorf("%s: %d", name, c)
		}
	}
	if c := try("GET", evil); c != http.StatusNoContent {
		t.Error("GET (tylko odczyt) z obcej strony:", c)
	}
}
