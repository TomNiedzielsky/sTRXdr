// SPDX-License-Identifier: GPL-3.0-only
//
// 3.0.3 (t1004u/t1005u, zmiana t1037u/t1038u): przycisk „Ustaw zegar radia” – data i godzina UTC komputera do radia,
// tylko na żądanie (bez automatu po połączeniu), przy połączeniu CAT i gdy radio nie nadaje, przez kolejkę CAT.
// DT DATE AND TIME (Set: DT P1 P2…;  P1 0: Date yyyymmdd, 1: Time UTC hhmmss, 24 h) – oficjalne instrukcje CAT:
// FT-710 (v1/ref/ft710cat.txt l. 616), FTDX101 (docs/FTDX101_CAT.txt l. 639), FTDX10 (docs/FTDX10_CAT.txt l. 575).
// Inne radia (IC-7300, FTDX3000, Hamlib) – przycisk ukryty (Caps.Has["clock"]).
package main

import (
	"errors"
	"time"
)

var rigClockModels = map[string]bool{"ft710": true, "ftdx101d": true, "ftdx10": true}

var errClockModel = errors.New("to radio nie ma komendy DT w instrukcji CAT")

// rigClockCmds: DT0 (data) i DT1 (czas) w UTC.
func rigClockCmds(t time.Time) []string {
	u := t.UTC()
	return []string{"DT0" + u.Format("20060102") + ";", "DT1" + u.Format("150405") + ";"}
}

// rigClockSet: wysyła DT tuż przed pełną sekundą (kolejka CAT ok. 55 ms), zwraca ustawiony czas.
func rigClockSet() (string, error) {
	d := cat.curDrv()
	if d == nil || !rigClockModels[d.ID()] {
		return "", errClockModel
	}
	if !cat.isOpen() {
		return "", errNoRig
	}
	busy := func() bool { st := cat.State(); return st.RadioTX || st.TX != 0 || updTxBusy() }
	if busy() {
		return "", errTXBusy
	}
	next := time.Now().Truncate(time.Second).Add(time.Second)
	if w := time.Until(next) - 40*time.Millisecond; w > 0 {
		time.Sleep(w)
	}
	if busy() {
		return "", errTXBusy
	}
	for _, c := range rigClockCmds(next) {
		if err := cat.Set(c); err != nil {
			return "", err
		}
	}
	return next.UTC().Format("2006-01-02 15:04:05") + " UTC", nil
}
