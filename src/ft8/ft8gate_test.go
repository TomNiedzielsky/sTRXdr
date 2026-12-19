// Bramka „nie zepsuć” dla dekodera FT8 (decyzja Tomka 19.12.2026). Na 77 prawdziwych nagraniach (testdata):
// 1) każda stacja zdekodowana przed zmianą (testdata/zloty.txt, zapis z 19.12.2026) musi być zdekodowana dalej
// (skrócony znak <…> porównujemy bez treści – to ta sama wiadomość, zależnie od pamięci znaków nazwa bywa rozwinięta),
// 2) każdy NOWY dekod (spoza zapisu) musi być potwierdzony: jest na liście WSJT-X tego nagrania albo wszystkie jego znaki
// występują na listach WSJT-X z tej samej serii nagrań (fałszywy dekod daje przypadkowe znaki) – inaczej bramka staje,
// 3) dekodowanie jednego okna 15 s musi zmieścić się w czasie (z dużym zapasem dla wolniejszych komputerów).
// Nowy zapis (tylko po świadomej decyzji): FT8ZLOTY=1 go test -run TestGate ./ft8/
package ft8

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
	"time"
)

func gateFiles() []string {
	f, _ := filepath.Glob("testdata/*.wav")
	m, _ := filepath.Glob("testdata/20m_busy/*.wav")
	f = append(f, m...)
	sort.Strings(f)
	return f
}

var reHash = regexp.MustCompile(`<[^>]*>`)

// norm: skrócone znaki <…> porównujemy bez treści (WSJT-X pisze <...>)
func norm(m string) string { return reHash.ReplaceAllString(m, "<>") }

// confirmed: wiadomość jest na liście WSJT-X (także z dopiskiem kraju po lokatorze, np. „CQ TA6CQ KN70 AS Turkey”)
func confirmed(ref map[string]bool, m string) bool {
	m = norm(m)
	if ref[m] {
		return true
	}
	for r := range ref {
		if strings.HasPrefix(r, m+" ") {
			return true
		}
	}
	return false
}

var reGrid = regexp.MustCompile(`^([A-R]{2}[0-9]{2}|R?[+-][0-9]{2}|RR73|RRR|73|CQ|DX|<>)$`)

// seriesCalls: wszystkie słowa z list WSJT-X w katalogu nagrania
func seriesCalls(f string) map[string]bool {
	set := map[string]bool{}
	txt, _ := filepath.Glob(filepath.Join(filepath.Dir(f), "*.txt"))
	for _, p := range txt {
		for m := range wsjtx(strings.TrimSuffix(p, ".txt") + ".wav") {
			for _, w := range strings.Fields(m) {
				set[w] = true
			}
		}
	}
	return set
}

// plausible: wszystkie znaki wiadomości (poza CQ, lokatorem, raportem) są w serii
func plausible(calls map[string]bool, m string) bool {
	for _, w := range strings.Fields(norm(m)) {
		if !reGrid.MatchString(w) && !calls[w] {
			return false
		}
	}
	return true
}

// reviewed: nowe dekody sprawdzone ręcznie 19.12.2026 (druga runda): jeden znak prowadzi łączności w tym samym nagraniu
// według WSJT-X, dekod jest stabilny w 8/8 kopiach z dodanym szumem i przesunięciem do 20 ms, „W2WGK SV1JG” w dwóch nagraniach.
var reviewed = map[string]bool{"LU5HA UA9TK R-20": true, "R2GCT SQ6WZ 73": true, "W2WGK SV1JG R-20": true}

// wsjtx: wiadomości z listy WSJT-X do nagrania (znormalizowane)
func wsjtx(f string) map[string]bool {
	b, _ := os.ReadFile(strings.TrimSuffix(f, ".wav") + ".txt")
	set := map[string]bool{}
	for _, line := range strings.Split(string(b), "\n") {
		fs := strings.Fields(line)
		for k := range fs {
			if fs[k] == "~" && k+1 < len(fs) {
				set[norm(strings.Join(fs[k+1:], " "))] = true
				break
			}
		}
	}
	return set
}

func TestGate(t *testing.T) {
	gold := map[string][]string{}
	if b, err := os.ReadFile("testdata/zloty.txt"); err == nil {
		for _, l := range strings.Split(string(b), "\n") {
			if f, m, ok := strings.Cut(l, "\t"); ok {
				gold[f] = append(gold[f], m)
			}
		}
	} else if os.Getenv("FT8ZLOTY") == "" {
		t.Fatal("brak testdata/zloty.txt")
	}
	var rec strings.Builder
	lost, conf, fresh, susp, total, worst := 0, 0, 0, 0, 0, time.Duration(0)
	for _, f := range gateFiles() {
		sig := loadWav(t, f)
		t0 := time.Now()
		got := DecodeSlot(sig)
		worst = max(worst, time.Since(t0))
		ref := wsjtx(f)
		set := map[string]bool{}
		name := filepath.ToSlash(f)
		was := map[string]bool{}
		for _, m := range gold[name] {
			was[norm(m)] = true
		}
		calls := seriesCalls(f)
		for _, d := range got {
			m := strings.Join(strings.Fields(d.Text), " ")
			set[norm(m)] = true
			ok := confirmed(ref, m)
			if ok {
				conf++
			}
			if !was[norm(m)] {
				fresh++
				if !ok && !plausible(calls, m) && !reviewed[m] {
					susp++
					t.Logf("%s: nowy dekod spoza listy WSJT-X: %q", name, m)
				}
			}
			fmt.Fprintf(&rec, "%s\t%s\n", name, m)
		}
		total += len(got)
		for _, m := range gold[name] {
			if !set[norm(m)] {
				lost++
				t.Errorf("%s: zginęła stacja %q", name, m)
			}
		}
	}
	t.Logf("dekodów %d (potwierdzonych przez WSJT-X %d), nowych %d, w tym niepotwierdzonych %d; najdłuższe okno %v", total, conf, fresh, susp, worst)
	if os.Getenv("FT8ZLOTY") != "" {
		os.WriteFile("testdata/zloty.txt", []byte(rec.String()), 0o644)
		t.Logf("zapisano testdata/zloty.txt")
		return
	}
	if susp > 0 {
		t.Errorf("nowe dekody niepotwierdzone przez WSJT-X (możliwe fałszywe): %d", susp)
	}
	if worst > time.Second && !raceOn { // okno zaczyna się dekodować w 13,3 s, nadawanie w 15 s
		t.Errorf("dekodowanie okna trwa za długo: %v", worst)
	}
}
