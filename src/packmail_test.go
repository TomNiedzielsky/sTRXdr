// SPDX-License-Identifier: GPL-3.0-only
// „Spakuj dziennik do wysłania”: na komputerze przy radiu otwiera folder z zaznaczonym plikiem i podaje opis do maila.
package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestPackLogsMailCmd(t *testing.T) {
	old := openSelected
	defer func() { openSelected = old }()
	var got []string
	openSelected = func(p string) { got = append(got, p) }
	run := func(local bool) (r struct{ Type, Path, Info string }) {
		cl := &Client{Local: local, text: make(chan []byte, 4)}
		raw := []byte(`{"cmd":"packLogs"}`)
		var m cmdMsg
		json.Unmarshal(raw, &m)
		handleCmdX(nil, cl, &m, raw)
		json.Unmarshal(<-cl.text, &r)
		return
	}
	r := run(true)
	defer os.Remove(r.Path)
	if len(got) != 1 || got[0] != r.Path || r.Path == "" || !strings.HasPrefix(r.Info, "sTRXdr "+Version+" · ") {
		t.Fatalf("otwarte: %v, odpowiedź: %+v", got, r)
	}
	r = run(false)
	defer os.Remove(r.Path)
	if len(got) != 1 || r.Info != "" {
		t.Fatalf("zdalnie nie wolno otwierać folderu ani maila: %v %+v", got, r)
	}
}

func TestLogMailJS(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("brak node")
	}
	if out, err := exec.Command("node", "testdata/logmail_test.js").CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
}
