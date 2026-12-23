// SPDX-License-Identifier: GPL-3.0-only
//
// Rotor (prośba Tomka 23.12.2026): sterowanie anteną obrotową przez rotctld z pakietu Hamlib (TCP, domyślnie 127.0.0.1:4533;
// man rotctld: p = położenie, P az el = obrót, S = stop, odpowiedź „RPRT 0” = przyjęte).
// Zasady bezpieczeństwa (program rusza prawdziwą anteną):
//   - domyślnie wyłączone, obrót tylko po kliknięciu, tylko w ustawionych granicach,
//   - nie przy nadawaniu: polecenie odrzucone, a PTT w trakcie obrotu zatrzymuje rotor,
//   - STOP ma pierwszeństwo; bez połączenia jest pamiętany i wysłany zaraz po jego powrocie,
//   - niewykonane polecenie obrotu przepada przy zerwaniu połączenia (antena nie ruszy sama później),
//   - rotor, który 30 s stoi przed celem, jest zatrzymywany.
package main

import (
	"bufio"
	"errors"
	"fmt"
	"log"
	"math"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"
)

const rotorDefaultAddr = "127.0.0.1:4533"

// RotorConf: ustawienia (Config.Rotor). Min/Max: zakres rotora w stopniach (np. 0–360, 0–450, -180–180).
type RotorConf struct {
	On   bool   `json:"on"`
	Addr string `json:"addr,omitempty"`
	Min  int    `json:"min"`
	Max  int    `json:"max"`
}

func (c RotorConf) norm() RotorConf {
	c.Addr = strings.TrimSpace(c.Addr)
	if c.Addr == "" {
		c.Addr = rotorDefaultAddr
	} else if _, _, err := net.SplitHostPort(c.Addr); err != nil {
		c.Addr = net.JoinHostPort(c.Addr, "4533")
	}
	if c.Min < -180 || c.Max > 540 || c.Max-c.Min < 10 {
		c.Min, c.Max = 0, 360
	}
	return c
}

// goal: kierunek az (0–359) → położenie rotora w granicach, najbliższe obecnemu (rotor z zakładką 450° ma dwa takie miejsca).
func (c RotorConf) goal(az int, pos float64) (int, bool) {
	best, ok := 0, false
	for g := (az%360+360)%360 - 360; g <= c.Max; g += 360 {
		if g >= c.Min && (!ok || math.Abs(float64(g)-pos) < math.Abs(float64(best)-pos)) {
			best, ok = g, true
		}
	}
	return best, ok
}

// RotorState: stan dla okna (Status.rotor; brak = wyłączony w Ustawieniach).
type RotorState struct {
	Conn   bool   `json:"conn"`
	Az     int    `json:"az"` // kierunek anteny 0–359
	Moving bool   `json:"moving"`
	Goal   int    `json:"goal"` // cel 0–359, gdy Moving
	Err    string `json:"err,omitempty"`
}

type rotorNotify func(code, detail string)

type rotorTimes struct{ tick, poll, retry, reply, stuck time.Duration }

var rotorNormal = rotorTimes{100 * time.Millisecond, time.Second, 3 * time.Second, 3 * time.Second, 30 * time.Second}

type rotorCtl struct {
	conf RotorConf
	t    rotorTimes
	stop chan struct{}

	mu      sync.Mutex
	conn    bool
	err     string
	pos, el float64
	goal    *int // cel obrotu; sent = polecenie już u rotora
	sent    bool
	stopReq bool
	notify  rotorNotify
	movedAt time.Time // ostatnia zmiana położenia w czasie obrotu
	movedAz float64
}

var rotor struct {
	sync.Mutex
	r *rotorCtl
}

func newRotor(c RotorConf, t rotorTimes) *rotorCtl {
	r := &rotorCtl{conf: c.norm(), t: t, stop: make(chan struct{}), notify: func(string, string) {}}
	go r.run()
	return r
}

// rotorApply: start programu i zmiana w Ustawieniach. Zmiana w trakcie obrotu najpierw zatrzymuje rotor.
func rotorApply(c RotorConf) {
	rotor.Lock()
	defer rotor.Unlock()
	if rotor.r != nil {
		close(rotor.r.stop)
		rotor.r = nil
	}
	if c.On {
		rotor.r = newRotor(c, rotorNormal)
	}
}

func curRotor() *rotorCtl {
	rotor.Lock()
	defer rotor.Unlock()
	return rotor.r
}

func rotorState() *RotorState {
	if r := curRotor(); r != nil {
		return r.State()
	}
	return nil
}

func az360(v float64) int { return (int(math.Round(v))%360 + 360) % 360 }

func (r *rotorCtl) State() *RotorState {
	r.mu.Lock()
	defer r.mu.Unlock()
	st := &RotorState{Conn: r.conn, Az: az360(r.pos), Err: r.err, Moving: r.goal != nil}
	if r.goal != nil {
		st.Goal = az360(float64(*r.goal))
	}
	return st
}

// Turn: obrót na kierunek az (stopnie). Zwraca kod błędu dla okna („” = przyjęte).
func (r *rotorCtl) Turn(az int, notify rotorNotify) string {
	if arfTX(rigState()) {
		return "rot_err_tx"
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.conn {
		return "rot_err_conn"
	}
	g, ok := r.conf.goal(az, r.pos)
	if !ok {
		return "rot_err_lim"
	}
	r.goal, r.sent, r.notify = &g, false, notify
	log.Printf("rotor: obrót %d° → %d°", az360(r.pos), az360(float64(g)))
	return ""
}

// Stop: zatrzymaj; bez połączenia zwraca błąd (użytkownik ma zatrzymać sterownikiem), a stop pójdzie po powrocie łącza.
func (r *rotorCtl) Stop() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.goal, r.stopReq = nil, true
	log.Print("rotor: STOP")
	if !r.conn {
		return "rot_err_stop"
	}
	return ""
}

func (r *rotorCtl) run() {
	for !isStopped(r.stop) {
		c, err := net.DialTimeout("tcp", r.conf.Addr, r.t.reply)
		if err == nil {
			err = r.serve(c)
			c.Close()
		}
		r.lost(err)
		if sleepStop(r.stop, r.t.retry) {
			return
		}
	}
}

// lost: koniec połączenia – cel przepada, użytkownik dostaje komunikat, jeśli antena była w ruchu.
func (r *rotorCtl) lost(err error) {
	r.mu.Lock()
	moving, notify := r.goal != nil, r.notify
	r.conn, r.goal = false, nil
	if err != nil {
		if r.err != err.Error() {
			log.Printf("rotor %s: %v", r.conf.Addr, err)
		}
		r.err = err.Error()
	}
	r.mu.Unlock()
	if moving {
		notify("rot_err_stop", "")
	}
}

// rotorLink: jedno polecenie naraz, odpowiedź n wierszy albo „RPRT x”.
type rotorLink struct {
	c  net.Conn
	rd *bufio.Reader
	d  time.Duration
}

type rotorErr string // odmowa rotora (RPRT ≠ 0) – połączenie działa

func (e rotorErr) Error() string { return "rotctld: " + string(e) }

func (l *rotorLink) ask(cmd string, n int) ([]string, error) {
	l.c.SetDeadline(time.Now().Add(l.d))
	if _, err := l.c.Write([]byte(cmd + "\n")); err != nil {
		return nil, err
	}
	var out []string
	for {
		s, err := l.rd.ReadString('\n')
		if err != nil {
			return nil, err
		}
		s = strings.TrimSpace(s)
		if strings.HasPrefix(s, "RPRT") {
			if s != "RPRT 0" {
				return nil, rotorErr(s)
			}
			return out, nil
		}
		if out = append(out, s); n > 0 && len(out) == n {
			return out, nil
		}
	}
}

func (r *rotorCtl) serve(c net.Conn) error {
	l := &rotorLink{c, bufio.NewReader(c), r.t.reply}
	next := time.Time{}
	for {
		if isStopped(r.stop) { // zmiana ustawień: nie zostawiaj anteny w ruchu bez nadzoru
			if r.pending() {
				l.ask("S", 0)
			}
			return nil
		}
		if err := r.commands(l); err != nil {
			return err
		}
		if time.Now().After(next) {
			if err := r.position(l); err != nil {
				return err
			}
			next = time.Now().Add(r.t.poll)
		}
		time.Sleep(r.t.tick)
	}
}

// pending: antena w ruchu z naszego polecenia albo zaległy STOP.
func (r *rotorCtl) pending() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.goal != nil || r.stopReq
}

// commands: STOP (też przy nadawaniu), potem ewentualny nowy obrót.
func (r *rotorCtl) commands(l *rotorLink) error {
	tx := arfTX(rigState())
	r.mu.Lock()
	notify, code := r.notify, ""
	if r.goal != nil && tx {
		r.stopReq, r.goal, code = true, nil, "rot_err_tx"
	}
	stop := r.stopReq
	r.mu.Unlock()
	if stop {
		if _, err := l.ask("S", 0); err != nil { // stopReq zostaje – ponowimy
			return err
		}
		r.mu.Lock()
		r.stopReq = false
		r.mu.Unlock()
	}
	if code != "" {
		notify(code, "")
	}
	r.mu.Lock()
	g, el := r.goal, r.el
	send := g != nil && !r.sent && !r.stopReq
	r.mu.Unlock()
	if !send {
		return nil
	}
	_, err := l.ask(fmt.Sprintf("P %d.0 %.1f", *g, el), 0)
	r.mu.Lock()
	var no rotorErr
	switch refused := errors.As(err, &no); {
	case r.goal != g: // w międzyczasie STOP albo nowy cel
	case refused:
		r.goal = nil
	case err == nil:
		r.sent, r.movedAt, r.movedAz = true, time.Now(), r.pos
	}
	r.mu.Unlock()
	if no != "" {
		notify("rot_err_set", string(no))
		return nil
	}
	return err
}

// azDiff: różnica kierunków 0–180°.
func azDiff(a, b float64) float64 { return math.Abs(math.Remainder(a-b, 360)) }

func (r *rotorCtl) position(l *rotorLink) error {
	s, err := l.ask("p", 2)
	if err != nil {
		return err
	}
	if len(s) != 2 {
		return errors.New("rotctld: zła odpowiedź na p")
	}
	az, e1 := strconv.ParseFloat(s[0], 64)
	el, e2 := strconv.ParseFloat(s[1], 64)
	if e1 != nil || e2 != nil || math.IsNaN(az) || math.IsInf(az, 0) || math.IsNaN(el) || math.IsInf(el, 0) {
		return fmt.Errorf("rotctld: zła odpowiedź na p: %q", s)
	}
	r.mu.Lock()
	if !r.conn {
		log.Printf("rotor: połączony z %s, kierunek %d°", r.conf.Addr, az360(az))
	}
	r.conn, r.err, r.pos, r.el = true, "", az, el
	stuck, notify := false, r.notify
	if r.goal != nil && r.sent {
		if azDiff(az, r.movedAz) >= 1 {
			r.movedAt, r.movedAz = time.Now(), az
		}
		if azDiff(az, float64(*r.goal)) <= 3 {
			r.goal = nil
		} else if time.Since(r.movedAt) > r.t.stuck {
			r.goal, r.stopReq, stuck = nil, true, true
		}
	}
	r.mu.Unlock()
	if stuck {
		notify("rot_err_stuck", "")
	}
	return nil
}

// rotorCmd: polecenia z okna: rotorTurn (n = kierunek), rotorStop, rotorCfg. Zdalnie obrót tylko przy zgodzie na zdalne nadawanie.
func rotorCmd(c *Client, m *cmdMsg, conf *RotorConf) {
	notify := func(code, detail string) { c.SendText(toast(code, detail)) }
	r := curRotor()
	switch m.Cmd {
	case "rotorCfg":
		if !c.Local || conf == nil {
			notify("local_only", m.Cmd)
			return
		}
		v := conf.norm()
		setConfig(func(cc *Config) { cc.Rotor = v })
		rotorApply(v)
		c.SendText(jsonMsg(map[string]any{"type": "config", "config": PublicConfig(c.Local)}))
	case "rotorStop":
		if r != nil {
			if code := r.Stop(); code != "" {
				notify(code, "")
			}
		}
	case "rotorTurn":
		switch {
		case !c.Local && !getConfig().Remote.AllowTX:
			notify("local_only", m.Cmd)
		case r == nil:
			notify("rot_err_conn", "")
		default:
			if code := r.Turn(m.N, notify); code != "" {
				notify(code, "")
			}
		}
	}
}
