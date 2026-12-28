// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// 2.1.0 KRYTYCZNE: eksport logu ma brać znak i lokator z ustawień użytkownika, nigdy SQ9TN.
func TestExportUsesUserCallsign(t *testing.T) {
	dataDirOverride = t.TempDir()
	desktopDirOverride = t.TempDir()
	defer func() { dataDirOverride, desktopDirOverride = "", "" }()
	old := getConfig()
	defer setConfig(func(c *Config) { *c = old })
	setConfig(func(c *Config) {
		*c = defaultConfig()
		c.Station.Call, c.Station.Grid, c.Cluster.Call = "SP1ABC", "JO73AB", "SP1ABC"
	})
	lb := &Logbook{}
	logbookSave := logbook
	logbook = lb
	defer func() { logbook = logbookSave }()
	if _, err := lb.Add(QSO{Call: "DL1XYZ", Freq: 14250000, Mode: "USB", Contest: "CQWPX-SSB", Note: "fajne QSO"}); err != nil {
		t.Fatal(err)
	}
	a := lb.ADIF()
	for _, want := range []string{"<STATION_CALLSIGN:6>SP1ABC", "<OPERATOR:6>SP1ABC", "<MY_GRIDSQUARE:6>JO73AB", "<COMMENT:9>fajne QSO"} {
		if !strings.Contains(a, want) {
			t.Errorf("ADIF bez %q:\n%s", want, a)
		}
	}
	p, err := ExportCabrillo("CQWPX-SSB", "", "SINGLE-OP ALL LOW")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(filepath.Base(p), "SP1ABC-") {
		t.Errorf("nazwa pliku Cabrillo: %s", p)
	}
	cb, _ := os.ReadFile(p)
	for _, want := range []string{"CALLSIGN: SP1ABC", "OPERATORS: SP1ABC", "GRID-LOCATOR: JO73AB"} {
		if !strings.Contains(string(cb), want) {
			t.Errorf("Cabrillo bez %q:\n%s", want, cb)
		}
	}
	ap, err := ExportADIFDesktop(false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(filepath.Base(ap), "SP1ABC-") {
		t.Errorf("nazwa pliku ADIF: %s", ap)
	}
	ab, _ := os.ReadFile(ap)
	for name, s := range map[string]string{"ADIF": a, "ADIF plik": string(ab), "Cabrillo": string(cb)} {
		if strings.Contains(s, "SQ9TN") || strings.Contains(s, "JO90") {
			t.Errorf("%s zawiera znak/lokator autora:\n%s", name, s)
		}
	}
	// bez ustawionego znaku: brak cudzego znaku, Cabrillo odmawia
	setConfig(func(c *Config) { c.Station.Call, c.Cluster.Call, c.Station.Grid = "", "", "" })
	if s := lb.ADIF(); strings.Contains(s, "SQ9TN") || strings.Contains(s, "STATION_CALLSIGN") {
		t.Errorf("ADIF bez znaku w ustawieniach:\n%s", s)
	}
	if _, err := ExportCabrillo("CQWPX-SSB", "", ""); err == nil {
		t.Error("Cabrillo bez znaku stacji powinien zwrócić błąd")
	}
}

func TestDefaultConfigNoAuthorCall(t *testing.T) {
	c := defaultConfig()
	if c.Station.Call != "" || c.Cluster.Call != "" || c.Station.Grid != "" {
		t.Fatalf("domyślna konfiguracja ma znak/lokator: %+v %+v", c.Station, c.Cluster.Call)
	}
}

func TestMigrateCallsign(t *testing.T) {
	cases := []struct{ st, cl, wantSt, wantCl string }{
		{"SQ9TN", "SP7GRV", "SP7GRV", "SP7GRV"}, // znak wpisany tylko w klastrze (do 2.0.5 Station zostawał SQ9TN)
		{"SP7GRV", "SQ9TN", "SP7GRV", "SP7GRV"}, // znak wpisany tylko w stacji
		{"SQ9TN", "SQ9TN", "SQ9TN", "SQ9TN"},    // autor programu – bez zmian
		{"", "sp1abc", "SP1ABC", "SP1ABC"},
		{"SP1ABC", "", "SP1ABC", "SP1ABC"},
		{"SP1ABC", "SP1ABC/P", "SP1ABC", "SP1ABC"}, // 2.0.0: znak tylko w Stacja i QRZ – klaster używa tego samego
	}
	for _, k := range cases {
		var c Config
		c.Station.Call, c.Cluster.Call = k.st, k.cl
		migrateCallsign(&c)
		if c.Station.Call != k.wantSt || c.Cluster.Call != k.wantCl {
			t.Errorf("%q/%q → %q/%q, oczekiwano %q/%q", k.st, k.cl, c.Station.Call, c.Cluster.Call, k.wantSt, k.wantCl)
		}
	}
}

func TestLogEditBackupImport(t *testing.T) {
	dataDirOverride = t.TempDir()
	defer func() { dataDirOverride = "" }()
	lb := &Logbook{}
	t0 := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC).UnixMilli()
	q, _ := lb.Add(QSO{Call: "DL1XYZ", T: t0, Freq: 14250000, Mode: "USB", RstS: "59", RstR: "57"})
	// edycja: komentarz i znak
	q.Note, q.Call = "test komentarza", "DL2XYZ"
	if _, err := lb.Update(q); err != nil {
		t.Fatal(err)
	}
	lb2 := &Logbook{}
	lb2.Load()
	if l := lb2.List(); len(l) != 1 || l[0].Note != "test komentarza" || l[0].Call != "DL2XYZ" || l[0].Band != "20m" {
		t.Fatalf("po edycji: %+v", l)
	}
	if _, err := lb.Update(QSO{ID: 12345, Call: "DL1ABC"}); err == nil {
		t.Fatal("edycja nieistniejącego QSO")
	}
	// kopia zapasowa
	p, err := lb.Backup("test")
	if err != nil || p == "" {
		t.Fatalf("kopia: %v %q", err, p)
	}
	if _, err := os.Stat(strings.TrimSuffix(p, ".adi") + ".json"); err != nil {
		t.Fatal(err)
	}
	if time.Since(lastBackupTime()) > time.Minute {
		t.Fatal("lastBackupTime")
	}
	// import ADIF: jeden duplikat (to samo QSO ±10 min), jedno nowe, jedno powtórzone w pliku
	adif := "nagłówek <ADIF_VER:5>3.1.4 <EOH>\n" +
		"<CALL:6>DL2XYZ <QSO_DATE:8>20261201 <TIME_ON:4>1205 <BAND:3>20m <MODE:3>SSB <SUBMODE:3>USB <FREQ:9>14.250000 <RST_SENT:2>59 <RST_RCVD:2>57 <EOR>\n" +
		"<call:5>OK1AB <qso_date:8>20261201 <time_on:6>130000 <band:3>40m <mode:2>CW <freq:5>7.012 <rst_sent:3>599 <rst_rcvd:3>579 <comment:5>hello <gridsquare:4>JO70 <EOR>\n" +
		"<CALL:5>OK1AB <QSO_DATE:8>20261201 <TIME_ON:6>130300 <BAND:3>40m <MODE:2>CW <FREQ:5>7.012 <EOR>\n"
	qs, format, err := ParseLogFile(adif)
	if err != nil || format != "ADIF" || len(qs) != 3 {
		t.Fatalf("ADIF: %v %s %+v", err, format, qs)
	}
	if qs[0].Mode != "USB" || qs[1].Note != "hello" || qs[1].Grid != "JO70" || qs[1].Freq != 7012000 || qs[1].RstS != "599" {
		t.Fatalf("pola ADIF: %+v", qs)
	}
	items := lb.PrepareImport(qs)
	if !items[0].Dup || items[1].Dup || !items[2].Dup {
		t.Fatalf("duplikaty: %+v", items)
	}
	var sel []QSO
	for _, it := range items {
		if !it.Dup {
			sel = append(sel, it.QSO)
		}
	}
	if n, _, err := lb.AddMany(sel); err != nil || n != 1 {
		t.Fatalf("AddMany: %d %v", n, err)
	}
	if l := lb.List(); len(l) != 2 {
		t.Fatalf("po imporcie: %d", len(l))
	}
	// Cabrillo
	cab := "START-OF-LOG: 3.0\r\nCALLSIGN: SP1ABC\r\nQSO: 14025 CW 2026-12-02 0901 SP1ABC        599 001    DL5AAA        599 017\r\nQSO:  3750 PH 2026-12-02 0910 SP1ABC 59 002 OK2BB 57 033 0\r\nEND-OF-LOG:\r\n"
	cq, format, err := ParseLogFile(cab)
	if err != nil || format != "Cabrillo" || len(cq) != 2 {
		t.Fatalf("Cabrillo: %v %s %+v", err, format, cq)
	}
	if cq[0].Call != "DL5AAA" || cq[0].RstS != "599" || cq[0].ExS != "001" || cq[0].ExR != "017" || cq[0].Freq != 14025000 || cq[0].Mode != "CW" {
		t.Fatalf("Cabrillo QSO 1: %+v", cq[0])
	}
	if cq[1].Call != "OK2BB" || cq[1].Mode != "SSB" || cq[1].RstR != "57" || cq[1].ExR != "033" {
		t.Fatalf("Cabrillo QSO 2: %+v", cq[1])
	}
	if _, _, err := ParseLogFile("to nie jest log"); err == nil {
		t.Fatal("nieznany format")
	}
}
