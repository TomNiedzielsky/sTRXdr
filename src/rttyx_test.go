// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"strings"
	"testing"
)

// RTTY: pętla modulator → rttyPush (int16, jak z karty dźwiękowej) → dekoder; autotest modemu; ustawienia.
func TestRTTYModuleLoopback(t *testing.T) {
	rttyState.Lock()
	rttyState.freq, rttyState.rev, rttyState.usos, rttyState.sq = rttyDefaultHz, false, true, rttyDefaultSq
	rttyState.Unlock()
	if rttyState.dec != nil {
		t.Fatal("dekoder istnieje przed włączeniem modułu")
	}
	for _, txt := range []string{"CQ CQ DE SQ9TN 599 599 K", "UR RST 599 JO90MT"} {
		if got := rttySelfTest(txt); got != txt {
			t.Fatalf("autotest: %q != %q", got, txt)
		}
	}
	rttyRxStart()
	defer rttyRxStop()
	sig := rttyModulate("UR RST 599 JO90MT")
	var out strings.Builder
	for i := 0; i < len(sig); i += 320 {
		j := min(i+320, len(sig))
		pcm := make([]int16, j-i)
		for k := range pcm {
			pcm[k] = int16(sig[i+k] * 12000)
		}
		rttyState.Lock()
		out.WriteString(rttyState.dec.Push(pcmF32(pcm)))
		rttyState.Unlock()
	}
	if got := strings.TrimSpace(out.String()); got != "UR RST 599 JO90MT" {
		t.Fatalf("pętla int16: %q", got)
	}
	rttyPush(make([]int16, 320)) // bez klientów – nie może się wywrócić
	if c := modeConf("rtty"); c["MD0"] != modeConf("psk31")["MD0"] || !digitalMode("rtty") || planOnEnter("rtty") {
		t.Fatalf("ustawienia radia RTTY ≠ PSK31: %v", c)
	}
	if err := digiTxCheck("rtty", "RTTY", 1); err == nil {
		t.Fatal("nadawanie bez zgody / modułu powinno być zablokowane")
	}
}
