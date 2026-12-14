// SPDX-License-Identifier: GPL-3.0-only
// 1.0.3-beta: dziennik diagnostyczny CAT (sTRXdr-diag.txt w folderze danych: %APPDATA%\sTRXdr\).
// UTF-8, końce linii CRLF (Notatnik), rotacja ~2 MB (plik poprzedni: sTRXdr-diag-1.txt).
// Zapisuje: każdą ramkę wysłaną do radia z NAZWĄ ŹRÓDŁA (kto ją wysłał), każdą odpowiedź radia i surowe bajty
// – przez pierwsze 2 minuty po połączeniu; polecenia zmieniające VFO/tryb/pasmo, odpowiedzi „?;”/„E;”/„O;”
// oraz każdą zmianę częstotliwości odczytaną z radia – zawsze. Co 15 s: statystyka (ile TX/RX każdego typu).
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const (
	diagMaxBytes  = 2 << 20
	diagWindow    = 2 * time.Minute
	diagStatEvery = 60 * time.Second // statystyka CAT (wcześniej 15 s: przy ciągłym odpytywaniu ~1 MB/dobę samego STAT)
)

type diagLog struct {
	mu       sync.Mutex
	f        *os.File
	size     int64
	connAt   time.Time
	txN, rxN map[string]int
	lastStat time.Time
	lastFA   uint32
	lastFB   uint32
	qN       int
	path     string
	hdr      string               // nagłówek sesji (wersja, radio) – powtarzany na początku pliku po rotacji
	vfo      map[string]*vfoLimit // ograniczenie liczby wpisów o krokach VFO
}

// vfoLimit: kręcenie gałką daje kilkanaście kroków VFO na sekundę – po jednym wpisie na sekundę (z liczbą pominiętych),
// ale skok większy niż vfoJumpHz zawsze osobnym wpisem (to właśnie one pokazują błędne przestrojenia).
type vfoLimit struct {
	last    time.Time
	val     int64
	skipped int
}

const vfoJumpHz = 5000

// vfoOK: czy wpis o zmianie częstotliwości kind ma trafić do pliku; zwraca też liczbę pominiętych wcześniej kroków.
// Wołać z trzymanym d.mu.
func (d *diagLog) vfoOK(kind string, hz int64) (skipped int, ok bool) {
	if d.vfo == nil {
		d.vfo = map[string]*vfoLimit{}
	}
	v := d.vfo[kind]
	if v == nil {
		v = &vfoLimit{}
		d.vfo[kind] = v
	}
	jump := hz-v.val > vfoJumpHz || v.val-hz > vfoJumpHz
	v.val = hz
	if !jump && time.Since(v.last) < time.Second {
		v.skipped++
		return 0, false
	}
	v.last, skipped, v.skipped = time.Now(), v.skipped, 0
	return skipped, true
}

var diag = &diagLog{txN: map[string]int{}, rxN: map[string]int{}}

func diagPath() string { return filepath.Join(dataDir(), "sTRXdr-diag.txt") }

func (d *diagLog) open() {
	if d.f != nil {
		return
	}
	d.path = diagPath()
	os.MkdirAll(filepath.Dir(d.path), 0o755)
	f, err := os.OpenFile(d.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return
	}
	d.f = f
	if st, err := f.Stat(); err == nil {
		d.size = st.Size()
		if d.size == 0 {
			f.WriteString("\xef\xbb\xbf") // BOM: Notatnik od razu pokazuje UTF-8
			d.size = 3
		}
	}
}

func (d *diagLog) rotate() {
	if d.f != nil {
		d.f.Close()
		d.f = nil
	}
	os.Remove(strings.TrimSuffix(d.path, ".txt") + "-1.txt")
	os.Rename(d.path, strings.TrimSuffix(d.path, ".txt")+"-1.txt")
	d.size = 0
	d.open()
	if d.f != nil && d.hdr != "" { // nowy plik ma być czytelny sam: poprzedni jest w sTRXdr-diag-1.txt
		d.putRaw(time.Now().Format("2006-01-02 15:04:05.000") + " === ciąg dalszy po rotacji (wcześniejsze wpisy: sTRXdr-diag-1.txt); " + d.hdr)
	}
}

// rotateIfBig: wołać z trzymanym d.mu przed zapisem; false, gdy pliku nie da się otworzyć.
func (d *diagLog) rotateIfBig() bool {
	d.open()
	if d.f != nil && d.size > diagMaxBytes {
		d.rotate()
	}
	return d.f != nil
}

// putRaw: jedna gotowa linia (bez CRLF), bez kontroli rotacji.
func (d *diagLog) putRaw(s string) {
	n, _ := d.f.WriteString(strings.ReplaceAll(strings.ReplaceAll(s, "\r", ""), "\n", " ") + "\r\n")
	d.size += int64(n)
}

// line: jedna linia z czasem (strefa komputera) – wołać z trzymanym d.mu.
func (d *diagLog) line(format string, a ...any) {
	if d.rotateIfBig() {
		d.putRaw(time.Now().Format("2006-01-02 15:04:05.000") + " " + fmt.Sprintf(format, a...))
	}
}

// block: kilka linii razem (np. raport zawieszenia, ślad awarii) – pierwsza z czasem, kolejne bez; blok nie jest dzielony rotacją.
func (d *diagLog) block(lines []string) {
	if len(lines) == 0 || !d.rotateIfBig() {
		return
	}
	d.putRaw(time.Now().Format("2006-01-02 15:04:05.000") + " " + lines[0])
	for _, l := range lines[1:] {
		d.putRaw(l)
	}
}

// diagBlock: blok linii do dziennika (z czasem w pierwszej).
func diagBlock(lines []string) {
	diag.mu.Lock()
	diag.block(lines)
	diag.mu.Unlock()
}

// Write: wspólny dziennik programu – log.Printf trafia do tego samego pliku co ramki CAT i zdarzenia
// (jeden plik, który użytkownik wysyła autorowi). Wpis wieloliniowy (np. stos paniki) ma czas tylko w pierwszej linii.
// Zapis na os.Stdout (konsola) jest dodatkiem; przy -H windowsgui kończy się błędem, który pomijamy.
func (d *diagLog) Write(p []byte) (int, error) {
	if s := strings.TrimRight(string(p), "\r\n"); s != "" {
		d.mu.Lock()
		d.block(strings.Split(s, "\n"))
		d.mu.Unlock()
	}
	os.Stdout.Write(p)
	return len(p), nil
}

// diagf: zdarzenie zawsze zapisywane.
func diagf(format string, a ...any) {
	diag.mu.Lock()
	diag.line(format, a...)
	diag.mu.Unlock()
}

func (d *diagLog) inWindow() bool {
	return !d.connAt.IsZero() && time.Since(d.connAt) < diagWindow
}

// diagVFOCmd: ZAPISY zmieniające częstotliwość/tryb/pasmo/pamięć/VFO radia – logowane zawsze (odczyty „FA;”, „MD0;” itp. nie).
func diagVFOCmd(cmd string) bool {
	if len(cmd) < 3 || !strings.HasSuffix(cmd, ";") {
		return false
	}
	switch cmd[:2] {
	case "UP", "DN", "CH", "MA", "MB", "AB", "BA", "SV", "SC", "BU", "BD", "EU", "ED", "VS", "BS", "MC", "VM":
		return true
	case "FA", "FB":
		return len(cmd) > 3
	case "MD":
		return len(cmd) > 4
	case "FT", "ST":
		return len(cmd) > 3
	case "CF":
		return len(cmd) > 6
	case "RT", "XT", "RC", "RU", "RD":
		return true
	}
	return false
}

// diagCWCmd: ramki nadawania CW (KS/BI – ustawienia, KM, KY) – logowane zawsze, żeby błąd CW był widoczny w dzienniku
// także po upływie okna szczegółowego.
func diagCWCmd(cmd string) bool {
	if len(cmd) < 3 {
		return false
	}
	switch cmd[:2] {
	case "KM", "KY":
		return true
	case "KS", "BI":
		return len(cmd) > 3
	}
	return false
}

// cmdHz: częstotliwość z polecenia FA/FB (9 cyfr), inaczej 0.
func cmdHz(cmd string) int64 {
	var v int64
	if len(cmd) == 12 && (cmd[:2] == "FA" || cmd[:2] == "FB") {
		fmt.Sscanf(cmd[2:11], "%d", &v)
	}
	return v
}

func diagPrefix(s string) string {
	if len(s) >= 2 {
		return s[:2]
	}
	return s
}

// diagTX: ramka wysłana do radia (cmd – kanoniczna, raw – bajty na łączu).
func diagTX(cmd string, raw []byte, src string) {
	diag.mu.Lock()
	defer diag.mu.Unlock()
	diag.txN[diagPrefix(cmd)]++
	lastCATTX.Store(&diagOp{cmd: cmd, src: src, at: time.Now()}) // do raportu zawieszenia (czytany bez blokad)
	vfo := diagVFOCmd(cmd)
	skipped, extra := 0, ""
	if vfo {
		var ok bool
		if skipped, ok = diag.vfoOK("TX "+diagPrefix(cmd), cmdHz(cmd)); !ok && !diag.inWindow() {
			diag.stat() // kolejne kroki VFO w tej samej sekundzie: nie zaśmiecamy pliku (okno szczegółowe zapisuje wszystko)
			return
		}
	} else if !diag.inWindow() && !diagCWCmd(cmd) {
		diag.stat()
		return
	}
	if skipped > 0 {
		extra = fmt.Sprintf(" (+%d kroków pominięto)", skipped)
	}
	mark := "TX "
	if vfo {
		mark = "TX*" // zmienia VFO/tryb/pasmo
	}
	r := string(raw)
	if r == cmd {
		diag.line("%s %-14s src=%s%s", mark, cmd, src, extra)
	} else {
		diag.line("%s %-14s → łącze %q src=%s%s", mark, cmd, r, src, extra)
	}
	diag.stat()
}

// diagRX: odpowiedź radia po dekodowaniu sterownika.
func diagRX(s string) {
	diag.mu.Lock()
	defer diag.mu.Unlock()
	diag.rxN[diagPrefix(s)]++
	lastCATRX.Store(time.Now().UnixNano())
	switch {
	case s == "?" || s == "E" || s == "O" || strings.HasPrefix(s, "?"):
		diag.qN++
		if diag.qN <= 200 || diag.qN%50 == 0 {
			diag.line("RX!! %q (odrzucone/zajęte, #%d)", s, diag.qN)
		}
		diag.stat()
		return
	case strings.HasPrefix(s, "FA") && len(s) == 11:
		var v uint32
		fmt.Sscanf(s[2:], "%d", &v)
		if v != diag.lastFA {
			diag.vfoLine("A", s, uint32(v), &diag.lastFA)
			diag.stat()
			return
		}
	case strings.HasPrefix(s, "FB") && len(s) == 11:
		var v uint32
		fmt.Sscanf(s[2:], "%d", &v)
		if v != diag.lastFB {
			diag.vfoLine("B", s, uint32(v), &diag.lastFB)
			diag.stat()
			return
		}
	}
	if diag.inWindow() || strings.HasPrefix(s, "KM") {
		diag.line("RX   %s", s)
	}
	diag.stat()
}

// vfoLine: zmiana VFO odczytana z radia (z ograniczeniem liczby wpisów przy kręceniu gałką).
func (d *diagLog) vfoLine(vfo, s string, v uint32, last *uint32) {
	skipped, ok := d.vfoOK("RX F"+vfo, int64(v))
	prev := *last
	*last = v
	if !ok && !d.inWindow() {
		return
	}
	extra := ""
	if skipped > 0 {
		extra = fmt.Sprintf(" (+%d kroków pominięto)", skipped)
	}
	d.line("RX*  %s  zmiana VFO-%s: %d → %d Hz (Δ %+d)%s", s, vfo, prev, v, int64(v)-int64(prev), extra)
}

// diagOp: ostatnia ramka wysłana do radia (raport zawieszenia: „ostatnia operacja”).
type diagOp struct {
	cmd, src string
	at       time.Time
}

var (
	lastCATTX atomic.Pointer[diagOp]
	lastCATRX atomic.Int64 // ns: ostatnia odpowiedź radia
)

// diagRaw: surowe bajty z łącza (tylko w oknie po połączeniu) – pokazuje to, czego dekoder nie rozpoznał.
func diagRaw(b []byte) {
	if len(b) == 0 {
		return
	}
	diag.mu.Lock()
	defer diag.mu.Unlock()
	if diag.inWindow() {
		diag.line("RAW  %d B %q", len(b), string(b))
	}
}

// stat: co 15 s podsumowanie liczników (ile poleceń wysłano i ile odpowiedzi każdego typu przyszło).
func (d *diagLog) stat() {
	if d.connAt.IsZero() || time.Since(d.lastStat) < diagStatEvery {
		return
	}
	d.lastStat = time.Now()
	d.line("STAT od połączenia %s: TX %s | RX %s | odrzuceń(?;) %d | VFO-A %d VFO-B %d", time.Since(d.connAt).Round(time.Second), diagCounts(d.txN), diagCounts(d.rxN), d.qN, d.lastFA, d.lastFB)
}

func diagCounts(m map[string]int) string {
	k := make([]string, 0, len(m))
	for s := range m {
		k = append(k, s)
	}
	sort.Strings(k)
	var b strings.Builder
	for _, s := range k {
		fmt.Fprintf(&b, "%s=%d ", s, m[s])
	}
	return strings.TrimSpace(b.String())
}

// diagConnected: początek okna szczegółowego po (ponownym) połączeniu.
func diagConnected(port string, baud, stop int, rts bool) {
	diag.mu.Lock()
	diag.connAt = time.Now()
	diag.lastStat = time.Now()
	diag.txN, diag.rxN, diag.qN = map[string]int{}, map[string]int{}, 0
	diag.line("=== POŁĄCZENIE CAT: %s %d bd, stop %d, RTS %v, DTR false (okno szczegółowe %s)", port, baud, stop, rts, diagWindow)
	diag.mu.Unlock()
}

func diagHeader() {
	c := getConfig()
	h := fmt.Sprintf("sTRXdr %s (%s/%s). Radio: %s, widmo: %s (sweep dozwolony: %v), CAT %s %d bd stop %d RTS %v, moduł aktywny: %q",
		Version, runtime.GOOS, runtime.GOARCH, c.Radio.Model, c.Radio.Scope, c.Radio.SweepOK, c.CAT.Port, c.CAT.Baud, c.CAT.StopBits, c.CAT.RTS, c.Modes.Active)
	diag.mu.Lock()
	diag.hdr = h
	diag.line("=== start %s", h)
	diag.mu.Unlock()
}

// diagCaller: nazwa funkcji, która wywołała CAT (pomija pomocnicze funkcje (*Cat) i sam dziennik).
func diagCaller() string {
	pcs := make([]uintptr, 12)
	n := runtime.Callers(2, pcs)
	fr := runtime.CallersFrames(pcs[:n])
	for {
		f, more := fr.Next()
		name := f.Function
		if i := strings.LastIndex(name, "/"); i >= 0 {
			name = name[i+1:]
		}
		name = strings.TrimPrefix(name, "main.")
		if !strings.HasPrefix(name, "(*Cat).") && !strings.HasPrefix(name, "diag") && !strings.HasPrefix(name, "catAuto") || strings.HasPrefix(name, "(*Cat).BackupRadio") || strings.HasPrefix(name, "(*Cat).Restore") {
			return fmt.Sprintf("%s:%d", name, f.Line)
		}
		if !more {
			return "?"
		}
	}
}
