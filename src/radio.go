// SPDX-License-Identifier: GPL-3.0-only
//
// sTRXdr – warstwa radia. Cały program (okno, moduły, zabezpieczenia) mówi jednym „kanonicznym”
// dialektem: komendami CAT FT-710 (FT-710 CAT Operation Reference Manual 2306-C), jak s710dr.
// Sterownik (Driver) tłumaczy je na protokół wybranego radia i odpowiedzi radia z powrotem:
//   - FT-710:   1:1 (drv_ft710.go)
//   - FTDX101D: Yaesu CAT z różnicami (drv_ftdx101.go, FTDX101MP/D CAT Operation Reference Manual 2308-L)
//   - IC-7300:  ramki CI-V (drv_ic7300.go, IC-7300 Full Manual, rozdz. 19 „CONTROL COMMAND”)
//
// Funkcji, których radio nie ma, sterownik nie wysyła (Supports=false), a okno je ukrywa (Caps).
// Każda komenda i jej źródło (strona instrukcji) jest w docs/MAPA-FUNKCJI.md.
package main

import (
	"errors"
	"log"
	"maps"
	"strings"
	"sync"
	"time"
)

// errUnsupported: radio nie ma tej funkcji – komenda jest pomijana (nie trafia do radia).
var errUnsupported = errors.New("funkcja niedostępna w tym radiu")

// Caps: możliwości radia (do ukrywania elementów okna i ograniczeń zakresów).
type Caps struct {
	ID         string          `json:"id"`
	Model      string          `json:"model"`
	Proto      string          `json:"proto"` // yaesu | civ
	MaxW       int             `json:"maxW"`
	MinW       int             `json:"minW"`
	Baud       int             `json:"baud"`
	StopBits   int             `json:"stopBits"`
	Bauds      []int           `json:"bauds"`
	Has        map[string]bool `json:"has"`
	SSBW       []int           `json:"ssbw"` // indeks szerokości (SH) → Hz, 0 = domyślna
	CWW        []int           `json:"cww"`
	Att        []string        `json:"att"` // etykiety RA0..RAn
	Pre        []string        `json:"pre"` // etykiety PA0..PAn
	AGC        []int           `json:"agc"` // dozwolone GT0x
	Modes      string          `json:"modes"`
	Scope      string          `json:"scope"` // ft4222 | civ | "" (brak widma wbudowanego po USB)
	IFOut      string          `json:"ifOut"` // opis wyjścia IF (gdy jest)
	IFHz       int             `json:"ifHz"`  // 2.2.4: IF OUT MAIN w Hz z oficjalnej instrukcji (0 = brak/nieznana → bez auto-przełączenia SDR na IF)
	RFOut      string          `json:"rfOut"` // opis wyjścia RX OUT (gdy jest)
	CWMax      int             `json:"cwMax"` // max znaków w jednej komendzie tekstu CW
	DefaultRTS bool            `json:"-"`     // FTDX101D: fabryczne CAT RTS ON w radiu wymaga aktywnego RTS
	IDs        []string        `json:"-"`     // odpowiedź ID; (oczekiwana) – diagnostyka niezgodności modelu
	USBVID     string          `json:"-"`
	USBPIDs    []string        `json:"-"`
	Notes      []string        `json:"notes"`
}

// Driver: tłumaczenie kanonicznych komend ↔ protokół radia.
type Driver interface {
	ID() string
	Caps() Caps
	// Supports: czy kanoniczna komenda (z „;”) ma odpowiednik w tym radiu.
	Supports(cmd string) bool
	// Encode: kanoniczna komenda → bajty do portu. errUnsupported = pominąć.
	Encode(cmd string) ([]byte, error)
	// Decode: bajty z portu → kanoniczne odpowiedzi (bez „;”) przez emit.
	Decode(in []byte, emit func(string))
	// Reset: nowe połączenie (czyści bufor i stan tłumaczenia).
	Reset()
	// Init: surowe bajty wysyłane zaraz po połączeniu (np. włączenie widma CI-V), nil = nic.
	Init() []byte
}

var (
	drvMu  sync.Mutex
	drvCur Driver
)

// hamlib: 2.2.1 (E8) „Inne radio (Hamlib)”, drv_hamlib.go; 2.2.2: FTDX10, FTDX3000, IC-7300MK2, IC-7610; 3.1.0: FT-891 (3.2.0: bez „beta”)
var radioIDs = []string{"ft710", "ftdx101d", "ftdx10", "ftdx3000", "ft891", "ic7300", "ic7300mk2", "ic7610", "hamlib"}

// newRadio: profile dodane w 2.2.2/3.1.0 (do 3.2.0 jako beta) – przy wyborze dostają domyślny adres CI-V.
func newRadio(id string) bool {
	switch id {
	case "ftdx10", "ftdx3000", "ft891", "ic7300mk2", "ic7610":
		return true
	}
	return false
}

// yaesuProfs: radia Yaesu obsługiwane sterownikiem drv_ftdx101.go (profil różnic).
var yaesuProfs = map[string]*yaesuProf{"ftdx101d": prof101, "ftdx10": prof10, "ftdx3000": prof3000, "ft891": prof891}

// isCIV: radio Icom (CI-V) – wspólne zasady IC-7300 (PROC/COMP, pasmo PSK) dla IC-7300MK2 i IC-7610.
func isCIV(d Driver) bool { return d != nil && d.Caps().Proto == "civ" }

// civDefault: domyślny adres CI-V modelu (0 = nie Icom).
func civDefault(id string) int {
	if p := icProfs[id]; p != nil {
		return int(p.addr)
	}
	return 0
}

// ssSpanSDR: radio z ustawieniem SPAN ekranu (SS05/SS06) bez danych widma po USB – belka SPAN i szerokość widma SDR z radia.
func ssSpanSDR(id string) bool { return id == "ftdx101d" || id == "ftdx10" }

func newDriver(id string) Driver {
	if p := yaesuProfs[id]; p != nil {
		return newYaesu(p)
	}
	if p := icProfs[id]; p != nil {
		return newIcom(p, byte(getConfig().Radio.CIVAddr))
	}
	switch id {
	case "hamlib":
		return &hamlibDrv{}
	default:
		return &ft710Drv{}
	}
}

// capsOf: możliwości radia bez sięgania do ustawień (bezpieczne pod blokadą konfiguracji).
func capsOf(id string) Caps {
	c := capsOfDrv(id)
	if rigClockModels[c.ID] { // 3.0.3: przycisk „Ustaw zegar radia” tylko przy DT w instrukcji CAT
		h := maps.Clone(c.Has)
		if h == nil {
			h = map[string]bool{}
		}
		h["clock"] = true
		c.Has = h
	}
	return c
}

func capsOfDrv(id string) Caps {
	if p := yaesuProfs[id]; p != nil {
		return (&ftdx101Drv{p: p}).Caps()
	}
	if p := icProfs[id]; p != nil {
		return (&ic7300Drv{p: p}).Caps()
	}
	switch id {
	case "hamlib":
		return (&hamlibDrv{}).Caps()
	}
	return (&ft710Drv{}).Caps()
}

func validRadio(id string) bool {
	for _, r := range radioIDs {
		if r == id {
			return true
		}
	}
	return false
}

// curDriver: sterownik wybranego radia (Ustawienia → Radio; zmiana bez reinstalacji).
func curDriver() Driver {
	drvMu.Lock()
	defer drvMu.Unlock()
	id := getConfig().Radio.Model
	if !validRadio(id) {
		id = "ft710"
	}
	if drvCur == nil || drvCur.ID() != id {
		drvCur = newDriver(id)
	}
	return drvCur
}

// resetDriver: po zmianie radia/adresu CI-V – następne curDriver() tworzy nowy sterownik.
func resetDriver() { drvMu.Lock(); drvCur = nil; drvMu.Unlock() }

// filterSupported: tylko komendy, które radio obsługuje.
func filterSupported(d Driver, cmds []string) []string {
	out := cmds[:0:0]
	for _, c := range cmds {
		if d.Supports(c) {
			out = append(out, c)
		}
	}
	return out
}

// pomocnicze: rozbiór kanonicznej komendy
func cmdBody(cmd string) string { return strings.TrimSuffix(cmd, ";") }

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// ---------- przeliczenia skal mierników (kanoniczna skala = FT-710, 0–255) ----------

// interp: odcinkowo liniowa interpolacja po punktach (x rosnące).
func interp(x float64, pts [][2]float64) float64 {
	if x <= pts[0][0] {
		return pts[0][1]
	}
	for i := 1; i < len(pts); i++ {
		if x <= pts[i][0] {
			a, b := pts[i-1], pts[i]
			return a[1] + (x-a[0])*(b[1]-a[1])/(b[0]-a[0])
		}
	}
	return pts[len(pts)-1][1]
}

func clamp255(v float64) int {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return int(v + 0.5)
}

// CTCSS: Table 1 instrukcji CAT FT-710/FTDX101 (CN 000–049).
var ctcssTones = []int{670, 693, 719, 744, 770, 797, 825, 854, 885, 915, 948, 974, 1000, 1035, 1072, 1109, 1148, 1188, 1230, 1273,
	1318, 1365, 1413, 1462, 1514, 1567, 1598, 1622, 1655, 1679, 1713, 1738, 1773, 1799, 1835, 1862, 1899, 1928, 1966, 1995,
	2035, 2065, 2107, 2181, 2257, 2291, 2336, 2418, 2503, 2541}

// curDrv: sterownik bieżącego połączenia (albo z ustawień, gdy brak połączenia).
func (c *Cat) curDrv() Driver {
	c.mu.Lock()
	d := c.drv
	c.mu.Unlock()
	if d == nil {
		d = curDriver()
	}
	return d
}

// prBlocked: 2.0.0 (jak s710dr 2.0.3): PR z modułów i przywracania nie jest wysyłane do transceiverów Yaesu
// (PROC w FT8/PSK31/SSTV = PL001). IC-7300 jak w 1.0.6-beta: PR01 = COMP OFF (CI-V 16 44 00).
func prBlocked() bool { return !isCIV(curDriver()) }

// normalizeRadio: poprawne wartości ustawień radia (wywoływane z normalizeConfig).
func normalizeRadio(c *Config) {
	r := &c.Radio
	if !validRadio(r.Model) {
		r.Model = "ft710"
	}
	if r.CIVAddr < 0x02 || r.CIVAddr > 0xDF {
		r.CIVAddr = 0x94
		if a := civDefault(r.Model); a != 0 {
			r.CIVAddr = a
		}
	}
	switch r.Scope {
	case "builtin", "sdr", "sweep", "none", "acc":
	default:
		r.Scope = "builtin"
	}
	r.Acc.norm()
	if r.Scope == "acc" && !accModel(r.Model) {
		r.Scope = "builtin"
	}
	if r.Scope == "builtin" && capsOf(r.Model).Scope == "" {
		r.Scope = "none" // FTDX101D nie ma widma przez USB; sweep przestraja radio, więc nigdy nie jest domyślny
	}
	if r.Scope == "sweep" && !r.SweepOK {
		r.Scope = "none" // 1.0.2: zapis z 1.0.0/1.0.1 (sweep ustawiany automatycznie) – VFO „uciekało” w prawo
	}
	s := &r.SDR
	if s.Host == "" {
		s.Host = "127.0.0.1"
	}
	if s.Port <= 0 || s.Port > 65535 {
		s.Port = 1234
	}
	if s.Feed != "if" {
		s.Feed = "rf"
	}
	if s.IFHz <= 0 {
		s.IFHz = 9005000
	}
	if s.Rate < 225001 || s.Rate > 3200000 {
		s.Rate = 2048000
	}
	if s.Span < 5000 || s.Span > 1000000 {
		s.Span = 100000
	}
	if s.Direct < 0 || s.Direct > 2 {
		s.Direct = 0
	}
	if s.OffsetHz < -1000000 || s.OffsetHz > 1000000 {
		s.OffsetHz = 0
	}
	if s.PPM < -200 || s.PPM > 200 {
		s.PPM = 0
	}
	h := &r.Hamlib // 2.2.1 (E8)
	if h.Mode != "external" {
		h.Mode = "local"
	}
	if h.Host == "" {
		h.Host = "127.0.0.1"
	}
	if h.TCPPort <= 0 || h.TCPPort > 65535 {
		h.TCPPort = 4532
	}
	if h.Model < 0 {
		h.Model = 0
	}
	if h.Baud < 0 || h.Baud > 1000000 {
		h.Baud = 0
	}
	h.Port, h.Dir = strings.TrimSpace(h.Port), strings.TrimSpace(h.Dir)
	h.PTT, h.PTTPort = hamlibPTTNorm(h.PTT), strings.TrimSpace(h.PTTPort)
	if r.SweepSpan < 10000 || r.SweepSpan > 500000 {
		r.SweepSpan = 50000
	}
	if r.SweepStep < 100 || r.SweepStep > 10000 {
		r.SweepStep = 1000
	}
	r.Sweep.norm()
}

// switchRadio: zmiana radia – zapisuje konfiguracje modułów bieżącego radia i wczytuje konfiguracje nowego.
func switchRadio(c *Config, id string) {
	if !validRadio(id) || id == c.Radio.Model {
		return
	}
	if c.ModesBy == nil {
		c.ModesBy = map[string]*ModeConfs{}
	}
	c.ModesBy[c.Radio.Model] = &ModeConfs{CWConf: c.Modes.CWConf, FT8Conf: c.Modes.FT8Conf, SSTVConf: c.Modes.SSTVConf, PSKConf: c.Modes.PSKConf}
	n := c.ModesBy[id]
	if n == nil {
		n = &ModeConfs{}
	}
	c.Modes.CWConf, c.Modes.FT8Conf, c.Modes.SSTVConf, c.Modes.PSKConf = n.CWConf, n.FT8Conf, n.SSTVConf, n.PSKConf
	c.Modes.Active, c.Modes.Saved = "", nil
	if a := civDefault(id); a != 0 && newRadio(id) && (civDefault(c.Radio.Model) == 0 || c.Radio.CIVAddr == civDefault(c.Radio.Model)) {
		c.Radio.CIVAddr = a // 2.2.2: IC-7300MK2 B6h, IC-7610 98h (adres ustawiony ręcznie zostaje)
	}
	c.Radio.Model = id
	rxSub.Store(false) // 2.0.0: po zmianie radia zawsze MAIN
	caps := capsOf(id)
	c.CAT.Baud, c.CAT.StopBits = caps.Baud, caps.StopBits
	c.CAT.RTS = caps.DefaultRTS // FTDX101D: RTS ON (Enhanced); FT-710/IC-7300: bez zmian (false)
	c.CAT.Port = ""             // inny kabel USB – automatyczny wybór portu
	if c.Radio.Scope == "acc" && !accModel(id) {
		c.Radio.Scope = "builtin"
	}
	if caps.Scope == "" && c.Radio.Scope == "builtin" {
		c.Radio.Scope = "none"
	}
	if caps.Scope != "" && c.Radio.Scope == "none" { // 2.0.0 (t536): radio z widmem po USB – domyślnie widmo z radia
		c.Radio.Scope = "builtin"
	}
	if caps.IFHz > 0 { // 2.0.0/2.2.4: radio z udokumentowanym IF OUT (101D: MAIN 9 005 000 Hz) – SDR domyślnie na IF
		c.Radio.SDR.Feed, c.Radio.SDR.IFHz = "if", caps.IFHz
	}
}

// applyRadioCfg: zapis ustawień radia; przy zmianie modelu/adresu/prędkości – ponowne połączenie CAT i nowe źródło widma.
func applyRadioCfg(h *Hub, n RadioConf) {
	old := getConfig()
	cf := setConfig(func(cc *Config) {
		switchRadio(cc, n.Model)
		m, sw := cc.Radio.Model, cc.Radio.Sweep
		cc.Radio = n
		cc.Radio.Sweep = sw // 3.0.3: ustawienia sweepu z okienka nad widmem, nie z formularza
		cc.Radio.Model = m
		cc.RadioAsk = false
		cc.Radio.SweepOK = n.Scope == "sweep" // sweep tylko po wyborze użytkownika (Zapisz z wybranym „Sweep S-metrem”)
	})
	resetDriver()
	changed := old.Radio.Model != cf.Radio.Model || old.Radio.CIVAddr != cf.Radio.CIVAddr ||
		old.Radio.VCTuneSet != cf.Radio.VCTuneSet || old.Radio.VCTuneMain != cf.Radio.VCTuneMain || old.Radio.VCTuneSub != cf.Radio.VCTuneSub ||
		(cf.Radio.Model == "hamlib" && old.Radio.Hamlib != cf.Radio.Hamlib) // 2.2.1 (E8): ustawienia Hamlib liczą się tylko w profilu Hamlib
	if changed && cat.isOpen() {
		go func() {
			cat.Disconnect()
			time.Sleep(300 * time.Millisecond)
			if p, err := catConnectSaved("zmiana radia"); err != nil {
				log.Printf("CAT po zmianie radia (%s): %v", p, err)
			}
		}()
	}
	if h != nil && (changed || old.RadioAsk || old.Radio.Scope != cf.Radio.Scope || old.Radio.SDR != cf.Radio.SDR || old.Radio.Acc != cf.Radio.Acc ||
		old.Radio.SweepSpan != cf.Radio.SweepSpan || old.Radio.SweepStep != cf.Radio.SweepStep) {
		// Zmiana radia/widma wychodzi z DEMO (w 1.0.0-beta źródło DEMO zostawało i nie dawało się wyłączyć).
		if h.SourceName() != "replay" {
			go h.StartSource(scopeSource())
		}
	}
	log.Printf("radio: %s, widmo %s", cf.Radio.Model, cf.Radio.Scope)
}

// radioPublic: ustawienia radia + możliwości (Caps) dla okna; lista transceiverów do wyboru.
func radioPublic(c Config) map[string]any {
	list := []map[string]any{}
	for _, id := range radioIDs {
		k := capsOf(id)
		list = append(list, map[string]any{"id": id, "model": k.Model, "scope": k.Scope, "civ": civDefault(id), "proto": k.Proto, "ifHz": k.IFHz})
	}
	return map[string]any{"conf": c.Radio, "caps": capsOf(c.Radio.Model), "list": list, "imported": c.Imported != "", "rxSub": rxSub.Load() && subModel(c.Radio.Model)}
}
