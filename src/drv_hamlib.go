// SPDX-License-Identifier: GPL-3.0-only
//
// sTRXdr 2.2.1 (PLAN-T607 E8): opcjonalny, izolowany profil „Inne radio (Hamlib)”.
// Działa WYŁĄCZNIE po świadomym wybraniu radia "hamlib" (Ustawienia → Radio). Przy profilach natywnych
// (FT-710, FTDX101D, IC-7300) żaden kod połączenia ani proces Hamlib nie jest uruchamiany.
//
// Połączenie z rigctld (Hamlib, protokół tekstowy: man rigctld, tests/rigctl_parse.c) po TCP:
//   - lokalny rigctld uruchamiany przez sTRXdr: -m model, -r port COM, -s prędkość, -T 127.0.0.1 -t wolny port;
//     proces należy do połączenia – ginie przy rozłączeniu, zmianie radia i zamknięciu programu (hamlibPort.Close),
//     na Windows dodatkowo w obiekcie zadania KILL_ON_JOB_CLOSE (także po awarii sTRXdr),
//   - zewnętrzny, już działający rigctld pod host:port (domyślnie 127.0.0.1:4532).
//
// Komendy w trybie rozszerzonym „+”: każda odpowiedź to nagłówek „nazwa: argumenty”, wartości i „RPRT n”,
// więc odpowiedź rozpoznajemy po nagłówku (bez kolejki oczekujących, bez rozjazdu przy zgubionej ramce).
// Kanoniczne komendy FT-710 → rigctld: FA → f/F, MD0 → m/M, TX → t/T, SM0 → l STRENGTH, RM6 → l SWR, PC → l/L RFPOWER, RG0/SQ0 → l/L RF/SQL.
// Pozostałe przyciski i suwaki (NB, DNR, AMP, ATT, SPLIT…): hamlibcaps.go (co radio umie), hamlibmore.go (polecenia).
// Panel FM 10 m (OS0, CN00, CT0, EX010318): hamlibfm.go.
// Hamlib nie przesyła widma radia (Caps.Scope = "") – wodospad z SDR, sweep albo bez widma.
// rigctld dla Windows (oficjalne wydanie Hamlib, GPL/LGPL) pobierany na żądanie do %LOCALAPPDATA%\sTRXdr\hamlib\ –
// nic nie trafia do instalatora; albo rigctld ze wskazanego folderu / z PATH.
package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"go.bug.st/serial"
)

// ---------- sterownik: kanoniczne komendy ↔ protokół rigctld ----------

// RFPOWER 0–1 = ułamek mocy maksymalnej radia. Moc maksymalną (W) podaje rigctld przy połączeniu (\power2mW 1.0 na 20 m USB);
// bez odpowiedzi – 100 W. 3.1.0: dotąd zawsze 100 W, więc radio 200 W dostawało 2× więcej, niż pokazywał program.
var hamlibW atomic.Int32

func hamlibMaxW() int {
	if w := int(hamlibW.Load()); w > 0 {
		return w
	}
	return 100
}

// hamlibPowerQ: pytanie o moc maksymalną radia (wysyłane przy połączeniu, Init).
const hamlibPowerQ = "+\\power2mW 1.0 14200000 USB\n"

// hamlibNotify: komunikat dla wszystkich okien (testy podstawiają własny).
var hamlibNotify = func(code, detail string) { clients.Broadcast(toast(code, detail)) }

// hamlibModes: kod trybu CAT FT-710 (MD0x) ↔ tryb Hamlib (rig_strrmode).
var hamlibModes = map[string]string{"1": "LSB", "2": "USB", "3": "CW", "4": "FM", "5": "AM", "6": "RTTY", "7": "CWR",
	"8": "PKTLSB", "9": "RTTYR", "A": "PKTFM", "B": "FMN", "C": "PKTUSB", "D": "AMN"}

type hamlibDrv struct {
	mu    sync.Mutex
	acc   []byte
	hdr   string   // nagłówek bieżącej odpowiedzi („get_freq:”, „get_level: STRENGTH”)
	vals  []string // wartości bieżącej odpowiedzi
	extra []string // dodatkowe odpowiedzi z tej samej linii (szerokość przy emisji, SPLIT przy przesunięciu FM)
	keyed bool     // ostatnie T 1 bez T 0 (PTT z programu)
	offAt time.Time
	off   map[string]bool // poziomy (STRENGTH/SWR/RFPOWER), których radio nie ma – nie są już odpytywane
	slow  hamlibSlow      // odrzucone odczyty i pytania bez odpowiedzi (hamlibslow.go)
	fm    hamlibFM        // panel FM 10 m: przesunięcie i ton (hamlibfm.go)
	more  hamlibMore      // NB, DNR, AMP, SPLIT, WIDTH… (hamlibmore.go)
}

func (d *hamlibDrv) ID() string   { return "hamlib" }
func (d *hamlibDrv) Init() []byte { return []byte(hamlibPowerQ + hamlibCapsQ) }
func (d *hamlibDrv) Reset() {
	d.mu.Lock()
	d.acc, d.hdr, d.vals, d.keyed, d.off = nil, "", nil, false, nil
	d.fm, d.slow, d.more = hamlibFM{off: 100000}, hamlibSlow{}, hamlibMore{}
	hamlibW.Store(0)
	hamlibNow.Store(nil)
	d.mu.Unlock()
}

func (d *hamlibDrv) Caps() Caps {
	has := map[string]bool{"psk": false}
	for k := range (&ft710Drv{}).Caps().Has { // nic z funkcji specyficznych dla FT-710 – tylko VFO, emisja, PTT, moc, mierniki
		has[k] = false
	}
	c := Caps{ID: "hamlib", Model: "Hamlib", Proto: "hamlib", MaxW: hamlibMaxW(), MinW: 0, Baud: 38400, StopBits: 1,
		Bauds: []int{4800, 9600, 19200, 38400, 57600, 115200}, Att: []string{"OFF"}, Pre: []string{"OFF"}, AGC: []int{},
		Modes: "123456789ABCD", Scope: "", Has: has}
	hamlibNow.Load().apply(&c)
	return c
}

// hamlibLine: kanoniczna komenda → linia rigctld (tryb rozszerzony „+”); false = brak odpowiednika.
func hamlibLine(cmd string) (string, bool) {
	b := cmdBody(cmd)
	switch {
	case b == "FA":
		return "+f", true
	case b == "MD0":
		return "+m", true
	case b == "TX":
		return "+t", true
	case b == "TX0":
		return "+T 0", true
	case b == "TX1":
		return "+T 1", true
	case b == "SM0":
		return "+l STRENGTH", true
	case b == "RM6":
		return "+l SWR", true
	case b == "PC":
		return "+l RFPOWER", true
	case b == "RG0": // 3.2.0: RF GAIN i SQL – poziomy rigctld RF / SQL 0–1 (kanon FT-710: RG 0–255, SQ 0–100)
		return "+l RF", true
	case b == "SQ0":
		return "+l SQL", true
	case b == "AG0": // 3.2.0: głośność radia – poziom rigctld AF 0–1 (kanon AG0 000–255)
		return "+l AF", true
	case strings.HasPrefix(b, "AG0") && len(b) == 6 && isDigits(b[3:]):
		return fmt.Sprintf("+L AF %.3f", float64(min(atoiDef(b[3:], 0), 255))/255), true
	case strings.HasPrefix(b, "RG0") && len(b) == 6 && isDigits(b[3:]):
		return fmt.Sprintf("+L RF %.3f", float64(min(atoiDef(b[3:], 0), 255))/255), true
	case strings.HasPrefix(b, "SQ0") && len(b) == 6 && isDigits(b[3:]):
		return fmt.Sprintf("+L SQL %.3f", float64(min(atoiDef(b[3:], 0), 100))/100), true
	case strings.HasPrefix(b, "FA") && len(b) == 11 && isDigits(b[2:]):
		hz, _ := strconv.ParseUint(b[2:], 10, 32)
		return fmt.Sprintf("+F %d", hz), true
	case strings.HasPrefix(b, "MD0") && len(b) == 4:
		if m, ok := hamlibModes[b[3:]]; ok {
			return "+M " + m + " 0", true // passband 0 = szerokość domyślna radia dla emisji
		}
	case strings.HasPrefix(b, "PC") && len(b) == 5 && isDigits(b[2:]):
		if w, mx := atoiDef(b[2:], 0), hamlibMaxW(); w <= mx { // ponad moc radia – odmowa (jak dotąd)
			return fmt.Sprintf("+L RFPOWER %.3f", float64(w)/float64(mx)), true
		}
	}
	return "", false
}

func (d *hamlibDrv) Supports(cmd string) bool {
	if hamlibFMCmd(cmdBody(cmd)) {
		return true
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	_, ok := d.lines(cmd)
	return ok
}

// lines (pod d.mu): polecenie → linie rigctld; false = radio tego nie ma albo odrzuciło już taki odczyt.
func (d *hamlibDrv) lines(cmd string) (string, bool) {
	f := hamlibNow.Load()
	l, ok := hamlibLine(cmd)
	if !ok {
		l, ok = d.more.line(cmdBody(cmd), f)
	} else if n := strings.Fields(l); f != nil && len(n) > 1 && (n[1] == "AF" || n[1] == "RF" || n[1] == "SQL") {
		ok = f.lv[n[1]]
	}
	for _, x := range strings.Split(l, "\n") {
		ok = ok && !d.off[hamlibReadKey(x)]
	}
	return l, ok
}

// hamlibReadKey: odczyt („+l AF”, „+u NB”, „+i”) → nazwa na liście odczytów wyłączonych ("" = nie odczyt).
func hamlibReadKey(l string) string {
	switch {
	case strings.HasPrefix(l, "+l "):
		return l[3:]
	case strings.HasPrefix(l, "+u "):
		return "func " + l[3:]
	case l == "+i":
		return "split_freq"
	case l == "+j":
		return "rit"
	}
	return ""
}

func (d *hamlibDrv) Encode(cmd string) ([]byte, error) {
	b := cmdBody(cmd)
	if hamlibFMCmd(b) {
		d.mu.Lock()
		defer d.mu.Unlock()
		l, err := d.fm.encode(b)
		d.slow.sent(strings.Count(l, "\n"))
		return []byte(l), err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	l, ok := d.lines(cmd)
	if !ok {
		return nil, errUnsupported
	}
	if strings.HasPrefix(b, "FA") && len(b) == 11 {
		d.fm.setFA(uint32(atoiDef(b[2:], 0)))
	}
	if s := d.more.sent(b, l, &d.fm); s != "" {
		d.fm.local = append(d.fm.local, s)
	}
	switch b {
	case "TX1":
		d.keyed = true
	case "TX0":
		d.keyed, d.offAt = false, time.Now()
	}
	if l == "" { // tylko zapamiętane w programie
		return nil, nil
	}
	d.slow.sent(1 + strings.Count(l, "\n"))
	return []byte(l + "\n"), nil
}

// Decode: linie rigctld → kanoniczne odpowiedzi. emit poza blokadą (handle bierze blokadę Cat, a Cat pod swoją
// blokadą woła Encode – inaczej zakleszczenie).
func (d *hamlibDrv) Decode(in []byte, emit func(string)) {
	var out []string
	d.mu.Lock()
	out, d.fm.local = d.fm.local, nil
	d.acc = append(d.acc, in...)
	for {
		i := bytes.IndexByte(d.acc, '\n')
		if i < 0 {
			break
		}
		l := strings.TrimSpace(string(d.acc[:i]))
		d.acc = d.acc[i+1:]
		if s := d.line(l); s != "" {
			out = append(out, s)
		}
		out, d.extra = append(out, d.extra...), nil
	}
	if len(d.acc) > 4096 { // śmieci bez końca linii
		d.acc = nil
	}
	d.mu.Unlock()
	for _, s := range out {
		emit(s)
	}
}

// line: jedna linia odpowiedzi (pod d.mu); kanoniczna odpowiedź po „RPRT 0”.
func (d *hamlibDrv) line(l string) string {
	if l == "" {
		return ""
	}
	if v, end, ok := splitRaw(d.hdr, l); ok {
		d.vals, l = append(d.vals, v), end
	}
	if strings.HasPrefix(l, "RPRT") {
		code := atoiDef(strings.TrimSpace(l[4:]), -1)
		hdr, vals := d.hdr, d.vals
		d.hdr, d.vals = "", nil
		d.answered(hdr, code)
		if strings.HasPrefix(hdr, "send_cmd:") {
			full := 0
			if f := hamlibNow.Load(); f != nil {
				full = f.alcMax
			}
			return d.more.gotRaw(vals, code, full)
		}
		if code != 0 {
			d.refused(hdr, code)
			if s, ok := d.fm.fail(hdr, code); ok {
				return s
			}
			d.fail(hdr, code)
			return ""
		}
		if hdr == "dump_caps:" {
			d.gotCaps(vals)
			return ""
		}
		if strings.HasPrefix(hdr, "power2mW:") { // moc maksymalna radia w mW (1–2000 W, inaczej zostaje 100 W)
			if len(vals) > 0 {
				if mw, err := strconv.ParseFloat(vals[0], 64); err == nil && mw >= 1000 && mw <= 2e6 {
					hamlibW.Store(int32(mw/1000 + 0.5))
					log.Printf("Hamlib: moc maksymalna radia %d W", hamlibMaxW())
				}
			}
			return ""
		}
		more, ok := d.more.answer(hdr, vals, hamlibNow.Load(), d.fm.fa)
		d.extra = append(d.extra, more...)
		if ok {
			return ""
		}
		if s, ok := d.fm.answer(hdr, vals); ok {
			return s
		}
		s := hamlibAnswer(hdr, vals, d.keyed || time.Since(d.offAt) < 3*time.Second)
		if strings.HasPrefix(s, "FA") {
			d.fm.readFA(uint32(atoiDef(s[2:], 0)))
			d.more.sawFA(uint32(atoiDef(s[2:], 0)))
		}
		return s
	}
	if d.hdr == "" {
		d.hdr = l
		return ""
	}
	if i := strings.LastIndex(l, ": "); i >= 0 && d.hdr != "dump_caps:" {
		l = l[i+2:]
	}
	d.vals = append(d.vals, strings.TrimSpace(l))
	return ""
}

// fail: błąd RPRT. Poziom, którego radio/rigctld nie ma (-1 EINVAL, -4 ENIMPL, -11 ENAVAIL), jest zapamiętany
// i dalej nie odpytywany – jeden wpis w dzienniku zamiast zalewania logu co odczyt.
func (d *hamlibDrv) fail(hdr string, code int) {
	if strings.HasPrefix(hdr, "set_ptt: 1") { // radio odrzuciło nadawanie – użytkownik musi wiedzieć, czemu nie nadaje
		log.Printf("Hamlib: radio odrzuciło PTT (RPRT %d)", code)
		go hamlibNotify("hl_ptt_err", strconv.Itoa(code))
		return
	}
	lv := hamlibAnsKey(hdr)
	if lv == "" || (code != -1 && code != -4 && code != -11) {
		diagf("Hamlib: %s → RPRT %d", hdr, code)
		return
	}
	if d.off == nil {
		d.off = map[string]bool{}
	}
	if !d.off[lv] {
		d.off[lv] = true
		log.Printf("Hamlib: radio nie podaje %s (RPRT %d) – pomijam ten odczyt", lv, code)
	}
}

// hamlibAnswer: odpowiedź rigctld → kanoniczna odpowiedź FT-710 ("" = nic do zgłoszenia).
// ours: PTT włączone przez program (TX1) albo przed chwilą wyłączone; PTT radia bez programu = TX2.
func hamlibAnswer(hdr string, v []string, ours bool) string {
	if len(v) == 0 {
		return ""
	}
	name, arg, _ := strings.Cut(hdr, ":")
	arg = strings.TrimSpace(arg)
	switch name {
	case "get_freq":
		hz, err := strconv.ParseFloat(v[0], 64)
		if err != nil || hz < 0 || hz > 999999999 {
			return ""
		}
		return fmt.Sprintf("FA%09d", int64(hz+0.5))
	case "get_mode":
		for k, m := range hamlibModes {
			if m == v[0] {
				return "MD0" + k
			}
		}
	case "get_ptt":
		switch {
		case v[0] == "0":
			return "TX0"
		case ours:
			return "TX1"
		default:
			return "TX2"
		}
	case "get_level":
		f, err := strconv.ParseFloat(v[0], 64)
		if err != nil {
			return ""
		}
		switch arg {
		case "STRENGTH":
			return fmt.Sprintf("SM0%03d", hamlibSmeter(f))
		case "SWR":
			return fmt.Sprintf("RM6%03d", hamlibSWRRaw(f))
		case "RFPOWER":
			return fmt.Sprintf("PC%03d", int(f*float64(hamlibMaxW())+0.5))
		case "AF":
			return fmt.Sprintf("AG0%03d", clamp255(f*255))
		case "RF":
			return fmt.Sprintf("RG0%03d", clamp255(f*255))
		case "SQL":
			return fmt.Sprintf("SQ0%03d", min(max(int(f*100+0.5), 0), 100))
		}
	}
	return ""
}

// hamlibSmeter: STRENGTH (dB względem S9: S0 = -54, S9 = 0, S9+60 = 60) → skala SM FT-710 (S9 = 130, S9+60 = 255).
func hamlibSmeter(db float64) int {
	return clamp255(interp(db, [][2]float64{{-54, 0}, {0, 130}, {60, 255}}))
}

// hamlibSWRRaw: SWR (1,0…) → skala RM6 FT-710 (odwrotność swrScale ze swr.go); < 1 = brak odczytu → 0.
func hamlibSWRRaw(swr float64) int {
	if swr < 1 {
		return 0
	}
	inv := make([][2]float64, len(swrScale))
	for i, p := range swrScale {
		inv[i] = [2]float64{p[1], p[0]}
	}
	return clamp255(interp(swr, inv))
}

// ---------- połączenie: TCP z rigctld w miejscu portu COM ----------

// hamlibPort: gniazdo TCP rigctld widziane przez Cat jak port szeregowy (linie modemu bez znaczenia).
// Close zamyka gniazdo i ubija rigctld uruchomiony przez sTRXdr – jedno miejsce sprzątania dla wszystkich ścieżek.
type hamlibPort struct {
	conn   net.Conn
	cmd    *exec.Cmd     // nil = zewnętrzny rigctld (nie nasz – nie ubijamy)
	done   chan struct{} // zamknięty po zakończeniu procesu
	mu     sync.Mutex
	rto    time.Duration
	pttAny bool // program wysłał kiedyś T – przy zamykaniu najpierw T 0
	once   sync.Once
}

func (p *hamlibPort) Read(b []byte) (int, error) {
	p.mu.Lock()
	rto := p.rto
	p.mu.Unlock()
	p.conn.SetReadDeadline(time.Now().Add(rto))
	n, err := p.conn.Read(b)
	var ne net.Error
	if errors.As(err, &ne) && ne.Timeout() {
		return n, nil // jak port szeregowy z limitem czasu: brak danych = 0 bajtów bez błędu
	}
	return n, err
}

func (p *hamlibPort) Write(b []byte) (int, error) {
	if bytes.Contains(b, []byte("+T ")) {
		p.mu.Lock()
		p.pttAny = true
		p.mu.Unlock()
	}
	p.conn.SetWriteDeadline(time.Now().Add(2 * time.Second))
	return p.conn.Write(b)
}

// Close: bezpieczeństwo – jeśli program kiedykolwiek kluczował, T 0 i chwila na wykonanie przed zamknięciem
// (radio z CAT PTT po ubiciu rigctld potrafi zostać w nadawaniu); potem gniazdo i proces.
func (p *hamlibPort) Close() error {
	var err error
	p.once.Do(func() {
		p.mu.Lock()
		ptt := p.pttAny
		p.mu.Unlock()
		if ptt {
			p.conn.SetWriteDeadline(time.Now().Add(time.Second))
			p.conn.Write([]byte("+T 0\n"))
			time.Sleep(400 * time.Millisecond)
		}
		err = p.conn.Close()
		hamlibKill(p.cmd, p.done)
	})
	return err
}

func (p *hamlibPort) SetReadTimeout(t time.Duration) error {
	p.mu.Lock()
	p.rto = t
	p.mu.Unlock()
	return nil
}
func (p *hamlibPort) SetMode(*serial.Mode) error { return nil }
func (p *hamlibPort) Drain() error               { return nil }
func (p *hamlibPort) ResetInputBuffer() error    { return nil }
func (p *hamlibPort) ResetOutputBuffer() error   { return nil }
func (p *hamlibPort) SetDTR(bool) error          { return nil }
func (p *hamlibPort) SetRTS(bool) error          { return nil }
func (p *hamlibPort) Break(time.Duration) error  { return nil }
func (p *hamlibPort) GetModemStatusBits() (*serial.ModemStatusBits, error) {
	return &serial.ModemStatusBits{}, nil
}

// hamlibKill: ubicie własnego rigctld i czekanie na koniec procesu (zero wiszących procesów).
func hamlibKill(cmd *exec.Cmd, done chan struct{}) {
	if cmd == nil || cmd.Process == nil {
		return
	}
	cmd.Process.Kill()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		log.Printf("Hamlib: rigctld (PID %d) nie zakończył się w 3 s", cmd.Process.Pid)
		return
	}
	log.Printf("Hamlib: rigctld (PID %d) zatrzymany", cmd.Process.Pid)
}

// hamlibCmd: tworzenie procesu rigctld (testy podstawiają fałszywy rigctld).
var hamlibCmd = exec.Command

func hamlibExeName() string { return exeName("rigctld") }

// hamlibExe: rigctld ze wskazanego folderu, z pobranego Hamlib (%LOCALAPPDATA%\sTRXdr\hamlib) albo z PATH; "" = brak.
func hamlibExe(dir string) string {
	for _, d := range []string{dir, toolsDir("hamlib")} {
		if p := filepath.Join(d, hamlibExeName()); d != "" && fileOK(p, 1) {
			return p
		}
	}
	if p, err := exec.LookPath("rigctld"); err == nil {
		return p
	}
	return ""
}

// hamlibArgs: argumenty lokalnego rigctld (man rigctld: -m, -r, -s, -T, -t; PTT linią RTS/DTR: hamlibptt.go).
func hamlibArgs(h HamlibConf, port int) []string {
	a := []string{"-m", strconv.Itoa(h.Model)}
	if h.Port != "" {
		a = append(a, "-r", h.Port)
	}
	if h.Baud > 0 {
		a = append(a, "-s", strconv.Itoa(h.Baud))
	}
	a = append(a, hamlibPTTArgs(h)...)
	return append(a, "-T", "127.0.0.1", "-t", strconv.Itoa(port))
}

// tailBuf: ostatnie bajty wyjścia procesu (komunikat błędu rigctld dla użytkownika).
type tailBuf struct {
	mu sync.Mutex
	b  []byte
}

func (t *tailBuf) Write(p []byte) (int, error) {
	t.mu.Lock()
	t.b = append(t.b, p...)
	if len(t.b) > 2048 {
		t.b = t.b[len(t.b)-2048:]
	}
	t.mu.Unlock()
	return len(p), nil
}

func (t *tailBuf) last() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	s := strings.TrimSpace(string(t.b))
	if i := strings.LastIndexByte(s, '\n'); i >= 0 {
		s = strings.TrimSpace(s[i+1:])
	}
	return s
}

// hamlibDial: połączenie z rigctld wg ustawień (zewnętrzny albo własny proces na wolnym porcie 127.0.0.1).
func hamlibDial(h HamlibConf) (*hamlibPort, string, error) {
	if h.Mode == "external" {
		addr := net.JoinHostPort(h.Host, strconv.Itoa(h.TCPPort))
		if catSrvIsSelf(h.Host, h.TCPPort) { // 3.2.0: to port serwera CAT sTRXdr, nie rigctld
			return nil, "rigctld " + addr, fmt.Errorf("rigctld %s: to port serwera CAT sTRXdr – zmień port / this is the sTRXdr CAT server port – change the port", addr)
		}
		c, err := net.DialTimeout("tcp", addr, 3*time.Second)
		if err != nil {
			return nil, "rigctld " + addr, fmt.Errorf("rigctld %s: brak połączenia / no connection (%v)", addr, err)
		}
		return &hamlibPort{conn: c, rto: 100 * time.Millisecond}, "rigctld " + addr, nil
	}
	if h.Model <= 0 {
		return nil, "rigctld", errors.New("Hamlib: wybierz model radia w Ustawienia → Radio / Hamlib: choose the radio model in Settings → Radio")
	}
	if err := hamlibPTTCheck(h); err != nil {
		return nil, "rigctld", err
	}
	exe := hamlibExe(h.Dir)
	if exe == "" {
		return nil, "rigctld", errors.New("Hamlib: brak rigctld – kliknij „Pobierz Hamlib” w Ustawienia → Radio / Hamlib: rigctld not found – click “Download Hamlib” in Settings → Radio")
	}
	port, err := freePort(false)
	if err != nil {
		return nil, "rigctld", err
	}
	cmd := hidden(hamlibCmd(exe, hamlibArgs(h, port)...))
	cmd.Dir = filepath.Dir(exe) // biblioteki DLL Hamlib obok rigctld.exe
	tail := &tailBuf{}
	cmd.Stdout, cmd.Stderr = tail, tail
	if err := cmd.Start(); err != nil {
		return nil, "rigctld", fmt.Errorf("rigctld: %v", err)
	}
	wlJobAdd(cmd.Process) // Windows: rigctld ginie razem z sTRXdr (także po awarii)
	done := make(chan struct{})
	go func() { cmd.Wait(); close(done) }()
	hamlibPTTGuard(h, cmd.Process.Pid, done)
	addr := "127.0.0.1:" + strconv.Itoa(port)
	label := fmt.Sprintf("rigctld -m %d %s", h.Model, h.Port)
	log.Printf("Hamlib: uruchomiono %s %s (PID %d)", exe, strings.Join(hamlibArgs(h, port), " "), cmd.Process.Pid)
	deadline := time.Now().Add(8 * time.Second)
	for {
		if c, err := net.DialTimeout("tcp", addr, 500*time.Millisecond); err == nil {
			return &hamlibPort{conn: c, cmd: cmd, done: done, rto: 100 * time.Millisecond}, label, nil
		}
		select {
		case <-done:
			return nil, label, fmt.Errorf("rigctld zakończył pracę / rigctld exited: %s", tail.last())
		default:
		}
		if time.Now().After(deadline) {
			hamlibKill(cmd, done)
			return nil, label, fmt.Errorf("rigctld nie odpowiada na %s / rigctld does not answer: %s", addr, tail.last())
		}
		time.Sleep(150 * time.Millisecond)
	}
}

// ---------- pobieranie Hamlib na żądanie i lista modeli ----------

const (
	hamlibVer       = "4.7.2"
	hamlibZipURL    = "https://github.com/Hamlib/Hamlib/releases/download/4.7.2/hamlib-w64-4.7.2.zip"
	hamlibZipSHA256 = "8553bc6c5c6032e8debf99c017e98f58fed7e07e7c25d04815dc3e8bbe3304c7" // SHA256SUM-w64-4.7.2 z wydania
)

var hlState struct {
	dlState
	mu     sync.Mutex
	models []hamlibModel
	from   string // rigctld, z którego jest lista
}

type hamlibModel struct {
	N     int    `json:"n"`
	Mfg   string `json:"mfg"`
	Model string `json:"model"`
}

func hamlibStatus() map[string]any {
	exe := hamlibExe(getConfig().Radio.Hamlib.Dir)
	return hlState.view(map[string]any{"bin": exe != "", "path": exe, "dir": toolsDir("hamlib"), "ver": hamlibVer, "win": runtime.GOOS == "windows"})
}

func fileSHA256(p string) (string, error) {
	f, err := os.Open(p)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// hamlibDownload: oficjalne archiwum Hamlib dla Windows → rigctld.exe + DLL do %LOCALAPPDATA%sTRXdrhamlib (w tle).
func hamlibDownload() error {
	if runtime.GOOS != "windows" {
		return errors.New("Hamlib: pobieranie tylko na Windows – zainstaluj rigctld z pakietów systemu / download is Windows-only – install rigctld from system packages")
	}
	if !hlState.begin() {
		return nil // już trwa
	}
	go func() {
		err := func() error {
			dir := toolsDir("hamlib")
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return err
			}
			zp := filepath.Join(dir, "hamlib.zip")
			defer os.Remove(zp)
			if err := fetchTo(&hlState.dlState, hamlibZipURL, zp, "Hamlib "+hamlibVer); err != nil {
				return err
			}
			if sum, err := fileSHA256(zp); err != nil || sum != hamlibZipSHA256 {
				return fmt.Errorf("Hamlib: zła suma kontrolna archiwum / bad archive checksum (%s)", sum)
			}
			if _, err := unzipPick(zp, dir, func(n string) bool { return n == "rigctld.exe" || strings.HasSuffix(n, ".dll") }); err != nil {
				return err
			}
			if !fileOK(filepath.Join(dir, "rigctld.exe"), 100<<10) {
				return errors.New("w archiwum Hamlib nie ma rigctld.exe")
			}
			log.Printf("Hamlib %s: rigctld w %s", hamlibVer, dir)
			return nil
		}()
		hlState.finish("HAMLIB", err)
	}()
	return nil
}

// parseRigList: wynik „rigctld -l” (kolumny wg nagłówka: Rig #, Mfg, Model, Version …) → lista modeli.
func parseRigList(out string) []hamlibModel {
	var res []hamlibModel
	cMfg, cModel, cVer := -1, -1, -1
	cut := func(s string, a, b int) string {
		if a >= len(s) {
			return ""
		}
		if b > len(s) {
			b = len(s)
		}
		return strings.TrimSpace(s[a:b])
	}
	for _, ln := range strings.Split(out, "\n") {
		ln = strings.TrimRight(ln, "\r")
		if cMfg < 0 {
			if strings.Contains(ln, "Rig #") && strings.Contains(ln, "Mfg") {
				cMfg, cModel, cVer = strings.Index(ln, "Mfg"), strings.Index(ln, "Model"), strings.Index(ln, "Version")
				if cModel < cMfg || cVer < cModel {
					cMfg = -1
				}
			}
			continue
		}
		f := strings.Fields(ln)
		if len(f) == 0 {
			continue
		}
		n, err := strconv.Atoi(f[0])
		if err != nil || n <= 0 {
			continue
		}
		res = append(res, hamlibModel{N: n, Mfg: cut(ln, cMfg, cModel), Model: cut(ln, cModel, cVer)})
	}
	return res
}

// hamlibList: modele z „rigctld -l” (krótki proces z limitem czasu; wynik zapamiętany dla danego rigctld).
func hamlibList() ([]hamlibModel, error) {
	exe := hamlibExe(getConfig().Radio.Hamlib.Dir)
	if exe == "" {
		return nil, errors.New("brak rigctld")
	}
	hlState.mu.Lock()
	defer hlState.mu.Unlock()
	if hlState.from == exe && len(hlState.models) > 0 {
		return hlState.models, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	c := hidden(exec.CommandContext(ctx, exe, "-l"))
	c.Dir = filepath.Dir(exe)
	out, err := c.Output()
	m := parseRigList(string(out))
	if len(m) == 0 {
		return nil, fmt.Errorf("rigctld -l: %v", err)
	}
	hlState.models, hlState.from = m, exe
	return m, nil
}

// handleHamlib: /api/hamlib/status | download | list – tylko z tego komputera.
func handleHamlib(w http.ResponseWriter, r *http.Request) {
	if !isLocalReq(r) {
		http.Error(w, "tylko lokalnie", http.StatusForbidden)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	enc := json.NewEncoder(w)
	switch strings.TrimPrefix(r.URL.Path, "/api/hamlib/") {
	case "status":
		enc.Encode(hamlibStatus())
	case "download":
		if r.Method != http.MethodPost {
			http.Error(w, "POST", http.StatusMethodNotAllowed)
			return
		}
		if err := hamlibDownload(); err != nil {
			enc.Encode(map[string]any{"err": err.Error()})
			return
		}
		enc.Encode(hamlibStatus())
	case "list":
		m, err := hamlibList()
		if err != nil {
			enc.Encode(map[string]any{"err": err.Error()})
			return
		}
		enc.Encode(map[string]any{"models": m})
	default:
		http.NotFound(w, r)
	}
}
