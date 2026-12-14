package main

// t507: symulacja FTDX101D (socat, fałszywe radio Yaesu): połączenie, moduły FT8/PSK31/SSTV/CW/FM, MAIN/SUB.
// Sprawdza zasady: bez VS i FT (ustawienia), bez PR, PROC = PL001, w SUB strojenie przez FB i P1=1.
import (
	"os"
	"os/exec"
	"strings"
	"sync"
	"testing"
	"time"

	"go.bug.st/serial"
)

func TestSim101D(t *testing.T) {
	if _, err := exec.LookPath("socat"); err != nil {
		t.Skip("brak socat")
	}
	if testing.Short() {
		t.Skip("-short")
	}
	oldR := getConfig().Radio
	setConfig(func(c *Config) { switchRadio(c, "ftdx101d"); c.Radio.Scope = "none" })
	defer func() { setConfig(func(c *Config) { c.Radio = oldR }); resetDriver(); rxSub.Store(false) }()
	resetDriver()
	a, b := "/tmp/sim101-vA", "/tmp/sim101-vB"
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
	ans := map[string]string{"ID;": "ID0681;", "FA;": "FA014074000;", "FB;": "FB007074000;", "MD0;": "MD02;", "SM0;": "SM0050;",
		"TX;": "TX0;", "PC;": "PC050;", "PL;": "PL060;", "SH0;": "SH0010;", "RI0;": "RI00;", "IF;": "IF001014074000+000000200000;",
		"RM1;": "RM1050000;", "AC;": "AC000;", "KS;": "KS022;", "BI;": "BI0;", "ST;": "ST0;", "FN;": "FN0;", "FT;": "FT0;"}
	seen := map[string]bool{}
	var mu sync.Mutex
	var got []string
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
				body := strings.TrimSuffix(c, ";")
				if len(c) > 5 { // ustawienie: radio pamięta wartość (odczyt prefiksu oddaje ostatnio ustawioną)
					for k := len(body) - 1; k >= 2; k-- {
						if seen[body[:k]+";"] {
							ans[body[:k]+";"] = c
							break
						}
					}
				} else {
					seen[c] = true
				}
				if r, ok := ans[c]; ok {
					radio.Write([]byte(r))
				} else if len(c) <= 5 { // odczyt bez tabeli: echo z zerami
					radio.Write([]byte(strings.TrimSuffix(c, ";") + "0;"))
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
	time.Sleep(9 * time.Second)
	cat.Tune(14075500)
	time.Sleep(400 * time.Millisecond)
	for _, m := range []string{"ft8", "psk31", "sstv", "cw", "fm"} {
		if err := ModeEnter(m); err != nil {
			t.Errorf("moduł %s: %v", m, err)
		}
		time.Sleep(700 * time.Millisecond)
		ModeExit()
		time.Sleep(700 * time.Millisecond)
	}
	rxSub.Store(true)
	cat.Tune(7074000)
	cat.Set("NB01;")
	time.Sleep(600 * time.Millisecond)
	rxSub.Store(false)
	cat.Disconnect()
	time.Sleep(200 * time.Millisecond)
	mu.Lock()
	defer mu.Unlock()
	all := strings.Join(got, "")
	for _, c := range got {
		switch {
		case strings.HasPrefix(c, "VS") && len(c) > 3, strings.HasPrefix(c, "FT") && len(c) > 3:
			t.Errorf("zakazane ustawienie VFO: %s", c)
		case strings.HasPrefix(c, "PR") && len(c) > 4:
			t.Errorf("PR wysłane: %s", c)
		case c == "TX1;":
			t.Errorf("nadawanie bez PTT: %s", c)
		}
	}
	for _, w := range []string{"PL001;", "FB007074000;", "NB11;", "FA014075500;"} {
		if !strings.Contains(all, w) {
			t.Errorf("radio nie dostało %s", w)
		}
	}
}
