// SPDX-License-Identifier: GPL-3.0-only
//
// SSTV (1.0.3): moduł obok CW i FT8. Odbiór z audio radia z automatycznym wyborem trybu (nagłówek VIS),
// obraz budowany na żywo; galeria w %APPDATA%\sTRXdr\sstv (PNG + index.json). Nadawanie: tylko gdy
// nadawanie włączone, przez istniejącą ścieżkę PTT „keyer” (watchdog beat, limit czasu, ochrona SWR, Stop).
// Ustawienia radia (SSTV conf) jak FT8 conf: DATA-U, DATA MOD SOURCE = USB – tylko polecenia z CAT OM.
package main

import (
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"sq9tn/strxdr/sstv"
)

func defaultSSTVConf() map[string]string {
	c := defaultFT8Conf() // DATA-U, EX010414 = USB, bez NB/DNR/DNF/NAR (bez PR0), moc nadpisana niżej
	c["PC"] = "PC025"     // SSTV nadaje ciągle do ~2 min: 25 W
	return c
}

type SSTVItem struct {
	File     string `json:"file"`
	T        int64  `json:"t"` // UTC, unix
	F        uint32 `json:"f"`
	Mode     string `json:"mode"`
	W        int    `json:"w"`
	H        int    `json:"h"`
	Complete bool   `json:"complete"`
}

var sstvState struct {
	sync.Mutex
	dec    *sstv.Decoder
	on     bool
	rxMode string
	rxT    time.Time
	rxF    uint32
	lines  int
	txTill time.Time
	txMode string
}

func sstvDir() string {
	d := filepath.Join(dataDir(), "sstv")
	os.MkdirAll(d, 0o755)
	return d
}

var sstvFileRe = regexp.MustCompile(`^[0-9]{8}-[0-9]{6}_[A-Za-z0-9-]+_[0-9]+\.png$`)

func sstvRxStart() {
	sstvState.Lock()
	defer sstvState.Unlock()
	d := sstv.NewDecoder(16000)
	d.OnStart = func(m *sstv.Mode) {
		sstvState.rxMode, sstvState.rxT, sstvState.rxF, sstvState.lines = m.Name, time.Now().UTC(), rigState().FA, 0
		log.Printf("SSTV: odbiór %s (VIS %d)", m.Name, m.VIS)
		clients.Broadcast(jsonMsg(map[string]any{"type": "sstvStart", "mode": m.Name, "w": m.W, "h": m.H, "f": sstvState.rxF, "t": sstvState.rxT.Unix()}))
	}
	d.OnLine = func(y int, row []uint8) {
		sstvState.lines++
		msg := jsonMsg(map[string]any{"type": "sstvLine", "y": y, "d": base64.StdEncoding.EncodeToString(row)})
		clients.Broadcast(msg)
	}
	d.OnEnd = func(m *sstv.Mode, img *sstv.Image, complete bool) {
		lines := sstvState.lines
		it := SSTVItem{T: sstvState.rxT.Unix(), F: sstvState.rxF, Mode: m.Name, W: m.W, H: m.H, Complete: complete}
		if img != nil && lines >= m.H/4 { // zapisz także obraz przerwany, jeśli ma ≥ 1/4 linii
			if err := sstvSave(&it, img); err != nil {
				log.Printf("SSTV: zapis obrazu: %v", err)
			} else {
				setConfig(func(c *Config) { c.SSTV.LastMode = m.Name })
			}
		}
		clients.Broadcast(jsonMsg(map[string]any{"type": "sstvEnd", "item": it, "saved": it.File != ""}))
	}
	d.OnIdle = func(row []uint8) { // 2.0.0: ciągły podgląd przed VIS (szum też), UI rysuje i zawija
		clients.Broadcast(jsonMsg(map[string]any{"type": "sstvIdle", "d": base64.StdEncoding.EncodeToString(row)}))
	}
	d.OnUnknown = sstvUnknown
	sstvState.dec, sstvState.on = d, true
	sstvRxModeMsg("") // po włączeniu modułu zawsze Auto
}

// sstvDelete: usuń obrazy z galerii (tylko nazwy z galerii programu).
func sstvDelete(files []string) int {
	n := 0
	for _, f := range files {
		if !sstvFileRe.MatchString(f) {
			continue
		}
		if os.Remove(filepath.Join(sstvDir(), f)) == nil {
			n++
		}
	}
	return n
}

func sstvRxStop() {
	sstvState.Lock()
	if sstvState.dec != nil && sstvState.dec.Busy() {
		sstvState.dec.Reset()
	}
	sstvState.on = false
	sstvState.Unlock()
}

func sstvSending() bool {
	sstvState.Lock()
	defer sstvState.Unlock()
	return time.Now().Before(sstvState.txTill)
}

// sstvPush: audio odbioru (PCM16 16 kHz z hosta audio).
func sstvPush(pcm []int16) {
	sstvState.Lock()
	defer sstvState.Unlock()
	if !sstvState.on || sstvState.dec == nil || time.Now().Before(sstvState.txTill) {
		return
	}
	if s := ptt.State(); s.On { // własne nadawanie nie trafia do dekodera
		return
	}
	f := make([]float32, len(pcm))
	for i, v := range pcm {
		f[i] = float32(v) / 32768
	}
	sstvState.dec.Write(f)
}

func sstvSave(it *SSTVItem, img *sstv.Image) error {
	t := time.Unix(it.T, 0).UTC()
	name := fmt.Sprintf("%s_%s_%d.png", t.Format("20060102-150405"), strings.ReplaceAll(it.Mode, " ", "-"), it.F/1000)
	rgba := image.NewNRGBA(image.Rect(0, 0, img.W, img.H))
	for y := 0; y < img.H; y++ {
		for x := 0; x < img.W; x++ {
			o := (y*img.W + x) * 3
			rgba.SetNRGBA(x, y, color.NRGBA{img.Pix[o], img.Pix[o+1], img.Pix[o+2], 255})
		}
	}
	f, err := os.Create(filepath.Join(sstvDir(), name))
	if err != nil {
		return err
	}
	if err := png.Encode(f, rgba); err != nil {
		f.Close()
		return err
	}
	f.Close()
	it.File = name
	items := sstvList()
	items = append(items, *it)
	b, _ := json.MarshalIndent(items, "", " ")
	return os.WriteFile(filepath.Join(sstvDir(), "index.json"), b, 0o644)
}

func sstvList() []SSTVItem {
	var items []SSTVItem
	b, err := os.ReadFile(filepath.Join(sstvDir(), "index.json"))
	if err == nil {
		json.Unmarshal(b, &items)
	}
	out := items[:0]
	for _, it := range items {
		if sstvFileRe.MatchString(it.File) && fileExistsAny(filepath.Join(sstvDir(), it.File)) {
			out = append(out, it)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].T > out[j].T })
	return out
}

func handleSSTVFile(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/api/sstv/")
	if !sstvFileRe.MatchString(name) {
		http.Error(w, "zła nazwa", http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	http.ServeFile(w, r, filepath.Join(sstvDir(), name))
}

var errSSTVBusy = errors.New("nadawanie już trwa")

// sstvTxCheck: warunki nadawania SSTV (jak FT8: tryb DATA, MOD SOURCE USB, limit mocy, SWR).
func sstvTxCheck(m *sstv.Mode) error {
	cf := getConfig()
	if !cf.TX.Enabled {
		return errTXDisabled
	}
	if audio.Host() == nil {
		return errors.New("brak okna audio na komputerze")
	}
	if s := ptt.State(); s.On || cwSending() {
		return errTXBusyPTT
	}
	if d := m.DurationSec(); d > float64(cf.TX.MaxSec) {
		return fmt.Errorf("%s trwa %.0f s – więcej niż limit nadawania %d s (Ustawienia → Nadawanie)", m.Name, d, cf.TX.MaxSec)
	}
	if getConfig().Modes.Active != "sstv" {
		return errors.New("włącz moduł SSTV (ustawienia radia SSTV conf)")
	}
	st := rigState()
	if st.Src == "none" {
		return errNoRig
	}
	if st.Src == "cat" {
		if st.MD != "C" && st.MD != "8" {
			return errors.New("radio nie jest w trybie DATA (SSTV conf)")
		}
		if v, ok := st.X["EX010414"]; ok && v != "EX0104141" {
			return errors.New("DATA MOD SOURCE ≠ USB (SSTV conf)")
		}
		if st.HiSWR {
			return errors.New("radio zgłasza wysokie SWR")
		}
	}
	return nil
}

// sstvTx: obraz RGB (wymiary trybu) → sygnał → host audio przez PTT „keyer”.
func sstvTx(modeName string, w, h int, rgb []byte) (float64, error) {
	m := sstv.ByName(modeName)
	if m == nil {
		return 0, errors.New("nieznany tryb SSTV")
	}
	if w != m.W || h != m.H || len(rgb) != w*h*3 {
		return 0, fmt.Errorf("obraz %dx%d, tryb %s wymaga %dx%d", w, h, m.Name, m.W, m.H)
	}
	if err := sstvTxCheck(m); err != nil {
		return 0, err
	}
	sig := sstv.Encode(m, &sstv.Image{W: w, H: h, Pix: rgb}, 16000)
	pcm := make([]byte, 1+8+2*len(sig))
	pcm[0] = 'T'
	binary.LittleEndian.PutUint64(pcm[1:], 300) // start po 300 ms (PTT już włączone)
	for i, v := range sig {
		binary.LittleEndian.PutUint16(pcm[9+2*i:], uint16(int16(v*0.8*32767)))
	}
	hst := audio.Host()
	if hst == nil {
		return 0, errors.New("brak hosta audio")
	}
	if err := ptt.Press("keyer", "keyer"); err != nil {
		return 0, err
	}
	if !hst.SendCtl(pcm) {
		ptt.Release("keyer", "SSTV: host nie odebrał sygnału")
		return 0, errors.New("okno audio nie odebrało sygnału SSTV")
	}
	d := m.DurationSec()
	sstvState.Lock()
	sstvState.txTill, sstvState.txMode = time.Now().Add(time.Duration((d+1.5)*float64(time.Second))), m.Name
	sstvState.Unlock()
	log.Printf("SSTV: nadawanie %s (%.0f s)", m.Name, d)
	return d, nil
}

func sstvTxStop(why string) {
	sstvState.Lock()
	sstvState.txTill = time.Time{}
	sstvState.Unlock()
	if s := ptt.State(); s.On && s.Kind == "keyer" {
		ptt.Release("keyer", why)
	}
	if h := audio.Host(); h != nil {
		h.SendText(jsonMsg(map[string]any{"type": "keyerStop"}))
	}
}

type sstvCmd struct {
	Mode    string   `json:"mode"`
	W       int      `json:"w"`
	H       int      `json:"h"`
	Data    string   `json:"data"` // RGB base64
	File    string   `json:"file"`
	Overlay *bool    `json:"overlay"`
	Files   []string `json:"files"`
}

func handleSSTV(c *Client, cmd string, raw []byte) bool {
	var x sstvCmd
	json.Unmarshal(raw, &x)
	reply := func(b []byte) { c.SendText(b) }
	switch cmd {
	case "sstvList":
		reply(jsonMsg(map[string]any{"type": "sstvList", "items": sstvList(), "last": getConfig().SSTV.LastMode}))
	case "sstvRxReset":
		sstvState.Lock()
		if sstvState.dec != nil && sstvState.dec.Busy() {
			sstvState.dec.Reset()
		}
		sstvState.Unlock()
	case "sstvRxMode":
		sstvSetRxMode(x.Mode)
	case "sstvDel":
		if !c.Local {
			reply(toast("local_only", cmd))
			return true
		}
		n := sstvDelete(x.Files)
		AppLog("modules", "SSTV: usunięto %d obrazów z galerii", n)
		reply(jsonMsg(map[string]any{"type": "sstvList", "items": sstvList(), "last": getConfig().SSTV.LastMode}))
	case "sstvCfg":
		if x.Overlay != nil {
			setConfig(func(cc *Config) { cc.SSTV.Overlay = *x.Overlay })
		}
	case "sstvTx":
		if !c.Local {
			reply(toast("local_only", cmd))
			return true
		}
		rgb, err := base64.StdEncoding.DecodeString(x.Data)
		if err != nil {
			reply(toast("sstv_err", "zły obraz"))
			return true
		}
		d, err := sstvTx(x.Mode, x.W, x.H, rgb)
		if err != nil {
			reply(toast("sstv_err", err.Error()))
			return true
		}
		clients.Broadcast(jsonMsg(map[string]any{"type": "sstvTx", "mode": x.Mode, "sec": d}))
	case "sstvStop":
		sstvTxStop("SSTV stop")
		clients.Broadcast(jsonMsg(map[string]any{"type": "sstvTx", "sec": 0}))
	default:
		return false
	}
	return true
}
