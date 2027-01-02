// SPDX-License-Identifier: GPL-3.0-only
//
// sTRXdr — konsola do transceiverów (Yaesu FT-710, FTDX101D, FTDX10, Icom IC-7300/IC-7610 i inne przez Hamlib):
// widmo i wodospad, CAT, audio z DSP, emisje cyfrowe, DX Cluster, log, dostęp z telefonu.
// Ten plik: start programu, trasy HTTP /api/* i serwer w sieci lokalnej. Autor: Tomasz Niedzielski SQ9TN. Licencja GPL-3.0.
package main

import (
	"context"
	"embed"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/gorilla/websocket"
)

const Version = "3.7.2" // jedyne źródło wersji: build.sh przepisuje ją do winres, instalatora i pakuj.py

// BuildDate: data budowania (UTC), ustawiana przez build.sh (-ldflags -X main.BuildDate=…);
// bez tego – data pliku programu.
var BuildDate = ""

func buildDate() string {
	if BuildDate != "" {
		return BuildDate
	}
	if fi, err := os.Stat(os.Args[0]); err == nil {
		return fi.ModTime().UTC().Format("2006-01-02 15:04") + " UTC"
	}
	return ""
}

//go:embed web
var webFS embed.FS

var upgrader = websocket.Upgrader{CheckOrigin: originOK, ReadBufferSize: 16384, WriteBufferSize: 16384, EnableCompression: true}

var ptt = NewPTT()

var winURL string

var (
	replayPath string
	replayFPS  float64
)

func main() {
	replay := flag.String("replay", "", "odtwarzaj zrzut .raw zamiast czytać radio")
	fps := flag.Float64("fps", 11, "szybkość odtwarzania zrzutu (ramek/s)")
	port := flag.Int("port", 8712, "port lokalnego serwera (127.0.0.1)")
	noBrowser := flag.Bool("no-browser", false, "nie otwieraj okna")
	flag.Parse()
	replayPath, replayFPS = *replay, *fps

	setupRunLog(dataDir())                                                        // jeden dziennik (sTRXdr-diag.txt): log.Printf, CAT, zdarzenia, zawieszenia
	crashLines, crashVer := mergeCrashLog(filepath.Join(dataDir(), crashLogFile)) // ślad awarii poprzedniego uruchomienia → do dziennika
	enableCrashLog(filepath.Join(dataDir(), crashLogFile), Version)               // ślad awarii (panika/fatal) – bez tego -H windowsgui go gubi
	noThrottle()                                                                  // Windows 11: bez spowalniania po minimalizacji okna
	log.Printf("sTRXdr %s (%s/%s) start; program: %s, dane: %s", Version, runtime.GOOS, runtime.GOARCH, exeDir(), dataDir())

	addr := fmt.Sprintf("127.0.0.1:%d", *port)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		if resp, e := http.Get("http://" + addr + "/api/ping"); e == nil {
			b, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			if string(b) == "sTRXdr" {
				// program już działa: poproś go o pokazanie okna (otworzy nowe tylko gdy okna nie ma)
				if r2, e2 := http.Get("http://" + addr + "/api/show"); e2 == nil {
					r2.Body.Close()
				}
				return
			}
		}
		log.Printf("port %d zajęty przez inny program – używam wolnego portu (telefon przez Tailscale wymaga %d)", *port, *port)
		ln, err = net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			log.Fatalf("nie mogę uruchomić serwera: %v", err)
		}
	}
	if ta, ok := ln.Addr().(*net.TCPAddr); ok {
		httpPortV.Store(int64(ta.Port))
	}
	url := "http://" + ln.Addr().String() + "/"
	winURL = url

	killBrowserWindows() // pozostałości po awarii poprzedniego uruchomienia (podwójne audio)
	loadConfig()
	if crashLines > 0 {
		statsMarkCrash(crashVer) // 3.0.5: do statystyk idzie tylko informacja „była awaria”, bez treści dziennika
	}
	diagHeader()
	logbook.Load()
	grids.load() // własna baza lokatorów
	go gridLoop()
	logSendLoop()          // LoTW, eQSL, Club Log (gdy włączone)
	go textFromQRZ()       // nazwy ucięte dawnym błędem (logtext.go)
	go qrzAutoLoop()       // 3.6: nowe łączności na QRZ (gdy włączone)
	go stormLoop()         // ostrzeżenie o burzy z prognozy
	go weatherLoop()       // 3.6: pogoda dla asystenta CW (gdy włączona)
	go logAutoBackupLoop() // 2.1.0: automatyczna kopia logu
	cf := getConfig()

	h := NewHub()
	hubRef = h
	{
		cf := getConfig()
		log.Printf("start: radio %s, widmo %s, CAT %s %d bd, dane %s", cf.Radio.Model, cf.Radio.Scope, cf.CAT.Port, cf.CAT.Baud, dataDir())
		logConfigChange(cf) // punkt odniesienia dla zmian ustawień
	}
	go statLoop(5 * time.Minute)
	rotorApply(getConfig().Rotor)
	catSrv.apply(getConfig().CatSrv) // 3.2.0: serwer CAT (udawany rigctld)
	hrdSrv.apply(getConfig().HRD)    // HRD Logbook (hrdsrv.go)
	go statsLoop()                   // 3.0.5: anonimowe statystyki raz na dobę (stats.go)
	go hangLoop(2 * time.Second)
	h.st.OS = runtime.GOOS
	setupRuntime(h)
	go swrGuardLoop() // ochrona SWR (1.0.3)
	cluster.Restart(cf)
	_ = cf
	go catAutoLoop() // 1.0.7: autopołączenie z ponawianiem i wyszukaniem portu CP2105 Enhanced
	switch {
	case *replay != "":
		h.StartSource(ReplaySource{Path: *replay, FPS: *fps})
	default:
		h.StartSource(scopeSource())
	}

	handler := buildMux(h)
	lan.Apply(hangHTTP(handler))

	// Zamknięcie programu (Ctrl+C, zamknięcie konsoli, wylogowanie) => zawsze TX0.
	sig := make(chan os.Signal, 2)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	go func() {
		s := <-sig
		shutdown("sygnał " + s.String())
		os.Exit(0)
	}()

	fmt.Println("==============================================================")
	fmt.Println(" sTRXdr " + Version + "  ·  SDR panel FT-710 / FTDX101D / IC-7300  ·  powered by SQ9TN")
	fmt.Println(" Okno:", url)
	fmt.Println(" Telefon: zobacz README (Tailscale: tailscale serve --bg 8712)")
	fmt.Println(" Zamknij okno programu, żeby zakończyć.")
	fmt.Println(" Log:", diagPath())
	fmt.Println("==============================================================")
	if !*noBrowser {
		go func() {
			time.Sleep(300 * time.Millisecond)
			if u := clientModeURL(); u != "" { // 2.0.0: tryb „zdalny (klient)” – pełne okno serwera przy radiu
				log.Printf("tryb klienta: otwieram %s", u)
				openWindow(u)
				return
			}
			openWindow(url)
		}()
	}
	srv := &http.Server{Handler: hangHTTP(handler), ReadHeaderTimeout: 10 * time.Second}
	err = srv.Serve(ln)
	shutdown("serwer: " + fmt.Sprint(err))
	log.Fatal(err)
}

var shutOnce sync.Once

func shutdown(why string) {
	shutOnce.Do(func() {
		log.Printf("zamykanie (%s): TX0, rozłączenie CAT", why)
		ptt.ForceOff("zamknięcie programu")
		audio.StopRec()
		wlStop("zamknięcie programu") // 2.2.0: Pat i ardopcf nie zostają w tle
		modeExitAll()                 // CW/FT8: przywróć ustawienia radia sprzed trybu
		catManualOff.Store(true)      // autopołączenie nie może w ostatniej chwili znów otworzyć portu i włączyć widma w Icomie
		cat.Disconnect()
		stopRTL() // 2.0.0: własny rtl_tcp nie zostaje w tle
		killBrowserWindows()
		grids.save()
	})
}

// setupRuntime: powiązania między modułami (wspólne dla main i testów).
func setupRuntime(h *Hub) {
	curSource = h.SourceName
	h.OnFrame = clients.Frame
	ptt.Configure(func(k *PTTHooks) {
		k.Settings = func() (bool, int, bool) {
			c := getConfig()
			return c.TX.Enabled, c.TX.MaxSec, c.Remote.Enabled && c.Remote.AllowTX
		}
		// Kluczowanie: CAT „TX1;” / „TX0;” (FT-710 CAT Operation Reference Manual 2306-C, s. 21, polecenie TX).
		// Przy MOD SOURCE = AUTO (fabrycznie; Instrukcja obsługi FT-710, s. 78) nadawanie przez CAT bierze
		// modulację z gniazda USB, a PTT gruszki dalej z mikrofonu MIC.
		k.Key = func(on bool) error {
			if !on {
				var err error
				if cat.State().Connected {
					err = cat.Key(false)
				}
				if testKeyOff != nil { // tylko testy (wirtualne radio)
					testKeyOff()
				}
				return err
			}
			if audio.Host() == nil {
				return fmt.Errorf("brak hosta audio – otwórz okno sTRXdr na komputerze")
			}
			r := curRig()
			if r == nil {
				return errNoRig
			}
			return r.Key(true)
		}
		k.OnChange = func(s PTTState) {
			clients.Broadcast(jsonMsg(map[string]any{"type": "ptt", "ptt": s}))
		}
	})
	pttRunOnce.Do(func() { go ptt.Run(nil) }) // jeden watchdog na program (setupRuntime bywa wołane ponownie w testach)
	setupFT8()
	setupPskr()
}

var pttRunOnce sync.Once

// testKeyOff: tylko testy (nil w programie).
var testKeyOff func()

func buildMux(h *Hub) http.Handler {
	sub, _ := fs.Sub(webFS, "web")
	files := http.FileServer(http.FS(sub))
	mux := http.NewServeMux()
	mux.Handle("/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, ".html") || strings.HasSuffix(r.URL.Path, "/") || strings.HasSuffix(r.URL.Path, "sw.js") {
			w.Header().Set("Cache-Control", "no-cache")
		}
		if r.URL.Path == "/" && !isLocalReq(r) && r.URL.Query().Get("full") != "1" { // telefon/zdalny -> aplikacja mobilna (?full=1: pełne okno dla klienta sTRXdr)
			http.Redirect(w, r, "/m/", http.StatusFound)
			return
		}
		files.ServeHTTP(w, r)
	}))
	mux.HandleFunc("/api/stacks", handleStacks) // zrzut stosów gorutyn na żądanie (lokalnie)
	mux.HandleFunc("/api/ping", func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "sTRXdr") })
	mux.HandleFunc("/api/show", func(w http.ResponseWriter, r *http.Request) {
		if !isLocalReq(r) {
			return
		}
		if !clients.HasLocalPC() {
			openWindow(winURL)
		} else {
			clients.Broadcast(jsonMsg(map[string]any{"type": "focus"}))
		}
		io.WriteString(w, "ok")
	})
	mux.HandleFunc("/api/whoami", func(w http.ResponseWriter, r *http.Request) {
		c := getConfig()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"local": isLocalReq(r), "auth": authorized(r), "remote": c.Remote.Enabled, "pinSet": c.Remote.PinHash != "", "version": Version})
	})
	mux.HandleFunc("/api/login", handleLogin)
	mux.HandleFunc("/api/logout", func(w http.ResponseWriter, r *http.Request) {
		if ck, err := r.Cookie(sessCookie); err == nil {
			th := tokenHash(ck.Value)
			setConfig(func(c *Config) {
				var keep []sess
				for _, s := range c.Remote.Sessions {
					if s.Hash != th {
						keep = append(keep, s)
					}
				}
				c.Remote.Sessions = keep
			})
		}
		http.SetCookie(w, &http.Cookie{Name: sessCookie, Value: "", Path: "/", MaxAge: -1})
		w.Write([]byte("ok"))
	})
	mux.HandleFunc("/api/log", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(logbook.List())
	})
	mux.HandleFunc("/api/log.adi", handleADIF)
	mux.HandleFunc("/api/logimport", handleLogImport)
	mux.HandleFunc("/api/ftdilib", handleFTDILib) // 2.0.0: biblioteki FTDI z wskazanego folderu
	mux.HandleFunc("/api/locate", handleLocate)
	mux.HandleFunc("/api/logimport/commit", handleLogImportCommit)
	mux.HandleFunc("/api/logimport/fetch", handleQRZFetch)   // 3.6: log z QRZ do okna importu
	mux.HandleFunc("/api/logimport/qrz", handleLogImportQRZ) // 3.6: „te łączności już są na QRZ”
	mux.HandleFunc("/api/hunt", handleHunt)                  // 3.6: polowanie na kraje DXCC (hunt.go)
	mux.HandleFunc("/api/keyer/", handleKeyer)
	mux.HandleFunc("/api/zestawy/", handleZestawy)       // 3.2.0: zestawy audio *.sTRXdr (zestawy.go)
	mux.HandleFunc("/api/cfgcopy/", handleCfgCopy)       // 3.6: kopia ustawień programu (cfgcopy.go)
	mux.HandleFunc("/api/globe", handleGlobe)            // 3.6: kula DX (globe.go)
	mux.HandleFunc("/api/globe/log", handleGlobeLog)     // kula LOG (globelog.go)
	mux.HandleFunc("/api/globe/qso", handleGlobeQSO)     // miejsca stacji do karty QSL (globelog.go)
	mux.HandleFunc("/api/globe/aurora", handleAurora)    // zorza z NOAA (spacewx.go)
	mux.HandleFunc("/api/bb/", handleBB)                 // czarna skrzynka: pasek czasu i zabezpieczone nagrania (blackbox.go)
	mux.HandleFunc("/api/winlink/", handleWinlink)       // 2.2.0: Winlink (Pat + ardopcf, pobierane na żądanie)
	mux.HandleFunc("/api/translator/", handleTranslator) // 2.2.0: opcjonalny tłumacz mowy (whisper.cpp, pobierany na żądanie)
	mux.HandleFunc("/api/hamlib/", handleHamlib)         // 2.2.1 (E8): profil „Inne radio (Hamlib)” – pobieranie rigctld, lista modeli
	mux.HandleFunc("/api/update/", handleUpdate)         // 2.2.1: auto-aktualizator (zakładka Wersja)
	mux.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) { serveWS(h, w, r) })
	registerHTTPX(mux)
	return authMiddleware(mux)
}

// ---------- nasłuch LAN (opcjonalny, HTTP, wymaga PIN) ----------

type lanServer struct {
	mu   sync.Mutex
	srv  *http.Server
	port int
	err  string
}

var lan = &lanServer{}

func (l *lanServer) Apply(handler http.Handler) {
	c := getConfig()
	l.mu.Lock()
	defer l.mu.Unlock()
	want := c.Remote.Enabled && c.Remote.LAN && c.Remote.PinHash != ""
	if l.srv != nil && (!want || l.port != c.Remote.LANPort) {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		l.srv.Shutdown(ctx)
		cancel()
		l.srv = nil
		log.Printf("LAN: wyłączony")
	}
	if want && l.srv == nil {
		ln, err := net.Listen("tcp", fmt.Sprintf("0.0.0.0:%d", c.Remote.LANPort))
		if err != nil {
			l.err = err.Error()
			log.Printf("LAN: %v", err)
			return
		}
		l.err = ""
		l.port = c.Remote.LANPort
		l.srv = &http.Server{Handler: handler, ReadHeaderTimeout: 10 * time.Second}
		go l.srv.Serve(ln)
		log.Printf("LAN: nasłuch na %s (wymaga PIN)", ln.Addr())
	}
}

// ---------- WebSocket ----------

type cmdMsg struct {
	Cmd      string          `json:"cmd"`
	Value    string          `json:"value"`
	Frames   int             `json:"frames"`
	Hz       uint32          `json:"hz"`
	Src      string          `json:"src"` // 1.0.3: skąd w interfejsie wyszło strojenie (tylko do diag.go)
	N        int             `json:"n"`
	On       bool            `json:"on"`
	Confirm  bool            `json:"confirm"`
	Port     string          `json:"port"`
	Baud     int             `json:"baud"`
	StopBits int             `json:"stopBits"`
	RTS      bool            `json:"rts"`
	Auto     bool            `json:"auto"`
	Call     string          `json:"call"`
	MaxAge   int             `json:"maxAge"`
	MaxSec   int             `json:"maxSec"`
	SWRLimit float64         `json:"swrLimit"`
	UI       json.RawMessage `json:"ui"`
	// hello
	Role   string  `json:"role"`
	Host   bool    `json:"host"`
	Audio  bool    `json:"audio"`
	Codec  int     `json:"codec"`
	Lite   bool    `json:"lite"`
	MaxFps float64 `json:"maxFps"`
	Name   string  `json:"name"`
	// klaster
	Telnet   *bool    `json:"telnet"`
	Node     string   `json:"node"`
	Nodes    []string `json:"nodes"`
	DXSummit *bool    `json:"dxsummit"`
	HamQTH   *bool    `json:"hamqth"`
	Spothole *bool    `json:"spothole"`
	// zdalny dostęp
	Remote  *bool  `json:"remote"`
	AllowTX *bool  `json:"allowTx"`
	LAN     *bool  `json:"lan"`
	LANPort int    `json:"lanPort"`
	AudioU8 *bool  `json:"audioU8"`
	Pin     string `json:"pin"`
	// log
	QSO *QSO  `json:"qso"`
	ID  int64 `json:"id"`
}

func jsonMsg(v any) []byte { b, _ := json.Marshal(v); return b }

// meterNow: S-metr, PO, nadawanie i częstotliwość (znacznik VFO: web/vfofresh.js) z bieżącego stanu (wiadomość „m”).
func meterNow() [4]int {
	st := rigState()
	tx := 0
	if st.TX > 0 || st.RadioTX {
		tx = 1
	}
	return [4]int{st.SM, st.PO, tx, int(st.FA)}
}

func toast(code, detail string) []byte {
	return jsonMsg(map[string]string{"type": "toast", "code": code, "detail": detail})
}

// wsPingEvery / wsReadIdle: ping serwera i limit ciszy na połączeniu WebSocket (zmienne: testy skracają).
var wsPingNs, wsIdleNs atomic.Int64

func init() {
	wsPingNs.Store(int64(20 * time.Second))
	wsIdleNs.Store(int64(75 * time.Second))
}

func wsPingEvery() time.Duration { return time.Duration(wsPingNs.Load()) }
func wsReadIdle() time.Duration  { return time.Duration(wsIdleNs.Load()) }

func serveWS(h *Hub, w http.ResponseWriter, r *http.Request) {
	if !authorized(r) {
		jsonErr(w, http.StatusUnauthorized, "auth")
		return
	}
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	c := newClient(r)
	if !c.Local {
		c.kind = "phone"
		c.lite, c.maxFps = true, 15
		log.Printf("zdalny klient połączony: %s (%s)", c.ID, c.IP)
	}
	clients.Add(c)
	if c.Local {
		pcClientSeen()
		log.Printf("klient PC połączony: %s", c.ID)
	}
	defer func() {
		clients.Remove(c)
		if c.Local && c.kind == "pc" {
			pcClientGone(clients.HasLocalPC)
		}
		ptt.Gone(c.ID)
		if audio.Host() == c {
			audio.DropHost(c)
			ptt.Gone("keyer")
		}
		c.Close()
		conn.Close()
		if !c.Local {
			log.Printf("zdalny klient rozłączony: %s", c.ID)
		} else if c.kind == "pc" {
			log.Printf("klient PC rozłączony: %s", c.ID)
		}
	}()
	if c.Local {
		conn.SetReadLimit(4 << 20) // obraz SSTV PD120 (RGB base64 ≈ 1,3 MB)
	} else {
		conn.SetReadLimit(1 << 20)
	}

	// Martwe połączenie (telefon poza zasięgiem, uśpiony komputer) nie może wisieć w nieskończoność: serwer co wsPingEvery
	// wysyła ping, przeglądarka odpowiada pong sama (także gdy jej wątek JS stoi), brak jakiegokolwiek ruchu przez wsReadIdle = zamknięcie.
	conn.SetReadDeadline(time.Now().Add(wsReadIdle()))
	conn.SetPongHandler(func(string) error { return conn.SetReadDeadline(time.Now().Add(wsReadIdle())) })
	go func() { // odczyt
		defer c.Close()
		defer func() {
			if e := recover(); e != nil {
				log.Printf("błąd obsługi klienta: %v\n%s", e, debug.Stack())
				ptt.ForceOff("błąd programu")
			}
		}()
		for {
			mt, b, err := conn.ReadMessage()
			if err != nil {
				return
			}
			conn.SetReadDeadline(time.Now().Add(wsReadIdle()))
			if mt == websocket.BinaryMessage {
				if len(b) > 0 {
					switch b[0] {
					case 'A':
						if c.Local {
							end := opBegin("WS audio z hosta " + c.ID)
							audio.FromHost(c, b, clients.List())
							end()
						}
					case 'M':
						end := opBegin("WS mikrofon " + c.ID)
						audio.FromMic(c, b)
						end()
					}
				}
				continue
			}
			var m cmdMsg
			if json.Unmarshal(b, &m) != nil {
				continue
			}
			end := opBegin("WS polecenie " + m.Cmd + " " + c.ID) // watchdog zawieszenia (hang.go): zawieszone polecenie jest widoczne w raporcie
			if !handleCmdX(h, c, &m, b) {
				handleCmd(h, c, &m)
			}
			end()
		}
	}()

	write := func(t int, b []byte) bool {
		// kompresja tylko dla tekstu (stan, spoty, log) – audio/widmo bez (opóźnienie, słaby zysk)
		conn.EnableWriteCompression(t == websocket.TextMessage && len(b) > 256)
		conn.SetWriteDeadline(time.Now().Add(3 * time.Second))
		t0 := time.Now()
		ok := conn.WriteMessage(t, b) == nil
		if !c.Local { // adaptacja do łącza: wolne zapisy => mniej klatek widma
			d := time.Since(t0)
			c.mu.Lock()
			if d > 120*time.Millisecond {
				c.slowW++
				if c.fpsAd == 0 {
					c.fpsAd = c.maxFps
				}
				if c.slowW >= 3 && c.fpsAd > 2 {
					c.fpsAd = c.fpsAd * 0.6
					c.slowW = 0
				}
			} else if c.fpsAd > 0 && d < 30*time.Millisecond {
				c.fpsAd += 0.02
				if c.fpsAd >= c.maxFps {
					c.fpsAd = 0
				}
			}
			c.mu.Unlock()
		}
		return ok
	}
	if !write(websocket.TextMessage, jsonMsg(map[string]any{"type": "hello", "id": c.ID, "local": c.Local, "version": Version})) {
		return
	}
	write(websocket.TextMessage, jsonMsg(map[string]any{"type": "config", "config": PublicConfig(c.Local)}))
	tk := time.NewTicker(250 * time.Millisecond)
	defer tk.Stop()
	// 3.0.3 (t1039u–t1042u): S-metr/PO co 100 ms (mała wiadomość „m”, tylko przy zmianie; bez dodatkowych komend CAT)
	mt := time.NewTicker(100 * time.Millisecond)
	defer mt.Stop()
	var lastM [4]int
	lastPing := time.Now()
	var spotVer uint64 = ^uint64(0)
	lastSpots := time.Time{}
	cv := cfgVer.Load()
	snapEvery := 1
	if !c.Local {
		snapEvery = 2 // zdalny: stan co 0,5 s
	}
	tick := 0
	for {
		// priorytet: audio i ramki sterujące przed resztą
		select {
		case b := <-c.ctl:
			if !write(websocket.BinaryMessage, b) {
				return
			}
			continue
		case b := <-c.aud:
			if !write(websocket.BinaryMessage, b) {
				return
			}
			continue
		default:
		}
		select {
		case <-c.quit:
			return
		case b := <-c.ctl:
			if !write(websocket.BinaryMessage, b) {
				return
			}
		case b := <-c.aud:
			if !write(websocket.BinaryMessage, b) {
				return
			}
		case b := <-c.text:
			if !write(websocket.TextMessage, b) {
				return
			}
		case b := <-c.frame:
			if !write(websocket.BinaryMessage, b) {
				return
			}
		case <-mt.C:
			if m := meterNow(); m != lastM {
				lastM = m
				if !write(websocket.TextMessage, jsonMsg(map[string]any{"type": "m", "sm": m[0], "po": m[1], "tx": m[2] == 1, "fa": m[3]})) {
					return
				}
			}
		case <-tk.C:
			if !c.Local && !authorized(r) { // zdalny dostęp wyłączony / sesja usunięta
				write(websocket.TextMessage, toast("auth_lost", ""))
				return
			}
			if time.Since(lastPing) >= wsPingEvery() {
				lastPing = time.Now()
				if conn.WriteControl(websocket.PingMessage, nil, time.Now().Add(3*time.Second)) != nil {
					return
				}
			}
			tick++
			if tick%snapEvery == 0 {
				if !write(websocket.TextMessage, jsonMsg(h.Snapshot())) {
					return
				}
			}
			if v := cfgVer.Load(); v != cv {
				cv = v
				write(websocket.TextMessage, jsonMsg(map[string]any{"type": "config", "config": PublicConfig(c.Local)}))
			}
			if v := cluster.Ver(); (v != spotVer && time.Since(lastSpots) > time.Duration(snapEvery)*time.Second) || time.Since(lastSpots) > 30*time.Second {
				spots := cluster.List(getConfig().Cluster.MaxAge)
				if !c.Local && len(spots) > 120 { // zdalny przez słabe łącze: tylko bieżące pasmo, max 120 najnowszych
					spots = remoteSpots(spots, rigState().FA)
				}
				spotVer, lastSpots = v, time.Now()
				if !write(websocket.TextMessage, jsonMsg(map[string]any{"type": "spots", "spots": spots, "now": time.Now().UnixMilli()})) {
					return
				}
			}
		}
	}
}

func boolv(p *bool, d bool) bool {
	if p == nil {
		return d
	}
	return *p
}

func handleCmd(h *Hub, c *Client, m *cmdMsg) {
	reply := func(b []byte) { c.SendText(b) }
	errT := func(code string, err error) {
		if err != nil {
			reply(toast(code, err.Error()))
		}
	}
	localOnly := func() bool {
		if !c.Local {
			reply(toast("local_only", m.Cmd))
			return false
		}
		return true
	}
	rig := func() Rig {
		r := curRig()
		if r == nil {
			reply(toast("cat_needed", ""))
		}
		return r
	}
	switch m.Cmd {
	case "hello":
		c.mu.Lock()
		if m.Role == "phone" || m.Role == "pc" {
			c.kind = m.Role
		}
		c.wantAudio = m.Audio
		if m.Codec == CodecPCM16k || m.Codec == CodecULaw8k || m.Codec == CodecADPCM8k {
			c.codec = byte(m.Codec)
		}
		c.lite = m.Lite
		if m.MaxFps > 0 {
			c.maxFps = m.MaxFps
		}
		if m.Name != "" {
			c.Name = cleanStr(m.Name, 40)
		}
		becomeHost := m.Host && c.Local
		c.host = becomeHost
		c.mu.Unlock()
		if becomeHost {
			if old := audio.Host(); old != nil && old != c {
				old.mu.Lock()
				old.host = false
				old.mu.Unlock()
				old.SendText(jsonMsg(map[string]any{"type": "hostLost"}))
			}
			audio.SetHost(c)
		}

	// ----- źródło widma / diagnostyka (tylko PC) -----
	case "source":
		if !localOnly() {
			return
		}
		switch m.Value {
		case "radio":
			go h.StartSource(scopeSource())
		case "replay":
			if replayPath != "" {
				go h.StartSource(ReplaySource{Path: replayPath, FPS: replayFPS})
			}
		}
	case "dump":
		if !localOnly() {
			return
		}
		if err := h.StartDump(m.Frames); err != nil {
			h.SetState("error", "dump_err", err.Error())
		}

	// ----- sterowanie radiem (tylko udokumentowane polecenia CAT, patrz cat.go) -----
	case "tune":
		if r := rig(); r != nil {
			diagf("UI tune hz=%d lokalny=%v klient=%s src=%s", m.Hz, c.Local, c.ID, m.Src)
			errT("tune_err", tuneUser(r, m.Hz))
		}
	case "mode":
		if r := rig(); r != nil {
			bandSeq.Add(1)
			errT("cat_err", r.SetMode(m.Value))
		}
	case "width":
		if r := rig(); r != nil {
			errT("cat_err", r.SetWidth(m.N))
		}
	case "power":
		if r := rig(); r != nil {
			errT("cat_err", r.SetPower(m.N))
		}
	case "rit":
		if r := rig(); r != nil {
			errT("cat_err", r.SetClar(m.On, m.N))
		}
	case "band":
		if r := rig(); r != nil {
			errT("cat_err", bandUser(r, m.Value))
		}
	case "mem":
		if r := rig(); r != nil {
			errT("cat_err", r.MemRecall(m.N))
		}

	// ----- PTT (tylko przytrzymanie; beat co 150 ms) -----
	case "ptt":
		kind := "local"
		if !c.Local {
			kind = "remote"
		}
		if m.On {
			if err := ptt.Press(c.ID, kind); err != nil {
				reply(toast("ptt_err", err.Error()))
				reply(jsonMsg(map[string]any{"type": "ptt", "ptt": ptt.State()}))
			} else {
				go txRefusedCheck(c)
			}
		} else {
			ptt.Release(c.ID, "puszczony")
		}
	case "beat":
		ptt.Beat(c.ID)
	case "uihb": // sygnał życia okna PC (web/uiperf.js): n = najdłuższa przerwa pętli zdarzeń okna [ms], on = okno widoczne
		if c.Local {
			uiHeartbeat(m.N, m.On)
		}

	// ----- keyer głosowy F1–F4: odtwarza okno PC (host audio) do wyjścia TX -----
	case "keyerPlay":
		if m.N < 1 || m.N > 4 || !keyerHas()[m.N-1] {
			reply(toast("keyer_empty", fmt.Sprint(m.N)))
			return
		}
		if !c.Local && !(getConfig().Remote.AllowTX) {
			reply(toast("ptt_err", errTXRemote.Error()))
			return
		}
		host := audio.Host()
		if host == nil {
			reply(toast("ptt_err", "brak hosta audio"))
			return
		}
		if err := ptt.Press("keyer", "keyer"); err != nil {
			reply(toast("ptt_err", err.Error()))
			return
		}
		host.SendText(jsonMsg(map[string]any{"type": "keyerPlay", "n": m.N}))
	case "keyerBeat":
		if audio.Host() == c {
			ptt.Beat("keyer")
		}
	case "keyerDone", "keyerStop":
		ptt.Release("keyer", "koniec komunikatu")
		if h := audio.Host(); h != nil {
			h.SendText(jsonMsg(map[string]any{"type": "keyerStop"}))
		}

	// ----- nagrywanie odbioru -----
	case "recStart":
		if audio.Host() == nil {
			reply(toast("rec_err", "brak hosta audio"))
			return
		}
		f, err := audio.StartRec()
		if err != nil {
			reply(toast("rec_err", err.Error()))
		} else {
			reply(toast("rec_on", f))
		}
	case "recStop":
		if f := audio.StopRec(); f != "" {
			reply(toast("rec_off", f))
		}

	// ----- log -----
	case "logAdd":
		if m.QSO == nil {
			return
		}
		q, err := logbook.Add(*m.QSO)
		if err != nil {
			reply(toast("log_err", err.Error()))
		} else {
			clients.Broadcast(jsonMsg(map[string]any{"type": "logAdded", "qso": q}))
		}
	case "logDel":
		if err := logbook.Del(m.ID); err != nil {
			errT("log_err", err)
		} else {
			clients.Broadcast(jsonMsg(map[string]any{"type": "logChanged"}))
		}
	case "logEdit": // 2.1.0: edycja QSO (z okna Log, po potwierdzeniu)
		if !localOnly() || m.QSO == nil {
			return
		}
		if _, err := logbook.Update(*m.QSO); err != nil {
			errT("log_err", err)
		} else {
			reply(toast("saved", ""))
			clients.Broadcast(jsonMsg(map[string]any{"type": "logChanged"}))
		}
	case "logBackup": // 2.1.0: kopia zapasowa na żądanie
		if !localOnly() {
			return
		}
		p, err := logbook.Backup("reczna")
		if err != nil {
			errT("log_err", err)
		} else {
			reply(toast("log_backup", p))
		}
	case "logClear": // cały log: tylko z komputera, z potwierdzeniem, kopia ADIF na Pulpit
		if !localOnly() {
			return
		}
		if !m.Confirm {
			reply(toast("tx_confirm", "log"))
			return
		}
		if _, err := logbook.Backup("przed-czyszczeniem"); err != nil {
			errT("log_err", err)
			return
		}
		p, err := logbook.Clear()
		if err != nil {
			errT("log_err", err)
			return
		}
		log.Printf("log wyczyszczony, kopia ADIF: %s", p)
		reply(toast("log_cleared", p))
		clients.Broadcast(jsonMsg(map[string]any{"type": "logChanged"}))

	// ----- ustawienia (tylko PC) -----
	case "ports":
		if localOnly() {
			reply(jsonMsg(map[string]any{"type": "ports", "ports": ListPorts()}))
		}
	case "catConnect":
		if !localOnly() {
			return
		}
		cf := setConfig(func(cc *Config) {
			cc.CAT.Port, cc.CAT.Baud, cc.CAT.StopBits, cc.CAT.RTS, cc.CAT.AutoConnect = m.Port, m.Baud, m.StopBits, m.RTS, m.Auto
		})
		catManualOff.Store(false)
		go func() {
			if err := catConnectProbe(cf.CAT.Port, cf.CAT.Baud, cf.CAT.StopBits, cf.CAT.RTS); err != nil {
				reply(toast("cat_err", err.Error()))
			} else {
				reply(toast("cat_ok", cf.CAT.Port))
			}
		}()
	case "catDisconnect":
		if !localOnly() {
			return
		}
		catUserDisconnect()
	case "catGo": // 1.0.7: przycisk „Połącz CAT” na górnym pasku – zapisane ustawienia
		if !localOnly() {
			return
		}
		catManualOff.Store(false)
		go func() {
			if p, err := catConnectSaved("przycisk"); err != nil {
				reply(toast("cat_err", err.Error()))
			} else {
				reply(toast("cat_ok", p))
			}
		}()
	case "getConfig":
		reply(jsonMsg(map[string]any{"type": "config", "config": PublicConfig(c.Local)}))
	case "cluster":
		if !localOnly() {
			return
		}
		cf := setConfig(func(cc *Config) {
			cc.Cluster.Telnet = boolv(m.Telnet, cc.Cluster.Telnet)
			cc.Cluster.DXSummit = boolv(m.DXSummit, cc.Cluster.DXSummit)
			cc.Cluster.HamQTH = boolv(m.HamQTH, cc.Cluster.HamQTH)
			cc.Cluster.Spothole = boolv(m.Spothole, cc.Cluster.Spothole)
			if m.Node != "" {
				cc.Cluster.Node = cleanStr(m.Node, 80)
			}
			if m.Nodes != nil {
				cc.Cluster.Nodes = m.Nodes
			}
			// 2.0.0: znak tylko w Ustawienia → Stacja i QRZ; pole w klastrze tylko pokazuje znak stacji
			if cc.Station.Call != "" {
				cc.Cluster.Call = cc.Station.Call
			} else if m.Call != "" {
				cc.Cluster.Call = strings.ToUpper(cleanStr(m.Call, 20))
				cc.Station.Call = cc.Cluster.Call
			}
			if m.MaxAge > 0 {
				cc.Cluster.MaxAge = m.MaxAge
			}
		})
		cluster.Restart(cf)
		reply(toast("cluster_ok", ""))
	case "txEnable":
		if !localOnly() {
			return
		}
		if m.On && !m.Confirm {
			reply(toast("tx_confirm", ""))
			return
		}
		if !m.On {
			ptt.ForceOff("nadawanie wyłączone w ustawieniach")
		}
		setConfig(func(cc *Config) {
			cc.TX.Enabled = m.On
			if m.MaxSec > 0 {
				cc.TX.MaxSec = m.MaxSec
			}
			if m.SWRLimit >= 1.5 && m.SWRLimit <= 9.9 {
				cc.TX.SWRLimit = m.SWRLimit
			}
		})
		log.Printf("nadawanie z programu: %v (limit %d s, SWR %.1f)", m.On, getConfig().TX.MaxSec, getConfig().TX.SWRLimit)
	case "remoteCfg":
		if !localOnly() {
			return
		}
		if m.Pin != "" {
			if err := SetPin(m.Pin); err != nil {
				reply(toast("pin_err", err.Error()))
				return
			}
			clients.KickRemote()
			reply(toast("pin_ok", ""))
		}
		allow := boolv(m.AllowTX, getConfig().Remote.AllowTX)
		if allow && !getConfig().Remote.AllowTX && !m.Confirm {
			reply(toast("tx_confirm", "remote"))
			return
		}
		cf := setConfig(func(cc *Config) {
			cc.Remote.Enabled = boolv(m.Remote, cc.Remote.Enabled)
			cc.Remote.AllowTX = allow
			cc.Remote.LAN = boolv(m.LAN, cc.Remote.LAN)
			cc.Remote.AudioU8 = boolv(m.AudioU8, cc.Remote.AudioU8)
			if m.LANPort > 0 {
				cc.Remote.LANPort = m.LANPort
			}
			if m.Value == "logoutAll" {
				cc.Remote.Sessions = nil
			}
		})
		if !cf.Remote.AllowTX {
			if s := ptt.State(); s.On && s.Kind == "remote" {
				ptt.ForceOff("nadawanie zdalne wyłączone")
			}
		}
		if !cf.Remote.Enabled || m.Value == "logoutAll" {
			clients.KickRemote()
		}
		lan.Apply(hangHTTP(buildMux(h)))
		reply(toast("remote_ok", ""))
	case "prefs":
		if c.Local && len(m.UI) > 0 && len(m.UI) < 40000 {
			setConfig(func(cc *Config) { cc.UI = append(json.RawMessage(nil), m.UI...) })
		}
	case "quit":
		if !localOnly() {
			return
		}
		log.Printf("zakończono z okna")
		shutdown("zamknięcie z okna")
		go func() { time.Sleep(200 * time.Millisecond); os.Exit(0) }()
	}
}

func fileExistsAny(p string) bool { _, err := os.Stat(p); return err == nil }

func remoteSpots(spots []Spot, fa uint32) []Spot {
	band := BandOf(float64(fa) / 1000)
	out := make([]Spot, 0, 120)
	for _, sp := range spots {
		if BandOf(float64(sp.Freq)/1000) == band {
			out = append(out, sp)
		}
	}
	if len(out) > 120 {
		sort.Slice(out, func(i, j int) bool { return out[i].Time > out[j].Time })
		out = out[:120]
	}
	return out
}

// txRefusedCheck: radio nie przeszło na nadawanie (np. 11 m poza pasmem amatorskim, TX INHIBIT) –
// czytelny komunikat zamiast cichego braku nadawania.
func txRefusedCheck(c *Client) {
	time.Sleep(1200 * time.Millisecond)
	s := ptt.State()
	if !s.On || s.Owner != c.ID {
		return
	}
	st := cat.State()
	if !st.Connected {
		return
	}
	if st.Inhibit || (st.TX == 0 && !st.RadioTX) {
		ptt.Release(c.ID, "radio odmówiło nadawania")
		f := float64(st.FA) / 1e6
		c.SendText(toast("tx_refused", fmt.Sprintf("%.3f MHz", f)))
	}
}

// httpPortV: faktyczny port lokalnego serwera (okno Telefon/Internet – komenda tailscale serve).
var httpPortV atomic.Int64

func httpPort() int {
	if p := int(httpPortV.Load()); p > 0 {
		return p
	}
	return 8712
}
