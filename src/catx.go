// SPDX-License-Identifier: GPL-3.0-only
//
// Rozszerzenia CAT v1.0 – wyłącznie polecenia z FT-710 CAT Operation Reference Manual 2306-C
// (nazwy sekcji podręcznika w opisach reguł). Ogólny mechanizm:
//   - Set(cmd): ustawienie z białej listy (regex dokładnie wg formatu z podręcznika),
//   - odpowiedzi radia na odczyty trafiają do pamięci „ans” (klucz = polecenie + stałe parametry),
//     skąd okno czyta stan przełączników (IPO/AMP, ATT, NB, DNR, DNF, NAR, AGC, SPLIT, FINE/FAST, ATU…),
//   - kopia/odtworzenie ustawień: odpowiedź radia na odczyt ma ten sam format co ustawienie, więc
//     przywrócenie = wysłanie zapamiętanych odpowiedzi (każda ramka i tak przechodzi przez białą listę).
package main

import (
	"errors"
	"fmt"
	"log"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
)

var catRulesX = []catRule{
	{regexp.MustCompile(`^AC00[01];$`), "AC ANTENNA TUNER CONTROL: P3 0 OFF / 1 ON"},
	{regexp.MustCompile(`^CO0[01];$`), "CO CONTOUR read (P2 0 ON/OFF, 1 FREQ)"},
	{regexp.MustCompile(`^CO0000(00|01);$`), "CO CONTOUR P2=0: 0000 OFF / 0001 ON"},
	{regexp.MustCompile(`^CO01(00[1-9]\d|0[1-9]\d\d|[12]\d{3}|3[01]\d\d|3200);$`), "CO CONTOUR FREQ P2=1: 0010–3200 Hz"},
	{regexp.MustCompile(`^AC;$`), "AC read"},
	// 2.0.0 panel FM 10 m (instrukcja CAT FT-710: OS, CT, CN + Table 1; tylko MAIN)
	{regexp.MustCompile(`^OS0[012]?;$`), "OS OFFSET (REPEATER SHIFT): 0 simplex, 1 +, 2 − (tylko FM)"},
	{regexp.MustCompile(`^CT0[012]?;$`), "CT CTCSS: 0 OFF, 1 ENC/DEC, 2 ENC"},
	{regexp.MustCompile(`^CN00(0[0-4]\d)?;$`), "CN CTCSS TONE FREQUENCY 000–049 (Table 1)"},
	{regexp.MustCompile(`^PA0[012];$`), "PA PRE-AMP: 0 IPO, 1 AMP1, 2 AMP2"},
	{regexp.MustCompile(`^PA0;$`), "PA read"},
	{regexp.MustCompile(`^RA0[0-3];$`), "RA RF ATTENUATOR: 0 OFF, 1 6 dB, 2 12 dB, 3 18 dB"},
	{regexp.MustCompile(`^RA0;$`), "RA read"},
	{regexp.MustCompile(`^NB0[01];$`), "NB NOISE BLANKER STATUS"},
	{regexp.MustCompile(`^NB0;$`), "NB read"},
	{regexp.MustCompile(`^NL0(00\d|010);$`), "NL NOISE BLANKER LEVEL 000–010"},
	{regexp.MustCompile(`^NL0;$`), "NL read"},
	{regexp.MustCompile(`^NR0[01];$`), "NR NOISE REDUCTION (DNR) on/off"},
	{regexp.MustCompile(`^NR0;$`), "NR read"},
	{regexp.MustCompile(`^RL0(0[1-9]|1[0-5]);$`), "RL NOISE REDUCTION LEVEL (DNR) 01–15"},
	{regexp.MustCompile(`^RL0;$`), "RL read"},
	{regexp.MustCompile(`^BC0[01];$`), "BC AUTO NOTCH (DNF)"},
	{regexp.MustCompile(`^BC0;$`), "BC read"},
	{regexp.MustCompile(`^NA0[01];$`), "NA NARROW"},
	{regexp.MustCompile(`^NA0;$`), "NA read"},
	{regexp.MustCompile(`^GT0[0-4];$`), "GT AGC FUNCTION set: 0 OFF 1 FAST 2 MID 3 SLOW 4 AUTO"},
	{regexp.MustCompile(`^GT0;$`), "GT read"},
	{regexp.MustCompile(`^ST[01];$`), "ST SPLIT"},
	{regexp.MustCompile(`^ST;$`), "ST read"},
	{regexp.MustCompile(`^FT[01];$`), "FT FUNCTION TX: 0 MAIN, 1 SUB"},
	{regexp.MustCompile(`^FT;$`), "FT read"},
	{regexp.MustCompile(`^SV;$`), "SV SWAP VFO"},
	{regexp.MustCompile(`^AB;$`), "AB VFO-A TO VFO-B"},
	{regexp.MustCompile(`^BA;$`), "BA VFO-B TO VFO-A"},
	{regexp.MustCompile(`^FB\d{9};$`), "FB FREQUENCY VFO-B set"},
	{regexp.MustCompile(`^FN[012];$`), "FN FINE TUNING: 0 OFF, 1 FINE, 2 FAST"},
	{regexp.MustCompile(`^FN;$`), "FN read"},
	{regexp.MustCompile(`^KS0(0[4-9]|[1-5]\d|60);$`), "KS KEY SPEED 004–060 WPM"},
	{regexp.MustCompile(`^KS;$`), "KS read"},
	{regexp.MustCompile(`^KR[01];$`), "KR KEYER"},
	{regexp.MustCompile(`^KR;$`), "KR read"},
	{regexp.MustCompile(`^BI[01];$`), "BI BREAK-IN"},
	{regexp.MustCompile(`^BI;$`), "BI read"},
	{regexp.MustCompile(`^SD([0-2]\d|3[0-3]);$`), "SD CW BREAK-IN DELAY 00–33"},
	{regexp.MustCompile(`^SD;$`), "SD read"},
	{regexp.MustCompile(`^KP([0-6]\d|7[0-5]);$`), "KP KEY PITCH 00–75"},
	{regexp.MustCompile(`^KP;$`), "KP read"},
	{regexp.MustCompile(`^KM5[A-Z0-9 /?.,=+\-}]{1,50};$`), "KM KEYER MEMORY 5 (tekst do 50 znaków; „}” kończy tekst – instrukcja CAT FTDX101 JPN 2308-J, komenda KM; instrukcja obsługi FTDX101D s. 59)"},
	{regexp.MustCompile(`^KM5;$`), "KM read"},
	{regexp.MustCompile(`^KY0[0-5];$`), "KY CW KEYING: P1 0 TEXT memory, P2 0 STOP / 1–5 playback"},
	{regexp.MustCompile(`^PR[01][12];$`), "PR SPEECH PROCESSOR / PARAMETRIC EQ: 1 OFF 2 ON"},
	{regexp.MustCompile(`^PR[01];$`), "PR read"},
	{regexp.MustCompile(`^PL(00[1-9]|0[1-9]\d|100);$`), "PL SPEECH PROCESSOR LEVEL (001–100, instrukcja CAT s. 19)"},
	{regexp.MustCompile(`^PL;$`), "PL read"},
	{regexp.MustCompile(`^MG(0\d\d|100);$`), "MG MIC GAIN 000–100"},
	{regexp.MustCompile(`^MG;$`), "MG read"},
	{regexp.MustCompile(`^AO(0\d\d|100);$`), "AO AMC OUTPUT LEVEL 000–100"},
	{regexp.MustCompile(`^AO;$`), "AO read"},
	// 3.2.0: suwaki radia w zakładce AUDIO – instrukcja CAT FT-710 2306-C: RG P2 000–255, SQ P2 000–100 (P1 0 Fixed)
	{regexp.MustCompile(`^RG0([01]\d\d|2[0-4]\d|25[0-5]);$`), "RG RF GAIN 000–255"},
	{regexp.MustCompile(`^RG0;$`), "RG read"},
	// 3.2.0: głośność radia – AG P1 0 MAIN / 1 SUB (FTDX101D), P2 000–255 (FT-710 s. 7, FTDX101 s. 7, FT-891 s. 3)
	{regexp.MustCompile(`^AG[01]([01]\d\d|2[0-4]\d|25[0-5]);$`), "AG AF GAIN 000–255"},
	{regexp.MustCompile(`^AG[01];$`), "AG read"},
	{regexp.MustCompile(`^SQ0(0\d\d|100);$`), "SQ SQUELCH LEVEL 000–100"},
	{regexp.MustCompile(`^SQ0;$`), "SQ read"},
	{regexp.MustCompile(`^SS05[0-9]0000;$`), "SS SPECTRUM SCOPE P2=5 SPAN"},
	{regexp.MustCompile(`^SS06[0-9A]0000;$`), "SS SPECTRUM SCOPE P2=6 MODE (CENTER/CURSOR/FIX)"},
	{regexp.MustCompile(`^SS0[56];$`), "SS read"},
	{regexp.MustCompile(`^BU0;$`), "BU BAND UP (MAIN)"},
	{regexp.MustCompile(`^BD0;$`), "BD BAND DOWN (MAIN)"},
	{regexp.MustCompile(`^VT[01];$`), "VT VC TUNE read (FTDX101D, 2308-L s. 24)"},
	{regexp.MustCompile(`^VT[01][012][+-]\d;$`), "VT VC TUNE set P1 MAIN/SUB, P2 0 OFF 1 ON 2 Default (FTDX101D)"},
	{regexp.MustCompile(`^EX0[1-6]0[1-6][0-2]\d;$`), "EX MENU read"},
	// 3.0.3: DT DATE AND TIME - CAT FT-710 (ref ft710cat.txt), FTDX101 (docs/FTDX101_CAT.txt), FTDX10 (docs/FTDX10_CAT.txt)
	{regexp.MustCompile(`^DT0\d{8};$`), "DT P1=0 Date yyyymmdd"},
	{regexp.MustCompile(`^DT1([01]\d|2[0-3])[0-5]\d[0-5]\d;$`), "DT P1=1 Time UTC hhmmss (24 h)"},
}

var ssSetRe = regexp.MustCompile(`^SS0(5[0-9]|6[0-9A])0000;$`)

// exAllowed: menu EX, które program może ZMIENIAĆ (Table 2 MENU Chart) – id P1P2P3 -> format P4.
var exAllowed = map[string]*regexp.Regexp{
	"010318": regexp.MustCompile(`^(0\d\d0|1000)$`),       // FM RPT SHIFT(28MHz) 0–1000 kHz, 10 kHz/step
	"010111": regexp.MustCompile(`^(0\d\d|100)$`),         // SSB USB OUT LEVEL
	"010113": regexp.MustCompile(`^[0-4]$`),               // SSB TX BPF SEL
	"010114": regexp.MustCompile(`^[0-3]$`),               // SSB MOD SOURCE
	"010115": regexp.MustCompile(`^(0\d\d|100)$`),         // SSB USB MOD GAIN
	"010411": regexp.MustCompile(`^(0\d\d|100)$`),         // PSK/DATA USB OUT LEVEL
	"010413": regexp.MustCompile(`^[0-4]$`),               // PSK/DATA TX BPF SEL
	"010414": regexp.MustCompile(`^[0-3]$`),               // PSK/DATA MOD SOURCE (1 = USB)
	"010415": regexp.MustCompile(`^(0\d\d|100)$`),         // PSK/DATA USB MOD GAIN
	"010418": regexp.MustCompile(`^([01]\d|20)$`),         // PSK/DATA NAR WIDTH
	"010420": regexp.MustCompile(`^([0-2]\d\d0|3000)$`),   // PSK/DATA DATA SHIFT (SSB) 0000–3000 Hz, 10 Hz/step (2.0.4)
	"020111": regexp.MustCompile(`^(0\d\d|100)$`),         // CW USB OUT LEVEL
	"020201": regexp.MustCompile(`^[0-5]$`),               // KEYER TYPE
	"020203": regexp.MustCompile(`^(2[5-9]|3\d|4[0-5])$`), // CW WEIGHT
	"020210": regexp.MustCompile(`^[01]$`),                // CW MEMORY 5: 0 TEXT, 1 MESSAGE
	"020115": regexp.MustCompile(`^[0-3]$`),               // 3.0.2: PC KEYING (101D/FTDX10: 3 = DTR) – CW przez DTR
	"020116": regexp.MustCompile(`^[01]$`),                // CW BK-IN TYPE 0 SEMI 1 FULL
	"030301": regexp.MustCompile(`^[0-2]$`),               // AMC RELEASE TIME
	"030302": regexp.MustCompile(`^0[0-7]$`),              // PRMTRC EQ1 FREQ
	"030303": exLevel, "030304": exBW,
	"030305": regexp.MustCompile(`^0\d$`), // EQ2 FREQ 00–09
	"030306": exLevel, "030307": exBW,
	"030308": regexp.MustCompile(`^(0\d|1[0-8])$`), // EQ3 FREQ 00–18
	"030309": exLevel, "030310": exBW,
	"030311": regexp.MustCompile(`^0[0-7]$`), // P PRMTRC EQ1 FREQ (z procesorem)
	"030312": exLevel, "030313": exBW,
	"030314": regexp.MustCompile(`^0\d$`),
	"030315": exLevel, "030316": exBW,
	"030317": regexp.MustCompile(`^(0\d|1[0-8])$`),
	"030318": exLevel, "030319": exBW,
	"040108": regexp.MustCompile(`^[01]$`), // METER DETECTOR
}

var (
	exLevel = regexp.MustCompile(`^(-(0\d|1\d|20)|\+(0\d|10))$`) // -20 … +10
	exBW    = regexp.MustCompile(`^(0\d|10)$`)
	exSetRe = regexp.MustCompile(`^EX(\d{6})(.+);$`)
)

func init() {
	catRules = append(catRules, catRulesX...)
	// wpisz do opisu w kodzie: każde EX-ustawienie sprawdzane w catAllowedCmd przez exAllowed
}

// catCmdOKWhileKeyOn: po TX1; wolno tylko moc (PC) i keyer (KY00–KY05). KM zapisujemy przed TX1.
func catCmdOKWhileKeyOn(cmd string) bool {
	if strings.HasPrefix(cmd, "PC") || strings.HasPrefix(cmd, "KY0") {
		return true
	}
	// 2.2.0 (t637): SPAN / CENTER-FIX widma (SS05/SS06; IC-7300: 27 15 / 27 14) – tylko wyświetlanie, nie zmienia
	// częstotliwości ani emisji. Wcześniej klik w trakcie nadawania (np. FT8 Auto TX) był odrzucany (errTXBusy).
	if ssSetRe.MatchString(cmd) {
		return true
	}
	// 2.0.3: w module cyfrowym wolno utrzymać PROC LEVEL 1 także podczas TX
	return cmd == digitalPL+";" && holdDigitalPL0()
}

// catAllowedSet: ramka ustawienia/odczytu z białej listy (w tym EX z exAllowed).
func catAllowedSet(cmd string) bool {
	if cmd == "PL000;" && icKeepsLegacyProc() { // IC-7300: COMP LEVEL 0 (CI-V 14 0E, jak w 1.0.6-beta)
		return true
	}
	if icVFOBMode.MatchString(cmd) { // emisja drugiego VFO – tylko Icom (icomvfob.go)
		return isCIV(curDriver())
	}
	if m := exSetRe.FindStringSubmatch(cmd); m != nil {
		if re, ok := exAllowed[m[1]]; ok && re.MatchString(m[2]) {
			return true
		}
		return catAllowedCmd(cmd) // odczyt EXnnnnnn;
	}
	return catAllowedCmd(cmd)
}

// ansKey: klucz pamięci odpowiedzi (polecenie + parametry stałe).
func ansKey(s string) string {
	if len(s) < 2 {
		return ""
	}
	switch s[:2] {
	case "EX":
		if len(s) > 8 {
			return s[:8]
		}
	case "PA", "RA", "NB", "NL", "NR", "RL", "BC", "NA", "GT", "PR", "RG", "SQ", "AG":
		if len(s) > 3 {
			return s[:3]
		}
	case "OS", "CT":
		if len(s) > 3 {
			return s[:3]
		}
	case "MD": // MD0 jest w stanie radia; MD1 = drugi VFO w Icomie
		if strings.HasPrefix(s, "MD1") && len(s) > 3 {
			return "MD1"
		}
	case "SS", "CO", "CN":
		if len(s) > 4 {
			return s[:4]
		}
	case "KM": // odpowiedź na KM5; (tekst pamięci keyera) – tylko do weryfikacji zapisu w CW
		if len(s) > 3 {
			return s[:3]
		}
	case "ST", "FT", "FN", "AC", "KS", "KR", "BI", "SD", "KP", "PL", "MG", "AO":
		if len(s) > 2 {
			return s[:2]
		}
	}
	return ""
}

// answerToSet: odpowiedź radia -> ramka ustawienia (do przywracania), "" gdy nie da się/nie wolno.
func answerToSet(ans string) string {
	cmd := ans + ";"
	switch {
	case strings.HasPrefix(ans, "GT0") && len(ans) == 4: // odpowiedź GT0P3 (0–6), ustawienie GT0P2 (0–4)
		p := ans[3]
		if p > '4' {
			p = '4'
		}
		cmd = "GT0" + string(p) + ";"
	case strings.HasPrefix(ans, "AC") && len(ans) == 5:
		if ans[4] != '0' && ans[4] != '1' {
			return ""
		}
		cmd = "AC00" + ans[4:5] + ";"
	}
	if strings.HasSuffix(cmd, "?;") || !catAllowedSet(cmd) || strings.HasPrefix(cmd, "TX") {
		return ""
	}
	return cmd
}

// pollSlow: odczyty stanu przełączników (co ~6. cykl odpytywania RX).
var pollSlow = []string{"PA0;", "RA0;", "NB0;", "NR0;", "RL0;", "BC0;", "NA0;", "GT0;", "ST;", "FN;", "AC;", "KS;", "BI;", "KR;", "FT;", "SS06;", "SS05;", "PR0;", "PR1;", "PL;", "MG;", "AO;", "NL0;", "IS0;", "CO00;", "CO01;"}

// Set: ustawienie z białej listy (kolejka poza nadawaniem).
func (c *Cat) Set(cmd string) error {
	if !catAllowedSet(cmd) {
		log.Printf("CAT: ZABLOKOWANO niedozwoloną ramkę %q", cmd)
		return fmt.Errorf("niedozwolona komenda CAT %q", cmd)
	}
	// 2.0.3: w FT8/PSK31/SSTV trzymaj PL001 (PL000 radio odrzuca)
	if holdDigitalPL0() && strings.HasPrefix(cmd, "PL") && cmd != "PL;" && cmd != digitalPL+";" {
		log.Printf("CAT: moduł cyfrowy – PROC LEVEL zostaje 1 (zablokowano %q)", cmd)
		cmd = digitalPL + ";"
	}
	if !c.supports(cmd) {
		return errUnsupported // radio nie ma tej funkcji – nie wysyłamy
	}
	if hz, ok := setFAHz(cmd); ok { // ustawienie częstotliwości: ścieżka strojenia (pierwszeństwo przed kolejką, bez gubienia)
		return c.Tune(hz)
	}
	c.mu.Lock()
	if c.port == nil {
		c.mu.Unlock()
		return errNoRig
	}
	// podczas CAT TX (TX1) wolno: PC (moc) oraz KY0x (odtwarzanie/stop pamięci tekstu keyera)
	if c.keyOn && !catCmdOKWhileKeyOn(cmd) {
		c.mu.Unlock()
		return errTXBusy
	}
	if len(c.queue) < 64 {
		c.queue = append(c.queue, cmd)
		c.queueSrc = append(c.queueSrc, "Set←"+diagCaller())
	} else {
		diagf("KOLEJKA pełna (%d), pominięto %q (Set)", len(c.queue), cmd)
		c.mu.Unlock()
		return errQueueFull
	}
	// optymistycznie: pokaż nowy stan od razu (radio potwierdzi przy kolejnym odczycie)
	s := strings.TrimSuffix(cmd, ";")
	if k := ansKey(s); k != "" && c.ans != nil {
		c.ans[k] = s
		if c.setAt != nil {
			c.setAt[k] = time.Now()
		}
	}
	c.mu.Unlock()
	c.kick()
	return nil
}

var errQueueFull = errors.New("kolejka poleceń CAT pełna – spróbuj za chwilę")

// setFAHz: "FA014074000;" (ustawienie VFO A) → częstotliwość; odczyt "FA;" i inne ramki → false.
func setFAHz(cmd string) (uint32, bool) {
	if len(cmd) != 12 || !strings.HasPrefix(cmd, "FA") || cmd[11] != ';' {
		return 0, false
	}
	hz, err := strconv.ParseUint(cmd[2:11], 10, 32)
	return uint32(hz), err == nil && hz > 0
}

// Rejects: liczba odpowiedzi „?” od połączenia (cwRig).
func (c *Cat) Rejects() int64 { return c.rejects.Load() }

// ReadKM: odczyt pamięci keyera KM5; (tekst bez „KM5”); ok=false – radio nie odpowiedziało w czasie (cwRig).
func (c *Cat) ReadKM(timeout time.Duration) (string, bool) {
	v, ok := c.ReadNow([]string{"KM5;"}, timeout)["KM5"]
	return strings.TrimPrefix(v, "KM5"), ok
}

// ReadNow: wyślij odczyty i poczekaj na odpowiedzi (max timeout). Zwraca klucz->odpowiedź.
func (c *Cat) ReadNow(cmds []string, timeout time.Duration) map[string]string {
	start := time.Now()
	cmds = filterSupported(c.curDrv(), cmds)
	for _, q := range cmds {
		c.Set(q)
	}
	return c.waitAns(cmds, start, timeout)
}

// readBackground: jak ReadNow, ale odczyty czekają za poleceniami użytkownika i nie zajmują ich kolejki.
func (c *Cat) readBackground(cmds []string, timeout time.Duration) map[string]string {
	start := time.Now()
	cmds = filterSupported(c.curDrv(), cmds)
	c.mu.Lock()
	c.bg = slices.Clone(cmds)
	c.mu.Unlock()
	return c.waitAns(cmds, start, timeout)
}

// hlCache: rigctld przez 500 ms podaje częstotliwość z pamięci zamiast z radia, więc po ruchu gałką bierzemy dopiero późniejszą odpowiedź.
const hlCache = 600 * time.Millisecond

// hamlibFresh (pod c.mu): emisja, częstotliwość i moc odczytane po start. W Hamlib to prawie wszystko, co czytamy, więc bez tego
// ReadNow wracał od razu ze starym stanem; pozostałe radia mają w liście odczyty z ans, które czekają na swoją kolej.
func (c *Cat) hamlibFresh(cmds []string, start time.Time) bool {
	if c.drv == nil || c.drv.ID() != "hamlib" {
		return true
	}
	return !(slices.Contains(cmds, "MD0;") && c.mdAt.Before(start)) &&
		!(slices.Contains(cmds, "FA;") && c.faAt.Before(start.Add(hlCache))) &&
		!(slices.Contains(cmds, "PC;") && c.drv.Supports("PC;") && c.pcAt.Before(start))
}

// waitAns: czeka na odpowiedzi nowsze niż start.
func (c *Cat) waitAns(cmds []string, start time.Time, timeout time.Duration) map[string]string {
	want := map[string]bool{}
	for _, q := range cmds {
		if k := ansKey(strings.TrimSuffix(q, ";") + "0"); k != "" {
			want[k] = true
		}
	}
	for time.Since(start) < timeout {
		c.mu.Lock()
		done := true
		for k := range want {
			if t, ok := c.ansAt[k]; !ok || t.Before(start) {
				done = false
				break
			}
		}
		done = done && c.hamlibFresh(cmds, start)
		c.mu.Unlock()
		if done {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	out := map[string]string{}
	c.mu.Lock()
	for k := range want {
		if t, ok := c.ansAt[k]; ok && !t.Before(start) {
			out[k] = c.ans[k]
		}
	}
	// MD/SH/PC nie są w ans – dołącz z bieżącego stanu
	for _, q := range cmds {
		switch q {
		case "MD0;":
			if c.st.MD != "" {
				out["MD0"] = "MD0" + c.st.MD
			}
		case "SH0;":
			if c.st.Width >= 0 {
				out["SH0"] = fmt.Sprintf("SH00%02d", c.st.Width)
			}
		case "PC;":
			if c.st.Power > 0 {
				out["PC"] = fmt.Sprintf("PC%03d", c.st.Power)
			}
		case "FA;":
			if c.st.FA > 0 {
				out["FA"] = fmt.Sprintf("FA%09d", c.st.FA)
			}
		case "IS0;":
			sign := "+"
			v := c.st.IFShift
			if v < 0 {
				sign = "-"
				v = -v
			}
			out["IS0"] = fmt.Sprintf("IS00%s%04d", sign, v)
		}
	}
	c.mu.Unlock()
	return out
}

// Restore: wyślij zapamiętane ustawienia (kolejność: tryb, potem reszta; PR nigdy). Zwraca liczbę ramek.
func (c *Cat) Restore(snap map[string]string) int {
	keys := make([]string, 0, len(snap))
	for k := range snap {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		// 2.0.1 (FM 10 m): OS/CN/CT/EX010318 wracają jeszcze w FM (OS działa tylko w FM), potem MD0, reszta
		pr := func(k string) int {
			switch k {
			case "OS0", "CN00", "CT0", "EX010318":
				return 0
			case "MD0":
				return 1
			case "FA": // poza FM: częstotliwość przed emisją, inaczej radio zapisze emisję w pamięci pasma, z którego wraca
				if _, fm := snap["OS0"]; !fm {
					return 0
				}
			}
			return 2
		}
		if pr(keys[i]) != pr(keys[j]) {
			return pr(keys[i]) < pr(keys[j])
		}
		return keys[i] < keys[j]
	})
	n := 0
	for _, k := range keys {
		if backupSkip[k+";"] {
			continue // 3.2.0: RF GAIN / SQL – zostaje to, co ustawione pokrętłem lub suwakiem (catbackup.go)
		}
		if prBlocked() && (k == "PR0" || strings.HasPrefix(snap[k], "PR0") && k == "PR0") {
			continue // PR0 zmienia PROC LEVEL (65→50) – nigdy nie wysyłaj z conf/przywracania
		}
		v := snap[k]
		if prBlocked() && (k == "PR0" || strings.HasPrefix(v, "PR0") && len(v) <= 5 && (k == "PR0" || strings.HasPrefix(k, "PR0"))) {
			continue
		}
		var cmd string
		switch {
		case strings.HasPrefix(v, "FA"):
			raw := strings.TrimSuffix(v, ";")
			if len(raw) >= 11 {
				if hz, err := strconv.ParseUint(raw[2:11], 10, 32); err == nil && hz > 0 {
					if c.Tune(uint32(hz)) == nil {
						n++
					}
				}
			}
			continue
		case strings.HasPrefix(v, "MD0") && len(v) == 4 && validMode(v[3:]):
			cmd = v + ";"
		case strings.HasPrefix(v, "SH00") || strings.HasPrefix(v, "PC"):
			cmd = v + ";"
			if !catAllowedCmd(cmd) {
				cmd = ""
			}
		default:
			cmd = answerToSet(v)
		}
		if cmd != "" && c.Set(cmd) == nil {
			n++
		}
	}
	return n
}

// WaitIdle: 2.2.0 – czeka, aż kolejka CAT się opróżni i nadawanie (PTT programu / radio TX) się skończy.
func (c *Cat) WaitIdle(timeout time.Duration) bool {
	end := time.Now().Add(timeout)
	for {
		c.mu.Lock()
		idle := c.port == nil || (len(c.queue) == 0 && c.pending == 0 && !c.keyOn && !c.st.RadioTX)
		c.mu.Unlock()
		if idle {
			return true
		}
		if time.Now().After(end) {
			return false
		}
		time.Sleep(30 * time.Millisecond)
	}
}

// ---------- TUNE tunera (nadaje nośną – tylko z potwierdzeniem i przy włączonym nadawaniu) ----------

var catTuneRe = regexp.MustCompile(`^AC003;$`) // AC P1=0 P2=0 P3=3 „Tuning Start”

var errTuneTX = errors.New("TUNE nadaje nośną: najpierw włącz nadawanie (Ustawienia → Nadawanie)")

func (c *Cat) TuneATU() error {
	if !getConfig().TX.Enabled {
		return errTuneTX
	}
	if s := ptt.State(); s.On {
		return errTXBusyPTT
	}
	if !catTuneRe.MatchString("AC003;") {
		return errors.New("zła ramka TUNE")
	}
	c.mu.Lock()
	p := c.port
	c.mu.Unlock()
	if p == nil {
		return errNoRig
	}
	markTune()
	b, err := c.curDrv().Encode("AC003;")
	if err != nil {
		return err
	}
	diagTX("AC003;", b, "TuneATU←"+diagCaller())
	err = writeFrames(p, b)
	log.Printf("CAT: AC003; (TUNE tunera)")
	return err
}
