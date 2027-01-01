// SPDX-License-Identifier: GPL-3.0-only
// Co jeszcze nie trafiło na QRZ (3.6): eksport „tylko nowe” i oznaczenie łączności wczytanych z logu QRZ.
// W logu zmieniają się tylko dwa znaczniki (Uploaded, Exp) – dane łączności zostają bez zmian. Testy: lognew_test.go.
package main

import (
	"encoding/json"
	"net/http"
	"strings"
)

// newQSOs: łączności, których nie ma na QRZ ani w poprzednim pliku „tylko nowe”.
func newQSOs(qs []QSO) []QSO {
	var out []QSO
	for _, q := range qs {
		if !q.Uploaded && !q.Exp {
			out = append(out, q)
		}
	}
	return out
}

// markExported: po udanym zapisie pliku; łączność dopisana w międzyczasie zostaje nowa.
func (l *Logbook) markExported(qs []QSO) error {
	ids := map[int64]bool{}
	for _, q := range qs {
		ids[q.ID] = true
	}
	return l.mark(func(q *QSO) bool { c := ids[q.ID] && !q.Exp; q.Exp = q.Exp || c; return c })
}

// markOnQRZ: łączności z pliku pobranego z QRZ, które są w logu (dodane teraz albo wcześniej).
func (l *Logbook) markOnQRZ(qs []QSO) error {
	by := map[string][]QSO{}
	for _, q := range qs {
		c := strings.ToUpper(strings.TrimSpace(q.Call))
		by[c] = append(by[c], q)
	}
	return l.mark(func(q *QSO) bool {
		if q.Uploaded {
			return false
		}
		for _, f := range by[strings.ToUpper(q.Call)] {
			if sameQSO(f, *q) {
				q.Uploaded = true
				return true
			}
		}
		return false
	})
}

func (l *Logbook) mark(fn func(*QSO) bool) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	n := 0
	for i := range l.qsos {
		if fn(&l.qsos[i]) {
			n++
		}
	}
	if n == 0 {
		return nil
	}
	l.ver.Add(1)
	return l.saveLocked()
}

// fromQRZ: plik wygląda na pobrany z QRZ Logbook (własne pola app_qrzlog_…).
func fromQRZ(s string) bool { return strings.Contains(strings.ToLower(s), "qrzlog") }

// handleLogImportQRZ: POST JSON []QSO z wczytanego pliku → uzupełnia numery krajów (fillDXCC) i oznacza łączności jako
// wysłane na QRZ; z „?mark=0” (plik nie z QRZ) tylko numery. Niczego nie dodaje. Odpowiedź: ile łączności dostało numer
// kraju („dxcc”) i ile dalej go nie ma („none”) – dla komunikatu po imporcie.
func handleLogImportQRZ(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost || !isLocalReq(r) {
		http.Error(w, "tylko z komputera (POST)", http.StatusForbidden)
		return
	}
	var qs []QSO
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<20)).Decode(&qs); err != nil {
		http.Error(w, "zły JSON", http.StatusBadRequest)
		return
	}
	n, err := logbook.fillDXCC(qs)
	if err == nil {
		_, err = logbook.fillText(qs) // nazwy ucięte dawnym błędem (logtext.go)
	}
	if err == nil && r.URL.Query().Get("mark") != "0" {
		err = logbook.markOnQRZ(qs)
	}
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	clients.Broadcast(jsonMsg(map[string]any{"type": "logChanged"}))
	json.NewEncoder(w).Encode(map[string]int{"dxcc": n, "none": logbook.noDXCC()})
}
