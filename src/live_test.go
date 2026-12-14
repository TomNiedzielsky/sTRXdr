// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"io"
	"os"
	"testing"
)

// S710_LIVE=1 go test -run TestLiveSources -v  — pobiera prawdziwe dane (tylko odczyt).
func TestLiveSources(t *testing.T) {
	if os.Getenv("S710_LIVE") == "" {
		t.Skip("S710_LIVE nie ustawione")
	}
	get := func(u string) []byte {
		r, err := httpCl.Get(u)
		if err != nil {
			t.Fatalf("%s: %v", u, err)
		}
		defer r.Body.Close()
		b, _ := io.ReadAll(r.Body)
		return b
	}
	a, err := ParseDXSummit(get("https://www.dxsummit.fi/api/v1/spots?limit=500"))
	t.Logf("DXSummit: %d spotów, err %v", len(a), err)
	h := ParseHamQTH(string(get("https://www.hamqth.com/dxc_csv.php?limit=500")))
	t.Logf("HamQTH: %d", len(h))
	s, err := ParseSpothole(get("https://spothole.app/api/v3/spots?limit=500&max_age=1800"))
	t.Logf("Spothole: %d err %v", len(s), err)
	for _, l := range [][]*Spot{a, h, s} {
		if len(l) == 0 {
			t.Error("puste źródło")
			continue
		}
		x := l[0]
		t.Logf("  %s %d %s %s md=%s", x.Src, x.Freq, x.Call, x.Comment, ModeOf(float64(x.Freq)/1000, x.Comment, ""))
	}
}
