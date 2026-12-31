// SPDX-License-Identifier: GPL-3.0-only
// Hamlib: przyciski i suwaki ponad podstawy (NB, DNR, DNF, AMP, ATT, AGC, PROC, MIC, tuner, SPLIT, VFO-B, RIT, WIDTH, SHIFT,
// pasma, mierniki przy nadawaniu). Kanoniczne polecenie FT-710 ↔ rigctld: u/U funkcje, l/L poziomy, G operacje VFO.
// Co radio umie: hamlibcaps.go. Tekst CW (send_morse) celowo pominięty: w wielu radiach Hamlib nie umie go przerwać.
package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
)

// hamlibMore: stan tłumaczenia (pod hamlibDrv.mu).
type hamlibMore struct {
	md     string // emisja (kod MD0x) – szerokość ustawia się w rigctld razem z emisją
	mdAt   time.Time
	split  bool
	fb     uint32 // VFO-B wpisane w programie przy wyłączonym SPLIT – pójdzie do radia razem ze SPLIT
	rit    int
	ritOn  bool
	probe  map[string]bool   // mierniki TX: false = już sprawdzany, true = odpowiada
	rawALC int               // ALC bez przeliczania (hamlibalc.go)
	bandHz map[string]uint32 // ostatnia częstotliwość na paśmie (kod BS)
}

// hlFuncs: przełącznik okna → funkcja Hamlib (DNF: notch(), BI: FBKIN albo SBKIN).
var hlFuncs = map[string]string{"NB0": "NB", "NR0": "NR", "PR0": "COMP", "AC": "TUNER"}

// hlMeters: mierniki przy nadawaniu.
var hlMeters = []struct{ cmd, lv string }{{"RM5", "RFPOWER_METER"}, {"RM4", "ALC"}, {"RM3", "COMP_METER"}}

// hlBands: kod BS → częstotliwość startowa pasma (jak przyciski pasm w oknie).
var hlBands = map[string]uint32{"00": 1850000, "01": 3750000, "02": 5357000, "03": 7100000, "04": 10120000, "05": 14200000,
	"06": 18130000, "07": 21250000, "08": 24950000, "09": 28500000, "10": 50150000}

var hlBandCode = map[string]string{"160": "00", "80": "01", "60": "02", "40": "03", "30": "04", "20": "05", "17": "06", "15": "07",
	"12": "08", "10": "09", "6": "10"}

func (f *hamlibFeats) funcFor(k string) string {
	switch k {
	case "BC0":
		return f.notch()
	case "BI":
		if !f.fn["FBKIN"] && f.fn["SBKIN"] {
			return "SBKIN"
		}
		return "FBKIN"
	}
	return hlFuncs[k]
}

// hlWidths: tabela szerokości (numer SH → Hz) dla emisji; nil = szerokość stała (AM, FM).
func hlWidths(md string) []int {
	c := (&ft710Drv{}).Caps()
	switch md {
	case "1", "2":
		return c.SSBW
	case "3", "6", "7", "8", "9", "C":
		return c.CWW
	}
	return nil
}

func nearest(v []int, x int) int {
	best := 0
	for i := range v {
		if abs(v[i]-x) < abs(v[best]-x) {
			best = i
		}
	}
	return best
}

func abs(x int) int { return max(x, -x) }

// line: polecenie → linie rigctld bez końcowego \n; false = radio tego nie umie. Nie zmienia stanu (woła to też Supports).
func (m *hamlibMore) line(b string, f *hamlibFeats) (string, bool) {
	if len(b) == 4 && b[:2] == "BS" {
		hz := m.bandHz[b[2:]]
		if hz == 0 {
			hz = hlBands[b[2:]]
		}
		return fmt.Sprintf("+F %d", hz), hz > 0
	}
	if f == nil {
		return "", false
	}
	// funkcje włącz/wyłącz
	for _, k := range []string{"NB0", "NR0", "BC0", "PR0", "BI", "AC"} {
		if !strings.HasPrefix(b, k) || b == "AC003" {
			continue
		}
		fn := f.funcFor(k)
		if !f.fn[fn] {
			return "", false
		}
		if b == k {
			return "+u " + fn, true
		}
		on := b[len(b)-1]
		if k == "PR0" { // 1 = wył., 2 = wł.
			on--
		}
		return fmt.Sprintf("+U %s %c", fn, on), true
	}
	n := func(i int) int { return atoiDef(b[i:], 0) }
	lv := func(name, read string, val func() string) (string, bool) {
		if b == read {
			return "+l " + name, f.lv[name]
		}
		return "+L " + name + " " + val(), f.lv[name]
	}
	frac := func(v, mx int) string { return fmt.Sprintf("%.3f", float64(v)/float64(mx)) }
	step := func(db []int) string { // 0 = wyłączony, dalej stopnie z opisu radia
		if i := n(3); i > 0 && i <= len(db) {
			return strconv.Itoa(db[i-1])
		}
		return "0"
	}
	switch {
	case strings.HasPrefix(b, "NL0"):
		return lv("NB", "NL0", func() string { return fmt.Sprintf("%.3f", float64(n(3))/10*f.nbMax) })
	case strings.HasPrefix(b, "RL0"):
		return lv("NR", "RL0", func() string { return frac(n(3), 15) })
	case strings.HasPrefix(b, "PA0"):
		l, ok := lv("PREAMP", "PA0", func() string { return step(f.pre) })
		return l, ok && len(f.pre) > 0 && (b == "PA0" || n(3) <= len(f.pre))
	case strings.HasPrefix(b, "RA0"):
		l, ok := lv("ATT", "RA0", func() string { return step(f.att) })
		return l, ok && len(f.att) > 0 && (b == "RA0" || n(3) <= len(f.att))
	case b == "GT0":
		return "+l AGC", f.lv["AGC"] && len(f.agc) > 0
	case strings.HasPrefix(b, "GT0") && len(b) == 4 && b[3] <= '4':
		a, ok := f.hlAGC(n(3))
		return fmt.Sprintf("+L AGC %d", a), ok && f.lv["AGC"]
	case strings.HasPrefix(b, "PL"):
		return lv("COMP", "PL", func() string { return frac(n(2), 100) })
	case strings.HasPrefix(b, "MG"):
		return lv("MICGAIN", "MG", func() string { return frac(n(2), 100) })
	case strings.HasPrefix(b, "KS"):
		return lv("KEYSPD", "KS", func() string { return strconv.Itoa(n(2)) })
	case strings.HasPrefix(b, "KP"):
		return lv("CWPITCH", "KP", func() string { return strconv.Itoa(300 + 10*n(2)) })
	case b == "IS0" || strings.HasPrefix(b, "IS00") && len(b) == 9:
		return lv("IF", "IS0", func() string { return strconv.Itoa(n(4)) })
	case b == "AC003":
		return "+G TUNE", f.op["TUNE"]
	case b == "SV":
		return "+G XCHG", f.op["XCHG"]
	case b == "AB":
		return "+G CPY", f.op["CPY"]
	case b == "ST":
		return "+s", f.split
	case b == "ST0":
		return "+S 0 VFOA", f.split
	case b == "ST1":
		if m.fb > 0 {
			return fmt.Sprintf("+S 1 VFOB\n+I %d", m.fb), f.split
		}
		return "+S 1 VFOB", f.split
	case b == "FB":
		return "+i", f.split && f.splR && m.split
	case strings.HasPrefix(b, "FB") && len(b) == 11:
		if !m.split { // bez SPLIT polecenie „I” mogłoby przestroić odbiór
			return "", f.split
		}
		return fmt.Sprintf("+I %d", n(2)), f.split
	case b == "IF":
		if f.fn["RIT"] {
			return "+j\n+u RIT", f.rit
		}
		return "+j", f.rit
	case strings.HasPrefix(b, "CF001") && len(b) == 10:
		if !f.fn["RIT"] && !m.ritOn { // sama wartość; do radia pójdzie z włączeniem
			return "", f.rit
		}
		return fmt.Sprintf("+J %d", n(5)), f.rit
	case strings.HasPrefix(b, "CF000") && len(b) == 10:
		on := b[5] == '1'
		switch {
		case f.fn["RIT"]:
			return "+U RIT " + b[5:6], f.rit
		case on:
			return fmt.Sprintf("+J %d", m.rit), f.rit
		}
		return "+J 0", f.rit
	case b == "SH0":
		return "+m", f.width
	case strings.HasPrefix(b, "SH00") && len(b) == 6:
		w := hlWidths(m.md)
		if i := n(4); f.width && i < len(w) {
			return fmt.Sprintf("+M %s %d", hamlibModes[m.md], w[i]), true
		}
	case b == "VS": // przy odbiorze: po jednym sprawdzamy mierniki nadawania; radio, które na któryś nie odpowiada, wstrzymałoby puszczenie PTT
		for _, x := range hlMeters {
			if x.lv == "ALC" && f.rawALC && m.rawALC < rawOK {
				if m.rawALC == rawNew {
					return hamlibRawALC, true
				}
				continue // czekamy na odpowiedź
			}
			if _, seen := m.probe[x.lv]; f.get[x.lv] && !seen {
				return "+l " + x.lv, true
			}
		}
	}
	for _, x := range hlMeters {
		if b == "RM4" && m.rawALC == rawOK {
			return hamlibRawALC, true
		}
		if b == x.cmd {
			return "+l " + x.lv, f.get[x.lv] && m.probe[x.lv]
		}
	}
	return "", false
}

// sent: polecenie wysyłane do radia – stan do następnych tłumaczeń; wynik = wartość do pokazania od razu.
func (m *hamlibMore) sent(b, l string, fm *hamlibFM) (show string) {
	fbNow := func(hz uint32) string {
		m.fb = 0
		if hz == 0 {
			return ""
		}
		return fmt.Sprintf("FB%09d", hz)
	}
	switch {
	case strings.HasPrefix(b, "MD0") && len(b) == 4:
		m.md, m.mdAt = b[3:], time.Now()
	case strings.HasPrefix(b, "BS"):
		hz := atoiDef(strings.TrimPrefix(l, "+F "), 0)
		fm.setFA(uint32(hz))
	case b == "ST0":
		m.split = false
	case b == "ST1":
		m.split, m.fb = true, 0
	case b == "SV" || b == "AB":
		show = fbNow(fm.fa)
	case strings.HasPrefix(b, "FB") && len(b) == 11:
		hz := uint32(atoiDef(b[2:], 0))
		show = fbNow(hz)
		if !m.split {
			m.fb = hz
		}
	case strings.HasPrefix(b, "CF001"):
		m.rit = atoiDef(b[5:], 0)
	case strings.HasPrefix(b, "CF000"):
		m.ritOn = b[5] == '1'
	case b == "VS" && l == hamlibRawALC:
		m.rawALC = rawAsked
	case b == "VS":
		if m.probe == nil {
			m.probe = map[string]bool{}
		}
		m.probe[strings.TrimPrefix(l, "+l ")] = false
	}
	return show
}

// sawFA: częstotliwość VFO-A – pamięć pasm dla przycisków.
func (m *hamlibMore) sawFA(hz uint32) {
	if c := hlBandCode[BandOfR1(hz)]; c != "" {
		if m.bandHz == nil {
			m.bandHz = map[string]uint32{}
		}
		m.bandHz[c] = hz
	}
}

// ifFrame: RIT w postaci odpowiedzi IF (emisja „?” = tylko RIT, reszta z własnych odczytów).
func (m *hamlibMore) ifFrame(fa uint32) string {
	on := 0
	if m.ritOn {
		on = 1
	}
	return fmt.Sprintf("IF000%09d%+05d%d0?00000", fa, max(min(m.rit, 9999), -9999), on)
}

// answer: odpowiedź rigctld → kanoniczne odpowiedzi; handled=false → nie nasza.
func (m *hamlibMore) answer(hdr string, v []string, f *hamlibFeats, fa uint32) (out []string, handled bool) {
	if f == nil || len(v) == 0 {
		return nil, false
	}
	name, arg, _ := strings.Cut(hdr, ":")
	arg = strings.TrimSpace(arg)
	x, err := strconv.ParseFloat(v[0], 64)
	one := func(format string, a ...any) ([]string, bool) { return []string{fmt.Sprintf(format, a...)}, true }
	switch name {
	case "get_mode":
		if time.Since(m.mdAt) > 2*time.Second {
			for k, s := range hamlibModes {
				if s == v[0] {
					m.md = k
				}
			}
		}
		if w := hlWidths(m.md); f.width && w != nil && len(v) > 1 && hamlibModes[m.md] == v[0] {
			if hz := atoiDef(v[1], 0); hz > 0 {
				return []string{fmt.Sprintf("SH00%02d", nearest(w, hz))}, false // emisję (MD0) zgłasza hamlibAnswer
			}
		}
		return nil, false
	case "get_split_vfo":
		m.split = v[0] != "0"
		if m.split {
			return []string{"ST1"}, false // OS0 dla panelu FM zgłasza hamlibfm.go
		}
		return []string{"ST0"}, false
	case "get_split_freq":
		if err != nil || x < 1 || x > 999999999 || !m.split {
			return nil, true
		}
		return one("FB%09d", int64(x+0.5))
	case "get_rit":
		m.rit = int(x)
		if f.fn["RIT"] {
			return nil, true
		}
		m.ritOn = m.rit != 0
		return one("%s", m.ifFrame(fa))
	case "get_func":
		on := 0
		if v[0] == "1" {
			on = 1
		}
		if arg == "RIT" {
			m.ritOn = on == 1
			return one("%s", m.ifFrame(fa))
		}
		for _, k := range []string{"NB0", "NR0", "BC0", "PR0", "BI", "AC"} {
			if f.funcFor(k) != arg {
				continue
			}
			switch k {
			case "PR0":
				return one("PR0%d", on+1)
			case "AC":
				return one("AC00%d", on)
			}
			return one("%s%d", k, on)
		}
		return nil, false
	case "get_level":
		if err != nil {
			return nil, false
		}
		pct := func(k int) int { return min(max(int(x*float64(k)+0.5), 0), k) }
		idx := func(db []int) int { return slices.Index(db, int(x)) + 1 }
		switch arg {
		case "NB":
			return one("NL0%03d", min(max(int(x/f.nbMax*10+0.5), 0), 10))
		case "NR":
			return one("RL0%02d", max(pct(15), 1))
		case "PREAMP":
			return one("PA0%d", idx(f.pre))
		case "ATT":
			return one("RA0%d", idx(f.att))
		case "AGC":
			for gt := 0; gt <= 4; gt++ {
				if a, ok := f.hlAGC(gt); ok && a == int(x) {
					return one("GT0%d", gt)
				}
			}
			return nil, true
		case "COMP": // 0 pokazujemy jak najniższy poziom okna (moduły cyfrowe trzymają PL001)
			return one("PL%03d", max(pct(100), 1))
		case "MICGAIN":
			return one("MG%03d", pct(100))
		case "KEYSPD":
			return one("KS%03d", min(max(int(x), 4), 60))
		case "CWPITCH":
			return one("KP%02d", min(max((int(x)-295)/10, 0), 75))
		case "IF":
			return one("IS00%+05d", max(min(int(x), 1200), -1200))
		}
		for _, mt := range hlMeters {
			if mt.lv != arg {
				continue
			}
			if _, ok := m.probe[arg]; ok {
				m.probe[arg] = true
			}
			switch arg {
			case "RFPOWER_METER": // ułamek mocy maksymalnej → skala FT-710 (W·255/100)
				x *= float64(hamlibMaxW()) * 255 / 100
			case "ALC":
				x *= 255
			case "COMP_METER": // dB → skala FT-710 (30 dB = 255)
				x *= 255.0 / 30
			}
			return one("%s%03d000", mt.cmd, clamp255(x))
		}
	}
	return nil, false
}

// refused (pod d.mu): radio nie zna polecenia, choć opis mówi co innego → przycisk gaśnie do następnego połączenia.
func (d *hamlibDrv) refused(hdr string, code int) {
	f := hamlibNow.Load()
	if f == nil || code != -4 && code != -11 {
		return
	}
	name, arg, _ := strings.Cut(hdr, ":")
	what, _, _ := strings.Cut(strings.TrimSpace(arg), " ")
	switch {
	case name == "set_func" && f.fn[what], name == "set_level" && f.lv[what], name == "vfo_op" && f.op[what],
		name == "set_rit" && f.rit, name == "set_split_vfo" && f.split && d.fm.os == 0:
		d.more.split = d.more.split && name != "set_split_vfo"
		hamlibSetFeats(f.without(name, what))
	}
}
