// SPDX-License-Identifier: GPL-3.0-only
// Widmo FTDX10 i FTDX101D z płytki na gnieździe ACC: nagrania z prawdziwych radiów (testdata/acc) w formacie każdej płytki.
package main

import (
	"bytes"
	"encoding/binary"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"go.bug.st/serial"
)

func accFixture(t *testing.T, name string) (stream []byte, frames [][]byte) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "acc", name+".bin"))
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < len(b); i += 8 + FrameSize {
		frames = append(frames, b[i+8:i+8+FrameSize])
	}
	return b, frames
}

// accWrap: te same ramki tak, jak wysyła je dana płytka (z tekstem i śmieciami między ramkami).
func accWrap(t *testing.T, board, name string) (stream []byte, frames [][]byte) {
	mm5, frames := accFixture(t, name)
	var o []byte
	switch board {
	case "mm5agm":
		text := "ACC pipe: version 2.0.1, SPI mode 2"
		o = append(o, 'Y', 'A', 'T', 0, byte(len(text)), 0, 0, 0)
		return append(append(o, text...), mm5...), frames
	case "hub":
		for _, f := range frames {
			var x byte
			for _, b := range f {
				x ^= b
			}
			o = append(o, "[OK] Init done\r\n"...)
			o = append(o, 0x66, 0xCC, 0xFF, FrameSize>>8, FrameSize&0xFF, x)
			o = append(o, f...)
		}
	case "dx10con":
		for _, f := range frames {
			o = append(o, "log\r\n\xAA\x55"...) // tekst i urwany nagłówek przed ramką
			o = append(o, 0xAA, 0x55, 0x00, 0x10)
			o = append(o, f...)
		}
	case "rp2040":
		for _, f := range frames {
			o = append(o, f[:FrameSize-16]...)
			o = append(o, bytes.Repeat(SyncTail, 4)...)
		}
	}
	return o, frames
}

func accSplit(board string, in []byte, step int) (out [][]byte) {
	var buf []byte
	for len(in) > 0 {
		n := min(step, len(in))
		buf = append(buf, in[:n]...)
		in = in[n:]
		for {
			raw, rest := accBoards[board].next(buf)
			if raw == nil {
				buf = append([]byte(nil), rest...)
				break
			}
			out = append(out, append([]byte(nil), raw...))
			buf = rest
		}
	}
	return out
}

func TestAccStreams(t *testing.T) {
	for board := range accBoards {
		in, want := accWrap(t, board, "ftdx10-14074-20k")
		for _, step := range []int{1, 64, 4096, 1 << 20} {
			got := accSplit(board, in, step)
			if len(got) != len(want) {
				t.Fatalf("%s po %d B: %d ramek, chcę %d", board, step, len(got), len(want))
			}
			for i := range got {
				if !bytes.Equal(got[i][:FrameSize-16], want[i][:FrameSize-16]) {
					t.Fatalf("%s po %d B: ramka %d inna", board, step, i)
				}
			}
		}
		// podłączenie w środku ramki: pierwsza przepada, następne dobre
		if got := accSplit(board, in[1500:], 700); len(got) != len(want)-1 {
			t.Fatalf("%s od środka: %d ramek", board, len(got))
		}
		// zła płytka w ustawieniach: żadnej ramki
		for other := range accBoards {
			if other != board && len(accSplit(other, in, 4096)) != 0 {
				t.Fatalf("strumień %s przyjęty jako %s", board, other)
			}
		}
	}
	in, _ := accWrap(t, "hub", "ftdx10-14074-20k")
	in[200] ^= 1 // przekłamanie: suma kontrolna odrzuca ramkę
	if got := accSplit("hub", in, 4096); len(got) != 2 {
		t.Fatalf("hub z błędem: %d ramek", len(got))
	}
}

func TestAccFrameFTDX10(t *testing.T) {
	for _, c := range []struct {
		name            string
		vfo, span, from uint32
		fam, op         byte
	}{
		{"ftdx10-14074-20k", 14074000, 20000, 14064000, FamCenter, 1},
		{"ftdx10-14074-20k-cursor", 14074000, 20000, 14054000, FamFixed, 1},
		{"ftdx10-7074-100k-fix", 7074000, 100000, 7022000, FamFixed, 1},
		{"sp3l-7033-center", 7033940, 20000, 7023940, FamCenter, 3},
	} {
		_, fr := accFixture(t, c.name)
		f, err := parseAccFrame(fr[0], accRadios["ftdx10"][0])
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if f.VFOA != c.vfo || f.SpanHz != c.span || f.StartHz != c.from || f.EndHz != c.from+c.span || f.Family != c.fam {
			t.Fatalf("%s: VFO %d span %d %d–%d fam %d", c.name, f.VFOA, f.SpanHz, f.StartHz, f.EndHz, f.Family)
		}
		if f.OpMode != c.op { // 1 = USB, 3 = CW-U
			t.Fatalf("%s: emisja %s", c.name, f.OpModeName())
		}
		if f.Bins[10] != 255-fr[0][10] {
			t.Fatalf("%s: widmo nieodwrócone", c.name)
		}
	}
	for id, rx := range accRadios {
		for i, l := range rx {
			if _, err := parseAccFrame(make([]byte, FrameSize), l); err == nil {
				t.Fatalf("%s/%d: puste dane przyjęte jako ramka", id, i)
			}
		}
	}
}

func acc101(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "acc", "ftdx101-"+name+".bin"))
	if err != nil || len(b) != FrameSize {
		t.Fatal(name, len(b), err)
	}
	return b
}

func TestAccFrameFTDX101(t *testing.T) {
	for _, c := range []struct {
		name            string
		rx              int
		vfo, span, from uint32
		fam             byte
	}{
		{"main-20k-place-center", 0, 14087070, 20000, 14077070, FamCenter},
		{"main-20k-place-cursor", 0, 14087070, 20000, 14077070, FamFixed},
		{"main-20k-place-fix", 0, 14087070, 10000, 14000000, FamFixed},
		{"main-3dss-center", 0, 14074000, 20000, 14064000, FamCenter},
		{"main-20k-place-center", 1, 7674000, 100000, 7624000, FamCenter},
		{"sub-100k-cursor", 1, 7674000, 100000, 7624000, FamFixed},
		{"sub-fix", 1, 7674000, 200000, 7000000, FamFixed},
	} {
		raw := acc101(t, c.name)
		f, err := parseAccFrame(raw, accRadios["ftdx101d"][c.rx])
		if err != nil {
			t.Fatalf("%s/%d: %v", c.name, c.rx, err)
		}
		if f.VFOA != c.vfo || f.SpanHz != c.span || f.StartHz != c.from || f.Family != c.fam || f.Bins[10] != 255-raw[850*c.rx+10] {
			t.Errorf("%s/%d: VFO %d span %d od %d fam %d", c.name, c.rx, f.VFOA, f.SpanHz, f.StartHz, f.Family)
		}
		if _, err := parseAccFrame(raw, accRadios["ftdx10"][0]); err == nil {
			t.Errorf("%s: ramka FTDX101 przyjęta jako FTDX10", c.name)
		}
	}
	_, fr := accFixture(t, "ftdx10-14074-20k")
	if _, err := parseAccFrame(fr[0], accRadios["ftdx101d"][0]); err == nil {
		t.Error("ramka FTDX10 przyjęta jako FTDX101")
	}
}

// Ta sama nośna 810 kHz na obu odbiornikach FTDX101 (VFO 810 / 809 kHz) musi wypaść na 810 kHz.
func TestAccAxisFTDX101(t *testing.T) {
	for rx, name := range []string{"audio-radio-scotland-810-am", "audio-sub-tone1000"} {
		f, err := parseAccFrame(acc101(t, name), accRadios["ftdx101d"][rx])
		if err != nil {
			t.Fatal(err)
		}
		applyAxisK(f)
		at := func(k int) float64 { return float64(f.StartHz) + (float64(k)+0.5)*float64(f.EndHz-f.StartHz)/WFSize }
		best := -1
		for k, v := range f.Bins { // najsilniejsza w pobliżu 810 kHz (±3 kHz)
			if d := at(k) - 810000; d > -3000 && d < 3000 && (best < 0 || v > f.Bins[best]) {
				best = k
			}
		}
		if d := at(best) - 810000; d < -260 || d > 260 { // 100 kHz / 791 ≈ 126 Hz na punkt
			t.Errorf("odbiornik %d: 810 kHz wypada na %.0f Hz", rx, at(best))
		}
	}
}

// SUB z widmem ACC: SPAN i tryb widma idą do SUB; przy innym źródle zostają na MAIN (jak dotąd).
func TestAccSubSpan(t *testing.T) {
	pickRadioEnv(t)
	loadConfig()
	for scope, want := range map[string]string{"acc": "SS1540000;SS16;SS04;", "sdr": "SS0540000;SS06;SS04;"} {
		setConfig(func(c *Config) { c.Radio.Model, c.Radio.Scope = "ftdx101d", scope })
		if got := subMapOut("SS0540000;SS06;SS04;"); got != want {
			t.Errorf("%s: %s, chcę %s", scope, got, want)
		}
	}
	setConfig(func(c *Config) { c.Radio.Scope = "acc" })
	if s, ok := subMapIn("SS1570000"); !ok || s != "SS0570000" {
		t.Error("odpowiedź SUB", s, ok)
	}
	if _, ok := subMapIn("SS0530000"); ok {
		t.Error("odpowiedź MAIN przyjęta w trybie SUB")
	}
}

// Nośna AM 864 kHz przy VFO 863,000 kHz: oś w oknie musi pokazać ją na 864 kHz (z dokładnością ok. 1 punktu).
func TestAccAxis(t *testing.T) {
	_, fr := accFixture(t, "ftdx10-ton-1k")
	f, err := parseAccFrame(fr[0], accRadios["ftdx10"][0])
	if err != nil {
		t.Fatal(err)
	}
	applyAxisK(f)
	k := 0
	for i, v := range f.Bins {
		if v > f.Bins[k] {
			k = i
		}
	}
	hz := float64(f.StartHz) + (float64(k)+0.5)*float64(f.EndHz-f.StartHz)/WFSize
	if hz < 863960 || hz > 864040 {
		t.Fatalf("nośna 864000 Hz wypada na %.0f Hz", hz)
	}
}

func TestAccPortGuard(t *testing.T) {
	c := defaultConfig()
	c.CAT.Port, c.CW.Port = "COM5", "COM6"
	det := []portInfo{{Name: "COM7", VID: "10c4", PID: "EA70"}, {Name: "COM9", VID: "303A", PID: "1001"}}
	for port, want := range map[string]string{"": "acc_port", "com5": "acc_radio", "COM6": "acc_radio", "COM7": "acc_radio", "COM9": ""} {
		if got := accPortErr(port, c, det); got != want {
			t.Errorf("port %q: %q, chcę %q", port, got, want)
		}
	}
}

// RTS tylko dla płytki DX10 Console na własnym USB układu Espressif.
func TestAccRTS(t *testing.T) {
	det := []portInfo{{Name: "COM12", VID: "303a"}, {Name: "COM7", VID: "1A86"}}
	for _, c := range []struct {
		board, port string
		want        bool
	}{{"dx10con", "com12", true}, {"dx10con", "COM7", false}, {"dx10con", "COM3", false}, {"mm5agm", "COM12", false}, {"hub", "COM12", false}} {
		if got := accRTS(c.board, c.port, det); got != c.want {
			t.Errorf("%s %s: %v", c.board, c.port, got)
		}
	}
}

func TestAccScopeModels(t *testing.T) {
	c := defaultConfig()
	c.Radio.Model, c.Radio.Scope, c.Radio.Acc.Board = "ftdx10", "acc", "nieznana"
	normalizeRadio(&c)
	if c.Radio.Scope != "acc" || c.Radio.Acc.Board != "mm5agm" {
		t.Fatalf("FTDX10: %s %s", c.Radio.Scope, c.Radio.Acc.Board)
	}
	for id, want := range map[string]string{"ft710": "builtin", "ic7300": "builtin", "ftdx101d": "acc", "ftdx3000": "none", "ft891": "none"} {
		d := c
		switchRadio(&d, id)
		normalizeRadio(&d)
		if d.Radio.Scope != want {
			t.Errorf("%s: widmo %s, chcę %s", id, d.Radio.Scope, want)
		}
	}
}

// Cała droga przez wirtualny port (socat): zła płytka → podpowiedź, dobra → widmo, zatrzymanie zwalnia port.
func TestAccSourcePort(t *testing.T) {
	if _, err := exec.LookPath("socat"); err != nil {
		t.Skip("brak socat")
	}
	pickRadioEnv(t)
	loadConfig()
	bs, ss := beatSpec.Load(), specSeen.Load() // ślady ramek nie mogą zmylić testów strażnika zawieszeń
	defer func() { beatSpec.Store(bs); specSeen.Store(ss) }()
	dir := t.TempDir()
	a, b := filepath.Join(dir, "a"), filepath.Join(dir, "b")
	cmd := exec.Command("socat", "pty,raw,echo=0,link="+a, "pty,raw,echo=0,link="+b)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { cmd.Process.Kill(); cmd.Wait() }()
	var board serial.Port
	var err error
	for i := 0; i < 40; i++ {
		if board, err = serial.Open(b, &serial.Mode{BaudRate: 115200}); err == nil {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if err != nil {
		t.Fatal(err)
	}
	defer board.Close()
	in, _ := accWrap(t, "hub", "ftdx10-14074-20k")
	quit := make(chan struct{})
	defer close(quit)
	go func() {
		for {
			select {
			case <-quit:
				return
			case <-time.After(40 * time.Millisecond):
				board.Write(in[:len(in)/3])
			}
		}
	}()
	h := NewHub()
	wait := func(want string) {
		t.Helper()
		for i := 0; i < 160; i++ {
			h.mu.Lock()
			c := h.st.Code
			h.mu.Unlock()
			if c == want {
				return
			}
			time.Sleep(50 * time.Millisecond)
		}
		t.Fatalf("brak stanu %q", want)
	}
	run := func(boardID string) {
		setConfig(func(c *Config) {
			c.RadioAsk, c.Radio.Model, c.Radio.Scope, c.Radio.Acc = false, "ftdx10", "acc", AccConf{boardID, a}
		})
		h.StartSource(scopeSource())
	}
	run("mm5agm")
	wait("acc_bad")
	run("hub")
	wait("ok")
	if h.SourceName() != "acc" || !realSource("acc") {
		t.Fatal("źródło")
	}
	setConfig(func(c *Config) { c.Radio.Scope = "none" })
	h.StartSource(scopeSource())
	wait("none")
}

func TestAccMM5Header(t *testing.T) {
	b, _ := accFixture(t, "ftdx10-14074-20k")
	if string(b[:3]) != "YAF" || binary.LittleEndian.Uint16(b[4:]) != FrameSize {
		t.Fatal("nagłówek nagrania")
	}
}

// Płytka DX10 Console: SPAN z bajtu 2900+62 (0x06 = 100 kHz), a gdy jest tam 0 – z miejsca jak w innych płytkach.
func TestAccSpanDX10Console(t *testing.T) {
	_, fr := accFixture(t, "ftdx10-14074-20k")
	raw := append([]byte(nil), fr[0]...)
	span := func(board string) uint32 {
		f, err := parseAccFrame(raw, accRx("ftdx10", board))
		if err != nil {
			t.Fatal(board, err)
		}
		if f.EndHz-f.StartHz != f.SpanHz || f.StartHz+f.SpanHz/2 != 14074000 {
			t.Fatal(board, f.StartHz, f.EndHz)
		}
		return f.SpanHz
	}
	if a, b := span("dx10con"), span("mm5agm"); a != 20000 || b != 20000 {
		t.Fatal("bajt 62 = 0:", a, b)
	}
	raw[DataOffset+62] = 0x06
	if a, b := span("dx10con"), span("mm5agm"); a != 100000 || b != 20000 {
		t.Fatal("bajt 62 = 6:", a, b)
	}
	// radio podaje SPAN przez CAT: zgodny z naszym miejscem → nasze; inny albo brak CAT → miejsce z opisu płytki
	for ss, want := range map[string]uint32{"SS0540000": 20000, "SS0560000": 100000, "": 100000} {
		f, err := parseAccFrame(raw, accRx("ftdx10", "dx10con").spanByCAT(raw, ss))
		if err != nil || f.SpanHz != want {
			t.Fatal("CAT", ss, f, err)
		}
	}
	if accRx("ftdx101d", "dx10con").span2 != 0 {
		t.Fatal("FTDX101: w tym miejscu jest VFO, nie span")
	}
}
