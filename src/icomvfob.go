// SPDX-License-Identifier: GPL-3.0-only
//
// Drugi VFO w Icomach przy przemienniku FM 10 m: radio nadaje na nim (SPLIT), więc moduł ustawia tam także emisję FM,
// a po wyjściu przywraca jego częstotliwość i emisję. Emisja: CI-V 26 01 (IC-7300 Full Manual, rozdz. 19;
// IC-7610 CI-V Reference Guide, s. 13), w programie „MD1”. Yaesu mają przesunięcie w radiu – tu nic nie idzie.
package main

import (
	"fmt"
	"regexp"
	"time"
)

var icVFOBMode = regexp.MustCompile(`^MD1[1-9A-F]?;$`)

// encodeMD1: „MD1” = odczyt, „MD1x” = ustawienie emisji drugiego VFO (26 01 <emisja> <DATA> <filtr>).
func (d *ic7300Drv) encodeMD1(b string) ([]byte, error) {
	if d.sub7610() { // w trybie SUB 26 01 to odbiornik, którym steruje program (MD0)
		return nil, errUnsupported
	}
	if b == "MD1" {
		return d.frame(0x26, []byte{0x01}), nil
	}
	m, fil, data, ok := icModeOf(b[3:])
	if !ok {
		return nil, errUnsupported
	}
	dd := byte(0)
	if data {
		dd = 1
	}
	return d.frame(0x26, []byte{0x01, m, dd, fil}), nil
}

// answerMD1: 26 01 <emisja> [<DATA> <filtr>] → MD1 (nie rusza zapamiętanej emisji głównego VFO).
func answerMD1(p []byte) []string {
	fil := byte(1)
	if len(p) >= 4 {
		fil = p[3]
	}
	if m := canonMode(p[1], fil, len(p) >= 3 && p[2] != 0); m != "" {
		return []string{"MD1" + m}
	}
	return nil
}

// icomVFOB: częstotliwość i emisja drugiego VFO do zapamiętania przy wejściu w FM 10 m (tylko Icom, tryb MAIN).
func icomVFOB() map[string]string {
	out := map[string]string{}
	if !isCIV(curDriver()) || rxSub.Load() {
		return out
	}
	if hz := cat.State().FB; hz > 0 {
		out["FB"] = fmt.Sprintf("FB%09d", hz)
	}
	if v := cat.ReadNow([]string{"MD1;"}, 1500*time.Millisecond)["MD1"]; v != "" {
		out["MD1"] = v
	}
	return out
}
