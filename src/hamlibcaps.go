// SPDX-License-Identifier: GPL-3.0-only
// Hamlib: co umie wybrane radio. Zaraz po połączeniu rigctld podaje opis modelu (\dump_caps, bez pytania radia);
// stąd wiadomo, które przyciski mają działać, a które zostają wyszarzone. Bez opisu (inny serwer) program zna tylko podstawy:
// częstotliwość, emisję, PTT, moc, S-metr i SWR. Same polecenia: hamlibmore.go.
package main

import (
	"log"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
)

const hamlibCapsQ = "+\\dump_caps\n"

// hamlibFeats: możliwości modelu; po zapisaniu niezmienne (zmiana = kopia), bo czytają je różne wątki.
type hamlibFeats struct {
	fn     map[string]bool // funkcje do odczytu i ustawiania (NB, NR, ANF…)
	lv     map[string]bool // poziomy do odczytu i ustawiania (NR, PREAMP…)
	get    map[string]bool // poziomy do odczytu (też mierniki)
	op     map[string]bool // operacje VFO (XCHG, CPY, TUNE)
	pre    []int           // wzmocnienia przedwzmacniacza w dB
	att    []int           // stopnie tłumika w dB
	agc    map[int]bool    // tryby ARW Hamlib
	split  bool
	splR   bool // odczyt częstotliwości nadawania nie przełącza VFO w radiu
	rit    bool
	width  bool    // co najmniej dwie szerokości filtra na SSB
	nbMax  float64 // poziom NB: 1 = ułamek, 10 = wartość 0–10
	rawALC bool    // ALC czytamy bez przeliczania Hamlib (hamlibalc.go)
	alcMax int     // pełna skala surowego ALC (hlALCFull), 0 = 255
}

// hamlibNow: możliwości podłączonego radia; nil = nieznane.
var hamlibNow atomic.Pointer[hamlibFeats]

// hamlibCapsChanged: nowe możliwości → okna odświeżają przyciski (testy podstawiają własne).
var hamlibCapsChanged = func() {
	for _, c := range clients.List() {
		c.SendText(jsonMsg(map[string]any{"type": "config", "config": PublicConfig(c.Local)}))
	}
}

var (
	hlLevelRe = regexp.MustCompile(`([A-Z][A-Z0-9_]*)\(`)
	hlDBRe    = regexp.MustCompile(`(\d+)dB`)
	hlAGCRe   = regexp.MustCompile(`(\d+)=`)
	hlVerRe   = regexp.MustCompile(`Hamlib (\d+)\.(\d+)`)
)

func hlInts(re *regexp.Regexp, s string) []int {
	var r []int
	for _, m := range re.FindAllStringSubmatch(s, -1) {
		if v := atoiDef(m[1], 0); v > 0 || re == hlAGCRe {
			r = append(r, v)
		}
	}
	return r
}

func hlSet(names []string) map[string]bool {
	r := map[string]bool{}
	for _, n := range names {
		r[n] = true
	}
	return r
}

func hlLevels(s string) map[string]bool {
	var n []string
	for _, m := range hlLevelRe.FindAllStringSubmatch(s, -1) {
		n = append(n, m[1])
	}
	return hlSet(n)
}

// both: elementy obu zbiorów.
func both(a, b map[string]bool) map[string]bool {
	r := map[string]bool{}
	for k := range a {
		if b[k] {
			r[k] = true
		}
	}
	return r
}

// parseHamlibCaps: wynik \dump_caps → możliwości.
func parseHamlibCaps(lines []string) *hamlibFeats {
	f := &hamlibFeats{agc: map[int]bool{}, op: map[string]bool{}, nbMax: 1}
	v := map[string]string{}
	filters, ssb := false, map[string]bool{}
	for _, l := range lines {
		k, s, ok := strings.Cut(l, ":")
		k, s = strings.TrimSpace(k), strings.TrimSpace(s)
		if !ok {
			filters = false
			continue
		}
		if k == "Filters" {
			filters = true
		} else if filters {
			if !strings.HasSuffix(k, "Hz") {
				filters = false
			} else if slices.Contains(strings.Fields(s), "USB") {
				ssb[k] = true
			}
		}
		if _, dup := v[k]; !dup {
			v[k] = s
		}
	}
	yes := func(k string) bool { return v[k] == "Y" }
	f.fn = both(hlSet(strings.Fields(v["Get functions"])), hlSet(strings.Fields(v["Set functions"])))
	f.get = hlLevels(v["Get level"])
	f.lv = both(f.get, hlLevels(v["Set level"]))
	f.op = hlSet(strings.Fields(v["VFO Ops"]))
	f.pre, f.att = hlInts(hlDBRe, v["Preamp"]), hlInts(hlDBRe, v["Attenuator"])
	f.pre, f.att = f.pre[:min(len(f.pre), 2)], f.att[:min(len(f.att), 3)] // okno ma AMP1–2 i 3 stopnie tłumika
	for _, a := range hlInts(hlAGCRe, v["AGC levels"]) {
		f.agc[a] = true
	}
	f.split = yes("Can set Split VFO")
	f.splR = yes("Can get Split VFO") && (yes("Can get Split Freq") || yes("Has targetable VFO"))
	f.rit = yes("Can set RIT") && yes("Can get RIT")
	f.width = len(ssb) > 1 && yes("Can set Mode") && yes("Can get Mode")
	// Poziom NB w Yaesu: Hamlib od 4.6 chce 0–10, starszy ułamek 0–1 (sprawdzone na 4.5.5 i 4.7.2). Icom i inne: ułamek.
	if m := hlVerRe.FindStringSubmatch(v["Hamlib version"]); m != nil && strings.EqualFold(v["Mfg name"], "Yaesu") {
		if maj, mi := atoiDef(m[1], 0), atoiDef(m[2], 0); maj > 4 || maj == 4 && mi >= 6 {
			f.nbMax = 10
			f.rawALC = (maj > 4 || mi >= 7) && f.get["ALC"] && hlRawModels[v["Caps dump for model"]]
			f.alcMax = hlALCFull[v["Caps dump for model"]]
		}
	}
	return f
}

// without: kopia bez elementu, którego radio nie przyjęło mimo opisu.
func (f *hamlibFeats) without(kind, name string) *hamlibFeats {
	g := *f
	g.fn, g.lv, g.op = maps.Clone(f.fn), maps.Clone(f.lv), maps.Clone(f.op)
	switch kind {
	case "set_func":
		delete(g.fn, name)
	case "set_level":
		delete(g.lv, name)
	case "vfo_op":
		delete(g.op, name)
	case "set_rit":
		g.rit = false
	case "set_split_vfo":
		g.split = false
	}
	return &g
}

// hlAGC: AGC w oknie (GT0x) → tryb Hamlib (0 OFF, 1 SUPERFAST, 2 FAST, 3 SLOW, 5 MEDIUM, 6 AUTO); false = radio nie ma.
func (f *hamlibFeats) hlAGC(gt int) (int, bool) {
	for _, a := range [][]int{{0}, {2, 1}, {5}, {3}, {6}}[gt] {
		if f.agc[a] {
			return a, true
		}
	}
	return 0, false
}

// apply: możliwości → opis radia dla okna.
func (f *hamlibFeats) apply(c *Caps) {
	if f == nil {
		return
	}
	db := func(first string, v []int) []string {
		r := []string{first}
		for _, x := range v {
			r = append(r, strconv.Itoa(x)+" dB")
		}
		return r
	}
	if f.lv["PREAMP"] && len(f.pre) > 0 {
		c.Pre = []string{"OFF", "AMP1", "AMP2"}[:len(f.pre)+1]
		c.Has["pre"] = true
	}
	if f.lv["ATT"] && len(f.att) > 0 {
		c.Att, c.Has["att"] = db("OFF", f.att), true
	}
	if f.lv["AGC"] {
		for _, gt := range []int{4, 1, 2, 3, 0} {
			if _, ok := f.hlAGC(gt); ok {
				c.AGC = append(c.AGC, gt)
			}
		}
	}
	for k, on := range map[string]bool{"nb": f.fn["NB"], "nbLevel": f.lv["NB"], "dnr": f.fn["NR"], "dnrLevel": f.lv["NR"],
		"dnf": f.fn[f.notch()], "proc": f.lv["COMP"], "mic": f.lv["MICGAIN"], "atu": f.fn["TUNER"], "tune": f.op["TUNE"],
		"split": f.split, "swap": f.op["XCHG"], "copy": f.op["CPY"], "clar": f.rit, "shift": f.lv["IF"], "width": f.width} {
		c.Has[k] = on
	}
	if f.width {
		t := (&ft710Drv{}).Caps() // tabele szerokości FT-710: moduły podają numery z nich; rigctld dobiera najbliższy filtr radia
		c.SSBW, c.CWW = t.SSBW, t.CWW
	}
}

// notch: automatyczny notch – ANF, a w Kenwoodach BC (Beat Cancel).
func (f *hamlibFeats) notch() string {
	if !f.fn["ANF"] && f.fn["BC"] {
		return "BC"
	}
	return "ANF"
}

func hamlibSetFeats(f *hamlibFeats) {
	hamlibNow.Store(f)
	go hamlibCapsChanged()
}

// gotCaps (pod d.mu): opis modelu odebrany.
func (d *hamlibDrv) gotCaps(lines []string) {
	f := parseHamlibCaps(lines)
	log.Printf("Hamlib: radio umie: funkcje %v, poziomy %v, przedwzmacniacz %v dB, tłumik %v dB, SPLIT %v, RIT %v, WIDTH %v",
		slices.Sorted(maps.Keys(f.fn)), slices.Sorted(maps.Keys(f.lv)), f.pre, f.att, f.split, f.rit, f.width)
	hamlibSetFeats(f)
}
