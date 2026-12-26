// SPDX-License-Identifier: GPL-3.0-only
// FM 10 m przez Hamlib: przesunięcie (SPLIT) i ton CTCSS, odmowa radia, a także przebieg z prawdziwym rigctld (Dummy).
package main

import (
	"bufio"
	"fmt"
	"net"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func hlFMEnc(t *testing.T, d *hamlibDrv, cmds ...string) string {
	out := ""
	for _, c := range cmds {
		b, err := d.Encode(c)
		if err != nil {
			t.Fatalf("%s: %v", c, err)
		}
		out += string(b)
	}
	return out
}

func TestHamlibFMEncode(t *testing.T) {
	d := &hamlibDrv{}
	d.Reset()
	got := hlFMEnc(t, d, "FA029620000;", "EX0103180200;")
	d.Decode([]byte("get_freq:\nFrequency: 14074000\nRPRT 0\n"), func(string) {}) // spóźniony odczyt
	got += hlFMEnc(t, d, "OS02;", "CN00012;", "CT02;", "CN00000;", "CT00;", "CT00;", "OS00;")
	want := "+F 29620000\n+S 1 VFOB\n+I 29420000\n+X FM 0\n+C 1000\n+U TONE 1\n+C 670\n+U TONE 0\n+U TONE 0\n+S 0 VFOA\n"
	if got != want {
		t.Errorf("wysłane:\n%s\nchcę:\n%s", got, want)
	}
	for _, c := range []string{"OS03;", "CT03;", "CN00050;", "EX010414;"} {
		if d.Supports(c) {
			t.Errorf("%s nie powinno być obsługiwane", c)
		}
	}
}

func TestHamlibFMDecode(t *testing.T) {
	d := &hamlibDrv{}
	d.Reset()
	hlFMEnc(t, d, "FA029620000;", "OS02;", "EX010318;")
	var got []string
	d.Decode([]byte("get_split_vfo:\nSplit: 1\nTX VFO: VFOB\nRPRT 0\nget_split_vfo:\nSplit: 0\nTX VFO: VFOA\nRPRT 0\n"+
		"get_ctcss_tone:\nCTCSS Tone: 1000\nRPRT 0\nget_func: TONE\n1\nRPRT 0\nget_func: TONE\n0\nRPRT 0\n"+
		"get_split_vfo:\nRPRT -11\nget_ctcss_tone:\nRPRT -11\nget_func: TONE\nRPRT -11\n"), func(s string) { got = append(got, s) })
	want := "EX0103180100 OS02 OS00 CN00012 CT02 CT00 OS02 CN00000 CT00"
	if g := strings.Join(got, " "); g != want {
		t.Errorf("odpowiedzi:\n %s\nchcę:\n %s", g, want)
	}
}

// Radio bez SPLIT i bez tonu (atrapa odrzuca S/I/X/C/U): po jednym komunikacie, odbiór wraca na częstotliwość przemiennika.
func TestHamlibFMRefused(t *testing.T) {
	msgs := make(chan string, 20)
	old := hamlibNotify
	hamlibNotify = func(code, _ string) { msgs <- code }
	t.Cleanup(func() { hamlibNotify = old })
	m := newMockRig(14074000)
	useRadio(t, "hamlib", HamlibConf{Mode: "external", Host: "127.0.0.1", TCPPort: mockListen(t, m)})
	m.refuse = true
	if _, err := catConnectSaved("test"); err != nil {
		t.Fatal(err)
	}
	hlWait(t, "połączenie", 5*time.Second, func() bool { return cat.State().FA == 14074000 })
	for _, s := range []string{"FA029620000;", "EX0103180100;", "OS02;", "CN00012;", "CT02;"} {
		if err := cat.Set(s); err != nil {
			t.Fatal(s, err)
		}
		time.Sleep(100 * time.Millisecond)
	}
	hlWait(t, "wyłączenie split i powrót na odbiór", 5*time.Second, func() bool {
		f, _, _, _ := m.get()
		return m.count("S 0") == 1 && m.count("F 29620000") >= 2 && f == 29620000
	})
	time.Sleep(300 * time.Millisecond)
	seen := map[string]int{}
	for len(msgs) > 0 {
		seen[<-msgs]++
	}
	if seen["hl_split_err"] != 1 || seen["hl_tone_err"] != 1 || len(seen) != 2 {
		t.Errorf("komunikaty: %v, chcę po jednym o przesunięciu i tonie", seen)
	}
}

func hlAsk(t *testing.T, port int, q string) string {
	c, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", port), time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(2 * time.Second))
	fmt.Fprintln(c, q)
	l, _ := bufio.NewReader(c).ReadString('\n')
	return strings.TrimSpace(l)
}

func TestHamlibFMRealDummy(t *testing.T) {
	if _, err := exec.LookPath("rigctld"); err != nil {
		t.Skip("brak rigctld w PATH")
	}
	port, err := freePort(false)
	if err != nil {
		t.Fatal(err)
	}
	rc := exec.Command("rigctld", "-m", "1", "-T", "127.0.0.1", "-t", fmt.Sprint(port))
	if err := rc.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { rc.Process.Kill(); rc.Wait() }()
	time.Sleep(500 * time.Millisecond)
	fmTestDir(t)
	loadConfig()
	useRadio(t, "hamlib", HamlibConf{Mode: "external", Host: "127.0.0.1", TCPPort: port})
	if _, err := catConnectSaved("test"); err != nil {
		t.Fatal(err)
	}
	hlWait(t, "połączenie", 5*time.Second, func() bool { return cat.State().FA > 0 && cat.State().MD != "" })
	cat.Tune(14074000)
	cat.SetMode("2")
	hlWait(t, "14,074 USB", 5*time.Second, func() bool { return cat.State().FA == 14074000 && cat.State().MD == "2" })
	if err := ModeEnter("fm"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(ModeExit)
	seq := fmUISequence(29620000, 2, 200, 12, true)
	seq[2], seq[3] = seq[3], seq[2] // jak w panelu (testdata/fmicom_test.js)
	for _, s := range seq {
		if err := cat.Set(s); err != nil {
			t.Fatal(s, err)
		}
		time.Sleep(150 * time.Millisecond)
	}
	want := map[string]string{"f": "29620000", "s": "1", "i": "29420000", "x": "FM", "c": "1000", "u TONE": "1"}
	hlWait(t, "przemiennik w radiu", 6*time.Second, func() bool {
		for q, w := range want {
			if hlAsk(t, port, q) != w {
				return false
			}
		}
		return true
	})
	ModeExit()
	hlWait(t, "powrót radia", 6*time.Second, func() bool {
		return hlAsk(t, port, "f") == "14074000" && hlAsk(t, port, "m") == "USB" && hlAsk(t, port, "s") == "0" && hlAsk(t, port, "u TONE") == "0"
	})
}
