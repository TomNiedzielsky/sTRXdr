// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"os/exec"
	"strings"
	"testing"
	"time"
)

// Tabele SH P3 z oficjalnych instrukcji CAT: FTDX101D 2308-L (docs/FTDX101_CAT.txt, Table 3, SSB 00–21, CW 00–18);
// 3500 i 4000 Hz (SSB 22–23, CW 20–21) – instrukcja obsługi 2406-R (do 4000 Hz), numery jak w FT-710/FTDX10 i Hamlib,
// FTDX10 2308-F (docs-222/ftdx10.txt) i FT-710 (docs/ft710.txt) – SSB 00–23.
func TestWidthTablesFromCAT(t *testing.T) {
	ssb101 := map[int]int{0: 0, 1: 300, 4: 850, 10: 1950, 11: 2100, 12: 2200, 13: 2300, 14: 2400, 17: 2700, 20: 3000, 21: 3200, 22: 3500, 23: 4000}
	for i, hz := range ssb101 {
		if ftdx101SSBW[i] != hz {
			t.Errorf("FTDX101D SSB SH00%02d = %d Hz, instrukcja %d Hz", i, ftdx101SSBW[i], hz)
		}
	}
	if len(ftdx101SSBW) != 24 || len(ftdx101CWW) != 22 {
		t.Errorf("FTDX101D długości tabel: SSB %d (24), CW/RTTY/PSK %d (22)", len(ftdx101SSBW), len(ftdx101CWW))
	}
	for i, hz := range map[int]int{1: 50, 11: 600, 12: 800, 13: 1200, 17: 2400, 18: 3000, 19: 3200, 20: 3500, 21: 4000} {
		if ftdx101CWW[i] != hz {
			t.Errorf("FTDX101D CW SH00%02d = %d Hz, instrukcja %d Hz", i, ftdx101CWW[i], hz)
		}
	}
	// FTDX10 i FT-710: SSB 12 = 2250, 13 = 2400, 23 = 4000
	for _, w := range [][]int{ftdx10Caps().SSBW, ft710SSBW} {
		if len(w) != 24 || w[12] != 2250 || w[13] != 2400 || w[14] != 2450 || w[23] != 4000 {
			t.Errorf("tabela SSB FT-710/FTDX10: %v", w)
		}
	}
	if c := newFTDX101().Caps(); c.SSBW[12] != 2200 || c.Proto != "yaesu" {
		t.Errorf("Caps FTDX101D: %v", c.SSBW)
	}
	// zakres SH w sterowniku: 101D i FTDX10 do 23
	d101, d10 := newFTDX101(), newYaesu(prof10)
	for cmd, want := range map[string]bool{"SH0012;": true, "SH0021;": true, "SH0023;": true, "SH0024;": false} {
		if d101.Supports(cmd) != want {
			t.Errorf("FTDX101D Supports(%s) != %v", cmd, want)
		}
	}
	if !d10.Supports("SH0023;") || d10.Supports("SH0024;") {
		t.Error("FTDX10: SH 00–23")
	}
}

// odczyt SH z radia (gałka WIDTH) trafia do stanu; po własnym ustawieniu przez 2,5 s liczy się tylko potwierdzenie
func TestWidthAnswerToState(t *testing.T) {
	c := &Cat{ans: map[string]string{}, ansAt: map[string]time.Time{}, setAt: map[string]time.Time{}, st: RigState{Width: -1}}
	c.handle("SH0011")
	if c.st.Width != 11 {
		t.Fatalf("SH0011 → %d", c.st.Width)
	}
	c.st.Width = 12 // ustawienie z programu (optymistycznie)
	c.setAt["SH0"] = time.Now()
	c.handle("SH0011") // spóźniona odpowiedź sprzed ustawienia
	if c.st.Width != 12 {
		t.Fatalf("stary odczyt cofnął WIDTH: %d", c.st.Width)
	}
	c.setAt["SH0"] = time.Now().Add(-3 * time.Second)
	c.handle("SH0014") // gałka WIDTH w radiu: 2400 Hz
	if c.st.Width != 14 {
		t.Fatalf("gałka radia nie widoczna: %d", c.st.Width)
	}
}

func TestWidthSyncJS(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("brak node")
	}
	out, err := exec.Command(node, "testdata/width_test.js").CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
}

// 3.0.1: odpytywanie (cat.go) podmienia odczyt na pollMid/pollSlow, gdy nowy pollIdx%6 = 2 albo 5 – tu ta sama pętla
// (z pollKeep). Yaesu: SH0 (WIDTH) i IS0 (IF SHIFT) w każdym obiegu listy (~1 s), reszta odczytów RX zostaje.
func pollSim(d Driver, rounds int) map[string]int {
	list := pollRXFor(d)
	idx, sent := 0, map[string]int{}
	for n := 0; n < rounds*len(list); n++ {
		cmd := list[idx]
		idx = (idx + 1) % len(list)
		if !pollKeep(d, cmd) && (idx%6 == 2 || idx%6 == 5) {
			continue // podmienione na pollMid/pollSlow
		}
		sent[cmd]++
	}
	return sent
}

// Wszystkie sterowniki: gałka WIDTH/SHIFT w każdym obiegu listy (~1 s), gdy sterownik ma tę funkcję i jej odczyt;
// funkcja wyłączona – odczyt jak w 3.0.0 (ta sama pętla bez pollKeep na liście bazowej).
func TestPollAllDriversKnobs(t *testing.T) {
	const rounds = 12
	seen := map[string]bool{}
	for _, id := range radioIDs {
		d := newDriver(id)
		seen[d.ID()] = true
		has := capsOf(d.ID()).Has
		base := pollRXMulti
		if d.ID() == "ft710" {
			base = pollRX
		}
		old := map[string]int{}
		for n, idx := 0, 0; n < rounds*len(base); n++ {
			cmd := base[idx]
			idx = (idx + 1) % len(base)
			if idx%6 != 2 && idx%6 != 5 {
				old[cmd]++
			}
		}
		sent := pollSim(d, rounds)
		for _, k := range pollKnobs {
			on := has[k[1]] && d.Supports(k[0])
			switch {
			case on && sent[k[0]] != rounds:
				t.Errorf("%s: %s (%s) wysłane %d razy w %d obiegach", id, k[0], k[1], sent[k[0]], rounds)
			case !on && (pollKeep(d, k[0]) || sent[k[0]] != old[k[0]]):
				t.Errorf("%s: %s (%s wyłączone) – zmienione odpytywanie", id, k[0], k[1])
			}
		}
		for c, n := range old {
			if c != "SH0;" && c != "IS0;" && sent[c] < n {
				t.Errorf("%s: %s %d razy, w 3.0.0 %d", id, c, sent[c], n)
			}
		}
		if l := len(pollRXFor(d)); time.Duration(l)*55*time.Millisecond > 1200*time.Millisecond {
			t.Errorf("%s: obieg listy %d × 55 ms > 1,2 s", id, l)
		}
	}
	for _, id := range []string{"ft710", "ftdx101d", "ftdx10", "ftdx3000", "ic7300", "ic7300mk2", "ic7610", "hamlib"} {
		if !seen[id] {
			t.Errorf("brak sterownika %s w radioIDs", id)
		}
	}
	// oczekiwane wprost (zgłoszenia 14.12.2026): Yaesu WIDTH+SHIFT, Icom WIDTH, FTDX3000 i Hamlib bez zmian
	want := map[string][2]bool{"ft710": {true, true}, "ftdx101d": {true, true}, "ftdx10": {true, true}, "ic7300": {true, false},
		"ic7300mk2": {true, false}, "ic7610": {true, false}, "ftdx3000": {false, false}, "hamlib": {false, false}}
	for id, w := range want {
		d := newDriver(id)
		if pollKeep(d, "SH0;") != w[0] || pollKeep(d, "IS0;") != w[1] {
			t.Errorf("%s: WIDTH %v SHIFT %v, oczekiwane %v", id, pollKeep(d, "SH0;"), pollKeep(d, "IS0;"), w)
		}
	}
}

// FT-710: lista s710dr 2.1.1 (pollRX) bez zmian + IS0 na końcu (świadoma zmiana 3.0.1). IC-7300: lista bez zmian, SH0 w pollKeep.
func TestPollOtherRadiosUnchanged(t *testing.T) {
	l := pollRXFor(&ft710Drv{})
	if len(l) != len(pollRX)+1 || strings.Join(l[:len(pollRX)], "") != strings.Join(pollRX, "") || l[len(l)-1] != "IS0;" || len(pollRX) != 16 {
		t.Fatalf("FT-710: lista odpytywania %v", l)
	}
	ic := newIC7300(0x94)
	l = pollRXFor(ic)
	if len(l) != 18 || &l[0] != &pollRXMulti[0] || l[len(l)-1] != "SM1;" || !pollKeep(ic, "SH0;") || pollKeep(ic, "IS0;") {
		t.Fatal("IC-7300: zmienione odpytywanie")
	}
}

// IC-7300: WIDTH (SH0 → CI-V 1A 03) w każdym obiegu (~1 s); IS0 nie (SHIFT wyłączony), reszta odczytów jak w 3.0.0.
func TestPollIC7300SendsSH(t *testing.T) {
	ic := newIC7300(0x94)
	if ic.ID() != "ic7300" || !ic.Supports("SH0;") {
		t.Fatalf("IC-7300: %s, SH0 %v", ic.ID(), ic.Supports("SH0;"))
	}
	const rounds = 12
	sent := pollSim(ic, rounds)
	if sent["SH0;"] != rounds || sent["IS0;"] != 0 {
		t.Fatalf("IC-7300: SH0 %d/%d, IS0 %d", sent["SH0;"], rounds, sent["IS0;"])
	}
	old := map[string]int{} // 3.0.0: ta sama pętla bez pollKeep
	for n, idx := 0, 0; n < rounds*len(pollRXMulti); n++ {
		cmd := pollRXMulti[idx]
		idx = (idx + 1) % len(pollRXMulti)
		if idx%6 != 2 && idx%6 != 5 {
			old[cmd]++
		}
	}
	for c, n := range old {
		if sent[c] != n {
			t.Errorf("IC-7300: %s %d razy, w 3.0.0 %d", c, sent[c], n)
		}
	}
}
