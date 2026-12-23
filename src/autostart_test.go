// SPDX-License-Identifier: GPL-3.0-only
// „Uruchamiaj razem z systemem”: polecenie autostart tylko z komputera przy radiu, a okno dostaje stan z systemu.
package main

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestAutostartCmd(t *testing.T) {
	og, os := autostartGet, autostartSet
	defer func() { autostartGet, autostartSet = og, os }()
	on, calls := false, 0
	var fail error
	autostartGet = func() bool { return on }
	autostartSet = func(v bool) error {
		calls++
		if fail == nil {
			on = v
		}
		return fail
	}
	run := func(local bool, v string) string {
		cl := &Client{Local: local, text: make(chan []byte, 4)}
		raw := []byte(`{"cmd":"autostart","value":"` + v + `"}`)
		var m cmdMsg
		json.Unmarshal(raw, &m)
		if !handleCmdX(nil, cl, &m, raw) {
			t.Fatal("polecenie autostart nieobsłużone")
		}
		s := ""
		for len(cl.text) > 0 {
			s += string(<-cl.text)
		}
		return s
	}
	if r := run(false, "on"); calls != 0 || !strings.Contains(r, "local_only") {
		t.Fatalf("zdalnie nie wolno zmieniać autostartu: %d %s", calls, r)
	}
	if r := run(true, "on"); !on || !strings.Contains(r, `"autostart":true`) {
		t.Fatalf("włączenie: %v %s", on, r)
	}
	if r := run(true, "off"); on || !strings.Contains(r, `"autostart":false`) {
		t.Fatalf("wyłączenie: %v %s", on, r)
	}
	fail = errors.New("odmowa")
	if r := run(true, "on"); !strings.Contains(r, "autostart_err") || !strings.Contains(r, `"autostart":false`) {
		t.Fatalf("błąd zapisu: %s", r)
	}
	if _, ok := PublicConfig(false)["autostart"]; ok {
		t.Fatal("zdalnie przełącznika nie ma")
	}
}
