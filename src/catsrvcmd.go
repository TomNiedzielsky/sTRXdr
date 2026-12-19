// SPDX-License-Identifier: GPL-3.0-only
//
// 3.2.0: serwer CAT – polecenia rigctld (Hamlib NET rigctl) → odpowiedzi. Odczyty z pamięci stanu radia,
// ustawienia tylko gdy wartość się zmienia (częstotliwość, emisja, split, VFO B); PTT w catsrv.go.
package main

import (
	"fmt"
	"log"
	"strconv"
	"strings"
)

// Kody błędów Hamlib: -1 zły parametr, -9 radio odrzuciło, -11 funkcja niedostępna.
const csEINVAL, csERJCTED = "RPRT -1", "RPRT -9"

// csAlias: długie nazwy poleceń rigctld → krótkie.
var csAlias = map[string]string{"\\get_freq": "f", "\\set_freq": "F", "\\get_mode": "m", "\\set_mode": "M",
	"\\get_ptt": "t", "\\set_ptt": "T", "\\get_vfo": "v", "\\set_vfo": "V", "\\get_split_vfo": "s",
	"\\set_split_vfo": "S", "\\get_split_freq": "i", "\\set_split_freq": "I", "\\get_split_mode": "x",
	"\\set_split_mode": "X", "\\quit": "q"}

// csVFOs: nazwy VFO w poleceniach klienta Hamlib (tryb VFO).
var csVFOs = map[string]bool{"VFOA": true, "VFOB": true, "VFOC": true, "currVFO": true, "VFO": true, "MEM": true,
	"Main": true, "Sub": true, "TX": true, "RX": true, "MainA": true, "MainB": true, "SubA": true, "SubB": true}

// csModeWidth: szerokość podawana klientom (tylko informacja – filtra radia nie zmieniamy).
func csModeWidth(m string) int {
	switch m {
	case "CW", "CWR", "RTTY", "RTTYR":
		return 500
	case "AM":
		return 6000
	case "FM", "PKTFM":
		return 12000
	case "AMN":
		return 3000
	case "FMN":
		return 9000
	}
	return 3000
}

// csModeCode: nazwa emisji Hamlib → kod emisji sTRXdr ("" = nieznana).
func csModeCode(name string) string {
	for k, v := range hamlibModes {
		if v == name {
			return k
		}
	}
	return ""
}

// csSplit: czy radio ma włączony SPLIT (odpowiedź ST1 w stanie przełączników).
func csSplit(st RigState) bool { return st.X["ST"] == "ST1" }

// exec: jedno polecenie rigctld → odpowiedź (bez końcowego \n).
func (s *catServer) exec(line string, id int) (string, bool) {
	f := strings.Fields(strings.TrimSpace(line))
	if len(f) == 0 {
		return rprtNI, false
	}
	cmd := f[0]
	if a, ok := csAlias[cmd]; ok {
		cmd = a
	}
	// tryb VFO (\chk_vfo = 1): pierwszy argument to VFO, np. „F VFOB 7076000”, „T VFOA 1”
	vfo := ""
	if cmd != "V" && len(f) > 1 && csVFOs[f[1]] {
		vfo, f = f[1], append(f[:1:1], f[2:]...)
	}
	arg := func(i int) string {
		if len(f) > i {
			return f[i]
		}
		return ""
	}
	// polecenia bez radia
	switch cmd {
	case "q", "Q":
		return "", true
	case "\\chk_vfo":
		return "1", false // jak rigctld -o: klient podaje VFO w poleceniach – VFO A i B (split) bez pomyłek
	case "\\dump_state":
		return csDumpState, false
	case "\\get_powerstat":
		return "1", false
	case "\\get_lock_mode":
		return "0", false
	case "v":
		return "VFOA", false
	case "V":
		return rprtOK, false // VFO wybiera radio/operator
	case "t":
		if s.keyed(id) || rigState().TX != 0 {
			return "1", false
		}
		return "0", false
	case "T":
		on := arg(1) != "" && arg(1) != "0"
		if err := s.setPTT(id, on); err != nil {
			log.Printf("serwer CAT: PTT odrzucone: %v", err)
			return csERJCTED, false
		}
		return rprtOK, false
	case "X":
		return rprtOK, false // emisja nadawania = emisja odbioru (nie zmieniamy VFO B)
	}
	r := curRig()
	if r == nil {
		return rprtErr, false
	}
	st := r.State()
	if vfo == "VFOB" || vfo == "Sub" || (vfo == "TX" && csSplit(st)) { // VFO B = częstotliwość nadawania przy split
		switch cmd {
		case "f":
			cmd = "i"
		case "F":
			cmd = "I"
		case "M":
			return rprtOK, false // emisji VFO B nie zmieniamy
		}
	}
	switch cmd {
	case "f":
		return strconv.FormatUint(uint64(st.FA), 10), false
	case "F":
		hz, ok := csHz(arg(1))
		if !ok {
			return csEINVAL, false
		}
		if hz == st.FA {
			return rprtOK, false
		}
		if err := r.Tune(hz); err != nil {
			log.Printf("serwer CAT: QSY %d Hz odrzucone: %v", hz, err)
			return csERJCTED, false
		}
		return rprtOK, false
	case "m", "x":
		m := hamlibModes[st.MD]
		if m == "" {
			m = "USB"
		}
		return m + "\n" + strconv.Itoa(csModeWidth(m)), false
	case "M":
		if arg(1) == "?" {
			return "AM CW USB LSB RTTY FM CWR RTTYR PKTLSB PKTUSB PKTFM FMN AMN", false
		}
		code := csModeCode(strings.ToUpper(arg(1)))
		if code == "" {
			return csEINVAL, false
		}
		if code == st.MD {
			return rprtOK, false
		}
		if err := r.SetMode(code); err != nil {
			log.Printf("serwer CAT: emisja %s odrzucona: %v", arg(1), err)
			return csERJCTED, false
		}
		return rprtOK, false
	case "s":
		if csSplit(st) {
			return "1\nVFOB", false
		}
		return "0\nVFOA", false
	case "S":
		on := arg(1) != "" && arg(1) != "0"
		if on == csSplit(st) {
			return rprtOK, false
		}
		v := "ST0;"
		if on {
			v = "ST1;"
		}
		if err := r.Set(v); err != nil {
			log.Printf("serwer CAT: SPLIT odrzucony: %v", err)
			return csERJCTED, false
		}
		return rprtOK, false
	case "i":
		return strconv.FormatUint(uint64(st.FB), 10), false
	case "I":
		hz, ok := csHz(arg(1))
		if !ok {
			return csEINVAL, false
		}
		if hz == st.FB {
			return rprtOK, false
		}
		if err := r.Set(fmt.Sprintf("FB%09d;", hz)); err != nil {
			log.Printf("serwer CAT: VFO B %d Hz odrzucone: %v", hz, err)
			return csERJCTED, false
		}
		return rprtOK, false
	}
	return rprtNI, false
}

// csHz: częstotliwość z polecenia ("14074000" albo "14074000.000000"); 30 kHz–470 MHz, dokładniej sprawdza radio.
func csHz(a string) (uint32, bool) {
	hz, err := strconv.ParseFloat(a, 64)
	if err != nil || hz < 30e3 || hz > 470e6 {
		return 0, false
	}
	return uint32(hz + 0.5), true
}

// csDumpState: opis „radia” dla klienta Hamlib (protokół 1, model 2 = NET rigctl), zakres 30 kHz–470 MHz,
// emisje AM CW USB LSB RTTY FM CWR RTTYR PKTLSB PKTUSB PKTFM FMN AMN (maska 0x20201dbf), bez poziomów i funkcji;
// na końcu klucze „nazwa=wartość” i „done” jak w rigctld 4.5 (bez nich klient Hamlib czeka i kończy błędem).
const csDumpState = "1\n2\n0\n" +
	"30000.000000 470000000.000000 0x20201dbf -1 -1 0x3 0x3\n0 0 0 0 0 0 0\n" +
	"30000.000000 470000000.000000 0x20201dbf 5000 100000 0x3 0x3\n0 0 0 0 0 0 0\n" +
	"0x20201dbf 1\n0 0\n" +
	"0x20201dbf 3000\n0 0\n" +
	"0\n0\n0\n0\n\n\n0x0\n0x0\n0x0\n0x0\n0x0\n0x0\n" +
	"vfo_ops=0x0\nptt_type=0x1\ntargetable_vfo=0x3\nhas_set_vfo=0\nhas_get_vfo=1\nhas_set_freq=1\nhas_get_freq=1\n" +
	"has_set_conf=0\nhas_get_conf=0\nhas_power2mW=0\nhas_mW2power=0\ntimeout=0\nrig_model=2\ndone"
