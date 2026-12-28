package main

// Test identyczności IC-7300 (sTRXdr 2.0.0 vs sTRXdr 1.0.6-beta): te same bajty CI-V do radia (socat, ten sam skrypt)
// i te same ramki widma z danych CI-V 27 00. Wzorzec: testdata/ident_ic7300_*.json (z 1.0.6-beta).
import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"os"
	"os/exec"
	"sort"
	"sync"
	"testing"
	"time"

	"go.bug.st/serial"
)

func identICScopeFrames() map[string]string {
	res := map[string]string{}
	var mu sync.Mutex
	key := ""
	setCivScopeSink(func(p []byte, a, b uint32, c bool) {
		pts := make([]float64, len(p))
		for i, v := range p {
			pts[i] = float64(v)
		}
		f := prepFrame(pts, a, b, c)
		f.VFOA, f.VFOB, f.SMeter = 0, 0, 0 // stan CAT z innych testów nie wpływa na porównanie ramek
		mu.Lock()
		res[key] = fmt.Sprintf("%d %d %v %08x %08x", a, b, c, crc32.ChecksumIEEE(f.Wire(false, false)), crc32.ChecksumIEEE(f.Wire(false, true)))
		mu.Unlock()
	})
	defer setCivScopeSink(nil)
	for _, cs := range []struct {
		mode, center, span string
	}{{"00", "00 00 10 14 00", "00 50 02 00 00"}, {"00", "00 00 07 07 00", "00 00 01 00 00"}, {"01", "00 00 00 14 00", "00 00 35 14 00"}, {"00", "00 00 50 03 00", "00 00 05 00 00"}} {
		d := newIC7300(0x94)
		mu.Lock()
		key = cs.mode + "|" + cs.center + "|" + cs.span
		mu.Unlock()
		in := civIn("27 00 00 01 11 " + cs.mode + " " + cs.center + " " + cs.span + " 00")
		pts := 0
		for seq := 2; seq <= 11; seq++ {
			n := 50
			if seq == 11 {
				n = 25
			}
			body := fmt.Sprintf("27 00 00 %02d 11", seq)
			for i := 0; i < n; i++ {
				body += fmt.Sprintf(" %02X", (pts+i*7)%161)
			}
			pts += n
			in = append(in, civIn(body)...)
		}
		decodeAll(d, in)
		time.Sleep(50 * time.Millisecond)
	}
	return res
}

func TestIdentIC7300(t *testing.T) {
	out := os.Getenv("IDENT_IC")
	if _, err := exec.LookPath("socat"); err != nil {
		t.Skip("brak socat")
	}
	if testing.Short() {
		t.Skip("-short")
	}
	oldR := getConfig().Radio
	setConfig(func(c *Config) { c.Radio.Model, c.Radio.Scope = "ic7300", "builtin" }) // jak w 1.0.6: widmo z radia
	resetDriver()
	defer func() { setConfig(func(c *Config) { c.Radio = oldR }); resetDriver() }()
	frames := identICScopeFrames()

	a, b := ptyPaths(t)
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
	radio, err := serial.Open(b, &serial.Mode{BaudRate: 115200})
	if err != nil {
		t.Fatal(err)
	}
	defer radio.Close()
	radio.SetReadTimeout(20 * time.Millisecond)
	var mu sync.Mutex
	got := map[string]int{}
	var order []string
	done := make(chan struct{})
	go func() { // fałszywe IC-7300: częstotliwość, tryb, S-metr, reszta = FB (OK)
		buf, acc := make([]byte, 512), []byte{}
		for {
			select {
			case <-done:
				return
			default:
			}
			n, _ := radio.Read(buf)
			acc = append(acc, buf[:n]...)
			for {
				i := -1
				for k, v := range acc {
					if v == 0xFD {
						i = k
						break
					}
				}
				if i < 0 {
					break
				}
				fr := acc[:i+1]
				acc = acc[i+1:]
				if len(fr) < 6 || fr[0] != 0xFE {
					continue
				}
				h := hex.EncodeToString(fr)
				mu.Lock()
				got[h]++
				if got[h] == 1 {
					order = append(order, h)
				}
				mu.Unlock()
				body := fr[4 : len(fr)-1]
				rep := []byte{0xFB}
				switch {
				case len(body) == 1 && body[0] == 0x03:
					rep = []byte{0x03, 0x00, 0x40, 0x07, 0x14, 0x00}
				case len(body) == 1 && body[0] == 0x04:
					rep = []byte{0x04, 0x01, 0x01}
				case len(body) == 2 && body[0] == 0x15:
					rep = []byte{0x15, body[1], 0x01, 0x20}
				case len(body) == 2 && body[0] == 0x1C:
					rep = []byte{0x1C, body[1], 0x00}
				}
				radio.Write(append(append([]byte{0xFE, 0xFE, 0xE0, 0x94}, rep...), 0xFD))
			}
		}
	}()
	defer close(done)
	catModemLines = false
	defer func() { catModemLines = true }()
	if err := cat.Connect(a, 115200, 1, false); err != nil {
		t.Fatal(err)
	}
	time.Sleep(6 * time.Second)
	cat.Tune(14075500)
	time.Sleep(400 * time.Millisecond)
	cat.Set("PC045;")
	cat.Set("NB01;")
	time.Sleep(400 * time.Millisecond)
	for _, m := range []string{"ft8", "psk31", "sstv"} {
		ModeEnter(m)
		time.Sleep(600 * time.Millisecond)
		cat.Set("PL060;")
		time.Sleep(300 * time.Millisecond)
		ModeExit()
		time.Sleep(600 * time.Millisecond)
	}
	cat.Disconnect()
	time.Sleep(200 * time.Millisecond)
	mu.Lock()
	kinds := append([]string(nil), order...)
	mu.Unlock()
	sort.Strings(kinds)
	res := map[string]any{"frames": frames, "civ": kinds}
	if out != "" {
		b2, _ := json.MarshalIndent(res, "", " ")
		os.WriteFile(out, b2, 0644)
		return
	}
	var want struct {
		Frames map[string]string `json:"frames"`
		CIV    []string          `json:"civ"`
	}
	b2, err := os.ReadFile("testdata/ident_ic7300.json")
	if err != nil {
		t.Fatal(err)
	}
	json.Unmarshal(b2, &want)
	if fmt.Sprint(want.Frames) != fmt.Sprint(frames) {
		t.Errorf("ramki widma IC-7300 różne:\n%v\nwzorzec:\n%v", frames, want.Frames)
	}
	gs, ws := map[string]bool{}, map[string]bool{}
	for _, k := range kinds {
		gs[k] = true
	}
	for _, k := range want.CIV {
		ws[k] = true
		if !gs[k] {
			t.Errorf("ramka CI-V z 1.0.6 nie wysłana: %s", k)
		}
	}
	for _, k := range kinds {
		if !ws[k] {
			t.Errorf("nowa ramka CI-V (nie było w 1.0.6): %s", k)
		}
	}
}
