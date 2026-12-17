package main

import (
	"math/rand"
	"strings"
	"testing"

	"sq9tn/strxdr/psk"
)

// 2.0.4: PSK31 – pasmo DATA-U, squelch domyślny, pętla modulator → szum → demodulator jak w pskPush.

func TestPSKConfPassband(t *testing.T) {
	loadConfig()
	c := modeConf("psk31")
	if c["MD0"] != "MD0C" || c["EX010414"] != "EX0104141" || c["SH0"] != "SH0018" || c["EX010420"] != "EX0104201500" || c["PL"] != "PL001" {
		t.Fatalf("PSK31 conf: %v", c)
	}
	for _, k := range []string{"SH0018;", "EX0104201500;", "MD0C;", "EX0104141;"} {
		if !catAllowedCmd(k) && !catAllowedSet(k) {
			t.Fatalf("polecenie spoza listy CAT: %s", k)
		}
	}
	if catAllowedSet("EX0104203010;") || catAllowedSet("EX010420155;") {
		t.Fatal("DATA SHIFT poza zakresem 0000–3000 / krok 10 Hz")
	}
	if f := modeConf("ft8"); f["SH0"] != "" || f["EX010420"] != "" {
		t.Fatalf("FT8 conf bez zmian: %v", f)
	}
	// zapisana starsza konfiguracja PSK bez SH/DATA SHIFT – dokładamy
	setConfig(func(cc *Config) { cc.Modes.PSKConf = map[string]string{"MD0": "MD0C", "PC": "PC030"} })
	defer setConfig(func(cc *Config) { cc.Modes.PSKConf = nil })
	if c := modeConf("psk31"); c["SH0"] != "SH0018" || c["EX010420"] != "EX0104201500" {
		t.Fatalf("upgrade conf: %v", c)
	}
}

// 11 m: brak blokady z bandplanu – PlanFreq nie przestawia QRG, conf ustawia DATA-U.
func TestPSK11mNoBandBlock(t *testing.T) {
	if f := PlanFreq("psk31", 27255000); f != 0 {
		t.Fatalf("11 m: program nie powinien przestawiać częstotliwości: %d", f)
	}
}

func TestPSKLoopbackServerPath(t *testing.T) {
	pskState.Lock()
	pskState.freq, pskState.baud, pskState.sqSet = 0, 0, false
	pskState.Unlock()
	pskRxStart()
	defer pskRxStop()
	pskState.Lock()
	d := pskState.dec
	if pskState.freq != pskDefaultHz || d.Squelch != pskDefaultSq {
		t.Fatalf("domyślne: %v Hz, sq %v", pskState.freq, d.Squelch)
	}
	pskState.Unlock()
	r := rand.New(rand.NewSource(11))
	sig := psk.Modulate(" CQ DE SQ9TN SQ9TN K ", 1508, 16000, 31.25)
	var out strings.Builder
	block := make([]float32, 320)
	total := 16000*20 + len(sig)
	for p := 0; p < total; p += 320 {
		for i := range block {
			v := r.NormFloat64() * 0.1
			if k := p + i - 16000*10; k >= 0 && k < len(sig) {
				v += float64(sig[k]) * pskTxAmp * 0.14
			}
			block[i] = float32(v)
		}
		pskState.Lock()
		out.WriteString(d.Push(block))
		pskState.Unlock()
	}
	g := out.String()
	t.Logf("odebrano: %q", g)
	if !strings.Contains(g, "DE SQ9TN SQ9TN K") {
		t.Fatalf("pętla: %q", g)
	}
	if strings.TrimSpace(strings.Replace(g, "CQ DE SQ9TN SQ9TN K", "", 1)) != "" && len(g) > 30 {
		t.Fatalf("śmieci ze szumu przed/po sygnale: %q", g)
	}
}

// 3.0.5: FTDX101D i FTDX10 – PSK31 ustawia radio tak samo jak FT8 (DATA-U, MOD SOURCE = USB, PROC),
// a każde polecenie przechodzi przez sterownik i wraca z radia w tej samej postaci (np. MOD SOURCE = dwa menu).
func TestFTDXPSKLikeFT8(t *testing.T) {
	old := getConfig().Radio.Model
	defer func() { setConfig(func(c *Config) { c.Radio.Model = old }); resetDriver() }()
	for _, p := range []*yaesuProf{prof101, prof10} {
		setConfig(func(c *Config) { c.Radio.Model = p.id; c.Modes.FT8Conf, c.Modes.PSKConf = nil, nil })
		resetDriver()
		ft, ps := modeConf("ft8"), modeConf("psk31")
		for _, k := range []string{"MD0", "EX010414", "PL"} {
			if ps[k] == "" || ps[k] != ft[k] {
				t.Fatalf("%s: %s PSK31=%q FT8=%q", p.id, k, ps[k], ft[k])
			}
		}
		for _, v := range ps {
			b, err := newYaesu(p).Encode(v + ";")
			if err != nil {
				t.Fatalf("%s: %s pominięte: %v", p.id, v, err)
			}
			if got := decodeAll(newYaesu(p), b); len(got) != 1 || got[0] != v {
				t.Fatalf("%s: %s → %q → %v", p.id, v, b, got)
			}
		}
	}
}
