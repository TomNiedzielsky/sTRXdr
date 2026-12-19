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
