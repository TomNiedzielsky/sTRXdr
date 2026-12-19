// SPDX-License-Identifier: GPL-3.0-only
//
// Sterownik Yaesu FT-710: komendy kanoniczne = komendy FT-710 (FT-710 CAT Operation Reference Manual 2306-C).
package main

import "strings"

type ft710Drv struct{ acc []byte }

func (d *ft710Drv) ID() string { return "ft710" }

// yaesuSplit: wspólny podział strumienia Yaesu na odpowiedzi zakończone „;”.
func yaesuSplit(acc *[]byte, in []byte, emit func(string)) {
	for _, b := range in {
		if b == ';' {
			emit(strings.TrimSpace(string(*acc)))
			*acc = (*acc)[:0]
		} else if len(*acc) < 80 {
			*acc = append(*acc, b)
		} else {
			*acc = (*acc)[:0]
		}
	}
}

func (d *ft710Drv) Decode(in []byte, emit func(string)) { yaesuSplit(&d.acc, in, emit) }
func (d *ft710Drv) Reset()                              { d.acc = nil }
func (d *ft710Drv) Init() []byte                        { return nil }
func (d *ft710Drv) Supports(cmd string) bool {
	b := cmdBody(cmd)
	switch {
	case strings.HasPrefix(b, "SH00") && len(b) == 6:
		return atoiDef(b[4:], 99) <= 23 // Table 3: SSB 00–23 (s. 20)
	case strings.HasPrefix(b, "VT"):
		return false // VC TUNE tylko FTDX101D
	case b == "SM1" || b == "RM2" || strings.HasPrefix(b, "AG1"):
		return false // FT-710: SM P1 stałe 0, RM P1=2 nie istnieje (CAT OM)
	}
	return true
}
func (d *ft710Drv) Encode(cmd string) ([]byte, error) {
	if !d.Supports(cmd) {
		return nil, errUnsupported
	}
	return []byte(cmd), nil
}

var ft710SSBW = []int{0, 300, 400, 600, 850, 1100, 1200, 1500, 1650, 1800, 1950, 2100, 2250, 2400, 2450, 2500, 2600, 2700, 2800, 2900, 3000, 3200, 3500, 4000}
var ft710CWW = []int{0, 50, 100, 150, 200, 250, 300, 350, 400, 450, 500, 600, 800, 1200, 1400, 1700, 2000, 2400, 3000, 3200, 3500, 4000}

func (d *ft710Drv) Caps() Caps {
	return Caps{ID: "ft710", Model: "Yaesu FT-710", Proto: "yaesu", MaxW: 100, MinW: 5, Baud: 38400, StopBits: 2, IDs: []string{"0800"},
		Bauds: []int{4800, 9600, 19200, 38400}, SSBW: ft710SSBW, CWW: ft710CWW,
		Att: []string{"OFF", "6 dB", "12 dB", "18 dB"}, Pre: []string{"IPO", "AMP1", "AMP2"}, AGC: []int{0, 1, 2, 3, 4},
		Modes: "123456789ABCDEF", Scope: "ft4222", CWMax: 50, USBVID: "10C4", USBPIDs: []string{"EA70"},
		Has: map[string]bool{"shift": true, "contour": true, "apf": true, "nar": true, "dnf": true, "nb": true, "nbLevel": true,
			"dnr": true, "dnrLevel": true, "agcOff": true, "agcAuto": true, "fine": true, "fast": true, "proc": true, "amc": true,
			"att": true, "pre": true, "split": true, "ftx": true, "atu": true, "cwText": true, "fm": true, "clar": true,
			"bandUpDown": true, "eq": true, "keyerType": true, "bkDelay": true, "meterVdd": true, "meterIdd": true, "spanCtl": true,
			"width": true, "memCh": true, "fmShiftMenu": true, "cwWeight": true, "meterDet": true, "dataNar": true, "txBpf": true},
		IFOut: "", RFOut: "",
		Notes: []string{"Widmo przez USB: układ FT4222 po włączeniu w menu radia SCU-LAN10 = ON (sterownik FTDI D2XX)."},
	}
}
