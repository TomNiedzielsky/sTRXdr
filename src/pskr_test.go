package main

import (
	"strings"
	"testing"
	"time"
)

// 3.2.0: PSK Reporter (XML) i RBN (linie DX de) → raporty „kto mnie słyszy”.
const pskrSample = `<?xml version="1.0" encoding="UTF-8"?>
<receptionReports currentSeconds="1800000000">
<lastSequenceNumber value="123"/>
<maxFlowStartSeconds value="1799999990"/>
<receptionReport receiverCallsign="DL1ABC" receiverLocator="JO62QM" senderCallsign="SQ9TN" senderLocator="JO90" frequency="14075123" flowStartSeconds="1799999000" mode="FT8" isSender="1" receiverDXCC="Fed. Rep. of Germany" receiverDXCCCode="DL" sNR="-12" />
<receptionReport receiverCallsign="K1ABC" receiverLocator="FN42" senderCallsign="SQ9TN/P" frequency="14080500" flowStartSeconds="1799999500" mode="FT4" sNR="-20" />
<receptionReport receiverCallsign="OK1XYZ" receiverLocator="JN79" senderCallsign="SP5ABC" frequency="7074000" flowStartSeconds="1799999500" mode="FT8" sNR="0" />
</receptionReports>`

func TestParsePSKR(t *testing.T) {
	r, err := parsePSKR([]byte(pskrSample), "SQ9TN", "JO90")
	if err != nil || len(r) != 2 {
		t.Fatalf("raporty: %v %+v", err, r)
	}
	d := r[0]
	if d.Rx != "DL1ABC" || d.Band != "20m" || d.Mode != "FT8" || d.SNR != -12 || d.Freq != 14075123 || d.T != 1799999000000 || d.Src != "pskr" {
		t.Fatalf("DL1ABC: %+v", d)
	}
	if d.Km < 400 || d.Km > 700 { // JO90 → JO62 ≈ 530 km
		t.Fatalf("odległość DL1ABC: %d", d.Km)
	}
	if r[1].Rx != "K1ABC" || r[1].Mode != "FT4" || r[1].Km < 6000 {
		t.Fatalf("K1ABC (znak /P): %+v", r[1])
	}
	if _, err := parsePSKR([]byte("<html>błąd"), "SQ9TN", "JO90"); err == nil {
		t.Fatal("zepsuty XML ma dać błąd")
	}
}

func TestParseRBN(t *testing.T) {
	now := time.Date(2026, 12, 20, 12, 40, 0, 0, time.UTC)
	h, ok := parseRBN("DX de DK9IP-#:   14025.0  SQ9TN          CW    12 dB  22 WPM  CQ      1234Z", "SQ9TN", "JO90", now)
	if !ok || h.Rx != "DK9IP" || h.Band != "20m" || h.SNR != 12 || h.Mode != "CW" || h.Freq != 14025000 || h.Src != "rbn" {
		t.Fatalf("RBN: %v %+v", ok, h)
	}
	if h.Grid == "" || h.Km == 0 || !strings.Contains(h.Cty, "German") {
		t.Fatalf("RBN bez lokatora/kraju/km: %+v", h)
	}
	if _, ok := parseRBN("DX de DK9IP-#:   14025.0  SP5ABC  CW 12 dB 22 WPM CQ 1234Z", "SQ9TN", "JO90", now); ok {
		t.Fatal("cudzy znak nie jest raportem")
	}
	if _, ok := parseRBN("Please enter your call:", "SQ9TN", "JO90", now); ok {
		t.Fatal("zachęta to nie raport")
	}
}

func TestPskrStore(t *testing.T) {
	p := &pskrSvc{reps: map[string]*HeardRep{}, st: map[string]SrcState{}}
	now := time.Now().UnixMilli()
	p.add(HeardRep{Rx: "DL1ABC", Band: "20", Mode: "FT8", SNR: -10, T: now - 1000})
	p.add(HeardRep{Rx: "DL1ABC", Band: "20", Mode: "FT8", SNR: -5, T: now})                // nowszy zastępuje
	p.add(HeardRep{Rx: "DL1ABC", Band: "20", Mode: "FT8", SNR: -30, T: now - 5000})        // starszy nie
	p.add(HeardRep{Rx: "DL1ABC", Band: "40", Mode: "FT8", SNR: 1, T: now - 2000})          // inne pasmo = osobno
	p.add(HeardRep{Rx: "OLD", Band: "20", Mode: "CW", T: now - 2*pskrKeep.Milliseconds()}) // za stary
	l := p.List()
	if len(l) != 2 || l[0].SNR != -5 || l[1].Band != "40" {
		t.Fatalf("lista: %+v", l)
	}
	if g := latLonToGrid(50.06, 19.94); g != "JO90" {
		t.Fatalf("Kraków → %s", g)
	}
	if !sameCall("SQ9TN/P", "sq9tn") || !sameCall("DL/SQ9TN", "SQ9TN") || sameCall("SQ9TNX", "SQ9TN") || sameCall("", "") {
		t.Fatal("sameCall")
	}
}

// Zgłoszenie Tomka 31.12: „Włącz” w PSKR nic nie robiło – pskrGet i pskrCfg trafiały do modułu PSK31 (wspólny początek „psk”) i ginęły.
func TestPskrCommands(t *testing.T) {
	old := getConfig()
	oldB := pskr.bcast
	t.Cleanup(func() {
		setConfig(func(c *Config) { *c = old })
		pskr.Apply()
		pskr.bcast = oldB
	})
	setConfig(func(c *Config) { c.Pskr.On, c.Station.Call = false, "" }) // bez znaku nic nie wychodzi do internetu
	cl := &Client{Local: true, text: make(chan []byte, 8)}
	for _, on := range []bool{true, false} {
		raw := []byte(`{"cmd":"pskrCfg","pskr":{"on":` + map[bool]string{true: "true", false: "false"}[on] + `}}`)
		if !handleCmdX(nil, cl, &cmdMsg{Cmd: "pskrCfg"}, raw) || getConfig().Pskr.On != on {
			t.Fatalf("pskrCfg on=%v: w ustawieniach %v", on, getConfig().Pskr.On)
		}
	}
	if !handleCmdX(nil, cl, &cmdMsg{Cmd: "pskrGet"}, []byte(`{"cmd":"pskrGet"}`)) || len(cl.text) != 1 {
		t.Fatalf("pskrGet: brak odpowiedzi (%d)", len(cl.text))
	}
}
