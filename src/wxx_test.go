// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"math"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"sq9tn/strxdr/wefax"
)

// wxTone: dźwięk mapy: ton startu, fazowanie, mapa (sec sekund), ton końca.
func wxTone(sec float64) []int16 {
	var out []int16
	ph := 0.0
	add := func(sec float64, v func(t float64) bool) {
		for i := 0; i < int(sec*16000); i++ {
			f := 1500.0
			if v(float64(i) / 16000) {
				f = 2300
			}
			ph = math.Mod(ph+2*math.Pi*f/16000, 2*math.Pi)
			out = append(out, int16(9000*math.Sin(ph)))
		}
	}
	add(5, func(t float64) bool { return math.Mod(t*300, 1) > 0.5 })
	add(20, func(t float64) bool { return math.Mod(t/wefax.LineSec, 1) < 0.05 })
	add(sec, func(t float64) bool { return math.Mod(t/wefax.LineSec, 1) > 0.2 })
	add(4, func(t float64) bool { return math.Mod(t*450, 1) > 0.5 })
	return out
}

// Cała mapa zapisuje się sama; wyłączony moduł nic nie odbiera; polecenia wx… trafiają do modułu.
func TestWXModule(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	before, _ := filepath.Glob(filepath.Join(wxDir(), "*.png"))
	pcm := wxTone(60)
	wxPush(pcm)
	wxStart()
	wxPush(pcm)
	after, _ := filepath.Glob(filepath.Join(wxDir(), "*.png"))
	if len(after) != len(before)+1 {
		t.Fatalf("zapisanych map: %d", len(after)-len(before))
	}
	if b, _ := os.ReadFile(after[len(after)-1]); !strings.HasPrefix(string(b), "\x89PNG") {
		t.Fatal("to nie PNG")
	}
	c := &Client{Local: true}
	if !handleCmdX(nil, c, &cmdMsg{Cmd: "wxKind"}, []byte(`{"kind":"rtty"}`)) || wxState.tty == nil {
		t.Fatal("dalekopis się nie włączył")
	}
	handleWX(c, "wxKind", []byte(`{"kind":"fax"}`))
	wxPush(pcm[16000*30 : 16000*40])
	w := httptest.NewRecorder()
	handleWXNow(w, nil)
	if w.Header().Get("X-Rows") != "20" {
		t.Fatal("bieżąca mapa, linii:", w.Header().Get("X-Rows"))
	}
	wxStop()
	for _, f := range after {
		if !strings.Contains(strings.Join(before, "|"), f) {
			os.Remove(f)
		}
	}
}

// Stacje pogodowe leżą poza pasmami: po wyłączeniu modułu radio zawsze wraca na swoją częstotliwość i emisję.
func TestWXExitReturns(t *testing.T) {
	out := exitSaved("wx", map[string]string{"FA": "014218000", "MD0": "MD02"}, 7878100)
	if out["FA"] != "014218000" || out["MD0"] != "MD02" {
		t.Fatal(out)
	}
}
