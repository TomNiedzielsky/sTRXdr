// SPDX-License-Identifier: GPL-3.0-only
package main

// 2.0.0 (t535/t536): serwery SDR uruchamiane zawsze przez sTRXdr – RTL-SDR (rtl_tcp) i SDRplay (rsp_tcp).
// - Model SDR z kreatora (Ustawienia → Radio → SDR) wybiera serwer: rtl-* → rtl_tcp, rsp* → rsp_tcp, „nie wiem” → rtl_tcp,
//   a gdy RTL-SDR nie ma, a SDRplay API jest zainstalowane – rsp_tcp.
// - Szukanie serwera: już działający i odpowiadający na porcie (nagłówek „RTL0”), PATH, Program Files (SDRplay, rtl-sdr…),
//   folder Pobrane, folder programu; każdy kandydat sprawdzany (biblioteki obok, V4 → librtlsdr RTL-SDR Blog,
//   RSP → API 3, RSP1B → obsługa RSP1B). Odpowiedni znaleziony – używany; inaczej dołączony (<program>\rtl, <program>\rsp).
// - Gotowość: port faktycznie nasłuchuje (rtl_tcp/rsp_tcp piszą „listening...” na stdout, który przez potok jest buforowany –
//   dlatego wcześniej start „nie działał”, a z CMD tak) albo linia „listening”. Błędy z stderr i kodu wyjścia procesu.
// - Bias-T: rsp_tcp bez -T, rtl_tcp – komenda 0x0e=0 po połączeniu; offset tuning (0x0a) nigdy.

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

// sdrModels: modele z kreatora (id → opis). Zapisywane w SDRConf.Model.
var sdrModels = []struct{ ID, Name, Kind string }{
	{"rtl-v4", "RTL-SDR Blog V4", "rtl"},
	{"rtl-v3", "RTL-SDR Blog V3", "rtl"},
	{"rtl-generic", "RTL2832U (inny / generyczny)", "rtl"},
	{"rsp1b", "SDRplay RSP1B", "rsp"},
	{"rsp1a", "SDRplay RSP1A", "rsp"},
	{"rspdx", "SDRplay RSPdx / RSPdx-R2", "rsp"},
	{"rsp-other", "SDRplay – inny RSP", "rsp"},
	{"unknown", "Inny / nie wiem", ""},
}

func sdrKindOf(model string) string {
	for _, m := range sdrModels {
		if m.ID == model {
			return m.Kind
		}
	}
	return ""
}

var rspExe = func() string { return filepath.Join(exeDir(), "rsp", exeName("rsp_tcp")) }

// srvCand: znaleziony serwer i ocena, czy się nadaje.
type srvCand struct {
	Path    string `json:"path"`
	Origin  string `json:"origin"` // bundled | path | programfiles | downloads | running
	OK      bool   `json:"ok"`
	Note    string `json:"note,omitempty"`
	Bundled bool   `json:"bundled"`
}

func sdrServerNames(kind string) []string {
	if kind == "rsp" {
		return []string{exeName("rsp_tcp"), exeName("rsp_tcp_v_1_1"), exeName("rsp_tcp_v_1_0")}
	}
	return []string{exeName("rtl_tcp")}
}

func isServerName(kind, name string) bool {
	n := strings.TrimSuffix(strings.ToLower(filepath.Base(name)), ".exe") // Linux: bez .exe
	if kind == "rsp" {
		return strings.HasPrefix(n, "rsp_tcp") && !strings.Contains(n, ".")
	}
	return n == "rtl_tcp"
}

// fileHas: czy plik zawiera dany ciąg (pierwsze 8 MB).
func fileHas(p string, needle ...string) bool {
	f, err := os.Open(p)
	if err != nil {
		return false
	}
	defer f.Close()
	b, _ := io.ReadAll(io.LimitReader(f, 8<<20))
	for _, n := range needle {
		if bytes.Contains(b, []byte(n)) {
			return true
		}
	}
	return false
}

func existsFile(p string) bool { st, err := os.Stat(p); return err == nil && !st.IsDir() }

// sdrplayAPIDir: folder sdrplay_api.dll (instalator SDRplay API 3.x: Program Files\SDRplay\API\x64), "" gdy brak.
func sdrplayAPIDir() string {
	for _, env := range []string{"ProgramFiles", "ProgramW6432", "ProgramFiles(x86)"} {
		if b := os.Getenv(env); b != "" {
			for _, sub := range []string{`SDRplay\API\x64`, `SDRplay\API`} {
				d := filepath.Join(b, sub)
				if existsFile(filepath.Join(d, "sdrplay_api.dll")) {
					return d
				}
			}
		}
	}
	if p, err := exec.LookPath("sdrplay_api.dll"); err == nil {
		return filepath.Dir(p)
	}
	return ""
}

var testAPIDir *string // testy

func apiDir() string {
	if testAPIDir != nil {
		return *testAPIDir
	}
	return sdrplayAPIDir()
}

// checkCand: czy serwer się nadaje dla danego modelu.
func checkCand(kind, model, p string) (bool, string) {
	dir := filepath.Dir(p)
	if kind == "rsp" {
		if !fileHas(p, "sdrplay_api_Open") {
			return false, "stary rsp_tcp (SDRplay API 2) – nie działa z API 3"
		}
		if model == "rsp1b" && !fileHas(p, "RSP1B") {
			return false, "ta wersja rsp_tcp nie zna RSP1B"
		}
		lp := filepath.Join(dir, "libpthread.dll")
		if fileHas(p, "libpthread.dll") && !existsFile(lp) {
			return false, "brak libpthread.dll obok rsp_tcp"
		}
		if fileHas(lp, "MSVCR110", "msvcr110") && !vc110OK() {
			return false, "libpthread.dll wymaga Microsoft Visual C++ 2012 (MSVCR110.dll) – brak na tym komputerze"
		}
		return true, ""
	}
	lib := ""
	for _, n := range []string{"rtlsdr.dll", "librtlsdr.dll"} {
		if existsFile(filepath.Join(dir, n)) {
			lib = filepath.Join(dir, n)
		}
	}
	if lib == "" && fileHas(p, "rtlsdr.dll") {
		return false, "brak rtlsdr.dll obok rtl_tcp"
	}
	if lib == "" {
		lib = p // statycznie zlinkowany
	}
	if model == "rtl-v4" && !fileHas(lib, "Blog V4") {
		return false, "librtlsdr bez obsługi RTL-SDR Blog V4 (stara wersja – brak sygnałów albo zła częstotliwość)"
	}
	return true, ""
}

// findServers: kandydaci (znalezione + dołączony na końcu). Przeszukiwanie ograniczone (głębokość, liczba wpisów).
func findServers(kind, model string) []srvCand {
	names := sdrServerNames(kind)
	seen := map[string]bool{}
	var out []srvCand
	add := func(p, origin string, bundled bool) {
		ap, err := filepath.Abs(p)
		if err != nil {
			ap = p
		}
		k := strings.ToLower(ap)
		if seen[k] || !existsFile(ap) {
			return
		}
		seen[k] = true
		ok, note := checkCand(kind, model, ap)
		out = append(out, srvCand{Path: ap, Origin: origin, OK: ok, Note: note, Bundled: bundled})
	}
	bundled := rtlExe()
	if kind == "rsp" {
		bundled = rspExe()
	}
	if !testNoSearch {
		for _, d := range filepath.SplitList(os.Getenv("PATH")) {
			for _, n := range names {
				add(filepath.Join(d, n), "path", false)
			}
		}
		var roots []string
		for _, env := range []string{"ProgramFiles", "ProgramFiles(x86)", "ProgramW6432"} {
			if b := os.Getenv(env); b != "" {
				roots = append(roots, b)
			}
		}
		for _, r := range roots {
			ents, _ := os.ReadDir(r)
			for _, e := range ents {
				l := strings.ToLower(e.Name())
				if e.IsDir() && (strings.Contains(l, "sdr") || strings.Contains(l, "rtl")) {
					walkFind(filepath.Join(r, e.Name()), 3, kind, func(p string) { add(p, "programfiles", false) })
				}
			}
		}
		if h, _ := os.UserHomeDir(); h != "" {
			for _, sub := range []string{"Downloads", "Pobrane", "Desktop", "Pulpit"} {
				walkFind(filepath.Join(h, sub), 3, kind, func(p string) { add(p, "downloads", false) })
			}
		}
	}
	add(bundled, "bundled", true)
	if kind == "rsp" { // 2.0.0: ten sam rsp_tcp z własnym libpthread.dll (bez MSVCR110) – zapas, gdy brak VC++ 2012
		add(filepath.Join(filepath.Dir(bundled), "lite", exeName("rsp_tcp")), "bundled", true)
	}
	return out
}

var testNoSearch bool

// vc110OK: czy jest MSVCR110.dll (Visual C++ 2012) – potrzebny oryginalnemu libpthread.dll z RSPTCPServer.
var vc110OK = func() bool {
	for _, d := range []string{filepath.Join(os.Getenv("SystemRoot"), "System32"), os.Getenv("WINDIR") + `\System32`} {
		if existsFile(filepath.Join(d, "msvcr110.dll")) {
			return true
		}
	}
	return false
}

// walkFind: pliki serwera w drzewie (maks. głębokość, maks. 20000 wpisów).
func walkFind(root string, depth int, kind string, found func(string)) {
	n := 0
	base := strings.Count(filepath.Clean(root), string(filepath.Separator))
	filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		n++
		if n > 20000 {
			return filepath.SkipAll
		}
		if d.IsDir() {
			if strings.Count(filepath.Clean(p), string(filepath.Separator))-base >= depth {
				return filepath.SkipDir
			}
			return nil
		}
		if isServerName(kind, d.Name()) {
			found(p)
		}
		return nil
	})
}

// probeServer: czy na porcie działa serwer protokołu rtl_tcp (nagłówek „RTL0” w 2 s).
func probeServer(port int) bool {
	c, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", port), time.Second)
	if err != nil {
		return false
	}
	defer c.Close()
	c.SetReadDeadline(time.Now().Add(2 * time.Second))
	h := make([]byte, 4)
	_, err = io.ReadFull(c, h)
	return err == nil && string(h) == "RTL0"
}

// sdrLast: ostatni wybór serwera (okno: „Serwer: …”), lista kandydatów do diagnostyki.
var sdrLastMu sync.Mutex
var sdrLast struct {
	Kind  string    `json:"kind"`
	Path  string    `json:"path"`
	Port  int       `json:"port"`
	Cands []srvCand `json:"cands"`
	Ext   bool      `json:"ext"` // już działający serwer (nie nasz proces)
}

func sdrLastKind() string {
	sdrLastMu.Lock()
	defer sdrLastMu.Unlock()
	return sdrLast.Kind
}

func sdrServerInfo() any {
	sdrLastMu.Lock()
	defer sdrLastMu.Unlock()
	return sdrLast
}

// startSDRServer: znajdź i uruchom serwer (albo użyj działającego); zwraca port.
func startSDRServer(kind, model string, want int) (int, rtlInfo, error) {
	stopRTL()
	if kind == "" { // „nie wiem”: RTL-SDR, a gdy go nie ma i jest SDRplay API – RSP
		p, inf, err := startSDRServer("rtl", model, want)
		if fe, ok := err.(*rtlFatal); ok && (fe.kind == rtlNoDevice || fe.kind == rtlWrongDrv) && apiDir() != "" {
			sdrLogf("SDR: brak RTL-SDR (%s), jest SDRplay API – próbuję rsp_tcp", fe.kind)
			if p2, inf2, err2 := startSDRServer("rsp", model, want); err2 == nil {
				return p2, inf2, nil
			}
		}
		return p, inf, err
	}
	killOwnOrphan(want)
	port := want
	if !portFree(port) {
		name, _ := portOwner(port)
		if (name == "" || isServerName("rtl", name) || isServerName("rsp", name)) && probeServer(port) {
			sdrLogf("SDR: na porcie %d działa już serwer %s – używam go", port, name)
			sdrLastMu.Lock()
			sdrLast.Kind, sdrLast.Path, sdrLast.Port, sdrLast.Ext = kind, name, port, true
			sdrLastMu.Unlock()
			return port, rtlInfo{}, nil
		}
		desc := name
		if d, ok := knownSDRApps[strings.ToLower(name)]; ok {
			desc = d + " (" + name + ")"
		}
		np := 0
		for p := want + 1; p <= want+20; p++ {
			if portFree(p) {
				np = p
				break
			}
		}
		if np == 0 {
			return 0, rtlInfo{}, &rtlFatal{rtlBindFail, rtlMessage(rtlBindFail, nil, port, desc)}
		}
		if desc == "" {
			desc = "inny program"
		}
		sdrLogf("SDR: port %d zajęty (%s) – serwer na porcie %d", port, desc, np)
		port = np
	}
	cands := findServers(kind, model)
	sdrLastMu.Lock()
	sdrLast.Kind, sdrLast.Cands, sdrLast.Ext, sdrLast.Port = kind, cands, false, port
	sdrLastMu.Unlock()
	var order []srvCand
	for _, c := range cands { // znalezione odpowiednie najpierw, dołączony na końcu
		if c.OK && !c.Bundled {
			order = append(order, c)
		}
	}
	for _, c := range cands {
		if c.OK && c.Bundled {
			order = append(order, c)
		}
		if !c.OK {
			sdrLogf("SDR: pomijam %s – %s", c.Path, c.Note)
		}
	}
	if len(order) == 0 {
		srv := "rtl_tcp"
		if kind == "rsp" {
			srv = "rsp_tcp"
		}
		return 0, rtlInfo{}, &rtlFatal{sdrMissing, "Brak dołączonego " + srv + " i nie znalazłem innego, który się nadaje – zainstaluj sTRXdr ponownie."}
	}
	var lastErr error
	var lastInf rtlInfo
	for _, c := range order {
		p, inf, err := runServer(kind, c.Path, port)
		if err == nil {
			sdrLastMu.Lock()
			sdrLast.Path = c.Path
			sdrLastMu.Unlock()
			return p, inf, nil
		}
		lastErr, lastInf = err, inf
		// sprzęt/sterownik/API – inny serwer nic nie zmieni
		if fe, ok := err.(*rtlFatal); ok && fe.kind != rtlOpenFail && fe.kind != sdrNoVC {
			return 0, inf, err
		}
		sdrLogf("SDR: %s nie wystartował (%v) – próbuję następny", c.Path, err)
	}
	return 0, lastInf, lastErr
}

// sdrLogf: log programu (od 2.3.0 to ten sam dziennik co diagnostyczny).
func sdrLogf(f string, a ...any) { log.Printf(f, a...) }

// runServer: start jednego serwera i czekanie na gotowość (port nasłuchuje / „listening”) albo błąd.
func runServer(kind, exe string, port int) (int, rtlInfo, error) {
	args := []string{"-a", "127.0.0.1", "-p", strconv.Itoa(port)}
	if kind == "rtl" {
		args = append(args, "-d", "0")
	}
	cmd := hidden(exec.Command(exe, args...))
	cmd.Dir = filepath.Dir(exe)
	env := os.Environ()
	pathAdd := filepath.Dir(exe)
	if kind == "rsp" {
		if d := apiDir(); d != "" {
			pathAdd = pathAdd + string(os.PathListSeparator) + d
		}
	}
	for i, e := range env {
		if strings.HasPrefix(strings.ToUpper(e), "PATH=") {
			env[i] = e[:5] + pathAdd + string(os.PathListSeparator) + e[5:]
		}
	}
	cmd.Env = env
	pr, pw := io.Pipe()
	cmd.Stdout, cmd.Stderr = pw, pw
	sdrLogf("SDR: start %s %s", exe, strings.Join(args, " "))
	if err := cmd.Start(); err != nil {
		pw.Close()
		return 0, rtlInfo{}, &rtlFatal{rtlOpenFail, "Nie mogę uruchomić " + filepath.Base(exe) + ": " + err.Error()}
	}
	os.WriteFile(rtlPidFile(), []byte(strconv.Itoa(cmd.Process.Pid)), 0o644)
	done := make(chan error, 1)
	go func() { done <- cmd.Wait(); pw.Close() }()
	res := make(chan string, 4)
	var info rtlInfo
	var imu sync.Mutex
	go func() {
		sc := bufio.NewScanner(pr)
		for sc.Scan() {
			line := sc.Text()
			k := classifyRTL(line)
			imu.Lock()
			if len(info.Lines) < 40 {
				info.Lines = append(info.Lines, line)
			}
			switch k {
			case rtlInfoV4:
				info.V4 = true
			case rtlInfoTuner:
				info.Tuner = strings.TrimSpace(line)
			}
			imu.Unlock()
			switch k {
			case rtlListening, rtlWrongDrv, rtlNoDevice, rtlBusy, rtlBindFail, rtlOpenFail, sdrNoAPI, sdrOldAPI:
				select {
				case res <- k:
				default:
				}
			}
		}
	}()
	kind2 := ""
	var exitErr error
	exited := false
	deadline := time.Now().Add(12 * time.Second)
	tk := time.NewTicker(150 * time.Millisecond)
	defer tk.Stop()
wait:
	for {
		select {
		case kind2 = <-res:
			if kind2 != rtlListening {
				break wait
			}
		case exitErr = <-done:
			exited = true
			select {
			case kind2 = <-res:
			case <-time.After(400 * time.Millisecond):
			}
			if kind2 == "" || kind2 == rtlListening {
				kind2 = exitKind(kind, exitErr)
			}
			break wait
		case <-tk.C:
			if !portFree(port) { // nasz proces nasłuchuje (port był wolny przed startem)
				// błąd sprzętu pojawia się zwykle przed listen – daj stderr chwilę
				select {
				case k := <-res:
					if k != rtlListening {
						kind2 = k
						break wait
					}
				case <-time.After(200 * time.Millisecond):
				}
				kind2 = rtlListening
				break wait
			}
			if time.Now().After(deadline) {
				kind2 = rtlOpenFail
				break wait
			}
		}
		if kind2 == rtlListening {
			break wait
		}
	}
	imu.Lock()
	inf := rtlInfo{V4: info.V4, Tuner: info.Tuner, Lines: append([]string(nil), info.Lines...)}
	imu.Unlock()
	for _, l := range inf.Lines {
		sdrLogf("%s: %s", strings.TrimSuffix(filepath.Base(exe), ".exe"), l)
	}
	if kind2 != rtlListening {
		if !exited {
			cmd.Process.Kill()
			select {
			case <-done:
			case <-time.After(2 * time.Second):
			}
		}
		os.Remove(rtlPidFile())
		var apps []string
		if kind2 == rtlBusy {
			apps = runningSDRApps()
		}
		msg := rtlMessage(kind2, apps, port, "")
		if kind == "rsp" {
			msg = strings.NewReplacer("RTL-SDR", "SDRplay RSP", "rtl_tcp", "rsp_tcp").Replace(msg)
			if kind2 == rtlNoDevice {
				msg = "Nie widzę odbiornika SDRplay RSP – podłącz go do USB (SDRplay API musi być zainstalowane); program ponawia start co 10 s."
			}
		}
		sdrLogf("SDR: %s – %s (%s)", filepath.Base(exe), kind2, msg)
		return 0, inf, &rtlFatal{kind2, msg}
	}
	rtlMu.Lock()
	rtlCur, rtlCurDone, rtlCurInfo = cmd, done, inf
	rtlMu.Unlock()
	sdrLogf("SDR: %s nasłuchuje na 127.0.0.1:%d", filepath.Base(exe), port)
	return port, inf, nil
}

// exitKind: przyczyna z kodu wyjścia (Windows: 0xC0000135 = brak DLL, 0xC000007B = zła architektura DLL).
func exitKind(kind string, err error) string {
	code := -1
	if ee, ok := err.(*exec.ExitError); ok {
		code = ee.ExitCode()
	}
	switch uint32(code) {
	case 0xC0000135, 0xC000007B:
		if kind == "rsp" && apiDir() == "" {
			return sdrNoAPI
		}
		return sdrNoVC
	}
	return rtlOpenFail
}

// tsInfo: 2.0.0 (t535) – nazwa komputera w Tailscale (https://NAZWA/ dla telefonu) i czy „tailscale serve” jest ustawione.
// Tylko odczyt (status), niczego w Tailscale nie zmieniamy.
func tsInfo(port int) map[string]any {
	exe, err := exec.LookPath("tailscale")
	if err != nil {
		for _, env := range []string{"ProgramFiles", "ProgramW6432"} {
			if b := os.Getenv(env); b != "" && existsFile(filepath.Join(b, "Tailscale", "tailscale.exe")) {
				exe = filepath.Join(b, "Tailscale", "tailscale.exe")
			}
		}
	}
	if exe == "" {
		return map[string]any{"type": "tsInfo", "found": false}
	}
	run := func(args ...string) ([]byte, error) {
		c := hidden(exec.Command(exe, args...))
		done := make(chan struct{})
		var out []byte
		var e error
		go func() { out, e = c.Output(); close(done) }()
		select {
		case <-done:
			return out, e
		case <-time.After(5 * time.Second):
			if c.Process != nil {
				c.Process.Kill()
			}
			return nil, fmt.Errorf("tailscale nie odpowiada")
		}
	}
	res := map[string]any{"type": "tsInfo", "found": true}
	out, err := run("status", "--json")
	if err != nil {
		res["err"] = "Tailscale: " + err.Error()
		return res
	}
	var st struct {
		BackendState string
		Self         struct{ DNSName string }
	}
	if json.Unmarshal(out, &st) == nil {
		res["name"] = strings.TrimSuffix(st.Self.DNSName, ".")
		res["state"] = st.BackendState
	}
	if so, err := run("serve", "status"); err == nil {
		res["serve"] = strings.Contains(string(so), strconv.Itoa(port))
	}
	return res
}
