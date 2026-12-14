// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"encoding/hex"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// 2.2.0 (t637, PLAN-T607 E1.6): przycisk SPAN w oknie → {"cmd":"cat"} → Cat.Set → kolejka → sterownik IC-7300 →
// dokładne ramki CI-V na porcie: 27 15 00 + span ± (s. 19-14), 27 14 00 00/01 (Center/Fixed).
func runUICat(t *testing.T, cmds []string, keyOn bool, prep func(d *ic7300Drv)) (written []string, replies []string) {
	t.Helper()
	setConfig(func(c *Config) { c.Radio.Model = "ic7300"; c.Radio.CIVAddr = 0x94 })
	defer setConfig(func(c *Config) { c.Radio.Model = "ft710" })
	oldGap := civGap
	civGap = 0
	defer func() { civGap = oldGap }()
	p := &capPort{}
	d := newIC7300(0x94)
	if prep != nil {
		prep(d)
	}
	old := cat
	cat = &Cat{port: p, drv: d, wake: make(chan struct{}, 1), keyOn: keyOn, st: RigState{Width: -1, Connected: true}}
	defer func() { cat = old }()
	cl := &Client{Local: true, text: make(chan []byte, 16)}
	for _, v := range cmds {
		raw, _ := json.Marshal(map[string]string{"cmd": "cat", "value": v})
		var m cmdMsg
		json.Unmarshal(raw, &m)
		if !handleCmdX(nil, cl, &m, raw) {
			t.Fatalf("%s: polecenie cat nieobsłużone", v)
		}
	}
	for len(cl.text) > 0 {
		replies = append(replies, string(<-cl.text))
	}
	stop := make(chan struct{})
	go cat.poller(stop)
	time.Sleep(250 * time.Millisecond)
	close(stop)
	time.Sleep(60 * time.Millisecond)
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, w := range p.w {
		h := hex.EncodeToString([]byte(w))
		if strings.Contains(h, "fefe94e027") { // tylko ramki widma (odpytywanie pomijamy)
			written = append(written, h)
		}
	}
	return
}

func TestIC7300SpanButtonsSendCIV(t *testing.T) {
	// przyciski SPAN w oknie (data-v): 3=10k … 9=1M; „wycinek” (8c) wysyła oficjalne 500k (SS05 8)
	ui := map[string]string{"3": "0050000000", "4": "0000010000", "5": "0050020000", "6": "0000050000",
		"7": "0000100000", "8": "0000250000", "8c": "0000250000", "9": "0000500000"} // ±5k … ±500k (BCD od 1 Hz)
	for v, bcd := range ui {
		idx := strings.TrimSuffix(v, "c")
		w, rep := runUICat(t, []string{"SS05" + idx + "0000;"}, false, nil)
		want := "fefe94e0271500" + bcd + "fd"
		if len(w) != 1 || w[0] != want || len(rep) != 0 {
			t.Fatalf("SPAN %s: ramki %v (oczekiwane %s), odpowiedzi %v", v, w, want, rep)
		}
	}
	w, _ := runUICat(t, []string{"SS0640000;", "SS06A0000;"}, false, nil)
	if len(w) != 2 || w[0] != "fefe94e0271400"+"00fd" || w[1] != "fefe94e0271400"+"01fd" {
		t.Fatalf("CENTER/FIX: %v", w)
	}
}

// Radio w trybie Fixed (z ramki widma 27 00): przed 27 15 idzie 27 14 00 00 (span działa tylko w Center/SCROLL-C).
func TestIC7300SpanInFixedModeSwitchesToCenter(t *testing.T) {
	w, _ := runUICat(t, []string{"SS0560000;"}, false, func(d *ic7300Drv) { d.scStart, d.scEnd, d.scCenter = 7000000, 7300000, false })
	if len(w) != 2 || w[0] != "fefe94e0271400"+"00fd" || w[1] != "fefe94e0271500"+"0000050000"+"fd" {
		t.Fatalf("Fixed → Center + span: %v", w)
	}
	w, _ = runUICat(t, []string{"SS0560000;"}, false, func(d *ic7300Drv) { d.scStart, d.scEnd, d.scCenter = 7024000, 7124000, true })
	if len(w) != 1 || w[0] != "fefe94e0271500"+"0000050000"+"fd" {
		t.Fatalf("Center: %v", w)
	}
}

// Klik SPAN w trakcie nadawania (np. FT8 Auto TX) – ramka idzie (tylko wyświetlanie); QSY/emisja nadal zablokowane.
func TestIC7300SpanDuringTX(t *testing.T) {
	w, rep := runUICat(t, []string{"SS0550000;", "MD03;"}, true, nil)
	if len(w) != 1 || w[0] != "fefe94e0271500"+"0050020000"+"fd" {
		t.Fatalf("SPAN przy TX: %v", w)
	}
	if len(rep) != 1 || !strings.Contains(rep[0], "cat_err") {
		t.Fatalf("MD przy TX musi być odrzucone z komunikatem: %v", rep)
	}
	for _, c := range []string{"SS0550000;", "SS0640000;", "SS06A0000;"} {
		if !catCmdOKWhileKeyOn(c) {
			t.Fatalf("%s powinno przejść przy TX", c)
		}
	}
	for _, c := range []string{"SS05;", "SS0B0000;", "FA007074000;", "MD04;", "BS03;"} {
		if catCmdOKWhileKeyOn(c) {
			t.Fatalf("%s nie może przejść przy TX", c)
		}
	}
}
