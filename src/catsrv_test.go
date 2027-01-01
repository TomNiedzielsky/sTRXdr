// SPDX-License-Identifier: GPL-3.0-only
//
// 3.2.0: testy serwera CAT (catsrv.go) – polecenia rigctld, PTT przez kontroler PTT, wielu klientów,
// brak zbędnych poleceń do radia; na końcu prawdziwy klient Hamlib (rigctl -m 2), jeśli jest zainstalowany.
package main

import (
	"fmt"
	"net"
	"os/exec"
	"strings"
	"sync"
	"testing"
	"time"
)

// csRig: atrapa radia – pamięta strojenia, emisje i ramki Set.
type csRig struct {
	fakeRig
	mu    sync.Mutex
	st    RigState
	tunes []uint32
	modes []string
	cmds  []string
	keys  []bool
}

func newCsRig() *csRig {
	return &csRig{st: RigState{FA: 14074000, FB: 14074000, MD: "2", X: map[string]string{"ST": "ST0"}}}
}

func (r *csRig) State() RigState {
	r.mu.Lock()
	defer r.mu.Unlock()
	s := r.st
	s.X = map[string]string{"ST": r.st.X["ST"]}
	return s
}
func (r *csRig) Tune(hz uint32) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.st.FA = hz
	r.tunes = append(r.tunes, hz)
	return nil
}
func (r *csRig) SetMode(c string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.st.MD = c
	r.modes = append(r.modes, c)
	return nil
}
func (r *csRig) Set(cmd string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.cmds = append(r.cmds, cmd)
	switch {
	case cmd == "ST1;" || cmd == "ST0;":
		r.st.X["ST"] = strings.TrimSuffix(cmd, ";")
	case strings.HasPrefix(cmd, "FB"):
		fmt.Sscanf(cmd[2:11], "%d", &r.st.FB)
	}
	return nil
}

func (r *csRig) counts() (int, int, int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.tunes), len(r.modes), len(r.cmds)
}

// csTestPTT: kontroler PTT z atrapą kluczowania; nadawanie włączone (enabled) lub nie.
func csTestPTT(t *testing.T, rig *csRig, enabled bool) {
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

func csStart(t *testing.T) *catServer {
	s, err := startCatServer("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.close)
	return s
}

func TestCatSrvCommands(t *testing.T) {
	rig := newCsRig()
	csTestPTT(t, rig, true)
	s := csStart(t)
	rc := dialRig(t, s.port())
	defer rc.c.Close()
	for _, c := range []struct {
		in    string
		lines int
		want  string
	}{
		{"f", 1, "14074000"}, {"\\get_freq", 1, "14074000"},
		{"F 14074000", 1, "RPRT 0"}, // ta sama częstotliwość – bez strojenia
		{"F 7074000.000000", 1, "RPRT 0"}, {"f", 1, "7074000"},
		{"F 12", 1, "RPRT -1"}, {"F abc", 1, "RPRT -1"},
		{"m", 2, "USB|3000"},
		{"M USB 2400", 1, "RPRT 0"}, // ta sama emisja – bez polecenia
		{"\\set_mode PKTUSB -1", 1, "RPRT 0"}, {"m", 2, "PKTUSB|3000"},
		{"M XYZ 0", 1, "RPRT -1"},
		{"v", 1, "VFOA"}, {"V VFOA", 1, "RPRT 0"}, {"\\chk_vfo", 1, "1"}, {"\\get_powerstat", 1, "1"},
		{"s", 2, "0|VFOA"}, {"S 0 VFOA", 1, "RPRT 0"}, // split już wyłączony – bez polecenia
		{"S 1 VFOB", 1, "RPRT 0"}, {"\\get_split_vfo", 2, "1|VFOB"},
		{"I 7076000", 1, "RPRT 0"}, {"i", 1, "7076000"}, {"X PKTUSB 0", 1, "RPRT 0"}, {"x", 2, "PKTUSB|3000"},
		{"f VFOB", 1, "7076000"}, {"F VFOB 7077000", 1, "RPRT 0"}, {"i VFOA", 1, "7077000"}, {"f VFOA", 1, "7074000"},
		{"m VFOA", 2, "PKTUSB|3000"}, {"M VFOB LSB 0", 1, "RPRT 0"}, {"s VFOA", 2, "1|VFOB"}, {"t VFOA", 1, "0"},
		{"t", 1, "0"}, {"\\get_level RFPOWER", 1, "RPRT -11"}, {"L RFPOWER 1", 1, "RPRT -11"},
	} {
		if got := rc.cmd(t, c.in, c.lines); got != c.want {
			t.Errorf("%q → %q, oczekiwano %q", c.in, got, c.want)
		}
	}
	rig.mu.Lock()
	defer rig.mu.Unlock()
	if fmt.Sprint(rig.tunes) != "[7074000]" || fmt.Sprint(rig.modes) != "[C]" || fmt.Sprint(rig.cmds) != "[ST1; FB007076000; FB007077000;]" {
		t.Fatalf("do radia: strojenia %v, emisje %v, ramki %v", rig.tunes, rig.modes, rig.cmds)
	}
}

func TestCatSrvNoRig(t *testing.T) {
	setRigOverride(nil)
	if cat.State().Connected {
		t.Skip("CAT połączony")
	}
	s := csStart(t)
	rc := dialRig(t, s.port())
	defer rc.c.Close()
	if got := rc.cmd(t, "f", 1); got != "RPRT -9" {
		t.Fatalf("bez radia f → %q", got)
	}
	if got := rc.cmd(t, "\\chk_vfo", 1); got != "1" { // połączenie klienta działa także bez radia
		t.Fatalf("chk_vfo → %q", got)
	}
}

// Hamlib czyta dump_state linia po linii – sprawdzamy liczbę linii jak u rigctld 4.5 (protokół 1, bez poziomów).
func TestCatSrvDumpState(t *testing.T) {
	l := strings.Split(csDumpState, "\n")
	if l[0] != "1" || l[1] != "2" || len(l) != 37 || l[len(l)-1] != "done" {
		t.Fatalf("dump_state: %d linii, początek %q", len(l), l[:3])
	}
}

func TestCatSrvPTT(t *testing.T) {
	rig := newCsRig()
	csTestPTT(t, rig, true)
	s := csStart(t)
	a, b := dialRig(t, s.port()), dialRig(t, s.port())
	defer b.c.Close()
	if got := a.cmd(t, "T 1", 1); got != "RPRT 0" {
		t.Fatalf("T 1 → %q", got)
	}
	if st := ptt.State(); !st.On || st.Owner != catSrvOwner {
		t.Fatalf("PTT: %+v", st)
	}
	time.Sleep(1200 * time.Millisecond) // dłużej niż BeatTimeout – serwer sam podtrzymuje PTT
	if !ptt.State().On {
		t.Fatal("PTT zgasło mimo trzymania przez klienta")
	}
	if got := a.cmd(t, "t", 1); got != "1" {
		t.Fatalf("t → %q", got)
	}
	if got := b.cmd(t, "T 1", 1); got != "RPRT -9" { // drugi klient nie przejmie nadawania
		t.Fatalf("drugi klient T 1 → %q", got)
	}
	if got := b.cmd(t, "T 0", 1); got != "RPRT 0" || !ptt.State().On { // ani go nie wyłączy
		t.Fatalf("drugi klient T 0 → %q, PTT %v", got, ptt.State().On)
	}
	a.c.Close() // zerwane połączenie = koniec nadawania
	for i := 0; i < 50 && ptt.State().On; i++ {
		time.Sleep(20 * time.Millisecond)
	}
	if ptt.State().On {
		t.Fatal("PTT nie zgasło po rozłączeniu klienta")
	}
	if got := b.cmd(t, "T 1", 1); got != "RPRT 0" {
		t.Fatalf("po zwolnieniu drugi klient T 1 → %q", got)
	}
	if got := b.cmd(t, "T 0", 1); got != "RPRT 0" || ptt.State().On {
		t.Fatalf("T 0 → %q, PTT %v", got, ptt.State().On)
	}
}

func TestCatSrvPTTDisabled(t *testing.T) {
	rig := newCsRig()
	csTestPTT(t, rig, false) // nadawanie wyłączone w Ustawieniach
	s := csStart(t)
	rc := dialRig(t, s.port())
	defer rc.c.Close()
	if got := rc.cmd(t, "T 1", 1); got != "RPRT -9" || ptt.State().On {
		t.Fatalf("T 1 przy wyłączonym nadawaniu → %q, PTT %v", got, ptt.State().On)
	}
}

func TestCatSrvCloseReleasesPTT(t *testing.T) {
	rig := newCsRig()
	csTestPTT(t, rig, true)
	s, err := startCatServer("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	rc := dialRig(t, s.port())
	defer rc.c.Close()
	rc.cmd(t, "T 1", 1)
	s.close()
	if ptt.State().On {
		t.Fatal("PTT nie zgasło po wyłączeniu serwera")
	}
}

func TestCatSrvApplyPortBusy(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	p := ln.Addr().(*net.TCPAddr).Port
	catSrv.apply(CatSrvConf{On: true, Port: p})
	catSrv.Lock()
	e, on := catSrv.err, catSrv.s != nil
	catSrv.Unlock()
	catSrv.apply(CatSrvConf{})
	if e == "" || on {
		t.Fatalf("zajęty port: err %q, działa %v", e, on)
	}
	if catSrv.s != nil || catSrv.err != "" {
		t.Fatal("wyłączenie nie posprzątało")
	}
}

// Hamlib „zewnętrzny rigctld” na porcie serwera CAT = połączenie samego ze sobą → błąd zamiast pętli.
func TestCatSrvHamlibSelf(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	p := ln.Addr().(*net.TCPAddr).Port
	ln.Close()
	catSrv.apply(CatSrvConf{On: true, Port: p})
	defer catSrv.apply(CatSrvConf{})
	if !catSrvIsSelf("127.0.0.1", p) || !catSrvIsSelf("localhost", p) || catSrvIsSelf("127.0.0.1", p+1) || catSrvIsSelf("192.168.1.5", p) {
		t.Fatal("catSrvIsSelf: złe rozpoznanie")
	}
	if _, _, err := hamlibDial(HamlibConf{Mode: "external", Host: "127.0.0.1", TCPPort: p}); err == nil || !strings.Contains(err.Error(), "serwera CAT") {
		t.Fatalf("hamlibDial do własnego serwera: %v", err)
	}
}

// Prawdziwy klient Hamlib (jak JTDX/WSJT-X „Hamlib NET rigctl”): apt install libhamlib-utils.
func TestCatSrvRealRigctl(t *testing.T) {
	bin, err := exec.LookPath("rigctl")
	if err != nil {
		t.Skip("brak rigctl (libhamlib-utils)")
	}
	rig := newCsRig()
	csTestPTT(t, rig, true)
	s := csStart(t)
	out, err := exec.Command(bin, "-m", "2", "-r", fmt.Sprintf("127.0.0.1:%d", s.port()),
		// tryb VFO (\\chk_vfo = 1): rigctl, jak JTDX/WSJT-X, podaje VFO w każdym poleceniu
		"f", "VFOA", "F", "VFOA", "7074000", "f", "VFOA", "m", "VFOA", "M", "VFOA", "PKTUSB", "-1", "m", "VFOA",
		"S", "VFOA", "1", "VFOB", "s", "VFOA", "I", "VFOA", "7076000", "i", "VFOA", "f", "VFOA",
		"T", "VFOA", "1", "t", "VFOA", "T", "VFOA", "0", "t", "VFOA", "v").CombinedOutput()
	if err != nil {
		t.Fatalf("rigctl: %v\n%s", err, out)
	}
	got := strings.Join(strings.Fields(string(out)), " ")
	want := "14074000 7074000 USB 3000 PKTUSB 3000 1 VFOB 7076000 7074000 1 0 VFOA"
	if got != want {
		t.Fatalf("rigctl:\n%s\noczekiwano:\n%s", got, want)
	}
	rig.mu.Lock()
	defer rig.mu.Unlock()
	if rig.st.FA != 7074000 || rig.st.MD != "C" || rig.st.FB != 7076000 || rig.st.X["ST"] != "ST1" || fmt.Sprint(rig.keys) != "[true false]" {
		t.Fatalf("radio: %+v, kluczowanie %v", rig.st, rig.keys)
	}
}
