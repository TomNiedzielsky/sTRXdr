// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"os"
	"path/filepath"
	"testing"

	"sq9tn/strxdr/sstv"
)

// Nadawanie SSTV: wymaga włączonego nadawania, okna audio i trybu SSTV; limit czasu.
func TestSSTVTxChecks(t *testing.T) {
	m := sstv.ByName("Martin M1")
	if err := sstvTxCheck(m); err == nil {
		t.Fatal("nadawanie SSTV bez zezwolenia")
	}
	if _, err := sstvTx("Martin M1", 10, 10, make([]byte, 300)); err == nil {
		t.Fatal("zły rozmiar obrazu przyjęty")
	}
	if c := defaultSSTVConf(); c["MD0"] != "MD0C" || c["EX010414"] != "EX0104141" {
		t.Fatalf("SSTV conf: %v", c)
	}
}

// Odbiór → zapis do galerii (PNG + index.json).
func TestSSTVGallery(t *testing.T) {
	dataDirOverride = t.TempDir()
	defer func() { dataDirOverride = "" }()
	it := SSTVItem{T: 1764356400, F: 14230000, Mode: "Robot 36", W: 320, H: 240, Complete: true}
	img := &sstv.Image{W: 320, H: 240, Pix: make([]uint8, 320*240*3)}
	if err := sstvSave(&it, img); err != nil {
		t.Fatal(err)
	}
	l := sstvList()
	if len(l) != 1 || l[0].File != "20251128-190000_Robot-36_14230.png" {
		t.Fatalf("galeria: %+v", l)
	}
	if !sstvFileRe.MatchString(l[0].File) || sstvFileRe.MatchString("../x.png") {
		t.Fatal("walidacja nazw")
	}
	if _, err := os.Stat(sstvDir() + "/" + l[0].File); err != nil {
		t.Fatal(err)
	}
}

// Pełna ścieżka odbioru: audio (PCM16 16 kHz jak z hosta audio) → dekoder → obraz w galerii, tryb z VIS.
func TestSSTVRxPath(t *testing.T) {
	dataDirOverride = t.TempDir()
	defer func() { dataDirOverride = "" }()
	m := sstv.ByName("Robot 36")
	im := &sstv.Image{W: m.W, H: m.H, Pix: make([]uint8, m.W*m.H*3)}
	for i := range im.Pix {
		im.Pix[i] = uint8(i % 251)
	}
	sig := sstv.Encode(m, im, 16000)
	sstvRxStart()
	defer sstvRxStop()
	pcm := make([]int16, 0, len(sig)+32000)
	pcm = append(pcm, make([]int16, 16000)...)
	for _, v := range sig {
		pcm = append(pcm, int16(v*12000))
	}
	pcm = append(pcm, make([]int16, 16000)...)
	for i := 0; i < len(pcm); i += 640 {
		e := i + 640
		if e > len(pcm) {
			e = len(pcm)
		}
		sstvPush(pcm[i:e])
	}
	l := sstvList()
	if len(l) != 1 || l[0].Mode != "Robot 36" || !l[0].Complete {
		t.Fatalf("galeria po odbiorze: %+v", l)
	}
	if getConfig().SSTV.LastMode != "Robot 36" {
		t.Fatalf("ostatni tryb: %q", getConfig().SSTV.LastMode)
	}
}

// 2.0.0: podgląd ciągły przed VIS (szum) i usuwanie z galerii tylko nazw z galerii.
func TestSSTVIdlePreviewAndDelete(t *testing.T) {
	d := sstv.NewDecoder(16000)
	rows := 0
	d.OnIdle = func(r []uint8) {
		if len(r) != sstv.IdleW {
			t.Fatalf("szerokość %d", len(r))
		}
		rows++
	}
	noise := make([]float32, 16000) // 1 s szumu
	s := uint32(1)
	for i := range noise {
		s = s*1664525 + 1013904223
		noise[i] = float32(int32(s>>8)%2000) / 4000
	}
	d.Write(noise)
	if rows < 3 {
		t.Fatalf("podgląd: %d wierszy z 1 s", rows)
	}
	dataDirOverride = t.TempDir()
	t.Cleanup(func() { dataDirOverride = "" })
	ok := "20261205-120000_Martin-M1_14230.png"
	os.WriteFile(filepath.Join(sstvDir(), ok), []byte("x"), 0o644)
	if n := sstvDelete([]string{ok, "../sTRXdr.json", "x.png"}); n != 1 {
		t.Fatalf("usunięto %d", n)
	}
}
