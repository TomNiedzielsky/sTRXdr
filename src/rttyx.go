// SPDX-License-Identifier: GPL-3.0-only
// 2.2.0 (PLAN-T607 E7): moduł RTTY 45,45 Bd / 170 Hz – własny modem (pakiet rtty), osobne okno w EMISJE.
// Ustawienia radia jak PSK31 (DATA-U, modulacja z USB, pasmo 3000 Hz), nadawanie tą samą ścieżką co PSK31
// (digiTxCheck + digiSendPCM: zgoda na TX, strażnik karty TX, PTT „keyer” z watchdogiem i limitem czasu).
// Dopóki moduł nie jest włączony, dekoder nie istnieje – rttyPush wraca od razu (zero obciążenia CPU).
package main

import (
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"time"

	"sq9tn/strxdr/rtty"
)

const (
	rttyDefaultHz = 2125 // niższy ton (Space przy polaryzacji normalnej), wyższy = +170 Hz (Mark)
	rttyDefaultSq = 0.2  // próg jakości (udział energii tonów); szum pasma 3 kHz ≈ 0,04
	rttyTxAmp     = 0.5  // poziom audio TX (stała obwiednia – jak PSK31, bez przesterowania ALC)
)

var rttyState = struct {
	sync.Mutex
	dec          *rtty.Decoder
	on           bool
	freq, sq     float64
	rev, usos    bool
	txTill, last time.Time
}{freq: rttyDefaultHz, sq: rttyDefaultSq, usos: true}

// rttyApply: bieżące ustawienia do dekodera (wołać pod blokadą).
func rttyApply() {
	if d := rttyState.dec; d != nil {
		d.SetFreq(rttyState.freq)
		d.Reverse, d.USOS, d.Squelch = rttyState.rev, rttyState.usos, rttyState.sq
	}
}

func rttyRxStart() {
	rttyState.Lock()
	defer rttyState.Unlock()
	rttyState.dec = rtty.NewDecoder(16000, rttyState.freq)
	rttyApply()
	rttyState.on = true
}

func rttyRxStop() {
	rttyState.Lock()
	rttyState.on, rttyState.dec = false, nil
	rttyState.Unlock()
}

func rttySending() bool {
	rttyState.Lock()
	defer rttyState.Unlock()
	return time.Now().Before(rttyState.txTill)
}

func rttyPush(pcm []int16) {
	rttyState.Lock()
	if !rttyState.on || rttyState.dec == nil || time.Now().Before(rttyState.txTill) || ptt.State().On {
		rttyState.Unlock()
		return
	}
	txt := rttyState.dec.Push(pcmF32(pcm))
	q := rttyState.dec.Level()
	send := txt != "" || time.Since(rttyState.last) > time.Second
	if send {
		rttyState.last = time.Now()
	}
	rttyState.Unlock()
	if send {
		talkRTTY.hear(txt)
		clients.Broadcast(jsonMsg(map[string]any{"type": "rttyRx", "text": txt, "q": q}))
	}
}

// rttyModulate: tekst → audio wg bieżących ustawień (częstotliwość, REV, USOS).
func rttyModulate(text string) []float32 {
	rttyState.Lock()
	f, usos, rev := rttyState.freq, rttyState.usos, rttyState.rev
	rttyState.Unlock()
	return rtty.Modulate(text, f, 16000, usos, rev)
}

func rttyTx(text string) (float64, error) {
	text = strings.TrimSpace(text)
	if text == "" || len(text) > 300 {
		return 0, errors.New("tekst RTTY: 1–300 znaków")
	}
	sig := rttyModulate(" " + text + " ")
	sec := float64(len(sig)) / 16000
	if err := digiTxCheck("rtty", "RTTY", sec); err != nil {
		return 0, err
	}
	if err := digiSendPCM(sig, rttyTxAmp, "RTTY"); err != nil {
		return 0, err
	}
	rttyState.Lock()
	rttyState.txTill = time.Now().Add(time.Duration((sec + 1.5) * float64(time.Second)))
	rttyState.Unlock()
	AppLog("modules", "RTTY: nadawanie %.0f s", sec)
	return sec, nil
}

func rttyTxStop(why string) {
	rttyState.Lock()
	rttyState.txTill = time.Time{}
	rttyState.Unlock()
	if s := ptt.State(); s.On && s.Kind == "keyer" {
		ptt.Release("keyer", why)
	}
	if h := audio.Host(); h != nil {
		h.SendText(jsonMsg(map[string]any{"type": "keyerStop"}))
	}
}

// rttySelfTest: autotest modemu bez radia – modulator → świeży demodulator z tymi samymi ustawieniami.
func rttySelfTest(text string) string {
	sig := rttyModulate(text)
	rttyState.Lock()
	d := rtty.NewDecoder(16000, rttyState.freq)
	d.Reverse, d.USOS = rttyState.rev, rttyState.usos
	rttyState.Unlock()
	return strings.TrimSpace(d.Push(sig))
}

type rttyCmd struct {
	Text string   `json:"text"`
	Hz   float64  `json:"hz"`
	Sq   *float64 `json:"sq"`
	Rev  *bool    `json:"rev"`
	USOS *bool    `json:"usos"`
}

func handleRTTY(c *Client, cmd string, raw []byte) bool {
	var x rttyCmd
	json.Unmarshal(raw, &x)
	switch cmd {
	case "rttyCfg": // częstotliwość, REV, USOS, squelch – tylko podane pola
		rttyState.Lock()
		if x.Hz >= 300 && x.Hz <= 2700 {
			rttyState.freq = x.Hz
		}
		if x.Sq != nil && *x.Sq >= 0 && *x.Sq <= 1 {
			rttyState.sq = *x.Sq
		}
		if x.Rev != nil {
			rttyState.rev = *x.Rev
		}
		if x.USOS != nil {
			rttyState.usos = *x.USOS
		}
		rttyApply()
		rttyState.Unlock()
	case "rttyTest":
		got := rttySelfTest(x.Text)
		c.SendText(jsonMsg(map[string]any{"type": "rttyTest", "text": got, "ok": got == strings.ToUpper(strings.TrimSpace(x.Text))}))
	case "rttyTx":
		if !c.Local {
			c.SendText(toast("local_only", cmd))
			return true
		}
		sec, err := rttyTx(x.Text)
		if err != nil {
			c.SendText(toast("rtty_err", err.Error()))
			return true
		}
		clients.Broadcast(jsonMsg(map[string]any{"type": "rttyTx", "text": strings.ToUpper(x.Text), "sec": sec}))
	case "rttyStop":
		rttyTxStop("RTTY stop")
		clients.Broadcast(jsonMsg(map[string]any{"type": "rttyTx", "sec": 0}))
	default:
		return false
	}
	return true
}
