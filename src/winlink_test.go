// SPDX-License-Identifier: GPL-3.0-only
//
// 2.2.0: Winlink „na sucho” – most rigctld (częstotliwość, PTT przez kontroler PTT z watchdogiem),
// config.json dla Pat, skrzynka (napisz → wyjście → połączenie → odebrane/wysłane) przez API /api/winlink/*,
// pobieranie (stan), start/stop procesów bez sierot i powrót radia do ustawień sprzed modułu.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

// ---------- atrapa Pat / ardopcf (ten sam plik testów uruchomiony jako proces potomny) ----------

func wlHelperMain() bool {
	if os.Getenv("STRXDR_WL_HELPER") != "1" {
		return false
	}
	addr := ""
	for i, a := range os.Args {
		if a == "--addr" && i+1 < len(os.Args) {
			addr = os.Args[i+1]
		}
	}
	if addr == "" { // ardopcf: modem bez karty – tylko czeka na zabicie
		fmt.Println("ardopcf atrapa: start")
		time.Sleep(time.Hour)
		os.Exit(0)
	}
	fmt.Println("pat atrapa: http", addr)
	type msg struct {
		MID, Subject, Body string
		From               struct{ Addr string }
		To                 []struct{ Addr string }
		Date               time.Time
	}
	var mu sync.Mutex
	box := map[string][]msg{"in": {}, "out": {}, "sent": {}}
	n := 0
	mk := func(from, to, subj, body string) msg {
		n++
		m := msg{MID: fmt.Sprintf("MID%08d", n), Subject: subj, Body: body, Date: time.Now().UTC()}
		m.From.Addr = from
		m.To = []struct{ Addr string }{{to}}
		return m
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/mailbox/{box}", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		json.NewEncoder(w).Encode(box[r.PathValue("box")])
	})
	mux.HandleFunc("POST /api/mailbox/out", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Origin") != "" || r.Header.Get("Sec-Fetch-Site") == "cross-site" {
			http.Error(w, "cross-origin", http.StatusForbidden) // jak Pat (CrossOriginProtection)
			return
		}
		r.ParseMultipartForm(1 << 20)
		if r.FormValue("date") == "" || r.FormValue("to") == "" {
			http.Error(w, "Missing date value", http.StatusBadRequest)
			return
		}
		mu.Lock()
		box["out"] = append(box["out"], mk("SQ9TN", r.FormValue("to"), r.FormValue("subject"), r.FormValue("body")))
		mu.Unlock()
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, "Message posted (0.00 kB)")
	})
	mux.HandleFunc("POST /api/connect", func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("pat atrapa: connect", r.FormValue("url"))
		mu.Lock()
		box["sent"] = append(box["sent"], box["out"]...)
		box["out"] = nil
		box["in"] = append(box["in"], mk("SERVICE", "SQ9TN", "Witaj w Winlink", "test"))
		mu.Unlock()
		json.NewEncoder(w).Encode(map[string]int{"NumReceived": 1})
	})
	http.ListenAndServe(addr, mux)
	os.Exit(0)
	return true
}

// ---------- pomocnicze ----------

type wlRig struct {
	fakeRig
	mu    sync.Mutex
	fa    uint32
	tunes []uint32
	keys  []bool
}

func (r *wlRig) State() RigState { r.mu.Lock(); defer r.mu.Unlock(); return RigState{FA: r.fa} }
func (r *wlRig) Tune(hz uint32) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.fa = hz
	r.tunes = append(r.tunes, hz)
	return nil
}

// wlTestPTT: kontroler PTT z atrapą kluczowania; nadawanie włączone (enabled) lub nie.
func wlTestPTT(t *testing.T, rig *wlRig, enabled bool) {
	ptt.ForceOff("test")
	old := ptt.Configure(func(h *PTTHooks) {
		h.Key = func(on bool) error { rig.mu.Lock(); rig.keys = append(rig.keys, on); rig.mu.Unlock(); return nil }
		h.Settings = func() (bool, int, bool) { return enabled, 120, false }
		h.BeatTimeout = 700 * time.Millisecond
	})
	setRigOverride(rig)
	t.Cleanup(func() {
		ptt.ForceOff("koniec testu")
		ptt.SetHooks(old)
		setRigOverride(nil)
	})
}

type rigClient struct {
	c  net.Conn
	rd *bufio.Reader
}

func dialRig(t *testing.T, port int) *rigClient {
	c, err := net.Dial("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		t.Fatal(err)
	}
	return &rigClient{c, bufio.NewReader(c)}
}

func (rc *rigClient) cmd(t *testing.T, s string, lines int) string {
	t.Helper()
	fmt.Fprintf(rc.c, "%s\n", s)
	var out []string
	for i := 0; i < lines; i++ {
		rc.c.SetReadDeadline(time.Now().Add(2 * time.Second))
		l, err := rc.rd.ReadString('\n')
		if err != nil {
			t.Fatalf("%s: %v", s, err)
		}
		out = append(out, strings.TrimRight(l, "\n"))
	}
	return strings.Join(out, "|")
}

// ---------- 1. most rigctld ----------

func TestWinlinkRigBridge(t *testing.T) {
	rig := &wlRig{fa: 7074000}
	wlTestPTT(t, rig, true)
	b, err := startRigBridge()
	if err != nil {
		t.Fatal(err)
	}
	defer b.close()
	rc := dialRig(t, b.port())
	defer rc.c.Close()
	for _, c := range []struct{ in, want string }{
		{"f", "7074000"}, {"\\get_freq", "7074000"},
		{"F 3585000", "RPRT 0"}, {"\\get_freq", "3585000"}, {"\\set_freq 7101500.000000", "RPRT 0"}, {"f", "7101500"},
		{"F 123", "RPRT -9"}, {"F abc", "RPRT -9"},
		{"M PKTUSB 3000", "RPRT 0"}, {"\\set_mode USB 2400", "RPRT 0"},
		{"t", "0"}, {"\\get_ptt", "0"}, {"\\chk_vfo", "0"}, {"dump_caps", "RPRT 0"}, {"xyz", "RPRT -11"},
	} {
		if got := rc.cmd(t, c.in, 1); got != c.want {
			t.Errorf("%q → %q, oczekiwano %q", c.in, got, c.want)
		}
	}
	if got := rc.cmd(t, "m", 2); got != "PKTUSB|3000" {
		t.Errorf("m → %q", got)
	}
	if got := rc.cmd(t, "\\get_mode", 2); got != "PKTUSB|3000" {
		t.Errorf("\\get_mode → %q", got)
	}
	if got := rc.cmd(t, "\\dump_state", 23); !strings.HasPrefix(got, "0|2|2|") {
		t.Errorf("dump_state → %q", got)
	}
	// PTT: T 1 / \set_ptt 1 → kontroler PTT (właściciel winlink), beat podtrzymuje dłużej niż watchdog
	if got := rc.cmd(t, "T 1", 1); got != "RPRT 0" {
		t.Fatalf("T 1 → %q", got)
	}
	if s := ptt.State(); !s.On || s.Owner != wlPTTOwner {
		t.Fatalf("PTT nie włączone przez most: %+v", s)
	}
	time.Sleep(1200 * time.Millisecond) // > BeatTimeout 700 ms
	ptt.Tick()
	if !ptt.State().On || rc.cmd(t, "t", 1) != "1" {
		t.Fatal("watchdog wyłączył PTT mimo podtrzymania przez most")
	}
	if got := rc.cmd(t, "\\set_ptt 0", 1); got != "RPRT 0" || ptt.State().On {
		t.Fatalf("\\set_ptt 0 → %q, PTT %v", got, ptt.State().On)
	}
	if rc.cmd(t, "\\set_ptt 1", 1) != "RPRT 0" || !ptt.State().On {
		t.Fatal("\\set_ptt 1 nie kluczuje")
	}
	rc.cmd(t, "T 0", 1)
	rig.mu.Lock()
	keys := fmt.Sprint(rig.keys)
	rig.mu.Unlock()
	if keys != "[true false true false]" { // 2× TX1/TX0
		t.Errorf("kluczowanie: %s", keys)
	}
}

// Bezpieczeństwo: nadawanie wyłączone → odmowa; zerwane połączenie, limit kluczowania i zamknięcie mostu → TX0.
func TestWinlinkBridgeSafety(t *testing.T) {
	rig := &wlRig{fa: 3585000}
	wlTestPTT(t, rig, false)
	b, _ := startRigBridge()
	defer b.close()
	rc := dialRig(t, b.port())
	if got := rc.cmd(t, "T 1", 1); got != "RPRT -9" || ptt.State().On {
		t.Fatalf("nadawanie wyłączone, a T 1 → %q (PTT %v)", got, ptt.State().On)
	}
	ptt.Configure(func(h *PTTHooks) { h.Settings = func() (bool, int, bool) { return true, 120, false } })
	rc.cmd(t, "T 1", 1)
	rc.c.Close() // Pat padł w trakcie nadawania
	waitFor(t, "PTT off po rozłączeniu", func() bool { return !ptt.State().On })

	old := wlMaxKey
	wlMaxKey = 400 * time.Millisecond
	defer func() { wlMaxKey = old }()
	rc2 := dialRig(t, b.port())
	defer rc2.c.Close()
	rc2.cmd(t, "T 1", 1)
	waitFor(t, "PTT off po limicie kluczowania", func() bool { return !ptt.State().On })
	wlMaxKey = old
	rc2.cmd(t, "T 1", 1)
	b.close()
	waitFor(t, "PTT off po zamknięciu mostu", func() bool { return !ptt.State().On })
	if got := b.setPTT(true, "test"); got == nil || ptt.State().On {
		t.Fatal("zamknięty most kluczuje")
	}
}

func waitFor(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for i := 0; i < 100; i++ {
		if ok() {
			return
		}
		time.Sleep(30 * time.Millisecond)
	}
	t.Fatal(what)
}

// ---------- 2. config.json dla Pat ----------

func TestWinlinkPatConfig(t *testing.T) {
	var c Config
	c.Station.Call, c.Station.Grid = "sq9tn", "JO90MT"
	c.Winlink.Pass, c.Winlink.Gateway, c.Winlink.Bw = "tajne", " sr9zaa-10 ", 7
	w := wlEff(c)
	if w.Call != "SQ9TN" || w.Grid != "JO90MT" || w.Audio != "USB Audio CODEC" || w.Bw != 500 || w.Gateway != "SR9ZAA-10" {
		t.Fatalf("domyślne: %+v", w)
	}
	p := t.TempDir() + "/pat/config.json"
	if err := writePatConfig(p, patConfig(w, "127.0.0.1:18080", 18515, 14532)); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(p)
	var m struct {
		MyCall   string                                       `json:"mycall"`
		Pass     string                                       `json:"secure_login_password"`
		Locator  string                                       `json:"locator"`
		HTTPAddr string                                       `json:"http_addr"`
		Aliases  map[string]string                            `json:"connect_aliases"`
		Rigs     map[string]struct{ Network, Address string } `json:"hamlib_rigs"`
		Ardop    struct {
			Addr string
			BW   struct {
				Forced bool
				Max    int
			} `json:"arq_bandwidth"`
			Rig string
			PTT bool `json:"ptt_ctrl"`
		} `json:"ardop"`
	}
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	if m.MyCall != "SQ9TN" || m.Pass != "tajne" || m.Locator != "JO90MT" || m.HTTPAddr != "127.0.0.1:18080" ||
		m.Ardop.Addr != "127.0.0.1:18515" || m.Ardop.BW.Max != 500 || m.Ardop.Rig != "strxdr" || !m.Ardop.PTT ||
		m.Rigs["strxdr"].Address != "127.0.0.1:14532" || m.Rigs["strxdr"].Network != "tcp" || !strings.HasPrefix(m.Aliases["telnet"], "telnet://{mycall}:") {
		t.Fatalf("config.json: %s", raw)
	}
	if st, _ := os.Stat(p); st.Mode().Perm() != 0o600 {
		t.Errorf("uprawnienia config.json: %v", st.Mode().Perm())
	}
}

// ---------- 3. pełny przebieg na sucho przez /api/winlink/* ----------

func wlAPI(t *testing.T, method, path string, body string, ct string) (int, string) {
	t.Helper()
	var r *http.Request
	if body != "" {
		r = httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("Content-Type", ct)
	} else {
		r = httptest.NewRequest(method, path, nil)
	}
	r.RemoteAddr, r.Host = "127.0.0.1:5000", "127.0.0.1:8713"
	r.Header.Set("Origin", "http://127.0.0.1:8713") // z przeglądarki – proxy musi to zdjąć
	w := httptest.NewRecorder()
	handleWinlink(w, r)
	return w.Code, w.Body.String()
}

func wlJSON(t *testing.T, s string) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(s), &m); err != nil {
		t.Fatalf("JSON: %v (%s)", err, s)
	}
	return m
}

func TestWinlinkDryRun(t *testing.T) {
	rig := &wlRig{fa: 3573000}
	wlTestPTT(t, rig, true)
	oldP, oldA := wlPatExe, wlArdopExe
	wlPatExe = func() string { return os.Args[0] }
	wlArdopExe = func() string { return os.Args[0] }
	t.Setenv("STRXDR_WL_HELPER", "1")
	defer func() { wlPatExe, wlArdopExe = oldP, oldA }()
	setConfig(func(c *Config) {
		c.Station.Call, c.Station.Grid, c.Modes.Active, c.Modes.Saved = "SQ9TN", "JO90MT", "", nil
	})

	// tylko lokalnie
	r := httptest.NewRequest("GET", "/api/winlink/status", nil)
	r.RemoteAddr = "100.64.1.2:5000"
	w := httptest.NewRecorder()
	handleWinlink(w, r)
	if w.Code != http.StatusForbidden {
		t.Fatalf("zdalne żądanie: %d", w.Code)
	}
	// stan przed startem; proxy do Pat wyłączone
	_, s := wlAPI(t, "GET", "/api/winlink/status", "", "")
	st := wlJSON(t, s)
	if st["on"] != false || st["busy"] != false || st["conf"].(map[string]any)["call"] != "SQ9TN" || st["conf"].(map[string]any)["audio"] != "USB Audio CODEC" {
		t.Fatalf("status: %s", s)
	}
	if code, _ := wlAPI(t, "GET", "/api/winlink/pat/mailbox/in", "", ""); code != http.StatusServiceUnavailable {
		t.Fatalf("proxy przy wyłączonym module: %d", code)
	}
	if code, _ := wlAPI(t, "GET", "/api/winlink/start", "", ""); code != http.StatusMethodNotAllowed {
		t.Fatalf("GET start: %d", code)
	}
	// ustawienia: hasło zapisane, w stanie tylko „passSet”
	_, s = wlAPI(t, "POST", "/api/winlink/conf", `{"gateway":"sr9zaa-10","freq":"3585.0","bw":500,"pass":"tajne"}`, "application/json")
	if st = wlJSON(t, s); st["conf"].(map[string]any)["passSet"] != true || strings.Contains(s, "tajne") || getConfig().Winlink.Gateway != "SR9ZAA-10" {
		t.Fatalf("conf: %s", s)
	}
	wlAPI(t, "POST", "/api/winlink/conf", `{"gateway":"SR9ZAA-10","freq":"3585.0"}`, "application/json")
	if getConfig().Winlink.Pass != "tajne" {
		t.Fatal("puste hasło skasowało zapisane")
	}
	// start: DATA-U (MD0C przez ModeEnter), most, ardopcf + Pat (atrapy)
	_, s = wlAPI(t, "POST", "/api/winlink/start", "", "")
	st = wlJSON(t, s)
	if st["fail"] != nil || st["on"] != true || getConfig().Modes.Active != "winlink" {
		t.Fatalf("start: %s (tryb %q)", s, getConfig().Modes.Active)
	}
	if !strings.Contains(strings.Join(rig.sets, " "), "MD0C;") {
		t.Errorf("radio nie przełączone na DATA-U: %v", rig.sets)
	}
	wl.Lock()
	procs := append([]*os.Process(nil), wl.procs[0].Process, wl.procs[1].Process)
	rigPort := wl.rig.port()
	wl.Unlock()
	cfgRaw, err := os.ReadFile(wlDir() + "/pat-data/config.json")
	if err != nil || !strings.Contains(string(cfgRaw), fmt.Sprintf("127.0.0.1:%d", rigPort)) {
		t.Fatalf("config.json Pat: %v %s", err, cfgRaw)
	}
	waitFor(t, "Pat (atrapa) nie odpowiada", func() bool {
		code, _ := wlAPI(t, "GET", "/api/winlink/pat/mailbox/out", "", "")
		return code == 200
	})
	// napisz → wyjście
	form := url.Values{"to": {"SP9XYZ"}, "subject": {"Test sTRXdr"}, "body": {"73 de SQ9TN"}, "date": {time.Now().UTC().Format(time.RFC3339)}}
	if code, b := wlAPI(t, "POST", "/api/winlink/pat/mailbox/out", form.Encode(), "application/x-www-form-urlencoded"); code != http.StatusCreated {
		t.Fatalf("wysłanie do skrzynki: %d %s", code, b)
	}
	_, b := wlAPI(t, "GET", "/api/winlink/pat/mailbox/out", "", "")
	var out []map[string]any
	json.Unmarshal([]byte(b), &out)
	if len(out) != 1 || out[0]["Subject"] != "Test sTRXdr" {
		t.Fatalf("wyjście: %s", b)
	}
	// połączenie (Telnet) → wysłane + odebrane
	if code, b := wlAPI(t, "POST", "/api/winlink/pat/connect?url=telnet", "", ""); code != 200 || !strings.Contains(b, `"NumReceived":1`) {
		t.Fatalf("connect: %d %s", code, b)
	}
	for box, n := range map[string]int{"in": 1, "out": 0, "sent": 1} {
		_, b := wlAPI(t, "GET", "/api/winlink/pat/mailbox/"+box, "", "")
		var l []map[string]any
		json.Unmarshal([]byte(b), &l)
		if len(l) != n {
			t.Errorf("%s: %d wiadomości, oczekiwano %d (%s)", box, len(l), n, b)
		}
	}
	if code, _ := wlAPI(t, "GET", "/api/winlink/pat/config", "", ""); code != http.StatusNotFound {
		t.Errorf("proxy przepuszcza API spoza listy: %d", code)
	}
	// dziennik sesji
	_, b = wlAPI(t, "GET", "/api/winlink/log?since=0", "", "")
	if !strings.Contains(b, "pat atrapa: connect telnet") || !strings.Contains(b, "ardopcf atrapa") {
		t.Errorf("dziennik sesji: %s", b)
	}
	// Pat kluczuje przez most w trakcie modułu
	rc := dialRig(t, rigPort)
	rc.cmd(t, "T 1", 1)
	if !ptt.State().On {
		t.Fatal("most nie kluczuje w module")
	}
	// stop: PTT off, procesy zabite (bez sierot), wyjście z modułu (radio testowe: Saved zostaje do przywrócenia przy CAT)
	_, s = wlAPI(t, "POST", "/api/winlink/stop", "", "")
	if st = wlJSON(t, s); st["on"] != false || ptt.State().On {
		t.Fatalf("stop: %s, PTT %v", s, ptt.State().On)
	}
	for _, p := range procs {
		waitFor(t, "proces Winlink nadal działa (sierota)", func() bool { return p.Signal(syscall.Signal(0)) != nil })
	}
	if code, _ := wlAPI(t, "GET", "/api/winlink/pat/mailbox/in", "", ""); code != http.StatusServiceUnavailable {
		t.Fatalf("proxy po stopie: %d", code)
	}
	if _, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", rigPort), 300*time.Millisecond); err == nil {
		t.Fatal("most rigctld nadal słucha po stopie")
	}
}

// Wejście w inny moduł (FT8) zatrzymuje Winlink; zamknięcie programu (wlStop) – też.
func TestWinlinkStopOnOtherMode(t *testing.T) {
	rig := &wlRig{fa: 7074000}
	wlTestPTT(t, rig, true)
	oldP, oldA := wlPatExe, wlArdopExe
	wlPatExe = func() string { return os.Args[0] }
	wlArdopExe = func() string { return os.Args[0] }
	t.Setenv("STRXDR_WL_HELPER", "1")
	defer func() { wlPatExe, wlArdopExe = oldP, oldA }()
	setConfig(func(c *Config) { c.Station.Call, c.Modes.Active, c.Modes.Saved = "SQ9TN", "", nil })
	if err := wlStart(); err != nil {
		t.Fatal(err)
	}
	wl.Lock()
	p := wl.procs[0].Process
	wl.Unlock()
	if err := ModeEnter("psk31"); err != nil {
		t.Fatal(err)
	}
	wl.Lock()
	on := wl.on
	wl.Unlock()
	if on || getConfig().Modes.Active != "psk31" {
		t.Fatalf("Winlink nadal włączony po wejściu w PSK31 (%q)", getConfig().Modes.Active)
	}
	waitFor(t, "proces po zmianie modułu", func() bool { return p.Signal(syscall.Signal(0)) != nil })
	ModeExit()
	wlStop("test") // bez modułu – nic nie robi, bez paniki
}

// Pobieranie: bez programów start odmawia; drugie pobieranie w trakcie – odmowa; widok stanu.
func TestWinlinkDownloadState(t *testing.T) {
	oldP, oldA := wlPatExe, wlArdopExe
	wlPatExe = func() string { return t.TempDir() + "/brak" }
	wlArdopExe = wlPatExe
	defer func() { wlPatExe, wlArdopExe = oldP, oldA }()
	setConfig(func(c *Config) { c.Station.Call = "SQ9TN" })
	if err := wlStart(); err == nil || !strings.Contains(err.Error(), "pobierz") {
		t.Fatalf("start bez programów: %v", err)
	}
	var d dlState
	if !d.begin() || d.begin() {
		t.Fatal("begin: drugie pobieranie w trakcie powinno być odrzucone")
	}
	d.finish("TEST", fmt.Errorf("HTTP 404"))
	if v := d.view(map[string]any{}); v["busy"] != false || v["err"] != "HTTP 404" {
		t.Fatalf("view: %v", v)
	}
	if !d.begin() {
		t.Fatal("po błędzie pobieranie powinno dać się ponowić")
	}
	// proces, który padł w trakcie pracy modułu, widać w stanie („dead”), po stopie – już nie
	wl.Lock()
	wl.on = true
	wl.Unlock()
	if _, err := wlSpawn("ardopcf", "/nie/ma/takiego/programu"); err == nil {
		t.Fatal("start nieistniejącego programu")
	}
	if wlStatus()["dead"] != "ardopcf" {
		t.Fatalf("dead: %v", wlStatus()["dead"])
	}
	wlHalt("test")
	if wlStatus()["dead"] != "" && wlStatus()["on"] != false {
		t.Fatal("stan po stopie")
	}
	if !patAPI("mailbox/in") || !patAPI("connect") || patAPI("config") || patAPI("../x") {
		t.Fatal("lista API Pat")
	}
}

// 2.2.2: zapisane bramki RMS – zapis/odczyt listy, zgodność wsteczna (zwykły zapis jej nie kasuje), przecinek → kropka.
func TestWinlinkGateways(t *testing.T) {
	for in, want := range map[string]string{" 3601,5 ": "3601.5", "3585.0": "3585.0", "": ""} {
		if got := wlFreqNorm(in); got != want {
			t.Errorf("wlFreqNorm(%q) = %q, chcę %q", in, got, want)
		}
	}
	g := wlGatewaysNorm([]WinlinkGateway{{" 80m ", " db0bes ", "3601,5"}, {"", "", "1"}, {"dup", "DB0BES", "3601.5"}, {"40m", "SR9ZAAcd", "7050"}})
	if len(g) != 2 || g[0] != (WinlinkGateway{"dup", "DB0BES", "3601.5"}) || g[1].Call != "SR9ZAACD" {
		t.Fatalf("norm: %+v", g)
	}
	old := getConfig()
	defer setConfig(func(c *Config) { *c = old })
	wlSetConf(WinlinkConf{Gateway: "DB0BES", Freq: "3601,5", Gateways: &[]WinlinkGateway{{"80m", "db0bes", "3601,5"}}})
	c := getConfig().Winlink
	if c.Freq != "3601.5" || c.Gateways == nil || len(*c.Gateways) != 1 || (*c.Gateways)[0].Call != "DB0BES" {
		t.Fatalf("zapis: %+v", c)
	}
	wlSetConf(WinlinkConf{Gateway: "SR9ZAA", Freq: "3585.0"}) // bez pola gateways
	if c = getConfig().Winlink; c.Gateways == nil || len(*c.Gateways) != 1 || c.Gateway != "SR9ZAA" {
		t.Fatalf("zwykły zapis skasował listę: %+v", c)
	}
	b, _ := json.Marshal(getConfig())
	if !strings.Contains(string(b), "DB0BES") || !strings.Contains(string(b), "gateways") {
		t.Fatalf("JSON konfiguracji: %s", b)
	}
	wlSetConf(WinlinkConf{Gateways: &[]WinlinkGateway{}})
	if c = getConfig().Winlink; c.Gateways == nil || len(*c.Gateways) != 0 {
		t.Fatalf("pusta lista nie usunęła bramek: %+v", c)
	}
}
