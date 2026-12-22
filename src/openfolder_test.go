// SPDX-License-Identifier: GPL-3.0-only
// 3.2.0: polecenie openExeDir – otwiera folder programu (biblioteki FTDI), tylko z komputera przy radiu.
package main

import (
	"encoding/json"
	"testing"
)

func TestOpenExeDirCmd(t *testing.T) {
	old := openFolder
	defer func() { openFolder = old }()
	got := []string{}
	openFolder = func(d string) { got = append(got, d) }
	run := func(local bool) string {
		cl := &Client{Local: local, text: make(chan []byte, 4)}
		raw := []byte(`{"cmd":"openExeDir"}`)
		var m cmdMsg
		json.Unmarshal(raw, &m)
		if !handleCmdX(nil, cl, &m, raw) {
			t.Fatal("polecenie openExeDir nieobsłużone")
		}
		if len(cl.text) > 0 {
			return string(<-cl.text)
		}
		return ""
	}
	if r := run(false); len(got) != 0 || r == "" {
		t.Fatalf("zdalnie nie wolno otwierać folderu: %v %s", got, r)
	}
	run(true)
	if len(got) != 1 || got[0] != exeDir() {
		t.Fatalf("folder: %v, oczekiwany %s", got, exeDir())
	}
}

// 22.12: okno folderu na wierzchu – wybór właściwego okna Eksploratora.
func TestPickFolderWindow(t *testing.T) {
	dir := "/dane/zestawy-audio"
	before := map[uintptr]string{1: "Dokumenty", 2: "zestawy-audio"}
	with := func(h uintptr, title string) map[uintptr]string {
		m := map[uintptr]string{1: "Dokumenty", 2: "zestawy-audio"}
		m[h] = title
		return m
	}
	for _, c := range []struct {
		name string
		now  map[uintptr]string
		want uintptr
	}{
		{"jeszcze nic nowego", before, 0},
		{"nowe okno", with(3, "zestawy-audio – Eksplorator plików"), 3},
		{"nowe okno jeszcze bez tytułu", with(3, ""), 3},
		{"karta w istniejącym oknie", with(1, "Zestawy-Audio"), 1},
	} {
		if got := pickFolderWindow(before, c.now, dir); got != c.want {
			t.Errorf("%s: %d, ma być %d", c.name, got, c.want)
		}
	}
	if got := pickFolderWindow(nil, before, dir); got != 2 {
		t.Errorf("folder już otwarty: %d, ma być 2", got)
	}
}
