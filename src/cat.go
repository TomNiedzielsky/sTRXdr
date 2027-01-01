// SPDX-License-Identifier: GPL-3.0-only
//
// CAT FT-710 (port Enhanced / CAT-1). Źródło komend: FT-710 CAT Operation Reference Manual 2306-C
// (Yaesu, PDF z yaesu.com, odczyt 21.11.2026). Numery stron poniżej = numer wydrukowany na stronie PDF.
//
// BEZPIECZEŃSTWO:
//   - wysyłamy WYŁĄCZNIE ramki z białej listy catRules (każda reguła ma odnośnik do strony podręcznika),
//   - TX1;/TX0; (CAT OM str. 21, "TX SET": P1 0 = RADIO TX OFF/CAT TX OFF, 1 = CAT TX ON) może wysłać
//     tylko kontroler PTT (ptt.go) przez Key(); write() je odrzuca,
//   - DTR zawsze WYŁ, RTS domyślnie WYŁ (CAT-2/RTS/DTR mogą kluczować PTT – nie używamy).
package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"go.bug.st/serial"
)

type catRule struct {
	re  *regexp.Regexp
	doc string
}

var catRules = []catRule{
	{regexp.MustCompile(`^FA\d{9};$`), "FA set VFO-A, str. 13"},
	{regexp.MustCompile(`^FA;$`), "FA read, str. 13"},
	{regexp.MustCompile(`^FB;$`), "FB read, str. 13"},
	{regexp.MustCompile(`^MD0;$`), "MD read, str. 15"},
	{regexp.MustCompile(`^MD0[1-9A-F];$`), "MD set (P1=0 MAIN, P2 1–F), str. 15"},
	{regexp.MustCompile(`^SM[01];$`), "SM S-meter read (0 MAIN, 1 SUB), FTDX101 CAT s. 21"},
	{regexp.MustCompile(`^RM[1-9];$`), "RM read meter (1 S MAIN, 2 S SUB, 3 COMP, 4 ALC, 5 PO, 6 SWR, 7 IDD, 8 VDD, 9 TEMP), FTDX101 CAT s. 19"},
	{regexp.MustCompile(`^IF;$`), "IF information read, str. 14"},
	{regexp.MustCompile(`^SH0;$`), "SH width read, str. 20"},
	{regexp.MustCompile(`^SH00([0-4]\d);$`), "SH width set (FT-710 P3 00–23 Table 3 s. 20; zakres per radio w sterowniku)"},
	{regexp.MustCompile(`^IS0;$`), "IS IF-SHIFT read, str. 15"},
	{regexp.MustCompile(`^IS00[+-](0\d{3}|1[01]\d{2}|1200);$`), "IS IF-SHIFT set (P4 0–1200 Hz, krok 20 Hz), str. 15"},
	{regexp.MustCompile(`^PC;$`), "PC power read, str. 18"},
	{regexp.MustCompile(`^PC(00[5-9]|0[1-9]\d|100);$`), "PC power set 005–100, str. 18"},
	{regexp.MustCompile(`^RI0;$`), "RI radio information read, str. 19"},
	{regexp.MustCompile(`^TX;$`), "TX read, str. 21"},
	{regexp.MustCompile(`^ID;$`), "ID read, str. 13"},
	{regexp.MustCompile(`^AI;$`), "AI read (Auto Information 0/1), FTDX101 CAT s. 6 – tylko odczyt do diagnostyki"},
	{regexp.MustCompile(`^VS;$`), "VS read (0 MAIN / 1 SUB), FTDX101 CAT – tylko odczyt do diagnostyki"},
	{regexp.MustCompile(`^RS;$`), "RS read (0 normal / 1 menu), FTDX101 CAT – tylko odczyt do diagnostyki"},
	{regexp.MustCompile(`^BS(0\d|10);$`), "BS band select 00–10, str. 7"},
	{regexp.MustCompile(`^MC0(0[1-9]|[1-9]\d);$`), "MC memory channel 001–099, str. 15"},
	{regexp.MustCompile(`^CF00[01];$`), "CF clar read, str. 8"},
	{regexp.MustCompile(`^CF001[+-]\d{4};$`), "CF clar frequency set, str. 8"},
	{regexp.MustCompile(`^CF000[01]0000;$`), "CF RX clar on/off (TX clar zawsze OFF), str. 8"},
}

var catKeyRe = regexp.MustCompile(`^TX[01];$`) // tylko przez Key()

func catAllowedCmd(cmd string) bool {
	for _, r := range catRules {
		if r.re.MatchString(cmd) {
			return true
		}
	}
	return false
}

// catModemLines: ustawianie linii DTR/RTS przy otwarciu (zawsze true w programie;
// wyłączane tylko w teście na wirtualnym pty, który nie obsługuje linii modemu).
var catModemLines = true

type Cat struct {
	mu       sync.Mutex
	port     serial.Port
	st       RigState
	lastRx   time.Time
	pending  uint32 // ostatnia żądana częstotliwość (koalescencja strojenia)
	tuneAt   time.Time
	queue    []string     // polecenia ustawień (MD/SH/PC/BS/MC/CF)
	midIdx   int          // 2.2.0: indeks pollMid
	rejects  atomic.Int64 // odpowiedzi „?” od połączenia (CW: czy radio przyjęło KY)
	queueSrc []string     // 1.0.3: kto dodał polecenie do kolejki (diag.go)
	pendSrc  string       // 1.0.3: kto zażądał strojenia (diag.go)
	bg       []string     // odczyty w tle (kopia ustawień radia) – dopiero gdy queue jest pusta, nie w czasie nadawania
	keyReq   int          // -1 brak, 0 TX0, 1 TX1
	keyOn    bool
	keyOffAt time.Time
	wake     chan struct{}
	stop     chan struct{}
	pollIdx  int
	faMoved  time.Time // 2.0.0: ostatnia zmiana FA z radia (szybsze odpytywanie FA na FTDX101D/IC-7300)
	fastTog  bool
	slowIdx  int
	ans      map[string]string // ostatnie odpowiedzi radia (catx.go)
	ansAt    map[string]time.Time
	setAt    map[string]time.Time // 1.1.0: kiedy program ostatnio USTAWIŁ dany parametr (stary odczyt nie cofa nowej wartości)
	mdAt     time.Time            // ostatni odczyt MD0 (IF nie nadpisuje innego trybu)
	pcAt     time.Time            // ostatni odczyt mocy (PC)
	faAt     time.Time            // ostatnia odpowiedź FA
	drv      Driver               // sTRXdr: sterownik wybranego radia (radio.go)
	swrN     int                  // 2.2.0 (E5): liczba odczytów RM6 (świeżość pomiaru w sweepie SWR)
	userGen  uint64               // 3.0.3: licznik strojeń programu/użytkownika (sweep S-metrem nie nadpisuje nowej częstotliwości)
	smAt     time.Time            // 3.0.3: ostatni odczyt S-metru MAIN (sweep czeka na świeży)
}

var cat = &Cat{wake: make(chan struct{}, 1), keyReq: -1, st: RigState{Src: "cat", SM: -1, SMSub: -1, VS: -1, PO: -1, SWR: -1, ALC: -1, COMP: -1, VDD: -1, IDD: -1, Width: -1, Power: -1}}

func FormatFA(hz uint32) (string, error) {
	top := uint32(75000000)
	if curDriver().ID() == "hamlib" { // radia z 2 m i 70 cm (np. FT-991A)
		top = 470000000
	}
	if hz < 30000 || hz > top {
		return "", fmt.Errorf("częstotliwość poza zakresem radia: %d Hz", hz)
	}
	return fmt.Sprintf("FA%09d;", hz), nil
}

func (c *Cat) State() RigState {
	c.mu.Lock()
	defer c.mu.Unlock()
	s := c.st
	s.Src = "cat"
	if len(c.ans) > 0 {
		s.X = make(map[string]string, len(c.ans))
		for k, v := range c.ans {
			s.X[k] = v
		}
	}
	if !c.lastRx.IsZero() {
		s.LastRx = time.Since(c.lastRx).Milliseconds()
	} else {
		s.LastRx = -1
	}
	// 1.0.6: wszystko na VFO A (MAIN): st.SM to zawsze S-metr MAIN (SM0/RM1), niezależnie od VS w radiu; SUB tylko jako SMSub.
	return s
}

func ListPorts() []map[string]string {
	var out []map[string]string
	if det, err := detailedPorts(); err == nil && len(det) > 0 {
		for _, p := range det {
			d := p.Product
			if p.VID != "" {
				d = strings.TrimSpace(fmt.Sprintf("%s (USB %s:%s)", p.Product, p.VID, p.PID))
			}
			out = append(out, map[string]string{"name": p.Name, "desc": d})
		}
		return out
	}
	names, _ := serial.GetPortsList()
	for _, n := range names {
		out = append(out, map[string]string{"name": n, "desc": ""})
	}
	return out
}

func (c *Cat) Connect(port string, baud, stopBits int, rts bool) error {
	c.Disconnect()
	if port == "" {
		return errors.New("nie wybrano portu COM")
	}
	sb := serial.TwoStopBits
	if stopBits == 1 {
		sb = serial.OneStopBit
	}
	mode := &serial.Mode{BaudRate: baud, DataBits: 8, Parity: serial.NoParity, StopBits: sb,
		InitialStatusBits: &serial.ModemOutputBits{RTS: rts, DTR: false}}
	if !catModemLines {
		mode.InitialStatusBits = nil
	}
	lines := catModemLines
	p, err := serial.Open(port, mode)
	if err != nil && lines && strings.Contains(err.Error(), "modem bits") {
		// port wirtualny bez linii modemu (pty, socat, mostki sieciowe): otwórz bez ustawiania RTS/DTR
		mode.InitialStatusBits, lines = nil, false
		p, err = serial.Open(port, mode)
	}
	if err != nil {
		err = serialOpenHint(port, err) // Linux: brak grupy dialout → podpowiedź w dzienniku i w oknie
		c.mu.Lock()
		c.st = RigState{Src: "cat", Port: port, Baud: baud, Err: err.Error()}
		c.mu.Unlock()
		return err
	}
	if lines {
		// DTR zawsze wyłączony (nie PTT). RTS: SetCommState bywa „puste” na USB-VCP (uwaga w go.bug.st/serial) –
		// ustawiamy dwukrotnie i czekamy, żeby radio z CAT RTS=ON zdążyło zobaczyć aktywną linię przed ID;/odpytywaniem.
		p.SetDTR(false)
		p.SetRTS(rts)
		p.SetDTR(false)
		p.SetRTS(rts)
		if rts {
			time.Sleep(80 * time.Millisecond)
		}
	}
	return c.attach(p, port, baud, stopBits, rts, lines)
}

// ConnectHamlib: 2.2.1 (E8) – profil „Inne radio (Hamlib)”: gniazdo rigctld w miejscu portu COM (drv_hamlib.go).
func (c *Cat) ConnectHamlib(h HamlibConf) error {
	c.Disconnect()
	p, label, err := hamlibDial(h)
	if err != nil {
		c.mu.Lock()
		c.st = RigState{Src: "cat", Port: label, Err: err.Error()}
		c.mu.Unlock()
		return err
	}
	return c.attach(p, label, h.Baud, 1, false, false)
}

// attach: wspólny start połączenia (sterownik, stan, czytnik, odpytywanie) – port COM albo rigctld.
func (c *Cat) attach(p serial.Port, port string, baud, stopBits int, rts, modem bool) error {
	p.SetReadTimeout(100 * time.Millisecond)
	drv := curDriver()
	drv.Reset()
	modeEntered.Store(false) // moduł zapisany do tej chwili = ślad po poprzednim połączeniu albo awarii
	c.mu.Lock()
	c.drv = drv
	c.port = p
	c.stop = make(chan struct{})
	c.st = RigState{Src: "cat", Connected: true, Port: port, Baud: baud, SM: -1, SMSub: -1, VS: -1, PO: -1, SWR: -1, ALC: -1, COMP: -1, VDD: -1, IDD: -1, Width: -1, Power: -1}
	c.lastRx = time.Time{}
	c.queue, c.queueSrc, c.bg = nil, nil, nil
	c.keyReq, c.keyOn = -1, false
	c.pollIdx = 0
	c.ans, c.ansAt, c.setAt = map[string]string{}, map[string]time.Time{}, map[string]time.Time{}
	stop := c.stop
	c.mu.Unlock()
	diagConnected(port, baud, stopBits, rts)
	if modem {
		diagModem(p, "po otwarciu", rts)
		go catRTSKeep(p, stop, rts)
	}
	if b := drv.Init(); len(b) > 0 {
		diagTX("(init)", b, "Connect/drv.Init")
		writeFrames(p, b)
	}
	go c.reader(p, stop)
	go c.poller(stop)
	c.enqueue("ID;")
	go catSelfTest(c, stop)
	go func() { // kopia ustawień radia z datą przy każdym połączeniu
		time.Sleep(1500 * time.Millisecond)
		if isStopped(stop) {
			return // połączenie zastąpione (np. próba innych ustawień w catprobe.go)
		}
		if drv.ID() == "hamlib" {
			// 2.2.1 (E8): Hamlib nie ma menu radia do skopiowania
		} else if _, err := c.BackupRadio(); err != nil {
			log.Printf("kopia ustawień radia: %v", err)
		}
		if isStopped(stop) {
			return
		}
		if onCatConnected != nil {
			onCatConnected()
		}
	}()
	return nil
}

// portCloseTimeout: tyle czeka Disconnect na zapis końcowy i zamknięcie portu; zawieszony sterownik USB
// (kabel wyjęty, radio wyłączone) nie może wstrzymać reszty programu.
var portCloseTimeout = 3 * time.Second

func (c *Cat) Disconnect() {
	// Pod blokadą tylko zmiana stanu. Zapis do portu i Close() idą POZA nią: na Windows potrafią się zawiesić
	// (zawieszony sterownik USB), a c.mu czytają m.in. State() i migawka stanu wysyłana do okna co 250 ms.
	c.mu.Lock()
	p := c.port
	var tx0, scopeOff []byte
	if p != nil {
		if c.keyOn { // bezpieczeństwo: przed rozłączeniem zawsze TX0
			tx0 = c.encKey(false)
		}
		if so, ok := c.drv.(interface{ ScopeOff() []byte }); ok {
			scopeOff = so.ScopeOff()
		}
		close(c.stop)
		c.port = nil
	}
	c.st.Connected = false
	c.keyOn = false
	c.mu.Unlock()
	if p == nil {
		return
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		if tx0 != nil {
			p.Write(tx0)
			log.Printf("CAT: TX0; przed rozłączeniem")
		}
		if scopeOff != nil {
			sendScopeOff(p, scopeOff)
		}
		p.Close()
	}()
	select {
	case <-done:
	case <-time.After(portCloseTimeout):
		log.Printf("CAT: port nie odpowiada na zamknięcie od %s – porzucam (sterownik USB zawieszony?)", portCloseTimeout)
	}
	diagf("=== ROZŁĄCZONO CAT (wołał: %s)", diagCaller())
}

// onCatConnected: wywoływane po połączeniu i kopii ustawień (np. odtworzenie trybu CW/FT8 po awarii).
var onCatConnected func()

func (c *Cat) write(cmd string) error { return c.writeL(cmd, "") }

func (c *Cat) writeL(cmd, src string) error {
	if !catAllowedSet(cmd) {
		log.Printf("CAT: ZABLOKOWANO niedozwoloną ramkę %q", cmd)
		diagf("ZABLOKOWANO niedozwoloną ramkę %q src=%s", cmd, src)
		return fmt.Errorf("niedozwolona komenda CAT %q", cmd)
	}
	return c.rawL(cmd, src)
}

func (c *Cat) raw(cmd string) error { return c.rawL(cmd, "") }

// rawL: src – nazwa źródła ramki do dziennika diagnostycznego (puste = ustal po stosie wywołań).
func (c *Cat) rawL(cmd, src string) error {
	c.mu.Lock()
	p := c.port
	c.mu.Unlock()
	if p == nil {
		return errNoRig
	}
	c.mu.Lock()
	d := c.drv
	c.mu.Unlock()
	if d == nil {
		d = curDriver()
	}
	b, err := d.Encode(cmd)
	if err == errUnsupported {
		return nil // radio nie ma tej funkcji – pomijamy
	}
	if err != nil || len(b) == 0 {
		return err
	}
	if src == "" {
		src = diagCaller()
	}
	diagTX(cmd, b, src)
	return writeFrames(p, b)
}

// civGap: przerwa między ramkami CI-V jednej komendy (2.2.0, t607: IC-7300 przy dwóch ramkach w jednym
// zapisie wykonał tylko pierwszą – 06 01 01 bez 1A 06 01 01, czyli USB zamiast USB-D i 0 W w FT8).
var civGap = 30 * time.Millisecond

// writeFrames: CI-V (FE FE … FD) – każda ramka osobno z przerwą civGap; inne protokoły bez zmian.
func writeFrames(p io.Writer, b []byte) error {
	fr := civFrames(b)
	if len(fr) < 2 {
		_, err := p.Write(b)
		return err
	}
	for i, f := range fr {
		if i > 0 {
			time.Sleep(civGap)
		}
		if _, err := p.Write(f); err != nil {
			return err
		}
	}
	return nil
}

// civFrames: dzieli bajty na ramki CI-V (FE FE … FD); nil, gdy to nie CI-V.
func civFrames(b []byte) [][]byte {
	if len(b) < 2 || b[0] != 0xFE || b[1] != 0xFE {
		return nil
	}
	var out [][]byte
	start := 0
	for i, x := range b {
		if x == 0xFD {
			out = append(out, b[start:i+1])
			start = i + 1
		}
	}
	if start < len(b) {
		out = append(out, b[start:])
	}
	return out
}

// encKey: ramka PTT (TX1/TX0) w protokole radia. TX0 musi zawsze dać się zakodować.
func (c *Cat) encKey(on bool) []byte {
	cmd := "TX0;"
	if on {
		cmd = "TX1;"
	}
	d := c.drv
	if d == nil {
		d = curDriver()
	}
	b, err := d.Encode(cmd)
	if err != nil || len(b) == 0 {
		return []byte(cmd)
	}
	return b
}

// supports: czy wybrane radio ma odpowiednik komendy (bez blokady c.mu).
func (c *Cat) supports(cmd string) bool {
	c.mu.Lock()
	d := c.drv
	c.mu.Unlock()
	if d == nil {
		d = curDriver()
	}
	return d.Supports(cmd)
}

func (c *Cat) kick() {
	select {
	case c.wake <- struct{}{}:
	default:
	}
}

func (c *Cat) enqueue(cmd string) error {
	if !catAllowedCmd(cmd) {
		log.Printf("CAT: ZABLOKOWANO niedozwoloną ramkę %q", cmd)
		return fmt.Errorf("niedozwolona komenda CAT %q", cmd)
	}
	if !c.supports(cmd) {
		return errUnsupported
	}
	c.mu.Lock()
	if c.port == nil {
		c.mu.Unlock()
		return errNoRig
	}
	if c.keyOn && !strings.HasPrefix(cmd, "PC") {
		c.mu.Unlock()
		return errTXBusy
	}
	if len(c.queue) < 32 {
		c.queue = append(c.queue, cmd)
		c.queueSrc = append(c.queueSrc, "enqueue←"+diagCaller())
	} else {
		diagf("KOLEJKA pełna (%d), pominięto %q", len(c.queue), cmd)
	}
	c.mu.Unlock()
	c.kick()
	return nil
}

// Tune: zapamiętuje częstotliwość; poller wysyła najnowszą (max co 40 ms). Przy TX – odmowa (errTXBusy).
func (c *Cat) Tune(hz uint32) error { return c.tune(hz, false) }

// TuneSweep: 2.2.0 (E5) – jedyny wyjątek od blokady strojenia przy TX: aktywny sweep SWR (FM 5 W, jedno trzymane TX).
func (c *Cat) TuneSweep(hz uint32) error { return c.tune(hz, swrRunning()) }

func (c *Cat) tune(hz uint32, inTX bool) error {
	if _, err := FormatFA(hz); err != nil {
		return err
	}
	c.mu.Lock()
	if c.keyOn && !inTX {
		c.mu.Unlock()
		return errTXBusy
	}
	ok := c.port != nil
	if ok {
		c.pending = hz
		c.pendSrc = diagCaller()
		c.st.FA = hz // od razu pokaż w oknie
		c.userGen++
	}
	c.mu.Unlock()
	if !ok {
		return errNoRig
	}
	c.kick()
	ensureDigitalPL0()
	return nil
}

// sweepTune: 3.0.3 – strojenie punktu sweepu S-metrem: bez zmiany częstotliwości pokazywanej w oknie, odmowa gdy
// po rozpoczęciu porcji użytkownik/program przestroił radio (gen) albo trwa nadawanie. Zwraca chwilę zlecenia.
func (c *Cat) sweepTune(hz uint32, gen uint64) (time.Time, bool) {
	if _, err := FormatFA(hz); err != nil {
		return time.Time{}, false
	}
	now := time.Now()
	c.mu.Lock()
	ok := c.port != nil && !c.keyOn && c.userGen == gen
	if ok {
		c.pending, c.pendSrc = hz, "sweep"
	}
	c.mu.Unlock()
	if ok {
		c.kick()
	}
	return now, ok
}

// waitTuned: czeka, aż poller wyśle strojenie zlecone po chwili t.
func (c *Cat) waitTuned(t time.Time, timeout time.Duration) bool {
	end := time.Now().Add(timeout)
	for time.Now().Before(end) {
		c.mu.Lock()
		ok := c.pending == 0 && c.tuneAt.After(t)
		c.mu.Unlock()
		if ok {
			return true
		}
		time.Sleep(5 * time.Millisecond)
	}
	return false
}

// sweepSM: odczyt S-metru MAIN świeższy niż t (dodatkowy SM0; w kolejce za poleceniami użytkownika).
func (c *Cat) sweepSM(t time.Time, timeout time.Duration) (int, bool) {
	c.enqueue("SM0;")
	end := time.Now().Add(timeout)
	for time.Now().Before(end) {
		c.mu.Lock()
		at, v := c.smAt, c.st.SM
		c.mu.Unlock()
		if at.After(t) && v >= 0 {
			return v, true
		}
		time.Sleep(5 * time.Millisecond)
	}
	return 0, false
}

// userTune: częstotliwość VFO A w oknie i licznik strojeń programu. Sweep nie zmienia st.FA, a odczyt FA z radia
// przychodzi dopiero ≥ 300 ms po ostatnim strojeniu (po powrocie na częstotliwość użytkownika) – różnica = gałka radia.
func (c *Cat) userTune() (uint32, uint64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.st.FA, c.userGen
}

func (c *Cat) SetMode(code string) error {
	if !validMode(code) {
		return errors.New("zły kod trybu")
	}
	err := c.enqueue("MD0" + code + ";")
	if err == nil {
		c.mu.Lock()
		c.st.MD = code
		c.mdAt = time.Now()
		c.mu.Unlock()
	}
	return err
}
func (c *Cat) SetWidth(i int) error {
	if i < 0 || i > 49 {
		return fmt.Errorf("indeks szerokości poza tabelą: %d", i)
	}
	cmd := fmt.Sprintf("SH00%02d;", i)
	err := c.enqueue(cmd)
	if err == nil {
		c.mu.Lock()
		c.st.Width = i
		if c.setAt != nil {
			c.setAt["SH0"] = time.Now()
		}
		c.mu.Unlock()
	}
	return err
}
func (c *Cat) SetPower(w int) error {
	err := c.enqueue(fmt.Sprintf("PC%03d;", w))
	ensureDigitalPL0()
	return err
}
func (c *Cat) Band(code string) error { return c.enqueue("BS" + code + ";") }
func (c *Cat) MemRecall(ch int) error {
	return c.enqueue(fmt.Sprintf("MC%03d;", ch))
}
func (c *Cat) SetClar(on bool, hz int) error {
	if hz < -9999 || hz > 9999 {
		return errors.New("RIT ±9999 Hz")
	}
	sign := "+"
	if hz < 0 {
		sign, hz = "-", -hz
	}
	if err := c.enqueue(fmt.Sprintf("CF001%s%04d;", sign, hz)); err != nil {
		return err
	}
	b := "0"
	if on {
		b = "1"
	}
	return c.enqueue("CF000" + b + "0000;")
}

// Key: TX1;/TX0; – wyłącznie z kontrolera PTT. TX0 ma pierwszeństwo przed wszystkim.
func (c *Cat) Key(on bool) error {
	c.mu.Lock()
	p := c.port
	c.mu.Unlock()
	if p == nil {
		if on {
			return errNoRig
		}
		return nil
	}
	cmd := "TX0;"
	if on {
		cmd = "TX1;"
	}
	if !catKeyRe.MatchString(cmd) {
		return errors.New("zła ramka PTT")
	}
	c.mu.Lock()
	b := c.encKey(on)
	c.mu.Unlock()
	diagTX(cmd, b, "Key←"+diagCaller())
	_, err := p.Write(b)
	c.mu.Lock()
	c.keyOn = on
	if !on {
		c.keyOffAt = time.Now()
	}
	c.mu.Unlock()
	log.Printf("CAT PTT: %s", cmd)
	return err
}

// pollRX: FT-710 – dokładnie jak s710dr 2.1.1 (test identyczności); FTDX101D/IC-7300 – pollRXMulti (RM1, VS, SM1).
var pollRX = []string{"FA;", "SM0;", "MD0;", "SM0;", "FA;", "TX;", "SM0;", "IF;", "FA;", "SM0;", "SH0;", "PC;", "FA;", "SM0;", "RI0;", "FB;"}
var pollRXMulti = []string{"FA;", "SM0;", "MD0;", "RM1;", "FA;", "TX;", "SM0;", "IF;", "FA;", "RM1;", "SH0;", "PC;", "FA;", "SM0;", "RI0;", "FB;", "VS;", "SM1;"}

// 3.0.1: WIDTH (SH0) i IF SHIFT (IS0) z gałek radia co ~1 s na każdym sterowniku, który ma tę funkcję (Caps.Has
// "width"/"shift") i obsługuje odczyt: odczyt jest w liście odpytywania i nigdy nie jest podmieniany na pollMid/pollSlow
// (wcześniej SH0 na pozycji 10 zawsze wypadało na podmianę – pollIdx%6 = 5 – a IS0 było tylko w pollSlow, ~co 9 s).
// Funkcja wyłączona w sterowniku (np. SHIFT na IC-7300, WIDTH/SHIFT na FTDX3000 i Hamlib) – odpytywanie bez zmian.
type pollPlan struct {
	list []string
	keep map[string]bool
}

var pollPlans sync.Map // ID sterownika → pollPlan

var pollKnobs = [][2]string{{"SH0;", "width"}, {"IS0;", "shift"}}

func pollPlanFor(d Driver) pollPlan {
	if d == nil {
		d = &ft710Drv{} // domyślny sterownik
	}
	id := d.ID()
	if p, ok := pollPlans.Load(id); ok {
		return p.(pollPlan)
	}
	p := pollPlan{list: pollRXMulti, keep: map[string]bool{}}
	if id == "ft710" {
		p.list = pollRX
	}
	has := capsOf(id).Has
	for _, k := range pollKnobs {
		if !has[k[1]] || !d.Supports(k[0]) {
			continue
		}
		p.keep[k[0]] = true
		if !slices.Contains(p.list, k[0]) {
			p.list = append(append([]string{}, p.list...), k[0])
		}
	}
	// Hamlib: pozycja VS (sprawdzanie mierników TX, hamlibmore.go) zawsze wypadała na podmianę i PO/ALC/COMP nie ruszały
	// (Leszek 31.12, FT-991A). Po sprawdzeniu wszystkich znów oddaje miejsce odczytom przycisków.
	if id == "hamlib" && d.Supports("VS;") {
		p.keep["VS;"] = true
	}
	if id != "hamlib" { // Hamlib: możliwości zależą od podłączonego radia (hamlibcaps.go)
		pollPlans.Store(id, p)
	}
	return p
}

func pollRXFor(d Driver) []string { return pollPlanFor(d).list }

// pollKeep: odczyt gałki WIDTH/IF SHIFT – nie podmieniamy go na pollMid/pollSlow.
func pollKeep(d Driver, cmd string) bool { return pollPlanFor(d).keep[cmd] }

// pollMid: 2.2.0 – PROC LEVEL, PROC ON/OFF i MIC GAIN (SH0 i PC są już w pollRX ~1/s).
// 3.1.1 (zgłoszenie Tomka): pokrętła AF (AG0/AG1), RF GAIN (RG0) i SQL (SQ0) też tu – w pollSlow były czytane
// co ~10 s i suwak „nie szedł” za pokrętłem; teraz co ~2 s (pozycja co 6. cykl × 55 ms × 7 odczytów).
var pollMid = []string{"PL;", "PR0;", "MG;", "AG0;", "RG0;", "SQ0;", "AG1;"}

// cwMode: MD CW-U/CW-L – MIC GAIN w CW radio potrafi odrzucić („?;”), więc go wtedy nie czytamy.
func cwMode(md string) bool { return md == "3" || md == "7" }

// RM6 (SWR) co 3. odczyt (~165 ms) – ochrona SWR (1.0.3)
var pollTX = []string{"TX;", "RM6;", "RM5;", "RM4;", "RM6;", "RM3;", "RM5;", "RM6;", "RI0;", "RM4;", "RM6;", "RM8;", "RM7;", "RM6;"}

func (c *Cat) poller(stop chan struct{}) {
	poll := time.NewTicker(55 * time.Millisecond)
	defer poll.Stop()
	lastTune := time.Time{}
	for {
		select {
		case <-stop:
			return
		case <-c.wake:
		case <-poll.C:
		}
		c.mu.Lock()
		hz := c.pending
		c.pending = 0
		hzSrc := c.pendSrc
		var q, qSrc string
		if hz == 0 && len(c.queue) > 0 {
			q = c.queue[0]
			c.queue = c.queue[1:]
			if len(c.queueSrc) > 0 {
				qSrc = c.queueSrc[0]
				c.queueSrc = c.queueSrc[1:]
			}
		}
		keyOn := c.keyOn || c.st.RadioTX
		offRecent := !c.keyOffAt.IsZero() && time.Since(c.keyOffAt) < 2*time.Second
		if hz == 0 && q == "" && !keyOn && !offRecent && len(c.bg) > 0 {
			q, qSrc = c.bg[0], "kopia ustawień"
			c.bg = c.bg[1:]
		}
		c.mu.Unlock()
		switch {
		case hz != 0:
			if d := 40*time.Millisecond - time.Since(lastTune); d > 0 {
				time.Sleep(d)
			}
			cmd, _ := FormatFA(hz)
			if err := c.writeL(cmd, "tune←"+hzSrc); err != nil {
				c.setErr(err)
			}
			c.mu.Lock()
			c.tuneAt = time.Now()
			c.mu.Unlock()
			lastTune = time.Now()
		case q != "":
			if err := c.writeL(q, "kolejka←"+qSrc); err != nil {
				c.setErr(err)
			}
		default:
			if b, ok := c.drv.(interface{ Busy() bool }); ok && b.Busy() { // Hamlib: czekamy na odpowiedzi (hamlibslow.go)
				continue
			}
			list := pollRXFor(c.drv)
			if keyOn || offRecent {
				list = pollTX
			}
			c.mu.Lock()
			cmd := list[c.pollIdx%len(list)]
			c.pollIdx = (c.pollIdx + 1) % len(list)
			keep := pollKeep(c.drv, cmd)
			if !keyOn && !offRecent && !keep && c.pollIdx%6 == 2 { // 2.2.0 (t607): PROC/MIC co ~1 s (wcześniej ~10 s) – kosztem SM/FA
				for i := 0; i < len(pollMid); i++ {
					cmd = pollMid[c.midIdx%len(pollMid)]
					c.midIdx++
					if (c.drv == nil || c.drv.Supports(cmd)) && !(cmd == "MG;" && cwMode(c.st.MD)) {
						break
					}
				}
			}
			if !keyOn && !offRecent && !keep && c.pollIdx%6 == 5 {
				for i := 0; i < len(pollSlow); i++ { // pomiń odczyty funkcji, których radio nie ma
					cmd = pollSlow[c.slowIdx%len(pollSlow)]
					c.slowIdx++
					if (c.drv == nil || c.drv.Supports(cmd)) && !(cmd == "MG;" && cwMode(c.st.MD)) {
						break
					}
				}
			}
			// 2.0.0 (PLAN-V2 krok 6): radio inne niż FT-710 – przez ~1 s po zmianie FA co drugi odczyt to FA
			// (widmo SDR nie „skacze” przy kręceniu gałką). FT-710 bez zmian (test identyczności).
			if c.drv != nil && c.drv.ID() != "ft710" && !keyOn && !offRecent && time.Since(c.faMoved) < time.Second {
				c.fastTog = !c.fastTog
				if c.fastTog {
					cmd = "FA;"
				}
			}
			c.mu.Unlock()
			if !c.supports(cmd) {
				continue
			}
			if cmd == "FA;" && time.Since(lastTune) < 300*time.Millisecond {
				continue
			}
			if err := c.writeL(cmd, "odpytywanie"); err != nil {
				c.setErr(err)
			}
		}
	}
}

func (c *Cat) setErr(err error) {
	c.mu.Lock()
	c.st.Err = err.Error()
	c.mu.Unlock()
}

func (c *Cat) reader(p serial.Port, stop chan struct{}) {
	catRun.Store(true)
	defer catRun.Store(false)
	buf := make([]byte, 512)
	c.mu.Lock()
	d := c.drv
	c.mu.Unlock()
	if d == nil {
		d = curDriver()
	}
	for {
		beat(&beatCAT) // watchdog zawieszenia
		if isStopped(stop) {
			return
		}
		n, err := p.Read(buf) // timeout 100 ms => n == 0
		if err != nil {
			if isStopped(stop) {
				return
			}
			c.setErr(err)
			time.Sleep(300 * time.Millisecond)
			continue
		}
		diagRaw(buf[:n])
		d.Decode(buf[:n], c.handle) // sterownik: bajty radia → kanoniczne odpowiedzi
	}
}

func atoiDef(s string, d int) int {
	if v, err := strconv.Atoi(s); err == nil {
		return v
	}
	return d
}

// handle: odpowiedzi radia (format wg podręcznika CAT).
func (c *Cat) handle(s string) {
	s = strings.TrimSpace(s)
	diagRX(s)
	c.mu.Lock()
	defer c.mu.Unlock()
	c.lastRx = time.Now()
	c.st.Err = ""
	switch {
	case strings.HasPrefix(s, "FA") && len(s) == 11:
		c.faAt = time.Now()
		if v, err := strconv.ParseUint(s[2:], 10, 32); err == nil && c.pending == 0 && time.Since(c.tuneAt) > 250*time.Millisecond {
			if c.st.FA != 0 && c.st.FA != uint32(v) {
				c.faMoved = time.Now()
			}
			c.st.FA = uint32(v)
		}
	case strings.HasPrefix(s, "FB") && len(s) == 11:
		if v, err := strconv.ParseUint(s[2:], 10, 32); err == nil {
			c.st.FB = uint32(v)
		}
	case strings.HasPrefix(s, "MD0") && len(s) == 4:
		c.st.MD = s[3:]
		c.mdAt = time.Now()
	case strings.HasPrefix(s, "VS") && len(s) == 3 && (s[2] == '0' || s[2] == '1'):
		c.st.VS = int(s[2] - '0')
	case strings.HasPrefix(s, "SM") && len(s) >= 6 && (s[2] == '0' || s[2] == '1'):
		// FTDX101 CAT s. 21: SM P1 P2P2P2 (000–255). Dopuszczamy też 4 cyfry, gdy firmware doda wiodące zero.
		if v, err := strconv.Atoi(s[3:]); err == nil && v >= 0 && v <= 255 {
			if s[2] == '0' {
				c.st.SM = v // MAIN
				c.smAt = time.Now()
			} else {
				c.st.SMSub = v // SUB – nie trafia do wskaźnika S (1.0.6)
			}
		}
	case strings.HasPrefix(s, "RM") && len(s) >= 6:
		v := atoiDef(s[3:6], -1)
		switch s[2] {
		case '3':
			c.st.COMP = v
		case '4':
			c.st.ALC = v
			c.st.ALCN++
		case '5':
			c.st.PO = v
		case '6':
			c.st.SWR = v
			c.swrN++ // 2.2.0 (E5): sweep SWR czeka na odczyt świeższy niż przestrojenie
			select { // ochrona SWR (swrguard.go) – poza blokadą Cat
			case swrFeed <- v:
			default:
			}
		case '7':
			c.st.IDD = v
		case '8':
			c.st.VDD = v
		case '1':
			c.st.SM = v // S MAIN (FTDX101 CAT s. 19)
			c.smAt = time.Now()
		case '2':
			c.st.SMSub = v // S SUB (FTDX101 CAT s. 19)
		}
	case strings.HasPrefix(s, "IF") && len(s) >= 27: // IF P1(3) P2(9) P3(5) P4 P5 P6 P7 P8 P9(2) P10 – str. 14
		if v, err := strconv.Atoi(s[14:19]); err == nil {
			c.st.Clar = v
		}
		c.st.ClarRX = s[19] == '1'
		c.st.ClarTX = s[20] == '1'
		if validMode(s[21:22]) {
			md := s[21:22]
			if c.st.MD == "" || c.st.MD == md {
				c.st.MD = md
			} else if c.st.MD != md {
				// MD0 jest źródłem trybu; IF bywa rozbieżny i migałby przyciskami USB/LSB
				log.Printf("CAT: IF tryb %s ≠ MD0 %s – zostawiam MD0", md, c.st.MD)
			}
		}
	case strings.HasPrefix(s, "SH0") && len(s) >= 6:
		ans := s[:6]
		cur := fmt.Sprintf("SH00%02d", c.st.Width)
		if !staleAnswer(c.setAt, "SH0", ans, cur, time.Now()) {
			c.st.Width = atoiDef(s[4:6], -1)
		}
	case strings.HasPrefix(s, "IS") && len(s) >= 9 && (s[4] == '+' || s[4] == '-'):
		v := atoiDef(s[5:9], 0)
		if v >= 0 && v <= 1200 {
			if s[4] == '-' {
				v = -v
			}
			cur := fmt.Sprintf("IS00%+05d", c.st.IFShift)
			if !staleAnswer(c.setAt, "IS0", s[:9], cur, time.Now()) {
				c.st.IFShift = v
			}
		}
	case strings.HasPrefix(s, "PC") && len(s) == 5:
		c.st.Power = atoiDef(s[2:5], -1)
		c.pcAt = time.Now()
	case strings.HasPrefix(s, "RI0") && len(s) == 10: // P2 Hi-SWR, P3 rec/play, P4 0 RX 1 TX 2 INHIBIT – str. 19
		c.st.HiSWR = s[3] == '1'
		c.st.Inhibit = s[5] == '2'
		c.st.RadioTX = s[5] == '1'
		c.st.Tuning = s[7] == '1'
	case strings.HasPrefix(s, "TX") && len(s) == 3:
		c.st.TX = atoiDef(s[2:], 0)
		if c.drv != nil && c.drv.ID() == "hamlib" { // Hamlib nie ma RI0: nadawanie z mikrofonu radia widać tylko tu, a bez tego nikt nie pytał o SWR, PO i ALC
			c.st.RadioTX = c.st.TX == 2
		}
		if c.st.TX == 0 {
			c.st.PO, c.st.ALC, c.st.COMP = 0, 0, 0
		}
		// Bezpieczeństwo: radio wciąż w CAT TX, choć PTT programu puszczony -> ponów TX0.
		if c.st.TX == 1 && !c.keyOn && c.port != nil {
			c.port.Write(c.encKey(false))
			log.Printf("CAT PTT: radio zgłasza TX1 po puszczeniu – ponawiam TX0;")
		}
	case strings.HasPrefix(s, "ID") && len(s) == 6:
		c.st.ID = s[2:]
		c.st.IDNote = idMismatchNote(c.drv, s[2:])
	case ansKey(s) != "":
		if c.ans != nil {
			k := ansKey(s)
			// 1.1.0: odpowiedź na odczyt wysłany PRZED ustawieniem (kolejka/odpytywanie) przychodzi z
			// poprzednią wartością – w oknie staleSetWin po ustawieniu nie nadpisuje nowej wartości
			if k == "PL" {
				noteUserPL(s)
			}
			if k == "PL" && holdDigitalPL0() && s != digitalPL {
				// radio albo stary odczyt wrócił do poprzedniego PROC – nie pokazuj i wymuś 0
				go ensureDigitalPL0()
			} else if !staleAnswer(c.setAt, k, s, c.ans[k], time.Now()) {
				c.ans[k] = s
			}
			c.ansAt[k] = time.Now()
		}
	case s == "?CIV-LINK":
		c.st.Err = "IC-7300: CI-V USB Port = Link to [REMOTE] – widmo przez USB wymaga „Unlink from [REMOTE]” i 115200 bd (MENU > SET > Connectors > CI-V)"
	case s == "?":
		c.rejects.Add(1)
		c.st.Err = "radio odrzuciło komendę (?)"
	}
}

func isStopped(stop <-chan struct{}) bool {
	select {
	case <-stop:
		return true
	default:
		return false
	}
}
