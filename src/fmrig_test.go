// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"fmt"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"go.bug.st/serial"
)

// fakeYaesu: atrapa radia Yaesu na porcie szeregowym (protokół CAT: ramki zakończone ';').
// Zasady z instrukcji CAT: OS działa tylko w FM (poza FM radio odpowiada „?;”), ustawienia nie dają odpowiedzi,
// odczyty tak. Numer EX „RPT SHIFT (28 MHz)” zależy od modelu (FT-710 010318, FTDX101D 010315, FTDX10 010317).
type fakeYaesu struct {
	serial.Port
	mu       sync.Mutex
	buf      string
	out      chan []byte
	fa       uint32
	md       string
	os, ct   int
	cn       int
	shift    int
	faDigits int
	exShift  string
	idAns    string
	mem      map[string]string
	bands    map[string]string // pamięć pasm radia: pasmo → „częstotliwość emisja” (nil = bez przycisków pasm)
	Rejected []string
	Got      []string
}

func newFakeYaesu(id string) *fakeYaesu {
	f := &fakeYaesu{out: make(chan []byte, 4096), fa: 14074000, md: "C", cn: 12, shift: 100, faDigits: 9, exShift: "010318", idAns: "ID0800",
		mem: map[string]string{"PC": "PC050", "SH0": "SH0016", "PL": "PL001", "MG": "MG050", "AO": "AO000", "IS0": "IS00+0000"}}
	switch id {
	case "ftdx101d":
		f.exShift, f.idAns = "010315", "ID0681"
	case "ftdx10":
		f.exShift, f.idAns = "010317", "ID0761"
	case "ftdx3000":
		f.faDigits, f.idAns = 8, "ID0460"
	}
	return f
}

func (f *fakeYaesu) SetReadTimeout(time.Duration) error { return nil }
func (f *fakeYaesu) SetDTR(bool) error                  { return nil }
func (f *fakeYaesu) SetRTS(bool) error                  { return nil }
func (f *fakeYaesu) Close() error                       { return nil }
func (f *fakeYaesu) ResetInputBuffer() error            { return nil }
func (f *fakeYaesu) ResetOutputBuffer() error           { return nil }

func (f *fakeYaesu) Read(b []byte) (int, error) {
	select {
	case d := <-f.out:
		return copy(b, d), nil
	case <-time.After(20 * time.Millisecond):
		return 0, nil
	}
}

func (f *fakeYaesu) reply(s string) { f.out <- []byte(s + ";") }

func (f *fakeYaesu) Write(p []byte) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.buf += string(p)
	for {
		i := strings.IndexByte(f.buf, ';')
		if i < 0 {
			return len(p), nil
		}
		fr := f.buf[:i]
		f.buf = f.buf[i+1:]
		f.Got = append(f.Got, fr)
		f.frame(fr)
	}
}

func (f *fakeYaesu) frame(b string) {
	num := func(s string) uint32 { n, _ := strconv.ParseUint(s, 10, 32); return uint32(n) }
	switch {
	case b == "ID":
		f.reply(f.idAns)
	case b == "FA":
		f.reply(fmt.Sprintf("FA%0*d", f.faDigits, f.fa))
	case strings.HasPrefix(b, "FA") && len(b) == 2+f.faDigits:
		f.saveBand()
		f.fa = num(b[2:])
	case strings.HasPrefix(b, "BS") && f.bands != nil:
		f.saveBand()
		if x := strings.Fields(f.bands[map[string]string{"BS03": "40", "BS05": "20"}[b]]); len(x) == 2 {
			f.fa, f.md = num(x[0]), x[1]
		}
	case b == "MD0":
		f.reply("MD0" + f.md)
	case strings.HasPrefix(b, "MD0") && len(b) == 4:
		f.md = b[3:]
	case b == "OS0":
		f.reply(fmt.Sprintf("OS0%d", f.os))
	case strings.HasPrefix(b, "OS0") && len(b) == 4:
		if f.md != "4" { // instrukcja CAT: OS tylko w trybie FM
			f.Rejected = append(f.Rejected, b)
			f.reply("?")
			return
		}
		f.os = int(num(b[3:]))
	case b == "CT0":
		f.reply(fmt.Sprintf("CT0%d", f.ct))
	case strings.HasPrefix(b, "CT0") && len(b) == 4:
		f.ct = int(num(b[3:]))
	case b == "CN00":
		f.reply(fmt.Sprintf("CN00%03d", f.cn))
	case strings.HasPrefix(b, "CN00") && len(b) == 7:
		f.cn = int(num(b[4:]))
	case b == "EX"+f.exShift:
		f.reply(fmt.Sprintf("EX%s%04d", f.exShift, f.shift))
	case strings.HasPrefix(b, "EX"+f.exShift) && len(b) == 12:
		f.shift = int(num(b[8:]))
	default:
		for k, v := range f.mem {
			if b == k {
				f.reply(v)
			}
		}
	}
}

// saveBand: radio zapisuje częstotliwość i emisję w pamięci pasma, z którego schodzi.
func (f *fakeYaesu) saveBand() {
	if f.bands != nil {
		f.bands[BandOfR1(f.fa)] = fmt.Sprintf("%d %s", f.fa, f.md)
	}
}

func (f *fakeYaesu) state() (fa uint32, md string, os, ct, cn, shift int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.fa, f.md, f.os, f.ct, f.cn, f.shift
}

// fmUISequence: dokładnie to, co robi przycisk „Ustaw radio” w panelu (web/v1.js, fmApply): kolejność i odstępy 250 ms.
func fmUISequence(fHz uint32, dir, kHz, tone int, enc bool) []string {
	seq := []string{"MD04;", fmt.Sprintf("FA%09d;", fHz), fmt.Sprintf("OS0%d;", dir)}
	if dir != 0 {
		seq = append(seq, fmt.Sprintf("EX010318%04d;", kHz))
	}
	e := 0
	if enc {
		e = 2
	}
	return append(seq, fmt.Sprintf("CN00%03d;", tone), fmt.Sprintf("CT0%d;", e))
}

func waitUntil(d time.Duration, cond func() bool) bool {
	end := time.Now().Add(d)
	for time.Now().Before(end) {
		if cond() {
			return true
		}
		time.Sleep(10 * time.Millisecond)
	}
	return cond()
}

// fmTestDir: osobny folder danych na czas testu. Przed jego zmianą czeka na koniec kopii ustawień radia, która po
// połączeniu robi się w tle (cat.attach) – inaczej kopia pisałaby do folderu następnego testu.
func fmTestDir(t *testing.T) {
	old := dataDirOverride
	dataDirOverride = t.TempDir()
	t.Cleanup(func() {
		buf := make([]byte, 1<<20)
		if !waitUntil(12*time.Second, func() bool {
			return !strings.Contains(string(buf[:runtime.Stack(buf, true)]), "(*Cat).attach.func")
		}) {
			t.Error("kopia ustawień radia nie skończyła się po rozłączeniu")
		}
		cat.State() // blokada cat.mu: kopia bierze ją po odczycie folderu, więc zmiana niżej jest na pewno po nim (-race)
		dataDirOverride = old
	})
}

func TestFM10YaesuFakeRadio(t *testing.T) {
	for _, id := range []string{"ft710", "ftdx10", "ftdx101d", "ftdx3000"} {
		t.Run(id, func(t *testing.T) {
			fmTestDir(t)
			loadConfig()
			setConfig(func(c *Config) { c.Radio.Model = id })
			resetDriver()
			f := newFakeYaesu(id)
			if err := cat.attach(f, "FAKE", 38400, 2, false, false); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { cat.Disconnect() })
			if !waitUntil(10*time.Second, func() bool { return cat.State().FA == 14074000 }) {
				t.Fatalf("brak odczytu FA: %d", cat.State().FA)
			}
			if err := ModeEnter("fm"); err != nil {
				t.Fatal(err)
			}
			if _, md, _, _, _, _ := f.state(); md != "4" {
				t.Fatalf("po włączeniu modułu radio nie jest w FM: MD0%s", md)
			}
			// „Ustaw radio” – ramki jak z panelu, odstęp 250 ms
			for i, s := range fmUISequence(29620000, 2, 100, 12, true) {
				if i > 0 {
					time.Sleep(250 * time.Millisecond)
				}
				if err := cat.Set(s); err != nil && id != "ftdx3000" {
					t.Errorf("Set(%s): %v", s, err)
				}
			}
			ok := waitUntil(10*time.Second, func() bool { fa, _, _, ct, _, _ := f.state(); return fa == 29620000 && (ct == 2 || id == "ftdx3000") })
			fa, md, os, ct, _, _ := f.state()
			if !ok || md != "4" {
				t.Fatalf("radio nie ustawiło przemiennika: FA=%d MD0%s (ramki: %v)", fa, md, f.Got)
			}
			if id != "ftdx3000" && (os != 2 || ct != 2) {
				t.Errorf("OS=%d CT=%d, chcę 2/2 (odrzucone: %v)", os, ct, f.Rejected)
			}
			// wyłączenie modułu = powrót do poprzednich ustawień
			ModeExit()
			okb := waitUntil(10*time.Second, func() bool { fa, md, _, _, _, _ := f.state(); return fa == 14074000 && md == "C" })
			fa, md, os, ct, cn, sh := f.state()
			if !okb {
				t.Fatalf("po wyłączeniu modułu radio nie wróciło: FA=%d MD0%s (chcę 14074000 / C); ramki: %v", fa, md, f.Got)
			}
			if id != "ftdx3000" && (os != 0 || ct != 0 || cn != 12 || sh != 100) {
				t.Errorf("po wyjściu OS=%d CT=%d CN=%d shift=%d, chcę 0/0/12/100", os, ct, cn, sh)
			}
		})
	}
}

// fakeIcom: atrapa Icoma (CI-V): częstotliwość, tryb + DATA, offset przemiennika (25 01 + 0F split).
type fakeIcom struct {
	serial.Port
	mu         sync.Mutex
	buf        []byte
	out        chan []byte
	fa, offFa  uint32
	mode, fil  byte
	data, dfil byte
	split      byte
	offMd      [3]byte // drugi VFO: emisja, DATA, filtr (26 01)
	Got        []string
}

func newFakeIcom() *fakeIcom {
	return &fakeIcom{out: make(chan []byte, 4096), fa: 14074000, mode: 0x01, fil: 1, data: 1, dfil: 1,
		offFa: 14200000, offMd: [3]byte{0x01, 0, 1}} // drugi VFO: 14,200 USB
}

func (f *fakeIcom) SetReadTimeout(time.Duration) error { return nil }
func (f *fakeIcom) SetDTR(bool) error                  { return nil }
func (f *fakeIcom) SetRTS(bool) error                  { return nil }
func (f *fakeIcom) Close() error                       { return nil }
func (f *fakeIcom) ResetInputBuffer() error            { return nil }
func (f *fakeIcom) ResetOutputBuffer() error           { return nil }

func (f *fakeIcom) Read(b []byte) (int, error) {
	select {
	case d := <-f.out:
		return copy(b, d), nil
	case <-time.After(20 * time.Millisecond):
		return 0, nil
	}
}

func (f *fakeIcom) Write(p []byte) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.buf = append(f.buf, p...)
	for {
		i := -1
		for j, x := range f.buf {
			if x == 0xFD {
				i = j
				break
			}
		}
		if i < 0 {
			return len(p), nil
		}
		fr := append([]byte(nil), f.buf[:i+1]...)
		f.buf = f.buf[i+1:]
		f.Got = append(f.Got, fmt.Sprintf("% X", fr))
		if len(fr) >= 6 && fr[0] == 0xFE && fr[1] == 0xFE {
			f.frame(fr[2], fr[4], fr[5:len(fr)-1])
		}
	}
}

func (f *fakeIcom) reply(addr byte, cmd byte, data ...byte) {
	r := append([]byte{0xFE, 0xFE, civCtl, addr, cmd}, data...)
	f.out <- append(r, 0xFD)
}

func (f *fakeIcom) frame(addr, cmd byte, p []byte) {
	switch {
	case cmd == 0x03 && len(p) == 0:
		f.reply(addr, 0x03, freqBCD(f.fa)...)
	case cmd == 0x05 && len(p) == 5:
		f.fa, _ = unfreqBCD(p)
	case cmd == 0x04 && len(p) == 0:
		f.reply(addr, 0x04, f.mode, f.fil)
	case cmd == 0x06 && len(p) == 2:
		f.mode, f.fil = p[0], p[1]
	case cmd == 0x1A && len(p) == 1 && p[0] == 0x06:
		f.reply(addr, 0x1A, 0x06, f.data, f.dfil)
	case cmd == 0x1A && len(p) == 3 && p[0] == 0x06:
		f.data, f.dfil = p[1], p[2]
	case cmd == 0x25 && len(p) == 6 && p[0] == 0x01:
		f.offFa, _ = unfreqBCD(p[1:])
	case cmd == 0x25 && len(p) == 1 && p[0] == 0x01:
		f.reply(addr, 0x25, append([]byte{0x01}, freqBCD(f.offFa)...)...)
	case cmd == 0x26 && len(p) == 1 && p[0] == 0x01:
		f.reply(addr, 0x26, 0x01, f.offMd[0], f.offMd[1], f.offMd[2])
	case cmd == 0x26 && len(p) == 4 && p[0] == 0x01:
		f.offMd = [3]byte{p[1], p[2], p[3]}
	case cmd == 0x0F && len(p) == 1:
		f.split = p[0]
	}
}

func (f *fakeIcom) state() (fa, offFa uint32, mode, data, split byte) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.fa, f.offFa, f.mode, f.data, f.split
}

func (f *fakeIcom) offMode() [3]byte {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.offMd
}

func TestFM10IcomFakeRadio(t *testing.T) {
	for _, id := range []string{"ic7300", "ic7300mk2", "ic7610"} {
		t.Run(id, func(t *testing.T) {
			fmTestDir(t)
			loadConfig()
			setConfig(func(c *Config) { c.Radio.Model = id })
			resetDriver()
			f := newFakeIcom()
			if err := cat.attach(f, "FAKE", 115200, 1, false, false); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { cat.Disconnect() })
			if !waitUntil(10*time.Second, func() bool { return cat.State().FA == 14074000 && cat.State().MD != "" && cat.State().FB == 14200000 }) {
				t.Fatalf("brak odczytu FA/MD/FB: %+v", cat.State())
			}
			if err := ModeEnter("fm"); err != nil {
				t.Fatal(err)
			}
			if _, _, mode, _, _ := f.state(); mode != 0x05 {
				t.Fatalf("po włączeniu modułu radio nie jest w FM: tryb %02X", mode)
			}
			seq := fmUISequence(29620000, 2, 200, 12, true)
			seq[2], seq[3] = seq[3], seq[2] // Icom: odstęp przed kierunkiem (testdata/fmicom_test.js)
			for i, s := range seq {
				if i > 0 {
					time.Sleep(250 * time.Millisecond)
				}
				if err := cat.Set(s); err != nil && err != errUnsupported {
					t.Errorf("Set(%s): %v", s, err)
				}
			}
			if !waitUntil(10*time.Second, func() bool { fa, off, _, _, sp := f.state(); return fa == 29620000 && off == 29420000 && sp == 0x01 }) {
				fa, off, mode, _, sp := f.state()
				t.Fatalf("radio nie ustawiło przemiennika: FA=%d offset=%d tryb=%02X split=%02X\n%v", fa, off, mode, sp, f.Got)
			}
			if md := f.offMode(); md != [3]byte{0x05, 0, 1} {
				t.Errorf("radio nadaje na drugim VFO w emisji % X, a nie w FM (05 00 01)", md)
			}
			if md := cat.State().MD; md != "4" {
				t.Errorf("emisja głównego VFO w programie: %q, chcę FM", md)
			}
			ModeExit()
			if !waitUntil(10*time.Second, func() bool {
				fa, _, mode, data, sp := f.state()
				return fa == 14074000 && mode == 0x01 && data == 1 && sp == 0
			}) {
				fa, off, mode, data, sp := f.state()
				t.Fatalf("po wyłączeniu modułu radio nie wróciło: FA=%d off=%d tryb=%02X data=%d split=%02X", fa, off, mode, data, sp)
			}
			if !waitUntil(5*time.Second, func() bool {
				_, off, _, _, _ := f.state()
				return off == 14200000 && f.offMode() == [3]byte{0x01, 0, 1}
			}) {
				_, off, _, _, _ := f.state()
				t.Errorf("drugi VFO nie wrócił: %d, emisja % X", off, f.offMode())
			}
		})
	}
}

func TestExitSavedFMAlwaysRestoresFA(t *testing.T) {
	saved := map[string]string{"FA": "FA014074000", "MD0": "MD0C", planFAKey: "29600000"}
	if out := exitSaved("fm", saved, 29620000); out["FA"] != "FA014074000" || out[planFAKey] != "" {
		t.Errorf("FM: FA ma wracać zawsze: %v", out)
	}
	delete(saved, planFAKey)
	if out := exitSaved("fm", saved, 29620000); out["FA"] == "" {
		t.Errorf("FM bez znacznika bandplanu: FA zgubiony: %v", out)
	}
	if out := exitSaved("cw", saved, 3560000); out["FA"] != "" {
		t.Errorf("CW: QRG operatora nie może być nadpisana: %v", out)
	}
}

func TestSetFAHz(t *testing.T) {
	for in, want := range map[string]uint32{"FA029620000;": 29620000, "FA014074000;": 14074000} {
		if hz, ok := setFAHz(in); !ok || hz != want {
			t.Errorf("%s → %d %v", in, hz, ok)
		}
	}
	for _, in := range []string{"FA;", "FB029620000;", "FA0296200;", "FA000000000;", "FA02962000X;", "MD04;"} {
		if _, ok := setFAHz(in); ok {
			t.Errorf("%s nie jest ustawieniem FA", in)
		}
	}
}
