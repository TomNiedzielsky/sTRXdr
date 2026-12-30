// SPDX-License-Identifier: GPL-3.0-only
package main

// 2.2.1 (PLAN-T607 E8): profil „Inne radio (Hamlib)” – atrapa rigctld (protokół rozszerzony „+”, jak Hamlib 4.x),
// pełna komunikacja przez Cat, PTT + watchdog/limit TX, łagodne RPRT -11 i przełączanie FT-710 ↔ Hamlib ↔ FT-710
// bez wycieków (proces rigctld ubity, gniazdo zamknięte, FT-710 działa jak przedtem).
import (
	"bufio"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

// ---------- atrapa rigctld ----------

type mockRig struct {
	mu       sync.Mutex
	freq     int64
	mode     string
	ptt      int
	power    float64
	strength int
	noSWR    bool
	refuse   bool // odmawia split i tonu; bez split „I” przestraja odbiór, jak prawdziwy Hamlib
	cmds     []string
	open     atomic.Int32 // otwarte połączenia TCP
}

func newMockRig(freq int64) *mockRig {
	return &mockRig{freq: freq, mode: "USB", power: 1, strength: 0, noSWR: true}
}

func (m *mockRig) serve(ln net.Listener) {
	for {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		go m.conn(c)
	}
}

func (m *mockRig) conn(c net.Conn) {
	m.open.Add(1)
	defer m.open.Add(-1)
	defer c.Close()
	sc := bufio.NewScanner(c)
	for sc.Scan() {
		line := strings.TrimPrefix(strings.TrimSpace(sc.Text()), "+")
		f := strings.Fields(line)
		if len(f) == 0 {
			continue
		}
		m.mu.Lock()
		m.cmds = append(m.cmds, line)
		arg := func(i int) string {
			if i < len(f) {
				return f[i]
			}
			return ""
		}
		out := ""
		switch f[0] {
		case "f":
			out = fmt.Sprintf("get_freq:\nFrequency: %d\nRPRT 0\n", m.freq)
		case "F":
			m.freq, _ = strconv.ParseInt(arg(1), 10, 64)
			out = "set_freq: " + arg(1) + "\nRPRT 0\n"
		case "m":
			out = fmt.Sprintf("get_mode:\nMode: %s\nPassband: 2400\nRPRT 0\n", m.mode)
		case "M":
			m.mode = arg(1)
			out = "set_mode: " + arg(1) + " " + arg(2) + "\nRPRT 0\n"
		case "t":
			out = fmt.Sprintf("get_ptt:\nPTT: %d\nRPRT 0\n", m.ptt)
		case "T":
			m.ptt, _ = strconv.Atoi(arg(1))
			out = "set_ptt: " + arg(1) + "\nRPRT 0\n"
		case "l":
			switch arg(1) {
			case "STRENGTH":
				out = fmt.Sprintf("get_level: STRENGTH\n%d\nRPRT 0\n", m.strength)
			case "SWR":
				if m.noSWR {
					out = "get_level: SWR\nRPRT -11\n"
				} else {
					out = "get_level: SWR\n1.5\nRPRT 0\n"
				}
			case "RFPOWER":
				out = fmt.Sprintf("get_level: RFPOWER\n%g\nRPRT 0\n", m.power)
			default:
				out = "get_level: " + arg(1) + "\nRPRT -1\n"
			}
		case "L":
			if arg(1) == "RFPOWER" {
				m.power, _ = strconv.ParseFloat(arg(2), 64)
			}
			out = "set_level: " + arg(1) + " " + arg(2) + "\nRPRT 0\n"
		case "S", "I", "X", "C", "U":
			name := map[string]string{"S": "set_split_vfo", "I": "set_split_freq", "X": "set_split_mode", "C": "set_ctcss_tone", "U": "set_func"}[f[0]]
			code := 0
			if m.refuse && f[0] != "I" {
				code = -11
			}
			if f[0] == "I" {
				m.freq, _ = strconv.ParseInt(arg(1), 10, 64)
			}
			out = fmt.Sprintf("%s: %s\nRPRT %d\n", name, strings.Join(f[1:], " "), code)
		default:
			out = "RPRT -4\n"
		}
		m.mu.Unlock()
		c.Write([]byte(out))
	}
}

func (m *mockRig) get() (int64, string, int, float64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.freq, m.mode, m.ptt, m.power
}

func (m *mockRig) count(prefix string) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	n := 0
	for _, c := range m.cmds {
		if strings.HasPrefix(c, prefix) {
			n++
		}
	}
	return n
}

// hamlibHelperMain: proces potomny testów udający rigctld (-t port; atrapa 7,1 MHz); działa do zabicia.
func hamlibHelperMain() bool {
	if os.Getenv("STRXDR_FAKE_RIGCTLD") != "1" {
		return false
	}
	port := ""
	for i, a := range os.Args {
		if a == "-t" && i+1 < len(os.Args) {
			port = os.Args[i+1]
		}
	}
	ln, err := net.Listen("tcp", "127.0.0.1:"+port)
	if err != nil {
		fmt.Fprintln(os.Stderr, "bind:", err)
		os.Exit(2)
	}
	newMockRig(7100000).serve(ln)
	return true
}

func hlWait(t *testing.T, what string, d time.Duration, ok func() bool) {
	t.Helper()
	end := time.Now().Add(d)
	for !ok() {
		if time.Now().After(end) {
			t.Fatalf("nie doczekano się: %s (stan %+v)", what, cat.State())
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// useRadio: test zmienia radio w ustawieniach i przywraca je na końcu.
func useRadio(t *testing.T, model string, h HamlibConf) {
	old := getConfig().Radio
	setConfig(func(c *Config) { c.Radio.Model, c.Radio.Hamlib = model, h })
	resetDriver()
	// ślad po PTT z poprzedniego testu: przez 2 s po nadawaniu program pyta o wskaźniki TX zamiast o emisję
	cat.mu.Lock()
	cat.keyOffAt = time.Time{}
	cat.mu.Unlock()
	t.Cleanup(func() {
		cat.Disconnect()
		setConfig(func(c *Config) { c.Radio = old })
		resetDriver()
		hamlibNow.Store(nil) // opis radia z tego testu
	})
}

func mockListen(t *testing.T, m *mockRig) int {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	go m.serve(ln)
	return ln.Addr().(*net.TCPAddr).Port
}

// ---------- tłumaczenie komend i odpowiedzi ----------

func TestHamlibEncode(t *testing.T) {
	d := &hamlibDrv{}
	d.Reset()
	for in, want := range map[string]string{"FA;": "+f\n", "FA014074000;": "+F 14074000\n", "MD0;": "+m\n", "MD0C;": "+M PKTUSB 0\n",
		"MD02;": "+M USB 0\n", "MD03;": "+M CW 0\n", "TX;": "+t\n", "TX1;": "+T 1\n", "TX0;": "+T 0\n", "SM0;": "+l STRENGTH\n",
		"RM6;": "+l SWR\n", "PC;": "+l RFPOWER\n", "PC050;": "+L RFPOWER 0.500\n", "PC100;": "+L RFPOWER 1.000\n"} {
		b, err := d.Encode(in)
		if err != nil || string(b) != want {
			t.Errorf("%s → %q, %v (chcę %q)", in, b, err, want)
		}
	}
	for _, in := range []string{"SH0010;", "ID;", "IF;", "RI0;", "MD0E;", "PC150;", "EX010414;", "KY0 CQ;", "AC001;", "SS0570000;"} {
		if d.Supports(in) {
			t.Errorf("%s nie powinno być obsługiwane", in)
		}
		if _, err := d.Encode(in); err != errUnsupported {
			t.Errorf("%s: %v", in, err)
		}
	}
}

// Prawdziwa odpowiedź rigctld 4.6.2 (model 1 Dummy, tryb „+”) – zapis z sesji testowej.
const rigctldDump = "get_freq:\nFrequency: 145000000\nRPRT 0\nset_freq: 14074000\nRPRT 0\nget_freq:\nFrequency: 14074000\nRPRT 0\n" +
	"get_mode:\nMode: FM\nPassband: 15000\nRPRT 0\nset_mode: PKTUSB 0\nRPRT 0\nget_mode:\nMode: PKTUSB\nPassband: 15000\nRPRT 0\n" +
	"get_ptt:\nRPRT -11\nset_ptt: 1\nRPRT 0\nget_ptt:\nPTT: 1\nRPRT 0\nset_ptt: 0\nRPRT 0\nget_level: STRENGTH\n-1\nRPRT 0\n" +
	"get_level: SWR\n0\nRPRT 0\nget_level: RFPOWER\n0\nRPRT 0\nset_level: RFPOWER 0.5\nRPRT 0\nget_level: RFPOWER\n0.5\nRPRT 0\n" +
	"get_level: FOOBAR\nRPRT -1\n"

func TestHamlibDecode(t *testing.T) {
	d := &hamlibDrv{}
	d.Reset()
	var got []string
	in := []byte(rigctldDump)
	for i := 0; i < len(in); i += 7 { // odpowiedzi pocięte na kawałki jak z gniazda
		j := i + 7
		if j > len(in) {
			j = len(in)
		}
		d.Decode(in[i:j], func(s string) { got = append(got, s) })
	}
	want := "FA145000000 FA014074000 MD04 MD0C TX2 SM0128 RM6000 PC000 PC050"
	if g := strings.Join(got, " "); g != want {
		t.Fatalf("odpowiedzi:\n %s\nchcę:\n %s", g, want)
	}
	if !d.Supports("SM0;") {
		t.Fatal("STRENGTH wyłączony bez błędu")
	}
	// PTT z programu = TX1, z radia (mikrofon) = TX2 – program nie gasi cudzego nadawania
	if hamlibAnswer("get_ptt:", []string{"1"}, true) != "TX1" || hamlibAnswer("get_ptt:", []string{"1"}, false) != "TX2" || hamlibAnswer("get_ptt:", []string{"0"}, true) != "TX0" {
		t.Fatal("PTT")
	}
	// S-metr: S0 = -54 dB → 0, S9 = 0 → 130, S9+60 → 255; SWR: 1,0 → 0, 2,0 → 80, 3,0 → 128
	for db, sm := range map[float64]int{-54: 0, -60: 0, 0: 130, 60: 255, 30: 193} {
		if g := hamlibSmeter(db); g != sm {
			t.Errorf("STRENGTH %v → %d (chcę %d)", db, g, sm)
		}
	}
	for s, raw := range map[float64]int{1.0: 0, 1.5: 48, 2.0: 80, 3.0: 128, 0: 0} {
		if g := hamlibSWRRaw(s); g != raw {
			t.Errorf("SWR %v → %d (chcę %d)", s, g, raw)
		}
	}
	if g := swrFromRaw(hamlibSWRRaw(2.5)); g < 2.45 || g > 2.55 {
		t.Errorf("SWR w obie strony: %v", g)
	}
}

func TestHamlibUnsupportedLevelQuiet(t *testing.T) {
	d := &hamlibDrv{}
	for i := 0; i < 3; i++ {
		d.Decode([]byte("get_level: SWR\nRPRT -11\n"), func(s string) { t.Fatalf("emit %q przy błędzie", s) })
	}
	if d.Supports("RM6;") {
		t.Fatal("SWR po RPRT -11 nadal odpytywany")
	}
	d.Reset()
	if !d.Supports("RM6;") {
		t.Fatal("po nowym połączeniu SWR znów do sprawdzenia")
	}
	// błąd chwilowy (-5 timeout) nie wyłącza poziomu
	d.Decode([]byte("get_level: STRENGTH\nRPRT -5\n"), func(string) {})
	if !d.Supports("SM0;") {
		t.Fatal("RPRT -5 wyłączył S-metr")
	}
}

func TestParseRigList(t *testing.T) {
	out := " Rig #  Mfg                    Model                   Version         Status      Macro\n" +
		"     1  Hamlib                 Dummy                   20240709.0      Stable      RIG_MODEL_DUMMY\n" +
		"     4  FLRig                                          20250107.0      Stable      RIG_MODEL_FLRIG\n" +
		"  1035  Yaesu                  FT-991                  20241118.18     Stable      RIG_MODEL_FT991\n" +
		"  3073  Icom                   IC-7300                 20241118.20     Stable      RIG_MODEL_IC7300\n"
	m := parseRigList(out)
	if len(m) != 4 || m[0] != (hamlibModel{1, "Hamlib", "Dummy"}) || m[1] != (hamlibModel{4, "FLRig", ""}) || m[2] != (hamlibModel{1035, "Yaesu", "FT-991"}) || m[3].Model != "IC-7300" {
		t.Fatalf("%+v", m)
	}
}

func TestHamlibArgs(t *testing.T) {
	a := strings.Join(hamlibArgs(HamlibConf{Model: 1035, Port: "COM7", Baud: 38400}, 45000), " ")
	if a != "-m 1035 -r COM7 -s 38400 -T 127.0.0.1 -t 45000" {
		t.Fatal(a)
	}
	if a := strings.Join(hamlibArgs(HamlibConf{Model: 1}, 1), " "); a != "-m 1 -T 127.0.0.1 -t 1" {
		t.Fatal(a)
	}
}

// ---------- pełna komunikacja przez Cat (zewnętrzny rigctld) ----------

func TestHamlibCatFlow(t *testing.T) {
	m := newMockRig(3700000)
	port := mockListen(t, m)
	useRadio(t, "hamlib", HamlibConf{Mode: "external", Host: "127.0.0.1", TCPPort: port})
	if _, err := catConnectSaved("test"); err != nil {
		t.Fatal(err)
	}
	hlWait(t, "odczyt FA/MD/SM", 3*time.Second, func() bool {
		st := cat.State()
		return st.Connected && st.FA == 3700000 && st.MD == "2" && st.SM == 130
	})
	if c := cat.curDrv().Caps(); c.ID != "hamlib" || c.Scope != "" {
		t.Fatalf("caps %+v", c)
	}
	// strojenie, emisja, moc
	if err := cat.Tune(14074000); err != nil {
		t.Fatal(err)
	}
	cat.SetMode("C")
	cat.SetPower(50)
	hlWait(t, "strojenie/emisja/moc w radiu", 3*time.Second, func() bool {
		f, md, _, pw := m.get()
		return f == 14074000 && md == "PKTUSB" && pw == 0.5
	})
	hlWait(t, "stan po zmianach", 3*time.Second, func() bool {
		st := cat.State()
		return st.FA == 14074000 && st.MD == "C" && st.Power == 50
	})
	// PTT: tylko Key(); TX, nieobsługiwany SWR odpytany raz i pominięty
	if err := cat.Key(true); err != nil {
		t.Fatal(err)
	}
	hlWait(t, "PTT w radiu i TX1 w stanie", 2*time.Second, func() bool { _, _, p, _ := m.get(); return p == 1 && cat.State().TX == 1 })
	time.Sleep(time.Second)
	if err := cat.Key(false); err != nil {
		t.Fatal(err)
	}
	hlWait(t, "PTT wyłączone", 2*time.Second, func() bool { _, _, p, _ := m.get(); return p == 0 && cat.State().TX == 0 })
	if n := m.count("l SWR"); n != 1 {
		t.Fatalf("l SWR wysłane %d razy (po RPRT -11 ma być pominięte)", n)
	}
	// rozłączenie w trakcie nadawania: najpierw T 0
	cat.Key(true)
	hlWait(t, "PTT", 2*time.Second, func() bool { _, _, p, _ := m.get(); return p == 1 })
	cat.Disconnect()
	hlWait(t, "T 0 przy rozłączeniu i zamknięte gniazdo", 2*time.Second, func() bool { _, _, p, _ := m.get(); return p == 0 && m.open.Load() == 0 })
}

// PTT przez kontroler (ptt.go): nadawanie wyłączone, watchdog trzymania i limit czasu – także dla Hamlib.
func TestHamlibPTTWatchdog(t *testing.T) {
	m := newMockRig(7074000)
	port := mockListen(t, m)
	useRadio(t, "hamlib", HamlibConf{Mode: "external", Host: "127.0.0.1", TCPPort: port})
	if err := cat.ConnectHamlib(getConfig().Radio.Hamlib); err != nil {
		t.Fatal(err)
	}
	enabled, maxSec := false, 1
	p := NewPTT()
	p.Configure(func(h *PTTHooks) {
		h.Key = cat.Key
		h.BeatTimeout = 200 * time.Millisecond
		h.Settings = func() (bool, int, bool) { return enabled, maxSec, false }
	})
	if err := p.Press("t", "local"); err != errTXDisabled {
		t.Fatalf("TX wyłączone: %v", err)
	}
	time.Sleep(200 * time.Millisecond)
	if m.count("T 1") != 0 {
		t.Fatal("T 1 mimo wyłączonego nadawania")
	}
	enabled = true
	if err := p.Press("t", "local"); err != nil {
		t.Fatal(err)
	}
	hlWait(t, "T 1", time.Second, func() bool { _, _, x, _ := m.get(); return x == 1 })
	time.Sleep(300 * time.Millisecond) // brak beatu
	p.Tick()
	hlWait(t, "watchdog → T 0", time.Second, func() bool { _, _, x, _ := m.get(); return x == 0 })
	if r := p.State().Reason; !strings.Contains(r, "watchdog") {
		t.Fatalf("powód: %q", r)
	}
	// limit czasu TX mimo trzymania
	if err := p.Press("t", "local"); err != nil {
		t.Fatal(err)
	}
	for end := time.Now().Add(1300 * time.Millisecond); time.Now().Before(end); time.Sleep(50 * time.Millisecond) {
		p.Beat("t")
		p.Tick()
	}
	hlWait(t, "limit TX → T 0", time.Second, func() bool { _, _, x, _ := m.get(); return x == 0 })
	if r := p.State().Reason; !strings.Contains(r, "limit") {
		t.Fatalf("powód: %q", r)
	}
}

// ---------- przełączanie FT-710 ↔ Hamlib ↔ FT-710 ----------

// fakeFT710: atrapa FT-710 (CAT „;”) po TCP, podłączana do Cat przez attach (jak port COM po serial.Open).
type fakeFT710 struct {
	mu   sync.Mutex
	fa   string
	got  []string
	open atomic.Int32
}

func (f *fakeFT710) serve(ln net.Listener) {
	for {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		go func() {
			f.open.Add(1)
			defer f.open.Add(-1)
			defer c.Close()
			r := bufio.NewReader(c)
			for {
				cmd, err := r.ReadString(';')
				if err != nil {
					return
				}
				f.mu.Lock()
				f.got = append(f.got, cmd)
				ans := ""
				switch {
				case cmd == "FA;":
					ans = "FA" + f.fa + ";"
				case cmd == "MD0;":
					ans = "MD02;"
				case cmd == "SM0;":
					ans = "SM0100;"
				case cmd == "ID;":
					ans = "ID0800;"
				case strings.HasPrefix(cmd, "FA") && len(cmd) == 12:
					f.fa = cmd[2:11]
				}
				f.mu.Unlock()
				if ans != "" {
					c.Write([]byte(ans))
				}
			}
		}()
	}
}

func (f *fakeFT710) attach(t *testing.T, addr string) {
	t.Helper()
	c, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	if err := cat.attach(&hamlibPort{conn: c}, "FT710-TEST", 38400, 2, false, false); err != nil {
		t.Fatal(err)
	}
}

func procGone(pid int) bool {
	if runtime.GOOS == "windows" {
		return true
	}
	p, err := os.FindProcess(pid)
	return err != nil || p.Signal(syscall.Signal(0)) != nil
}

func TestHamlibSwitchFT710(t *testing.T) {
	// FT-710
	ft := &fakeFT710{fa: "014074000"}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go ft.serve(ln)
	// atrapa rigctld jako proces potomny (ten sam plik testów), licznik uruchomień
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, hamlibExeName()), []byte("atrapa"), 0o755)
	var spawned []*exec.Cmd
	var smu sync.Mutex
	hamlibCmd = func(name string, args ...string) *exec.Cmd {
		c := exec.Command(os.Args[0], append([]string{"-test.run=^$"}, args...)...)
		c.Env = append(os.Environ(), "STRXDR_FAKE_RIGCTLD=1")
		smu.Lock()
		spawned = append(spawned, c)
		smu.Unlock()
		return c
	}
	defer func() { hamlibCmd = exec.Command }()
	nSpawn := func() int { smu.Lock(); defer smu.Unlock(); return len(spawned) }
	hl := HamlibConf{Mode: "local", Model: 1, Dir: dir, Host: "127.0.0.1", TCPPort: 4532}
	useRadio(t, "ft710", hl)

	ft710Leg := func(step string) {
		ft.attach(t, ln.Addr().String())
		hlWait(t, step+": FT-710 FA", 3*time.Second, func() bool {
			st := cat.State()
			return st.Connected && st.FA == 14074000 && st.MD == "2" && st.SM == 100
		})
		if id := cat.curDrv().ID(); id != "ft710" {
			t.Fatalf("%s: sterownik %s", step, id)
		}
		cat.Tune(7050000)
		hlWait(t, step+": strojenie FT-710", 2*time.Second, func() bool { ft.mu.Lock(); defer ft.mu.Unlock(); return ft.fa == "007050000" })
		cat.Tune(14074000)
		hlWait(t, step+": strojenie FT-710 z powrotem", 2*time.Second, func() bool { ft.mu.Lock(); defer ft.mu.Unlock(); return ft.fa == "014074000" })
	}
	ft710Leg("start")
	if nSpawn() != 0 {
		t.Fatal("rigctld uruchomiony przy profilu FT-710")
	}

	// → Hamlib (zmiana radia w Ustawieniach przy otwartym CAT: rozłączenie FT-710, rigctld, połączenie)
	r := getConfig().Radio
	r.Model = "hamlib"
	applyRadioCfg(nil, r)
	hlWait(t, "Hamlib połączony (atrapa 7,1 MHz)", 8*time.Second, func() bool {
		st := cat.State()
		return st.Connected && st.FA == 7100000 && cat.curDrv().ID() == "hamlib"
	})
	if ft.open.Load() != 0 {
		t.Fatal("połączenie z FT-710 nie zamknięte po przejściu na Hamlib")
	}
	if nSpawn() != 1 {
		t.Fatalf("uruchomień rigctld: %d", nSpawn())
	}
	smu.Lock()
	pid := spawned[0].Process.Pid
	smu.Unlock()

	// → FT-710: rigctld ubity, gniazdo zamknięte; ponowne połączenie FT-710 bez śladów Hamlib
	r = getConfig().Radio
	r.Model = "ft710"
	applyRadioCfg(nil, r)
	hlWait(t, "rigctld zakończony", 5*time.Second, func() bool { return procGone(pid) })
	time.Sleep(600 * time.Millisecond) // applyRadioCfg: próba połączenia z zapisanym portem COM (w teście brak) – nie przeszkadza
	cat.Disconnect()
	ft.mu.Lock()
	ft.got = nil
	ft.mu.Unlock()
	ft710Leg("powrót")
	if nSpawn() != 1 {
		t.Fatalf("rigctld uruchomiony ponownie przy FT-710: %d", nSpawn())
	}
	ft.mu.Lock()
	for _, c := range ft.got {
		if strings.ContainsAny(c, "+\n") {
			t.Errorf("do FT-710 trafiło %q", c)
		}
	}
	ft.mu.Unlock()
	if c := getConfig(); c.Radio.Model != "ft710" || c.Radio.Hamlib != hl {
		t.Fatalf("ustawienia po powrocie: %+v", c.Radio)
	}
}

// Prawdziwy rigctld (Hamlib, model 1 = Dummy), jeśli jest w PATH – lokalny proces uruchamiany przez sTRXdr.
func TestHamlibRealRigctld(t *testing.T) {
	if _, err := exec.LookPath("rigctld"); err != nil {
		t.Skip("brak rigctld w PATH")
	}
	useRadio(t, "hamlib", HamlibConf{Mode: "local", Model: 1})
	if err := cat.ConnectHamlib(getConfig().Radio.Hamlib); err != nil {
		t.Fatal(err)
	}
	cat.mu.Lock()
	hp := cat.port.(*hamlibPort)
	cat.mu.Unlock()
	hlWait(t, "FA z rigctld", 5*time.Second, func() bool { return cat.State().FA > 0 })
	cat.Tune(14074000)
	cat.SetMode("C")
	hlWait(t, "strojenie i emisja przez rigctld", 5*time.Second, func() bool { st := cat.State(); return st.FA == 14074000 && st.MD == "C" })
	cat.Disconnect()
	hlWait(t, "rigctld zakończony", 5*time.Second, func() bool { return procGone(hp.cmd.Process.Pid) })
	m, err := hamlibList()
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, x := range m {
		found = found || (x.N == 1049 && x.Mfg == "Yaesu" && x.Model == "FT-710")
	}
	if len(m) < 100 || !found {
		t.Fatalf("lista modeli: %d, FT-710 1049: %v", len(m), found)
	}
}

// Moduł włączony od razu po połączeniu i drugi zaraz po pierwszym: program ma zapamiętać emisję i moc odczytane
// z radia w tej chwili, a nie poprzednie (radio zostawało w DATA i na mocy modułu).
func TestHamlibModuleSavesFreshState(t *testing.T) {
	t.Cleanup(func() { ft8e.SetProto("ft8") }) // silnik wspólny: następne testy FT8 liczą sloty 15 s
	m := newMockRig(14074000)
	useRadio(t, "hamlib", HamlibConf{Mode: "external", Host: "127.0.0.1", TCPPort: mockListen(t, m)})
	if err := cat.ConnectHamlib(getConfig().Radio.Hamlib); err != nil {
		t.Fatal(err)
	}
	hlWait(t, "odczyt FA/MD", 3*time.Second, func() bool { s := cat.State(); return s.FA == 14074000 && s.MD == "2" })
	for _, mode := range []string{"ft8", "ft4"} {
		if err := ModeEnter(mode); err != nil {
			t.Fatal(err)
		}
		if s := getConfig().Modes.Saved; s["MD0"] != "MD02" || s["PC"] != "PC100" {
			t.Errorf("%s: zapamiętano MD0=%q PC=%q, chcę MD02 i PC100", mode, s["MD0"], s["PC"])
		}
		hlWait(t, mode+": DATA i 40 W", 3*time.Second, func() bool { _, md, _, p := m.get(); return md == "PKTUSB" && p == 0.4 })
		ModeExit()
		if _, md, _, p := m.get(); md != "USB" || p != 1 {
			t.Errorf("%s: po wyłączeniu %s, moc %.1f, chcę USB i 1.0", mode, md, p)
		}
	}
}
