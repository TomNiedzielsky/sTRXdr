// SPDX-License-Identifier: GPL-3.0-only
// Plik Cabrillo, gdy w logu są też zwykłe łączności i poprzednie zawody (pytanie Tomka 1.01.2027).
package main

import (
	"os"
	"strings"
	"testing"
	"time"
)

func TestCabrilloOnlyThisContest(t *testing.T) {
	dataDirOverride, desktopDirOverride = t.TempDir(), t.TempDir()
	cfg := getConfig()
	t.Cleanup(func() { setConfig(func(c *Config) { *c = cfg }); dataDirOverride, desktopDirOverride = "", "" })
	setConfig(func(c *Config) { c.Station.Call = "SP1ABC" })
	old := logbook
	logbook = &Logbook{}
	t.Cleanup(func() { logbook = old })
	now := time.Now()
	add := func(call, contest string, ago time.Duration) {
		if _, err := logbook.Add(QSO{Call: call, T: now.Add(-ago).UnixMilli(), Freq: 14250000, Mode: "USB", Contest: contest}); err != nil {
			t.Fatal(err)
		}
	}
	const day = 24 * time.Hour
	add("DL1ROK", "CQWPX-SSB", 365*day) // zeszły rok
	add("DL2PIERW", "CQWPX-SSB", 9*day) // zawody sprzed ponad tygodnia
	add("DL3OST", "CQWPX-SSB", 8*day)
	add("DL4ZWYKLA", "", 8*day) // np. z QRZ
	add("DL5INNE", "SPDX", 8*day)
	p, err := ExportCabrillo("CQWPX-SSB", "", "")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(p)
	s := string(b)
	if strings.Count(s, "\nQSO:") != 2 || strings.Index(s, "DL2PIERW") < 0 || strings.Index(s, "DL3OST") < strings.Index(s, "DL2PIERW") {
		t.Errorf("plik ma mieć 2 łączności po kolei:\n%s", s)
	}
	if _, err := ExportCabrillo("IOTA", "", ""); err == nil || !strings.Contains(err.Error(), "nie ma łączności") {
		t.Error("pusty plik zamiast komunikatu:", err)
	}
}
