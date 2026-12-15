// SPDX-License-Identifier: GPL-3.0-only
package main

// PC KEYING przy wejściu do modułu CW na FTDX101D/FTDX10 – prawdziwe Cat przez socat i atrapa radia.
// Atrapa przyjmuje ustawienie PC KEYING dopiero od acceptFrom-tego razu (0 = nigdy) i – jak FTDX101D w logu testera
// z 15.12.2026 – odrzuca je („?;”) zawsze, gdy radio stoi na emisji CW (MD03/MD07).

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
		radio      string
		md         string // emisja radia przed modułem
		acceptFrom int
		wantDTR    bool
	}{
		{"ftdx101d", "MD02", 1, true}, // USB: radio przyjmuje od razu (przed MD03)
		{"ftdx10", "MD02", 1, true},
		{"ftdx101d", "MD03", 1, true}, // radio już na CW: zapis na chwilę na USB
		{"ftdx10", "MD07", 1, true},
		{"ftdx101d", "MD02", 2, true}, // pierwsze ustawienie pominięte – ponowienie
		{"ftdx10", "MD02", 2, true},
		{"ftdx101d", "MD02", 0, false}, // radio nie przyjmuje – komunikat cw_pckey
		{"ftdx10", "MD02", 0, false},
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
		pck, sets, md, inCW := "0", 0, tc.md, 0
		var got []string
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
					got = append(got, c)
					switch {
					case c == "EX"+pkID+";":
						rp.Write([]byte("EX" + pkID + pck + ";"))
					case strings.HasPrefix(c, "EX"+pkID) && len(c) == 10:
						if md == "MD03" || md == "MD07" {
							inCW++
							rp.Write([]byte("?;"))
							break
						}
						sets++
						if tc.acceptFrom > 0 && sets >= tc.acceptFrom {
							pck = c[8:9]
						}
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
		mu.Lock()
		v, n, mdIn := pck, sets, md
		mu.Unlock()
		if mdIn != "MD03" {
			t.Errorf("%s %s: po wejściu emisja %s, oczekiwano MD03", radio, tc.md, mdIn)
		}
		cwPort.Lock()
		perr := cwPort.err
		cwPort.Unlock()
		if tc.wantDTR && (v != "3" || perr != "" || !cwPortReady()) {
			t.Errorf("%s acceptFrom=%d: po wejściu PC KEYING=%s, err=%q, port gotowy=%v", radio, tc.acceptFrom, v, perr, cwPortReady())
		}
		if !tc.wantDTR && (v == "3" || perr != "cw_pckey" || cwPortReady() || n != 2) {
			t.Errorf("%s: radio nie przyjmuje – PC KEYING=%s, err=%q, port gotowy=%v, ustawień=%d (oczekiwano cw_pckey i 2 prób)", radio, v, perr, cwPortReady(), n)
		}
		if s := getConfig().Modes.Saved[cwPCKey]; s != cwPCKey+"0" {
			t.Errorf("%s: zapamiętane PC KEYING %q", radio, s)
		}
		ModeExit()
		time.Sleep(2500 * time.Millisecond)
		mu.Lock()
		all := strings.Join(got, "")
		vOut, mdOut, rej := pck, md, inCW
		mu.Unlock()
		if vOut != "0" || mdOut != tc.md {
			t.Errorf("%s %s: po wyjściu PC KEYING=%s emisja %s (oczekiwano 0 i %s)", radio, tc.md, vOut, mdOut, tc.md)
		}
		if rej != 0 {
			t.Errorf("%s %s: program zapisał PC KEYING %d razy w emisji CW", radio, tc.md, rej)
		}
		if !strings.Contains(all, "EX"+pkID+"3;") {
			t.Errorf("%s: radio nie dostało ustawienia DTR: %s", radio, all)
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
