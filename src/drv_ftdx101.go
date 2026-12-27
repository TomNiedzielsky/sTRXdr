// SPDX-License-Identifier: GPL-3.0-only
//
// Sterownik Yaesu FTDX101D. Źródło: FTDX101MP/FTDX101D CAT Operation Reference Manual 2308-L (docs/).
// Komendy wspólne z FT-710 idą 1:1 (P1=0 = MAIN Band). Różnice (strony PDF instrukcji 2308-L):
//
//	FT  (s.14): ustawienie FT2 = nadajnik MAIN, FT3 = nadajnik SUB (FT0/FT1 przełączają!) → kanoniczne FT0/FT1 → FT2/FT3
//	AC  (s.7):  P3 2 = Tuning Start/Stop (FT-710: 3) → AC003 → AC002
//	KY  (s.16): KY P1; P1 1–5 pamięć keyera 1–5 (FT-710: KY0P2), brak komendy STOP → zatrzymanie: BI0 (modes.go)
//	CF  brak → RT (s.21), XT (s.25), RC (s.20), RU (s.21), RD (s.20)
//	RI  (s.21): RI P1; P1 0 = Hi-SWR, odpowiedź RI P1 P2 – brak stanu TX/tunera (bierzemy z TX; i AC;)
//	SH  (s.22): Tabela 3 inna niż FT-710 (SSB 00–21, CW/RTTY/PSK 00–18)
//	EX  (s.10–12): inne numery menu (tabela exMapFTDX)
//	SS  (s.23): tylko ustawienia ekranu – radio nie wysyła danych widma przez USB/CAT
//	VT  (s.24): VC TUNE (MAIN/SUB) – tylko FTDX101
package main

import (
	"fmt"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
)

type ftdxEX struct {
	ids []string // numery FTDX101 (pierwszy = odczyt)
}

// exMapFTDX: kanoniczny numer EX (FT-710) → numer(y) FTDX101D. Brak w mapie = brak odpowiednika.
var exMapFTDX = map[string][]string{
	"010111": {"010109"},                                             // SSB OUT LEVEL
	"010113": {"010110"},                                             // SSB TX BPF SEL
	"010114": {"010111", "010112"},                                   // SSB MOD SOURCE (0 MIC 1 REAR) + REAR SELECT (0 DATA 1 USB)
	"010115": {"010113"},                                             // SSB RPORT GAIN
	"010411": {"010411"},                                             // DATA OUT LEVEL
	"010413": {"010412"},                                             // DATA TX BPF SEL
	"010414": {"010413", "010414"},                                   // DATA MOD SOURCE + REAR SELECT
	"010415": {"010415"},                                             // DATA RPORT GAIN
	"010420": {"010405"},                                             // 2.2.0: DATA SHIFT (SSB) 0000–3000 Hz (MODE PSK/DATA 05, s. 11)
	"010318": {"010315"},                                             // RPT SHIFT(28MHz) 0000–1000 (kHz, 10 kHz/step)
	"020111": {"020109"},                                             // CW OUT LEVEL
	"020116": {"020111"},                                             // CW BK-IN TYPE
	"020201": {"020201", "020203"},                                   // F KEYER TYPE + R KEYER TYPE (ta sama wartość)
	"020203": {"020205"},                                             // CW WEIGHT
	"020210": {"020212"},                                             // CW MEMORY 5 (TEXT/MESSAGE)
	"020115": {"020115"},                                             // 3.0.2: PC KEYING (0 OFF 1 DAKY 2 RTS 3 DTR) – CW przez DTR
	"030301": {"030302"},                                             // AMC RELEASE TIME
	"030302": {"030303"}, "030303": {"030304"}, "030304": {"030305"}, // PRMTRC EQ1 FREQ/LEVEL/BWTH
	"030305": {"030306"}, "030306": {"030307"}, "030307": {"030308"}, // EQ2
	"030308": {"030309"}, "030309": {"030310"}, "030310": {"030311"}, // EQ3
	"030311": {"030312"}, "030312": {"030313"}, "030313": {"030314"}, // P PRMTRC EQ1
	"030314": {"030315"}, "030315": {"030316"}, "030316": {"030317"}, // P EQ2
	"030317": {"030318"}, "030318": {"030319"}, "030319": {"030320"}, // P EQ3
}

// exMapFTDX10: 2.2.2 – kanoniczny numer EX (FT-710) → numer FTDX10 (FTDX10 CAT Operation Reference Manual 2308-F,
// Table 2 MENU Chart, s. 10–12). Układ jak FTDX101 (MOD SOURCE + REAR SELECT), inne numery pozycji.
var exMapFTDX10 = map[string][]string{
	"010111": {"010111"},                                             // SSB OUT LEVEL
	"010113": {"010112"},                                             // SSB TX BPF SEL
	"010114": {"010113", "010114"},                                   // SSB MOD SOURCE (0 MIC 1 REAR) + REAR SELECT (0 DATA 1 USB)
	"010115": {"010115"},                                             // SSB RPORT GAIN
	"010411": {"010413"},                                             // DATA OUT LEVEL
	"010413": {"010414"},                                             // DATA TX BPF SEL
	"010414": {"010415", "010416"},                                   // DATA MOD SOURCE + REAR SELECT
	"010415": {"010417"},                                             // DATA RPORT GAIN
	"010420": {"010408"},                                             // DATA SHIFT (SSB) 0000–3000 Hz
	"010318": {"010317"},                                             // RPT SHIFT(28MHz)
	"020111": {"020111"},                                             // CW OUT LEVEL
	"020116": {"020113"},                                             // CW BK-IN TYPE
	"020201": {"020201"},                                             // KEYER TYPE
	"020203": {"020203"},                                             // CW WEIGHT
	"020210": {"020210"},                                             // CW MEMORY 5
	"020115": {"020116"},                                             // 3.0.2: PC KEYING FTDX10 = EX020116 (0 OFF 1 DAKY 2 RTS 3 DTR) – CW przez DTR
	"030301": {"030301"},                                             // AMC RELEASE TIME
	"030302": {"030302"}, "030303": {"030303"}, "030304": {"030304"}, // PRMTRC EQ1 (numery jak FT-710)
	"030305": {"030305"}, "030306": {"030306"}, "030307": {"030307"},
	"030308": {"030308"}, "030309": {"030309"}, "030310": {"030310"},
	"030311": {"030311"}, "030312": {"030312"}, "030313": {"030313"},
	"030314": {"030314"}, "030315": {"030315"}, "030316": {"030316"},
	"030317": {"030317"}, "030318": {"030318"}, "030319": {"030319"},
}

// yaesuProf: 2.2.2 – radia Yaesu tłumaczone tym samym sterownikiem co FTDX101D (FT2/FT3, AC P3=2, KY P1, RI P1 P2).
type yaesuProf struct {
	id    string
	exMap map[string][]string // nil = brak EX
	shMax int                 // najwyższy indeks SH00xx (-1 = bez SH)
	sub   bool                // FTDX101D: odbiornik SUB (rxSub) i VC TUNE (VT)
	ss    bool                // SS05/SS06 (SPAN i tryb ekranu dla belki SPAN / szerokości SDR)
	cf    bool                // radio ma CF jak FT-710 (FTDX10) – bez tłumaczenia na RT/XT/RC/RU/RD
	fa8   bool                // FTDX3000: FA/FB/IF z 8 cyframi częstotliwości
	allow map[string]bool     // nil = wszystkie; inaczej tylko te komendy (2 litery)
	deny  map[string]bool     // FT-891: całe komendy (np. MD0A, RM8) niedostępne w radiu
	rgMax int                 // 3.2.0: górna wartość RG w radiu (0 = 255 jak FT-710; FT-891: 30)
	sqMax int                 // 3.2.0: górna wartość SQ w radiu (0 = 100 jak FT-710; FTDX3000: 255)
}

// lvlScale: 3.2.0 – RG/SQ: wartość kanoniczna FT-710 (RG 0–255, SQ 0–100) ↔ zakres radia z instrukcji CAT.
// out = true: do radia; false: odpowiedź radia → kanoniczna. Inne komendy bez zmian.
func (p *yaesuProf) lvlScale(s string, out bool) string {
	if len(s) != 6 || s[2] != '0' || !isDigits(s[3:]) {
		return s
	}
	canon, radio := 0, 0
	switch s[:2] {
	case "RG":
		canon, radio = 255, p.rgMax
	case "SQ":
		canon, radio = 100, p.sqMax
	}
	if radio == 0 || radio == canon {
		return s
	}
	from, to := canon, radio
	if !out {
		from, to = radio, canon
	}
	v := atoiDef(s[3:], 0)
	if v > from {
		v = from
	}
	return fmt.Sprintf("%s0%03d", s[:2], (v*to+from/2)/from)
}

var (
	prof101 = &yaesuProf{id: "ftdx101d", exMap: exMapFTDX, shMax: 23, sub: true, ss: true}
	// FTDX10: CAT 2308-F – ID 0761, FA 9 cyfr, SH SSB 00–23 (Table 3 jak FT-710), CF jak FT-710, SS jak FTDX101 (tylko ekran radia,
	// radio nie wysyła danych widma przez USB), brak VT i SUB.
	prof10 = &yaesuProf{id: "ftdx10", exMap: exMapFTDX10, shMax: 23, ss: true, cf: true}
	// FTDX3000: CAT Operation Reference Book 2006-D – ID 0462, FA/FB 8 cyfr (0030000–60000000 Hz), IF z 8-cyfrową częstotliwością,
	// MD 1–D, SH zależne od NAR/WIDE (Table 5) – nieużywane, numery EX 3-cyfrowe – nieużywane, brak SS i widma.
	prof3000 = &yaesuProf{id: "ftdx3000", shMax: -1, fa8: true, allow: map[string]bool{"FA": true, "FB": true, "MD": true, "TX": true,
		"SM": true, "RM": true, "PC": true, "PL": true, "PR": true, "MG": true, "AG": true, "RG": true, "SQ": true, "ID": true, "IF": true,
		"RI": true, "AC": true, "FT": true, "VS": true, "AB": true, "BA": true, "SV": true, "BU": true, "BD": true, "BS": true, "NB": true,
		"NR": true, "RL": true, "BC": true, "GT": true, "RA": true, "PA": true, "BI": true, "KS": true, "KR": true, "KP": true, "CF": true,
		"AI": true, "LK": true, "VX": true}, sqMax: 255} // SQ 000–255 (s. 16)
)

type ftdx101Drv struct {
	mu      sync.Mutex
	p       *yaesuProf
	acc     []byte
	rev     map[string]string // numer FTDX → kanoniczny
	modSrc  map[string]string // kanoniczny 010114/010414 → [mod, rear]
	rear    map[string]string
	tx      byte // ostatnia odpowiedź TX (0/1/2)
	xt      byte
	tuning  bool
	pending map[string]bool // EX złożone: czekamy na drugą część
}

func newFTDX101() *ftdx101Drv { return newYaesu(prof101) }

func newYaesu(p *yaesuProf) *ftdx101Drv {
	d := &ftdx101Drv{p: p}
	d.Reset()
	return d
}

func (d *ftdx101Drv) prof() *yaesuProf {
	if d.p == nil {
		return prof101
	}
	return d.p
}

func (d *ftdx101Drv) ID() string { return d.prof().id }

// subOn: tryb SUB tylko w radiu z odbiornikiem SUB (FTDX101D).
func (d *ftdx101Drv) subOn() bool { return d.prof().sub && rxSub.Load() }

func (d *ftdx101Drv) Reset() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.acc = nil
	d.rev = map[string]string{}
	for k, v := range d.prof().exMap {
		for _, id := range v {
			if _, ok := d.rev[id]; !ok {
				d.rev[id] = k
			}
		}
	}
	d.modSrc, d.rear = map[string]string{}, map[string]string{}
	d.tx, d.xt, d.tuning = '0', '0', false
}

func (d *ftdx101Drv) Init() []byte {
	c := getConfig()
	if d.prof().sub && c.Radio.VCTuneSet {
		return []byte(vctCmd(0, c.Radio.VCTuneMain) + vctCmd(1, c.Radio.VCTuneSub))
	}
	return nil
}

// vctCmd: VT P1 P2 P3 P4 (s.24). P3/P4 (+, 0) – znaczenie P3/P4 przy samym włączaniu niejednoznaczne: DO SPRAWDZENIA NA RADIU.
func vctCmd(band int, on bool) string {
	p := "0"
	if on {
		p = "1"
	}
	return fmt.Sprintf("VT%d%s+0;", band, p)
}

// szerokości SH: do 3200/3000 Hz tabela CAT 2308-L; 3500 i 4000 Hz z nowszej instrukcji obsługi 2406-R (numery jak FTDX10, Hamlib);
// na radiu niesprawdzone, zwłaszcza ze starszym oprogramowaniem (tabela CAT kończy się na 21 / 18)
var ftdx101SSBW = []int{0, 300, 400, 600, 850, 1100, 1200, 1500, 1650, 1800, 1950, 2100, 2200, 2300, 2400, 2500, 2600, 2700, 2800, 2900, 3000, 3200, 3500, 4000}
var ftdx101CWW = []int{0, 50, 100, 150, 200, 250, 300, 350, 400, 450, 500, 600, 800, 1200, 1400, 1700, 2000, 2400, 3000, 3200, 3500, 4000}

func (d *ftdx101Drv) Caps() Caps {
	switch d.prof().id {
	case "ftdx10":
		return ftdx10Caps()
	case "ftdx3000":
		return ftdx3000Caps()
	case "ft891":
		return ft891Caps()
	}
	return Caps{ID: "ftdx101d", Model: "Yaesu FTDX101D", Proto: "yaesu", MaxW: 100, MinW: 5, Baud: 38400, StopBits: 1, DefaultRTS: true, IDs: []string{"0681", "0682"},
		Bauds: []int{4800, 9600, 19200, 38400}, SSBW: ftdx101SSBW, CWW: ftdx101CWW,
		Att: []string{"OFF", "6 dB", "12 dB", "18 dB"}, Pre: []string{"IPO", "AMP1", "AMP2"}, AGC: []int{0, 1, 2, 3, 4},
		Modes: "123456789ABCDEF", Scope: "", CWMax: 50, USBVID: "10C4", USBPIDs: []string{"EA70"},
		Has: map[string]bool{"shift": true, "contour": true, "apf": true, "nar": true, "dnf": true, "nb": true, "nbLevel": true,
			"dnr": true, "dnrLevel": true, "agcOff": true, "agcAuto": true, "fine": true, "fast": false, "proc": true, "amc": true,
			"att": true, "pre": true, "split": true, "ftx": true, "atu": true, "cwText": true, "cwStop": false, "fm": true, "clar": true,
			"bandUpDown": true, "eq": true, "keyerType": true, "bkDelay": true, "meterVdd": true, "meterIdd": true, "spanCtl": true,
			"width": true, "memCh": true, "fmShiftMenu": true, "cwWeight": true, "meterDet": false, "dataNar": false, "txBpf": true,
			"subRx": true, "vcTune": true},
		IFHz:  9005000,
		IFOut: "IF OUT (MAIN) 9,005 MHz i IF OUT (SUB) 8,900 MHz – gniazda RCA z tyłu radia, sygnał przed filtrem roofing (Operation Manual s. 13)",
		RFOut: "RX OUT (MAIN) i RX OUT (SUB) – gniazda RCA, sygnał w.cz. z anteny dla zewnętrznego odbiornika (Operation Manual s. 13)",
		Notes: []string{"FTDX101D nie wysyła danych widma przez USB/CAT (dane widma ma tylko magistrala SPI w gnieździe ACC dla SCU-LAN10). Widmo: płytka na gnieździe ACC (instrukcja, rozdział 12.8), zewnętrzny SDR (IF OUT/RX OUT) albo sweep S-metrem.",
			"Brak komendy STOP dla odtwarzania pamięci CW (KY) – przerwanie przez BI0 (break-in OFF), do sprawdzenia na radiu."},
	}
}

func (d *ftdx101Drv) Supports(cmd string) bool {
	b := cmdBody(cmd)
	p := d.prof()
	if p.allow != nil && (len(b) < 2 || !p.allow[b[:2]]) {
		return false
	}
	if p.deny[b] {
		return false
	}
	if !p.sub && (b == "SM1" || b == "RM2" || strings.HasPrefix(b, "AG1")) {
		return false // FTDX10/FTDX3000/FT-891: SM i AG P1 = 0 (Fixed) – brak S-metra i głośności SUB
	}
	if p.fa8 {
		switch {
		case (strings.HasPrefix(b, "FA") || strings.HasPrefix(b, "FB")) && len(b) == 11:
			return b[2] == '0' // 8 cyfr: do 99 999 999 Hz (radio: 30 kHz – 60 MHz)
		case b == "BS02":
			return false // FTDX3000: brak pasma 5 MHz w BS (s. 4)
		case strings.HasPrefix(b, "MD") && len(b) == 4:
			return strings.Contains("123456789ABCD", b[3:])
		}
	}
	switch {
	case strings.HasPrefix(b, "SS"):
		if !p.ss {
			return false
		}
		// 2.0.0 (t517–t523): radio nie oddaje widma, ale SPAN i tryb ekranu MAIN (P1=0) są potrzebne do belki SPAN
		// i szerokości widma SDR – SS05/SS06 odczyt, SS05 P3 0–9 (1 kHz…1 MHz), SS06 P3 4 = W/F CENTER (N), A = W/F FIX (N)
		// (instrukcja CAT FTDX101 s. 23, docs/cmd/ftdx101/SS.txt). Inne SS (SPEED, COLOR, LEVEL…) – nie.
		return b == "SS05" || b == "SS06" || ssSet101.MatchString(b)
	case b == "FN2":
		return false // brak FAST w FN (s.14); FAST = osobna komenda FS
	case b == "KY00":
		return false // brak STOP (s.16)
	case strings.HasPrefix(b, "KY1"):
		return len(b) == 4 && b[3] >= '1' && b[3] <= '5'
	case strings.HasPrefix(b, "EX"):
		if len(b) < 8 {
			return p.exMap != nil
		}
		_, ok := p.exMap[b[2:8]]
		return ok
	case strings.HasPrefix(b, "SH"):
		if p.shMax < 0 {
			return false
		}
		if strings.HasPrefix(b, "SH00") && len(b) == 6 {
			return atoiDef(b[4:], 99) <= p.shMax
		}
	case strings.HasPrefix(b, "VT"):
		return p.sub
	case strings.HasPrefix(b, "PC") && len(b) == 5:
		return atoiDef(b[2:], 999) <= 100
	}
	return true
}

func (d *ftdx101Drv) Encode(cmd string) ([]byte, error) {
	out, err := d.encode0(cmd)
	if err != nil || !d.subOn() {
		return out, err
	}
	return []byte(subMapOut(string(out))), nil
}

// rxSub: 2.0.0 (PLAN-V2 krok 7) – FTDX101D: program steruje odbiornikiem SUB (przyciski MAIN/SUB).
// Zmienia tylko to, czym steruje program: P1 0→1 w komendach, które instrukcja CAT FTDX101 opisuje z P1 MAIN/SUB,
// i FA↔FB. Bez VS i bez FT (VFO nadawania bez zmian). Widmo SDR (IF OUT MAIN) i SS zawsze MAIN; widmo z płytki ACC
// pokazuje wybrany odbiornik, więc wtedy SPAN i tryb widma (SS05/SS06 ↔ SS15/SS16, CAT 2308-L s. 23) też idą do SUB.
var rxSub atomic.Bool

// subP1: komendy z P1 „0: MAIN Band / 1: SUB Band” (docs/cmd/ftdx101/*.txt), bez VS/FT/FR/FS, SS, EX, BY, ED/EU, LK, VT, ZI, RM.
// 3.2.0: bez AG – głośność MAIN (AG0) i SUB (AG1) ma osobne suwaki, niezależnie od przycisku MAIN/SUB.
var subP1 = map[string]bool{"AN": true, "BC": true, "BD": true, "BP": true, "BU": true, "CN": true, "CO": true, "CT": true,
	"GT": true, "IS": true, "MD": true, "NA": true, "NB": true, "NR": true, "OS": true, "PA": true, "RA": true, "RF": true,
	"RG": true, "RL": true, "SH": true, "SM": true, "SQ": true}

// subCmd: komenda z P1 zamienianym w trybie SUB.
func subCmd(c string) bool {
	return subP1[c[:2]] || len(c) > 3 && c[:2] == "SS" && (c[3] == '5' || c[3] == '6') && getConfig().Radio.Scope == "acc"
}

func subSwap(c string, from, to byte) string {
	if len(c) >= 2 && c[:2] == "FA" {
		return "FB" + c[2:]
	}
	if len(c) >= 2 && c[:2] == "FB" {
		return "FA" + c[2:]
	}
	if len(c) >= 3 && subCmd(c) && c[2] == from {
		return c[:2] + string(to) + c[3:]
	}
	return c
}

// subMapOut: komendy do radia w trybie SUB.
func subMapOut(s string) string {
	parts := strings.Split(s, ";")
	for i, p := range parts {
		parts[i] = subSwap(p, '0', '1')
	}
	return strings.Join(parts, ";")
}

// subMapIn: odpowiedź radia w trybie SUB → kanoniczna (jak MAIN); odpowiedzi MAIN tych komend i IF (MAIN) pomijamy.
func subMapIn(s string) (string, bool) {
	if strings.HasPrefix(s, "IF") {
		return "", false
	}
	if len(s) >= 3 && subCmd(s) && s[2] == '0' {
		return "", false
	}
	return subSwap(s, '1', '0'), true
}

func (d *ftdx101Drv) encode0(cmd string) ([]byte, error) {
	if !d.Supports(cmd) {
		return nil, errUnsupported
	}
	b := cmdBody(cmd)
	p := d.prof()
	if c := p.lvlScale(b, true); c != b {
		return []byte(c + ";"), nil
	}
	if p.fa8 && (strings.HasPrefix(b, "FA") || strings.HasPrefix(b, "FB")) && len(b) == 11 {
		return []byte(b[:2] + b[3:] + ";"), nil // FTDX3000: FA P1 8 cyfr (s. 9)
	}
	if p.cf && strings.HasPrefix(b, "CF") {
		return []byte(cmd), nil // FTDX10: CF jak FT-710 (s. 5)
	}
	switch {
	case b == "FT0":
		return []byte("FT2;"), nil
	case b == "FT1":
		return []byte("FT3;"), nil
	case b == "AC003":
		d.mu.Lock()
		d.tuning = true
		d.mu.Unlock()
		return []byte("AC002;"), nil
	case strings.HasPrefix(b, "KY0") && len(b) == 4: // KY0n → KYn (pamięć keyera n)
		return []byte("KY" + b[3:] + ";"), nil
	case strings.HasPrefix(b, "KY1") && len(b) == 4: // KY1n → KY(5+n) pamięć wiadomości (6–A)
		n := int(b[3] - '0')
		return []byte(fmt.Sprintf("KY%X;", 5+n)), nil
	case b == "CF000":
		return []byte("RT;XT;"), nil
	case b == "CF001":
		return []byte("IF;"), nil
	case strings.HasPrefix(b, "CF000") && len(b) == 10: // CF000 P4 P5 000
		return []byte("RT" + b[5:6] + ";XT" + b[6:7] + ";"), nil
	case strings.HasPrefix(b, "CF001") && len(b) == 10: // CF001 ±nnnn
		v := atoiDef(b[6:], 0)
		if v > 9990 {
			v = 9990
		}
		if b[5] == '-' {
			return []byte(fmt.Sprintf("RC;RD%04d;", v)), nil
		}
		return []byte(fmt.Sprintf("RC;RU%04d;", v)), nil
	case strings.HasPrefix(b, "EX") && len(b) >= 8:
		id, val := b[2:8], b[8:]
		ids := p.exMap[id]
		if val == "" { // odczyt
			var s strings.Builder
			for _, x := range ids {
				s.WriteString("EX" + x + ";")
			}
			return []byte(s.String()), nil
		}
		if id == "010114" || id == "010414" { // MOD SOURCE FT-710: 0 MIC 1 USB 2 REAR 3 AUTO
			mod, rear := "0", ""
			switch val {
			case "1":
				mod, rear = "1", "1"
			case "2":
				mod, rear = "1", "0"
			case "3":
				return nil, errUnsupported // AUTO nie istnieje w FTDX101D
			}
			out := "EX" + ids[0] + mod + ";"
			if rear != "" {
				out += "EX" + ids[1] + rear + ";"
			}
			return []byte(out), nil
		}
		var s strings.Builder
		for _, x := range ids {
			s.WriteString("EX" + x + val + ";")
		}
		return []byte(s.String()), nil
	}
	return []byte(cmd), nil
}

func (d *ftdx101Drv) Decode(in []byte, emit func(string)) {
	yaesuSplit(&d.acc, in, func(s string) {
		if d.subOn() {
			var ok bool
			if s, ok = subMapIn(s); !ok {
				return
			}
		}
		for _, o := range d.translate(s) {
			emit(o)
		}
	})
}

func (d *ftdx101Drv) translate(s string) []string {
	d.mu.Lock()
	defer d.mu.Unlock()
	if c := d.prof().lvlScale(s, false); c != s {
		return []string{c}
	}
	if d.prof().fa8 { // FTDX3000: 8 cyfr częstotliwości → kanoniczne 9 (FA/FB s. 9, IF s. 10)
		switch {
		case (strings.HasPrefix(s, "FA") || strings.HasPrefix(s, "FB")) && len(s) == 10:
			return []string{s[:2] + "0" + s[2:]}
		case strings.HasPrefix(s, "IF") && len(s) == 26:
			return []string{s[:5] + "0" + s[5:]}
		}
	}
	switch {
	case strings.HasPrefix(s, "TX") && len(s) == 3:
		d.tx = s[2]
		return []string{s}
	case strings.HasPrefix(s, "RI0") && len(s) == 4: // RI P1=0 (Hi-SWR) P2
		tx := byte('0')
		if d.tx == '1' || d.tx == '2' {
			tx = '1'
		}
		tu := byte('0')
		if d.tuning {
			tu = '1'
		}
		return []string{"RI0" + s[3:4] + "0" + string(tx) + "0" + string(tu) + "00"}
	case strings.HasPrefix(s, "RI"):
		return nil // REC/PLAY – nieużywane
	case strings.HasPrefix(s, "XT") && len(s) == 3:
		d.xt = s[2]
		return nil
	case strings.HasPrefix(s, "RT") && len(s) == 3:
		return []string{"CF000" + s[2:3] + string(d.xt) + "000"}
	case strings.HasPrefix(s, "AC") && len(s) == 5:
		p3 := s[4]
		d.tuning = p3 == '2'
		if p3 == '2' {
			p3 = '3'
		}
		return []string{s[:4] + string(p3)}
	case strings.HasPrefix(s, "EX") && len(s) > 8:
		id, val := s[2:8], s[8:]
		canon, ok := d.rev[id]
		if !ok {
			return nil
		}
		ids := d.prof().exMap[canon]
		if canon == "010114" || canon == "010414" {
			if id == ids[0] {
				d.modSrc[canon] = val
			} else {
				d.rear[canon] = val
			}
			mod, rear := d.modSrc[canon], d.rear[canon]
			if mod == "" || (mod == "1" && rear == "") {
				return nil
			}
			v := "0"
			if mod == "1" {
				v = "1"
				if rear == "0" {
					v = "2"
				}
			}
			return []string{"EX" + canon + v}
		}
		if len(ids) > 1 && id != ids[0] {
			return nil // druga kopia (R KEYER TYPE) – odczyt z pierwszej
		}
		return []string{"EX" + canon + val}
	}
	return []string{s}
}

// ssSet101: dozwolone ustawienia SS dla FTDX101D (P1=0 MAIN): SPAN i MODE CENTER/FIX (s. 23).
var ssSet101 = regexp.MustCompile(`^SS0(5[0-9]|6[4A])0000$`)

// ftdx10Caps: 2.2.2 – FTDX10 (CAT 2308-F). Brak danych widma przez USB/CAT (SS = tylko ekran radia).
func ftdx10Caps() Caps {
	c := (&ftdx101Drv{p: prof101}).Caps()
	c.ID, c.Model, c.IDs, c.SSBW = "ftdx10", "Yaesu FTDX10", []string{"0761"}, ft710SSBW
	c.Has = cloneHas(c.Has, map[string]bool{"subRx": false, "vcTune": false})
	c.IFOut, c.RFOut, c.IFHz = "", "", 0
	c.Notes = []string{"FTDX10: radio nie wysyła danych widma przez USB/CAT. Widmo: płytka na gnieździe ACC (instrukcja, rozdział 12.8), zewnętrzny SDR albo sweep S-metrem.",
		"W radiu CAT RATE taki jak w programie (38400), port „Enhanced COM Port” z pary CP210x.",
		"Brak komendy STOP dla odtwarzania pamięci CW (KY) – przerwanie przez BI0 (break-in OFF)."}
	return c
}

// ftdx3000Caps: 2.2.2 – FTDX3000 (CAT 2006-D). Tylko podstawowe sterowanie (lista prof3000.allow), bez widma.
func ftdx3000Caps() Caps {
	c := (&ftdx101Drv{p: prof101}).Caps()
	c.ID, c.Model, c.IDs, c.Modes, c.SSBW, c.CWW = "ftdx3000", "Yaesu FTDX3000", []string{"0462"}, "123456789ABCD", nil, nil
	c.CWMax = 0
	c.Has = cloneHas(c.Has, map[string]bool{"subRx": false, "vcTune": false, "width": false, "eq": false, "cwText": false,
		"keyerType": false, "bkDelay": false, "fmShiftMenu": false, "cwWeight": false, "txBpf": false, "spanCtl": false, "memCh": false,
		"shift": false, "contour": false, "apf": false, "nar": false, "dnf": false, "nbLevel": false, "fine": false, "amc": false,
		"split": false, "ftx": true, "clar": true, "meterVdd": true, "meterIdd": true, "fm": true, "psk": false})
	c.IFOut, c.RFOut, c.IFHz = "", "", 0
	c.Notes = []string{"FTDX3000: CAT z 8-cyfrową częstotliwością; podstawowe sterowanie (QRG, emisja, moc, PTT, mierniki). Brak widma przez USB/CAT – zewnętrzny SDR albo sweep S-metrem.",
		"W radiu menu 038 CAT RATE = 38400 bps (fabrycznie 4800), port „Enhanced COM Port”."}
	return c
}

func cloneHas(base, over map[string]bool) map[string]bool {
	m := make(map[string]bool, len(base)+len(over))
	for k, v := range base {
		m[k] = v
	}
	for k, v := range over {
		m[k] = v
	}
	return m
}
