// SPDX-License-Identifier: GPL-3.0-only
// Asystent fonii (3.3.0): napisy do fragmentu czarnej skrzynki i znaki wywoławcze z mowy (phonetic.go).
//   - POST /api/fonia?model=…&lang=…&f=<Hz> – treść = WAV 16 kHz; odpowiedź {segs:[{a,b,t}], calls:[…]} (tylko z tego komputera)
//   - polecenia foniaMark / foniaDel (cmdx.go) – podpis stacji na widmie i jego usunięcie
//
// Podpis to spot ze źródłem „fonia” w magazynie Clustera, więc sam widać go na wykresie, w 3D, na liście DX i w telefonie.
// Nic nie wysyłamy do Internetu. Używa tego samego programu i modelu co tłumacz mowy (translator.go).
package main

import (
	"encoding/json"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	foniaSrc = "fonia"
	foniaTol = 1500 // Hz: spot klastra „przy tej częstotliwości”
)

// foniaSeg: jedno zdanie z czasem (sekundy od początku fragmentu).
type foniaSeg struct {
	A float64 `json:"a"`
	B float64 `json:"b"`
	T string  `json:"t"`
}

var reSeg = regexp.MustCompile(`^\[(\d+):(\d\d):(\d\d\.\d+) --> (\d+):(\d\d):(\d\d\.\d+)\]\s*(.*)$`)

// parseSegs: wyjście whisper-cli z czasami; opisy dźwięków („[BLANK_AUDIO]”, „(szum)”) pomijamy, zapętlone powtórki łączymy.
func parseSegs(out string) []foniaSeg {
	segs := []foniaSeg{}
	sec := func(h, m, s string) float64 {
		a, _ := strconv.ParseFloat(h, 64)
		b, _ := strconv.ParseFloat(m, 64)
		c, _ := strconv.ParseFloat(s, 64)
		return a*3600 + b*60 + c
	}
	for _, l := range strings.Split(out, "\n") {
		m := reSeg.FindStringSubmatch(strings.TrimSpace(l))
		if m == nil {
			continue
		}
		t := strings.TrimSpace(m[7])
		if t == "" || strings.HasPrefix(t, "[") && strings.HasSuffix(t, "]") || strings.HasPrefix(t, "(") && strings.HasSuffix(t, ")") {
			continue
		}
		s := foniaSeg{sec(m[1], m[2], m[3]), sec(m[4], m[5], m[6]), t}
		if n := len(segs); n > 1 && segs[n-1].T == t && segs[n-2].T == t { // whisper na szumie powtarza jedno zdanie w kółko
			segs[n-1].B = s.B
			continue
		}
		segs = append(segs, s)
	}
	return segs
}

// foniaPrompt: podpowiedź dla whispera – alfabet literowania i cyfry. Bez niej słyszy zwykłe słowa („no member” zamiast „November”);
// pomiar 21.12.2026 na mowie syntetycznej (model base, 72 próbki): 0 → 12 rozpoznanych znaków.
const foniaPrompt = "Alfa Bravo Charlie Delta Echo Foxtrot Golf Hotel India Juliett Kilo Lima Mike November Oscar Papa Quebec Romeo Sierra Tango Uniform Victor Whiskey X-ray Yankee Zulu, one two three four five six seven eight nine zero."

var foniaRunner = func(wav []byte, model, lang string) (string, error) { // podmieniane w testach
	return whisperRun(wav, model, lang, false, 4*time.Minute, "--prompt", foniaPrompt)
}

func handleFonia(w http.ResponseWriter, r *http.Request) {
	if !isLocalReq(r) {
		http.Error(w, "tylko z komputera", http.StatusForbidden)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "POST", http.StatusMethodNotAllowed)
		return
	}
	wav, err := io.ReadAll(http.MaxBytesReader(w, r.Body, bbMaxBytes))
	if _, ok := bbWavOK(wav); err != nil || !ok {
		http.Error(w, "zły WAV", http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	q := r.URL.Query()
	out, err := foniaRunner(wav, q.Get("model"), q.Get("lang"))
	if err != nil {
		json.NewEncoder(w).Encode(map[string]any{"err": err.Error(), "busy": err == errBusyTr})
		return
	}
	segs := parseSegs(out)
	var all []string
	for _, s := range segs {
		all = append(all, s.T)
	}
	f, _ := strconv.ParseUint(q.Get("f"), 10, 32)
	json.NewEncoder(w).Encode(map[string]any{"segs": segs, "calls": foniaCalls(strings.Join(all, " "), uint32(f))})
}

// foniaCalls: znaki z tekstu z podpowiedzią Clustera; bez własnego znaku (to nie korespondent).
func foniaCalls(text string, hz uint32) []CallGuess {
	var near []string
	if hz > 0 {
		near = cluster.Near(hz, foniaTol)
	}
	out := []CallGuess{}
	for _, g := range CallsFromText(text, near) {
		if !sameCall(g.Call, myCall()) {
			out = append(out, g)
		}
	}
	return out
}

// foniaLive: znaki z kolejnych fragmentów tłumacza (ok. 5 s). Znak bywa przecięty między fragmentami, więc doklejamy poprzedni;
// podajemy tylko te, których nie było już w samym poprzednim.
var foniaPrev struct {
	sync.Mutex
	text string
	at   time.Time
	hz   uint32
}

func foniaLive(text string, now time.Time) []CallGuess {
	hz := rigState().FA
	p := &foniaPrev
	p.Lock()
	defer p.Unlock()
	old := ""
	if now.Sub(p.at) < 12*time.Second && p.hz == hz {
		old = p.text
	}
	p.text, p.at, p.hz = text, now, hz
	had := map[string]int{}
	for _, g := range foniaCalls(old, hz) {
		had[g.Call] = g.Sure
	}
	out := []CallGuess{}
	for _, g := range foniaCalls(old+" "+text, hz) {
		if g.Sure > had[g.Call] {
			out = append(out, g)
		}
	}
	return out
}

// foniaMark: podpis stacji na widmie. Zły znak albo częstotliwość = nic.
func foniaMark(call string, hz uint32) {
	call = strings.ToUpper(strings.TrimSpace(call))
	if !callOK(call) || BandOf(float64(hz)/1000) == "" {
		return
	}
	cluster.Del(call, foniaSrc) // stacja się przestroiła – jeden podpis na znak
	e, _ := LookupEntity(call)
	cluster.Add(&Spot{Freq: hz, Call: call, Time: time.Now().UnixMilli(), Src: foniaSrc, Mode: "PHONE", Country: e.Name})
}
