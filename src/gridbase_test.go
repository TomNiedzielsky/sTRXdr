// SPDX-License-Identifier: GPL-3.0-only
// Własna baza lokatorów: co wolno zapamiętać, który lokator wygrywa, rozmowy i spoty, plik, limit, kolejność źródeł.
package main

import (
	"fmt"
	"os"
	"testing"
	"time"
)

func gridSetup(t *testing.T) {
	huntSetup(t, nil)
	old := grids
	grids = &gridBase{m: map[string]gridRec{}}
	t.Cleanup(func() { grids = old; os.Remove(gridPath()) })
}

func TestGridLearn(t *testing.T) {
	gridSetup(t)
	d := func(n int) time.Time { return time.Date(2027, 1, n, 12, 0, 0, 0, time.UTC) }
	for _, x := range []struct {
		call, grid string
		day        int
		want       string
	}{
		{"DL1ABC", "JO62", 1, "JO62"},
		{"DL1ABC", "jo62qm", 2, "JO62QM"},
		{"DL1ABC", "JO62", 3, "JO62QM"}, // krótki z tego samego pola nie psuje dokładnego
		{"DL1ABC", "JN58", 1, "JO62QM"}, // starszy nie zastępuje nowszego
		{"DL1ABC", "JN58", 4, "JN58"},   // przeprowadzka
		{"DL1ABC/P", "JO31", 5, ""},
		{"SP9AAA", "RC18SA", 1, ""}, // drugi koniec świata = pomyłka
		{"SP9AAA", "RR73", 1, ""},
		{"SP9AAA", "JO9", 1, ""},
		{"ABC", "JO90", 1, ""},
	} {
		grids.learn(x.call, x.grid, d(x.day))
		if g := grids.get(x.call); g != x.want {
			t.Errorf("%+v: jest %q", x, g)
		}
	}
	if grids.get("dl1abc ") != "JN58" {
		t.Error("małe litery")
	}
}

func TestGridTalkSpot(t *testing.T) {
	gridSetup(t)
	var g gridTalk
	for _, c := range "CQ CQ DE EA1AA EA1AA K  SP1X DE dl1abc name hans qth berlin loc: jo62qm ant dipole SP1X DE OK1AA LOC JN7" {
		g.hear(string(c))
	}
	if grids.get("DL1ABC") != "JO62QM" || grids.get("EA1AA") != "" || grids.count() != 1 {
		t.Fatal(grids.m)
	}
	grids.spot(Spot{Call: "F5AAA", Spotter: "SP9AAA", Comment: "ft8 JO90<Es>JN18 tnx", Time: time.Now().UnixMilli()})
	grids.spot(Spot{Call: "F6BBB", Spotter: "SP9AAA", Comment: "JN18 cq", Time: time.Now().UnixMilli()}) // nie wiadomo czyj
	if grids.get("F5AAA") != "JN18" || grids.get("SP9AAA") != "JO90" || grids.get("F6BBB") != "" {
		t.Fatal(grids.m)
	}
}

func TestGridFileAndOrder(t *testing.T) {
	gridSetup(t)
	logbook.Add(QSO{T: time.Now().UnixMilli(), Call: "G3ABC", Freq: 7e6, Mode: "CW", Grid: "IO91"})
	grids.learn("G4XYZ", "IO83", time.Now())
	for i := 0; i < gridMax+5; i++ { // najstarsze ponad limit wypadają
		grids.m[fmt.Sprintf("K%dA", i)] = gridRec{"FN31", int32(i % 1000)}
	}
	grids.save()
	n := grids.count()
	grids = &gridBase{m: map[string]gridRec{}}
	grids.load()
	if n != gridMax || grids.count() != gridMax || grids.get("G3ABC") != "IO91" || grids.get("G4XYZ") != "IO83" || grids.get("K0A") == "" || grids.get("K99000A") != "" {
		t.Fatal(n, grids.count(), grids.get("G3ABC"))
	}
	// log ma pierwszeństwo, baza tylko gdy nigdzie indziej nie ma
	grids.learn("G3ABC", "JO01", time.Now().Add(48*time.Hour))
	if a, b := LookupCall("G3ABC", false).Grid, LookupCall("G4XYZ", false).Grid; a != "IO91" || b != "IO83" {
		t.Fatal(a, b)
	}
}
