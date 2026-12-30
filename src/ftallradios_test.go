package main

// Próba FT8 i FT4 „od CQ do końca nadawania” na każdym obsługiwanym radiu (udawanym), w czasie rzeczywistym:
// ustawienia modułu, blokada bez Auto TX, długość i treść nadawania, puszczenie PTT, powrót ustawień.
// Trwa ok. 40 s na radio, dlatego tylko z FT_RADIA=1. Kilka radiów naraz = osobne procesy (-run TestFTAllRadios/ic7300).

import (
	"encoding/binary"
	"fmt"
	"log"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"go.bug.st/serial"

	"sq9tn/strxdr/ft8"
)

// txWatch: kiedy radio dostało polecenie nadawania i odbioru.
type txWatch struct {
	mu      sync.Mutex
	on, off time.Time
	tx      bool
}

func (w *txWatch) set(on bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if on && !w.tx {
		w.on, w.off = time.Now(), time.Time{}
	} else if !on && w.tx {
		w.off = time.Now()
	}
	w.tx = on
}

func (w *txWatch) get() (tx bool, on, off time.Time) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.tx, w.on, w.off
}

// ftYaesu / ftIcom: istniejące atrapy + nadawanie, dobry SWR i (Yaesu) pamięć pozycji EX.
type ftYaesu struct {
	*fakeYaesu
	w  *txWatch
	ex map[string]string
}

func (f *ftYaesu) Write(p []byte) (int, error) {
	for _, c := range strings.Split(strings.TrimSuffix(string(p), ";"), ";") {
		tx, _, _ := f.w.get()
		switch {
		case c == "TX1" || c == "TX0":
			f.w.set(c == "TX1")
		case c == "TX":
			f.reply(map[bool]string{true: "TX1", false: "TX0"}[tx])
		case c == "RM6":
			f.reply("RM6030000")
		case strings.HasPrefix(c, "EX") && len(c) == 8:
			if v := f.ex[c]; v != "" {
				f.reply(c + v)
			} else {
				f.reply(c + "0") // MIC – moduł ma sam przestawić na USB
			}
		case strings.HasPrefix(c, "EX") && len(c) == 9:
			f.ex[c[:8]] = c[8:]
		}
	}
	return f.fakeYaesu.Write(p)
}

type ftIcom struct {
	*fakeIcom
	w *txWatch
}

func (f *ftIcom) Write(p []byte) (int, error) {
	for _, fr := range strings.Split(string(p), "\xFD") {
		b := []byte(fr)
		if len(b) < 6 || b[0] != 0xFE {
			continue
		}
		tx, _, _ := f.w.get()
		switch cmd, d := b[4], b[5:]; {
		case cmd == 0x1C && len(d) == 2 && d[0] == 0:
			f.w.set(d[1] == 1)
		case cmd == 0x1C && len(d) == 1 && d[0] == 0:
			f.reply(b[2], 0x1C, 0, map[bool]byte{true: 1}[tx])
		case cmd == 0x15 && len(d) == 1 && d[0] == 0x12:
			f.reply(b[2], 0x15, 0x12, 0, 0x20)
		}
	}
	return f.fakeIcom.Write(p)
}

// ftHost: udaje okno programu (web/audio.js, ft8Play): „trzymam PTT” co 150 ms do końca dźwięku, potem koniec.
func ftHost(t *testing.T, got chan<- []byte) *Client {
	c := &Client{ID: "okno", Local: true, text: make(chan []byte, 256), frame: make(chan []byte, 8), aud: make(chan []byte, 256),
		ctl: make(chan []byte, 8), quit: make(chan struct{})}
	go func() {
		for {
			select {
			case <-c.quit:
				return
			case <-c.text:
			case b := <-c.ctl:
				got <- b
				d := time.Duration(int64(binary.LittleEndian.Uint64(b[1:]))) * time.Millisecond
				end := time.Now().Add(d + time.Duration((len(b)-9)/2)*time.Second/16000)
				for time.Now().Before(end) {
					time.Sleep(150 * time.Millisecond)
					ptt.Beat("keyer")
				}
				ptt.Release("keyer", "koniec komunikatu")
			}
		}
	}()
	t.Cleanup(c.Close)
	return c
}

// ftConnect: udawane radio danego modelu na 14,074 USB; zwraca odczyt częstotliwości i emisji z radia.
func ftConnect(t *testing.T, id string, w *txWatch) func() (uint32, string) {
	if id == "hamlib" {
		m := newMockRig(14074000)
		useRadio(t, "hamlib", HamlibConf{Mode: "external", Host: "127.0.0.1", TCPPort: mockListen(t, m)})
		if _, err := catConnectSaved("test"); err != nil {
			t.Fatal(err)
		}
		stop := make(chan struct{})
		t.Cleanup(func() { close(stop) })
		go func() {
			for {
				select {
				case <-stop:
					return
				case <-time.After(5 * time.Millisecond):
					_, _, p, _ := m.get()
					w.set(p != 0)
				}
			}
		}()
		return func() (uint32, string) {
			f, md, _, _ := m.get()
			return uint32(f), map[string]string{"USB": "2", "PKTUSB": "C"}[md]
		}
	}
	useRadio(t, id, HamlibConf{})
	setConfig(func(c *Config) { c.Radio.CIVAddr = civDefault(id); c.Radio.Scope = "none" })
	resetDriver()
	var port serial.Port
	var state func() (uint32, string)
	baud, stopBits := 38400, 2
	if isCIV(curDriver()) {
		f := newFakeIcom()
		f.data = 0
		baud, stopBits = 115200, 1
		port = &ftIcom{f, w}
		state = func() (uint32, string) {
			fa, _, mode, data, _ := f.state()
			return fa, map[[2]byte]string{{1, 0}: "2", {1, 1}: "C"}[[2]byte{mode, data}]
		}
	} else {
		f := newFakeYaesu(id)
		f.md = "2"
		if id == "ft891" {
			f.idAns = "ID0670"
		}
		port = &ftYaesu{f, w, map[string]string{}}
		state = func() (uint32, string) { fa, md, _, _, _, _ := f.state(); return fa, md }
	}
	if err := cat.attach(port, "FAKE", baud, stopBits, false, false); err != nil {
		t.Fatal(err)
	}
	return state
}

func TestFTAllRadios(t *testing.T) {
	if os.Getenv("FT_RADIA") == "" {
		t.Skip("próba w czasie rzeczywistym (ok. 40 s na radio): uruchom z FT_RADIA=1")
	}
	for _, id := range radioIDs {
		t.Run(id, func(t *testing.T) {
			fmTestDir(t)
			loadConfig()
			w := &txWatch{}
			state := ftConnect(t, id, w)
			setConfig(func(c *Config) {
				c.Station.Call, c.Station.Grid, c.TX.Enabled = "SQ9TN", "JO90", true
				c.FT8.AutoSeq, c.FT8.AutoTX, c.Modes.Active, c.Modes.Saved = true, false, "", nil
			})
			setupRuntime(NewHub())
			ntpOK.Store(true) // w teście bez internetu
			got := make(chan []byte, 4)
			h := ftHost(t, got)
			audio.SetHost(h)
			t.Cleanup(func() { audio.DropHost(h) })
			hlWait(t, "odczyt z radia", 10*time.Second, func() bool { s := cat.State(); return s.FA == 14074000 && s.MD == "2" })
			for _, m := range []struct {
				mode     string
				hz       uint32
				min, max float64 // s: dźwięk + do 0,9 s przed nim
				dec      func([]float32) []ft8.Decode
				samples  int
			}{{"ft8", 14074000, 12.9, 14.2, ft8.DecodeSlot, 16000 * 15}, {"ft4", 14080000, 5.0, 6.6, ft8.DecodeFT4, 16000 * 15 / 2}} {
				ftOne(t, m.mode, m.hz, m.min, m.max, m.dec, m.samples, w, got, state)
			}
		})
	}
}

func ftOne(t *testing.T, mode string, hz uint32, min, max float64, dec func([]float32) []ft8.Decode, samples int, w *txWatch, got <-chan []byte, state func() (uint32, string)) {
	t.Helper()
	setConfig(func(c *Config) { c.FT8.AutoTX = false })
	if err := ModeEnter(mode); err != nil {
		t.Fatalf("%s: włączenie modułu: %v", mode, err)
	}
	hlWait(t, mode+": radio w DATA-U na częstotliwości modułu", 10*time.Second, func() bool {
		f, md := state()
		return f == hz && md == "C" && cat.State().MD == "C"
	})
	// slot zaczynający się za min. 1 s: krótkie czekanie i pewny pełny start
	slot := ft8e.slotOf(ntpNow().Add(ft8e.pr().Per + time.Second))
	ft8e.CQ(ft8e.odd(slot))
	if _, _, ok := ft8e.plan(slot); ok || !strings.Contains(ft8e.State().Why, "automatyczne nadawanie") {
		t.Errorf("%s: CQ bez Auto TX: ok=%v, powód %q", mode, ok, ft8e.State().Why)
	}
	setConfig(func(c *Config) { c.FT8.AutoTX = true })
	ft8e.OnAutoTX(true)
	var pcm []byte
	select {
	case pcm = <-got:
	case <-time.After(32 * time.Second):
		t.Fatalf("%s: CQ z Auto TX nie ruszyło, powód: %q", mode, ft8e.State().Why)
	}
	hlWait(t, mode+": koniec nadawania", 20*time.Second, func() bool { tx, on, _ := w.get(); return !on.IsZero() && !tx })
	setConfig(func(c *Config) { c.FT8.AutoTX = false })
	ft8e.Halt()
	_, on, off := w.get()
	sec := off.Sub(on).Seconds()
	if sec < min || sec > max || ptt.State().Reason != "koniec komunikatu" {
		t.Errorf("%s: nadawanie trwało %.1f s (chcę %.1f–%.1f), powód końca %q", mode, sec, min, max, ptt.State().Reason)
	}
	// dźwięk 16 kHz od 0,5 s slotu → 12 kHz dla dekodera
	a, sig := make([]float64, samples+2), make([]float32, samples*3/4)
	for i := 9; i+1 < len(pcm) && 8000+(i-9)/2 < samples; i += 2 {
		a[8000+(i-9)/2] = float64(int16(binary.LittleEndian.Uint16(pcm[i:]))) / 32768 * 0.3
	}
	for i := range sig {
		p := float64(i) * 4 / 3
		k := int(p)
		sig[i] = float32(a[k] + (a[k+1]-a[k])*(p-float64(k)))
	}
	txt := ""
	for _, d := range dec(sig) {
		txt += fmt.Sprintf("[%s]", d.Text)
	}
	if txt != "[CQ SQ9TN JO90]" {
		t.Errorf("%s: z wysłanego dźwięku odczytano %q", mode, txt)
	}
	ModeExit()
	hlWait(t, mode+": powrót na 14,074 USB", 10*time.Second, func() bool { f, md := state(); return f == 14074000 && md == "2" })
	log.Printf("PRÓBA %s %s: TX %.1f s, %s, po wyjściu 14,074 USB", curDriver().ID(), mode, sec, txt)
	w.mu.Lock()
	w.on, w.off = time.Time{}, time.Time{}
	w.mu.Unlock()
}
