// SPDX-License-Identifier: GPL-3.0-only
//
// Watchdog zawieszenia. Co 2 s sprawdza, czy program żyje:
//   - pętla odczytu CAT i ramki widma robią postęp (tętno atomowe, bez blokad),
//   - sondy blokad: krótkie wywołania State()/getConfig()/... w osobnych gorutynach; gdy któreś nie wraca przez hangAfter,
//     wiadomo, KTÓRA blokada jest zajęta (i przez kogo – patrz stackReport),
//   - operacje w toku (żądanie HTTP, polecenie z okna, ramka audio) trwające dłużej niż hangAfter,
//   - sygnał życia okna programu (UI) przy sprawnym programie (zawieszona przeglądarka, nie backend).
//
// Przy zawieszeniu do wspólnego dziennika (sTRXdr-diag.txt) trafia czytelny blok "=== ZAWIESZENIE ===": co stanęło,
// jak długo, ostatnia operacja, trzymający blokadę (jeśli da się go wskazać) i stosy wszystkich gorutyn (zgrupowane).
package main

import (
	"fmt"
	"net/http"
	"reflect"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// hangAfter: ile brak postępu uznajemy za zawieszenie (zmienna: testy skracają).
var hangAfter = 10 * time.Second

// ---- operacje w toku ----

type opInfo struct {
	label string
	start time.Time
}

var (
	opsBusy sync.Map // id -> opInfo
	opSeq   atomic.Uint64
)

// opBegin rejestruje operację, która ma się skończyć; zwraca funkcję kończącą (defer opBegin("...")()).
func opBegin(label string) func() {
	id := opSeq.Add(1)
	opsBusy.Store(id, opInfo{label, time.Now()})
	return func() { opsBusy.Delete(id) }
}

// longOps: operacje trwające co najmniej min, od najdłuższej.
func longOps(now time.Time, min time.Duration) []opInfo {
	var out []opInfo
	opsBusy.Range(func(_, v any) bool {
		if o := v.(opInfo); now.Sub(o.start) >= min {
			out = append(out, o)
		}
		return true
	})
	sort.Slice(out, func(i, j int) bool { return out[i].start.Before(out[j].start) })
	return out
}

// hangHTTP pilnuje czasu obsługi żądań HTTP; /ws (długo żyjące połączenie) jest pomijane
// (poszczególne polecenia z okna mierzy serveWS przez opBegin).
func hangHTTP(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/ws" || r.URL.Path == "/api/translator/chunk" { // tłumacz mowy liczy nawet kilkadziesiąt sekund – to nie zawieszenie
			next.ServeHTTP(w, r)
			return
		}
		defer opBegin("HTTP " + r.Method + " " + r.URL.Path)()
		next.ServeHTTP(w, r)
	})
}

// ---- tętno pętli (atomowo, bez blokad – watchdog działa także przy zakleszczeniu na mutexie) ----

var (
	beatCAT  atomic.Int64 // ostatni obrót pętli odczytu CAT (ns)
	beatSpec atomic.Int64 // ostatnia ramka widma (ns)
	catRun   atomic.Bool
	specSeen atomic.Bool
)

func beat(a *atomic.Int64) { a.Store(time.Now().UnixNano()) }

func stale(a *atomic.Int64, now time.Time) bool {
	v := a.Load()
	return v != 0 && now.Sub(time.Unix(0, v)) >= hangAfter
}

func ago(a *atomic.Int64, now time.Time) string {
	if v := a.Load(); v != 0 {
		return now.Sub(time.Unix(0, v)).Round(100*time.Millisecond).String() + " temu"
	}
	return "nigdy"
}

// ---- sygnał życia okna programu ----

var (
	uiBeat    atomic.Int64 // ns: ostatni sygnał z okna PC
	uiVisible atomic.Bool  // okno widoczne (przeglądarka w tle może ograniczać liczniki)
)

// uiHeartbeat: polecenie uihb z okna (web/uiperf.js, co 2 s). lagMs – najdłuższa przerwa w pętli zdarzeń okna od poprzedniego sygnału.
func uiHeartbeat(lagMs int, visible bool) {
	uiBeat.Store(time.Now().UnixNano())
	uiVisible.Store(visible)
	if lagMs >= 5000 {
		diagf("UI: okno programu nie reagowało przez %.1f s (pętla zdarzeń przeglądarki stała; program w tym czasie działał)", float64(lagMs)/1000)
	}
}

// ---- sondy blokad ----

type lockProbe struct {
	name  string
	fn    func()
	busy  atomic.Bool
	since atomic.Int64
}

func (p *lockProbe) run() {
	if p.busy.CompareAndSwap(false, true) {
		p.since.Store(time.Now().UnixNano())
		go func() {
			p.fn()
			p.busy.Store(false)
		}()
	}
}

func (p *lockProbe) blockedFor(now time.Time) time.Duration {
	if p.busy.Load() {
		return now.Sub(time.Unix(0, p.since.Load()))
	}
	return 0
}

func defaultProbes() []*lockProbe {
	return []*lockProbe{
		{name: "Cat.mu (stan CAT)", fn: func() { cat.State() }},
		{name: "PTT.mu (kluczowanie TX)", fn: func() { ptt.mu.Lock(); ptt.mu.Unlock() }},
		{name: "AudioRelay.mu (audio)", fn: func() { audio.State() }},
		{name: "Clients.mu (klienci WS)", fn: func() { clients.List() }},
		{name: "cfgMu (ustawienia)", fn: func() { getConfig() }},
		{name: "Hub.mu (widmo)", fn: func() {
			if hubRef != nil {
				hubRef.SourceName()
			}
		}},
		{name: "diag.mu (dziennik – zapis pliku stoi?)", fn: func() { diag.mu.Lock(); diag.mu.Unlock() }},
	}
}

// ---- wykrywanie ----

type hangProblem struct{ name, detail string }

func detectHang(now time.Time, probes []*lockProbe) []hangProblem {
	var ps []hangProblem
	for _, p := range probes {
		p.run()
	}
	for _, p := range probes {
		if d := p.blockedFor(now); d >= hangAfter {
			ps = append(ps, hangProblem{"blokada " + p.name, fmt.Sprintf("blokada %s zajęta od %s – odczyt stanu nie wraca", p.name, d.Round(time.Second))})
		}
	}
	if catRun.Load() && stale(&beatCAT, now) {
		ps = append(ps, hangProblem{"CAT", "pętla odczytu portu CAT bez postępu od " + ago(&beatCAT, now)})
	}
	if specSeen.Load() && stale(&beatSpec, now) {
		ps = append(ps, hangProblem{"widmo", "brak nowej ramki widma, ostatnia " + ago(&beatSpec, now)})
	}
	if ops := longOps(now, hangAfter); len(ops) > 0 {
		ps = append(ps, hangProblem{"operacje", "operacje w toku dłużej niż " + hangAfter.String() + ": " + opsLine(ops, now)})
	}
	if len(ps) == 0 { // UI sprawdzamy tylko przy sprawnym programie – inaczej brak sygnału okna jest skutkiem
		if v := uiBeat.Load(); v != 0 && uiVisible.Load() && now.Sub(time.Unix(0, v)) >= 2*hangAfter {
			ps = append(ps, hangProblem{"UI", "okno programu (przeglądarka) nie wysyła sygnału życia od " + ago(&uiBeat, now) + ", a program działa – zawieszone okno"})
		}
	}
	return ps
}

func opsLine(ops []opInfo, now time.Time) string {
	var b []string
	for i, o := range ops {
		if i == 5 {
			b = append(b, fmt.Sprintf("… (+%d)", len(ops)-5))
			break
		}
		b = append(b, fmt.Sprintf("%s (%s)", o.label, now.Sub(o.start).Round(100*time.Millisecond)))
	}
	return strings.Join(b, "; ")
}

// ---- raport ----

// hangReport: blok linii do dziennika (z czasem w pierwszej linii dopisywanym przez dziennik).
func hangReport(ps []hangProblem, now time.Time, since time.Time) []string {
	out := []string{fmt.Sprintf("=== ZAWIESZENIE sTRXdr %s – wykryte %s, trwa od %s ===", Version, now.Format("15:04:05"), time.Since(since).Round(time.Second))}
	out = append(out, "Co stanęło:")
	for _, p := range ps {
		out = append(out, "  - "+p.detail)
	}
	out = append(out, "Ostatnia operacja CAT: "+lastOpLine(now))
	out = append(out, "Widmo: ostatnia ramka "+ago(&beatSpec, now))
	out = append(out, "Okno programu (UI): ostatni sygnał życia "+ago(&uiBeat, now))
	if ops := longOps(now, time.Second); len(ops) > 0 {
		out = append(out, "Operacje w toku (≥1 s): "+opsLine(ops, now))
	}
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	out = append(out, fmt.Sprintf("Gorutyn: %d, pamięć %d MB (system %d MB)", runtime.NumGoroutine(), ms.Alloc>>20, ms.Sys>>20))
	out = append(out, stackReport("stosy gorutyn przy zawieszeniu")...)
	return out
}

func lastOpLine(now time.Time) string {
	op := lastCATTX.Load()
	if op == nil {
		return "brak (nic nie wysłano do radia)"
	}
	return fmt.Sprintf("wysłano %q (źródło %s) %s temu; ostatnia odpowiedź radia %s", op.cmd, op.src, now.Sub(op.at).Round(100*time.Millisecond), ago(&lastCATRX, now))
}

// ---- stosy gorutyn ----

const stackReportMax = 160 << 10 // górny limit rozmiaru części ze stosami w dzienniku

var (
	reGoHdr   = regexp.MustCompile("^goroutine (\\d+) \\[([^\\],]+)")
	reFuncArg = regexp.MustCompile("^(.*)\\(([^()]*)\\)$")
	// pkgPrefix: przedrostek funkcji tego pakietu w stosach ("main." w programie, pełna ścieżka pakietu w testach).
	pkgPrefix = func() string {
		n := runtime.FuncForPC(reflect.ValueOf(pkgMarker).Pointer()).Name()
		return n[:strings.LastIndex(n, ".")+1]
	}()
	reRecv = regexp.MustCompile("^" + regexp.QuoteMeta(pkgPrefix) + "\\(\\*(\\w+)\\)\\.")
)

func pkgMarker() {}

type gor struct {
	id, state string
	frames    []string // nazwy funkcji
	text      string   // stos bez nagłówka (klucz grupowania)
}

func parseStacks(raw string) []gor {
	var gs []gor
	for _, blk := range strings.Split(strings.TrimSpace(raw), "\n\n") {
		lines := strings.Split(blk, "\n")
		m := reGoHdr.FindStringSubmatch(lines[0])
		if m == nil {
			continue
		}
		g := gor{id: m[1], state: m[2], text: strings.Join(lines[1:], "\n")}
		for _, l := range lines[1:] {
			if l == "" || l[0] == '\t' || strings.HasPrefix(l, "created by ") {
				continue
			}
			if fm := reFuncArg.FindStringSubmatch(l); fm != nil {
				l = fm[1]
			}
			g.frames = append(g.frames, l)
		}
		gs = append(gs, g)
	}
	return gs
}

func (g gor) waitsOnLock() bool {
	return strings.Contains(g.state, "Mutex") || strings.Contains(g.state, "semacquire") || strings.Contains(g.state, "RWMutex")
}

func (g gor) mainFrame() string {
	for _, f := range g.frames {
		if strings.HasPrefix(f, pkgPrefix) {
			return f
		}
	}
	return ""
}

// lockAnalysis: kto czeka na blokadę i kto może ją trzymać. Wnioskujemy po typie odbiorcy metody (main.(*Cat).State czeka →
// kandydaci to inne gorutyny w metodach (*Cat) stojące w wywołaniu systemowym / I/O).
func lockAnalysis(gs []gor) []string {
	waiters := map[string][]string{} // typ -> funkcje czekających
	for _, g := range gs {
		if !g.waitsOnLock() {
			continue
		}
		if f := g.mainFrame(); f != "" {
			if m := reRecv.FindStringSubmatch(f); m != nil {
				waiters[m[1]] = append(waiters[m[1]], f)
			} else {
				waiters["(funkcja)"] = append(waiters["(funkcja)"], f)
			}
		}
	}
	var out []string
	types := make([]string, 0, len(waiters))
	for t := range waiters {
		types = append(types, t)
	}
	sort.Strings(types)
	for _, t := range types {
		out = append(out, fmt.Sprintf("Na blokadę czeka %d gorutyn w kodzie %s, np. %s", len(waiters[t]), t, waiters[t][0]))
		if t == "(funkcja)" {
			continue
		}
		for _, g := range gs {
			if g.waitsOnLock() || idle(g.state) {
				continue
			}
			for _, f := range g.frames {
				if strings.HasPrefix(f, pkgPrefix+"(*"+t+").") {
					out = append(out, fmt.Sprintf("  możliwy trzymający blokadę: goroutine %s [%s] w %s", g.id, g.state, f))
					break
				}
			}
		}
	}
	return out
}

func idle(state string) bool {
	switch state {
	case "select", "chan receive", "chan send", "sleep", "select (no cases)", "sync.Cond.Wait", "GC assist wait":
		return true
	}
	return false
}

// stackReport: analiza blokad + zgrupowane stosy wszystkich gorutyn (z "main." najpierw), do limitu stackReportMax.
func stackReport(title string) []string {
	buf := make([]byte, 1<<20)
	for {
		n := runtime.Stack(buf, true)
		if n < len(buf) || len(buf) >= 64<<20 {
			buf = buf[:n]
			break
		}
		buf = make([]byte, 2*len(buf))
	}
	gs := parseStacks(string(buf))
	out := append([]string{}, lockAnalysis(gs)...)
	type grp struct {
		ids   []string
		state string
		text  string
		main  bool
	}
	idx := map[string]*grp{}
	var order []*grp
	for _, g := range gs {
		k := g.state + "\n" + g.text
		if x := idx[k]; x != nil {
			x.ids = append(x.ids, g.id)
			continue
		}
		x := &grp{ids: []string{g.id}, state: g.state, text: g.text, main: g.mainFrame() != "" && !strings.Contains(g.text, ".stackReport(")} // sam watchdog na końcu
		idx[k] = x
		order = append(order, x)
	}
	sort.SliceStable(order, func(i, j int) bool { return order[i].main && !order[j].main })
	out = append(out, fmt.Sprintf("--- %s: %d gorutyn w %d grupach (najpierw kod programu) ---", title, len(gs), len(order)))
	size := 0
	for i, x := range order {
		ids := strings.Join(x.ids, ",")
		if len(x.ids) > 6 {
			ids = strings.Join(x.ids[:6], ",") + ",…"
		}
		head := fmt.Sprintf("%d× goroutine %s [%s]:", len(x.ids), ids, x.state)
		size += len(head) + len(x.text)
		if size > stackReportMax {
			out = append(out, fmt.Sprintf("… pominięto %d grup (limit rozmiaru zrzutu)", len(order)-i))
			break
		}
		out = append(out, head)
		for _, l := range strings.Split(x.text, "\n") {
			out = append(out, "    "+l)
		}
	}
	return append(out, "--- koniec stosów ---")
}

// ---- pętla watchdoga ----

// hangWatch: stan epizodu zawieszenia. tick zwraca bloki do zapisania w dzienniku.
type hangWatch struct {
	probes   []*lockProbe
	active   map[string]bool
	start    time.Time
	lastNote time.Time
	blocks   int
}

func newHangWatch() *hangWatch { return &hangWatch{probes: defaultProbes(), active: map[string]bool{}} }

const hangMaxBlocks = 3 // pełne zrzuty na jeden epizod (pierwszy od razu, kolejne po 2 i 5 min)

func (w *hangWatch) tick(now time.Time) (out [][]string) {
	ps := detectHang(now, w.probes)
	cur := map[string]bool{}
	var fresh []hangProblem
	for _, p := range ps {
		cur[p.name] = true
		if !w.active[p.name] {
			fresh = append(fresh, p)
		}
	}
	switch {
	case len(ps) == 0 && len(w.active) > 0:
		out = append(out, []string{fmt.Sprintf("=== KONIEC ZAWIESZENIA: program znów działa po %s ===", now.Sub(w.start).Round(time.Second))})
		w.active, w.blocks = map[string]bool{}, 0
	case len(ps) > 0 && len(w.active) == 0:
		w.start, w.lastNote, w.blocks = now.Add(-hangAfter), now, 1
		out = append(out, hangReport(ps, now, w.start))
	case len(ps) > 0:
		d := now.Sub(w.start)
		if w.blocks == 1 && d >= 2*time.Minute || w.blocks == 2 && d >= 5*time.Minute {
			w.blocks++
			out = append(out, hangReport(ps, now, w.start))
		} else if len(fresh) > 0 {
			for _, p := range fresh {
				out = append(out, []string{"ZAWIESZENIE (ciąg dalszy): nowy objaw – " + p.detail})
			}
		} else if now.Sub(w.lastNote) >= time.Minute {
			out = append(out, []string{fmt.Sprintf("ZAWIESZENIE trwa już %s (objawy: %d)", d.Round(time.Second), len(ps))})
		}
		if len(out) > 0 {
			w.lastNote = now
		}
	}
	if len(ps) > 0 {
		w.active = cur
	}
	return out
}

// hangEmit zapisuje blok do dziennika; gdy sam dziennik stoi (zapis pliku zawieszony), blok idzie do pliku awaryjnego
// (crashlog.go), który przy następnym starcie jest dołączany do dziennika.
func hangEmit(lines []string) {
	done := make(chan struct{})
	go func() {
		diagBlock(lines)
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		crashFallbackWrite(lines)
	}
}

func hangLoop(every time.Duration) {
	w := newHangWatch()
	for range time.Tick(every) {
		for _, blk := range w.tick(time.Now()) {
			hangEmit(blk)
		}
	}
}
