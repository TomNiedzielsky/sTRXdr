// SPDX-License-Identifier: GPL-3.0-only
//
// sTRXdr – źródła widma poza FT4222 (FT-710):
//   - icscope: widmo IC-7300 przez CI-V (27 00, 475 punktów 0–160; IC-7300 Full Manual s. 19-14)
//   - sdr:     zewnętrzny SDR przez protokół rtl_tcp (RTL-SDR: rtl_tcp; SDRplay RSP1B: rsp_tcp / RSPTCPServer)
//   - sweep:   przemiatanie VFO i odczyt S-metra (każde radio; przerywa odsłuch)
//   - none:    bez widma
//
// Ramki trafiają do okien w tej samej konwencji co z FT-710: 850 binów obejmuje span/0,93 (KAX w app.js).
package main

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"math/cmplx"
	"net"
	"sort"
	"strings"
	"sync"
	"time"
)

// realSource: źródła z prawdziwego radia/odbiornika (nie DEMO/odtwarzanie).
// "none" = widmo wyłączone, ale to nadal praca z radiem (FTDX101D bez widma po USB, albo wybór użytkownika).
func realSource(name string) bool {
	switch name {
	case "radio", "icscope", "sdr", "sweep", "none":
		return true
	}
	return false
}

// isSimSource: tylko odtwarzanie zrzutu z pliku (2.0.0: DEMO usunięte jak w s710dr 2.1.0).
func isSimSource(name string) bool {
	return name == "replay"
}

// scopeSource: źródło widma wg ustawień (Ustawienia → Radio → Widmo).
func scopeSource() Source {
	c := getConfig()
	switch c.Radio.Scope {
	case "sdr":
		return SDRSource{}
	case "sweep":
		return SweepSource{}
	case "none":
		return NoneSource{}
	}
	switch capsOf(c.Radio.Model).Scope {
	case "ft4222":
		return RadioSource{}
	case "civ":
		return ICScopeSource{}
	}
	return NoneSource{}
}

// nearestSpanIdx: indeks SpanHz najbliższy podanej szerokości (opis w oknie).
func nearestSpanIdx(span uint32) byte {
	best, bd := 0, math.MaxFloat64
	for i, s := range SpanHz {
		if d := math.Abs(math.Log(float64(s) / float64(span+1))); d < bd {
			best, bd = i, d
		}
	}
	return byte(best)
}

// prepFrame: punkty (0–255) z zakresu start…end → ramka 850 binów w konwencji osi okna (span/0,93).
func prepFrame(pts []float64, start, end uint32, center bool) *Frame {
	f := &Frame{Prepared: true}
	if len(pts) < 2 || end <= start {
		return f
	}
	span := float64(end - start)
	c := (float64(start) + float64(end)) / 2
	full := span / axisK
	fs := c - full/2
	floor := pts[0]
	for _, v := range pts {
		if v < floor {
			floor = v
		}
	}
	for i := 0; i < WFSize; i++ {
		hz := fs + (float64(i)+0.5)*full/WFSize
		x := (hz - float64(start)) / span * float64(len(pts)-1)
		v := floor
		if x >= 0 && x <= float64(len(pts)-1) {
			k := int(x)
			if k >= len(pts)-1 {
				v = pts[len(pts)-1]
			} else {
				fr := x - float64(k)
				v = pts[k]*(1-fr) + pts[k+1]*fr
			}
		}
		f.Bins[i] = byte(clamp255(v))
	}
	st := rigState()
	f.StartHz, f.EndHz = uint32(fs), uint32(fs+full)
	f.SpanHz = end - start
	f.SpanIdx = nearestSpanIdx(f.SpanHz)
	f.VFOA, f.VFOB = st.FA, st.FB
	f.ScopeStart = start
	if st.SM >= 0 {
		f.SMeter = byte(st.SM)
	}
	if center {
		f.Family, f.ScopeCode = FamCenter, '0'
	} else {
		f.Family, f.ScopeCode = FamFixed, '2'
	}
	return f
}

// ---------- brak widma ----------

type NoneSource struct{}

func (NoneSource) Name() string { return "none" }
func (NoneSource) Run(stop <-chan struct{}, h *Hub) {
	h.SetState("idle", "none", "Widmo wyłączone (Ustawienia → Radio → Widmo)")
	<-stop
}

// ---------- IC-7300: CI-V 27 00 ----------

type ICScopeSource struct{}

func (ICScopeSource) Name() string { return "icscope" }

func (ICScopeSource) Run(stop <-chan struct{}, h *Hub) {
	var mu sync.Mutex
	last := time.Time{}
	setCivScopeSink(func(raw []byte, st, en uint32, center bool) {
		pts := make([]float64, len(raw))
		for i, b := range raw { // 00–A0 (0–160) → skala okna (szum ok. 60–90, silne sygnały 200+)
			v := float64(b)
			if v > 160 {
				v = 160
			}
			pts[i] = 40 + v*215/160
		}
		mu.Lock()
		last = time.Now()
		mu.Unlock()
		h.Frame(prepFrame(pts, st, en, center))
	})
	defer setCivScopeSink(nil)
	cat.civScope(true)
	defer cat.civScope(false)
	h.SetState("wait", "icscope", "Czekam na dane widma CI-V (IC-7300)…")
	tk := time.NewTicker(2 * time.Second)
	defer tk.Stop()
	for {
		select {
		case <-stop:
			return
		case <-tk.C:
		}
		mu.Lock()
		l := last
		mu.Unlock()
		if time.Since(l) > 6*time.Second {
			if !rigState().Connected {
				h.SetState("wait", "icscope", "IC-7300 niepołączone (CAT)")
			} else {
				h.SetState("error", "icscope_nodata", "Brak danych widma z IC-7300: MENU > SET > Connectors > CI-V: CI-V USB Port = Unlink from [REMOTE], CI-V USB Baud Rate = 115200, ustaw 115200 bd w programie")
				cat.civScope(true)
			}
		}
	}
}

// civScope: włącz/wyłącz wysyłanie danych widma (27 10 01 + 27 11 01 / 27 11 00) – tylko IC-7300.
func (c *Cat) civScope(on bool) {
	c.mu.Lock()
	p, d := c.port, c.drv
	c.mu.Unlock()
	ic, ok := d.(*ic7300Drv)
	if p == nil || !ok {
		return
	}
	if on {
		p.Write(append(ic.frame(0x27, []byte{0x10, 0x01}), ic.frame(0x27, []byte{0x11, 0x01})...))
	} else {
		p.Write(ic.ScopeOff())
	}
}

// ---------- sweep S-metrem ----------

type SweepSource struct{}

func (SweepSource) Name() string { return "sweep" }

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
	h.SetState("ok", "sweep", "Sweep S-metrem: radio przestraja się po paśmie (odsłuch przerywany)")
	for {
		select {
		case <-stop:
			return
		case <-time.After(1500 * time.Millisecond): // przerwa na odsłuch na własnym VFO
		}
		st := rigState()
		if !st.Connected || st.Src != "cat" || sweepBusy() || st.FA == 0 {
			continue
		}
		c := getConfig().Radio
		center := st.FA
		n := c.SweepSpan / c.SweepStep
		if n < 10 {
			n = 10
		}
		start := center - uint32(c.SweepSpan/2)
		pts := make([]float64, n+1)
		ok := true
		for i := 0; i <= n && ok; i++ {
			select {
			case <-stop:
				cat.Tune(center)
				return
			default:
			}
			if sweepBusy() {
				ok = false
				break
			}
			f := start + uint32(i*c.SweepStep)
			if cat.Tune(f) != nil {
				ok = false
				break
			}
			time.Sleep(90 * time.Millisecond) // strojenie (co 40 ms) + odczyt SM0 w odpytywaniu
			s := cat.State()
			if s.FA != f { // użytkownik przestroił radio – przerwij przebieg
				ok = false
				break
			}
			pts[i] = float64(s.SM)
		}
		cat.Tune(center)
		if ok {
			h.Frame(prepFrame(pts, start, start+uint32(n*c.SweepStep), true))
		}
	}
}

// ---------- zewnętrzny SDR (rtl_tcp) ----------

type SDRSource struct{}

func (SDRSource) Name() string { return "sdr" }

// rtl_tcp: polecenia 5 B (kod + uint32 big-endian): 1 częst., 2 próbkowanie, 3 tryb wzmocnienia,
// 4 wzmocnienie (0,1 dB), 5 korekta ppm, 8 AGC RTL, 9 direct sampling. Dane: uint8 I/Q.
func rtlCmd(w io.Writer, code byte, v uint32) error {
	var b [5]byte
	b[0] = code
	binary.BigEndian.PutUint32(b[1:], v)
	_, err := w.Write(b[:])
	return err
}

// sdrPlan: częstotliwość strojenia SDR i mapowanie osi na częstotliwość radia.
type sdrPlan struct {
	tune   uint32  // częstotliwość SDR
	ref    float64 // częstotliwość SDR odpowiadająca VFO radia
	invert bool
}

func makeSDRPlan(c SDRConf, vfo uint32, rate int) sdrPlan {
	shift := float64(rate) / 4 // poza prążkiem DC
	if c.Feed == "if" {
		ref := float64(c.IFHz + c.OffsetHz)
		return sdrPlan{tune: uint32(ref - shift), ref: ref, invert: c.Invert}
	}
	ref := float64(vfo) + float64(c.OffsetHz)
	return sdrPlan{tune: uint32(ref - shift), ref: ref, invert: c.Invert}
}

func (SDRSource) Run(stop <-chan struct{}, h *Hub) {
	defer stopRTL()
	var lim rtlRestarts
	for {
		if useOwnRTL(getConfig().Radio.SDR) && !lim.allow(time.Now()) {
			stopRTL()
			h.SetState("error", "sdr-limit", errRTLLimit.Error())
			<-stop
			return
		}
		err := sdrSession(stop, h)
		select {
		case <-stop:
			return
		default:
		}
		var fe *rtlFatal
		if errors.As(err, &fe) { // 2.0.0: wymaga działania użytkownika (sterownik, API, podłączenie) – komunikat i ponowienie co 10 s
			stopRTL()
			h.SetState("error", "sdr-"+fe.kind, fe.msg)
			lim = rtlRestarts{}
			select {
			case <-stop:
				return
			case <-time.After(10 * time.Second):
			}
			continue
		}
		if err != nil {
			h.SetState("error", "sdr", "SDR (rtl_tcp): "+err.Error())
		}
		select {
		case <-stop:
			return
		case <-time.After(3 * time.Second):
		}
	}
}

// useOwnRTL: własny, dołączony rtl_tcp (domyślnie) – gdy serwer jest lokalny i nie wybrano zewnętrznego.
func useOwnRTL(c SDRConf) bool {
	return !c.External && (c.Host == "" || c.Host == "127.0.0.1" || c.Host == "localhost")
}

// rtlTunerName: typ tunera z nagłówka rtl_tcp (librtlsdr enum rtlsdr_tuner).
func rtlTunerName(t uint32) string {
	switch t {
	case 1:
		return "E4000"
	case 2:
		return "FC0012"
	case 3:
		return "FC0013"
	case 4:
		return "FC2580"
	case 5:
		return "R820T/R820T2/R860"
	case 6:
		return "R828D"
	}
	return "nieznany"
}

// sdrModel: model i ustawienia odbiornika (PLAN-V2, tabela modeli). ds: 0 = wył./auto sterownika Blog, 2 = Q.
type sdrModel struct {
	name    string
	hf      bool // odbiera KF (< 24 MHz)
	ds      uint32
	rtlAGC  bool
	warning string
}

func pickSDRModel(tuner uint32, v4 bool, tuneHz uint32, userDS int) sdrModel {
	low := tuneHz < 24000000
	switch {
	case v4 || tuner == 6:
		// V4: KF przez wbudowany konwerter, direct sampling „nie daje wyników” – zawsze 0
		return sdrModel{name: "RTL-SDR Blog V4 (R828D)", hf: true, ds: 0}
	case tuner == 5:
		m := sdrModel{name: "RTL-SDR z R820T/R860 (np. Blog V3, Nooelec SMArt v5)", hf: true, ds: uint32(userDS)}
		if low {
			m.ds, m.rtlAGC = 2, true // KF tylko przez direct sampling Q
		}
		return m
	}
	m := sdrModel{name: "RTL-SDR z tunerem " + rtlTunerName(tuner), hf: false, ds: uint32(userDS)}
	if low {
		m.warning = "Ten odbiornik (" + rtlTunerName(tuner) + ") nie odbiera KF poniżej 24 MHz – do IF 9 MHz potrzebny jest RTL-SDR Blog V4 albo V3."
	}
	return m
}

func sdrSession(stop <-chan struct{}, h *Hub) error {
	c := getConfig().Radio.SDR
	port := c.Port
	var info rtlInfo
	if useOwnRTL(c) {
		h.SetState("wait", "sdr", "Uruchamiam serwer SDR…")
		p, inf, err := startSDRServer(sdrKindOf(c.Model), c.Model, c.Port)
		if err != nil {
			return err
		}
		port, info = p, inf
	}
	host := c.Host
	if host == "" {
		host = "127.0.0.1"
	}
	addr := net.JoinHostPort(host, fmt.Sprint(port))
	h.SetState("wait", "sdr", "Łączę z "+addr+" (rtl_tcp)…")
	conn, err := net.DialTimeout("tcp", addr, 4*time.Second)
	if err != nil {
		return err
	}
	defer conn.Close()
	go func() { <-stop; conn.Close() }()
	hdr := make([]byte, 12)
	conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	if _, err := io.ReadFull(conn, hdr); err != nil {
		return fmt.Errorf("brak nagłówka rtl_tcp: %w", err)
	}
	if string(hdr[:4]) != "RTL0" {
		return fmt.Errorf("to nie jest serwer rtl_tcp (nagłówek %q)", hdr[:4])
	}
	tuner := binary.BigEndian.Uint32(hdr[4:8])
	gains := int(binary.BigEndian.Uint32(hdr[8:12]))
	rate := c.Rate
	if rate <= 0 {
		rate = 2048000
	}
	vfo0 := mainVFO()
	plan := makeSDRPlan(c, vfo0, rate)
	model := pickSDRModel(tuner, info.V4, plan.tune, c.Direct)
	if sdrKindOf(c.Model) == "rsp" || (sdrKindOf(c.Model) == "" && sdrLastKind() == "rsp") {
		// SDRplay przez rsp_tcp (tryb zgodny z rtl_tcp): KF bez direct sampling; „RTL AGC” = LNA włączone (README rsp_tcp)
		model = sdrModel{name: "SDRplay RSP (rsp_tcp)", hf: true, ds: 0, rtlAGC: true}
	} else if c.Model == "rtl-v4" && !info.V4 && tuner == 6 {
		model.name += " (V4 z ustawień)"
	}
	sdrLogf("SDR: %s, tuner %s (%d), wzmocnień %d, wejście %s, IF %d Hz, DS %d, próbkowanie %d", model.name, rtlTunerName(tuner), tuner, gains, c.Feed, c.IFHz, model.ds, rate)
	if model.warning != "" {
		h.SetState("error", "sdr-nohf", model.warning)
	}
	sent := []string{}
	cmd := func(code byte, v uint32) {
		rtlCmd(conn, code, v)
		sent = append(sent, fmt.Sprintf("%02x=%d", code, int32(v)))
	}
	cmd(0x0e, 0) // bias-T zawsze wyłączony (0x0a offset tuning nigdy nie jest wysyłane)
	cmd(2, uint32(rate))
	if c.PPM != 0 {
		cmd(5, uint32(int32(c.PPM)))
	}
	cmd(9, model.ds)
	cmd(8, b2u(model.rtlAGC))
	autoGain := c.Gain <= 0 && gains > 0
	gIdx := gains * 6 / 10
	if c.Gain > 0 {
		cmd(3, 1)
		cmd(4, uint32(c.Gain))
	} else if autoGain {
		cmd(3, 1)
		cmd(0x0d, uint32(gIdx))
	} else {
		cmd(3, 0)
	}
	cmd(1, plan.tune)
	sdrLogf("SDR: komendy rtl_tcp: %s", strings.Join(sent, " "))
	span := float64(sdrSpan())
	var n, accN int
	var win, acc []float64
	var buf []byte
	var x []complex128
	setupFFT := func() { // rozmiar FFT zależny od spanu (zmiana spanu w radiu w trakcie sesji – bez restartu rtl_tcp)
		n = 4096
		for n < 65536 && float64(rate)/float64(n) > span/1200 {
			n *= 2
		}
		win = make([]float64, n)
		for i := range win {
			win[i] = 0.5 - 0.5*math.Cos(2*math.Pi*float64(i)/float64(n-1))
		}
		buf = make([]byte, 2*n)
		acc = make([]float64, n)
		accN = 0
		x = make([]complex128, n)
	}
	setupFFT()
	spanChk := time.Now()
	lastTune := time.Now()
	frameEvery := time.Second / 30
	lastFrame := time.Now()
	var tel sdrTelemetry
	tel.start = time.Now()
	floorEMA := math.NaN()
	h.SetState("ok", "sdr", fmt.Sprintf("SDR %s: %s, %d S/s, FFT %d", addr, model.name, rate, n))
	for {
		if time.Since(spanChk) > 500*time.Millisecond {
			spanChk = time.Now()
			if sp := float64(sdrSpan()); sp != span {
				span = sp
				setupFFT()
			}
		}
		vfo := mainVFO()
		np := makeSDRPlan(c, vfo, rate)
		if np.tune != plan.tune && time.Since(lastTune) > 100*time.Millisecond {
			// RF: przestrajaj SDR dopiero, gdy VFO wyjdzie poza ~40 % pasma (mniej skoków); IF: częstotliwość stała
			if c.Feed == "if" || math.Abs(float64(vfo)+float64(c.OffsetHz)-float64(plan.tune)-float64(rate)/4) > 0.4*float64(rate)/2 || plan.tune == 0 {
				plan = np
				rtlCmd(conn, 1, plan.tune)
				lastTune = time.Now()
				for i := range acc {
					acc[i] = 0
				}
				accN = 0
			} else {
				plan.ref = np.ref // ten sam strój SDR, nowe położenie VFO na osi
			}
		}
		conn.SetReadDeadline(time.Now().Add(5 * time.Second))
		if _, err := io.ReadFull(conn, buf); err != nil {
			return err
		}
		tel.addIQ(buf)
		for i := 0; i < n; i++ {
			x[i] = complex((float64(buf[2*i])-127.4)/128*win[i], (float64(buf[2*i+1])-127.4)/128*win[i])
		}
		fft(x)
		for i := 0; i < n; i++ {
			acc[i] += real(x[i])*real(x[i]) + imag(x[i])*imag(x[i])
		}
		accN++
		if time.Since(lastFrame) < frameEvery {
			continue
		}
		lastFrame = time.Now()
		if autoGain {
			if ng := tel.gainStep(gIdx, gains); ng != gIdx {
				gIdx = ng
				rtlCmd(conn, 0x0d, uint32(gIdx))
			}
		}
		pts, med, peak := sdrPoints(acc, accN, n, rate, span, plan)
		if math.IsNaN(floorEMA) {
			floorEMA = med
		} else {
			floorEMA = 0.95*floorEMA + 0.05*med
		}
		for k := range pts { // szum ≈ 40, 2,5 jednostki/dB (~85 dB zakresu) – niezależnie od wzmocnienia
			pts[k] = 40 + (pts[k]-floorEMA)*2.5
		}
		for i := range acc {
			acc[i] = 0
		}
		accN = 0
		tel.frame(floorEMA, peak)
		if tel.due() {
			sdrLogf("SDR: %s; strój %d Hz, ref %.0f Hz, wejście %s, DS %d, wzm. idx %d/%d, VFO %d", tel.report(), plan.tune, plan.ref, c.Feed, model.ds, gIdx, gains, vfo)
		}
		half := span / 2
		if vfo > uint32(half) {
			st := vfo - uint32(half)
			h.Frame(prepFrame(pts, st, st+uint32(span), true))
		}
	}
}

// mainVFO: częstotliwość odbiornika MAIN (widmo SDR z IF OUT MAIN); w trybie SUB kanoniczne FB = MAIN.
func mainVFO() uint32 {
	st := rigState()
	if rxSub.Load() && getConfig().Radio.Model == "ftdx101d" && st.FB != 0 {
		return st.FB
	}
	return st.FA
}

func b2u(b bool) uint32 {
	if b {
		return 1
	}
	return 0
}

// sdrPoints: widmo w częstotliwościach radia (VFO ± span/2) jako ~WFSize·axisK pikseli, każdy = maksimum binów FFT
// w pikselu (wąskie nośne nie znikają przy zmniejszaniu). Wartości w dB; zwraca też medianę (szum) i szczyt.
func sdrPoints(acc []float64, accN, n, rate int, span float64, plan sdrPlan) ([]float64, float64, float64) {
	m := 790 // ≈ WFSize·axisK (850·0,93)
	pts := make([]float64, m)
	binHz := float64(rate) / float64(n)
	half := span / 2
	px := span / float64(m)
	for k := 0; k < m; k++ {
		lo, hi := -half+float64(k)*px, -half+float64(k+1)*px
		best := -1.0
		for f := lo; f < hi+binHz/2; f += binHz / 2 {
			off := f
			if plan.invert {
				off = -off
			}
			bi := int(math.Round((plan.ref + off - float64(plan.tune)) / binHz))
			if bi < 0 {
				bi += n
			}
			if bi < 0 || bi >= n {
				continue
			}
			if p := acc[bi] / float64(max(accN, 1)); p > best {
				best = p
			}
		}
		if best < 0 {
			best = 0
		}
		pts[k] = 10 * math.Log10(best+1e-12)
	}
	srt := append([]float64(nil), pts...)
	sort.Float64s(srt)
	return pts, srt[len(srt)/2], srt[len(srt)-1]
}

// sdrTelemetry: pomiary do logu diagnostycznego co 15 s (PLAN-V2 krok 4) i do automatycznego wzmocnienia.
type sdrTelemetry struct {
	start, last     time.Time
	sumSq           float64
	cnt, clip       int
	frames          int
	floor, peak     float64
	winSq           float64
	winCnt, winClip int
}

func (t *sdrTelemetry) addIQ(b []byte) {
	for _, v := range b {
		d := (float64(v) - 127.4) / 128
		t.sumSq += d * d
		t.winSq += d * d
		if v == 0 || v == 255 {
			t.clip++
			t.winClip++
		}
	}
	t.cnt += len(b)
	t.winCnt += len(b)
}

// gainStep: co ~0,5 s – przesterowanie > 0,1 % → niżej; RMS < −30 dBFS → wyżej (indeks 0x0d).
func (t *sdrTelemetry) gainStep(idx, gains int) int {
	if t.winCnt < 1000000 {
		return idx
	}
	rms := 10 * math.Log10(t.winSq/float64(t.winCnt)+1e-12)
	clip := float64(t.winClip) / float64(t.winCnt)
	t.winSq, t.winCnt, t.winClip = 0, 0, 0
	switch {
	case clip > 0.001 && idx > 0:
		return idx - 1
	case rms < -30 && clip == 0 && idx < gains-1:
		return idx + 1
	}
	return idx
}

func (t *sdrTelemetry) frame(floor, peak float64) { t.frames++; t.floor, t.peak = floor, peak }

func (t *sdrTelemetry) due() bool {
	if t.last.IsZero() {
		t.last = t.start
	}
	return time.Since(t.last) >= 15*time.Second
}

func (t *sdrTelemetry) report() string {
	el := time.Since(t.last).Seconds()
	rms := 10 * math.Log10(t.sumSq/float64(max(t.cnt, 1))+1e-12)
	s := fmt.Sprintf("RMS %.1f dBFS, przester. %.3f %%, szum %.1f dB, szczyt %.1f dB, %.1f kl/s", rms, 100*float64(t.clip)/float64(max(t.cnt, 1)), t.floor, t.peak, float64(t.frames)/el)
	t.sumSq, t.cnt, t.clip, t.frames, t.last = 0, 0, 0, 0, time.Now()
	return s
}

// sdrSpan: szerokość widma SDR w oknie (Ustawienia → Radio → SDR), nie większa niż ~80 % próbkowania/2.
func sdrSpan() int {
	cf := getConfig()
	c := cf.Radio.SDR
	span := c.Span
	// 2.0.0 (t520): FTDX101D – szerokość widma SDR = SPAN ustawiony w radiu (SS05, odczyt co kilka sekund); zmiana w radiu widać w programie
	if ssSpanSDR(cf.Radio.Model) {
		if v := rigState().X["SS05"]; len(v) >= 5 && v[4] >= '0' && v[4] <= '9' {
			span = int(SpanHz[v[4]-'0'])
		}
	}
	if max := c.Rate * 4 / 10; span > max {
		return max
	}
	if span < 1000 {
		span = 1000
	}
	return span
}

// fft: radix-2 w miejscu (n = potęga 2).
func fft(a []complex128) {
	n := len(a)
	for i, j := 1, 0; i < n; i++ {
		bit := n >> 1
		for ; j&bit != 0; bit >>= 1 {
			j ^= bit
		}
		j ^= bit
		if i < j {
			a[i], a[j] = a[j], a[i]
		}
	}
	for l := 2; l <= n; l <<= 1 {
		w := cmplx.Exp(complex(0, -2*math.Pi/float64(l)))
		for i := 0; i < n; i += l {
			wn := complex(1, 0)
			for k := 0; k < l/2; k++ {
				u, v := a[i+k], a[i+k+l/2]*wn
				a[i+k], a[i+k+l/2] = u+v, u-v
				wn *= w
			}
		}
	}
}
