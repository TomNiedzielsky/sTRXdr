// SPDX-License-Identifier: GPL-3.0-only
//
// Sterownik Icom IC-7300 (CI-V). Źródło: IC-7300 Full Manual (ENG, wyd. 12b), rozdz. 19 „CONTROL COMMAND”,
// strony PDF 159–173 (numeracja instrukcji 19-1 … 19-15). Ramka: FE FE <adres radia> E0 <cmd> [sub] [dane] FD,
// odpowiedź FB = OK, FA = NG (s. 19-1/19-2). Kanoniczne komendy FT-710 tłumaczone są na CI-V (tabela w MAPA-FUNKCJI.md).
package main

import (
	"fmt"
	"strings"
	"sync"
	"time"
)

const civCtl = 0xE0 // adres kontrolera (PC), domyślny w CI-V

// civScopeSink: odbiorca danych widma CI-V 0x27 0x00 (źródło „icscope”); nil = widmo nieużywane.
var (
	civScopeMu   sync.Mutex
	civScopeSink func(pts []byte, startHz, endHz uint32, center bool)
)

func setCivScopeSink(f func(pts []byte, startHz, endHz uint32, center bool)) {
	civScopeMu.Lock()
	civScopeSink = f
	civScopeMu.Unlock()
}

// icProf: 2.2.2 – różnice między radiami Icom w jednym sterowniku CI-V (wspólny protokół, rozdz. „CONTROL COMMAND”).
// Numery pozycji menu 1A 05 (0 = brak w radiu), kodowanie MOD SOURCE, tłumik (11) i kopiowanie VFO (07).
type icProf struct {
	id, model                                           string
	addr                                                byte            // domyślny adres CI-V
	afOut, modLvl, dataOff, dataMod, keyer, ratio, link uint16          // 1A 05: AF out (USB), USB MOD level, DATA OFF MOD, DATA MOD, keyer type, dot/dash, CI-V USB Port
	modEnc                                              map[string]byte // FT-710 MOD SOURCE 0 MIC 1 USB 2 REAR 3 AUTO → kod radia
	modDec                                              map[byte]string
	att                                                 []byte   // RA00, RA01… → 11 xx
	attL                                                []string // etykiety tłumika (Caps.Att)
	vfoEq                                               byte     // 07 xx: A=B (IC-7300: A0) / MAIN=SUB (IC-7610: B1)
	pid                                                 []string
	vid                                                 string
	notes                                               []string
}

// IC-7300: wartości dokładnie jak w 2.2.1 (test identyczności ramek).
var icProf7300 = &icProf{id: "ic7300", model: "Icom IC-7300", addr: 0x94,
	afOut: 0x0060, modLvl: 0x0065, dataOff: 0x0066, dataMod: 0x0067, keyer: 0x0164, ratio: 0x0161, link: 0x0074,
	modEnc: map[string]byte{"0": 0x00, "1": 0x03, "2": 0x01, "3": 0x04}, // 00 MIC 01 ACC 02 MIC,ACC 03 USB 04 MIC,USB
	modDec: map[byte]string{0x00: "0", 0x01: "2", 0x02: "0", 0x03: "1", 0x04: "3"},
	att:    []byte{0x00, 0x20}, attL: []string{"OFF", "20 dB"}, vfoEq: 0xA0, vid: "10C4", pid: []string{"EA60"}}

// IC-7300MK2: IC-7300MK2 CI-V Reference Guide (2025): domyślny adres B6h; menu 1A 05: USB AF/IF Output > AF Output
// Level 00 70, MOD Input > USB MOD Level 00 81, DATA OFF MOD 00 84, DATA MOD 00 85 (00 MIC 01 USB 02 ACC 03 MIC,USB
// 04 MIC,ACC 05 LAN), Keyer Type 02 24, Dot/Dash Ratio 02 21; brak pozycji „CI-V USB Port Link/Unlink” (USB A/B).
// ATT 20 dB (11 00/20), 07 A0/B0 i 25/26 (Selected/Unselected VFO) jak w IC-7300.
var icProf7300MK2 = &icProf{id: "ic7300mk2", model: "Icom IC-7300MK2", addr: 0xB6,
	afOut: 0x0070, modLvl: 0x0081, dataOff: 0x0084, dataMod: 0x0085, keyer: 0x0224, ratio: 0x0221,
	modEnc: map[string]byte{"0": 0x00, "1": 0x01, "2": 0x02, "3": 0x03},
	modDec: map[byte]string{0x00: "0", 0x01: "1", 0x02: "2", 0x03: "3", 0x04: "0", 0x05: "0"},
	att:    []byte{0x00, 0x20}, attL: []string{"OFF", "20 dB"}, vfoEq: 0xA0, vid: "0C26",
	notes: []string{"IC-7300MK2: port USB (A) = CI-V. Widmo CI-V (27 00) przez USB-C włącza program; prędkości w radiu nie ustawia się (menu prędkości dotyczy tylko gniazda REMOTE).",
		"Port COM wskaż ręcznie, jeśli program nie wybierze go sam."}}

// IC-7610: IC-7610 CI-V Reference Guide: domyślny adres 98h; 27 00/14/15 – bajt odbiornika 00 = MAIN (program
// steruje tylko MAIN); menu 1A 05: AF Output Level (USB) 00 82, USB MOD Level 00 89, DATA OFF MOD 00 91, DATA1 MOD 00 92
// (kody jak IC-7300 + 05 LAN), CI-V USB Port 01 15, Key Type 02 31, Dot/Dash Ratio 02 28; ATT 11 00/06/12/18 (BCD dB);
// 07 B0 = zamiana MAIN/SUB, 07 B1 = MAIN→SUB (brak 07 A0); 25 01 = częstotliwość SUB.
var icProf7610 = &icProf{id: "ic7610", model: "Icom IC-7610", addr: 0x98,
	afOut: 0x0082, modLvl: 0x0089, dataOff: 0x0091, dataMod: 0x0092, keyer: 0x0231, ratio: 0x0228, link: 0x0115,
	modEnc: icProf7300.modEnc, modDec: map[byte]string{0x00: "0", 0x01: "2", 0x02: "0", 0x03: "1", 0x04: "3", 0x05: "0"},
	att: []byte{0x00, 0x06, 0x12, 0x18}, attL: []string{"OFF", "6 dB", "12 dB", "18 dB"}, vfoEq: 0xB1, vid: "10C4", pid: []string{"EA60"},
	notes: []string{"IC-7610: przełącznik MAIN|SUB przy VFO-A wybiera odbiornik, którym steruje program (nowość 3.2.0 – prosimy o zgłoszenie, czy działa); nadawanie i widmo CI-V zawsze z MAIN (MENU > SET > Connectors > CI-V: CI-V USB Port = Unlink from [REMOTE], CI-V USB Baud Rate = 115200).",
		"Wyjście IF: IF OUT z tyłu radia (dla zewnętrznego SDR)."}}

var icProfs = map[string]*icProf{"ic7300": icProf7300, "ic7300mk2": icProf7300MK2, "ic7610": icProf7610}

type ic7300Drv struct {
	mu       sync.Mutex
	p        *icProf
	addr     byte
	acc      []byte
	local    []string // odpowiedzi „wirtualne” (bez zapytania radia)
	keyed    bool
	keyOffAt time.Time
	fa       uint32
	faSet    uint32    // 3.0.5: ostatnia częstotliwość ustawiona przez program (baza przesunięcia przemiennika)
	faSetAt  time.Time // kiedy ustawiona
	icMode   byte      // 00 LSB, 01 USB, 02 AM, 03 CW, 04 RTTY, 05 FM, 07 CW-R, 08 RTTY-R
	icFil    byte
	data     bool
	modeOK   bool
	rit      int
	ritOn    bool
	xitOn    bool
	tuning   bool
	txOn     bool
	bkFull   bool
	split    bool
	os       byte
	rptOff   int // Hz (EX010318: 28 MHz, domyślnie 100 kHz)
	toneOn   bool
	tsqlOn   bool
	cwText   string
	bandFA   map[int]uint32
	scope    []byte
	scStart  uint32
	scEnd    uint32
	scCenter bool
	scMax    int
	w29      bool // 3.2.0: IC-7610 w trybie SUB – frame() dodaje 29 01 (drv_ic7610sub.go)
}

func newIC7300(addr byte) *ic7300Drv { return newIcom(icProf7300, addr) }

// newIcom: sterownik CI-V dla profilu radia; zły adres → domyślny adres modelu (IC-7300: 94h, menu SET > Connectors > CI-V).
func newIcom(p *icProf, addr byte) *ic7300Drv {
	if addr < 0x02 || addr > 0xDF {
		addr = p.addr
	}
	d := &ic7300Drv{p: p, addr: addr}
	d.Reset()
	return d
}

func (d *ic7300Drv) prof() *icProf {
	if d.p == nil {
		return icProf7300
	}
	return d.p
}

func (d *ic7300Drv) ID() string { return d.prof().id }

func (d *ic7300Drv) Reset() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.acc, d.local, d.keyed, d.modeOK = nil, nil, false, false
	d.rptOff, d.bandFA, d.scope = 100000, map[int]uint32{}, nil
}

// Init: przy wybranym widmie wbudowanym: Scope ON (27 10 01) i wysyłanie danych (27 11 01), s. 19-7.
// Dane płyną tylko przy „CI-V USB Port = Unlink from [REMOTE]” i „CI-V USB Baud Rate = 115200” (s. 19-7, uwaga *4).
// Odczyt 1A 05 00 74 (Link/Unlink, tylko odczyt) – ostrzeżenie w logu.
func (d *ic7300Drv) Init() []byte {
	var out []byte
	if l := d.prof().link; l != 0 {
		out = d.frame(0x1A, []byte{0x05, byte(l >> 8), byte(l)})
	}
	if getConfig().Radio.Scope == "builtin" {
		out = append(out, d.frame(0x27, []byte{0x10, 0x01})...)
		out = append(out, d.frame(0x27, []byte{0x11, 0x01})...)
	}
	return out
}

// ScopeOff: wyłącza wysyłanie danych widma (27 11 00) – przy zmianie źródła widma.
func (d *ic7300Drv) ScopeOff() []byte { return d.frame(0x27, []byte{0x11, 0x00}) }

var ic7300W = func() []int { // 1A 03: 00–09 = 50–500 Hz co 50, 10–40 = 600–3600 Hz co 100 (s. 19-4)
	w := make([]int, 41)
	for i := range w {
		if i < 10 {
			w[i] = 50 + 50*i
		} else {
			w[i] = 600 + 100*(i-10)
		}
	}
	return w
}()

func (d *ic7300Drv) Caps() Caps {
	c := ic7300Caps()
	if p := d.prof(); p != icProf7300 {
		c.ID, c.Model, c.Att, c.USBVID, c.USBPIDs, c.Notes = p.id, p.model, p.attL, p.vid, p.pid, p.notes
	}
	return c
}

func ic7300Caps() Caps {
	return Caps{ID: "ic7300", Model: "Icom IC-7300", Proto: "civ", MaxW: 100, MinW: 2, Baud: 115200, StopBits: 1,
		Bauds: []int{4800, 9600, 19200, 38400, 57600, 115200}, SSBW: ic7300W, CWW: ic7300W,
		Att: []string{"OFF", "20 dB"}, Pre: []string{"OFF", "P.AMP1", "P.AMP2"}, AGC: []int{1, 2, 3},
		Modes: "123456789ABCDF", Scope: "civ", CWMax: 30, USBVID: "10C4", USBPIDs: []string{"EA60"},
		Has: map[string]bool{"shift": false, "contour": false, "apf": false, "nar": false, "dnf": true, "nb": true, "nbLevel": true,
			"dnr": true, "dnrLevel": true, "agcOff": false, "agcAuto": false, "fine": false, "fast": false, "proc": true, "amc": false,
			"att": true, "pre": true, "split": true, "ftx": false, "atu": true, "cwText": true, "cwStop": true, "fm": true, "clar": true,
			"bandUpDown": false, "eq": false, "keyerType": true, "bkDelay": false, "meterVdd": true, "meterIdd": true, "spanCtl": true,
			"width": true, "memCh": true, "fmShiftMenu": true, "cwWeight": true, "meterDet": false, "dataNar": false, "txBpf": false,
			"psk": false},
		Notes: []string{"Widmo przez CI-V (komenda 27): w radiu MENU > SET > Connectors > CI-V: CI-V USB Port = Unlink from [REMOTE], CI-V USB Baud Rate = 115200.",
			"IC-7300 nie ma wyjścia IF ani RX OUT – zewnętrzny SDR wymaga osobnej anteny albo rozgałęźnika z ochroną przed nadawaniem."},
	}
}

// ---------- ramki ----------

func (d *ic7300Drv) frame(cmd byte, data []byte) []byte {
	if d.w29 && wrap29(cmd, data) {
		data, cmd = append([]byte{0x01, cmd}, data...), 0x29
	}
	b := []byte{0xFE, 0xFE, d.addr, civCtl, cmd}
	b = append(b, data...)
	return append(b, 0xFD)
}

func bcd2(v int) []byte { // 0000–9999 → 2 bajty BCD (big-endian, np. 01 28 = 128), s. 19-3
	if v < 0 {
		v = 0
	}
	return []byte{byte((v/1000)%10<<4 | (v/100)%10), byte((v/10)%10<<4 | v%10)}
}

func bcd1(v int) byte { return byte((v/10)%10<<4 | v%10) }

func unbcd(b []byte) (int, bool) { // big-endian BCD
	v := 0
	for _, x := range b {
		hi, lo := x>>4, x&0x0F
		if hi > 9 || lo > 9 {
			return 0, false
		}
		v = v*100 + int(hi)*10 + int(lo)
	}
	return v, true
}

// icSpanHalf: span z tabeli SS05 (FT-710: 2=5k … 9=1M, cała szerokość) → span IC-7300 „±” (połowa),
// dozwolone ±2,5/5/10/25/50/100/250/500 kHz (CI-V Reference, Scope span settings, s. 19-14).
var icSpanHalf = map[string]uint32{"SS0520000": 2500, "SS0530000": 5000, "SS0540000": 10000, "SS0550000": 25000,
	"SS0560000": 50000, "SS0570000": 100000, "SS0580000": 250000, "SS0590000": 500000}

func freqBCD(hz uint32) []byte { // 5 bajtów BCD, najmłodsza para cyfr pierwsza (s. 19-9 „Frequency data”)
	b := make([]byte, 5)
	for i := 0; i < 5; i++ {
		lo := hz % 10
		hz /= 10
		hi := hz % 10
		hz /= 10
		b[i] = byte(hi<<4 | lo)
	}
	return b
}

func unfreqBCD(b []byte) (uint32, bool) {
	var v uint32
	for i := len(b) - 1; i >= 0; i-- {
		hi, lo := b[i]>>4, b[i]&0x0F
		if hi > 9 || lo > 9 {
			return 0, false
		}
		v = v*100 + uint32(hi)*10 + uint32(lo)
	}
	return v, true
}

func lvl(n, max int) int { // n z 0..max → 0..255
	return clamp255(float64(n) * 255 / float64(max))
}

func unlvl(l, max int) int { return int(float64(l)*float64(max)/255 + 0.5) }

// ---------- tryby ----------

// icModeOf: kanoniczny MD (FT-710) → tryb CI-V, filtr, DATA.
func icModeOf(md string) (mode, fil byte, data, ok bool) {
	switch md {
	case "1":
		return 0x00, 1, false, true
	case "2":
		return 0x01, 1, false, true
	case "3":
		return 0x03, 1, false, true // CW (strona wg menu „CW Normal Side” – do sprawdzenia na radiu)
	case "7":
		return 0x07, 1, false, true // CW-R
	case "5":
		return 0x02, 1, false, true
	case "D":
		return 0x02, 3, false, true // AM-N → AM FIL3
	case "4":
		return 0x05, 1, false, true
	case "B":
		return 0x05, 2, false, true // FM-N → FM FIL2
	case "6":
		return 0x04, 1, false, true // RTTY
	case "9":
		return 0x08, 1, false, true // RTTY-R
	case "8":
		return 0x00, 1, true, true // LSB-D
	case "C":
		return 0x01, 1, true, true // USB-D
	case "A":
		return 0x05, 1, true, true // FM-D
	case "F":
		return 0x05, 2, true, true // FM-D, FIL2
	}
	return 0, 0, false, false // E (PSK) – brak w IC-7300
}

func canonMode(mode, fil byte, data bool) string {
	switch mode {
	case 0x00:
		if data {
			return "8"
		}
		return "1"
	case 0x01:
		if data {
			return "C"
		}
		return "2"
	case 0x02:
		if fil == 3 {
			return "D"
		}
		return "5"
	case 0x03:
		return "3"
	case 0x07:
		return "7"
	case 0x04:
		return "6"
	case 0x08:
		return "9"
	case 0x05:
		switch {
		case data && fil >= 2:
			return "F"
		case data:
			return "A"
		case fil >= 2:
			return "B"
		}
		return "4"
	}
	return ""
}

// pasma BS00–BS10 (FT-710 CAT s. 8) – domyślne częstotliwości przy pierwszym wyborze pasma
var icBandDef = []uint32{1840000, 3700000, 5354000, 7100000, 10120000, 14200000, 18100000, 21200000, 24940000, 28500000, 50150000}
var icBandLo = []uint32{1800000, 3500000, 5000000, 7000000, 10100000, 14000000, 18068000, 21000000, 24890000, 28000000, 50000000}
var icBandHi = []uint32{2000000, 4000000, 5500000, 7300000, 10150000, 14350000, 18168000, 21450000, 24990000, 29700000, 54000000}

// icSideband: 00 LSB poniżej 10 MHz, 01 USB od 10 MHz (konwencja SSB w bandplanie IARU).
func icSideband(hz uint32) byte {
	if hz < 10000000 {
		return 0x00
	}
	return 0x01
}

func bandOf(hz uint32) int {
	for i := range icBandLo {
		if hz >= icBandLo[i] && hz <= icBandHi[i] {
			return i
		}
	}
	return -1
}

// ---------- Supports / Encode ----------

func (d *ic7300Drv) Supports(cmd string) bool {
	b := cmdBody(cmd)
	if len(b) < 2 {
		return false
	}
	switch b[:2] {
	case "IS", "CO", "NA", "FN", "FT", "AO", "SD", "BU", "BD", "VT":
		return false
	case "SS": // 2.0.0 (t506): tylko ustawienie spanu (27 15) i trybu CENTER/FIX (27 14), bez odczytów
		_, ok := icSpanHalf[b]
		return ok || b == "SS0640000" || b == "SS06A0000"
	case "MD":
		if len(b) == 4 {
			_, _, _, ok := icModeOf(b[3:])
			return ok
		}
	case "GT":
		if len(b) == 4 {
			return b[3] >= '1' && b[3] <= '3'
		}
	case "RA": // 2.2.2: IC-7610 – 4 stopnie tłumika; IC-7300 bez zmian
		if p := d.prof(); p != icProf7300 && len(b) == 4 {
			return b[3] >= '0' && int(b[3]-'0') < len(p.att)
		}
	case "PR":
		return len(b) >= 3 && b[2] == '0' // PR0 = kompresor; PR1 (EQ) brak
	case "AG":
		return len(b) >= 3 && b[2] == '0' // 3.2.0: głośność tylko MAIN (14 01); AG1 (SUB) nie
	case "KY":
		return b == "KY05" || b == "KY00"
	case "KM":
		return strings.HasPrefix(b, "KM5")
	case "SH":
		if len(b) == 6 {
			return atoiDef(b[4:], 99) <= 40
		}
	case "BS":
		return atoiDef(b[2:], 99) <= 10
	case "PC":
		if len(b) == 5 {
			w := atoiDef(b[2:], 0)
			return w >= 2 && w <= 100
		}
	case "EX":
		if len(b) < 8 {
			return false
		}
		switch b[2:8] {
		case "010111", "010411", "020111", "010114", "010414", "010115", "010415", "020201", "020203", "020116", "010318":
			return true
		}
		return false
	}
	return true
}

func (d *ic7300Drv) Encode(cmd string) ([]byte, error) {
	if !d.Supports(cmd) {
		return nil, errUnsupported
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	b := cmdBody(cmd)
	if d.sub7610() { // 3.2.0: IC-7610 – program steruje odbiornikiem SUB
		if out, ok, err := d.encodeSub7610(b); ok {
			return out, err
		}
		d.w29 = true
		defer func() { d.w29 = false }()
	}
	f := d.frame
	cat := func(fr ...[]byte) []byte {
		var o []byte
		for _, x := range fr {
			o = append(o, x...)
		}
		return o
	}
	onoff := func(c bool) byte {
		if c {
			return 1
		}
		return 0
	}
	switch {
	case b == "TX1":
		d.keyed = true
		return f(0x1C, []byte{0x00, 0x01}), nil
	case strings.HasPrefix(b, "SS05"): // 27 15 00 + span ± (BCD jak „Frequency data”), CI-V Reference s. 19-14
		span := f(0x27, append([]byte{0x15, 0x00}, freqBCD(icSpanHalf[b])...))
		// 2.2.0 (t637): span działa tylko w trybie Center / SCROLL-C (s. 19-14). Gdy ramka widma 27 00 pokazała
		// Fixed / SCROLL-F, najpierw 27 14 00 00 (Center) – inaczej radio przyjmuje 27 15, ale widmo się nie zmienia.
		if d.scEnd > 0 && !d.scCenter {
			return cat(f(0x27, []byte{0x14, 0x00, 0x00}), span), nil
		}
		return span, nil
	case b == "SS0640000" || b == "SS06A0000": // 27 14 00 00=Center / 01=Fixed, s. 19-14
		return f(0x27, []byte{0x14, 0x00, onoff(b == "SS06A0000")}), nil
	case b == "TX0":
		if d.keyed {
			d.keyOffAt = time.Now()
		}
		d.keyed = false
		return f(0x1C, []byte{0x00, 0x00}), nil
	case b == "TX":
		return f(0x1C, []byte{0x00}), nil
	case b == "RI0":
		return cat(f(0x1C, []byte{0x00}), f(0x1C, []byte{0x01})), nil
	case b == "FA":
		return f(0x03, nil), nil
	case b == "FB":
		return f(0x25, []byte{0x01}), nil
	case strings.HasPrefix(b, "FA") && len(b) == 11:
		hz := uint32(atoiDef(b[2:], 0))
		d.fa = hz
		d.faSet, d.faSetAt = hz, time.Now()
		if bd := bandOf(hz); bd >= 0 {
			d.bandFA[bd] = hz
		}
		return f(0x05, freqBCD(hz)), nil
	case strings.HasPrefix(b, "FB") && len(b) == 11:
		return f(0x25, append([]byte{0x01}, freqBCD(uint32(atoiDef(b[2:], 0)))...)), nil
	case b == "MD0":
		return cat(f(0x04, nil), f(0x1A, []byte{0x06})), nil
	case strings.HasPrefix(b, "MD0") && len(b) == 4:
		m, fil, data, _ := icModeOf(b[3:])
		dd := []byte{0x00, 0x00}
		if data {
			dd = []byte{0x01, fil}
		}
		return cat(f(0x06, []byte{m, fil}), f(0x1A, append([]byte{0x06}, dd...))), nil
	case strings.HasPrefix(b, "MD1"):
		return d.encodeMD1(b)
	case b == "SM0" || b == "RM1":
		return f(0x15, []byte{0x02}), nil
	case strings.HasPrefix(b, "RM") && len(b) == 3:
		sub := map[byte]byte{'3': 0x14, '4': 0x13, '5': 0x11, '6': 0x12, '7': 0x16, '8': 0x15}[b[2]]
		if sub == 0 {
			return nil, errUnsupported
		}
		return f(0x15, []byte{sub}), nil
	case b == "IF":
		return cat(f(0x21, []byte{0x00}), f(0x21, []byte{0x01}), f(0x21, []byte{0x02})), nil
	case b == "SH0":
		return f(0x1A, []byte{0x03}), nil
	case strings.HasPrefix(b, "SH00") && len(b) == 6:
		return f(0x1A, []byte{0x03, bcd1(atoiDef(b[4:], 0))}), nil
	case b == "PC":
		return f(0x14, []byte{0x0A}), nil
	case strings.HasPrefix(b, "PC") && len(b) == 5:
		return f(0x14, append([]byte{0x0A}, bcd2(lvl(atoiDef(b[2:], 0), 100))...)), nil
	case b == "ID":
		return f(0x19, []byte{0x00}), nil
	case strings.HasPrefix(b, "BS"):
		bd := atoiDef(b[2:], 0)
		hz := d.bandFA[bd]
		if hz == 0 {
			hz = icBandDef[bd]
		}
		d.fa = hz
		out := f(0x05, freqBCD(hz))
		// 2.2.0 (t607): SSB wg bandplanu – LSB poniżej 10 MHz, USB od 10 MHz (DATA i filtr bez zmian)
		if sb := icSideband(hz); d.modeOK && (d.icMode == 0x00 || d.icMode == 0x01) && sb != d.icMode {
			out = cat(out, f(0x06, []byte{sb, d.icFil}))
			if d.data {
				out = cat(out, f(0x1A, []byte{0x06, 0x01, d.icFil}))
			}
		}
		return out, nil
	case strings.HasPrefix(b, "MC0") && len(b) == 5:
		return f(0x08, []byte{0x00, bcd1(atoiDef(b[3:], 1))}), nil
	case b == "CF000":
		return cat(f(0x21, []byte{0x01}), f(0x21, []byte{0x02})), nil
	case b == "CF001":
		return f(0x21, []byte{0x00}), nil
	case strings.HasPrefix(b, "CF001") && len(b) == 10:
		v := atoiDef(b[6:], 0)
		sign := byte(0)
		if b[5] == '-' {
			sign = 1
		}
		// 21 00: (10 Hz|1 Hz) (1 kHz|100 Hz) (00 + / 01 −), s. 19-13
		return f(0x21, []byte{0x00, bcd1(v % 100), bcd1(v / 100 % 100), sign}), nil
	case strings.HasPrefix(b, "CF000") && len(b) == 10:
		return cat(f(0x21, []byte{0x01, onoff(b[5] == '1')}), f(0x21, []byte{0x02, onoff(b[6] == '1')})), nil
	case b == "AC":
		return f(0x1C, []byte{0x01}), nil
	case b == "AC000" || b == "AC001":
		return f(0x1C, []byte{0x01, b[4] - '0'}), nil
	case b == "AC003":
		d.tuning = true
		return f(0x1C, []byte{0x01, 0x02}), nil
	case b == "OS0":
		d.local = append(d.local, fmt.Sprintf("OS0%d", d.os))
		return f(0x0F, nil), nil
	case strings.HasPrefix(b, "OS0") && len(b) == 4:
		// Przesunięcie przemiennika przez SPLIT: VFO nieaktywne (25 01) = VFO ± przesunięcie, 0F 01 (do sprawdzenia na radiu)
		d.os = b[3] - '0'
		if d.os == 0 {
			return f(0x0F, []byte{0x00}), nil
		}
		off := d.rptOff // przesunięcie z EX010318 (RPT SHIFT 28 MHz); przemienniki FM w bandplanie są na 10 m
		// 3.0.5: tuż po FA z programu baza = ustawiona częstotliwość – spóźniona odpowiedź radia na wcześniejszy
		// odczyt (stara częstotliwość) nie może przesunąć nadawania przemiennika (np. 13,974 zamiast 29,520 MHz)
		base := d.fa
		if d.faSet != 0 && time.Since(d.faSetAt) < 2*time.Second {
			base = d.faSet
		}
		tx := int64(base) + int64(off)
		if d.os == 2 {
			tx = int64(base) - int64(off)
		}
		if tx <= 0 {
			return nil, errUnsupported
		}
		fm, err := d.encodeMD1("MD14") // radio nadaje na drugim VFO – tam też musi być FM (icomvfob.go)
		if err != nil {
			return nil, err
		}
		return cat(f(0x25, append([]byte{0x01}, freqBCD(uint32(tx))...)), fm, f(0x0F, []byte{0x01})), nil
	case b == "CT0":
		return cat(f(0x16, []byte{0x42}), f(0x16, []byte{0x43})), nil
	case strings.HasPrefix(b, "CT0") && len(b) == 4:
		tone, tsql := byte(0), byte(0)
		switch b[3] {
		case '1':
			tsql = 1 // ENC/DEC → TSQL
		case '2':
			tone = 1 // ENC → TONE
		}
		return cat(f(0x16, []byte{0x42, tone}), f(0x16, []byte{0x43, tsql})), nil
	case b == "CN00":
		return f(0x1B, []byte{0x00}), nil
	case strings.HasPrefix(b, "CN00") && len(b) == 7:
		i := atoiDef(b[4:], 0)
		if i < 0 || i >= len(ctcssTones) {
			return nil, errUnsupported
		}
		t := ctcssTones[i] // dziesiąte Hz; 1B 00/01: 00 (100|10 Hz) (1|0,1 Hz), s. 19-13
		td := []byte{0x00, bcd1(t / 100), bcd1(t % 100)}
		return cat(f(0x1B, append([]byte{0x00}, td...)), f(0x1B, append([]byte{0x01}, td...))), nil
	case b == "PA0":
		return f(0x16, []byte{0x02}), nil
	case strings.HasPrefix(b, "PA0") && len(b) == 4:
		return f(0x16, []byte{0x02, b[3] - '0'}), nil
	case b == "RA0":
		return f(0x11, nil), nil
	case strings.HasPrefix(b, "RA0") && len(b) == 4:
		att := d.prof().att
		return f(0x11, []byte{att[min(int(b[3]-'0'), len(att)-1)]}), nil // IC-7300: RA00 → 00, inne → 20 (20 dB)
	case b == "NB0":
		return f(0x16, []byte{0x22}), nil
	case strings.HasPrefix(b, "NB0") && len(b) == 4:
		return f(0x16, []byte{0x22, b[3] - '0'}), nil
	case b == "NL0":
		return f(0x14, []byte{0x12}), nil
	case strings.HasPrefix(b, "NL0") && len(b) == 6:
		return f(0x14, append([]byte{0x12}, bcd2(lvl(atoiDef(b[3:], 0), 10))...)), nil
	case b == "NR0":
		return f(0x16, []byte{0x40}), nil
	case strings.HasPrefix(b, "NR0") && len(b) == 4:
		return f(0x16, []byte{0x40, b[3] - '0'}), nil
	case b == "RL0":
		return f(0x14, []byte{0x06}), nil
	case strings.HasPrefix(b, "RL0") && len(b) == 5:
		return f(0x14, append([]byte{0x06}, bcd2(lvl(atoiDef(b[3:], 1), 15))...)), nil
	case b == "BC0":
		return f(0x16, []byte{0x41}), nil
	case strings.HasPrefix(b, "BC0") && len(b) == 4:
		return f(0x16, []byte{0x41, b[3] - '0'}), nil
	case b == "GT0":
		return f(0x16, []byte{0x12}), nil
	case strings.HasPrefix(b, "GT0") && len(b) == 4:
		return f(0x16, []byte{0x12, b[3] - '0'}), nil
	case b == "ST":
		return f(0x0F, nil), nil
	case b == "ST0" || b == "ST1":
		return f(0x0F, []byte{b[2] - '0'}), nil
	case b == "SV":
		return f(0x07, []byte{0xB0}), nil
	case b == "AB":
		return f(0x07, []byte{d.prof().vfoEq}), nil
	case b == "BA": // B→A: zamiana (B0), potem A=B (A0; IC-7610: B1 MAIN→SUB)
		return cat(f(0x07, []byte{0xB0}), f(0x07, []byte{d.prof().vfoEq})), nil
	case b == "KS":
		return f(0x14, []byte{0x0C}), nil
	case strings.HasPrefix(b, "KS") && len(b) == 5:
		w := atoiDef(b[2:], 20)
		if w < 6 {
			w = 6
		}
		if w > 48 {
			w = 48
		}
		return f(0x14, append([]byte{0x0C}, bcd2(lvl(w-6, 42))...)), nil
	case b == "KR":
		k := d.prof().keyer
		return f(0x1A, []byte{0x05, byte(k >> 8), byte(k)}), nil
	case b == "KR0" || b == "KR1":
		t := byte(0x00) // 00 Straight
		if b[2] == '1' {
			t = 0x02 // 02 Paddle
		}
		k := d.prof().keyer
		return f(0x1A, []byte{0x05, byte(k >> 8), byte(k), t}), nil
	case b == "BI":
		return f(0x16, []byte{0x47}), nil
	case b == "BI0" || b == "BI1":
		v := byte(0)
		if b[2] == '1' {
			v = 1 // SEMI
			if d.bkFull {
				v = 2
			}
		}
		return f(0x16, []byte{0x47, v}), nil
	case b == "KP":
		return f(0x14, []byte{0x09}), nil
	case strings.HasPrefix(b, "KP") && len(b) == 4:
		hz := 300 + 10*atoiDef(b[2:], 30)
		if hz > 900 {
			hz = 900
		}
		return f(0x14, append([]byte{0x09}, bcd2(lvl(hz-300, 600))...)), nil
	case strings.HasPrefix(b, "KM5"):
		d.cwText = b[3:]
		return nil, nil // tekst trafia do radia dopiero z KY05 (17 = wysłanie, s. 19-13)
	case b == "KY05":
		t := d.cwText
		if len(t) > 30 {
			t = t[:30]
		}
		return f(0x17, []byte(t)), nil
	case b == "KY00":
		return f(0x17, []byte{0xFF}), nil // „FF” zatrzymuje wysyłanie (s. 19-13)
	case b == "PR0":
		return f(0x16, []byte{0x44}), nil
	case strings.HasPrefix(b, "PR0") && len(b) == 4:
		return f(0x16, []byte{0x44, onoff(b[3] == '2')}), nil
	case b == "PL":
		return f(0x14, []byte{0x0E}), nil
	case strings.HasPrefix(b, "PL") && len(b) == 5:
		return f(0x14, append([]byte{0x0E}, bcd2(lvl((atoiDef(b[2:], 0)+5)/10, 10))...)), nil
	case b == "MG":
		return f(0x14, []byte{0x0B}), nil
	case strings.HasPrefix(b, "MG") && len(b) == 5:
		return f(0x14, append([]byte{0x0B}, bcd2(lvl(atoiDef(b[2:], 0), 100))...)), nil
	// 3.2.0: RF GAIN i SQL – 14 02 / 14 03, 0000–0255 (IC-7300 Full Manual s. 19-3); kanon FT-710: RG 0–255, SQ 0–100
	case b == "AG0": // 3.2.0: AF level 14 01, 0000–0255 (IC-7300 Full Manual s. 19-3); kanon AG0 000–255
		return f(0x14, []byte{0x01}), nil
	case strings.HasPrefix(b, "AG0") && len(b) == 6:
		return f(0x14, append([]byte{0x01}, bcd2(lvl(atoiDef(b[3:], 0), 255))...)), nil
	case b == "RG0":
		return f(0x14, []byte{0x02}), nil
	case strings.HasPrefix(b, "RG0") && len(b) == 6:
		return f(0x14, append([]byte{0x02}, bcd2(lvl(atoiDef(b[3:], 0), 255))...)), nil
	case b == "SQ0":
		return f(0x14, []byte{0x03}), nil
	case strings.HasPrefix(b, "SQ0") && len(b) == 6:
		return f(0x14, append([]byte{0x03}, bcd2(lvl(atoiDef(b[3:], 0), 100))...)), nil
	case strings.HasPrefix(b, "EX"):
		return d.encodeEX(b[2:8], b[8:])
	}
	return nil, errUnsupported
}

func (d *ic7300Drv) encodeEX(id, val string) ([]byte, error) {
	f := d.frame
	rd := val == ""
	pf := d.prof()
	item := func(n uint16, data ...byte) []byte {
		return f(0x1A, append([]byte{0x05, byte(n >> 8), byte(n)}, data...))
	}
	switch id {
	case "010111", "010411", "020111": // AF output level to ACC/USB (1A 05 00 60) – wspólny dla trybów
		if rd {
			return item(pf.afOut), nil
		}
		return item(pf.afOut, bcd2(lvl(atoiDef(val, 0), 100))...), nil
	case "010115", "010415": // MOD input level from USB (1A 05 00 65)
		if rd {
			return item(pf.modLvl), nil
		}
		return item(pf.modLvl, bcd2(lvl(atoiDef(val, 0), 100))...), nil
	case "010114": // DATA OFF MOD (1A 05 00 66)
		if rd {
			return item(pf.dataOff), nil
		}
		return item(pf.dataOff, pf.modEnc[val]), nil
	case "010414": // DATA MOD (1A 05 00 67)
		if rd {
			return item(pf.dataMod), nil
		}
		return item(pf.dataMod, pf.modEnc[val]), nil
	case "020201": // KEYER TYPE → 1A 05 01 64 (00 Straight, 01 Bug-key, 02 Paddle)
		if rd {
			return item(pf.keyer), nil
		}
		t := byte(0x02)
		switch val {
		case "0":
			t = 0x00
		case "1":
			t = 0x01
		}
		return item(pf.keyer, t), nil
	case "020203": // CW WEIGHT 25–45 → dot/dash ratio 28–45 (1A 05 01 61)
		if rd {
			return item(pf.ratio), nil
		}
		w := atoiDef(val, 30)
		if w < 28 {
			w = 28
		}
		return item(pf.ratio, bcd1(w)), nil
	case "020116": // BK-IN TYPE 0 SEMI 1 FULL → 16 47 01/02 (tylko gdy BK-IN włączony)
		if rd {
			return f(0x16, []byte{0x47}), nil
		}
		d.bkFull = val == "1"
		return nil, nil
	case "010318": // RPT SHIFT(28MHz) – pamiętane w programie (OS przez SPLIT)
		if rd {
			d.local = append(d.local, fmt.Sprintf("EX010318%04d", d.rptOff/1000))
			return nil, nil
		}
		d.rptOff = atoiDef(val, 100) * 1000
		return nil, nil
	}
	return nil, errUnsupported
}

// ---------- Decode ----------

func (d *ic7300Drv) Decode(in []byte, emit func(string)) {
	d.mu.Lock()
	loc := d.local
	d.local = nil
	d.mu.Unlock()
	for _, s := range loc {
		emit(s)
	}
	for _, x := range in {
		d.acc = append(d.acc, x)
		if len(d.acc) > 700 {
			d.acc = d.acc[:0]
			continue
		}
		if x != 0xFD {
			continue
		}
		fr := d.acc
		d.acc = nil
		i := 0
		for i+1 < len(fr) && !(fr[i] == 0xFE && fr[i+1] == 0xFE) {
			i++
		}
		for i+2 < len(fr) && fr[i+2] == 0xFE { // dodatkowe preambuły FE
			i++
		}
		fr = fr[i:]
		if len(fr) < 6 || fr[0] != 0xFE || fr[1] != 0xFE {
			continue
		}
		dst, src := fr[2], fr[3]
		if (dst != civCtl && dst != 0x00) || src != d.addr { // echo naszych ramek (dst = radio) i obce adresy pomijamy
			continue
		}
		cmd, p := fr[4], fr[5:len(fr)-1]
		if d.sub7610() {
			var ok bool
			if cmd, p, ok = subIn7610(cmd, p); !ok {
				continue
			}
		}
		for _, s := range d.answer(cmd, p) {
			emit(s)
		}
	}
}

func icSmeter(ic int) int { // 15 02: 0=S0, 120=S9, 241=S9+60 → FT-710 SM: 130=S9, 255=S9+60
	if ic <= 120 {
		return ic * 130 / 120
	}
	return clamp255(130 + float64(ic-120)*125/121)
}

func (d *ic7300Drv) ifString() string {
	sign := "+"
	r := d.rit
	if r < 0 {
		sign, r = "-", -r
	}
	md := canonMode(d.icMode, d.icFil, d.data)
	if md == "" || !d.modeOK {
		md = "0"
	}
	return fmt.Sprintf("IF000%09d%s%04d%c%c%s0000", d.fa, sign, r, b01(d.ritOn), b01(d.xitOn), md)
}

func b01(c bool) byte {
	if c {
		return '1'
	}
	return '0'
}

func (d *ic7300Drv) answer(cmd byte, p []byte) []string {
	d.mu.Lock()
	defer d.mu.Unlock()
	switch cmd {
	case 0xFB:
		return nil
	case 0xFA:
		return []string{"?"}
	case 0x00, 0x03: // częstotliwość (transceive / odczyt)
		if hz, ok := unfreqBCD(p); ok && len(p) == 5 {
			d.fa = hz
			if bd := bandOf(hz); bd >= 0 {
				d.bandFA[bd] = hz
			}
			return []string{fmt.Sprintf("FA%09d", hz)}
		}
	case 0x25:
		if len(p) == 6 {
			if hz, ok := unfreqBCD(p[1:]); ok {
				if p[0] == 0x01 {
					return []string{fmt.Sprintf("FB%09d", hz)}
				}
				d.fa = hz
				return []string{fmt.Sprintf("FA%09d", hz)}
			}
		}
	case 0x01, 0x04: // tryb + filtr
		if len(p) >= 1 {
			d.icMode = p[0]
			if len(p) >= 2 {
				d.icFil = p[1]
			}
			d.modeOK = true
			if m := canonMode(d.icMode, d.icFil, d.data); m != "" {
				return []string{"MD0" + m}
			}
		}
	case 0x26:
		return d.answer26(p)
	case 0x0F:
		if len(p) == 1 {
			d.split = p[0] == 1
			if !d.split {
				d.os = 0
			}
			return []string{fmt.Sprintf("ST%d", p[0]&1)}
		}
	case 0x11:
		if len(p) == 1 {
			if p[0] == 0 {
				return []string{"RA00"}
			}
			for i, a := range d.prof().att {
				if i > 0 && a == p[0] {
					return []string{fmt.Sprintf("RA0%d", i)}
				}
			}
			return []string{"RA01"}
		}
	case 0x14:
		if len(p) == 3 {
			l, ok := unbcd(p[1:])
			if !ok {
				return nil
			}
			switch p[0] {
			case 0x0A:
				return []string{fmt.Sprintf("PC%03d", unlvl(l, 100))}
			case 0x06:
				n := unlvl(l, 15)
				if n < 1 {
					n = 1
				}
				return []string{fmt.Sprintf("RL0%02d", n)}
			case 0x12:
				return []string{fmt.Sprintf("NL0%03d", unlvl(l, 10))}
			case 0x0C:
				return []string{fmt.Sprintf("KS%03d", unlvl(l, 42)+6)}
			case 0x09:
				return []string{fmt.Sprintf("KP%02d", unlvl(l, 600)/10)}
			case 0x0E:
				return []string{fmt.Sprintf("PL%03d", unlvl(l, 10)*10)}
			case 0x0B:
				return []string{fmt.Sprintf("MG%03d", unlvl(l, 100))}
			case 0x01:
				return []string{fmt.Sprintf("AG0%03d", unlvl(l, 255))}
			case 0x02:
				return []string{fmt.Sprintf("RG0%03d", unlvl(l, 255))}
			case 0x03:
				return []string{fmt.Sprintf("SQ0%03d", unlvl(l, 100))}
			}
		}
	case 0x15:
		if len(p) == 3 {
			l, ok := unbcd(p[1:])
			if !ok {
				return nil
			}
			rm := func(n byte, v int) []string { return []string{fmt.Sprintf("RM%c%03d000", n, clamp255(float64(v)))} }
			switch p[0] {
			case 0x02:
				return []string{fmt.Sprintf("SM0%03d", icSmeter(l))}
			case 0x11: // PO: 0=0 %, 143=50 %, 213=100 % → FT-710: W·255/100
				w := interp(float64(l), [][2]float64{{0, 0}, {143, 50}, {213, 100}, {255, 120}})
				return rm('5', int(w*255/100+0.5))
			case 0x12: // SWR: 48=1,5, 80=2,0, 120=3,0 → skala FT-710 (48, 80, 128)
				return rm('6', int(interp(float64(l), [][2]float64{{0, 0}, {48, 48}, {80, 80}, {120, 128}, {255, 255}})+0.5))
			case 0x13: // ALC 0–120 (max) → 0–255
				return rm('4', l*255/120)
			case 0x14: // COMP: 130=15 dB, 241=30 dB → FT-710 dB·255/30
				db := interp(float64(l), [][2]float64{{0, 0}, {130, 15}, {241, 30}, {255, 32}})
				return rm('3', int(db*255/30+0.5))
			case 0x15:
				return rm('8', l)
			case 0x16:
				return rm('7', l)
			}
		}
	case 0x16:
		if len(p) == 2 {
			v := p[1]
			switch p[0] {
			case 0x02:
				return []string{fmt.Sprintf("PA0%d", v)}
			case 0x12:
				return []string{fmt.Sprintf("GT0%d", v)}
			case 0x22:
				return []string{fmt.Sprintf("NB0%d", v)}
			case 0x40:
				return []string{fmt.Sprintf("NR0%d", v)}
			case 0x41:
				return []string{fmt.Sprintf("BC0%d", v)}
			case 0x42:
				d.toneOn = v == 1
				return []string{d.ctString()}
			case 0x43:
				d.tsqlOn = v == 1
				return []string{d.ctString()}
			case 0x44:
				return []string{fmt.Sprintf("PR0%d", v+1)}
			case 0x47:
				if v == 2 {
					d.bkFull = true
				} else if v == 1 {
					d.bkFull = false
				}
				bi := 0
				if v > 0 {
					bi = 1
				}
				return []string{fmt.Sprintf("BI%d", bi), fmt.Sprintf("EX020116%c", b01(d.bkFull))}
			}
		}
	case 0x19:
		if len(p) == 2 && p[0] == 0x00 {
			return []string{fmt.Sprintf("ID%04X", p[1])}
		}
	case 0x1A:
		return d.answer1A(p)
	case 0x1B:
		if len(p) == 4 && p[0] == 0x00 {
			if t, ok := unbcd(p[1:]); ok {
				for i, x := range ctcssTones {
					if x == t {
						return []string{fmt.Sprintf("CN00%03d", i)}
					}
				}
			}
		}
	case 0x1C:
		if len(p) == 2 && p[0] == 0x00 {
			d.txOn = p[1] == 1
			tx := "TX0"
			if d.txOn {
				tx = "TX2" // nadawanie nie z CAT (PTT/klucz)
				if d.keyed || (!d.keyOffAt.IsZero() && time.Since(d.keyOffAt) < 3*time.Second) {
					tx = "TX1" // nasze CAT TX (albo radio wciąż nadaje po naszym TX0 → program ponowi TX0)
				}
			}
			return []string{tx, d.riString()}
		}
		if len(p) == 2 && p[0] == 0x01 {
			d.tuning = p[1] == 2
			ac := p[1]
			if ac == 2 {
				ac = 3
			}
			return []string{fmt.Sprintf("AC00%d", ac), d.riString()}
		}
	case 0x21:
		switch {
		case len(p) == 4 && p[0] == 0x00:
			lo, ok1 := unbcd(p[1:2])
			hi, ok2 := unbcd(p[2:3])
			if ok1 && ok2 {
				d.rit = hi*100 + lo
				if p[3] == 1 {
					d.rit = -d.rit
				}
				return []string{d.ifString()}
			}
		case len(p) == 2 && p[0] == 0x01:
			d.ritOn = p[1] == 1
			return []string{d.cfString(), d.ifString()}
		case len(p) == 2 && p[0] == 0x02:
			d.xitOn = p[1] == 1
			return []string{d.cfString(), d.ifString()}
		}
	case 0x27:
		if len(p) >= 1 && p[0] == 0x00 {
			d.scopeData(p[1:])
		}
	}
	return nil
}

func (d *ic7300Drv) cfString() string {
	return fmt.Sprintf("CF000%c%c000", b01(d.ritOn), b01(d.xitOn))
}

func (d *ic7300Drv) ctString() string {
	switch {
	case d.tsqlOn:
		return "CT01"
	case d.toneOn:
		return "CT02"
	}
	return "CT00"
}

func (d *ic7300Drv) riString() string {
	return fmt.Sprintf("RI000%c0%c00", b01(d.txOn), b01(d.tuning))
}

func (d *ic7300Drv) answer1A(p []byte) []string {
	switch {
	case len(p) == 2 && p[0] == 0x03: // szerokość filtra
		if v, ok := unbcd(p[1:]); ok {
			return []string{fmt.Sprintf("SH00%02d", v)}
		}
	case len(p) == 3 && p[0] == 0x06: // DATA + filtr
		d.data = p[1] == 1
		if m := canonMode(d.icMode, d.icFil, d.data); m != "" && d.modeOK {
			return []string{"MD0" + m}
		}
	case len(p) >= 4 && p[0] == 0x05:
		id := uint16(p[1])<<8 | uint16(p[2])
		v := p[3:]
		lv := func() int { l, _ := unbcd(v); return unlvl(l, 100) }
		pf := d.prof()
		switch {
		case id == pf.afOut:
			if len(v) == 2 {
				n := lv()
				return []string{fmt.Sprintf("EX010111%03d", n), fmt.Sprintf("EX010411%03d", n), fmt.Sprintf("EX020111%03d", n)}
			}
		case id == pf.modLvl:
			if len(v) == 2 {
				n := lv()
				return []string{fmt.Sprintf("EX010115%03d", n), fmt.Sprintf("EX010415%03d", n)}
			}
		case id == pf.dataOff || id == pf.dataMod:
			src := pf.modDec[v[0]]
			if id == pf.dataOff {
				return []string{"EX010114" + src}
			}
			return []string{"EX010414" + src}
		case id == pf.keyer:
			t := map[byte]string{0x00: "0", 0x01: "1", 0x02: "2"}[v[0]]
			kr := "1"
			if v[0] == 0 {
				kr = "0"
			}
			return []string{"EX020201" + t, "KR" + kr}
		case id == pf.ratio:
			if w, ok := unbcd(v[:1]); ok {
				return []string{fmt.Sprintf("EX020203%02d", w)}
			}
		case pf.link != 0 && id == pf.link: // CI-V USB Port: 00 Link to [REMOTE], 01 Unlink (IC-7300 s. 19-6)
			if v[0] == 0x00 && getConfig().Radio.Scope == "builtin" {
				return []string{"?CIV-LINK"}
			}
		}
	}
	return nil
}

// scopeData: 27 00 – [00 Main] [nr części 01–11] [liczba części 11] … (s. 19-14). Część 1: tryb, 2× częst., poza zakresem.
func (d *ic7300Drv) scopeData(p []byte) {
	if len(p) < 3 || p[0] != 0x00 {
		return
	}
	seq, ok1 := unbcd(p[1:2])
	max, ok2 := unbcd(p[2:3])
	if !ok1 || !ok2 || seq < 1 || max < 1 {
		return
	}
	r := p[3:]
	if seq == 1 {
		d.scope = d.scope[:0]
		d.scMax = max
		if len(r) >= 12 {
			mode := r[0]
			f1, _ := unfreqBCD(r[1:6])
			f2, _ := unfreqBCD(r[6:11])
			oor := r[11] == 1
			// Center: środek + połowa spanu; Fixed / SCROLL-C / SCROLL-F: dolna i górna krawędź (CI-V Reference Guide
			// IC-7300MK2, „Scope waveform data”). SCROLL-C jako środek tylko, gdy druga liczba jest mniejsza (to nie krawędź) –
			// MK2 w SCROLL-C wysyła krawędzie i widmo było odrzucane (zgłoszenie SQ9PG).
			if mode == 0x00 || (mode == 0x02 && f2 < f1) {
				d.scStart, d.scEnd, d.scCenter = f1-f2, f1+f2, true
			} else {
				d.scStart, d.scEnd, d.scCenter = f1, f2, false
			}
			if oor {
				d.scMax = -1
			}
			if len(r) > 12 { // przez LAN/RS całość w jednej ramce
				d.scope = append(d.scope, r[12:]...)
			}
		}
		if max == 1 {
			d.flushScope()
		}
		return
	}
	if d.scMax < 0 {
		return
	}
	d.scope = append(d.scope, r...)
	if seq == max {
		d.flushScope()
	}
}

func (d *ic7300Drv) flushScope() {
	if len(d.scope) < 50 || d.scEnd <= d.scStart {
		return
	}
	pts := append([]byte(nil), d.scope...)
	st, en, c := d.scStart, d.scEnd, d.scCenter
	civScopeMu.Lock()
	sink := civScopeSink
	civScopeMu.Unlock()
	if sink != nil {
		go sink(pts, st, en, c)
	}
}
