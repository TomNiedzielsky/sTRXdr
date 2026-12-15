// SPDX-License-Identifier: GPL-3.0-only
//
// 3.0.3 (t970u, t972u, t973u, t983u–t990u): sweep S-metrem.
//   - zakres = okno FIX: szerokość z Ustawienia → Radio → Widmo, krawędzie stałe (wyjście VFO poza okno → następne okno);
//     przy powiększeniu w programie mierzymy tylko widoczny wycinek (sweepView z okna widma),
//   - pomiar porcjami po kilka punktów, po każdej porcji powrót na częstotliwość użytkownika (odsłuch prawie ciągły,
//     dźwięk sTRXdr wyciszony na czas pomiarów poza nią); przerwa po porcji ≥ połowa porcji – sweep zajmuje najwyżej ~2/3
//     czasu łącza CAT, polecenia użytkownika mają pierwszeństwo (strojenie użytkownika przerywa porcję),
//   - stop/wznów (widmo zamrożone, radio na częstotliwości użytkownika), bramka (sygnał na częstotliwości użytkownika
//     powyżej progu zatrzymuje sweep i zamraża widmo, wznowienie po 3 s ciszy),
//   - widmo i wodospad 30 kl./s jak z SDR – z bufora (świeże punkty od razu, reszta = ostatnio zmierzone), bez interpolacji
//     zmyślonych sygnałów; punkty z sygnałem odwiedzane częściej (co drugi przebieg tylko one), uśrednianie,
//     opcjonalnie (domyślnie wyłączone) filtr radia dopasowany do kroku na czas pomiaru.
package main

import (
	"math"
	"sort"
	"strings"
	"sync"
	"time"
)

// SweepConf: ustawienia sweepu z okienka nad widmem (zapamiętywane).
type SweepConf struct {
	Step   int  `json:"step"`   // Hz; 0 = auto (~75 punktów na widoczne okno)
	Dwell  int  `json:"dwell"`  // ms na punkt (40–200)
	Gate   bool `json:"gate"`   // bramka
	GateLv int  `json:"gateLv"` // próg bramki: S-metr 0–255
	Avg    int  `json:"avg"`    // uśrednianie 0–9 (0 = bez)
	Filter bool `json:"filter"` // filtr radia = krok na czas pomiaru
}

func (s *SweepConf) norm() {
	if s.Dwell < 40 || s.Dwell > 200 {
		s.Dwell = 60
	}
	if s.Step != 0 && (s.Step < 50 || s.Step > 10000) {
		s.Step = 0
	}
	if s.GateLv < 1 || s.GateLv > 255 {
		s.GateLv = 72 // ok. S5
	}
	if s.Avg < 0 || s.Avg > 9 {
		s.Avg = 0
	}
}

// SweepState: stan dla okna (Status.sweep, tylko gdy źródłem widma jest sweep).
type SweepState struct {
	Paused bool      `json:"paused"`
	Open   bool      `json:"open"` // bramka otwarta – sweep stoi
	Step   int       `json:"step"` // bieżący krok (Hz)
	Lo     uint32    `json:"lo"`
	Hi     uint32    `json:"hi"`
	Conf   SweepConf `json:"conf"`
}

const (
	sweepChunk   = 4                     // punktów w porcji między powrotami na częstotliwość użytkownika
	sweepQuiet   = 3 * time.Second       // bramka: wznowienie po tylu sekundach ciszy
	sweepHot     = 10.0                  // punkt „z sygnałem”: tyle jednostek S-metru ponad tło
	scopeFrameEv = time.Second / 30      // widmo/wodospad jak z SDR
	sweepSettle  = 80 * time.Millisecond // po powrocie na częstotliwość użytkownika – do odwyciszenia
)

var sweepSteps = []int{50, 100, 200, 250, 500, 1000, 2000, 2500, 5000, 10000}

// sweepAutoStep: krok tak, by widoczne okno miało ok. 75 punktów (zakres 50–100).
func sweepAutoStep(width uint32) int {
	want := float64(width) / 75
	for _, s := range sweepSteps {
		if float64(s) >= want {
			return s
		}
	}
	return sweepSteps[len(sweepSteps)-1]
}

// sweepPage: okno FIX o szerokości w zawierające f (krawędzie są wielokrotnością szerokości).
func sweepPage(f, w uint32) (uint32, uint32) {
	if w == 0 {
		w = 50000
	}
	lo := f / w * w
	return lo, lo + w
}

// sweepWidthIdx: najwęższy filtr (indeks SH) nie węższy niż krok; -1 = brak tabeli dla emisji.
func sweepWidthIdx(model, md string, step int) int {
	if md == "" {
		return -1
	}
	c := capsOf(model)
	var t []int
	switch {
	case strings.Contains("12", md):
		t = c.SSBW
	case strings.Contains("378CE69", md):
		t = c.CWW
	}
	for i := 1; i < len(t); i++ {
		if t[i] >= step {
			return i
		}
	}
	return -1
}

type sweeper struct {
	mu      sync.Mutex
	on      bool
	st      SweepState
	viewLo  uint32
	viewHi  uint32
	pts     []float64 // bufor okna (NaN = jeszcze nie zmierzony)
	ptsLo   uint32
	ptsStep int
	frozen  bool
	userF   uint32
}

var sweep = &sweeper{}

// State: stan dla okna; nil gdy sweep nie działa.
func (s *sweeper) State() *SweepState {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.on {
		return nil
	}
	st := s.st
	st.Conf = getConfig().Radio.Sweep
	return &st
}

// Pause: stop/wznów (true = stop).
func (s *sweeper) Pause(on bool) {
	s.mu.Lock()
	s.st.Paused = on
	s.mu.Unlock()
}

// View: widoczny wycinek z okna widma (powiększenie w programie).
func (s *sweeper) View(lo, hi uint32) {
	s.mu.Lock()
	s.viewLo, s.viewHi = lo, hi
	s.mu.Unlock()
}

func sweepMute(on bool) {
	clients.Broadcast(jsonMsg(map[string]any{"type": "sweepMute", "on": on}))
}

// sweepBusy: nie przemiatamy przy nadawaniu, CW, SWR-sweepie i modułach cyfrowych (strojenie popsułoby odbiór/nadawanie).
func sweepBusy() bool {
	st := rigState()
	if st.RadioTX || st.TX != 0 || ptt.State().On || cwSending() || swrRunning() {
		return true
	}
	return getConfig().Modes.Active != ""
}

func (SweepSource) Run(stop <-chan struct{}, h *Hub) {
	if !getConfig().Radio.SweepOK {
		// Sweep przestraja VFO radia (to właśnie „uciekająca w prawo” częstotliwość z 1.0.1) – tylko po świadomym wyborze.
		h.SetState("idle", "none", "Widmo wyłączone (sweep wymaga wyboru w Ustawienia → Radio → Widmo)")
		<-stop
		return
	}
	h.SetState("ok", "sweep", "Sweep S-metrem")
	s := sweep
	s.mu.Lock()
	s.on, s.st.Open, s.frozen, s.pts = true, false, true, nil
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		s.on = false
		s.mu.Unlock()
	}()
	go s.frames(stop, h)
	s.loop(stop)
}

// frames: ramki widma 30 kl./s z bufora (poza zamrożeniem).
func (s *sweeper) frames(stop <-chan struct{}, h *Hub) {
	tk := time.NewTicker(scopeFrameEv)
	defer tk.Stop()
	for {
		select {
		case <-stop:
			return
		case <-tk.C:
		}
		if f := s.frame(); f != nil {
			h.Frame(f)
		}
	}
}

// frame: ramka z bufora; nil gdy widmo zamrożone albo brak pomiarów.
func (s *sweeper) frame() *Frame {
	s.mu.Lock()
	if s.frozen || len(s.pts) < 2 {
		s.mu.Unlock()
		return nil
	}
	pts := append([]float64(nil), s.pts...)
	lo, step, uf := s.ptsLo, s.ptsStep, s.userF
	s.mu.Unlock()
	floor, n := math.Inf(1), 0
	for _, v := range pts {
		if !math.IsNaN(v) {
			floor = math.Min(floor, v)
			n++
		}
	}
	if n == 0 {
		return nil
	}
	for i, v := range pts {
		if math.IsNaN(v) {
			pts[i] = floor
		}
	}
	f := prepFrameN(pts, lo, lo+uint32((len(pts)-1)*step), false, true) // bez interpolacji (t983u)
	f.VFOA = uf
	return f
}

func (s *sweeper) setFrozen(v bool) {
	s.mu.Lock()
	s.frozen = v
	s.mu.Unlock()
}

// sleep: true = źródło zatrzymane.
func sleepStop(stop <-chan struct{}, d time.Duration) bool {
	select {
	case <-stop:
		return true
	case <-time.After(d):
		return false
	}
}

func (s *sweeper) loop(stop <-chan struct{}) {
	var gen uint64
	var quietAt time.Time
	pass, cur := 0, 0
	var list []int
	defer sweepMute(false)
	for {
		if sleepStop(stop, 100*time.Millisecond) {
			return
		}
		st := cat.State()
		if !st.Connected || st.Src != "cat" || sweepBusy() || st.FA == 0 {
			s.setFrozen(true)
			continue
		}
		// częstotliwość użytkownika: strojenie z programu (licznik) albo gałką radia (FA z odpytywania, gdy sweep nie stroi)
		fa, g := cat.userTune()
		s.mu.Lock()
		if g != gen || fa != s.userF {
			s.userF, gen = fa, g
		}
		uf, paused := s.userF, s.st.Paused
		vlo, vhi := s.viewLo, s.viewHi
		s.mu.Unlock()
		cf := getConfig().Radio
		if paused {
			s.setFrozen(true)
			continue
		}
		// bramka: pomiar na częstotliwości użytkownika
		if cf.Sweep.Gate {
			sm, ok := cat.sweepSM(time.Now(), 300*time.Millisecond)
			s.mu.Lock()
			open := s.st.Open
			if ok && sm >= cf.Sweep.GateLv {
				open, quietAt = true, time.Time{}
			} else if open && ok {
				if quietAt.IsZero() {
					quietAt = time.Now()
				} else if time.Since(quietAt) >= sweepQuiet {
					open = false
				}
			}
			s.st.Open = open
			s.mu.Unlock()
			if open {
				s.setFrozen(true)
				continue
			}
		} else {
			s.mu.Lock()
			s.st.Open = false
			s.mu.Unlock()
		}
		// układ okna: strona FIX, widoczny wycinek, krok
		plo, phi := sweepPage(uf, uint32(cf.SweepSpan))
		lo, hi := plo, phi
		if vhi > vlo && vlo < phi && vhi > plo {
			lo, hi = max(lo, vlo), min(hi, vhi)
		}
		if hi-lo < 1000 {
			lo, hi = plo, phi
		}
		step := cf.Sweep.Step
		if step == 0 {
			step = sweepAutoStep(hi - lo)
		}
		n := int((phi-plo)/uint32(step)) + 1
		s.mu.Lock()
		if s.ptsLo != plo || s.ptsStep != step || len(s.pts) != n {
			s.pts = make([]float64, n)
			for i := range s.pts {
				s.pts[i] = math.NaN()
			}
			s.ptsLo, s.ptsStep, list, cur = plo, step, nil, 0
		}
		s.st.Step, s.st.Lo, s.st.Hi = step, lo, hi
		s.frozen = false
		i0 := int((lo - plo + uint32(step) - 1) / uint32(step))
		i1 := min(int((hi-plo)/uint32(step)), n-1)
		if cur >= len(list) || (len(list) > 0 && (list[0] < i0 || list[len(list)-1] > i1)) {
			pass++
			list, cur = s.passList(i0, i1, pass), 0
		}
		s.mu.Unlock()
		if len(list) == 0 {
			continue
		}
		chunk := list[cur:min(cur+sweepChunk, len(list))]
		cur += len(chunk)
		t0 := time.Now()
		s.measure(stop, chunk, plo, step, uf, gen, st.MD, cf)
		if sleepStop(stop, max(time.Since(t0)/2, 100*time.Millisecond)) { // zapas łącza CAT dla użytkownika i odpytywania
			return
		}
	}
}

// passList: indeksy przebiegu – co drugi przebieg tylko punkty z sygnałem (gdy są).
func (s *sweeper) passList(i0, i1, pass int) []int {
	var all, hot []int
	var known []float64
	for i := i0; i <= i1 && i < len(s.pts); i++ {
		all = append(all, i)
		if !math.IsNaN(s.pts[i]) {
			known = append(known, s.pts[i])
		}
	}
	if pass%2 == 0 && len(known) > 4 {
		sort.Float64s(known)
		floor := known[len(known)/5]
		for _, i := range all {
			if v := s.pts[i]; !math.IsNaN(v) && v > floor+sweepHot {
				hot = append(hot, i)
			}
		}
		if len(hot) > 0 {
			return hot
		}
	}
	return all
}

// measure: porcja punktów poza częstotliwością użytkownika i powrót na nią (dźwięk wyciszony w tym czasie).
func (s *sweeper) measure(stop <-chan struct{}, idx []int, plo uint32, step int, uf uint32, gen uint64, md string, cf RadioConf) {
	sweepMute(true)
	defer func() {
		time.Sleep(sweepSettle)
		sweepMute(false)
	}()
	time.Sleep(30 * time.Millisecond)
	w0 := cat.State().Width
	wi := -1
	if cf.Sweep.Filter && w0 >= 0 {
		if wi = sweepWidthIdx(cf.Model, md, step); wi >= 0 && wi != w0 {
			cat.SetWidth(wi)
		}
	}
	back := true
	for _, i := range idx {
		if isStopped(stop) || sweepBusy() {
			break
		}
		f := plo + uint32(i*step)
		t, ok := cat.sweepTune(f, gen)
		if !ok {
			back = false // użytkownik przestroił radio – jego częstotliwość ma pierwszeństwo
			break
		}
		if !cat.waitTuned(t, 300*time.Millisecond) {
			break
		}
		time.Sleep(time.Duration(cf.Sweep.Dwell) * time.Millisecond)
		v, ok := cat.sweepSM(time.Now(), 300*time.Millisecond)
		if !ok {
			break
		}
		s.mu.Lock()
		if i < len(s.pts) && s.ptsLo == plo && s.ptsStep == step {
			if old := s.pts[i]; !math.IsNaN(old) && cf.Sweep.Avg > 0 {
				s.pts[i] = (old*float64(cf.Sweep.Avg) + float64(v)) / float64(cf.Sweep.Avg+1)
			} else {
				s.pts[i] = float64(v)
			}
		}
		s.mu.Unlock()
	}
	if back {
		if t, ok := cat.sweepTune(uf, gen); ok {
			cat.waitTuned(t, 300*time.Millisecond)
		}
	}
	if wi >= 0 && wi != w0 {
		cat.SetWidth(w0)
	}
}
