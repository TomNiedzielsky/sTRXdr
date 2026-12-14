// SPDX-License-Identifier: GPL-3.0-only
package main

// FTDX101D przez prawdziwe Cat + socat: radio odrzuca pierwsze KY5 („?;”) jak w logach testerów, odpowiada na KM5;.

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
	if _, err := CWSend("TEST", 22); err != nil {
		t.Fatal(err)
	}
	time.Sleep(3 * time.Second)
	cwStop()
	time.Sleep(300 * time.Millisecond)
	mu.Lock()
	defer mu.Unlock()
	all := strings.Join(got, "")
	for _, w := range []string{"KM5 TEST};", "KM5;", "KY5;"} {
		if !strings.Contains(all, w) {
			t.Errorf("radio nie dostało %s: %s", w, all)
		}
	}
	if kyN != 2 {
		t.Errorf("KY5 po odrzuceniu powinno być ponowione raz (łącznie 2), jest %d", kyN)
	}
	if strings.Contains(all, "TX1;") {
		t.Error("w CW nie wolno TX1")
	}
}
