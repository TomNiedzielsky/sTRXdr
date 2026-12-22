// SPDX-License-Identifier: GPL-3.0-only
// 22.12: wolna praca tłumacza mowy nie jest zawieszeniem programu; inne żądania HTTP nadal pilnowane.
package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestHangSkipsTranslator(t *testing.T) {
	for path, watched := range map[string]bool{"/api/translator/chunk": false, "/api/hang-test": true} {
		seen := false
		h := hangHTTP(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
			for _, o := range longOps(time.Now(), 0) {
				seen = seen || strings.Contains(o.label, path)
			}
		}))
		h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("POST", path, nil))
		if seen != watched {
			t.Errorf("%s: pilnowane=%v, ma być %v", path, seen, watched)
		}
	}
}
