// SPDX-License-Identifier: GPL-3.0-only
// 2.0.0: moduł PSK31 (BPSK31, opcjonalnie BPSK63) – odbiór z AFC, nadawanie tekstu jak SSTV/FT8
// (ten sam host audio, PTT „keyer”, limit czasu, zgoda na TX, kontrola trybu DATA i SWR).
package main

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"sync"
	"time"

	"sq9tn/strxdr/psk"
)

func defaultPSKConf() map[string]string {
	c := defaultFT8Conf() // DATA-U, MOD SOURCE = USB, bez NB/DNR/DNF/NAR (bez PR0)
	c["PC"] = "PC030"
	for k, v := range pskPassband() {
		c[k] = v
	}
	return c
}

// pskPassband: 2.0.4 – DATA-U: szerokość 3000 Hz (SH P3=18, Table 3) i DATA SHIFT 1500 Hz (EX010420),
// czyli przepust ok. 0–3000 Hz audio. Wcześniej przy węższym filtrze DATA sygnał na 1000 Hz mógł leżeć poza pasmem.
func pskPassband() map[string]string {
	return map[string]string{"SH0": "SH0018", "EX010420": "EX0104201500"}
}

const (
	pskDefaultHz = 1500 // 2.0.4: środek pasma DATA (DATA SHIFT 1500 Hz)
	pskDefaultSq = 6    // 2.0.4: domyślny squelch SNR (dB, pasmo symbolu); szum gaussowski daje < 6 dB
	pskTxAmp     = 0.5  // 2.0.4: poziom audio TX (PSK31 nie jest stałą obwiednią – bez wysterowania ALC, mniej IMD)
)

var pskState struct {
	sync.Mutex
	dec    *psk.Decoder
	on     bool
	baud   float64
	freq   float64
	txTill time.Time
	last   time.Time
	sq     float64 // 2.0.1: squelch SNR (dB); 0 = tylko blokada spójności/nośnej
	sqSet  bool
}

func pskRxStart() {
	pskState.Lock()
	defer pskState.Unlock()
	if pskState.baud == 0 {
		pskState.baud = 31.25
	}
	if pskState.freq == 0 {
		pskState.freq = pskDefaultHz
	}
	if !pskState.sqSet {
		pskState.sq = pskDefaultSq
	}
	pskState.dec = psk.NewDecoder(16000, pskState.baud, pskState.freq)
	pskState.dec.Squelch = pskState.sq
	pskState.on = true
}

// pskSNRdB: stosunek sygnał/szum dekodera w dB (amplituda); 0 przy braku sygnału.
func pskSNRdB(lvl float64) float64 {
	if lvl <= 1 {
		return 0
	}
	return 20 * math.Log10(lvl)
}

// pskSquelched: true = tekst odrzucony (SNR poniżej progu squelcha; sq<=0 – squelch wyłączony).
func pskSquelched(snr, sq float64) bool { return sq > 0 && snr < sq }

func pskRxStop() { pskState.Lock(); pskState.on = false; pskState.Unlock() }

func pskSending() bool {
	pskState.Lock()
	defer pskState.Unlock()
	return time.Now().Before(pskState.txTill)
}

func pskPush(pcm []int16) {
	pskState.Lock()
	if !pskState.on || pskState.dec == nil || time.Now().Before(pskState.txTill) {
		pskState.Unlock()
		return
	}
	if s := ptt.State(); s.On {
		pskState.Unlock()
		return
	}
	txt := pskState.dec.Push(pcmF32(pcm)) // 2.0.4: dekoder sam blokuje szum, nośną i znaki sterujące
	fr, lvl := pskState.dec.Freq(), pskState.dec.Level()
	snr := pskState.dec.SNR()
	if txt != "" && pskSquelched(snr, pskState.sq) {
		txt = ""
	}
	send := txt != "" || time.Since(pskState.last) > time.Second
	if send {
		pskState.last = time.Now()
	}
	talkPSK.hear(txt)
	m := map[string]any{"type": "pskRx", "text": txt, "freq": int(fr + 0.5), "lvl": lvl, "snr": snr}
	if imd, ok := pskState.dec.IMD(); ok { // 2.0.5: ostatni wiarygodny IMD; brak klucza = „--”
		m["imd"] = imd
	}
	pskState.Unlock()
	if send {
		clients.Broadcast(jsonMsg(m))
	}
}

// digiTxCheck: 2.2.0 – wspólne warunki nadawania tekstu z modułów cyfrowych (PSK31, RTTY): zgoda na TX, host audio,
// wolny nadajnik, limit czasu, aktywny moduł, radio w DATA z modulacją z USB, bez wysokiego SWR, moc ≤ 50 W (emisja ciągła).
func digiTxCheck(mode, name string, sec float64) error {
	cf := getConfig()
	if !cf.TX.Enabled {
		return errTXDisabled
	}
	if audio.Host() == nil {
		return errors.New("brak okna audio na komputerze")
	}
	if s := ptt.State(); s.On || cwSending() || sstvSending() {
		return errTXBusyPTT
	}
	if sec > float64(cf.TX.MaxSec) {
		return fmt.Errorf("tekst %s trwa %.0f s – więcej niż limit nadawania %d s", name, sec, cf.TX.MaxSec)
	}
	if cf.Modes.Active != mode {
		return fmt.Errorf("włącz moduł %s (ustawienia radia jak FT8)", name)
	}
	st := rigState()
	if st.Src == "none" {
		return errNoRig
	}
	if st.Src == "cat" {
		if st.MD != "C" && st.MD != "8" {
			return fmt.Errorf("radio nie jest w trybie DATA (%s conf)", name)
		}
		if v, ok := st.X["EX010414"]; ok && v != "EX0104141" {
			return fmt.Errorf("DATA MOD SOURCE ≠ USB (%s conf)", name)
		}
		if st.HiSWR {
			return errors.New("radio zgłasza wysokie SWR")
		}
		if st.Power > 50 {
			return fmt.Errorf("moc %d W > 50 W (%s to emisja ciągła)", st.Power, name)
		}
	}
	return nil
}

func pskTxCheck(sec float64) error { return digiTxCheck("psk31", "PSK31", sec) }

// digiSendPCM: sygnał (−1…1) × amp → host audio (ramka 'T') z PTT „keyer” – ta sama ścieżka co PSK31/SSTV
// (strażnik karty TX, watchdog PTT, limit czasu nadawania).
func digiSendPCM(sig []float32, amp float64, name string) error {
	pcm := make([]byte, 1+8+2*len(sig))
	pcm[0] = 'T'
	binary.LittleEndian.PutUint64(pcm[1:], 300)
	for i, v := range sig {
		binary.LittleEndian.PutUint16(pcm[9+2*i:], uint16(int16(float64(v)*amp*32767)))
	}
	hst := audio.Host()
	if hst == nil {
		return errors.New("brak hosta audio")
	}
	if err := ptt.Press("keyer", "keyer"); err != nil {
		return err
	}
	if !hst.SendCtl(pcm) {
		ptt.Release("keyer", name+": host nie odebrał sygnału")
		return errors.New("okno audio nie odebrało sygnału " + name)
	}
	return nil
}

// pcmF32: próbki 16-bit → float32 (−1…1) dla dekoderów.
func pcmF32(pcm []int16) []float32 {
	f := make([]float32, len(pcm))
	for i, v := range pcm {
		f[i] = float32(v) / 32768
	}
	return f
}

func pskTx(text string) (float64, error) {
	text = strings.TrimSpace(text)
	if text == "" || len(text) > 500 {
		return 0, errors.New("tekst PSK: 1–500 znaków")
	}
	pskState.Lock()
	baud, fc := pskState.baud, pskState.freq
	pskState.Unlock()
	if baud == 0 {
		baud = 31.25
	}
	if fc == 0 {
		fc = pskDefaultHz
	}
	pskState.Lock()
	if pskState.dec != nil && pskState.on {
		fc = pskState.dec.Freq() // 2.0.4: nadajemy tam, gdzie AFC trzyma korespondenta (jak fldigi), nie tylko w miejscu kliknięcia
	}
	pskState.Unlock()
	sig := psk.Modulate(" "+text+" ", fc, 16000, baud)
	sec := float64(len(sig)) / 16000
	if err := pskTxCheck(sec); err != nil {
		return 0, err
	}
	if err := digiSendPCM(sig, pskTxAmp, "PSK31"); err != nil {
		return 0, err
	}
	pskState.Lock()
	pskState.txTill = time.Now().Add(time.Duration((sec + 1.5) * float64(time.Second)))
	pskState.Unlock()
	AppLog("modules", "PSK31: nadawanie %.0f s na %.0f Hz", sec, fc)
	return sec, nil
}

func pskTxStop(why string) {
	pskState.Lock()
	pskState.txTill = time.Time{}
	pskState.Unlock()
	if s := ptt.State(); s.On && s.Kind == "keyer" {
		ptt.Release("keyer", why)
	}
	if h := audio.Host(); h != nil {
		h.SendText(jsonMsg(map[string]any{"type": "keyerStop"}))
	}
}

type pskCmd struct {
	Text string  `json:"text"`
	Hz   float64 `json:"hz"`
	Baud float64 `json:"baud"`
	Sq   float64 `json:"sq"`
}

func handlePSK(c *Client, cmd string, raw []byte) bool {
	var x pskCmd
	json.Unmarshal(raw, &x)
	reply := func(b []byte) { c.SendText(b) }
	switch cmd {
	case "pskFreq":
		if x.Hz >= 200 && x.Hz <= 2900 {
			pskState.Lock()
			pskState.freq = x.Hz
			if pskState.dec != nil {
				pskState.dec.SetFreq(x.Hz)
			}
			pskState.Unlock()
		}
	case "pskSq":
		if x.Sq >= 0 && x.Sq <= 40 {
			pskState.Lock()
			pskState.sq, pskState.sqSet = x.Sq, true
			if pskState.dec != nil {
				pskState.dec.Squelch = x.Sq
			}
			pskState.Unlock()
		}
	case "pskBaud":
		if x.Baud == 31.25 || x.Baud == 62.5 {
			pskState.Lock()
			pskState.baud = x.Baud
			on := pskState.on
			pskState.Unlock()
			if on {
				pskRxStart()
			}
		}
	case "pskTx":
		if !c.Local {
			reply(toast("local_only", cmd))
			return true
		}
		sec, err := pskTx(x.Text)
		if err != nil {
			reply(toast("psk_err", err.Error()))
			return true
		}
		clients.Broadcast(jsonMsg(map[string]any{"type": "pskTx", "text": strings.ToUpper(x.Text), "sec": sec}))
	case "pskStop":
		pskTxStop("PSK31 stop")
		clients.Broadcast(jsonMsg(map[string]any{"type": "pskTx", "sec": 0}))
	default:
		return false
	}
	return true
}
