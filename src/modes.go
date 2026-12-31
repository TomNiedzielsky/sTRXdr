// SPDX-License-Identifier: GPL-3.0-only
//
// Tryby CW i FT8: przy wejściu program zapamiętuje bieżące ustawienia radia i ustawia „CW conf” /
// „FT8 conf” (edytowalne, zapisywane w ustawieniach). Przy wyjściu z trybu i przy zamknięciu
// programu przywraca ustawienia sprzed trybu. Gdy program padnie w trybie, przywrócenie nastąpi
// przy następnym połączeniu CAT.
package main

import (
	"errors"
	"fmt"
	"log"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"sq9tn/strxdr/cw"
)

// Domyślne konfiguracje (klucz = klucz odpowiedzi, wartość = ramka ustawienia bez „;”).
func defaultFT8Conf() map[string]string {
	return map[string]string{
		"MD0":      "MD0C",                                              // DATA-U
		"EX010414": "EX0104141",                                         // PSK/DATA MOD SOURCE = USB
		"NB0":      "NB00", "NR0": "NR00", "BC0": "BC00", "NA0": "NA00", // bez NB/DNR/DNF/NAR
		"ST": "ST0",
		"PL": "PL001", // 2.0.3: FT-710 przyjmuje PL tylko 001–100 (instrukcja CAT s. 19); 000 radio odrzuca. PR nie wysyłamy.
		"PC": "PC040", // 40 W (V2, bez PR0 – PR01 zniżało PROC LEVEL)
	}
}

func defaultCWConf() map[string]string {
	return map[string]string{
		"MD0":      "MD03",      // CW-U
		"BI":       "BI1",       // break-in ON (radio nadaje z keyera)
		"KR":       "KR1",       // keyer ON
		"EX020210": "EX0202100", // pamięć CW 5 = TEXT (wysyłanie tekstu z czatu)
		"SD":       "SD08",      // CW BK-IN DELAY 500 ms (SD08 = 500 ms; 06–33 co 100 ms): zamyka przerwy między kawałkami tekstu
		"NR0":      "NR00",
	}
}

var modeMu sync.Mutex

// 2.0.3: w FT8/PSK31/SSTV PROC LEVEL zostaje 1 (PL001) przez cały czas pracy modułu
// (Auto TX, nadawanie, stop, zmiana mocy, QSY). Poprzednia wartość wraca tylko przy wyjściu.
const digitalPL = "PL001"

var modeExitRestore atomic.Bool

func holdDigitalPL0() bool {
	if modeExitRestore.Load() {
		return false
	}
	if icKeepsLegacyProc() {
		return false // IC-7300: bez blokady PL (zachowanie 1.0.6-beta, t505)
	}
	return digitalMode(getConfig().Modes.Active)
}

// digitalMode: moduły cyfrowe (DATA-U, PROC LEVEL 1 = PL001 przez cały czas pracy modułu).
func digitalMode(mode string) bool {
	switch mode {
	case "ft8", "ft4", "sstv", "psk31", "rtty", "winlink":
		return true
	}
	return false
}

// icKeepsLegacyProc: IC-7300 zachowuje obsługę PROC z 1.0.6-beta (test identyczności CI-V).
func icKeepsLegacyProc() bool { return isCIV(curDriver()) }

func ensureDigitalPL0() {
	if !holdDigitalPL0() || !cat.State().Connected {
		return
	}
	_ = cat.Set(digitalPL + ";")
}

func modeConf(mode string) map[string]string {
	c := getConfig()
	var m map[string]string
	switch mode {
	case "ft8", "ft4", "winlink": // 3.2.0: FT4 jak FT8; 2.2.0: Winlink (ARDOP) – te same ustawienia radia co FT8 (DATA-U, modulacja z USB)
		m = c.Modes.FT8Conf
		if len(m) == 0 {
			m = defaultFT8Conf()
		}
	case "cw":
		m = c.Modes.CWConf
		if len(m) == 0 {
			m = defaultCWConf()
		}
	case "sstv":
		m = c.Modes.SSTVConf
		if len(m) == 0 {
			m = defaultSSTVConf()
		}
	case "psk31", "rtty": // 2.2.0: RTTY (AFSK) – te same ustawienia radia co PSK31 (DATA-U, modulacja z USB, 3000 Hz)
		m = c.Modes.PSKConf
		if len(m) == 0 {
			m = defaultPSKConf()
		}
	case "fm": // 2.0.1: panel FM 10 m – tylko emisja FM; reszta (FA, OS, CN, CT, EX010318) z panelu
		m = map[string]string{"MD0": "MD04"}
	}
	out := map[string]string{}
	for k, v := range m {
		out[k] = v
	}
	if digitalMode(mode) {
		// 2.0.1 dodało PL, gdy go nie było; 2.0.3: PL000 radio odrzuca – zawsze PL001
		if pl, ok := out["PL"]; !ok || pl == "PL000" || pl == "PL000;" {
			out["PL"] = digitalPL
		}
	}
	if (mode == "psk31" || mode == "rtty" || mode == "sstv") && !isCIV(curDriver()) { // 2.2.0: także FTDX101D (SH0018 = 3000 Hz PSK, DATA SHIFT = EX010405) // 2.0.4 (tylko FT-710 – numery EX/SH z instrukcji FT-710): pełne pasmo DATA-U (3000 Hz) wokół DATA SHIFT 1500 Hz – sygnał PSK z całego wodospadu dochodzi do dekodera
		for k, v := range pskPassband() {
			if _, ok := out[k]; !ok {
				out[k] = v
			}
		}
	}
	if mode == "cw" { // zapisana wcześniej konfiguracja bez SD: dołóż domyślne BK-IN DELAY
		if _, ok := out["SD"]; !ok {
			out["SD"] = defaultCWConf()["SD"]
		}
	}
	// 2.0.0: PROC = PL001, PR nigdy (s710dr 2.0.3; Tomasz: „proc na 1”) – FT-710 i FTDX101D.
	// IC-7300 bez zmian względem 1.0.6-beta (t505): COMP OFF (PR01 → 16 44 00) + COMP LEVEL 0 (PL000 → 14 0E).
	d := curDriver()
	if isCIV(d) && digitalMode(mode) {
		if out["PL"] == digitalPL {
			out["PL"] = "PL000"
		}
		if _, ok := out["PR0"]; !ok {
			out["PR0"] = "PR01"
		}
	}
	if isCIV(d) { // pasmo PSK 2.0.4 (SH/EX z tabel FT-710) – na innych radiach pomijane, PSK działa bez niego
		for k, v := range pskPassband() {
			if out[k] == v {
				delete(out, k)
			}
		}
	}
	for k, v := range out { // ustawienia, których radio nie ma, pomijamy
		if !d.Supports(v + ";") {
			delete(out, k)
		}
	}
	return out
}

// confReads: odczyty potrzebne do zapamiętania stanu przed trybem.
func confReads(conf map[string]string) []string {
	return snapshotKeys(conf)
}

// snapshotKeys: odczyty przy wejściu do modułu (poziomy + VFO + klucz z conf; PR0 tylko gdy !prBlocked).
func snapshotKeys(conf map[string]string) []string {
	seen := map[string]bool{}
	var r []string
	add := func(q string) {
		if q == "" || seen[q] {
			return
		}
		seen[q] = true
		r = append(r, q)
	}
	for _, q := range []string{"MD0;", "PC;", "SH0;", "PL;", "MG;", "AO;", "FA;", "IS0;"} {
		add(q)
	}
	for k := range conf {
		if k == "PR0" && prBlocked() {
			continue
		}
		switch k {
		case "MD0":
			add("MD0;")
		case "PC":
			add("PC;")
		case "FA":
			add("FA;")
		default:
			add(k + ";")
		}
	}
	return r
}

// stripPRKeys: usuwa PR0 tylko w radiu, w którym PR z modułów nie wysyłamy (prBlocked).
func stripPRKeys(m map[string]string) map[string]string { return stripPRIf(m, prBlocked()) }

// stripPRIf: bez sięgania do konfiguracji (bezpieczne pod cfgMu, np. w normalizeConfig).
func stripPRIf(m map[string]string, block bool) map[string]string {
	out := make(map[string]string, len(m))
	for k, v := range m {
		if block && (k == "PR0" || strings.HasPrefix(k, "PR0")) {
			continue
		}
		out[k] = v
	}
	return out
}

func putFA(saved map[string]string, hz uint32) {
	if saved == nil || hz == 0 {
		return
	}
	if s, err := FormatFA(hz); err == nil {
		saved["FA"] = strings.TrimSuffix(s, ";")
	}
}

// planOnEnter: 2.2.0 (t607) – czy wejście w moduł przestraja na QRG z bandplanu. CW: tylko gdy użytkownik
// włączył (domyślnie NIE – moduł CW pracuje na bieżącej częstotliwości); FT8/PSK31/SSTV: tak (jak dotąd).
func planOnEnter(mode string) bool {
	switch mode {
	case "cw":
		return getConfig().CW.PlanQRG
	case "fm", "winlink", "rtty": // RTTY: bez QSY (aktywność RTTY rozrzucona – stroi operator); Winlink: częstotliwość ustawia Pat (bramka RMS) przez most rigctld
		return false
	}
	return true
}

// applyPlan: przestraja na QRG z bandplanu; zwraca ustawioną częstotliwość (0 = bez zmiany).
func applyPlan(mode string, atHz uint32) uint32 {
	if !planOnEnter(mode) {
		return 0
	}
	f := PlanFreq(mode, atHz)
	if f == 0 {
		return 0
	}
	if f == atHz { // Hamlib: częstotliwość w programie bywa sprzed chwili (gałka ruszona tuż przed włączeniem) – wyślij mimo to
		if cat.State().Connected && curDriver().ID() == "hamlib" {
			_ = cat.Tune(f)
		}
		return 0
	}
	if cat.State().Connected {
		_ = cat.Tune(f)
		return f
	}
	if r := curRig(); r != nil {
		_ = r.Tune(f)
	}
	return f
}

// planFAKey: klucz w Modes.Saved z QRG ustawioną przy wejściu (wyjście cofa QRG tylko, gdy wejście ją zmieniło
// i użytkownik w module nie przestroił radia).
const planFAKey = "_planFA"

// keepRealPL: 2.2.0 – PL001 to wartość wymuszana w modułach cyfrowych, nie „oryginał” użytkownika.
// Gdy odczyt przy wejściu dał PL001, bierzemy ostatni PL odczytany poza modułem; brak – PL nie jest przywracany.
func keepRealPL(saved map[string]string) {
	if icKeepsLegacyProc() || saved["PL"] != digitalPL {
		return
	}
	if v, _ := lastUserPL.Load().(string); v != "" {
		saved["PL"] = v
	} else {
		delete(saved, "PL")
	}
}

// lastUserPL: ostatni PROC LEVEL odczytany przy braku aktywnego modułu (ustawiane w Cat.handle).
var lastUserPL atomic.Value

func noteUserPL(ans string) {
	if ans != digitalPL && getConfig().Modes.Active == "" {
		lastUserPL.Store(ans)
	}
}

func currentFA() uint32 {
	if hz := cat.State().FA; hz > 0 {
		return hz
	}
	if r := curRig(); r != nil {
		return r.State().FA
	}
	return 0
}

// ModeEnter: wejście w tryb CW/FT8 (zapamiętaj -> ustaw conf).
func ModeEnter(mode string) error {
	modeMu.Lock()
	defer modeMu.Unlock()
	cur := getConfig().Modes.Active
	if cur == mode {
		return nil
	}
	if cur != "" {
		modeExitLocked()
	}
	at := currentFA()
	conf := stripPRKeys(modeConf(mode))
	if mode == "sstv" {
		sstvSideband(conf, at)
	}
	if cat.State().Connected {
		saved := stripPRKeys(cat.ReadNow(snapshotKeys(conf), 4*time.Second))
		if len(saved) == 0 {
			return errors.New("radio nie odpowiada – nie zmieniam ustawień")
		}
		putFA(saved, at)
		keepRealPL(saved)
		setConfig(func(c *Config) { c.Modes.Active, c.Modes.Saved = mode, saved })
		modeEntered.Store(true)
		n := cat.Restore(conf)
		markPlan(applyPlan(mode, at))
		if mode == "fm" { // OS/CN/CT/EX010318 odczytujemy już w FM (OS działa tylko w FM), przed ustawieniem z panelu
			time.Sleep(400 * time.Millisecond)
			extra := cat.ReadNow([]string{"OS0;", "CN00;", "CT0;", "EX010318;"}, 2500*time.Millisecond)
			for k, v := range icomVFOB() { // Icom nadaje przez przemiennik na drugim VFO – wróci po wyjściu
				extra[k] = v
			}
			if len(extra) > 0 {
				setConfig(func(c *Config) {
					if c.Modes.Saved == nil {
						c.Modes.Saved = map[string]string{}
					}
					for k, v := range extra {
						c.Modes.Saved[k] = v
					}
				})
			}
		}
		log.Printf("tryb %s: zapamiętano %d ustawień, ustawiono %d, QRG z bandplanu: %v", mode, len(saved), n, planOnEnter(mode))
		AppLog("modules", "wejście %s: zapisano %d, ustawiono %d", mode, len(saved), n)
	} else if r := curRig(); r != nil { // radio testowe (rigOverride)
		saved := map[string]string{}
		putFA(saved, r.State().FA)
		for _, v := range conf {
			r.Set(v + ";")
		}
		setConfig(func(c *Config) { c.Modes.Active, c.Modes.Saved = mode, saved })
		markPlan(applyPlan(mode, at))
	} else {
		setConfig(func(c *Config) { c.Modes.Active = mode })
	}
	if isFTMode(mode) { // 3.2.0: FT4 = ten sam silnik, inne sloty
		ft8e.SetProto(mode)
		ft8e.Start()
	}
	if mode == "cw" {
		cwRxStart()
		if cwDTRRadio() { // 3.0.2: FTDX101D/FTDX10 – port CW; 3.0.4: po MD03 tylko odczyt PC KEYING = DTR
			cwPortSetup()
		}
	}
	if mode == "sstv" {
		sstvRxStart()
	}
	if mode == "psk31" {
		pskRxStart()
	}
	if mode == "rtty" {
		rttyRxStart()
	}
	return nil
}

// markPlan: zapamiętaj QRG ustawioną z bandplanu (0 = wejście nie zmieniło QRG).
func markPlan(f uint32) {
	if f == 0 {
		return
	}
	setConfig(func(c *Config) {
		if c.Modes.Saved != nil {
			c.Modes.Saved[planFAKey] = strconv.FormatUint(uint64(f), 10)
		}
	})
}

// exitFA: QRG wraca przy wyjściu tylko, gdy wejście ją zmieniło i radio nadal stoi na QRG z bandplanu.
func exitFA(saved map[string]string, now uint32) map[string]string {
	out := make(map[string]string, len(saved))
	for k, v := range saved {
		out[k] = v
	}
	pf := out[planFAKey]
	delete(out, planFAKey)
	if pf == "" || pf != strconv.FormatUint(uint64(now), 10) {
		delete(out, "FA")
	}
	return out
}

// nearFA: częstotliwość sprzed FT8/FT4 najwyżej 3 kHz od obecnej = użytkownik już był na FT8, tylko odstrojony (np. do strojenia
// skrzynki). Powrót tam przy każdym wyłączeniu wyglądał jak samoczynne przesunięcie o 800 Hz (Leszek 31.12, FT-991A).
func nearFA(fa string, now uint32) bool {
	was, err := strconv.ParseInt(strings.TrimPrefix(strings.TrimSuffix(fa, ";"), "FA"), 10, 64)
	d := was - int64(now)
	return err == nil && d >= -3000 && d <= 3000
}

// exitSaved: ustawienia do przywrócenia przy wyjściu z modułu. FM 10 m zawsze zmienia QRG (operator ustawia przemiennik),
// więc FA sprzed modułu wraca zawsze; pozostałe moduły – jak exitFA (QRG wraca tylko po QSY z bandplanu).
func exitSaved(mode string, saved map[string]string, now uint32) map[string]string {
	if mode != "fm" {
		out := exitFA(saved, now)
		if isFTMode(mode) && nearFA(out["FA"], now) {
			delete(out, "FA")
		}
		if _, back := out["FA"]; !back { // radio zostaje tam, gdzie stoi – wstęga SSB ma pasować do tego pasma
			out["MD0"] = ssbForBand(out["MD0"], saved["FA"], now)
			if out["MD0"] == "" {
				delete(out, "MD0")
			}
		}
		return out
	}
	out := make(map[string]string, len(saved))
	for k, v := range saved {
		out[k] = v
	}
	delete(out, planFAKey)
	if rxSub.Load() { // IC-7610 w trybie SUB: „FB” to wtedy MAIN – nie pomylić odbiorników
		delete(out, "FB")
		delete(out, "MD1")
	}
	return out
}

// ssbMD: zwyczajowa wstęga SSB: LSB poniżej 10 MHz (60 m: USB), wyżej USB.
func ssbMD(hz uint32) string {
	if hz < 10000000 && BandOfR1(hz) != "60" {
		return "MD01"
	}
	return "MD02"
}

// ssbForBand: SSB zapamiętane przy wejściu w moduł, a wyjście na innym paśmie – np. USB z 20 m nie może trafić na 40 m,
// bo radio zapisałoby je w pamięci tego pasma. Inne emisje i ta sama strona 10 MHz – bez zmian.
func ssbForBand(md, fa string, now uint32) string {
	was, err := strconv.ParseUint(strings.TrimPrefix(strings.TrimSuffix(fa, ";"), "FA"), 10, 32)
	if md != "MD01" && md != "MD02" || err != nil || was == 0 || now == 0 || ssbMD(uint32(was)) == ssbMD(now) {
		return md
	}
	return ssbMD(now)
}

// restoreAfterMode: 2.2.0 (t607) – przywracanie dopiero po końcu nadawania (inaczej PL odrzucany: errTXBusy)
// i czekanie, aż kolejka CAT się opróżni; flaga modeExitRestore zostaje ustawiona – zdejmuje ją wołający
// dopiero po wyczyszczeniu Modes.Active (w tym oknie żadne PL nie jest przepisywane na PL001).
func restoreAfterMode(saved map[string]string) int {
	modeExitRestore.Store(true)
	if !cat.WaitIdle(6 * time.Second) {
		log.Printf("tryb: radio nadal nadaje – przywracam mimo to (część ustawień może zostać odrzucona)")
	}
	if _, ok := saved[cwPCKey]; ok { // 3.0.4: PC KEYING (zapis sprzed 3.0.4) – program go nie przywraca
		rest := make(map[string]string, len(saved))
		for k, v := range saved {
			rest[k] = v
		}
		delete(rest, cwPCKey)
		saved = rest
	}
	n := cat.Restore(saved)
	cat.WaitIdle(time.Duration(n*60)*time.Millisecond + 2*time.Second)
	return n
}

// ModeExit: powrót do ustawień sprzed trybu.
func ModeExit() {
	modeMu.Lock()
	defer modeMu.Unlock()
	modeExitLocked()
}

func modeExitLocked() {
	c := getConfig()
	if isFTMode(c.Modes.Active) || ft8e.Active() {
		ft8e.Halt()
		ft8e.Stop()
	}
	if c.Modes.Active == "sstv" {
		sstvTxStop("wyjście z trybu SSTV")
		sstvRxStop()
	}
	if c.Modes.Active == "cw" {
		cwStop()
		cwRxStop()
		cwPortClose() // 3.0.2: 101D/FTDX10 – DTR wyłączony, port CW zamknięty
	}
	if c.Modes.Active == "psk31" {
		pskTxStop("wyjście z trybu PSK31")
		pskRxStop()
	}
	if c.Modes.Active == "rtty" {
		rttyTxStop("wyjście z trybu RTTY")
		rttyRxStop()
	}
	if c.Modes.Active == "winlink" {
		wlHalt("wyjście z trybu Winlink") // Pat i ardopcf zatrzymane, PTT puszczone – przed przywróceniem radia
	}
	saved := exitSaved(c.Modes.Active, stripPRKeys(c.Modes.Saved), currentFA())
	if len(saved) > 0 && cat.State().Connected {
		defer modeExitRestore.Store(false) // po wyczyszczeniu Modes.Active (niżej)
		n := restoreAfterMode(saved)
		_, qrg := saved["FA"]
		log.Printf("tryb %s: przywrócono %d ustawień radia (QRG: %v)", c.Modes.Active, n, qrg)
		AppLog("modules", "wyjście %s: przywrócono %d", c.Modes.Active, n)
	} else if len(saved) > 0 {
		if fa := saved["FA"]; fa != "" {
			raw := strings.TrimPrefix(strings.TrimSuffix(fa, ";"), "FA")
			if hz, err := strconv.ParseUint(raw, 10, 32); err == nil && hz > 0 {
				if r := curRig(); r != nil {
					_ = r.Tune(uint32(hz))
				}
			}
		}
	}
	if c.Modes.Active != "" {
		setConfig(func(cc *Config) {
			if cat.State().Connected || len(cc.Modes.Saved) == 0 {
				cc.Modes.Active, cc.Modes.Saved = "", nil
			}
		})
	}
}

// modeExitAll: przy zamykaniu programu.
func modeExitAll() { ModeExit() }

// modeEntered: moduł włączono już po bieżącym połączeniu z radiem. Kopia ustawień po połączeniu trwa kilka sekund;
// moduł włączony w tym czasie nie jest śladem po awarii i nie wolno go wycofać (radio wracało z DATA na SSB).
var modeEntered atomic.Bool

// modeRecoverOnConnect: program padł w trybie – po połączeniu CAT przywróć ustawienia.
func modeRecoverOnConnect() {
	modeMu.Lock()
	defer modeMu.Unlock()
	if modeEntered.Load() {
		return
	}
	c := getConfig()
	if c.Modes.Active != "" && len(c.Modes.Saved) > 0 {
		log.Printf("poprzednio program zakończył się w trybie %s – przywracam ustawienia radia", c.Modes.Active)
		cwPortClose()
		restoreAfterMode(exitSaved(c.Modes.Active, c.Modes.Saved, 0))
		setConfig(func(cc *Config) { cc.Modes.Active, cc.Modes.Saved = "", nil })
		modeExitRestore.Store(false)
	}
}

// ---------- CW: wysyłanie tekstu z czatu przez keyer radia ----------
// KM5<tekst>; (KEYER MEMORY 5, do 50 znaków) + KY05; (CW KEYING: TEXT memory 5 playback). STOP: KY00;
// UWAGA (bezpieczeństwo): w CW NIE wysyłamy TX1; (CAT OM 2306-C, s. 21, TX SET: „CAT TX ON” = nadajnik włączony
// na stałe, w CW to nośna bez kluczowania). Kluczuje wyłącznie keyer radia przez KY; przerwy między znakami i
// kawałkami tekstu wypełnia CW BK-IN DELAY (SD, w „CW conf”) przy BK-IN (BI1). Początek wiadomości chroni
// opcjonalna spacja(-e) na początku pamięci (przerwa bez nośnej).

var reCWText = regexp.MustCompile(`[^A-Z0-9 /?.,=+\-]`)

var cwMu sync.Mutex
var cwUntil time.Time
var cwTimer *time.Timer
var cwActive bool
var cwAbort bool

// cwTail: czas po ostatnim znaku, w którym dekoder jeszcze nie słucha (własny monitor).
var cwTail = 400 * time.Millisecond

// cwTestQuick: w testach skraca czas wiadomości (produkcja = false).
var cwTestQuick bool

var cwMorse = map[rune]string{'A': ".-", 'B': "-...", 'C': "-.-.", 'D': "-..", 'E': ".", 'F': "..-.", 'G': "--.", 'H': "....", 'I': "..", 'J': ".---",
	'K': "-.-", 'L': ".-..", 'M': "--", 'N': "-.", 'O': "---", 'P': ".--.", 'Q': "--.-", 'R': ".-.", 'S': "...", 'T': "-", 'U': "..-", 'V': "...-",
	'W': ".--", 'X': "-..-", 'Y': "-.--", 'Z': "--..", '0': "-----", '1': ".----", '2': "..---", '3': "...--", '4': "....-", '5': ".....",
	'6': "-....", '7': "--...", '8': "---..", '9': "----.", '/': "-..-.", '?': "..--..", '.': ".-.-.-", ',': "--..--", '=': "-...-", '+': ".-.-.", '-': "-....-"}

// cwDuration: czas wiadomości wg PARIS (dit=1, dah=3, przerwa w znaku 1, między znakami 3, między słowami 7).
func cwDuration(text string, wpm int) time.Duration {
	if wpm < 4 {
		wpm = 20
	}
	units := 0
	prevChar := false
	for _, ch := range text {
		if ch == ' ' {
			units += 4 // 3 po znaku + 4 = 7
			prevChar = false
			continue
		}
		code, ok := cwMorse[ch]
		if !ok {
			continue
		}
		if prevChar {
			units += 3
		}
		for i, e := range code {
			if i > 0 {
				units++
			}
			if e == '-' {
				units += 3
			} else {
				units++
			}
		}
		prevChar = true
	}
	return time.Duration(float64(units)*1200/float64(wpm)) * time.Millisecond
}

func cwLatin(s string) string {
	return strings.NewReplacer("Ą", "A", "Ć", "C", "Ę", "E", "Ł", "L", "Ń", "N", "Ó", "O", "Ś", "S", "Ź", "Z", "Ż", "Z").Replace(s)
}

func cwChunks(text string) []string { return cwChunksMax(text, 50, 50) }

// cwChunksMax: kawałki do 50 znaków (KM); first – limit pierwszego (minus spacje na początku), rest – kolejnych.
func cwChunksMax(text string, first, rest int) []string {
	var parts []string
	cur := ""
	max := first
	for _, w := range strings.Fields(text) {
		if len(w) > max {
			w = w[:max]
		}
		next := w
		if cur != "" {
			next = cur + " " + w
		}
		if len(next) > max {
			parts = append(parts, cur)
			max = rest
			cur = w
		} else {
			cur = next
		}
	}
	if cur != "" {
		parts = append(parts, cur)
	}
	return parts
}

// cwLeadSpaces: spacje na początku pierwszej wiadomości (0–3, domyślnie 1).
func cwLeadSpaces() int {
	n := 1
	if v := getConfig().CW.LeadSpaces; v != nil {
		n = *v
	}
	if n < 0 {
		n = 0
	}
	if n > 3 {
		n = 3
	}
	return n
}

// cwMsgDur: czas jednej wiadomości keyera + zapas na opóźnienia CAT/radia.
func cwMsgDur(text string, wpm int) time.Duration {
	if cwTestQuick {
		return 80 * time.Millisecond
	}
	return cwDuration(text, wpm) + 120*time.Millisecond
}

func cwTotalDur(chunks []string, wpm int) time.Duration {
	d := cwTail
	for _, ch := range chunks {
		d += cwMsgDur(ch, wpm)
	}
	return d
}

func waitCatIdle(r Rig, timeout time.Duration) {
	c, ok := r.(*Cat)
	if !ok {
		return
	}
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		c.mu.Lock()
		n := len(c.queue)
		c.mu.Unlock()
		if n == 0 {
			time.Sleep(20 * time.Millisecond)
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func cwAborted() bool {
	cwMu.Lock()
	defer cwMu.Unlock()
	return cwAbort || !cwActive
}

func cwSleep(d time.Duration) bool {
	deadline := time.Now().Add(d)
	for time.Now().Before(deadline) {
		if cwAborted() {
			return false
		}
		sl := time.Until(deadline)
		if sl > 50*time.Millisecond {
			sl = 50 * time.Millisecond
		}
		if sl > 0 {
			time.Sleep(sl)
		}
	}
	return !cwAborted()
}

// cwRig: radio CAT (Cat) – liczy odpowiedzi „?” i odczytuje pamięć KM5; bez tego (radia testowe) KY idzie jednorazowo.
type cwRig interface {
	Rejects() int64
	ReadKM(timeout time.Duration) (string, bool)
}

var (
	cwKYGaps    = []time.Duration{0, 300 * time.Millisecond, 700 * time.Millisecond} // odstęp przed kolejną próbą KY
	cwKYWatch   = 250 * time.Millisecond                                             // tyle czekamy na „?” po KY
	cwReadKM    = 800 * time.Millisecond                                             // czas na odpowiedź radia na KM5;
	errCWReject = errors.New("radio odrzuciło KY")
)

// cwPicky: FTDX101D i FTDX10 – w logach dwóch egzemplarzy FTDX101D radio odpowiada „?” na KY5; po KM5 bez „}”.
// Źródło: japońska instrukcja CAT FTDX101 (FTDX101_CAT_OM_JPN_2308-J.pdf, komenda KM): „※テキストの最後には“｝”を入力してください”
// = na końcu tekstu trzeba wpisać „}” (angielska wersja instrukcji CAT tego nie podaje); też instrukcja obsługi FTDX101D,
// Text Memory, s. 59. FTDX10 ma tę samą pamięć keyera (KM/KY). Zapisujemy tekst z „}” (wariant bez „}” jako zapasowy),
// a zapis sprawdzamy odczytem KM5;.
func cwPicky(drv string) bool { return drv == "ftdx101d" || drv == "ftdx10" }

// cwRetry: radia z ponowieniem KY po „?” i komunikatem błędu: FTDX101D oraz FTDX10 (ta sama pamięć keyera wg CAT).
// FT-710, IC-7300 i reszta – bez zmian (jedno KM5, jedno KY05).
func cwRetry(drv string) bool { return cwPicky(drv) }

func cwTerm(drv string) string {
	if cwPicky(drv) {
		return "}"
	}
	return ""
}

// cwTexts: warianty zapisu pamięci po kolei. FTDX101D i FTDX10: z „}”, potem (zapas) sam tekst. Pozostałe: sam tekst.
func cwTexts(drv, ch string) []string {
	if cwPicky(drv) {
		return []string{ch + "}", ch}
	}
	return []string{ch}
}

// cwRun: kawałki idą jeden po drugim; kolejny startuje zaraz po końcu poprzedniego (przerwę zamyka BK-IN DELAY).
func cwRun(r Rig, chunks []string, wpm int) {
	defer cwStop()
	drv := curDriver().ID()
	cr, _ := r.(cwRig)
	if !cwRetry(drv) {
		cr = nil // pozostałe radia: jak dotąd – jedno KM5, jedno KY05, bez odczytu i ponowień
	}
	for i, ch := range chunks {
		if !cwSendChunk(r, cr, drv, ch, fmt.Sprintf("%d/%d", i+1, len(chunks)), wpm) || !cwSleep(cwMsgDur(ch, wpm)) {
			return
		}
	}
	cwSleep(cwTail)
}

// cwSendChunk: KM5 (zapis pamięci) → KY05 (odtworzenie), warianty z cwTexts, KY z ponowieniem po „?”. Zwraca false
// przy błędzie albo przerwaniu (błąd radia trafia do okna jako toast).
func cwSendChunk(r Rig, cr cwRig, drv, ch, nr string, wpm int) bool {
	for _, txt := range cwTexts(drv, ch) {
		if err := cwStoreKM(r, cr, drv, txt); err != nil {
			log.Printf("CW: kawałek %s KM5: %v", nr, err)
			if cr != nil {
				cwToast("ptt_err", err.Error())
			}
			return false
		}
		if cwAborted() {
			return false
		}
		log.Printf("CW-TX %s: kawałek %s KM5 (%d zn.) → KY05, %d WPM", drv, nr, len(txt), wpm)
		if cwPlay(r, cr) {
			return !cwAborted()
		}
	}
	log.Printf("CW: radio odrzuca nadawanie z pamięci keyera (KM5/KY05, \"?\") – kawałek %s", nr)
	if cr != nil {
		cwToast("cw_err", "")
	}
	return false
}

// cwToast: komunikat dla okna PC (CW nadaje się tylko z PC; telefon i aplikacja nie mają dla niego tekstu).
func cwToast(code, detail string) {
	for _, c := range clients.List() {
		if c.Local {
			c.SendText(toast(code, detail))
		}
	}
}

// cwStoreKM: zapis KM5<txt>; i czekanie, aż radio go przyjmie. FTDX101D: odczyt KM5; powinien oddać ten sam tekst
// (inny – jeden ponowny zapis; dalej inny albo brak odpowiedzi – zapisujemy w dzienniku i idziemy dalej, KY rozstrzygnie).
func cwStoreKM(r Rig, cr cwRig, drv, txt string) error {
	for try := 0; try < 2; try++ {
		if err := r.Set("KM5" + txt + ";"); err != nil {
			return err
		}
		waitCatIdle(r, 400*time.Millisecond)
		// 2.2.0: radio musi zapisać pamięć keyera przed odtworzeniem (FTDX101D: KM5 → KY5, instrukcja CAT 2308-L s. 14/15)
		if !cwTestQuick {
			time.Sleep(cwKMGap(drv))
		}
		if cr == nil || !cwPicky(drv) {
			return nil
		}
		got, ok := cr.ReadKM(cwReadKM)
		log.Printf("CW-KM odczyt: %q (odpowiedź radia: %v)", got, ok)
		if !ok || cwSameKM(got, txt) {
			return nil
		}
		log.Printf("CW-KM: radio ma inny tekst niż zapisany (próba %d/2)", try+1)
	}
	return nil
}

// cwSameKM: odpowiedź KM5 radia vs wysłany tekst – bez spacji i „}”, radio może dopełnić pamięć spacjami.
func cwSameKM(got, sent string) bool {
	n := strings.NewReplacer(" ", "", "}", "")
	return strings.HasPrefix(n.Replace(got), n.Replace(sent))
}

// cwPlay: KY05 z ponowieniem, gdy radio odpowie „?” (zajęte/odrzucone): odstępy cwKYGaps. Radio, które już nadaje,
// uznajemy za przyjęte (drugie KY przerwałoby odtwarzanie). true = przyjęte albo przerwane przez operatora.
func cwPlay(r Rig, cr cwRig) bool {
	for i, gap := range cwKYGaps {
		if !cwSleep(gap) {
			return true
		}
		var n int64
		if cr != nil {
			n = cr.Rejects()
		}
		if err := r.Set("KY05;"); err != nil {
			log.Printf("CW: KY05: %v", err)
			return true
		}
		if cr == nil {
			return true
		}
		if !cwSleep(cwKYWatch) || cr.Rejects() == n || r.State().RadioTX {
			return true
		}
		log.Printf("CW: radio odrzuciło KY05 (?) – próba %d/%d", i+1, len(cwKYGaps))
	}
	return false
}

// cwKMGap: odstęp między zapisem pamięci (KM5) a jej odtworzeniem (KY).
func cwKMGap(drv string) time.Duration {
	if drv == "ftdx101d" || drv == "ftdx10" {
		return 120 * time.Millisecond
	}
	return 40 * time.Millisecond
}

// CWSend: tekst -> keyer radia. Zwraca łączny czas nadawania. Nie używa TX1; (patrz opis wyżej).
func CWSend(text string, wpm int) (time.Duration, error) {
	cf := getConfig()
	if !cf.TX.Enabled {
		return 0, errTXDisabled
	}
	text = cwLatin(strings.ToUpper(strings.TrimSpace(text)))
	text = reCWText.ReplaceAllString(text, "")
	text = strings.Join(strings.Fields(text), " ")
	if text == "" {
		return 0, errors.New("pusty tekst")
	}
	if len(text) > 400 {
		return 0, errors.New("tekst CW za długi (max 400 znaków)")
	}
	lead := cwLeadSpaces()
	lim := curDriver().Caps().CWMax - len(cwTerm(curDriver().ID())) // FT-710/FTDX101D: 50 znaków (KM, w tym „}”), IC-7300: 30 (CI-V 17)
	chunks := cwChunksMax(text, lim-lead, lim)
	if len(chunks) == 0 {
		return 0, errors.New("pusty tekst")
	}
	chunks[0] = strings.Repeat(" ", lead) + chunks[0]
	r := curRig()
	if r == nil {
		return 0, errNoRig
	}
	dtr := cwDTRRadio()
	if dtr {
		if err := cwDTRCheck(); err != nil {
			return 0, err
		}
		chunks = []string{strings.Repeat(" ", lead) + text} // bez podziału na pamięć keyera
	}
	if s := ptt.State(); s.On {
		return 0, errTXBusyPTT
	}
	d := cwTotalDur(chunks, wpm)
	max := time.Duration(cf.TX.MaxSec) * time.Second
	if max > 0 && d > max {
		return 0, fmt.Errorf("tekst za długi: ~%.0f s > limit nadawania %d s", d.Seconds(), cf.TX.MaxSec)
	}
	cwMu.Lock()
	if cwActive {
		cwMu.Unlock()
		return 0, errTXBusyPTT
	}
	cwAbort, cwActive = false, true
	cwUntil = time.Now().Add(d)
	if cwTimer != nil {
		cwTimer.Stop()
	}
	// watchdog: po przewidzianym czasie + zapas zawsze STOP (KY00)
	cwTimer = time.AfterFunc(d+3*time.Second, func() { cwStop() })
	cwMu.Unlock()
	if dtr {
		go cwRunDTR(chunks[0], wpm)
	} else {
		if wpm >= 4 && wpm <= 60 {
			r.Set(fmt.Sprintf("KS%03d;", wpm))
		}
		go cwRun(r, chunks, wpm)
	}
	log.Printf("CW: %q (%d WPM, %d wiadomości, %d spacji na początku, ~%.1f s, bez TX1)", text, wpm, len(chunks), lead, d.Seconds())
	return d, nil
}

func cwStop() {
	defer cwDTROff() // 3.0.2: DTR zawsze puszczony (port CW otwarty tylko na 101D/FTDX10)
	cwMu.Lock()
	left := time.Until(cwUntil)
	wasActive := cwActive && left > 0
	cwAbort = true
	cwActive = false
	cwUntil = time.Time{}
	if cwTimer != nil {
		cwTimer.Stop()
		cwTimer = nil
	}
	cwMu.Unlock()
	if r := curRig(); r != nil && !cwDTRRadio() {
		if curDriver().Supports("KY00;") {
			r.Set("KY00;") // KY CW KEYING P2=0 STOP (CAT OM s. 14); IC-7300: 17 FF (s. 19-13)
		} else if wasActive {
			// FTDX101D: KY nie ma STOP (2308-L s. 16) – przerwanie: BI0 (break-in OFF, radio przestaje nadawać),
			// po czasie, w którym keyer skończyłby tekst, BI1. DO SPRAWDZENIA NA RADIU.
			r.Set("BI0;")
			time.AfterFunc(left+time.Second, func() {
				if r := curRig(); r != nil && !cwSending() {
					r.Set("BI1;")
				}
			})
		}
	}
}

func cwSending() bool {
	cwMu.Lock()
	defer cwMu.Unlock()
	return time.Now().Before(cwUntil) && cwActive
}

// ---------- FT8: powiązania z resztą programu ----------

func setupFT8() {
	ft8e.freq = func() uint32 { return rigState().FA }
	ft8e.bcast = func(v any) { clients.Broadcast(jsonMsg(v)) }
	ft8e.logQSO = func(q QSO) {
		q2, err := logbook.Add(q)
		if err == nil {
			clients.Broadcast(jsonMsg(map[string]any{"type": "logAdded", "qso": q2}))
		}
	}
	ft8e.rigOK = func() (bool, string) {
		cf := getConfig()
		if !cf.TX.Enabled {
			return false, "nadawanie wyłączone (Ustawienia → Nadawanie)"
		}
		if !cf.FT8.AutoTX {
			return false, "automatyczne nadawanie FT8 wyłączone"
		}
		if audio.Host() == nil {
			return false, "brak okna audio na komputerze"
		}
		if !ntpOK.Load() {
			return false, "brak synchronizacji czasu (NTP)"
		}
		st := rigState()
		if st.Src == "none" {
			return false, "brak połączenia z radiem"
		}
		if st.Src == "cat" {
			if st.MD != "C" && st.MD != "8" {
				return false, "radio nie jest w trybie DATA (FT8 conf)"
			}
			if v, ok := st.X["EX010414"]; ok && v != "EX0104141" {
				return false, "DATA MOD SOURCE ≠ USB (FT8 conf)"
			}
			if st.HiSWR {
				return false, "radio zgłasza wysokie SWR"
			}
		}
		return true, ""
	}
	ft8e.sendTx = func(slot int64, pcm []byte) error {
		h := audio.Host()
		if h == nil {
			return errors.New("brak hosta audio")
		}
		if err := ptt.Press("keyer", "keyer"); err != nil {
			return err
		}
		if !h.SendCtl(pcm) {
			ptt.Release("keyer", "FT8: host nie odebrał sygnału")
			return errors.New("okno audio nie odebrało sygnału FT8")
		}
		return nil
	}
	if c := getConfig(); c.Modes.Active != "" && len(c.Modes.Saved) == 0 {
		setConfig(func(cc *Config) { cc.Modes.Active = "" })
	}
	go ft8e.txLoop()
	go ntpLoop()
	onCatConnected = modeRecoverOnConnect
}

// ---------- CW: ciągłe dekodowanie odbioru (tryb CW) ----------

var cwRx struct {
	sync.Mutex
	dec   *cw.Decoder
	on    bool
	last  time.Time
	txt   string // tekst do dziennika CW-DEC (zbierany do końca słowa / 5 s)
	logAt time.Time
}

// cwSetWeak: tryb słabych sygnałów dekodera CW (zapis w konfiguracji, działa od razu).
func cwSetWeak(on bool) {
	setConfig(func(c *Config) { c.CW.Weak = on })
	cwRx.Lock()
	if cwRx.dec != nil {
		cwRx.dec.Weak = on
	}
	cwRx.Unlock()
	log.Printf("CW-DEC tryb słabych sygnałów: %v", on)
}

func cwRxStart() {
	cwRx.Lock()
	cwRx.dec = cw.New(16000)
	cwRx.dec.Weak = getConfig().CW.Weak
	cwRx.on = true
	cwRx.Unlock()
}

func cwRxStop() { cwRx.Lock(); cwRx.on = false; cwRx.Unlock() }

func cwRxPush(pcm []int16) {
	cwRx.Lock()
	if !cwRx.on || cwRx.dec == nil {
		cwRx.Unlock()
		return
	}
	if cwSending() { // własne nadawanie (monitor) nie trafia do dekodera
		cwRx.Unlock()
		return
	}
	f := make([]float32, len(pcm))
	for i, v := range pcm {
		f[i] = float32(v) / 32768
	}
	txt := cwRx.dec.Push(f)
	wpm, tone := cwRx.dec.WPM(), cwRx.dec.Tone()
	for _, e := range cwRx.dec.Events() {
		log.Printf("CW-DEC %s", e)
	}
	cwRx.txt += txt
	if cwRx.txt != "" && (strings.Contains(txt, " ") || time.Since(cwRx.logAt) > 5*time.Second) {
		log.Printf("CW-DEC tekst %q ton %.0f Hz %d WPM SNR %.1f dB", strings.TrimSpace(cwRx.txt), tone, wpm, cwRx.dec.SNR())
		cwRx.txt, cwRx.logAt = "", time.Now()
	}
	send := txt != "" || time.Since(cwRx.last) > 2*time.Second
	if send {
		cwRx.last = time.Now()
	}
	cwRx.Unlock()
	if send {
		clients.Broadcast(jsonMsg(map[string]any{"type": "cwRx", "text": txt, "wpm": wpm, "tone": int(tone)}))
	}
}
