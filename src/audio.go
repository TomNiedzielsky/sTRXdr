// SPDX-License-Identifier: GPL-3.0-only
//
// Przekaźnik audio: okno programu na komputerze („host audio”) wysyła odbiór (po filtrach DSP)
// jako PCM 16 bit / 16 kHz; serwer rozsyła go zdalnym klientom (PCM16 albo μ-law 8 kHz)
// i opcjonalnie nagrywa do WAV. Mikrofon z telefonu idzie do hosta TYLKO gdy ten klient trzyma PTT.
//
// Ramki binarne WebSocket (pierwszy bajt = typ):
//
//	'A' odbiór:   [0]='A' [1]=kodek (1 = PCM16LE 16 kHz, 2 = μ-law 8 kHz) [2:4]=seq LE [4:]=próbki
//	'M' mikrofon: [0]='M' [1]=kodek (jak wyżej) [2:4]=seq [4:]=próbki
//	widmo:        [0]=2 (wersja ramki widma, patrz frame.go)
package main

import (
	"encoding/binary"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const (
	CodecPCM16k = 1
	CodecULaw8k = 2
)

// ---------- μ-law (G.711) ----------

func linearToULaw(s int16) byte {
	const bias, clip = 0x84, 32635
	sign := byte(0)
	v := int(s)
	if v < 0 {
		v, sign = -v, 0x80
	}
	if v > clip {
		v = clip
	}
	v += bias
	exp := 7
	for mask := 0x4000; v&mask == 0 && exp > 0; mask >>= 1 {
		exp--
	}
	mant := (v >> (exp + 3)) & 0x0F
	return ^(sign | byte(exp<<4) | byte(mant))
}

func uLawToLinear(u byte) int16 {
	u = ^u
	sign := u & 0x80
	exp := int(u>>4) & 7
	mant := int(u & 0x0F)
	v := ((mant << 3) + 0x84) << exp
	v -= 0x84
	if sign != 0 {
		return int16(-v)
	}
	return int16(v)
}

// ---------- decymacja 16k -> 8k (FIR dolnoprzepustowy, 31 współczynników, okno Hamminga, fc ≈ 3.6 kHz) ----------

var halfTaps = func() []float64 {
	n := 31
	t := make([]float64, n)
	fc := 3600.0 / 16000.0
	sum := 0.0
	for i := 0; i < n; i++ {
		m := float64(i - n/2)
		var h float64
		if m == 0 {
			h = 2 * fc
		} else {
			h = sinPi(2*fc*m) / (3.141592653589793 * m)
		}
		w := 0.54 - 0.46*cosPi(2*float64(i)/float64(n-1))
		t[i] = h * w
		sum += t[i]
	}
	for i := range t {
		t[i] /= sum
	}
	return t
}()

type Decim2 struct{ hist []float64 }

func (d *Decim2) Process(in []int16) []int16 {
	n := len(halfTaps)
	buf := append(d.hist, make([]float64, len(in))...)
	off := len(d.hist)
	for i, v := range in {
		buf[off+i] = float64(v)
	}
	out := make([]int16, 0, len(in)/2+1)
	// próbka wyjściowa co druga, licząc od początku nowego bloku
	for i := off; i < len(buf); i += 2 {
		if i-(n-1) < 0 {
			continue
		}
		acc := 0.0
		for k := 0; k < n; k++ {
			acc += halfTaps[k] * buf[i-k]
		}
		if acc > 32767 {
			acc = 32767
		} else if acc < -32768 {
			acc = -32768
		}
		out = append(out, int16(acc))
	}
	// zachowaj ostatnie n-1 próbek (parzystość bloków 320 próbek zachowana)
	if len(buf) > n-1 {
		d.hist = append([]float64(nil), buf[len(buf)-(n-1):]...)
	} else {
		d.hist = buf
	}
	return out
}

// ---------- przekaźnik ----------

type AudioRelay struct {
	mu      sync.Mutex
	hostTX  bool
	host    *Client
	dec     Decim2
	seqU    uint16
	lastRX  time.Time
	rec     *wavWriter
	recFile string
	rxCount uint64
	adp     adpcmEnc
	seqA    uint16
	bb      []int16 // „czarna skrzynka”: ostatnie 60 s odbioru (16 kHz)
	bbPos   int
	bbFull  bool
}

const blackBoxSec = 60

// BlackBox: ostatnie sec sekund odbioru (PCM16 16 kHz).
func (a *AudioRelay) BlackBox(sec int) []int16 {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.bb == nil {
		return nil
	}
	n := a.bbPos
	if a.bbFull {
		n = len(a.bb)
	}
	want := sec * 16000
	if want <= 0 || want > n {
		want = n
	}
	out := make([]int16, want)
	start := (a.bbPos - want + len(a.bb)) % len(a.bb)
	for i := 0; i < want; i++ {
		out[i] = a.bb[(start+i)%len(a.bb)]
	}
	return out
}

// SaveBlackBox: zapis WAV (16 kHz mono) w folderze nagrań.
func (a *AudioRelay) SaveBlackBox(sec int) (string, error) {
	pcm := a.BlackBox(sec)
	if len(pcm) == 0 {
		return "", fmt.Errorf("brak odbioru w czarnej skrzynce")
	}
	dir := filepath.Join(dataDir(), "nagrania")
	os.MkdirAll(dir, 0o755)
	name := filepath.Join(dir, fmt.Sprintf("czarna-skrzynka-%s.wav", time.Now().Format("20060102-150405")))
	w, err := newWav(name, 16000)
	if err != nil {
		return "", err
	}
	w.write(pcm)
	w.close()
	return name, nil
}

var audio = &AudioRelay{}

// SetHostTX: okno PC (host audio) zgłasza, czy ma tor TX (wyjście do radia).
func (a *AudioRelay) SetHostTX(on bool) { a.mu.Lock(); a.hostTX = on; a.mu.Unlock() }

type AudioState struct {
	Host    bool   `json:"host"`
	HostTX  bool   `json:"hostTx"` // 2.0.0: okno PC ma tor nadawania (wyjście do radia) – bez niego mikrofon telefonu nie trafia do radia
	RX      bool   `json:"rx"`     // odbiór płynie (ostatnia ramka < 1 s)
	Rec     bool   `json:"rec"`
	RecFile string `json:"recFile,omitempty"`
	RecSec  int    `json:"recSec"`
}

func (a *AudioRelay) State() AudioState {
	a.mu.Lock()
	defer a.mu.Unlock()
	s := AudioState{Host: a.host != nil, HostTX: a.host != nil && a.hostTX, RX: time.Since(a.lastRX) < time.Second, Rec: a.rec != nil, RecFile: a.recFile}
	if a.rec != nil {
		s.RecSec = int(a.rec.samples() / 16000)
	}
	return s
}

func (a *AudioRelay) SetHost(c *Client) {
	a.mu.Lock()
	ch := a.host != c
	a.host = c
	a.mu.Unlock()
	if ch {
		log.Printf("audio: okno PC jest hostem audio (%s)", c.ID)
	}
}

func (a *AudioRelay) DropHost(c *Client) {
	a.mu.Lock()
	dropped := a.host == c
	if dropped {
		a.host = nil
	}
	a.mu.Unlock()
	if dropped {
		log.Printf("audio: host audio odłączony (%s)", c.ID)
	}
}

func (a *AudioRelay) Host() *Client { a.mu.Lock(); defer a.mu.Unlock(); return a.host }

// FromHost: ramka 'A' od hosta (PCM16 16 kHz) -> klienci + nagranie.
func (a *AudioRelay) FromHost(from *Client, b []byte, clients []*Client) {
	if len(b) < 6 || b[1] != CodecPCM16k || (len(b)-4)%2 != 0 || len(b) > 4+2*4000 {
		return
	}
	a.mu.Lock()
	if a.host != from {
		a.mu.Unlock()
		return
	}
	a.lastRX = time.Now()
	n := (len(b) - 4) / 2
	pcm := make([]int16, n)
	for i := range pcm {
		pcm[i] = int16(binary.LittleEndian.Uint16(b[4+2*i:]))
	}
	if a.bb == nil {
		a.bb = make([]int16, blackBoxSec*16000)
	}
	for _, v := range pcm {
		a.bb[a.bbPos] = v
		a.bbPos++
		if a.bbPos == len(a.bb) {
			a.bbPos, a.bbFull = 0, true
		}
	}
	rec := a.rec // zapis na dysk poza a.mu (State() z migawki okna czeka na tę blokadę)
	var ulaw, adp []byte
	needU, needA := false, false
	for _, c := range clients {
		if c != from && c.WantAudio() {
			switch c.Codec() {
			case CodecULaw8k:
				needU = true
			case CodecADPCM8k:
				needA = true
			}
		}
	}
	var d8 []int16
	if needU || needA {
		d8 = a.dec.Process(pcm)
	}
	if needA {
		adp = a.adp.encode(d8, a.seqA)
		a.seqA++
	}
	if needU {
		d := d8
		ulaw = make([]byte, 4+len(d))
		ulaw[0], ulaw[1] = 'A', CodecULaw8k
		binary.LittleEndian.PutUint16(ulaw[2:], a.seqU)
		a.seqU++
		for i, v := range d {
			ulaw[4+i] = linearToULaw(v)
		}
	}
	a.mu.Unlock()
	if rec != nil {
		rec.write(pcm)
		if rec.samples() > 16000*3600*2 { // limit 2 h
			a.StopRec()
		}
	}
	if ft8e.Active() {
		ft8e.Push(pcm)
	}
	cwRxPush(pcm)
	sstvPush(pcm)
	pskPush(pcm)
	rttyPush(pcm)
	wxPush(pcm)
	for _, c := range clients {
		if c == from || !c.WantAudio() {
			continue
		}
		switch c.Codec() {
		case CodecULaw8k:
			c.SendBin(ulaw, true)
		case CodecADPCM8k:
			c.SendBin(adp, true)
		default:
			c.SendBin(b, true)
		}
	}
}

// FromMic: ramka 'M' od zdalnego klienta – do hosta tylko gdy ten klient nadaje.
func (a *AudioRelay) FromMic(from *Client, b []byte) bool {
	if len(b) < 6 || len(b) > 4+2*4000 || (b[1] != CodecPCM16k && b[1] != CodecULaw8k) {
		return false
	}
	st := ptt.State()
	if !st.On || st.Owner != from.ID {
		return false
	}
	h := a.Host()
	if h == nil || h == from {
		return false
	}
	h.SendBin(b, true)
	return true
}

func (a *AudioRelay) StartRec() (string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.rec != nil {
		return a.recFile, nil
	}
	dir := filepath.Join(dataDir(), "nagrania")
	os.MkdirAll(dir, 0o755)
	name := filepath.Join(dir, fmt.Sprintf("odbior-%s.wav", time.Now().Format("20060102-150405")))
	w, err := newWav(name, 16000)
	if err != nil {
		return "", err
	}
	a.rec, a.recFile = w, name
	log.Printf("nagrywanie odbioru: %s", name)
	return name, nil
}

func (a *AudioRelay) StopRec() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	f := a.recFile
	a.stopRecLocked()
	return f
}

func (a *AudioRelay) stopRecLocked() {
	if a.rec != nil {
		n := a.rec.close()
		log.Printf("nagranie zapisane: %s (%d s)", a.recFile, n/16000)
		a.rec = nil
	}
}

// ---------- WAV ----------

type wavWriter struct {
	mu     sync.Mutex // zapis (FromHost, poza AudioRelay.mu) kontra close (StopRec)
	f      *os.File
	n      uint32 // próbki
	rate   uint32
	closed bool
}

func newWav(name string, rate uint32) (*wavWriter, error) {
	f, err := os.Create(name)
	if err != nil {
		return nil, err
	}
	w := &wavWriter{f: f, rate: rate}
	w.header()
	return w, nil
}

func (w *wavWriter) header() {
	h := make([]byte, 44)
	copy(h[0:], "RIFF")
	binary.LittleEndian.PutUint32(h[4:], 36+w.n*2)
	copy(h[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(h[16:], 16)
	binary.LittleEndian.PutUint16(h[20:], 1)
	binary.LittleEndian.PutUint16(h[22:], 1)
	binary.LittleEndian.PutUint32(h[24:], w.rate)
	binary.LittleEndian.PutUint32(h[28:], w.rate*2)
	binary.LittleEndian.PutUint16(h[32:], 2)
	binary.LittleEndian.PutUint16(h[34:], 16)
	copy(h[36:], "data")
	binary.LittleEndian.PutUint32(h[40:], w.n*2)
	w.f.WriteAt(h, 0)
}

func (w *wavWriter) write(p []int16) {
	b := make([]byte, 2*len(p))
	for i, v := range p {
		binary.LittleEndian.PutUint16(b[2*i:], uint16(v))
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed {
		return
	}
	w.f.WriteAt(b, int64(44+2*w.n))
	w.n += uint32(len(p))
}

func (w *wavWriter) samples() uint32 { w.mu.Lock(); defer w.mu.Unlock(); return w.n }

// close kończy plik i zwraca liczbę zapisanych próbek.
func (w *wavWriter) close() uint32 {
	w.mu.Lock()
	defer w.mu.Unlock()
	if !w.closed {
		w.closed = true
		w.header()
		w.f.Close()
	}
	return w.n
}
