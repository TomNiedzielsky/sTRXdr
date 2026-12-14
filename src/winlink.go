// SPDX-License-Identifier: GPL-3.0-only
//
// 2.2.0: Winlink – poczta radiowa przez otwarte programy, bez płatnego VARA:
//
//	Pat (licencja MIT, github.com/la5nta/pat) – klient Winlink (skrzynka, sesja B2F, Telnet/ARDOP),
//	ardopcf (GPL, github.com/pflarue/ardop) – modem ARDOP na karcie dźwiękowej radia (USB Audio CODEC).
//
// NIC nie jest w instalatorze: oba programy pobierane na żądanie (jeden klik) do %LOCALAPPDATA%\sTRXdr\winlink\.
// Pat i ardopcf NIE otwierają portu COM: częstotliwość i PTT idą przez mały most zgodny z rigctld (Hamlib)
// na 127.0.0.1 – przez kolejkę CAT sTRXdr i kontroler PTT (watchdog, limit czasu TX, nadawanie wyłączone domyślnie).
// Procesy startują tylko po włączeniu modułu i zawsze są zamykane przy wyłączeniu modułu i przy zamknięciu programu
// (na Windows dodatkowo w obiekcie zadania „kill on close” – nie zostają nawet po awarii sTRXdr).
package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	patVersion   = "1.1.0"
	patZipURL    = "https://github.com/la5nta/pat/releases/download/v1.1.0/pat_1.1.0_windows_i386.zip"
	patTgzLinux  = "https://github.com/la5nta/pat/releases/download/v1.1.0/pat_1.1.0_linux_amd64.tar.gz"
	ardopVersion = "1.0.4.1.3"
	ardopURL     = "https://github.com/pflarue/ardop/releases/download/1.0.4.1.3/ardopcf_amd64_Windows_64.exe"
	ardopLinux   = "https://github.com/pflarue/ardop/releases/download/1.0.4.1.3/ardopcf_amd64_Linux_64"
	wlPTTOwner   = "winlink"
	wlLogMax     = 400
)

// wlMaxKey: ramka ARDOP trwa kilka sekund – dłuższe kluczowanie z Pat/ardopcf to błąd modemu (twarde TX0).
var wlMaxKey = 30 * time.Second

// WinlinkConf: ustawienia modułu (w sTRXdr.json; hasło szyfrowane DPAPI jak hasła QRZ).
type WinlinkConf struct {
	Call    string `json:"call,omitempty"`    // pusty = znak ze Stacji
	Grid    string `json:"grid,omitempty"`    // pusty = lokator ze Stacji
	Pass    string `json:"pass,omitempty"`    // hasło Winlink
	Gateway string `json:"gateway,omitempty"` // znak bramki RMS (ARDOP)
	Freq    string `json:"freq,omitempty"`    // częstotliwość bramki w kHz (jak na liście RMS)
	Bw      int    `json:"bw,omitempty"`      // pasmo ARDOP 200/500/1000/2000 Hz
	Audio   string `json:"audio,omitempty"`   // nazwa (fragment) karty dźwiękowej radia dla ardopcf
	// 2.2.2: zapisane bramki RMS (lista rozwijana przy Połącz). Wskaźnik, bo brak pola w żądaniu = lista bez zmian
	// (zwykły „Zapisz” jej nie kasuje), a pusta lista [] = wszystkie usunięte.
	Gateways *[]WinlinkGateway `json:"gateways,omitempty"`
}

// WinlinkGateway: zapisana bramka RMS – nazwa własna, znak bramki, częstotliwość w kHz.
type WinlinkGateway struct {
	Name string `json:"name,omitempty"`
	Call string `json:"call"`
	Freq string `json:"freq"`
}

// wlFreqNorm: częstotliwość bramki – bez spacji, przecinek dziesiętny → kropka (3601,5 → 3601.5).
func wlFreqNorm(f string) string {
	return strings.ReplaceAll(strings.TrimSpace(f), ",", ".")
}

// wlGatewaysNorm: porządkuje listę bramek; pomija wpisy bez znaku lub częstotliwości, duplikaty (znak + częstotliwość) scala.
func wlGatewaysNorm(in []WinlinkGateway) []WinlinkGateway {
	out := []WinlinkGateway{}
	for _, g := range in {
		g = WinlinkGateway{strings.TrimSpace(g.Name), strings.ToUpper(strings.TrimSpace(g.Call)), wlFreqNorm(g.Freq)}
		if g.Call == "" || g.Freq == "" {
			continue
		}
		dup := false
		for i := range out {
			if out[i].Call == g.Call && out[i].Freq == g.Freq {
				out[i].Name, dup = g.Name, true
			}
		}
		if !dup && len(out) < 100 {
			out = append(out, g)
		}
	}
	return out
}

// wlEff: ustawienia z wartościami domyślnymi (znak/lokator ze Stacji, karta USB Audio CODEC, 500 Hz).
func wlEff(c Config) WinlinkConf {
	w := c.Winlink
	if w.Call == "" {
		w.Call = c.Station.Call
	}
	if w.Grid == "" {
		w.Grid = c.Station.Grid
	}
	if w.Audio == "" {
		w.Audio = "USB Audio CODEC"
	}
	switch w.Bw {
	case 200, 500, 1000, 2000:
	default:
		w.Bw = 500
	}
	w.Call, w.Gateway = strings.ToUpper(strings.TrimSpace(w.Call)), strings.ToUpper(strings.TrimSpace(w.Gateway))
	return w
}

func wlDir() string { return toolsDir("winlink") }

// wlPatExe / wlArdopExe: ścieżki programów (zmienne – testy podstawiają atrapy).
var (
	wlPatExe   = func() string { return filepath.Join(wlDir(), exeName("pat")) }
	wlArdopExe = func() string { return filepath.Join(wlDir(), exeName("ardopcf")) }
)

var wlDL dlState

// wlDownload: w tle – Pat (zip z wydania, tylko pat.exe; Linux: tar.gz, plik pat) i ardopcf, jeśli brak.
func wlDownload() error {
	if runtime.GOOS != "windows" && runtime.GOOS != "linux" {
		return errors.New("pobieranie programów Winlink tylko na Windows i Linuksie")
	}
	patURL, aURL, patArc := patZipURL, ardopURL, "pat.zip"
	if runtime.GOOS == "linux" {
		patURL, aURL, patArc = patTgzLinux, ardopLinux, "pat.tar.gz"
	}
	if !wlDL.begin() {
		return errors.New("pobieranie już trwa")
	}
	go func() {
		err := func() error {
			if err := os.MkdirAll(wlDir(), 0o755); err != nil {
				return err
			}
			if !fileOK(wlPatExe(), 1<<20) {
				zp := filepath.Join(wlDir(), patArc)
				if err := fetchTo(&wlDL, patURL, zp, "Pat "+patVersion); err != nil {
					return err
				}
				_, err := archivePick(zp, wlDir(), func(n string) bool { return n == exeName("pat") })
				os.Remove(zp)
				if err != nil {
					return err
				}
				if !fileOK(wlPatExe(), 1<<20) {
					return errors.New("w archiwum Pat nie ma " + exeName("pat"))
				}
			}
			if !fileOK(wlArdopExe(), 100<<10) {
				if err := fetchTo(&wlDL, aURL, wlArdopExe(), "ardopcf "+ardopVersion); err != nil {
					return err
				}
			}
			os.Chmod(wlPatExe(), 0o755) // Linux: pobrane pliki muszą być wykonywalne
			os.Chmod(wlArdopExe(), 0o755)
			return nil
		}()
		wlDL.finish("WINLINK", err)
		if err == nil {
			wlLogf("pobrano Pat %s i ardopcf %s do %s", patVersion, ardopVersion, wlDir())
		}
	}()
	return nil
}

// ---------- dziennik sesji (Pat, ardopcf, most rigctld) ----------

var wlLog struct {
	sync.Mutex
	n     int // numer ostatniej linii
	lines []string
}

func wlLogf(f string, a ...any) {
	s := time.Now().Format("15:04:05") + " " + fmt.Sprintf(f, a...)
	wlLog.Lock()
	wlLog.n++
	wlLog.lines = append(wlLog.lines, s)
	if len(wlLog.lines) > wlLogMax {
		wlLog.lines = wlLog.lines[len(wlLog.lines)-wlLogMax:]
	}
	wlLog.Unlock()
	log.Printf("WINLINK: %s", s[9:])
}

// wlLogSince: linie po numerze since i numer ostatniej.
func wlLogSince(since int) ([]string, int) {
	wlLog.Lock()
	defer wlLog.Unlock()
	k := wlLog.n - since
	if k < 0 || k > len(wlLog.lines) {
		k = len(wlLog.lines)
	}
	return append([]string(nil), wlLog.lines[len(wlLog.lines)-k:]...), wlLog.n
}

// ---------- most rigctld (Hamlib NET, tylko 127.0.0.1) ----------

type rigBridge struct {
	ln    net.Listener
	mu    sync.Mutex
	keyed bool
	since time.Time
	stop  chan struct{}
	wg    sync.WaitGroup
}

func startRigBridge() (*rigBridge, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	b := &rigBridge{ln: ln, stop: make(chan struct{})}
	b.wg.Add(1)
	go func() {
		defer b.wg.Done()
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			b.wg.Add(1)
			go func() { defer b.wg.Done(); b.serve(c) }()
		}
	}()
	return b, nil
}

func (b *rigBridge) port() int { return b.ln.Addr().(*net.TCPAddr).Port }

// close: koniec mostu – PTT zawsze puszczone.
func (b *rigBridge) close() {
	select {
	case <-b.stop:
	default:
		close(b.stop)
	}
	b.ln.Close()
	b.setPTT(false, "koniec mostu Winlink")
}

func (b *rigBridge) serve(c net.Conn) {
	defer c.Close()
	defer b.setPTT(false, "rozłączenie Pat") // zerwane połączenie = puść PTT
	go func() { <-b.stop; c.Close() }()
	sc := bufio.NewScanner(c)
	for sc.Scan() {
		resp, quit := b.exec(sc.Text())
		if quit {
			return
		}
		if _, err := io.WriteString(c, resp+"\n"); err != nil {
			return
		}
	}
}

const rprtOK, rprtErr, rprtNI = "RPRT 0", "RPRT -9", "RPRT -11"

// rigAlias: długie nazwy poleceń rigctld → krótkie.
var rigAlias = map[string]string{"\\get_freq": "f", "\\set_freq": "F", "\\get_mode": "m", "\\set_mode": "M",
	"\\get_ptt": "t", "\\set_ptt": "T", "\\get_vfo": "v", "\\set_vfo": "V"}

// exec: jedno polecenie rigctld → odpowiedź (Pat czyta jedną linię na polecenie).
func (b *rigBridge) exec(line string) (string, bool) {
	f := strings.Fields(strings.TrimSpace(line))
	if len(f) == 0 {
		return rprtNI, false
	}
	cmd := f[0]
	if a, ok := rigAlias[cmd]; ok {
		cmd = a
	}
	arg := func(i int) string {
		if len(f) > i {
			return f[i]
		}
		return ""
	}
	switch cmd {
	case "q", "Q", "\\quit":
		return "", true
	case "f":
		r := curRig()
		if r == nil {
			return rprtErr, false
		}
		return strconv.FormatUint(uint64(r.State().FA), 10), false
	case "F":
		hz, err := strconv.ParseFloat(arg(1), 64)
		r := curRig()
		if err != nil || hz < 30e3 || hz > 75e6 || r == nil {
			return rprtErr, false
		}
		if err := r.Tune(uint32(hz + 0.5)); err != nil {
			wlLogf("most: QSY %.0f Hz odrzucone: %v", hz, err)
			return rprtErr, false
		}
		wlLogf("most: QSY %.3f kHz", hz/1e3)
		return rprtOK, false
	case "m":
		return "PKTUSB\n3000", false // moduł trzyma radio w DATA-U (Hamlib: PKTUSB)
	case "M", "V":
		return rprtOK, false // emisję i VFO ustawia moduł (ModeEnter) – zmian z Pat nie przyjmujemy
	case "v":
		return "VFOA", false
	case "t":
		if b.pttOn() {
			return "1", false
		}
		return "0", false
	case "T":
		on := arg(1) != "" && arg(1) != "0"
		if err := b.setPTT(on, "Pat/ARDOP"); err != nil {
			wlLogf("most: PTT odrzucone: %v", err)
			return rprtErr, false
		}
		return rprtOK, false
	case "\\chk_vfo":
		return "0", false
	case "\\dump_state":
		// minimalny stan (protokół 0, model 2 = NET rigctl) – zakres 30 kHz–75 MHz, PKTUSB
		return "0\n2\n2\n30000.000000 75000000.000000 0x400 -1 -1 0x10000003 0x3\n0 0 0 0 0 0 0\n" +
			"30000.000000 75000000.000000 0x400 5000 100000 0x10000003 0x3\n0 0 0 0 0 0 0\n0x400 1\n0 0\n0x400 3000\n0 0\n" +
			"0\n0\n0\n0\n\n\n0x0\n0x0\n0x0\n0x0\n0x0\n0x0", false
	case "dump_caps", "\\dump_caps":
		return rprtOK, false // Pat: test połączenia (czyta jedną linię)
	}
	return rprtNI, false
}

func (b *rigBridge) pttOn() bool {
	b.mu.Lock()
	k := b.keyed
	b.mu.Unlock()
	s := ptt.State()
	return k && s.On && s.Owner == wlPTTOwner
}

// setPTT: kluczowanie przez kontroler PTT sTRXdr (te same zasady co FT8/PSK: nadawanie włączone w Ustawieniach,
// watchdog, limit czasu). Most sam podtrzymuje „beat”, dopóki Pat trzyma PTT – najdłużej wlMaxKey.
func (b *rigBridge) setPTT(on bool, why string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if !on {
		if b.keyed {
			b.keyed = false
			ptt.Release(wlPTTOwner, why)
		}
		return nil
	}
	select {
	case <-b.stop:
		return errors.New("Winlink wyłączony")
	default:
	}
	if err := ptt.Press(wlPTTOwner, "keyer"); err != nil {
		return err
	}
	if b.keyed {
		return nil
	}
	b.keyed, b.since = true, time.Now()
	go b.hold(b.since)
	return nil
}

// hold: beat co 150 ms dla jednej sesji TX; koniec przy TX0, zatrzymaniu mostu albo po wlMaxKey (twarde TX0).
func (b *rigBridge) hold(since time.Time) {
	t := time.NewTicker(150 * time.Millisecond)
	defer t.Stop()
	for {
		select {
		case <-b.stop:
			b.setPTT(false, "koniec mostu Winlink")
			return
		case <-t.C:
		}
		b.mu.Lock()
		same := b.keyed && b.since.Equal(since)
		b.mu.Unlock()
		if !same {
			return
		}
		if time.Since(since) > wlMaxKey {
			wlLogf("most: PTT dłużej niż %v – wyłączam nadawanie", wlMaxKey)
			b.setPTT(false, "Winlink: limit kluczowania")
			return
		}
		ptt.Beat(wlPTTOwner)
	}
}

// ---------- konfiguracja Pat ----------

// patConfig: config.json dla Pat – znak, hasło, lokator, ARDOP (port TNC, most rigctld, PTT przez most), HTTP tylko lokalnie.
func patConfig(w WinlinkConf, httpAddr string, ardopPort, rigPort int) map[string]any {
	return map[string]any{
		"mycall":                   w.Call,
		"secure_login_password":    w.Pass,
		"locator":                  w.Grid,
		"http_addr":                httpAddr,
		"auxiliary_addresses":      []any{},
		"service_codes":            []string{"PUBLIC"},
		"auto_download_size_limit": -1,
		"motd":                     []string{"sTRXdr + Pat (getpat.io)"},
		"connect_aliases":          map[string]string{"telnet": "telnet://{mycall}:CMSTelnet@cms.winlink.org:8772/wl2k"},
		"listen":                   []string{},
		"hamlib_rigs":              map[string]any{"strxdr": map[string]string{"network": "tcp", "address": "127.0.0.1:" + strconv.Itoa(rigPort), "VFO": ""}},
		"ardop": map[string]any{"addr": "127.0.0.1:" + strconv.Itoa(ardopPort), "arq_bandwidth": map[string]any{"Forced": false, "Max": w.Bw},
			"connect_requests": 10, "rig": "strxdr", "ptt_ctrl": true, "beacon_interval": 0, "cwid_enabled": true},
		"telnet":                     map[string]string{"listen_addr": "", "password": ""},
		"schedule":                   map[string]string{},
		"version_reporting_disabled": true,
	}
}

func writePatConfig(path string, m map[string]any) error {
	b, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0o600)
}

// freePort: wolny port TCP na 127.0.0.1; pair = też port+1 wolny (ardopcf: port poleceń i danych).
func freePort(pair bool) (int, error) {
	for i := 0; i < 20; i++ {
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			return 0, err
		}
		p := ln.Addr().(*net.TCPAddr).Port
		ln.Close()
		if !pair {
			return p, nil
		}
		if l2, err := net.Listen("tcp", "127.0.0.1:"+strconv.Itoa(p+1)); err == nil {
			l2.Close()
			return p, nil
		}
	}
	return 0, errors.New("brak wolnego portu")
}

// ---------- procesy ----------

var wl struct {
	sync.Mutex
	on        bool
	procs     []*exec.Cmd
	rig       *rigBridge
	patAddr   string
	ardopPort int
	gen       int      // numer uruchomienia (wlHalt zwiększa)
	dead      []string // procesy, które zakończyły się w trakcie pracy modułu (np. ardopcf bez karty dźwiękowej)
}

// wlSpawn: start procesu z wyjściem do dziennika sesji; proces w obiekcie zadania (Windows: kill on close).
func wlSpawn(tag, exe string, args ...string) (*exec.Cmd, error) {
	wl.Lock()
	gen := wl.gen
	wl.Unlock()
	markDead := func() {
		wl.Lock()
		if wl.on && wl.gen == gen {
			wl.dead = append(wl.dead, tag)
		}
		wl.Unlock()
	}
	cmd := hidden(exec.Command(exe, args...))
	cmd.Dir = wlDir()
	pr, pw := io.Pipe()
	cmd.Stdout, cmd.Stderr = pw, pw
	if err := cmd.Start(); err != nil {
		pw.Close()
		markDead()
		return nil, err
	}
	wlJobAdd(cmd.Process)
	go func() {
		sc := bufio.NewScanner(pr)
		for sc.Scan() {
			if l := strings.TrimSpace(sc.Text()); l != "" {
				wlLogf("%s: %s", tag, l)
			}
		}
	}()
	go func() {
		err := cmd.Wait()
		pw.Close()
		markDead()
		wlLogf("%s zakończony (%v)", tag, err)
	}()
	return cmd, nil
}

// wlStart: włączenie modułu – DATA-U (ModeEnter, gdy CAT połączony), most rigctld, ardopcf, Pat.
func wlStart() error {
	c := getConfig()
	w := wlEff(c)
	if w.Call == "" {
		return errors.New("brak znaku – wpisz znak (Stacja albo Winlink)")
	}
	if !fileOK(wlPatExe(), 1<<10) || !fileOK(wlArdopExe(), 1<<10) {
		return errors.New("najpierw pobierz Pat i ardopcf (przycisk Pobierz)")
	}
	wl.Lock()
	if wl.on {
		wl.Unlock()
		return nil
	}
	wl.on = true // rezerwacja – kolejne wlStart nic nie robią
	wl.Unlock()
	fail := func(err error) error { wlHalt("błąd startu"); return err }
	if cat.State().Connected || curRig() != nil {
		if err := ModeEnter("winlink"); err != nil {
			return fail(err)
		}
	}
	rb, err := startRigBridge()
	if err != nil {
		return fail(err)
	}
	ap, err := freePort(true)
	if err != nil {
		rb.close()
		return fail(err)
	}
	hp, err := freePort(false)
	if err != nil {
		rb.close()
		return fail(err)
	}
	patAddr := "127.0.0.1:" + strconv.Itoa(hp)
	wl.Lock()
	wl.rig, wl.ardopPort, wl.patAddr, wl.dead = rb, ap, patAddr, nil
	wl.Unlock()
	d := wlDir()
	cfgPath := filepath.Join(d, "pat-data", "config.json")
	if err := writePatConfig(cfgPath, patConfig(w, patAddr, ap, rb.port())); err != nil {
		return fail(err)
	}
	wlLogf("start: %s, lokator %s, ARDOP 127.0.0.1:%d (%s, %d Hz), most rigctld 127.0.0.1:%d", w.Call, w.Grid, ap, w.Audio, w.Bw, rb.port())
	audioDev := ardopAudioDev(w.Audio) // Windows: fragment nazwy wielkimi literami; Linux: urządzenie ALSA plughw:<karta>,0
	ardop, err := wlSpawn("ardopcf", wlArdopExe(), "-l", d, strconv.Itoa(ap), audioDev, audioDev)
	if err != nil {
		wlLogf("ardopcf nie wystartował: %v (Telnet działa dalej)", err)
	}
	pat, err := wlSpawn("pat", wlPatExe(), "--config", cfgPath, "--mbox", filepath.Join(d, "mailbox"),
		"--forms", filepath.Join(d, "forms"), "--log", filepath.Join(d, "pat.log"), "--event-log", filepath.Join(d, "eventlog.json"),
		"--prehooks", filepath.Join(d, "prehooks"), "http", "--addr", patAddr)
	if err != nil {
		if ardop != nil {
			ardop.Process.Kill()
		}
		return fail(fmt.Errorf("Pat nie wystartował: %v", err))
	}
	wl.Lock()
	for _, p := range []*exec.Cmd{ardop, pat} {
		if p != nil {
			wl.procs = append(wl.procs, p)
		}
	}
	wl.Unlock()
	return nil
}

// wlHalt: zatrzymanie procesów i mostu (bez przywracania radia – woła też modeExitLocked).
func wlHalt(why string) {
	wl.Lock()
	procs, rb, was := wl.procs, wl.rig, wl.on
	wl.procs, wl.rig, wl.on, wl.patAddr = nil, nil, false, ""
	wl.gen++
	wl.Unlock()
	if rb != nil {
		rb.close() // najpierw PTT off
	}
	ptt.Release(wlPTTOwner, why)
	for _, p := range procs {
		if p.Process != nil {
			p.Process.Kill()
		}
	}
	if was {
		wlLogf("stop: %s", why)
	}
}

// wlStop: wyłączenie modułu – procesy, PTT, powrót radia do ustawień sprzed modułu.
func wlStop(why string) {
	wlHalt(why)
	if getConfig().Modes.Active == "winlink" {
		ModeExit()
	}
}

func wlStatus() map[string]any {
	c := getConfig()
	w := wlEff(c)
	wl.Lock()
	on, patAddr, ap, dead := wl.on, wl.patAddr, wl.ardopPort, strings.Join(wl.dead, ", ")
	rigPort, keyed := 0, false
	if wl.rig != nil {
		rigPort, keyed = wl.rig.port(), wl.rig.pttOn()
	}
	wl.Unlock()
	pu := ""
	if patAddr != "" {
		pu = "http://" + patAddr + "/ui"
	}
	return wlDL.view(map[string]any{"pat": fileOK(wlPatExe(), 1<<10), "ardop": fileOK(wlArdopExe(), 1<<10), "dir": wlDir(),
		"patVer": patVersion, "ardopVer": ardopVersion, "on": on, "patUrl": pu, "ardopPort": ap, "dead": dead, "rigPort": rigPort,
		"tx": keyed, "mode": c.Modes.Active, "cat": cat.State().Connected,
		"conf": map[string]any{"call": w.Call, "grid": w.Grid, "gateway": w.Gateway, "freq": w.Freq, "bw": w.Bw, "audio": w.Audio, "passSet": w.Pass != "", "gateways": wlGatewaysOut(w.Gateways)}})
}

// wlGatewaysOut: lista bramek do stanu (zawsze tablica, nie null).
func wlGatewaysOut(g *[]WinlinkGateway) []WinlinkGateway {
	if g == nil {
		return []WinlinkGateway{}
	}
	return *g
}

// wlSetConf: zapis ustawień z zakładki (puste hasło = bez zmiany).
func wlSetConf(in WinlinkConf) {
	setConfig(func(c *Config) {
		p := c.Winlink.Pass
		g := c.Winlink.Gateways
		if in.Gateways != nil {
			n := wlGatewaysNorm(*in.Gateways)
			g = &n
		}
		c.Winlink = in
		c.Winlink.Gateways = g
		c.Winlink.Call, c.Winlink.Gateway = strings.ToUpper(strings.TrimSpace(in.Call)), strings.ToUpper(strings.TrimSpace(in.Gateway))
		c.Winlink.Grid, c.Winlink.Freq, c.Winlink.Audio = strings.TrimSpace(in.Grid), wlFreqNorm(in.Freq), strings.TrimSpace(in.Audio)
		if in.Pass == "" {
			c.Winlink.Pass = p
		}
	})
}

// patAPI: dozwolone ścieżki API Pat (skrzynka, połączenie, stan).
func patAPI(p string) bool {
	return strings.HasPrefix(p, "mailbox/") || p == "connect" || p == "disconnect" || p == "status"
}

// handleWinlink: /api/winlink/status | download | start | stop | conf | pat/<api Pat> – tylko z tego komputera.
func handleWinlink(w http.ResponseWriter, r *http.Request) {
	if !isLocalReq(r) {
		http.Error(w, "tylko lokalnie", http.StatusForbidden)
		return
	}
	p := strings.TrimPrefix(r.URL.Path, "/api/winlink/")
	if sub, ok := strings.CutPrefix(p, "pat/"); ok {
		wlProxy(w, r, sub)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	reply := func(err error) {
		m := wlStatus()
		if err != nil {
			m["fail"] = err.Error()
		}
		json.NewEncoder(w).Encode(m)
	}
	if p != "status" && p != "log" && r.Method != http.MethodPost {
		http.Error(w, "POST", http.StatusMethodNotAllowed)
		return
	}
	switch p {
	case "status":
		reply(nil)
	case "log":
		since, _ := strconv.Atoi(r.URL.Query().Get("since"))
		lines, n := wlLogSince(since)
		json.NewEncoder(w).Encode(map[string]any{"lines": lines, "n": n})
	case "download":
		reply(wlDownload())
	case "start":
		err := wlStart()
		wlBroadcastMode()
		reply(err)
	case "stop":
		wlStop("wyłączenie modułu Winlink")
		wlBroadcastMode()
		reply(nil)
	case "conf":
		var in WinlinkConf
		if err := json.NewDecoder(io.LimitReader(r.Body, 64<<10)).Decode(&in); err != nil {
			http.Error(w, "zły JSON", http.StatusBadRequest)
			return
		}
		wlSetConf(in)
		reply(nil)
	default:
		http.NotFound(w, r)
	}
}

// wlBroadcastMode: okna programu widzą aktywny moduł (jak po modeEnter/modeExit z WebSocket).
func wlBroadcastMode() {
	clients.Broadcast(jsonMsg(map[string]any{"type": "mode", "active": getConfig().Modes.Active}))
}

// wlProxy: przekazanie do API Pat (127.0.0.1) – przeglądarka nie łączy się z Pat bezpośrednio.
func wlProxy(w http.ResponseWriter, r *http.Request, sub string) {
	wl.Lock()
	addr := wl.patAddr
	wl.Unlock()
	if addr == "" {
		http.Error(w, "Winlink wyłączony", http.StatusServiceUnavailable)
		return
	}
	if !patAPI(sub) {
		http.NotFound(w, r)
		return
	}
	target := &url.URL{Scheme: "http", Host: addr}
	rp := &httputil.ReverseProxy{
		Rewrite: func(pr *httputil.ProxyRequest) {
			pr.SetURL(target)
			pr.Out.URL.Path, pr.Out.URL.RawPath = "/api/"+sub, ""
			pr.Out.Host = addr
			for _, h := range []string{"Origin", "Referer", "Sec-Fetch-Site", "Sec-Fetch-Mode", "Sec-Fetch-Dest", "Cookie"} {
				pr.Out.Header.Del(h) // Pat sprawdza pochodzenie żądań; to jest żądanie lokalnego programu
			}
		},
		ErrorHandler: func(w http.ResponseWriter, _ *http.Request, err error) {
			http.Error(w, "Pat nie odpowiada: "+err.Error(), http.StatusBadGateway)
		},
	}
	if sub == "connect" {
		wlLogf("połączenie: %s", r.URL.Query().Get("url"))
	}
	rp.ServeHTTP(w, r)
}
