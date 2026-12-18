// SPDX-License-Identifier: GPL-3.0-only
// Test z prawdziwym rigctld (Hamlib, radio „Dummy” nr 1): wszystko, co sTRXdr robi przez Hamlib – emisje (13),
// moc, PTT, S-metr i strojenie sweepu S-metrem (radio na punkcie pomiaru, w oknie częstotliwość użytkownika).
// Pomijany, gdy w systemie nie ma rigctld.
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

// rigFreq: częstotliwość wprost z rigctld (osobne połączenie, bez sTRXdr).
func rigFreq(t *testing.T, port int) string {
	c, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", port), time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(2 * time.Second))
	fmt.Fprint(c, "f\n")
	l, _ := bufio.NewReader(c).ReadString('\n')
	return strings.TrimSpace(l)
}

func TestHamlibRealDummyAll(t *testing.T) {
	if _, err := exec.LookPath("rigctld"); err != nil {
		t.Skip("brak rigctld w PATH")
	}
	port, err := freePort(false)
	if err != nil {
		t.Fatal(err)
	}
	// -P RIG: PTT przez CAT, jak domyślnie u prawdziwych transceiverów (Dummy bez tego odrzuca PTT)
	rc := exec.Command("rigctld", "-m", "1", "-P", "RIG", "-T", "127.0.0.1", "-t", fmt.Sprint(port))
	if err := rc.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { rc.Process.Kill(); rc.Wait() }()
	time.Sleep(500 * time.Millisecond)
	useRadio(t, "hamlib", HamlibConf{Mode: "external", Host: "127.0.0.1", TCPPort: port})
	if _, err := catConnectSaved("test"); err != nil {
		t.Fatal(err)
	}
	defer cat.Disconnect()
	hlWait(t, "połączenie i odczyt FA, S-metra", 5*time.Second, func() bool { st := cat.State(); return st.Connected && st.FA > 0 && st.SM >= 0 })
	cat.Tune(3710000)
	hlWait(t, "strojenie", 3*time.Second, func() bool { return cat.State().FA == 3710000 && rigFreq(t, port) == "3710000" })
	for code, m := range hamlibModes {
		cat.SetMode(code)
		hlWait(t, "emisja "+m, 3*time.Second, func() bool { return cat.State().MD == code })
	}
	cat.SetPower(37)
	hlWait(t, "moc 37 W", 3*time.Second, func() bool { return cat.State().Power == 37 })
	if err := cat.Key(true); err != nil {
		t.Fatal(err)
	}
	hlWait(t, "PTT wł.", 3*time.Second, func() bool { return cat.State().TX == 1 })
	if err := cat.Key(false); err != nil {
		t.Fatal(err)
	}
	hlWait(t, "PTT wył.", 3*time.Second, func() bool { return cat.State().TX == 0 })
	// sweep S-metrem: punkt pomiaru w radiu, w oknie dalej częstotliwość użytkownika; odczyt S-metra po strojeniu
	fa, gen := cat.userTune()
	tt, ok := cat.sweepTune(3725000, gen)
	if !ok || !cat.waitTuned(tt, time.Second) {
		t.Fatal("sweep: strojenie punktu")
	}
	if got := rigFreq(t, port); got != "3725000" {
		t.Fatalf("sweep: radio na %s, oczekiwano 3725000", got)
	}
	if _, ok := cat.sweepSM(time.Now(), time.Second); !ok {
		t.Fatal("sweep: brak odczytu S-metra")
	}
	if cat.State().FA != fa {
		t.Fatalf("sweep: w oknie %d zamiast częstotliwości użytkownika %d", cat.State().FA, fa)
	}
	tt, _ = cat.sweepTune(fa, gen)
	if !cat.waitTuned(tt, time.Second) || rigFreq(t, port) != fmt.Sprint(fa) {
		t.Fatal("sweep: powrót na częstotliwość użytkownika")
	}
}
