// SPDX-License-Identifier: GPL-3.0-only
package main

// 3.0.2: FTDX101D przez prawdziwe Cat + socat – CW kluczowane DTR portu CW (atrapa portu), bez KM5/KY5.

import (
	"os"
	"os/exec"
	"strings"
	"sync"
	"testing"
	"time"

	"go.bug.st/serial"
)

func TestSim101DCW(t *testing.T) {
	if _, err := exec.LookPath("socat"); err != nil {
		t.Skip("brak socat")
	}
	if testing.Short() {
		t.Skip("-short")
	}
	oldR := getConfig().Radio
	setConfig(func(c *Config) {
		switchRadio(c, "ftdx101d")
		c.Radio.Scope = "none"
		c.TX.Enabled, c.TX.MaxSec = true, 180
	})
	defer func() { setConfig(func(c *Config) { c.Radio = oldR }); resetDriver() }()
	resetDriver()
	a, b := "/tmp/sim101cw-vA", "/tmp/sim101cw-vB"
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
	radio.SetReadTimeout(20 * time.Millisecond)
	pck := "3" // 3.0.4: użytkownik ma PC KEYING = DTR (program tylko odczytuje)
	ans := map[string]string{"ID;": "ID0681;", "FA;": "FA014074000;", "FB;": "FB007074000;", "MD0;": "MD03;", "SM0;": "SM0050;",
		"TX;": "TX0;", "PC;": "PC050;", "PL;": "PL060;", "SH0;": "SH0010;", "RI0;": "RI00;", "IF;": "IF001014074000+000000200000;",
		"RM1;": "RM1050000;", "AC;": "AC000;", "KS;": "KS022;", "BI;": "BI1;", "ST;": "ST0;", "FN;": "FN0;", "FT;": "FT0;"}
	var mu sync.Mutex
	var got []string
	km, kyN := "", 0
	done := make(chan struct{})
	go func() {
		buf, acc := make([]byte, 512), ""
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
				case c == "EX020115;":
					radio.Write([]byte("EX020115" + pck + ";"))
				case strings.HasPrefix(c, "EX020115") && len(c) == 10:
					pck = c[8:9]
				case strings.HasPrefix(c, "KM5") && len(c) > 4:
					km = strings.TrimSuffix(strings.TrimPrefix(c, "KM5"), ";") // zapis: bez odpowiedzi
				case c == "KM5;":
					radio.Write([]byte("KM5" + km + ";"))
				case c == "KY5;":
					mu.Lock()
					kyN++
					first := kyN == 1
					mu.Unlock()
					if first {
						radio.Write([]byte("?;")) // pierwsze odtworzenie radio odrzuca
					}
				default:
					if r, ok := ans[c]; ok {
						radio.Write([]byte(r))
					} else if len(c) <= 5 {
						radio.Write([]byte(strings.TrimSuffix(c, ";") + "0;"))
					}
				}
			}
		}
	}()
	defer close(done)
	catModemLines = false
	defer func() { catModemLines = true }()
	if err := cat.Connect(a, 38400, 1, false); err != nil {
		t.Fatal(err)
	}
	defer cat.Disconnect()
	time.Sleep(9 * time.Second)
	fl := &fakeLine{}
	oldOpen := cwPortOpen
	cwPortOpen = func(string) (cwLine, error) { return fl, nil }
	defer func() { cwPortOpen = oldOpen }()
	oldPort := getConfig().CW.Port
	setConfig(func(c *Config) { c.CW.Port = "TESTCW" })
	defer setConfig(func(c *Config) { c.CW.Port = oldPort })
	if err := ModeEnter("cw"); err != nil {
		t.Fatal(err)
	}
	defer ModeExit()
	if !cwPortReady() {
		t.Fatalf("port CW nieprzygotowany: %q", cwPort.err)
	}
	if _, err := CWSend("TEST", 22); err != nil {
		t.Fatal(err)
	}
	time.Sleep(3 * time.Second)
	cwStop()
	ModeExit()
	time.Sleep(1500 * time.Millisecond)
	if cwPortReady() {
		t.Error("po wyłączeniu modułu port CW powinien być zamknięty")
	}
	mu.Lock()
	defer mu.Unlock()
	all := strings.Join(got, "")
	if !strings.Contains(all, "EX020115;") {
		t.Errorf("brak odczytu PC KEYING (EX020115): %s", all)
	}
	if strings.Contains(strings.ReplaceAll(all, "EX020115;", ""), "EX020115") {
		t.Errorf("3.0.4: program nie powinien zapisywać PC KEYING (EX020115): %s", all)
	}
	for _, w := range []string{"KM5", "KY5", "TX1;"} {
		if strings.Contains(all, w) {
			t.Errorf("w CW przez DTR radio nie powinno dostać %s: %s", w, all)
		}
	}
	fl.mu.Lock()
	on := 0
	for _, e := range fl.ev {
		if e.on {
			on++
		}
	}
	last := len(fl.ev) > 0 && fl.ev[len(fl.ev)-1].on
	fl.mu.Unlock()
	if on < 5 || last {
		t.Errorf("DTR: %d włączeń, stan końcowy ON=%v", on, last)
	}
}
