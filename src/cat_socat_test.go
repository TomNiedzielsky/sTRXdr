//go:build linux

// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"os"
	"os/exec"
	"strings"
	"sync"
	"testing"
	"time"

	"go.bug.st/serial"
)

// Test z wirtualną parą portów (socat): panel <-> „radio”.
func TestCatSocat(t *testing.T) {
	if _, err := exec.LookPath("socat"); err != nil {
		t.Skip("brak socat")
	}
	a, b := "/tmp/widmo-vA", "/tmp/widmo-vB"
	cmd := exec.Command("socat", "pty,raw,echo=0,link="+a, "pty,raw,echo=0,link="+b)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer cmd.Process.Kill()
	for i := 0; i < 50; i++ {
		if _, err := os.Stat(b); err == nil {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	radio, err := serial.Open(b, &serial.Mode{BaudRate: 38400})
	if err != nil {
		t.Fatal(err)
	}
	defer radio.Close()
	radio.SetReadTimeout(50 * time.Millisecond)
	var mu sync.Mutex
	var got []string
	vfo := "003750000"
	done := make(chan struct{})
	go func() { // fałszywe radio
		buf, acc := make([]byte, 256), ""
		for {
			select {
			case <-done:
				return
			default:
			}
			n, _ := radio.Read(buf)
			acc += string(buf[:n])
			for {
				i := strings.IndexByte(acc, ';')
				if i < 0 {
					break
				}
				c := acc[:i+1]
				acc = acc[i+1:]
				mu.Lock()
				got = append(got, c)
				mu.Unlock()
				switch {
				case c == "FA;":
					radio.Write([]byte("FA" + vfo + ";"))
				case c == "MD0;":
					radio.Write([]byte("MD01;"))
				case c == "SM0;":
					radio.Write([]byte("SM0123;")) // p. 20: SM P1 P2P2P2 (000–255)
				case strings.HasPrefix(c, "FA") && len(c) == 12:
					vfo = c[2:11]
				}
			}
		}
	}()
	defer close(done)
	catModemLines = false
	defer func() { catModemLines = true }()
	if err := cat.Connect(a, 38400, 2, false); err != nil {
		t.Fatal(err)
	}
	defer cat.Disconnect()
	time.Sleep(700 * time.Millisecond)
	if st := cat.State(); st.FA != 3750000 || st.MD != "1" {
		t.Fatalf("odczyt FA/MD: %+v", st)
	}
	for _, hz := range []uint32{3741400, 3741450, 3741500} { // szybkie strojenie – koalescencja
		cat.Tune(hz)
	}
	time.Sleep(900 * time.Millisecond)
	if st := cat.State(); st.FA != 3741500 {
		t.Fatalf("po strojeniu FA=%d", st.FA)
	}
	if err := cat.write("TX1;"); err == nil {
		t.Fatal("TX1; nie został zablokowany")
	}
	if st := cat.State(); st.SM != 123 {
		t.Fatalf("S-metr: %d", st.SM)
	}
	// polecenia v0.3 (formaty z instrukcji CAT 2306-C, patrz cat.go)
	cat.SetMode("3")
	cat.SetWidth(10)
	cat.SetPower(50)
	cat.SetClar(true, -120)
	cat.MemRecall(1)
	cat.Band("05")
	time.Sleep(600 * time.Millisecond)
	// PTT: tylko Key() (kontroler PTT); rozłączenie przy nadawaniu = najpierw TX0;
	if err := cat.Key(true); err != nil {
		t.Fatal(err)
	}
	time.Sleep(100 * time.Millisecond)
	cat.Disconnect()
	time.Sleep(150 * time.Millisecond)
	mu.Lock()
	defer mu.Unlock()
	want := []string{"MD03;", "SH0010;", "PC050;", "CF001-0120;", "CF00010000;", "MC001;", "BS05;", "TX1;", "TX0;"}
	for _, w := range want {
		ok := false
		for _, c := range got {
			ok = ok || c == w
		}
		if !ok {
			t.Fatalf("radio nie dostało %q (%v)", w, got)
		}
	}
	if got[len(got)-1] != "TX0;" {
		t.Fatalf("ostatnia ramka przed rozłączeniem powinna być TX0;, jest %q", got[len(got)-1])
	}
	sawTune := false
	for _, c := range got {
		if !catAllowedCmd(c) && !catKeyRe.MatchString(c) { // TX0/TX1 wolno tylko przez Key()
			t.Fatalf("radio dostało niedozwolone %q", c)
		}
		if c == "FA003741500;" {
			sawTune = true
		}
	}
	if !sawTune {
		t.Fatalf("brak FA003741500; w %v", got)
	}
	t.Logf("radio odebrało %d ramek, np. %v", len(got), got[:min(8, len(got))])
}
