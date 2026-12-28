// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"os"
	"reflect"
	"strings"
	"testing"
)

// Import z QRZ i eksport „tylko nowe”: zmieniają się same znaczniki, dane łączności zostają.
func TestExportNew(t *testing.T) {
	huntSetup(t, nil)
	old := desktopDirOverride
	desktopDirOverride = t.TempDir()
	defer func() { desktopDirOverride = old }()
	file := "QRZLogbook download\n<app_qrzlog_logid:3>123 <eoh>\n<call:6>EA1ABC <qso_date:8>20260102 <time_on:4>1200 <band:3>20m <mode:3>SSB <freq:6>14.200 <eor>\n" +
		"<call:6>DL1ABC <qso_date:8>20260103 <time_on:4>1300 <band:3>40m <mode:2>CW <freq:5>7.010 <eor>\n"
	if !fromQRZ(file) || fromQRZ("sTRXdr log export\n<call:6>EA1ABC") {
		t.Error("rozpoznanie pliku QRZ")
	}
	qs := ParseADIF(file)
	if len(qs) != 2 {
		t.Fatalf("plik: %v", qs)
	}
	logbook.Add(QSO{Call: "DL1ABC", T: qs[1].T, Freq: 7010000, Mode: "CW", Band: "40m", Name: "Hans"}) // była już w programie
	if _, _, err := logbook.AddMany(qs[:1]); err != nil {
		t.Fatal(err)
	}
	mine, _ := logbook.Add(QSO{Call: "SP9AGB", Freq: 3700000, Mode: "LSB", Band: "80m"})
	before := logbook.List()
	if err := logbook.markOnQRZ(qs); err != nil {
		t.Fatal(err)
	}
	after := logbook.List()
	for i := range after {
		after[i].Uploaded = false
	}
	if !reflect.DeepEqual(before, after) {
		t.Error("oznaczenie zmieniło dane łączności")
	}
	export := func(only bool) string {
		p, err := ExportADIFDesktop(only)
		if err != nil {
			t.Fatal(err)
		}
		b, _ := os.ReadFile(p)
		return string(b)
	}
	if s := export(true); strings.Count(s, "<EOR>") != 1 || !strings.Contains(s, "SP9AGB") {
		t.Errorf("tylko nowe:\n%s", s)
	}
	if n := len(newQSOs(logbook.List())); n != 0 {
		t.Errorf("po eksporcie nowych: %d", n)
	}
	if s := export(false); strings.Count(s, "<EOR>") != 3 {
		t.Errorf("cały log:\n%s", s)
	}
	// poprawiona łączność znów jest nowa, zmiana samej uwagi – nie
	q := logbook.List()[0]
	for _, x := range logbook.List() {
		if x.ID == mine.ID {
			q = x
		}
	}
	q.Note = "uwaga"
	logbook.Update(q)
	if n := len(newQSOs(logbook.List())); n != 0 {
		t.Errorf("po uwadze: %d", n)
	}
	q.Call = "SP9AGC"
	logbook.Update(q)
	if n := len(newQSOs(logbook.List())); n != 1 {
		t.Errorf("po zmianie znaku: %d", n)
	}
}
