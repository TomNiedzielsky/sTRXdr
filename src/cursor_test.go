// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"fmt"
	"hash/crc32"
	"os/exec"
	"testing"
	"time"
)

// pipelineAxis: oś po pełnej ścieżce serwera (Parse → oś k=0,93), jak w Hub.Frame.
func pipelineAxis(t *testing.T, file string) string {
	frames, err := LoadFrames(file)
	if err != nil {
		t.Fatal(err)
	}
	s := ""
	for _, raw := range frames {
		f, err := ParseFrame(raw)
		if err != nil {
			t.Fatal(err)
		}
		cursorRedirect(f)
		applyAxisK(f)
		s += fmt.Sprintf("%d %d %d %d %v %d|", f.StartHz, f.EndHz, f.VFOA, f.SpanHz, f.EdgesApprox, crc32.ChecksumIEEE(f.Bins[:]))
	}
	return s
}

// Regresja: FIX i CENTER dają dokładnie te same osie co 1.0.2 (wartości z kodu 1.0.2).
func TestFixCenterAxisUnchanged(t *testing.T) {
	for file, want := range golden102 {
		got := pipelineAxis(t, file)
		if fmt.Sprintf("%08x", crc32.ChecksumIEEE([]byte(got))) != want.crc {
			t.Errorf("%s: oś zmieniona względem 1.0.2", file)
		}
		var a, b, v, sp uint32
		fmt.Sscanf(got, "%d %d %d %d", &a, &b, &v, &sp)
		if a != want.start || b != want.end {
			t.Errorf("%s: pierwsza ramka %d..%d, w 1.0.2 %d..%d", file, a, b, want.start, want.end)
		}
	}
}

// CURSOR nieobsługiwany: ramka CURSOR → jedno polecenie SS06 (CENTER), FIX/CENTER – nic.
func TestCursorRedirect(t *testing.T) {
	fr := &fakeRig{}
	setRigOverride(fr)
	defer setRigOverride(nil)
	cursorRedirAt = time.Time{}
	for _, fam := range []byte{FamCenter, FamFixed} {
		if cursorRedirect(&Frame{Family: fam, ScopeCode: '4'}) {
			t.Fatal("FIX/CENTER przełączone")
		}
	}
	if !cursorRedirect(&Frame{Family: FamCursor, ScopeCode: '7'}) || cursorRedirect(&Frame{Family: FamCursor, ScopeCode: '7'}) {
		t.Fatal("CURSOR: oczekiwano jednego przełączenia (limit 5 s)")
	}
	if len(fr.sets) != 1 || fr.sets[0] != "SS0640000;" || !catAllowedCmd(fr.sets[0]) {
		t.Fatalf("polecenia: %v", fr.sets)
	}
}

// Widok „300k (z 500k)” i regresja okna bez przycięcia (web/viewwin.js) – wymaga node; bez node test pomijany.
func TestCwQsoJS(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("brak node")
	}
	out, err := exec.Command(node, "testdata/cwqso_test.js").CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
}

// 1.1.0: tłumaczenia PL/ENG – słowniki, klucze z HTML, brak polskich napisów poza słownikiem, kody komunikatów
func TestI18nJS(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("brak node")
	}
	out, err := exec.Command(node, "testdata/i18n_test.js").CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
}

func TestCwTipJS(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("brak node")
	}
	out, err := exec.Command(node, "testdata/cwtip_test.js").CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
}

// 1.1.1: tor audio TX (kodek USB) startuje z zapisanymi ustawieniami, bez klikania Zastosuj.
func TestTxAudioInitWithoutApply(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("brak node")
	}
	out, err := exec.Command(node, "testdata/txaudio_test.js").CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
}

func TestViewWinJS(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("brak node")
	}
	out, err := exec.Command(node, "testdata/viewwin_test.js").CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
}

// 3.0.4: kropki Peak Hold na widmie sweep (FTDX101D/FTDX10) nie zlewają się w linię (web/viewwin.js pkDots).
func TestPkDotsJS(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("brak node")
	}
	out, err := exec.Command(node, "testdata/pkdots_test.js").CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
}

var golden102 = map[string]struct {
	crc        string
	start, end uint32
}{
	"testdata/center-span-5.raw": {"4578cd1c", 7047119, 7100881},
	"testdata/fixed-mode.raw":    {"b1ba6c54", 6999248, 7020752},
}

// 2.0.0: klik w widmo (CENTER/FIX) używa tej samej osi co spot klastra, bez przesunięcia środka filtra SSB.
func TestClickClusterJS(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("brak node")
	}
	out, err := exec.Command(node, "testdata/click_test.js").CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
}

// 2.0.1: filtr śmieci PSK31 i autouzupełnianie Imię/QTH w logu (czysty JS, bez DOM).
func TestPskCleanAndLkFillJS(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("brak node")
	}
	for _, f := range []string{"testdata/pskclean_test.js", "testdata/lkfill_test.js", "testdata/sstvrx_test.js", "testdata/globe_test.js", "testdata/mtoast_test.js", "testdata/freqin_test.js", "testdata/srcchips_test.js"} {
		out, err := exec.Command(node, f).CombinedOutput()
		if err != nil {
			t.Fatalf("%s: %v\n%s", f, err, out)
		}
	}
}

func TestVfoNoneJS(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("brak node")
	}
	out, err := exec.Command(node, "testdata/vfo_none_test.js").CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
}

// 3.1.0: widmo 3D – płaszczyzna odniesienia pokrywa się z osią wykresu (web/spec3d.js).
func TestSpec3DJS(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("brak node")
	}
	out, err := exec.Command(node, "testdata/spec3d_test.js").CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
}

// Krok 5 kHz (CB na 11 m) i strzałki ↑↓ po tej samej liście co przyciski.
func TestStepList(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node")
	}
	if out, err := exec.Command(node, "testdata/step_test.js").CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
}
