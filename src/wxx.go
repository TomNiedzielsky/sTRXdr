// SPDX-License-Identifier: GPL-3.0-only
//
// Zakładka METEO w EMISJE (pomysł Tomka 2.01.2027): odbiór map pogody nadawanych dźwiękiem (pakiet wefax) i dalekopisu
// pogodowego DWD (pakiet rtty, 50 Bd / 450 Hz). Tylko odbiór, niczego nie nadaje. Lista stacji: web/wx.js.
// Gotowe mapy zapisują się same w <dane programu>/mapy (PNG).
package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"sq9tn/strxdr/rtty"
	"sq9tn/strxdr/wefax"
)

const wxLowHz = 1275 // dalekopis: niższy ton; radio stoi 1,5 kHz poniżej częstotliwości stacji, tony 1275 i 1725 Hz

var wxState struct {
	sync.Mutex
	on    bool
	fax   *wefax.Decoder
	tty   *rtty.Decoder // nil = odbieramy mapy
	t     time.Time     // początek bieżącej mapy
	f     uint32
	slant float64
	last  time.Time
}

func wxDir() string {
	d := filepath.Join(dataDir(), "mapy")
	os.MkdirAll(d, 0o755)
	return d
}

func wxStart() {
	wxState.Lock()
	defer wxState.Unlock()
	d := wefax.NewDecoder(16000)
	d.Slant(wxState.slant)
	d.OnStart = func() {
		wxState.t, wxState.f = time.Now().UTC(), rigState().FA
		clients.Broadcast(jsonMsg(map[string]any{"type": "wxStart"}))
	}
	d.OnLine = func(y int, row []uint8) {
		clients.Broadcast(jsonMsg(map[string]any{"type": "wxLine", "y": y, "d": base64.StdEncoding.EncodeToString(row)}))
	}
	d.OnPhase = func() { clients.Broadcast(jsonMsg(map[string]any{"type": "wxImg"})) }
	d.OnEnd = func(rows [][]uint8, real bool) {
		if real && len(rows) >= wefax.MinSave {
			wxSave(rows)
		}
	}
	wxState.fax, wxState.on = d, true
}

func wxStop() {
	wxState.Lock()
	defer wxState.Unlock()
	if wxState.on {
		wxState.fax.End(false)
	}
	wxState.on = false
}

// wxPush: audio odbioru (PCM16 16 kHz z hosta audio).
func wxPush(pcm []int16) {
	wxState.Lock()
	defer wxState.Unlock()
	if !wxState.on || ptt.State().On {
		return
	}
	x := pcmF32(pcm)
	if wxState.tty == nil {
		wxState.fax.Write(x)
		return
	}
	txt := wxState.tty.Push(x)
	if txt != "" || time.Since(wxState.last) > time.Second {
		wxState.last = time.Now()
		clients.Broadcast(jsonMsg(map[string]any{"type": "wxText", "text": txt, "q": wxState.tty.Level()}))
	}
}

func wxPNG(w io.Writer, rows [][]uint8) error {
	g := image.NewGray(image.Rect(0, 0, wefax.Width, max(1, len(rows))))
	for y, r := range rows {
		copy(g.Pix[y*g.Stride:], r)
	}
	return png.Encode(w, g)
}

// wxSave: wołać pod blokadą (stacja i czas bieżącej mapy).
func wxSave(rows [][]uint8) {
	khz := strings.Replace(fmt.Sprintf("%.1f", float64(wxState.f+1900)/1000), ".0", "", 1)
	name := fmt.Sprintf("%s_%s-kHz.png", wxState.t.Format("20060102-150405"), khz)
	f, err := os.Create(filepath.Join(wxDir(), name))
	if err == nil {
		err = wxPNG(f, rows)
		f.Close()
	}
	if err != nil {
		log.Printf("mapa pogody: zapis: %v", err)
		clients.Broadcast(toast("wx_err", err.Error()))
		return
	}
	AppLog("modules", "mapa pogody zapisana: %s (%d linii)", name, len(rows))
	clients.Broadcast(toast("wx_saved", name))
}

// handleWXNow: bieżąca mapa w całości (okno otwarte w trakcie odbioru, po zmianie brzegu lub pochylenia).
func handleWXNow(w http.ResponseWriter, r *http.Request) {
	wxState.Lock()
	var rows [][]uint8
	if wxState.fax != nil {
		for _, l := range wxState.fax.Rows {
			rows = append(rows, append([]uint8(nil), l...))
		}
	}
	wxState.Unlock()
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Rows", fmt.Sprint(len(rows)))
	wxPNG(w, rows)
}

func handleWX(c *Client, cmd string, raw []byte) bool {
	var x struct {
		Kind string  `json:"kind"`
		N    int     `json:"n"`
		V    float64 `json:"v"`
	}
	json.Unmarshal(raw, &x)
	if cmd == "wxFolder" {
		if c.Local {
			openFolder(wxDir())
		}
		return true
	}
	wxState.Lock()
	defer wxState.Unlock()
	if !wxState.on {
		return true
	}
	switch cmd {
	case "wxKind": // wybór stacji: mapa (fax) albo dalekopis (rtty); poprzedni obraz zamykamy
		wxState.fax.End(false)
		wxState.tty = nil
		if x.Kind == "rtty" {
			d := rtty.NewDecoderAs(16000, wxLowHz, 50, 450)
			d.Reverse, d.USOS, d.Squelch = true, false, 0.2 // DWD: Mark niżej, po spacji zostają cyfry
			wxState.tty = d
		}
	case "wxShift":
		wxState.fax.Shift(x.N)
	case "wxSlant":
		if x.V >= -2 && x.V <= 2 {
			wxState.slant = x.V
			wxState.fax.Slant(x.V)
		}
	case "wxSave":
		if rows := wxState.fax.Rows; len(rows) > 0 {
			wxSave(rows)
		}
	default:
		return false
	}
	return true
}
