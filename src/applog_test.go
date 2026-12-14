package main

import (
	"bytes"
	"fmt"
	"log"
	"os"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// resetDiag: świeży dziennik w katalogu tymczasowym (globalny diag zamknięty, liczniki wyzerowane).
func resetDiag(t *testing.T) {
	t.Helper()
	old := dataDirOverride
	dataDirOverride = t.TempDir()
	diag.mu.Lock()
	if diag.f != nil {
		diag.f.Close()
		diag.f = nil
	}
	diag.size, diag.hdr, diag.vfo = 0, "", nil
	diag.mu.Unlock()
	t.Cleanup(func() {
		diag.mu.Lock()
		if diag.f != nil {
			diag.f.Close()
			diag.f = nil
		}
		diag.mu.Unlock()
		dataDirOverride = old
	})
}

func readDiag(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile(diagPath())
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// log.Printf programu ma trafiać do TEGO SAMEGO pliku co CAT (sTRXdr-diag.txt), także powód wyjścia i panika z wieloma liniami.
func TestRunLogGoesToDiag(t *testing.T) {
	resetDiag(t)
	oldW, oldF := log.Writer(), log.Flags()
	defer func() { log.SetOutput(oldW); log.SetFlags(oldF) }()
	setupRunLog(dataDir())
	log.Print("pierwszy wpis")
	log.Printf("błąd obsługi klienta: %v\n%s", "boom", "goroutine 7 [running]:\nmain.x()\n\tplik.go:1")
	log.Print("zamykanie (okno zamknięte)")
	diagTX("FA014250000;", []byte("FA014250000;"), "tune←test")
	s := readDiag(t)
	for _, w := range []string{"pierwszy wpis", "błąd obsługi klienta: boom", "goroutine 7 [running]:", "plik.go:1", "zamykanie (okno zamknięte)", "TX* FA014250000;"} {
		if !strings.Contains(s, w) {
			t.Errorf("brak %q w dzienniku:\n%s", w, s)
		}
	}
	if !strings.HasPrefix(s, "\xef\xbb\xbf20") || strings.Contains(strings.ReplaceAll(s, "\r\n", ""), "\n") {
		t.Errorf("zły format (BOM, czas, CRLF): %q", s[:60])
	}
	if _, err := os.Stat(dataDir() + "/sTRXdr.log"); err == nil {
		t.Error("nie powinno powstawać osobne sTRXdr.log")
	}
}

func TestLegacyEmptyRunLogRemoved(t *testing.T) {
	resetDiag(t)
	p := dataDir() + "/sTRXdr.log"
	os.WriteFile(p, nil, 0o644)
	removeLegacyLogs(dataDir())
	if _, err := os.Stat(p); err == nil {
		t.Fatal("pusty sTRXdr.log powinien zniknąć")
	}
	os.WriteFile(p, []byte("coś"), 0o644)
	removeLegacyLogs(dataDir())
	if _, err := os.Stat(p); err != nil {
		t.Fatal("niepusty plik nie może być usunięty")
	}
}

// Po rotacji nowy plik zaczyna się nagłówkiem sesji, a blok (np. raport zawieszenia) nie jest dzielony.
func TestDiagRotationKeepsHeaderAndBlocks(t *testing.T) {
	resetDiag(t)
	diagHeader()
	diag.mu.Lock()
	diag.size = diagMaxBytes + 1
	diag.block([]string{"=== ZAWIESZENIE test", "linia 2", "linia 3"})
	diag.mu.Unlock()
	s := readDiag(t)
	if !strings.Contains(s, "ciąg dalszy po rotacji") || !strings.Contains(s, "sTRXdr "+Version) {
		t.Errorf("brak nagłówka po rotacji:\n%s", s)
	}
	if !strings.Contains(s, "ZAWIESZENIE test\r\nlinia 2\r\nlinia 3\r\n") {
		t.Errorf("blok rozdzielony:\n%s", s)
	}
	if _, err := os.Stat(strings.TrimSuffix(diagPath(), ".txt") + "-1.txt"); err != nil {
		t.Errorf("brak poprzedniego pliku: %v", err)
	}
}

// Kręcenie gałką VFO nie zalewa dziennika: 1 wpis na sekundę, skoki > 5 kHz zawsze osobno.
func TestDiagVFOStepsLimited(t *testing.T) {
	resetDiag(t)
	diag.mu.Lock()
	diag.connAt = time.Now().Add(-time.Hour) // poza oknem szczegółowym
	diag.mu.Unlock()
	for i := 0; i < 200; i++ {
		diagTX("FA"+pad9(14250000+int64(i)*10)+";", []byte("x"), "tune←ui")
	}
	n := strings.Count(readDiag(t), "TX* FA")
	if n != 1 {
		t.Errorf("kroki VFO w jednej sekundzie: %d wpisów (ma być 1)", n)
	}
	diagTX("FA"+pad9(7100000)+";", []byte("x"), "tune←klik") // skok o 7 MHz
	if n := strings.Count(readDiag(t), "TX* FA"); n != 2 {
		t.Errorf("skok VFO ma być zapisany osobno: %d", n)
	}
	for i := 0; i < 50; i++ {
		diagRX("FA" + pad9(14250000+int64(i)*10))
	}
	if n := strings.Count(readDiag(t), "RX*  FA"); n != 1 { // pierwszy skok z 0; reszta kroków w tej samej sekundzie pominięta
		t.Errorf("odczyty FA: %d wpisów", n)
	}
}

func pad9(v int64) string { return fmt.Sprintf("%09d", v) }

func TestConfigDiffHidesSecrets(t *testing.T) {
	var a, b Config
	a.CAT.Port = "COM5"
	b.CAT.Port = "COM7"
	b.Lookup.QRZPass = "tajne123"
	b.Remote.PinHash = "abc"
	var buf bytes.Buffer
	old := log.Writer()
	defer log.SetOutput(old)
	log.SetOutput(&buf)
	log.SetFlags(0)
	logConfigDiff(a, b)
	s := buf.String()
	if !strings.Contains(s, "cat.port: COM5 → COM7") {
		t.Errorf("brak zmiany portu: %q", s)
	}
	if strings.Contains(s, "tajne123") || strings.Contains(s, "abc") {
		t.Errorf("sekret w logu: %q", s)
	}
}

// ---- watchdog zawieszenia ----

func fastHang(t *testing.T) {
	t.Helper()
	old := hangAfter
	hangAfter = 150 * time.Millisecond
	t.Cleanup(func() { hangAfter = old })
}

// testHoldMu: metoda (*Cat) trzymająca c.mu i „pracująca” (jak zawieszony zapis do portu) – ma się pojawić jako możliwy trzymający.
func (c *Cat) testHoldMu(stop *atomic.Bool) {
	c.mu.Lock()
	for !stop.Load() {
		runtime.Gosched()
	}
	c.mu.Unlock()
}

// Zajęta blokada Cat.mu: raport nazywa blokadę, pokazuje czekających i trzymającego, zawiera stosy; po zwolnieniu jest koniec epizodu.
func TestHangReportBlockedCatMutex(t *testing.T) {
	fastHang(t)
	w := newHangWatch()
	var stop atomic.Bool
	go cat.testHoldMu(&stop)
	time.Sleep(50 * time.Millisecond)
	var blocks [][]string
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) && len(blocks) == 0 {
		time.Sleep(50 * time.Millisecond)
		blocks = append(blocks, w.tick(time.Now())...)
	}
	if len(blocks) == 0 {
		stop.Store(true)
		t.Fatal("watchdog nie wykrył zajętej blokady")
	}
	txt := strings.Join(blocks[0], "\n")
	for _, want := range []string{"=== ZAWIESZENIE", "blokada Cat.mu", "Ostatnia operacja CAT", "Na blokadę czeka", "(*Cat)", "możliwy trzymający blokadę", "testHoldMu", "stosy gorutyn przy zawieszeniu", "goroutine "} {
		if !strings.Contains(txt, want) {
			t.Errorf("w raporcie brak %q", want)
		}
	}
	// zwolnienie: po chwili „KONIEC ZAWIESZENIA”
	stop.Store(true)
	var end []string
	for i := 0; i < 60 && end == nil; i++ {
		time.Sleep(50 * time.Millisecond)
		for _, b := range w.tick(time.Now()) {
			if strings.Contains(b[0], "KONIEC ZAWIESZENIA") {
				end = b
			}
		}
	}
	if end == nil {
		t.Fatal("brak końca epizodu po zwolnieniu blokady")
	}
}

// Długo trwająca operacja (żądanie / polecenie z okna) jest widoczna w raporcie z nazwą.
func TestHangReportLongOperation(t *testing.T) {
	fastHang(t)
	w := newHangWatch()
	done := opBegin("WS polecenie catConnect c1-test")
	defer done()
	time.Sleep(250 * time.Millisecond)
	blocks := w.tick(time.Now())
	if len(blocks) != 1 || !strings.Contains(strings.Join(blocks[0], "\n"), "WS polecenie catConnect c1-test") {
		t.Fatalf("operacja nie trafiła do raportu: %v", blocks)
	}
	if blocks2 := w.tick(time.Now()); len(blocks2) != 0 {
		t.Errorf("epizod ma być zgłoszony raz, a jest powtórka: %v", blocks2)
	}
}

// Zawieszone okno (UI) przy sprawnym programie.
func TestHangDetectsUIWithoutBackendProblem(t *testing.T) {
	fastHang(t)
	uiBeat.Store(time.Now().Add(-time.Second).UnixNano())
	uiVisible.Store(true)
	defer uiBeat.Store(0)
	w := newHangWatch()
	blocks := w.tick(time.Now())
	if len(blocks) != 1 || !strings.Contains(strings.Join(blocks[0], "\n"), "zawieszone okno") {
		t.Fatalf("nie wykryto zawieszonego okna: %v", blocks)
	}
	uiBeat.Store(time.Now().UnixNano()) // okno wróciło
	if b := w.tick(time.Now()); len(b) != 1 || !strings.Contains(b[0][0], "KONIEC ZAWIESZENIA") {
		t.Fatalf("brak końca epizodu: %v", b)
	}
	// okno w tle (niewidoczne) – brak sygnału nie jest awarią
	uiVisible.Store(false)
	uiBeat.Store(time.Now().Add(-time.Hour).UnixNano())
	if b := w.tick(time.Now()); len(b) != 0 {
		t.Fatalf("niewidoczne okno nie jest zawieszeniem: %v", b)
	}
}

func TestStackReportGroupsAndAnalyses(t *testing.T) {
	r := strings.Join(stackReport("test"), "\n")
	if !strings.Contains(r, "gorutyn w") || !strings.Contains(r, "TestStackReportGroupsAndAnalyses") || !strings.Contains(r, "koniec stosów") {
		t.Errorf("raport stosów niepełny:\n%.600s", r)
	}
}
