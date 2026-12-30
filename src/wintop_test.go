// SPDX-License-Identifier: GPL-3.0-only
// Kula DX zawsze na wierzchu: polecenie winTop tylko z komputera przy radiu i tylko dla okien programu; test przewijania czatów (web/chatscroll.js).
package main

import (
	"encoding/json"
	"os/exec"
	"testing"
)

func TestWinTopCmd(t *testing.T) {
	old := winTop
	defer func() { winTop = old }()
	got := ""
	winTop = func(title string, on bool) {
		got = title
		if on {
			got += "+"
		}
	}
	run := func(local bool, title string, on bool) string {
		got = ""
		raw, _ := json.Marshal(map[string]any{"cmd": "winTop", "value": title, "on": on})
		var m cmdMsg
		json.Unmarshal(raw, &m)
		if !handleCmdX(nil, &Client{Local: local, text: make(chan []byte, 4)}, &m, raw) {
			t.Fatal("polecenie winTop nieobsłużone")
		}
		return got
	}
	for _, c := range []struct {
		local bool
		title string
		on    bool
		want  string
	}{
		{true, "sTRXdr – Kula DX", true, "sTRXdr – Kula DX+"},
		{true, "sTRXdr – Kula DX", false, "sTRXdr – Kula DX"},
		{false, "sTRXdr – Kula DX", true, ""}, // zdalnie
		{true, "Bank – logowanie", true, ""},  // obce okno
		{true, "sTRXdr – ", true, ""},
	} {
		if r := run(c.local, c.title, c.on); r != c.want {
			t.Errorf("%+v: %q", c, r)
		}
	}
}

func TestChatScrollJS(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("brak node")
	}
	if out, err := exec.Command("node", "testdata/chatscroll_test.js").CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
}
