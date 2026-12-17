// SPDX-License-Identifier: GPL-3.0-only
package main

// 3.0.4 (t1059u): PC KEYING przy wejściu do modułu CW na FTDX101D/FTDX10 – prawdziwe Cat przez socat i atrapa radia.
// Program tylko odczytuje PC KEYING: DTR – port CW gotowy; inna wartość albo brak odpowiedzi – komunikat cw_pckey
// i port niegotowy. Nigdy nie zapisuje EX020115/EX020116 (ani przy wejściu, ani przy wyjściu).

import (
	"os"
	"os/exec"
	"strings"
	"sync"
	"testing"
	"time"

	"go.bug.st/serial"
)

func TestCWPCKeyingEnter(t *testing.T) {
	if _, err := exec.LookPath("socat"); err != nil {
		t.Skip("brak socat")
	}
	for _, tc := range []struct {
		radio  string
		md     string // emisja radia przed modułem
		pck    string // PC KEYING w radiu ("" = radio nie odpowiada na odczyt)
		wantOK bool
	}{
		{"ftdx101d", "MD02", "3", true},
		{"ftdx10", "MD02", "3", true},
		{"ftdx101d", "MD03", "3", true}, // radio już na CW
		{"ftdx10", "MD07", "3", true},
		{"ftdx101d", "MD02", "0", false}, // OFF – komunikat cw_pckey
		{"ftdx10", "MD03", "2", false},   // RTS – komunikat cw_pckey
		{"ftdx101d", "MD02", "", false},  // brak odpowiedzi – jak nie DTR
		{"ftdx10", "MD02", "", false},
	} {
		radio := tc.radio
		oldR, oldPort := getConfig().Radio, getConfig().CW.Port
		setConfig(func(c *Config) {
			switchRadio(c, radio)
			c.Radio.Scope = "none"
			c.TX.Enabled = true
			c.CW.Port = "TESTCW"
		})
		resetDriver()
		a, b := "/tmp/pck-vA-"+radio, "/tmp/pck-vB-"+radio
		cmd := exec.Command("socat", "pty,raw,echo=0,link="+a, "pty,raw,echo=0,link="+b)
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		for i := 0; i < 50; i++ {
			if _, err := os.Stat(b); err == nil {
				break
			}
			time.Sleep(50 * time.Millisecond)
		}
		rp, err := serial.Open(b, &serial.Mode{BaudRate: 38400})
		if err != nil {
			t.Fatal(err)
		}
		rp.SetReadTimeout(20 * time.Millisecond)
		pkID, id := "020115", "ID0681;"
		if radio == "ftdx10" {
			pkID, id = "020116", "ID0761;"
		}
		var mu sync.Mutex
		md, reads, writes := tc.md, 0, 0
		ans := map[string]string{"ID;": id, "FA;": "FA014074000;", "TX;": "TX0;", "PC;": "PC050;", "PL;": "PL060;", "SH0;": "SH0010;", "BI;": "BI1;"}
		done := make(chan struct{})
		go func() {
			buf, acc := make([]byte, 512), ""
			for {
				select {
				case <-done:
					return
				default:
				}
				n, _ := rp.Read(buf)
				acc += string(buf[:n])
				for {
					i := strings.IndexByte(acc, ';')
					if i < 0 {
						break
					}
					c := acc[:i+1]
					acc = acc[i+1:]
					mu.Lock()
					switch {
					case c == "EX"+pkID+";":
						reads++
						if tc.pck != "" {
							rp.Write([]byte("EX" + pkID + tc.pck + ";"))
						}
					case strings.HasPrefix(c, "EX"+pkID) && len(c) == 10:
						writes++
					case c == "MD0;":
						rp.Write([]byte(md + ";"))
					case strings.HasPrefix(c, "MD0") && len(c) == 5:
						md = c[:4]
					default:
						if r, ok := ans[c]; ok {
							rp.Write([]byte(r))
						} else if len(c) <= 5 {
							rp.Write([]byte(strings.TrimSuffix(c, ";") + "0;"))
						}
					}
					mu.Unlock()
				}
			}
		}()
		fl := &fakeLine{}
		oldOpen := cwPortOpen
		cwPortOpen = func(string) (cwLine, error) { return fl, nil }
		catModemLines = false
		if err := cat.Connect(a, 38400, 1, false); err != nil {
			t.Fatal(err)
		}
		time.Sleep(9 * time.Second)
		if err := ModeEnter("cw"); err != nil {
			t.Fatal(err)
		}
		time.Sleep(1500 * time.Millisecond)
		cwPort.Lock()
		perr := cwPort.err
		cwPort.Unlock()
		mu.Lock()
		rd, wr, mdIn := reads, writes, md
		mu.Unlock()
		if mdIn != "MD03" {
			t.Errorf("%s %s: po wejściu emisja %s, oczekiwano MD03", radio, tc.md, mdIn)
		}
		if rd == 0 {
			t.Errorf("%s: program nie odczytał PC KEYING", radio)
		}
		if tc.wantOK && (perr != "" || !cwPortReady()) {
			t.Errorf("%s pck=%q: err=%q, port gotowy=%v (oczekiwano gotowego)", radio, tc.pck, perr, cwPortReady())
		}
		if !tc.wantOK && (perr != "cw_pckey" || cwPortReady()) {
			t.Errorf("%s pck=%q: err=%q, port gotowy=%v (oczekiwano cw_pckey i portu niegotowego)", radio, tc.pck, perr, cwPortReady())
		}
		if _, ok := getConfig().Modes.Saved[cwPCKey]; ok {
			t.Errorf("%s: PC KEYING trafił do Modes.Saved", radio)
		}
		if wr != 0 {
			t.Errorf("%s: program zapisał PC KEYING %d razy przy wejściu", radio, wr)
		}
		ModeExit()
		time.Sleep(2500 * time.Millisecond)
		mu.Lock()
		wr, mdOut := writes, md
		mu.Unlock()
		if wr != 0 {
			t.Errorf("%s %s: program zapisał PC KEYING %d razy (wejście/wyjście)", radio, tc.md, wr)
		}
		if mdOut != tc.md {
			t.Errorf("%s %s: po wyjściu emisja %s", radio, tc.md, mdOut)
		}
		if cwPortReady() {
			t.Errorf("%s: po wyjściu port CW powinien być zamknięty", radio)
		}
		cat.Disconnect()
		close(done)
		rp.Close()
		cmd.Process.Kill()
		cwPortOpen = oldOpen
		cwPortClose()
		catModemLines = true
		setConfig(func(c *Config) { c.Radio = oldR; c.CW.Port = oldPort })
		resetDriver()
		time.Sleep(300 * time.Millisecond)
	}
}
