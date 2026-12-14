// SPDX-License-Identifier: GPL-3.0-only
//
// 1.0.4: tryb widma CURSOR usunięty z programu (decyzja SQ9TN: FIX i CENTER wystarczą). Gdy radio zostanie
// przełączone na CURSOR z panelu, program przełącza je na CENTER tym samym oficjalnym poleceniem, którego używa
// przełącznik trybu (SS P2=6 MODE, CAT OM s. 20), i pokazuje krótką informację. Ścieżki FIX/CENTER bez zmian.
package main

import (
	"log"
	"sync"
	"time"
)

var cursorRedirMu sync.Mutex
var cursorRedirAt time.Time

// cursorToCenter: kod trybu CURSOR (bajt kodu ramki) → odpowiadający CENTER.
var cursorToCenter = map[byte]byte{'1': '0', '6': '3', '7': '4', '8': '4'}

// cursorRedirect: dla ramki CURSOR (najwyżej raz na 5 s) wysyła SS06<CENTER>0000; i zwraca true.
func cursorRedirect(f *Frame) bool {
	if f.Family != FamCursor {
		return false
	}
	cursorRedirMu.Lock()
	defer cursorRedirMu.Unlock()
	if time.Since(cursorRedirAt) < 5*time.Second {
		return false
	}
	c, ok := cursorToCenter[f.ScopeCode]
	if !ok {
		c = '4'
	}
	r := curRig()
	if r == nil {
		return false
	}
	cursorRedirAt = time.Now()
	cmd := "SS06" + string(c) + "0000;"
	if err := r.Set(cmd); err != nil {
		log.Printf("widmo CURSOR → CENTER: %v", err)
		return false
	}
	log.Printf("widmo: radio w trybie CURSOR (nieobsługiwany) – przełączam na CENTER: %s", cmd)
	go clients.Broadcast(toast("scope_cursor", ""))
	return true
}
