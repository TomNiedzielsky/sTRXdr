// SPDX-License-Identifier: GPL-3.0-only
//
// Rotor: udawany rotctld (położenie, prędkość, odmowa, zerwanie) i prawdziwy rotctld Hamlib z rotorem „Dummy”.
package main

import (
	"bufio"
	"fmt"
	"math"
	"net"
	"os/exec"
	"strings"
	"sync"
	"testing"
	"time"
)

type fakeRot struct {
	mu     sync.Mutex
	ln     net.Listener
	conns  []net.Conn
	az, to float64
	speed  float64 // stopni na odczyt położenia
	refuse bool
	cmds   []string // P i S
}

func newFakeRot(t *testing.T, az, speed float64) *fakeRot {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	f := &fakeRot{ln: ln, az: az, to: az, speed: speed}
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			f.mu.Lock()
			f.conns = append(f.conns, c)
			f.mu.Unlock()
			go f.serve(c)
		}
	}()
	t.Cleanup(func() { ln.Close(); f.drop() })
	return f
}

func (f *fakeRot) drop() {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, c := range f.conns {
		c.Close()
	}
	f.conns = nil
}

func (f *fakeRot) serve(c net.Conn) {
	sc := bufio.NewScanner(c)
	for sc.Scan() {
		f.mu.Lock()
		switch s := sc.Text(); {
		case s == "p":
			if d := f.to - f.az; math.Abs(d) <= f.speed {
				f.az = f.to
			} else {
				f.az += math.Copysign(f.speed, d)
			}
			fmt.Fprintf(c, "%.2f\n7.00\n", f.az)
		case s == "S":
			f.cmds, f.to = append(f.cmds, s), f.az
			fmt.Fprint(c, "RPRT 0\n")
		case strings.HasPrefix(s, "P ") && f.refuse:
			fmt.Fprint(c, "RPRT -1\n")
		case strings.HasPrefix(s, "P "):
			f.cmds = append(f.cmds, s)
			fmt.Sscanf(s, "P %f", &f.to)
			fmt.Fprint(c, "RPRT 0\n")
		}
		f.mu.Unlock()
	}
}

func (f *fakeRot) log() string { f.mu.Lock(); defer f.mu.Unlock(); return strings.Join(f.cmds, ",") }

func rotStart(t *testing.T, addr string, min, max int) (*rotorCtl, chan string) {
	t.Helper()
	ms := time.Millisecond
	r := newRotor(RotorConf{Addr: addr, Min: min, Max: max}, rotorTimes{ms, 4 * ms, 10 * ms, time.Second, 60 * ms})
	t.Cleanup(func() { close(r.stop) })
	arfWait(t, "połączenie z rotorem", func() bool { return r.State().Conn })
	return r, make(chan string, 8)
}

func rotTurn(r *rotorCtl, az int, msg chan string) string {
	return r.Turn(az, func(c, _ string) { msg <- c })
}

func TestRotorGoal(t *testing.T) {
	for _, c := range []struct {
		min, max, az int
		pos          float64
		want         int
		ok           bool
	}{
		{0, 360, 87, 200, 87, true}, {0, 360, 0, 350, 360, true}, {0, 360, 0, 10, 0, true},
		{0, 450, 20, 350, 380, true}, {0, 450, 20, 100, 20, true}, {0, 450, 200, 440, 200, true},
		{-180, 180, 270, 0, -90, true}, {-180, 540, 10, 500, 370, true},
		{0, 180, 270, 0, 0, false}, {90, 270, 0, 100, 0, false},
	} {
		g, ok := RotorConf{Min: c.min, Max: c.max}.goal(c.az, c.pos)
		if ok != c.ok || ok && g != c.want {
			t.Errorf("%+v → %d %v", c, g, ok)
		}
	}
	for in, want := range map[string]string{"": rotorDefaultAddr, " 192.168.1.5 ": "192.168.1.5:4533", "pi:5000": "pi:5000"} {
		if c := (RotorConf{Addr: in}).norm(); c.Addr != want || c.Min != 0 || c.Max != 360 {
			t.Errorf("%q → %+v", in, c)
		}
	}
}

func TestRotorTurnStopLimits(t *testing.T) {
	arfSetup(t, 255) // udawane radio na odbiorze
	f := newFakeRot(t, 10, 5)
	r, msg := rotStart(t, f.ln.Addr().String(), 0, 270)
	if st := r.State(); st.Az != 10 || st.Moving {
		t.Fatalf("stan %+v", st)
	}
	if c := rotTurn(r, 300, msg); c != "rot_err_lim" || f.log() != "" {
		t.Fatalf("poza granicami: %q, do rotora %q", c, f.log())
	}
	if c := rotTurn(r, 60, msg); c != "" {
		t.Fatal(c)
	}
	arfWait(t, "dojazd", func() bool { st := r.State(); return !st.Moving && azDiff(float64(st.Az), 60) <= 3 })
	if f.log() != "P 60.0 7.0" { // elewacja bez zmian
		t.Fatalf("do rotora: %q", f.log())
	}
	f.mu.Lock()
	f.speed = 0.5
	f.mu.Unlock()
	rotTurn(r, 200, msg)
	arfWait(t, "ruch", func() bool { return strings.HasSuffix(f.log(), "P 200.0 7.0") })
	if c := r.Stop(); c != "" || r.State().Moving {
		t.Fatal("STOP", c)
	}
	arfWait(t, "S u rotora", func() bool { return strings.HasSuffix(f.log(), ",S") })
}

func TestRotorTX(t *testing.T) {
	rig, _, _ := arfSetup(t, 255)
	f := newFakeRot(t, 10, 0.5)
	r, msg := rotStart(t, f.ln.Addr().String(), 0, 360)
	rig.change(func(r *arfRig) { r.st.TX = 2 })
	if c := rotTurn(r, 100, msg); c != "rot_err_tx" {
		t.Fatalf("przy nadawaniu: %q", c)
	}
	rig.change(func(r *arfRig) { r.st.TX = 0 })
	rotTurn(r, 100, msg)
	arfWait(t, "ruch", func() bool { return f.log() == "P 100.0 7.0" })
	rig.change(func(r *arfRig) { r.st.TX = 2 })
	arfGot(t, msg, "rot_err_tx")
	if f.log() != "P 100.0 7.0,S" || r.State().Moving {
		t.Fatalf("PTT w ruchu ma zatrzymać rotor: %q", f.log())
	}
}

func TestRotorProblems(t *testing.T) {
	arfSetup(t, 255)
	f := newFakeRot(t, 10, 5)
	r, msg := rotStart(t, f.ln.Addr().String(), 0, 360)
	f.mu.Lock()
	f.refuse = true
	f.mu.Unlock()
	rotTurn(r, 90, msg)
	arfGot(t, msg, "rot_err_set")
	if st := r.State(); st.Moving || !st.Conn {
		t.Fatalf("po odmowie: %+v", st)
	}
	f.mu.Lock()
	f.refuse, f.speed = false, 0 // zablokowany
	f.mu.Unlock()
	rotTurn(r, 90, msg)
	arfGot(t, msg, "rot_err_stuck")
	arfWait(t, "stop zablokowanego", func() bool { return strings.HasSuffix(f.log(), ",S") })
	// zerwanie w ruchu: komunikat, cel przepada, po powrocie nic nie rusza samo
	f.mu.Lock()
	f.speed = 0.1
	f.mu.Unlock()
	rotTurn(r, 90, msg)
	arfWait(t, "ruch", func() bool { return strings.HasSuffix(f.log(), ",P 90.0 7.0") })
	n := len(f.log())
	f.drop()
	arfGot(t, msg, "rot_err_stop")
	arfWait(t, "powrót", func() bool { return r.State().Conn })
	time.Sleep(20 * time.Millisecond)
	if r.State().Moving || len(f.log()) != n {
		t.Fatalf("po powrocie: %q", f.log())
	}
}

// STOP bez połączenia: użytkownik wie, a stop idzie zaraz po powrocie łącza.
func TestRotorStopOffline(t *testing.T) {
	arfSetup(t, 255)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	ln.Close()
	ms := time.Millisecond
	r := newRotor(RotorConf{Addr: addr}, rotorTimes{ms, 4 * ms, 10 * ms, time.Second, time.Second})
	defer close(r.stop)
	arfWait(t, "błąd połączenia", func() bool { return r.State().Err != "" })
	if c := rotTurn(r, 90, nil); c != "rot_err_conn" {
		t.Fatalf("obrót bez połączenia: %q", c)
	}
	if c := r.Stop(); c != "rot_err_stop" {
		t.Fatalf("stop bez połączenia: %q", c)
	}
	if ln, err = net.Listen("tcp", addr); err != nil {
		t.Skip(err)
	}
	f := &fakeRot{ln: ln}
	defer ln.Close()
	go func() {
		if c, err := ln.Accept(); err == nil {
			f.serve(c)
		}
	}()
	arfWait(t, "zaległy STOP", func() bool { return f.log() == "S" })
}

func TestRotorRealRotctld(t *testing.T) {
	exe, err := exec.LookPath("rotctld")
	if err != nil {
		t.Skip("brak rotctld (apt: libhamlib-utils)")
	}
	arfSetup(t, 255)
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	addr := ln.Addr().String()
	ln.Close()
	_, port, _ := net.SplitHostPort(addr)
	cmd := exec.Command(exe, "-m", "1", "-T", "127.0.0.1", "-t", port)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { cmd.Process.Kill(); cmd.Wait() }()
	ms := time.Millisecond
	r := newRotor(RotorConf{Addr: addr}, rotorTimes{ms, 50 * ms, 50 * ms, time.Second, 5 * time.Second})
	defer close(r.stop)
	arfWait(t, "połączenie", func() bool { return r.State().Conn })
	msg := make(chan string, 8)
	if c := rotTurn(r, 15, msg); c != "" {
		t.Fatal(c)
	}
	arfWait(t, "ruch", func() bool { return r.State().Az > 0 })
	arfWait(t, "dojazd", func() bool { st := r.State(); return !st.Moving && azDiff(float64(st.Az), 15) <= 3 })
	rotTurn(r, 180, msg)
	arfWait(t, "dalszy ruch", func() bool { return r.State().Az > 20 })
	r.Stop()
	time.Sleep(300 * ms)
	az := r.State().Az
	time.Sleep(700 * ms)
	if st := r.State(); st.Moving || st.Az != az || az > 100 {
		t.Fatalf("po STOP rotor dalej się kręci: %d → %+v", az, st)
	}
	select {
	case c := <-msg:
		t.Fatalf("nieoczekiwany komunikat %s", c)
	default:
	}
}

func TestBearing(t *testing.T) {
	for _, c := range []struct {
		a, b, c, d float64
		want       int
	}{{50, 20, 60, 20, 0}, {50, 20, 40, 20, 180}, {0, 0, 0, 10, 90}, {0, 0, 0, -10, 270}, {50.02, 19.04, 40.7, -74, 299}} {
		if g := bearing(c.a, c.b, c.c, c.d); azDiff(float64(g), float64(c.want)) > 2 {
			t.Errorf("%v → %d", c, g)
		}
	}
}

// Polecenia z okna: ustawienia tylko z komputera przy radiu, zdalny obrót tylko przy zgodzie na zdalne nadawanie, STOP zawsze.
func TestRotorCommands(t *testing.T) {
	arfSetup(t, 255)
	old := getConfig()
	t.Cleanup(func() {
		rotorApply(RotorConf{})
		setConfig(func(c *Config) { c.Rotor, c.Remote.AllowTX = old.Rotor, old.Remote.AllowTX })
	})
	setConfig(func(c *Config) { c.Remote.AllowTX = false })
	f := newFakeRot(t, 10, 0.1)
	pc, tel := &Client{Local: true, text: make(chan []byte, 16)}, &Client{text: make(chan []byte, 16)}
	conf := &RotorConf{On: true, Addr: f.ln.Addr().String(), Max: 360}
	got := func(c *Client, want string) {
		t.Helper()
		select {
		case b := <-c.text:
			if !strings.Contains(string(b), want) {
				t.Fatalf("odpowiedź %.200s, oczekiwano %s", b, want)
			}
		case <-time.After(3 * time.Second):
			t.Fatalf("brak odpowiedzi %s", want)
		}
	}
	rotorCmd(pc, &cmdMsg{Cmd: "rotorTurn", N: 90}, nil)
	got(pc, "rot_err_conn")
	rotorCmd(tel, &cmdMsg{Cmd: "rotorCfg"}, conf)
	got(tel, "local_only")
	if rotorState() != nil {
		t.Fatal("telefon nie może włączyć rotora")
	}
	rotorCmd(pc, &cmdMsg{Cmd: "rotorCfg"}, conf)
	got(pc, `"rotor":{"on":true`)
	arfWait(t, "połączenie", func() bool { s := rotorState(); return s != nil && s.Conn })
	rotorCmd(tel, &cmdMsg{Cmd: "rotorTurn", N: 90}, nil)
	got(tel, "local_only")
	rotorCmd(pc, &cmdMsg{Cmd: "rotorTurn", N: 90}, nil)
	arfWait(t, "obrót", func() bool { return f.log() == "P 90.0 7.0" })
	rotorCmd(tel, &cmdMsg{Cmd: "rotorStop"}, nil)
	arfWait(t, "stop z telefonu", func() bool { return f.log() == "P 90.0 7.0,S" })
	// za zgodą na zdalne nadawanie obrót przez internet działa
	setConfig(func(c *Config) { c.Remote.AllowTX = true })
	rotorCmd(tel, &cmdMsg{Cmd: "rotorTurn", N: 45}, nil)
	arfWait(t, "zdalny obrót", func() bool { return f.log() == "P 90.0 7.0,S,P 45.0 7.0" })
}
