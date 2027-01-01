// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Config: ustawienia zapisywane w sTRXdr.json obok exe.
type Config struct {
	Cluster struct {
		Telnet   bool     `json:"telnet"`
		Node     string   `json:"node"`  // host:port węzła telnet
		Nodes    []string `json:"nodes"` // lista do wyboru (można dopisać własne)
		Host     string   `json:"host,omitempty"`
		Port     int      `json:"port,omitempty"`
		Call     string   `json:"call"`
		DXSummit bool     `json:"dxsummit"`
		HamQTH   bool     `json:"hamqth"`
		Spothole bool     `json:"spothole"`
		MaxAge   int      `json:"maxAgeMin"`
	} `json:"cluster"`
	CAT CATConf `json:"cat"`
	TX  struct {
		Enabled bool `json:"enabled"` // nadawanie z programu: domyślnie WYŁ, włączenie wymaga potwierdzenia
		MaxSec  int  `json:"maxSec"`  // limit czasu jednego nadawania (s)
		// ochrona SWR: przerwij nadawanie z programu, gdy SWR > limit (1.5–9.9, domyślnie 4.0)
		SWRLimit float64 `json:"swrLimit"`
	} `json:"tx"`
	Remote struct {
		Enabled  bool   `json:"enabled"` // dostęp zdalny (Tailscale serve / LAN) – wymaga PIN
		PinHash  string `json:"pinHash,omitempty"`
		PinSalt  string `json:"pinSalt,omitempty"`
		AllowTX  bool   `json:"allowTx"` // osobna zgoda na nadawanie z telefonu
		LAN      bool   `json:"lan"`     // dodatkowo nasłuch na wszystkich interfejsach (HTTP)
		LANPort  int    `json:"lanPort"`
		AudioU8  bool   `json:"audioU8"` // domyślny kodek dla zdalnych: μ-law 8 kHz (64 kb/s); telefon może w hello wybrać ADPCM 8 kHz (32 kb/s)
		Sessions []sess `json:"sessions,omitempty"`
		// 2.0.0 (S54EE): X-Forwarded-For tylko od zaufanych proxy (domyślnie brak = ignoruj)
		TrustedProxies []string `json:"trustedProxies,omitempty"`
		SessionDays    int      `json:"sessionDays"`         // ważność sesji zdalnej (1–365 dni, domyślnie 30)
		Mode           string   `json:"mode,omitempty"`      // "" / server = przy radiu, client = zdalny sTRXdr
		ServerURL      string   `json:"serverUrl,omitempty"` // adres serwera dla trybu client
	} `json:"remote"`
	Net struct {
		Offline bool `json:"offline"` // 2.0.0: brak połączeń z internetem (klaster, QRZ, HamQTH, NTP)
	} `json:"net"`
	UI json.RawMessage `json:"ui,omitempty"` // ustawienia okna (paleta, peak, audio, …)
	// v1.0
	Station struct {
		Call     string `json:"call"`
		Grid     string `json:"grid"`
		Name     string `json:"name"`
		QTH      string `json:"qth,omitempty"` // 1.0.9: miejscowość (asystent QSO CW)
		Rig      string `json:"rig,omitempty"` // 2.0.0: asystent QSO CW (RIG/ANT/PWR/WX)
		Ant      string `json:"ant,omitempty"`
		Pwr      string `json:"pwr,omitempty"`
		WX       string `json:"wx,omitempty"`
		WXAuto   bool   `json:"wxAuto,omitempty"`   // 3.6: pogoda sama z lokatora (weather.go)
		StormOff bool   `json:"stormOff,omitempty"` // wyłączone ostrzeżenie o burzy (storm.go)
	} `json:"station"`
	Lookup struct {
		QRZUser    string `json:"qrzUser"`
		QRZPass    string `json:"qrzPass,omitempty"`
		HamQTHUser string `json:"hamqthUser"`
		HamQTHPass string `json:"hamqthPass,omitempty"`
		QRZLogKey  string `json:"qrzLogKey,omitempty"`
		QRZAuto    int64  `json:"qrzAuto,omitempty"`   // 3.6: łączności od tej chwili (ms) wysyłaj na QRZ same; 0 = wył. (qrzlog.go)
		QRZNoTest  bool   `json:"qrzNoTest,omitempty"` // łączności z zawodów nie wysyłaj na QRZ samych (przycisk Eksport wysyła)
	} `json:"lookup"`
	LogSend LogSend    `json:"logSend"` // wysyłanie logu do LoTW, eQSL i Club Log (logsend.go)
	QMB     [5]QMBSlot `json:"qmb"`
	Modes   struct {
		CWConf   map[string]string `json:"cwConf,omitempty"`   // ustawienia radia w trybie CW (edytowalne)
		FT8Conf  map[string]string `json:"ft8Conf,omitempty"`  // ustawienia radia w trybie FT8 (edytowalne)
		SSTVConf map[string]string `json:"sstvConf,omitempty"` // ustawienia radia w trybie SSTV (edytowalne)
		PSKConf  map[string]string `json:"pskConf,omitempty"`  // 2.0.0: ustawienia radia w trybie PSK31
		Active   string            `json:"active,omitempty"`   // cw / ft8 – gdy program padł w trybie, przywróć przy starcie
		Saved    map[string]string `json:"saved,omitempty"`    // ustawienia radia sprzed wejścia w tryb
	} `json:"modes"`
	Rotor   RotorConf   `json:"rotor"`   // rotor przez rotctld (rotor.go)
	CatSrv  CatSrvConf  `json:"catSrv"`  // 3.2.0: serwer CAT (catsrv.go)
	HRD     CatSrvConf  `json:"hrd"`     // port dla HRD Logbook (hrdsrv.go)
	Winlink WinlinkConf `json:"winlink"` // 2.2.0: Winlink (Pat + ardopcf, pobierane na żądanie)
	SSTV    struct {
		LastMode string `json:"lastMode,omitempty"` // tryb ostatnio odebranego obrazu (domyślny do nadawania)
		Overlay  bool   `json:"overlay"`            // nakładka znaku na nadawany obraz
	} `json:"sstv"`
	FT8 struct {
		TxHz     int  `json:"txHz"`
		AutoSeq  bool `json:"autoSeq"`
		AutoLog  bool `json:"autoLog"`
		Presence int  `json:"presence"` // 3.0.3 (t992u): watchdog obecności operatora (min, domyślnie 6)
		AutoTX   bool `json:"autoTx"`   // automatyczne nadawanie w FT8 (gdy radio spełnia warunki)
		Power    int  `json:"power"`
		Slot     int  `json:"slot"`               // 0 parzysty, 1 nieparzysty, -1 auto
		ReturnCQ bool `json:"returnCq,omitempty"` // 2.0.1: po zakończonym QSO wróć do CQ (domyślnie wył.)
	} `json:"ft8"`
	CW struct {
		WPM        int    `json:"wpm"`
		Hints      bool   `json:"hints"`
		Abbr       bool   `json:"abbr"`
		Match      bool   `json:"match"`                // dopasuj prędkość do korespondenta
		LeadSpaces *int   `json:"leadSpaces,omitempty"` // spacje na początku wiadomości CW (0–3); brak = 1
		PlanQRG    bool   `json:"planQRG"`              // 2.2.0: wejście w moduł CW przestraja na QRG z bandplanu (domyślnie nie)
		Weak       bool   `json:"weak"`                 // 2.2.0: dekoder CW – tryb słabych sygnałów
		Port       string `json:"port,omitempty"`       // 3.0.2: FTDX101D/FTDX10 – port CW (Standard COM Port) do kluczowania DTR
	} `json:"cw"`
	Contest struct {
		ID     string `json:"id"`
		Exch   string `json:"exch"` // moja wymiana (np. strefa 15, numer, kod)
		Serial int    `json:"serial"`
		Cat    string `json:"cat"` // kategoria Cabrillo (SINGLE-OP ALL HIGH …)
	} `json:"contest"`
	FirstRunDone bool `json:"firstRunDone"`
	// 2.0.0: jednorazowa migracja ustawień do 2.0 i otwarcie Ustawienia → Radio przy pierwszym uruchomieniu
	V2        bool `json:"v2"`
	OpenRadio bool `json:"openRadio"`
	// nowa instalacja: radio jeszcze niewybrane (pickradio.go); w istniejących ustawieniach brak pola = wybrane
	RadioAsk bool `json:"radioAsk,omitempty"`
	// sTRXdr: wybrane radio i źródło widma
	Radio RadioConf `json:"radio"`
	// konfiguracje modułów (FT8/PSK31/SSTV/CW) osobno dla każdego radia; bieżące są w Modes.*Conf
	ModesBy  map[string]*ModeConfs `json:"modesBy,omitempty"`
	UIImport string                `json:"uiImport,omitempty"` // 2.0.0: znacznik przeniesienia ustawień okna z s710dr (okno nadpisuje localStorage raz)
	Imported string                `json:"imported,omitempty"` // ścieżka pliku s710dr zaimportowanego przy 1. starcie
	Stats    StatsConf             `json:"stats"`              // 3.0.5: anonimowe statystyki (stats.go)
	RigProfs []RigProfile          `json:"rigProfs,omitempty"` // 3.2.0: profile radiostacji (rigprof.go)
	RigProf  string                `json:"rigProf,omitempty"`  // nazwa profilu w użyciu
	Pskr     PskrConf              `json:"pskr"`               // 3.2.0: PSK Reporter / RBN – kto mnie słyszy (pskr.go)
	Watch    []string              `json:"watch,omitempty"`    // 3.3.0: lista znaków do powiadomień (watch.go)
	WatchN   map[string]string     `json:"watchN,omitempty"`   // 3.6: komentarze do znaków z listy
	Hunt     HuntConf              `json:"hunt,omitzero"`      // 3.6: polowanie na kraje DXCC (hunt.go)
	Thanks   string                `json:"thanks,omitempty"`   // 3.3.0: wersja, w której odpowiedziano w oknie powitalnym (thanks.go)
}

// CATConf: port i parametry połączenia CAT (też w profilu radiostacji, rigprof.go).
type CATConf struct {
	Port        string `json:"port"`
	Baud        int    `json:"baud"`
	StopBits    int    `json:"stopBits"`
	RTS         bool   `json:"rts"` // FT-710/IC-7300 domyślnie WYŁ; FTDX101D (Enhanced) domyślnie WŁ; DTR zawsze WYŁ
	AutoConnect bool   `json:"autoConnect"`
}

// StatsConf: 3.0.5 – anonimowe statystyki; wartość zerowa = włączone (domyślnie).
type StatsConf struct {
	Off  bool   `json:"off,omitempty"`  // użytkownik wyłączył w zakładce Wersja
	ID   string `json:"id,omitempty"`   // losowy ID instalacji (nie wynika z niczego na komputerze)
	Last int64  `json:"last,omitempty"` // ostatnia udana wysyłka (unix)
	Err  string `json:"err,omitempty"`  // "crash" = poprzednie uruchomienie skończyło się awarią; czyszczone po wysyłce
	ErrV string `json:"errv,omitempty"` // wersja programu, która padła (przy wysyłce może już działać nowsza)
	Seen bool   `json:"seen,omitempty"` // jednorazowa informacja o statystykach została pokazana
	Fix  string `json:"fix,omitempty"`  // wersja z poprawkami, na której pobranie użytkownik się zgodził (fixhit.go)
}

// ModeConfs: zestaw konfiguracji modułów jednego radia.
type ModeConfs struct {
	CWConf   map[string]string `json:"cwConf,omitempty"`
	FT8Conf  map[string]string `json:"ft8Conf,omitempty"`
	SSTVConf map[string]string `json:"sstvConf,omitempty"`
	PSKConf  map[string]string `json:"pskConf,omitempty"`
}

// RadioConf: model radia, CI-V, widmo (wbudowane / zewnętrzny SDR / sweep S-metrem / brak).
type RadioConf struct {
	Model      string     `json:"model"`               // ft710 | ftdx101d | ic7300
	InstStamp  string     `json:"instStamp,omitempty"` // znacznik wyboru radia w instalatorze (stosowany raz)
	CIVAddr    int        `json:"civAddr"`             // IC-7300: adres CI-V (domyślnie 0x94 = 148)
	Scope      string     `json:"scope"`               // builtin | sdr | acc | sweep | none
	Acc        AccConf    `json:"acc"`                 // płytka na gnieździe ACC (accscope.go), Scope == "acc"
	VCTuneSet  bool       `json:"vcTuneSet"`
	VCTuneMain bool       `json:"vcTuneMain"`
	VCTuneSub  bool       `json:"vcTuneSub"`
	SDR        SDRConf    `json:"sdr"`
	SweepSpan  int        `json:"sweepSpan"` // Hz (sweep S-metrem)
	SweepStep  int        `json:"sweepStep"` // Hz (do 3.0.2; od 3.0.3 krok w Sweep)
	Sweep      SweepConf  `json:"sweepUI"`   // 3.0.3: okienko sweepu nad widmem (sweep.go)
	Hamlib     HamlibConf `json:"hamlib"`    // 2.2.1 (E8): profil „Inne radio (Hamlib)” (drv_hamlib.go)
	SweepOK    bool       `json:"-"`         // 1.0.4: sweep przestraja VFO radia – tylko na czas bieżącej sesji po świadomym wyborze; po restarcie zawsze wyłączony (dziennik testera: VFO A „uciekało” z SweepSource.Run)
}

// HamlibConf: 2.2.1 (E8) – rigctld dla profilu „Inne radio (Hamlib)”; używane tylko przy Radio.Model == "hamlib".
type HamlibConf struct {
	Mode    string `json:"mode"`              // local = rigctld uruchamiany przez sTRXdr | external = działający rigctld (host:port)
	Model   int    `json:"model"`             // numer modelu Hamlib (rigctld -m; 1 = Dummy), 0 = nie wybrano
	Port    string `json:"port"`              // port COM radia (rigctld -r)
	Baud    int    `json:"baud"`              // prędkość (rigctld -s), 0 = domyślna modelu
	PTT     string `json:"ptt,omitempty"`     // "" = przez CAT, RTS / DTR = linia portu COM (rigctld -P, hamlibptt.go)
	PTTPort string `json:"pttPort,omitempty"` // port linii PTT (rigctld -p), "" = ten sam co CAT
	Host    string `json:"host"`              // zewnętrzny rigctld
	TCPPort int    `json:"tcpPort"`           // zewnętrzny rigctld (domyślnie 4532)
	Dir     string `json:"dir"`               // folder z rigctld (opcjonalnie; inaczej pobrany Hamlib albo PATH)
}

// SDRConf: zewnętrzny odbiornik SDR przez protokół rtl_tcp (RTL-SDR: rtl_tcp; SDRplay: rsp_tcp / RSPTCPServer).
type SDRConf struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Feed     string `json:"feed"`     // rf = antena/RX OUT (SDR stroi się na VFO), if = wyjście IF radia
	IFHz     int    `json:"ifHz"`     // częstotliwość IF (FTDX101D MAIN 9 005 000 Hz)
	Invert   bool   `json:"invert"`   // widmo odwrócone (IF z mieszaniem „górnym”)
	OffsetHz int    `json:"offsetHz"` // korekta przesunięcia (Hz)
	PPM      int    `json:"ppm"`
	Gain     int    `json:"gain"`     // dziesiąte dB; 0 = AGC
	Direct   int    `json:"direct"`   // direct sampling: 0 wył., 1 I, 2 Q (RTL-SDR V3 poniżej 24 MHz)
	Rate     int    `json:"rate"`     // próbki/s
	Span     int    `json:"span"`     // szerokość widma w oknie (Hz)
	Model    string `json:"model"`    // 2.0.0: model SDR z kreatora (rtl-v4, rtl-v3, rtl-generic, rsp1b, rsp1a, rspdx, rsp-other, unknown)
	External bool   `json:"external"` // 2.0.0: zewnętrzny serwer rtl_tcp (domyślnie false = dołączony rtl_tcp uruchamiany przez sTRXdr)
}

// QMBSlot: szybka pamięć programu (5 banków z opisem).
type QMBSlot struct {
	F    uint32 `json:"f"`
	MD   string `json:"md"`
	Desc string `json:"desc"`
}

type sess struct {
	Hash string `json:"h"` // sha256 tokenu
	Exp  int64  `json:"exp"`
	Name string `json:"n"`
}

var DefaultNodes = []string{
	"dxc.ve7cc.net:23",
	"dxfun.com:8000",
	"dxc.nc7j.com:7373",
	"telnet.reversebeacon.net:7000",
}

var cfgVer atomic.Uint64

var (
	cfgMu sync.Mutex
	cfg   Config
)

func cfgPath() string { return filepath.Join(dataDir(), "sTRXdr.json") }

func defaultConfig() Config {
	var c Config
	c.Cluster.Telnet = true
	c.Cluster.Node = DefaultNodes[0]
	// 2.1.0: bez domyślnego znaku (do 2.0.5 wpisany był SQ9TN – eksport logu dostawał cudzy znak).
	c.FT8.TxHz, c.FT8.AutoSeq, c.FT8.AutoLog, c.FT8.AutoTX, c.FT8.Power, c.FT8.Slot = 1500, true, true, true, 40, -1
	c.FT8.Presence = 6
	c.CW.WPM, c.CW.Hints, c.CW.Abbr, c.CW.Match = 22, true, true, true
	c.Cluster.DXSummit = true
	c.Cluster.HamQTH = true
	c.Cluster.Spothole = false
	c.Cluster.MaxAge = 30
	c.CAT.Baud = 38400
	c.CAT.StopBits = 2 // FT-710 fabrycznie 2 bity stopu (CAT OM, Communication Parameters)
	c.TX.MaxSec = 180
	c.TX.SWRLimit = swrDefaultLimit
	c.Remote.LANPort = 8713
	c.Remote.AudioU8 = true
	c.Radio.Model = "ft710"
	c.Radio.CIVAddr = 0x94
	c.Radio.Scope = "builtin"
	c.Radio.SDR = SDRConf{Host: "127.0.0.1", Port: 1234, Feed: "rf", IFHz: 9005000, Rate: 2048000, Direct: 0, Span: 100000}
	c.Radio.SweepSpan, c.Radio.SweepStep = 50000, 1000
	c.Radio.Sweep.norm()
	return c
}

// legacyDefaultCall: znak wpisywany domyślnie do 2.0.5 (Cluster.Call i Station.Call).
const legacyDefaultCall = "SQ9TN"

// migrateCallsign (2.1.0): do 2.0.5 oba pola znaku miały domyślnie SQ9TN. Kto wpisał swój znak tylko
// w jednym miejscu (np. klaster), miał w drugim nadal SQ9TN – i ten trafiał do eksportu ADIF/Cabrillo.
// Pole z domyślnym SQ9TN (albo puste) dostaje znak wpisany przez użytkownika w drugim polu.
func migrateCallsign(c *Config) {
	st := strings.ToUpper(strings.TrimSpace(c.Station.Call))
	cl := strings.ToUpper(strings.TrimSpace(c.Cluster.Call))
	userSet := func(v string) bool { return v != "" && v != legacyDefaultCall }
	if (st == "" || st == legacyDefaultCall) && userSet(cl) {
		st = cl
	}
	if (cl == "" || cl == legacyDefaultCall) && userSet(st) {
		cl = st
	}
	if st == "" {
		st = cl
	}
	if cl == "" {
		cl = st
	}
	if st != "" {
		cl = st // 2.0.0: znak tylko w Ustawienia → Stacja i QRZ; klaster używa tego samego
	}
	c.Station.Call, c.Cluster.Call = st, cl
}

// migrateV2: jednorazowo przy pierwszym uruchomieniu 2.0.0 (nowa instalacja albo nadpisanie 1.0.x).
func migrateV2(c *Config) {
	c.V2, c.OpenRadio = true, true
	if hz := capsOf(c.Radio.Model).IFHz; hz > 0 && c.Radio.SDR.Feed != "if" {
		// 101D: SDR na IF OUT MAIN (9,005 MHz, instrukcja s. 13) – domyślnie „Sygnał do SDR” = IF
		c.Radio.SDR.Feed, c.Radio.SDR.IFHz = "if", hz
	}
}

func normalizeConfig(c *Config) {
	if c.Cluster.MaxAge <= 0 {
		c.Cluster.MaxAge = 30
	}
	if c.Cluster.Node == "" && c.Cluster.Host != "" { // migracja z v0.2
		p := c.Cluster.Port
		if p == 0 {
			p = 23
		}
		c.Cluster.Node = c.Cluster.Host + ":" + strconv.Itoa(p)
	}
	c.Cluster.Host, c.Cluster.Port = "", 0
	if c.Cluster.Node == "" {
		c.Cluster.Node = DefaultNodes[0]
	}
	seen := map[string]bool{}
	var nodes []string
	for _, n := range append(append([]string{}, DefaultNodes...), append(c.Cluster.Nodes, c.Cluster.Node)...) {
		n = strings.TrimSpace(n)
		if n != "" && !seen[n] && len(nodes) < 20 {
			seen[n] = true
			nodes = append(nodes, n)
		}
	}
	c.Cluster.Nodes = nodes
	if c.CAT.Baud == 0 {
		c.CAT.Baud = 38400
	}
	if c.CAT.StopBits != 1 && c.CAT.StopBits != 2 {
		c.CAT.StopBits = 2
	}
	if c.TX.MaxSec < 10 || c.TX.MaxSec > 900 {
		c.TX.MaxSec = 180
	}
	if c.TX.SWRLimit < 1.5 || c.TX.SWRLimit > 9.9 {
		c.TX.SWRLimit = swrDefaultLimit
	}
	if c.Remote.LANPort <= 0 || c.Remote.LANPort > 65535 {
		c.Remote.LANPort = 8713
	}
	if c.Remote.SessionDays < 1 || c.Remote.SessionDays > 365 {
		c.Remote.SessionDays = 30
	}
	if c.Remote.Mode != "client" {
		c.Remote.Mode = ""
	}
	normalizeRadio(c)
	c.Modes.PSKConf = migratePSKConf(c.Modes.PSKConf)
	for _, mb := range c.ModesBy {
		if mb != nil {
			mb.PSKConf = migratePSKConf(mb.PSKConf)
		}
	}
	if yaesuProfs[c.Radio.Model] != nil { // 2.2.4: FTDX101D, FTDX10, FTDX3000 (profile Yaesu; FT-710 ma osobną logikę): PR z modułów nie wysyłamy (PROC wyłącza PL000)
		c.Modes.FT8Conf = stripPRIf(c.Modes.FT8Conf, true)
		c.Modes.SSTVConf = stripPRIf(c.Modes.SSTVConf, true)
		c.Modes.PSKConf = stripPRIf(c.Modes.PSKConf, true)
		c.Modes.CWConf = stripPRIf(c.Modes.CWConf, true)
		c.Modes.Saved = stripPRIf(c.Modes.Saved, true)
	}
}

// migratePSKConf: 2.2.0 (t607) – stary zapis PSK31 (PL000, PR01, brak SH0018/DATA SHIFT) nie może
// nadpisywać nowych domyślnych: PL000 → PL001, bez PR0, dołożone pasmo PSK (IC-7300 dostaje swoje w modeConf).
func migratePSKConf(m map[string]string) map[string]string {
	if len(m) == 0 {
		return m
	}
	out := stripPRIf(m, true)
	if pl := out["PL"]; pl == "PL000" || pl == "PL000;" {
		out["PL"] = digitalPL
	}
	for k, v := range pskPassband() {
		if _, ok := out[k]; !ok {
			out[k] = v
		}
	}
	return out
}

func loadConfig() {
	c := defaultConfig()
	if b, err := os.ReadFile(cfgPath()); err == nil {
		c.FirstRunDone = true // istniejące ustawienia (np. z v0.3) = bez kreatora, chyba że plik mówi inaczej
		json.Unmarshal(b, &c)
		if migrated := decryptSecrets(&c); migrated {
			defer func() { setConfig(func(*Config) {}) }() // zapisz zaszyfrowane (migracja jawnych haseł)
		}
	} else if os.IsNotExist(err) {
		c.RadioAsk = true
	}
	if cfgCopyApply(&c) { // wczytana kopia ustawień (cfgcopy.go)
		defer func() { setConfig(func(*Config) {}) }()
	}
	// 2.0.0: instalator nie pyta o radio – radio wybiera się w Ustawienia → Radio (otwierane przy pierwszym uruchomieniu)
	if !c.V2 {
		migrateV2(&c)
		defer func() { setConfig(func(*Config) {}) }()
	}
	migrateCallsign(&c)
	normalizeConfig(&c)
	cfgMu.Lock()
	cfg = c
	cfgMu.Unlock()
}

func getConfig() Config { cfgMu.Lock(); defer cfgMu.Unlock(); return cfg }

func setConfig(f func(c *Config)) Config {
	cfgMu.Lock()
	f(&cfg)
	normalizeConfig(&cfg)
	c := cfg
	cfgMu.Unlock()
	cfgVer.Add(1)
	saveConfigFile()
	logConfigChange(c)
	return c
}

var cfgSaveMu sync.Mutex

// saveConfigFile zapisuje AKTUALNY stan ustawień. Zapisy są szeregowane i atomowe (plik tymczasowy + rename):
// wcześniej dwa równoległe setConfig pisały do tego samego pliku jednocześnie i wolniejszy mógł zostawić
// starszy stan albo okaleczony plik. Zapis idzie poza cfgMu, więc wolny dysk nie blokuje getConfig().
func saveConfigFile() {
	cfgSaveMu.Lock()
	defer cfgSaveMu.Unlock()
	disk := getConfig()
	encryptSecrets(&disk)
	b, err := json.MarshalIndent(disk, "", "  ")
	if err != nil {
		return
	}
	if err := writeFileAtomic(cfgPath(), b, 0o600); err != nil {
		log.Printf("ustawienia: zapis %s nie powiódł się: %v", cfgPath(), err)
	}
}

// writeFileAtomic: zapis do path+".tmp" i podmiana pliku; przy błędzie stary plik zostaje nietknięty.
func writeFileAtomic(path string, b []byte, perm os.FileMode) error {
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, perm); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return err
	}
	return nil
}

// PublicConfig: konfiguracja bez sekretów (do okna/telefonu).
func PublicConfig(local bool) map[string]any {
	c := getConfig()
	m := map[string]any{
		"cluster": c.Cluster,
		"tx":      c.TX,
		"remote": map[string]any{"enabled": c.Remote.Enabled, "allowTx": c.Remote.AllowTX, "lan": c.Remote.LAN,
			"lanPort": c.Remote.LANPort, "pinSet": c.Remote.PinHash != "", "audioU8": c.Remote.AudioU8, "sessions": len(c.Remote.Sessions),
			"trustedProxies": c.Remote.TrustedProxies, "sessionDays": c.Remote.SessionDays, "mode": c.Remote.Mode, "serverUrl": c.Remote.ServerURL},
		"net":      map[string]any{"offline": c.Net.Offline, "servers": NetServers()},
		"stats":    map[string]any{"off": c.Stats.Off, "seen": c.Stats.Seen},
		"rotor":    c.Rotor.norm(),
		"catSrv":   map[string]any{"on": c.CatSrv.On, "port": c.CatSrv.port()},
		"hrd":      map[string]any{"on": c.HRD.On, "port": c.HRD.portOr(hrdPort)},
		"pskr":     c.Pskr,
		"watch":    c.Watch,
		"watchN":   c.WatchN,
		"ui":       c.UI,
		"uiImport": c.UIImport,
		"station":  c.Station,
		"wxNow":    weather.now(time.Now()),
		"stormAt":  storm.now(time.Now()),
		"qmb":      c.QMB,
		"ft8":      c.FT8,
		"cw":       c.CW,
		"contest":  c.Contest,
		"modes":    map[string]any{"cwConf": c.Modes.CWConf, "ft8Conf": c.Modes.FT8Conf, "active": c.Modes.Active},
		"lookup": map[string]any{"qrzUser": c.Lookup.QRZUser, "qrzPassSet": c.Lookup.QRZPass != "", "hamqthUser": c.Lookup.HamQTHUser,
			"hamqthPassSet": c.Lookup.HamQTHPass != "", "qrzLogKeySet": c.Lookup.QRZLogKey != "", "qrzAuto": c.Lookup.QRZAuto > 0, "qrzTest": !c.Lookup.QRZNoTest},
		"logSend": map[string]any{"lotwLoc": c.LogSend.LotwLoc, "lotwAuto": c.LogSend.LotwAuto > 0, "eqslUser": c.LogSend.EqslUser, "eqslPassSet": c.LogSend.EqslPass != "",
			"eqslAuto": c.LogSend.EqslAuto > 0, "clubKeySet": c.LogSend.ClubKey != "", "clubAuto": c.LogSend.ClubAuto > 0},
		"radio":        radioPublic(c),
		"diagPath":     diagPath(),
		"firstRunDone": c.FirstRunDone,
		"openRadio":    c.OpenRadio,
		"langHint":     installerLang(),
		"version":      Version,
	}
	if local {
		m["cat"] = c.CAT
		m["lotw"] = lotwInfo()
		m["grids"] = grids.count()
		m["autostart"] = autostartGet()
		if winTopCan {
			m["winTop"] = true // okno kuli DX może stać zawsze na wierzchu (wintop.go)
		}
		m["thanks"] = thanksAsk(Version, c.Thanks)
		m["rigProfs"], m["rigProf"] = rigProfPublic(c), c.RigProf
	}
	return m
}
