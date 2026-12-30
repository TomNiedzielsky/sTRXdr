// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"
)

func dxDay(s string) int64 {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		panic(err)
	}
	return t.UnixMilli()
}

func TestDxOldData(t *testing.T) {
	rows := dxOldRows()
	if len(rows) < 1000 {
		t.Fatal("za krótka lista:", len(rows))
	}
	for c, rs := range rows {
		for _, r := range rs {
			if r.pfx == "" || !reLogCall.MatchString(c) || r.from != "" && len(r.from) != 8 || r.to != "" && (len(r.to) != 8 || r.to < r.from) {
				t.Errorf("%s: zły wpis %+v", c, r)
			}
		}
	}
}

// Łączności bez numeru DXCC. Drugi przypadek: nazwa, którą program sam wpisał ze znaku („Antarctica” przy 3Y0J).
func TestDxOldLog(t *testing.T) {
	for _, c := range []struct {
		call, day, country string
		dxcc               int
		want               string
	}{
		{"3Y0J", "2023-02-05", "", 0, "3Y/b"}, {"3Y0J", "2023-02-05", "Antarctica", 0, "3Y/b"},
		{"K1N", "2015-02-05", "United States", 0, "KP1"}, {"K1N", "2015-02-16", "", 0, "K"}, // po wyprawie to zwykły znak
		{"3D2AG/P", "2011-10-01", "", 0, "3D2/r"}, {"K5D", "2009-02-12", "", 0, "KP5"}, {"K5D", "2009-02-26", "", 0, "KP5"},
		{"K4M", "2009-10-12", "", 0, "KH4"}, {"K5P", "2016-01-15", "", 0, "KH5"}, {"K9W", "2013-11-05", "", 0, "KH9"},
		{"TX7M", "2011-10-20", "", 0, "FO/m"}, {"VP8ORK", "2011-01-30", "", 0, "VP8/o"}, {"VP8STI", "2016-01-20", "", 0, "VP8/s"},
		{"VP6DX", "2008-02-15", "", 0, "VP6/d"}, {"N5J", "2024-08-10", "", 0, "KH5"}, {"SV2ASP/A", "2010-01-01", "", 0, "SV/a"},
		// kraje, których brakowało w logu Bogdana (309 zamiast 317)
		{"3D2RRR", "2022-05-27", "", 0, "3D2/r"}, {"W8S", "2023-10-08", "", 0, "KH8/s"}, {"VP8PJ", "2020-02-26", "", 0, "VP8/o"}, {"3Y0K", "2026-03-05", "", 0, "3Y/b"},
		{"3Y0J", "2023-02-05", "", 13, "CE9"}, // numer z pliku jest zawsze ważniejszy
		{"SQ9TN", "2026-01-01", "", 0, "SP"},
	} {
		if p := qsoDXCC(QSO{Call: c.call, T: dxDay(c.day), Country: c.country, DXCC: c.dxcc}); p != c.want {
			t.Errorf("%s %s „%s” %d → %q, ma być %q", c.call, c.day, c.country, c.dxcc, p, c.want)
		}
	}
}

// Próbny log dawnych i nowych wypraw, bez numerów DXCC. Przed każdym wydaniem dopisujemy do niego nowe (docs/WYDANIE.md).
func TestExpeditionLog(t *testing.T) {
	b, err := os.ReadFile("testdata/wyprawy.txt")
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, l := range strings.Split(string(b), "\n") {
		f := strings.Fields(l)
		if len(f) < 3 || f[0] == "#" {
			continue
		}
		var num int
		fmt.Sscan(f[2], &num)
		want := dxccByNum()[num]
		if p := qsoDXCC(QSO{Call: f[0], T: dxDay(f[1])}); want == "" || p != want {
			t.Errorf("%s → %q, ma być %q", l, p, want)
		}
		n++
	}
	if n < 30 {
		t.Error("za krótki próbny log:", n)
	}
}

// TestMakeDxOld: tworzy dxold.txt z tabeli CQRLOG (tylko ręcznie, DXOLD=ścieżka).
func TestMakeDxOld(t *testing.T) {
	src := os.Getenv("DXOLD")
	if src == "" {
		t.Skip("bez DXOLD")
	}
	b, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	dxccNames() // wczytanie cty.dat, zanim schowamy dokładne znaki: ma zostać sam prefiks
	ex := cty.exact
	cty.exact = map[string]ctyMatch{}
	defer func() { cty.exact = ex }()
	date := `(\d{4}/\d\d/\d\d)?`
	tail := regexp.MustCompile(`^(?:` + date + `(-?)` + date + `)=(\d+)$`)
	var out strings.Builder
	out.WriteString("# Dawne wyprawy: numer DXCC, daty, znaki. Z CQRLOG ctyfiles/CallResolution.tbl (OK1RR), GPL-2.0-or-later. Opis: dxold.go\n")
	bad := 0
	for _, l := range strings.Split(string(b), "\n") {
		f := strings.Split(strings.TrimSpace(l), "|")
		m := tail.FindStringSubmatch(f[len(f)-1])
		if len(f) < 5 || m == nil {
			bad++
			continue
		}
		var n int
		fmt.Sscan(m[4], &n)
		p := dxccByNum()[n]
		if p == "" { // 0 = bez zaliczenia, pozostałe = kraje skreślone
			continue
		}
		from, to := strings.ReplaceAll(m[1], "/", ""), strings.ReplaceAll(m[3], "/", "")
		if m[2] == "" {
			to = from // jeden dzień
		}
		if to != "" && to < from {
			bad++
			continue
		}
		var cs []string
		for _, c := range strings.Fields(f[0]) {
			c, ok := strings.CutPrefix(c, "=")
			if q, _ := dxccOf(c); ok && reLogCall.MatchString(c) && q != p {
				cs = append(cs, c)
			}
		}
		if len(cs) > 0 {
			fmt.Fprintf(&out, "%d %s-%s %s\n", n, from, to, strings.Join(cs, " "))
		}
	}
	if err := os.WriteFile("dxold.txt", []byte(out.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Log("pominięte wiersze:", bad)
}
