package main

// Test identyczności ramek widma FT-710 (sTRXdr vs wzorzec z s710dr 2.1.1, testdata/ident_ft710_frames.json): ta sama ścieżka Parse → CURSOR→CENTER → oś k → Wire.
import (
	"encoding/json"
	"fmt"
	"hash/crc32"
	"math"
	"os"
	"path/filepath"
	"testing"
)

func TestIdentFramesFT710(t *testing.T) {
	out := os.Getenv("IDENT_FRAMES") // ustawione: zapisz wynik (do porównania z s710dr); puste: porównaj ze wzorcem s710dr 2.1.1
	res := map[string][]string{}
	files, _ := filepath.Glob("testdata/*.raw")
	var raws [][]byte
	for _, fn := range files {
		fr, err := LoadFrames(fn)
		if err != nil {
			t.Fatal(err)
		}
		raws = append(raws, fr...)
	}
	lv := make([]float64, 850)
	for i := range lv {
		lv[i] = 40 + 30*math.Sin(float64(i)/17)
	}
	for sp := byte(0); sp < 10; sp++ {
		for _, op := range []byte{0, 1, 2, 3} {
			raws = append(raws, BuildFrame(lv, 7074000+uint32(sp)*1000, sp, op, 120))
		}
	}
	for i, raw := range raws {
		f, err := ParseFrame(raw)
		if err != nil {
			res[fmt.Sprint(i)] = []string{"err " + err.Error()}
			continue
		}
		cursorRedirect(f)
		applyAxisK(f)
		res[fmt.Sprint(i)] = []string{fmt.Sprintf("%08x", crc32.ChecksumIEEE(f.Wire(false, false))), fmt.Sprintf("%08x", crc32.ChecksumIEEE(f.Wire(false, true)))}
	}
	if out != "" {
		b, _ := json.Marshal(res)
		os.WriteFile(out, b, 0644)
		return
	}
	var want map[string][]string
	b, err := os.ReadFile("testdata/ident_ft710_frames.json")
	if err != nil {
		t.Fatal(err)
	}
	json.Unmarshal(b, &want)
	if len(want) != len(res) {
		t.Fatalf("liczba ramek %d, wzorzec %d", len(res), len(want))
	}
	for k, w := range want {
		if fmt.Sprint(w) != fmt.Sprint(res[k]) {
			t.Errorf("ramka %s różni się od s710dr 2.1.1: %v vs %v", k, res[k], w)
		}
	}
}
