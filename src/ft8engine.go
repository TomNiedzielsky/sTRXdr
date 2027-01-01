// SPDX-License-Identifier: GPL-3.0-only
//
// Moduł FT8 „najprostszy na świecie”: dekodowanie co 15 s (ft8_lib), kliknięcie = wywołanie,
// automatyczna sekwencja (jak WSJT-X: siatka → raport → R+raport → RR73 → 73), automatyczny log.
// Odbiór: audio z okna PC (bez DSP) 16 kHz -> 12 kHz. Nadawanie: serwer generuje sygnał GFSK,
// okno PC odtwarza go do kodeka FT-710 przez ścieżkę keyera (PTT „keyer”, watchdog i limit czasu jak zawsze).
package main

import (
	"encoding/binary"
	"fmt"
	"log"
	"math"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"sq9tn/strxdr/ft8"
)

type FT8Msg struct {
	ft8.Decode
	Slot int64  `json:"slot"` // unix s początku slotu
	ToMe bool   `json:"toMe"`
	CQ   bool   `json:"cq"`
	From string `json:"from"`
	To   string `json:"to"`
	Grid string `json:"grid,omitempty"`
	Cty  string `json:"cty,omitempty"`
	Dupe bool   `json:"dupe,omitempty"` // już w logu na tym paśmie
	Odd  bool   `json:"odd"`
}

type FT8State struct {
	Active  bool     `json:"active"`
	DX      string   `json:"dx"`
	DXGrid  string   `json:"dxGrid"`
	TxMsg   string   `json:"txMsg"`
	TxOdd   bool     `json:"txOdd"`
	TxHz    int      `json:"txHz"`
	TxOn    bool     `json:"txOn"`    // sekwencja chce nadawać
	Sending bool     `json:"sending"` // teraz nadaje
	Step    string   `json:"step"`
	RptS    string   `json:"rptS"`
	RptR    string   `json:"rptR"`
	Tries   int      `json:"tries"`
	Why     string   `json:"why,omitempty"` // dlaczego nie nadaje (warunki radia)
	NTP     any      `json:"ntp"`
	Logged  []string `json:"logged,omitempty"`
	Proto   string   `json:"proto"`          // 3.2.0: „FT8” / „FT4”
	Next    bool     `json:"next,omitempty"` // 3.0.3 (t991u): QSO zakończone – automat czeka na „Dalej”
}

type FT8Engine struct {
	mu     sync.Mutex
	active bool
	slot   int64
	raw    []int16
	st     FT8State
	recent []FT8Msg
	lastTX int64
	txPCM  []byte // 'T' + PCM16 16 kHz
	sendTx func(slot int64, pcm []byte) error
	logQSO func(q QSO)
	bcast  func(v any)
	rigOK  func() (bool, string)
	freq   func() uint32
	// 2.0.1: early decode (~13,3 s slotu), decyzja TX po dekodzie poprzedniego slotu
	now       func() time.Time // nil = ntpNow (testy podstawiają oś czasu)
	earlySlot int64
	seen      map[int64]map[string]bool
	pm        sync.Mutex
	pn        int
	cqPref    string                  // 2.0.2: ostatni wariant CQ / CQ DX / CQ POTA
	alive     time.Time               // 3.0.3 (t992u): ostatnia akcja operatora (watchdog obecności)
	proto     atomic.Pointer[ftProto] // 3.2.0: FT8 albo FT4 (ftproto.go)
	cqNext    bool                    // 2.0.4: po zakończonym QSO wróć do CQ dopiero przy decyzji o następnym slocie (nie w trakcie nadawania)
}

const (
	ft8EarlySamples = 16000 * 133 / 10        // 13,3 s od początku slotu (sygnał kończy się ~13,14 s)
	ft8MaxTx        = 5                       // 2.0.1: watchdog liczony w emisjach TX (bez odpowiedzi)
	ft8LateStart    = 1500 * time.Millisecond // 2.0.4: zmiana wiadomości do 1,5 s po początku mojego slotu → nadaj ją od razu (jak WSJT-X)
)

func (e *FT8Engine) clock() time.Time {
	if e.now != nil {
		return e.now()
	}
	return ntpNow()
}
func (e *FT8Engine) decStart() { e.pm.Lock(); e.pn++; e.pm.Unlock() }
func (e *FT8Engine) decEnd()   { e.pm.Lock(); e.pn--; e.pm.Unlock() }

// waitDecode: czeka (max d) aż skończą się dekodowania w toku – decyzja TX zapada po dekodzie.
func (e *FT8Engine) waitDecode(d time.Duration) {
	dl := time.Now().Add(d)
	for time.Now().Before(dl) {
		e.pm.Lock()
		n := e.pn
		e.pm.Unlock()
		if n == 0 {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// isGrid: lokator 4-znakowy; „RR73” (RRR/73 też nie pasują) NIE jest lokatorem.
func isGrid(s string) bool { return reGrid.MatchString(s) && s != "RR73" }

var ft8e = &FT8Engine{}

var reGrid = regexp.MustCompile(`^[A-R]{2}[0-9]{2}$`)
var reRpt = regexp.MustCompile(`^R?[+-]\d{2}$`)

func myCall() string {
	c := getConfig()
	if c.Station.Call != "" {
		return strings.ToUpper(c.Station.Call)
	}
	return strings.ToUpper(c.Cluster.Call)
}
func myGrid() string {
	g := strings.ToUpper(getConfig().Station.Grid)
	if len(g) >= 4 {
		return g[:4]
	}
	return g
}

func (e *FT8Engine) Start() {
	e.mu.Lock()
	e.active = true
	e.alive = time.Now()
	e.st.Next = false
	e.raw = nil
	e.slot = 0
	e.st.Active = true
	if e.st.TxHz == 0 {
		e.st.TxHz = getConfig().FT8.TxHz
		if e.st.TxHz == 0 {
			e.st.TxHz = 1500
		}
	}
	e.mu.Unlock()
	ft8.Remember(myCall())
}

func (e *FT8Engine) Stop() {
	e.mu.Lock()
	e.active = false
	e.st = FT8State{TxHz: e.st.TxHz}
	e.mu.Unlock()
}

func (e *FT8Engine) Active() bool { e.mu.Lock(); defer e.mu.Unlock(); return e.active }

func (e *FT8Engine) State() FT8State {
	e.mu.Lock()
	defer e.mu.Unlock()
	s := e.st
	s.NTP = ntpInfo()
	s.Proto = e.pr().Name
	return s
}

// Push: próbki odbioru 16 kHz z hosta audio (bez DSP w trybie FT8).
func (e *FT8Engine) Push(pcm []int16) {
	e.mu.Lock()
	if !e.active {
		e.mu.Unlock()
		return
	}
	now := e.clock()
	slot := e.slotOf(now)
	n := e.slotN()
	if slot != e.slot {
		prev, prevSlot := e.raw, e.slot
		e.slot = slot
		// wyrównanie: ile próbek od początku slotu przed tym blokiem
		pos := int(now.Sub(e.slotStart(slot)).Seconds()*16000) - len(pcm)
		if pos < 0 {
			pos = 0
		}
		if pos > n/5 { // start w połowie slotu – czekamy na pełny
			e.raw = nil
		} else {
			e.raw = make([]int16, pos, n)
		}
		if prevSlot != 0 && len(prev) > n*11/15 {
			// końcowe przejście całego slotu: tylko dekody, których early decode nie znalazł (późne sygnały)
			e.decStart()
			go func() { defer e.decEnd(); e.decode(prevSlot, prev, true) }()
		}
		for s := range e.seen {
			if s < slot-60 {
				delete(e.seen, s)
			}
		}
	}
	if e.raw != nil && len(e.raw) < n {
		e.raw = append(e.raw, pcm...)
		if e.earlySlot != slot && len(e.raw) >= e.pr().Early {
			e.earlySlot = slot
			snap := e.raw[:len(e.raw):len(e.raw)]
			e.decStart()
			go func() { defer e.decEnd(); e.decode(slot, snap, false) }()
		}
	}
	e.mu.Unlock()
}

func (e *FT8Engine) decode(slot int64, raw []int16, final bool) {
	f := make([]float32, len(raw))
	for i, v := range raw {
		f[i] = float32(v) / 32768
	}
	p := e.pr()
	s12 := ft8.Resample(f, 16000, ft8.SampleRate)
	if mx := int(p.Per.Milliseconds()) * ft8.SampleRate / 1000; len(s12) > mx {
		s12 = s12[:mx]
	}
	t0 := time.Now()
	dec := p.Decode(s12)
	me := myCall()
	band := ""
	if e.freq != nil {
		band = BandOf(float64(e.freq()) / 1000)
	}
	out := make([]FT8Msg, 0, len(dec))
	e.mu.Lock()
	if e.seen == nil {
		e.seen = map[int64]map[string]bool{}
	}
	seen := e.seen[slot]
	if seen == nil {
		seen = map[string]bool{}
		e.seen[slot] = seen
	}
	e.mu.Unlock()
	for _, d := range dec {
		e.mu.Lock()
		dup := seen[d.Text]
		seen[d.Text] = true
		e.mu.Unlock()
		if final && dup {
			continue
		}
		m := FT8Msg{Decode: d, Slot: slot, Odd: e.odd(slot)}
		parseFT8(&m, me)
		if m.Grid != "" {
			grids.learn(m.From, m.Grid, time.Now())
		}
		if m.From != "" {
			if ent, ok := LookupEntity(m.From); ok {
				m.Cty = ent.Name
			}
			if band != "" {
				m.Dupe = len(logbook.Find(func(q QSO) bool { return q.Call == m.From && q.Band == band && q.Mode == p.Name })) > 0
			}
		}
		out = append(out, m)
	}
	if final && len(out) == 0 {
		return
	}
	tag := ""
	if final {
		tag = " (późne)"
	}
	log.Printf("%s %s: %d dekodów%s (%d ms)", p.Name, e.slotStart(slot).UTC().Format("150405.0"), len(out), tag, time.Since(t0).Milliseconds())
	e.mu.Lock()
	e.recent = append(e.recent, out...)
	if len(e.recent) > 400 {
		e.recent = e.recent[len(e.recent)-400:]
	}
	e.mu.Unlock()
	e.sequence(out)
	if e.bcast != nil {
		e.bcast(map[string]any{"type": "ft8", "slot": slot, "decodes": out, "st": e.State()})
	}
}

// parseFT8: rozbiór wiadomości standardowej (CQ [DX] CALL GRID | TO FROM GRID/RPT/RRR/RR73/73).
func parseFT8(m *FT8Msg, me string) {
	t := strings.Fields(m.Text)
	if len(t) < 2 {
		return
	}
	clean := func(c string) string { return strings.Trim(c, "<>") }
	if t[0] == "CQ" {
		m.CQ = true
		rest := t[1:]
		if len(rest) >= 2 && !strings.ContainsAny(rest[0], "0123456789") && len(rest[0]) <= 4 { // CQ DX / CQ POTA
			rest = rest[1:]
		}
		m.From = clean(rest[0])
		if len(rest) > 1 && isGrid(rest[1]) {
			m.Grid = rest[1]
		}
		return
	}
	m.To, m.From = clean(t[0]), clean(t[1])
	m.ToMe = me != "" && m.To == me
	if len(t) > 2 && isGrid(t[2]) {
		m.Grid = t[2]
	}
}

// Call: kliknięcie dekodu (albo znaku) – zaczynamy QSO.
func (e *FT8Engine) Call(m FT8Msg) {
	me, grid := myCall(), myGrid()
	e.mu.Lock()
	defer e.mu.Unlock()
	e.st.DX, e.st.DXGrid, e.st.Tries = m.From, m.Grid, 0
	e.st.Why = ""
	e.alive, e.st.Next = time.Now(), false
	e.cqNext = false
	e.st.TxOdd = !m.Odd
	e.st.RptS = fmtRpt(m.SNR)
	e.st.RptR = ""
	if m.ToMe {
		e.advanceLocked(m)
		return
	}
	e.st.Step = "call"
	e.st.TxMsg = strings.TrimSpace(fmt.Sprintf("%s %s %s", m.From, me, grid))
	e.st.TxOn = true
}

// cqPrefOf: wariant wołania („CQ”, „CQ DX”, „CQ POTA”); pusty = to nie jest CQ.
func cqPrefOf(msg string) string {
	f := strings.Fields(msg)
	if len(f) < 1 || f[0] != "CQ" {
		return ""
	}
	if len(f) >= 3 && !strings.ContainsAny(f[1], "0123456789") && len(f[1]) <= 4 {
		return "CQ " + f[1]
	}
	return "CQ"
}

// goCQLocked: wróć do ostatniego wariantu CQ, wyzeruj watchdog i stan zatrzymania.
func (e *FT8Engine) goCQLocked() {
	if e.cqPref == "" {
		e.cqPref = "CQ"
	}
	e.st.DX, e.st.DXGrid, e.st.RptR, e.st.RptS, e.st.Tries = "", "", "", "", 0
	e.cqNext = false
	e.st.Step = "cq"
	e.st.TxMsg = strings.TrimSpace(e.cqPref + " " + myCall() + " " + myGrid())
	e.st.TxOn = true
	e.st.Why = ""
}

// CQ: wołanie zwykłego CQ w wybranym slocie (kasuje watchdog i stan zatrzymania).
func (e *FT8Engine) CQ(odd bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.cqPref = "CQ"
	e.goCQLocked()
	e.st.TxOdd = odd
	e.alive, e.st.Next = time.Now(), false
}

// Next: 3.0.3 (t991u) – przycisk „Dalej”: po zakończonym QSO operator pozwala na kolejne CQ.
func (e *FT8Engine) Next() {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.alive, e.st.Next = time.Now(), false
	e.goCQLocked()
}

// Alive: 3.0.3 (t992u) – akcja operatora w oknie (mysz, klawiatura, dotyk) kasuje watchdog obecności.
func (e *FT8Engine) Alive() {
	e.mu.Lock()
	e.alive = time.Now()
	e.mu.Unlock()
}

// absentLocked: brak akcji operatora dłużej niż ustawiony czas (domyślnie 6 min) – nadawanie wyłączone.
func (e *FT8Engine) absentLocked() bool {
	return !e.alive.IsZero() && time.Since(e.alive) > time.Duration(ft8PresenceMin())*time.Minute
}

func ft8PresenceMin() int {
	m := getConfig().FT8.Presence
	if m < 1 || m > 30 {
		m = 6
	}
	return m
}

// OnAutoTX: włączenie Auto TX kasuje watchdog; po zatrzymaniu sekwencji wraca do CQ i nadaje dalej.
func (e *FT8Engine) OnAutoTX(on bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.st.Tries = 0
	e.alive = time.Now()
	if strings.Contains(e.st.Why, "sekwencja zatrzymana") || strings.Contains(e.st.Why, "5 emisjach") {
		e.st.Why = ""
	}
	if on && !e.st.TxOn && e.st.Step != "" && e.st.Step != "done" && e.st.Step != "manual" {
		e.goCQLocked()
	}
	if on {
		go ensureDigitalPL0()
	}
}

// Halt: natychmiast przestań nadawać (i zatrzymaj sekwencję).
func (e *FT8Engine) Halt() {
	e.mu.Lock()
	e.st.TxOn = false
	e.st.Step = ""
	e.cqNext = false
	e.mu.Unlock()
	if s := ptt.State(); s.On && s.Kind == "keyer" {
		ptt.Release("keyer", "FT8 stop")
	}
}

func (e *FT8Engine) SetTx(msg string, hz int, odd *bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.alive = time.Now()
	if msg != "" {
		e.st.Next = false
		e.st.TxMsg = strings.ToUpper(cleanStr(msg, 37))
		e.st.Tries = 0
		e.st.Why = ""
		e.st.TxOn = true
		e.cqNext = false
		if p := cqPrefOf(e.st.TxMsg); p != "" {
			e.cqPref = p
			e.st.DX, e.st.DXGrid, e.st.RptR, e.st.RptS = "", "", "", ""
			e.st.Step = "cq"
		} else if e.st.Step == "" {
			e.st.Step = "manual"
		}
	}
	if hz >= 200 && hz <= 2900 {
		e.st.TxHz = hz
	}
	if odd != nil {
		e.st.TxOdd = *odd
	}
}

func fmtRpt(snr float64) string {
	v := int(math.Round(snr))
	if v < -30 {
		v = -30
	}
	if v > 30 {
		v = 30
	}
	if v >= 0 {
		return fmt.Sprintf("+%02d", v)
	}
	return fmt.Sprintf("-%02d", -v)
}

// sequence: automatyczna sekwencja po każdym slocie.
func (e *FT8Engine) sequence(dec []FT8Msg) {
	cf := getConfig()
	e.mu.Lock()
	defer e.mu.Unlock()
	if !cf.FT8.AutoSeq {
		return
	}
	var best *FT8Msg
	for i := range dec {
		m := &dec[i]
		if !m.ToMe {
			continue
		}
		if e.st.DX != "" && m.From == e.st.DX { // wiadomość od mojego korespondenta
			best = m
			break
		}
		if e.st.DX == "" && e.st.Step == "cq" && !ft8Closing(m.Text) { // odpowiedź na moje CQ – bierz najsilniejszą
			if best == nil || m.SNR > best.SNR {
				best = m
			}
		}
	}
	if best != nil {
		if e.st.DX == "" {
			e.st.DX, e.st.DXGrid = best.From, best.Grid
			e.st.RptS = fmtRpt(best.SNR)
			e.st.TxOdd = !best.Odd
		}
		e.advanceLocked(*best)
		return
	}
	// 2.0.1: watchdog liczy emisje TX (txLoop), nie sloty odbioru
}

// ft8Closing: RR73/RRR/73 – zamknięcie cudzego QSO, nie odpowiedź na CQ.
func ft8Closing(text string) bool {
	t := strings.Fields(text)
	if len(t) < 3 {
		return false
	}
	l := t[len(t)-1]
	return l == "RR73" || l == "RRR" || l == "73"
}

// ft8Waiting: kroki, w których czekamy na odpowiedź DX (liczone przez watchdog emisji).
func ft8Waiting(step string) bool {
	return step == "call" || step == "rpt" || step == "rrpt" || step == "rr73"
}

// returnCQLocked: po zakończonym QSO (Auto TX albo „Wróć do CQ”) – CQ w następnym moim slocie.
// 2.0.4: nie podmieniamy TxMsg od razu (w trakcie nadawania 73/RR73 pole TX pokazywało CQ DX);
// powrót wykonuje plan() przy decyzji o następnym slocie.
// 3.0.3 (t991u, przepisy: brak w pełni bezobsługowych łączności): po zakończonym QSO automat staje – przycisk „Dalej”
// się podświetla, kolejne CQ dopiero po jego naciśnięciu (Next). Bez Auto TX / „Wróć do CQ” RR73 powtarza się jak dotąd.
func (e *FT8Engine) returnCQLocked() {
	e.cqNext = false
	if getConfig().FT8.AutoTX || getConfig().FT8.ReturnCQ {
		e.st.TxOn = false
	}
	if !e.st.TxOn {
		e.st.Next = true
	}
}

// advanceLocked: następny krok sekwencji po wiadomości od DX skierowanej do mnie.
func (e *FT8Engine) advanceLocked(m FT8Msg) {
	me, dx := myCall(), m.From
	t := strings.Fields(m.Text)
	last := ""
	if len(t) >= 3 {
		last = t[len(t)-1]
	}
	e.st.Tries = 0
	e.cqNext = false
	e.st.Next = false
	if e.st.RptS == "" {
		e.st.RptS = fmtRpt(m.SNR)
	}
	switch {
	case last == "RR73" || last == "RRR":
		e.st.TxMsg = fmt.Sprintf("%s %s 73", dx, me)
		e.st.Step = "73"
		e.st.TxOn = true
		e.logLocked()
	case last == "73":
		if e.st.Step != "73" && e.st.Step != "done" {
			e.logLocked()
		}
		e.st.Step = "done"
		e.st.TxOn = false
		e.returnCQLocked()
	case strings.HasPrefix(last, "R") && reRpt.MatchString(last):
		e.st.RptR = strings.TrimPrefix(last, "R")
		e.st.TxMsg = fmt.Sprintf("%s %s RR73", dx, me)
		e.st.Step = "rr73"
		e.st.TxOn = true
		e.logLocked()
	case reRpt.MatchString(last):
		e.st.RptR = last
		e.st.TxMsg = fmt.Sprintf("%s %s R%s", dx, me, e.st.RptS)
		e.st.Step = "rrpt"
		e.st.TxOn = true
	default: // siatka lub samo wywołanie – wysyłamy raport
		if isGrid(last) {
			e.st.DXGrid = last
		}
		e.st.TxMsg = fmt.Sprintf("%s %s %s", dx, me, e.st.RptS)
		e.st.Step = "rpt"
		e.st.TxOn = true
	}
}

func (e *FT8Engine) logLocked() {
	if !getConfig().FT8.AutoLog || e.st.DX == "" {
		return
	}
	for _, c := range e.st.Logged {
		if c == e.st.DX {
			return
		}
	}
	q := QSO{Call: e.st.DX, Mode: e.pr().Name, RstS: e.st.RptS, RstR: e.st.RptR, Grid: e.st.DXGrid}
	if e.freq != nil {
		q.Freq = e.freq() + uint32(e.st.TxHz)
	}
	e.st.Logged = append(e.st.Logged, e.st.DX)
	if len(e.st.Logged) > 50 {
		e.st.Logged = e.st.Logged[1:]
	}
	if e.logQSO != nil {
		go e.logQSO(q)
	}
}

// afterSend: księgowanie po wysłaniu emisji (watchdog w emisjach, koniec QSO, opcjonalny powrót do CQ).
func (e *FT8Engine) afterSend(slot int64) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.st.Sending = true
	e.lastTX = slot
	if ft8Waiting(e.st.Step) {
		e.st.Tries++
	}
	switch e.st.Step {
	case "73":
		e.st.Step = "done"
		e.st.TxOn = false
		e.returnCQLocked()
	case "rr73":
		// QSO zalogowane przy RR73; jeśli DX powtórzy R-raport, advanceLocked ustawi znów RR73,
		// w przeciwnym razie (73 albo cisza) plan() wróci do CQ w następnym moim slocie
		e.returnCQLocked()
	}
}

// txLoop: przed każdym slotem sprawdza, czy nadawać, i wysyła sygnał do hosta audio.
// plan: decyzja TX dla slotu (po dekodzie poprzedniego slotu). ok=false → nic nie nadajemy.
func (e *FT8Engine) plan(slot int64) (msg string, hz int, ok bool) {
	e.mu.Lock()
	want := e.active && e.st.TxOn && e.st.TxMsg != "" && e.odd(slot) == e.st.TxOdd
	if want && ft8Waiting(e.st.Step) && e.st.Tries >= ft8MaxTx { // watchdog: ft8MaxTx emisji bez odpowiedzi
		// 3.0.3 (t991u): także przy Auto TX sekwencja staje (wcześniej powrót do CQ) – dalej po „Dalej”
		e.st.TxOn, e.st.Next = false, true
		e.st.Why = "brak odpowiedzi po 5 emisjach – sekwencja zatrzymana"
		want = false
	}
	if want && e.absentLocked() { // 3.0.3 (t992u): watchdog obecności operatora (CQ w kółko, urwane QSO)
		e.st.TxOn = false
		e.st.Why = fmt.Sprintf("brak akcji operatora przez %d min – nadawanie wyłączone", ft8PresenceMin())
		want = false
	}
	msg, hz = e.st.TxMsg, e.st.TxHz
	e.mu.Unlock()
	if !want {
		return "", 0, false
	}
	ok, why := true, ""
	if e.rigOK != nil {
		ok, why = e.rigOK()
	}
	e.mu.Lock()
	e.st.Why = why
	e.mu.Unlock()
	return msg, hz, ok
}

// txLoop: przed każdym slotem (po dekodzie poprzedniego) sprawdza, czy nadawać, i wysyła sygnał do hosta audio.
func (e *FT8Engine) txLoop() {
	for {
		now := ntpNow()
		p := e.pr()
		next := e.slotStart(e.slotOf(now)).Add(p.Per)
		// decyzja 400 ms przed slotem; audio startuje dopiero 0,5 s po slocie, więc jest zapas
		time.Sleep(time.Until(next.Add(-400*time.Millisecond - time.Duration(ntpOffsetNs.Load()))))
		if e.pr() != p { // w czasie czekania zmieniono FT8 ↔ FT4 – policz slot od nowa
			continue
		}
		slot := e.slotOf(next)
		e.waitDecode(600 * time.Millisecond) // early decode kończy się ~1,5 s wcześniej; to tylko zabezpieczenie
		sent, tried := "", ""
		msg, hz, ok := e.plan(slot)
		if msg != "" {
			tried = msg
			if ok && e.emit(slot, msg, hz, next.Add(500*time.Millisecond)) {
				sent = msg
			} else if e.bcast != nil {
				e.bcast(map[string]any{"type": "ft8st", "st": e.State()})
			}
		}
		// 2.0.4: późny start jak w WSJT-X – jeśli w pierwszych 1,5 s mojego slotu zmieni się wiadomość
		// (kliknięcie stacji, końcowy dekod poprzedniego slotu, przejście sekwencji), nadaj od razu nową
		// zamiast dokańczać nieaktualną (np. CQ DX zamiast raportu).
		for ntpNow().Before(next.Add(p.Late)) {
			time.Sleep(100 * time.Millisecond)
			m, h := e.lateMsg(slot, sent)
			if m == "" || m == tried {
				continue
			}
			tried = m
			if e.rigOK != nil {
				if ok, why := e.rigOK(); !ok {
					e.mu.Lock()
					e.st.Why = why
					e.mu.Unlock()
					continue
				}
			}
			start := ntpNow().Add(100 * time.Millisecond)
			if e.emit(slot, m, h, start) {
				sent = m
			}
		}
	}
}

// lateMsg: wiadomość do natychmiastowego nadania w bieżącym slocie (pusta = bez zmian).
func (e *FT8Engine) lateMsg(slot int64, sent string) (string, int) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if !e.active || !e.st.TxOn || e.st.TxMsg == "" || e.st.TxMsg == sent || e.odd(slot) != e.st.TxOdd {
		return "", 0
	}
	if (ft8Waiting(e.st.Step) && e.st.Tries >= ft8MaxTx) || e.absentLocked() {
		return "", 0
	}
	return e.st.TxMsg, e.st.TxHz
}

// emit: koduje i wysyła emisję FT8 do hosta audio (start = chwila rozpoczęcia audio wg zegara NTP).
func (e *FT8Engine) emit(slot int64, msg string, hz int, start time.Time) bool {
	p := e.pr()
	tones, err := p.Tones(msg)
	if err != nil {
		e.mu.Lock()
		e.st.Why = "nie da się zakodować: " + msg
		e.st.TxOn = false
		e.mu.Unlock()
		return false
	}
	w := p.Synth(tones, float64(hz), 16000)
	pcm := make([]byte, 1+8+2*len(w))
	pcm[0] = 'T'
	binary.LittleEndian.PutUint64(pcm[1:], uint64(start.Sub(ntpNow()).Milliseconds())) // opóźnienie startu w ms (zegar NTP)
	for i, v := range w {
		binary.LittleEndian.PutUint16(pcm[9+2*i:], uint16(int16(v*0.8*32767)))
	}
	e.mu.Lock()
	e.txPCM = pcm
	e.mu.Unlock()
	if e.sendTx == nil {
		return false
	}
	if err := e.sendTx(slot, pcm); err != nil {
		e.mu.Lock()
		e.st.Why = err.Error()
		e.mu.Unlock()
		return false
	}
	e.afterSend(slot)
	go func() {
		time.Sleep(p.TxLen)
		e.mu.Lock()
		if e.lastTX == slot {
			e.st.Sending = false
		}
		e.mu.Unlock()
	}()
	if e.bcast != nil {
		e.bcast(map[string]any{"type": "ft8st", "st": e.State()})
	}
	return true
}
func (e *FT8Engine) Recent() []FT8Msg {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]FT8Msg(nil), e.recent...)
}

func atoiSafe(s string) int { v, _ := strconv.Atoi(s); return v }

func ft8Tones(msg string) ([]byte, error) { return ft8.Tones(msg) }
