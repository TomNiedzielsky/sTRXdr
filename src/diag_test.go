// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"
)

func TestDiagVFOCmd(t *testing.T) {
	yes := []string{"FA014250000;", "FB007100000;", "UP;", "DN;", "BU0;", "MD01;", "SC1;", "BS03;", "MC001;", "FT2;", "VS1;", "AB;", "CF0010+0100;"}
	no := []string{"FA;", "FB;", "MD0;", "SM0;", "RM1;", "IF;", "TX;", "ID;", "FT;", "ST;", "CF000;", "AI;"}
	for _, c := range yes {
		if !diagVFOCmd(c) {
			t.Errorf("%q powinno być logowane zawsze", c)
		}
	}
	for _, c := range no {
		if diagVFOCmd(c) {
			t.Errorf("%q to odczyt – nie VFO", c)
		}
	}
}

func TestDiagFileCRLFAndRotation(t *testing.T) {
	dir := t.TempDir()
	old := dataDirOverride
	dataDirOverride = dir
	defer func() { dataDirOverride = old }()
	d := &diagLog{txN: map[string]int{}, rxN: map[string]int{}}
	d.mu.Lock()
	d.line("próba ąę")
	d.mu.Unlock()
	b, _ := os.ReadFile(diagPath())
	if !strings.HasPrefix(string(b), "\xef\xbb\xbf") || !strings.HasSuffix(string(b), "\r\n") || strings.Contains(strings.ReplaceAll(string(b), "\r\n", ""), "\n") {
		t.Fatalf("zły format pliku: %q", b)
	}
	d.mu.Lock()
	d.size = diagMaxBytes + 1
	d.line("po rotacji")
	d.mu.Unlock()
	if _, err := os.Stat(strings.TrimSuffix(diagPath(), ".txt") + "-1.txt"); err != nil {
		t.Fatalf("brak pliku po rotacji: %v", err)
	}
	b, _ = os.ReadFile(diagPath())
	if !strings.Contains(string(b), "po rotacji") || strings.Contains(string(b), "próba") {
		t.Fatalf("po rotacji nowy plik ma zawierać tylko nowe linie: %q", b)
	}
}

func TestDiagWindowAndSource(t *testing.T) {
	dir := t.TempDir()
	old := dataDirOverride
	dataDirOverride = dir
	defer func() { dataDirOverride = old }()
	diag.mu.Lock()
	if diag.f != nil {
		diag.f.Close()
		diag.f = nil
	}
	diag.mu.Unlock()
	diagConnected("COM9", 38400, 1, true)
	diagTX("SM0;", []byte("SM0;"), "odpytywanie")
	diagTX("FA014250000;", []byte("FA014250000;"), "tune←test")
	diagRX("SM0123")
	diagRX("?")
	diag.mu.Lock()
	diag.connAt = time.Now().Add(-5 * time.Minute) // po oknie 2 min
	diag.mu.Unlock()
	diagTX("SM0;", []byte("SM0;"), "odpytywanie")
	diagTX("FA014270100;", []byte("FA014270100;"), "tune←po-oknie") // skok > 5 kHz: zawsze osobny wpis
	b, _ := os.ReadFile(diagPath())
	s := string(b)
	for _, w := range []string{"TX  SM0;", "TX* FA014250000;   src=tune←test", "RX   SM0123", "RX!! \"?\"", "TX* FA014270100;   src=tune←po-oknie"} {
		if !strings.Contains(s, w) {
			t.Errorf("brak %q w:\n%s", w, s)
		}
	}
	if strings.Count(s, "TX  SM0;") != 1 {
		t.Errorf("odpytywanie po oknie nie ma być logowane:\n%s", s)
	}
	if c := diagCaller(); !strings.Contains(c, "TestDiagWindowAndSource") {
		t.Errorf("diagCaller=%q", c)
	}
}

// 1.0.4: zgoda na sweep nie jest zapisywana w pliku – po restarcie sweep (przestrajanie VFO A) jest zawsze wyłączony.
func TestSweepOKNotPersisted(t *testing.T) {
	var c Config
	c.Radio.Scope, c.Radio.SweepOK = "sweep", true
	b, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "sweepOk") {
		t.Fatalf("SweepOK nie może trafić do pliku: %s", b)
	}
	var d Config
	if err := json.Unmarshal(b, &d); err != nil {
		t.Fatal(err)
	}
	d.Radio.Model = "ftdx101d"
	normalizeRadio(&d)
	if d.Radio.Scope != "none" {
		t.Fatalf("po restarcie scope=%q, chcemy none", d.Radio.Scope)
	}
}
