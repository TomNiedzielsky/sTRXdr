// SPDX-License-Identifier: GPL-3.0-only
//
// Wspólny interfejs radia: radio przez CAT (cat.go).
package main

import (
	"errors"
	"sync/atomic"
)

// RigState: stan radia (wartości mierników 0–255 jak w CAT; -1 = nieznane).
type RigState struct {
	Src       string            `json:"src"` // cat | none
	Connected bool              `json:"connected"`
	Port      string            `json:"port"`
	Baud      int               `json:"baud"`
	FA        uint32            `json:"fa"`
	FB        uint32            `json:"fb"`
	MD        string            `json:"md"`    // kod trybu CAT (1 LSB, 2 USB, 3 CW-U, …)
	SM        int               `json:"sm"`    // S-metr MAIN (SM0/RM1) – zawsze MAIN, niezależnie od VS
	SMSub     int               `json:"smSub"` // S-metr SUB (FTDX101D), -1 = nieznany
	VS        int               `json:"vs"`    // -1 nieznany, 0 MAIN, 1 SUB (FTDX101D: tylko informacja, program nie przełącza VS)
	PO        int               `json:"po"`
	SWR       int               `json:"swr"`
	ALC       int               `json:"alc"`
	ALCN      uint32            `json:"alcN"` // numer odczytu ALC: AUTO (web/diglevel.js) ścisza tylko po świeżych
	COMP      int               `json:"comp"`
	VDD       int               `json:"vdd"`
	IDD       int               `json:"idd"`
	Width     int               `json:"width"`   // indeks SH 00–23
	Power     int               `json:"power"`   // PC (W)
	Clar      int               `json:"clar"`    // Hz (RIT z IF)
	IFShift   int               `json:"ifShift"` // Hz, polecenie IS
	ClarRX    bool              `json:"clarRx"`
	ClarTX    bool              `json:"clarTx"`
	TX        int               `json:"tx"` // 0 RX, 1 CAT TX, 2 TX z radia (PTT gruszki / MOX)
	Inhibit   bool              `json:"inhibit"`
	HiSWR     bool              `json:"hiSwr"`
	ID        string            `json:"id"`
	IDNote    string            `json:"idNote,omitempty"` // 1.0.2: odpowiedź ID inna niż model wybrany w programie
	Err       string            `json:"err"`
	LastRx    int64             `json:"lastRx"`
	RadioTX   bool              `json:"radioTx"`     // RI P4=1: radio nadaje (także z PTT gruszki / TUNE)
	Tuning    bool              `json:"tuning"`      // RI P6=1: strojenie tunera
	X         map[string]string `json:"x,omitempty"` // stan przełączników (odpowiedzi CAT, catx.go)
}

type Rig interface {
	State() RigState
	Tune(hz uint32) error
	SetMode(code string) error
	SetWidth(idx int) error
	SetPower(w int) error
	SetClar(on bool, hz int) error
	Band(code string) error
	MemRecall(ch int) error
	Set(cmd string) error // ustawienie z białej listy (catx.go)
	Key(on bool) error    // tylko z kontrolera PTT (ptt.go)
}

var errNoRig = errors.New("brak połączenia z radiem (CAT)")
var errTXBusy = errors.New("podczas nadawania nie zmieniamy częstotliwości ani trybu")

// curRig: radio, do którego idą polecenia (CAT). 2.1.0: tryb DEMO usunięty.
var curSource func() string = func() string { return "" }

// rigOverride: tylko testy (nil w programie). Atomowo – gorutyny CW/FT8/mostów czytają je w tle.
var rigOverride atomic.Pointer[rigBox]

type rigBox struct{ Rig }

// setRigOverride: radio testowe zamiast CAT (nil = koniec podmiany).
func setRigOverride(r Rig) {
	if r == nil {
		rigOverride.Store(nil)
		return
	}
	rigOverride.Store(&rigBox{r})
}

func curRig() Rig {
	if o := rigOverride.Load(); o != nil {
		return o.Rig
	}
	if cat.State().Connected {
		return cat
	}
	return nil
}

func rigState() RigState {
	if r := curRig(); r != nil {
		return r.State()
	}
	s := cat.State()
	s.Src = "none"
	return s
}

func validMode(c string) bool {
	return len(c) == 1 && ((c[0] >= '1' && c[0] <= '9') || (c[0] >= 'A' && c[0] <= 'F'))
}
