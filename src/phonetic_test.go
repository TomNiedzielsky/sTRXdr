// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"fmt"
	"testing"
)

func TestCallsFromText(t *testing.T) {
	for _, c := range []struct {
		text string
		near []string
		want string // "ZNAK:pewność …"
	}{
		{"CQ CQ CQ, this is Sierra Quebec nine Tango November, Sierra Quebec nine Tango November calling CQ and standing by.", nil, "SQ9TN:2"},
		{"Delta Lima one Alfa Bravo Charlie", nil, "DL1ABC:2"},
		{"SQ9TN, you are five nine in Italy.", nil, "SQ9TN:2"},
		{"S-Q-9-T-N", nil, "SQ9TN:1"},                                                                 // same litery: do sprawdzenia
		{"SQ 9 TN SQ 9 TN", nil, "SQ9TN:2"},                                                           // powtórzone
		{"Stanisław Quebec dziewięć Tadeusz Natalia", nil, "SQ9TN:2"},                                 // polskie literowanie
		{"India kilo three Charlie hotel kilo", nil, "IK3CHK:2"},                                      // małe litery
		{"Golf four X-ray Yankee Zulu", nil, "G4XYZ:2"},                                               // x-ray
		{"Sierra Quebec nine Tango Novembre", nil, "SQ9TN:1"},                                         // słowo z błędem
		{"nine Tango November, over", []string{"SQ9TN"}, "SQ9TN:2"},                                   // sama końcówka + klaster
		{"nine Tango November, over", nil, ""},                                                        //
		{"Sierra Quebec nine Tango Mike", []string{"SQ9TN"}, "SQ9TN:2"},                               // jedna pomyłka poprawiona klastrem
		{"Sierra Quebec nine Tango Mike Sierra Quebec nine Tango Mike", []string{"SQ9TN"}, "SQ9TM:2"}, // powtórzone: klaster nie nadpisuje
		{"The weather here is fine, I have a one hundred watts and a dipole.", nil, ""},
		{"Dziękuję bardzo, raport pięć dziewięć, tu w Krakowie pada deszcz.", nil, ""},
		{"Thank you for the report, 73 and good DX", nil, ""},
		{"Quebec Quebec nine Alfa Bravo", nil, ""}, // nie ma takiego kraju
		{"", nil, ""},
	} {
		got := ""
		for i, g := range CallsFromText(c.text, c.near) {
			if i > 0 {
				got += " "
			}
			got += fmt.Sprintf("%s:%d", g.Call, g.Sure)
		}
		if got != c.want {
			t.Errorf("%q → %q, ma być %q", c.text, got, c.want)
		}
	}
	if g := CallsFromText("Sierra Quebec nine Tango November", nil); g[0].Country != "Poland" {
		t.Errorf("kraj: %+v", g)
	}
}

// przesłyszane cyfry dają znak „do sprawdzenia”, a podpowiedź powtórzona przez whispera na szumie nie daje żadnego
func TestCallsMisheard(t *testing.T) {
	if g := CallsFromText("QRZ this is India Kilo free Charlie Hotel Kilo, go ahead", nil); len(g) != 1 || g[0].Call != "IK3CHK" || g[0].Sure != 1 {
		t.Fatalf("free = 3: %+v", g)
	}
	if g := CallsFromText("this is Sierra Papa to Charlie Hotel Alpha, Golf 4X-ray Yankee Zulu", nil); len(g) != 2 || g[0].Call != "SP2CHA" || g[1].Call != "G4XYZ" {
		t.Fatalf("to = 2, 4X-ray: %+v", g)
	}
	if g := CallsFromText("name is Tom, hotel alpha five Juliett in the aroma", nil); len(g) != 1 || g[0].Sure != 1 {
		t.Fatalf("ucięty znak nie może być pewny: %+v", g)
	}
	if g := CallsFromText("thanks for the report, waiting for you", nil); len(g) != 0 {
		t.Fatalf("zwykła mowa: %+v", g)
	}
	if g := CallsFromText(foniaPrompt+" Delta Lima one Alfa Bravo Charlie", nil); len(g) != 0 {
		t.Fatalf("powtórzona podpowiedź: %+v", g)
	}
}
