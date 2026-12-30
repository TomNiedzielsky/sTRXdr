// SPDX-License-Identifier: GPL-3.0-only
// Hamlib: radio, które nie zna odczytu AF, RF albo SQL (SP7LK 30.12, FT-450D). rigctld ponawia wtedy pytanie ok. 5 s
// i nic innego w tym czasie nie odpowiada, a „CAT” w oknie gasł. Odrzucony odczyt nie jest ponawiany do następnego
// połączenia, a nowe pytania nie idą, dopóki kilka poprzednich czeka na odpowiedź.
package main

import (
	"log"
	"slices"
	"strings"
	"time"
)

// hamlibMaxWait: tyle pytań naraz czeka na odpowiedź rigctld; po hamlibWaitMax bez odpowiedzi pytamy mimo wszystko.
const (
	hamlibMaxWait = 3
	hamlibWaitMax = 10 * time.Second
)

type hamlibSlow struct {
	wait int       // wysłane pytania bez odpowiedzi
	last time.Time // ostatnie wysłanie lub odpowiedź
	bad  []string  // poziomy odrzucone przed chwilą, jeszcze niepotwierdzone (radio mogło być wyłączone)
}

func (s *hamlibSlow) sent(n int) {
	if n > 0 {
		s.wait, s.last = s.wait+n, time.Now()
	}
}

// answered (pod d.mu): koniec odpowiedzi RPRT. Poziom jest wyłączany, gdy zaraz po jego błędzie radio odpowiada na inne pytanie.
func (d *hamlibDrv) answered(hdr string, code int) {
	s := &d.slow
	s.wait, s.last = max(s.wait-1, 0), time.Now()
	lv, level := strings.CutPrefix(hdr, "get_level: ")
	switch {
	case level && code != 0:
		if (lv == "AF" || lv == "RF" || lv == "SQL") && !slices.Contains(s.bad, lv) {
			s.bad = append(s.bad, lv)
		}
	case !strings.HasPrefix(hdr, "get_"):
	case code != 0:
		s.bad = nil // radio nie odpowiada na nic – to nie wina tego odczytu
	default:
		for _, l := range s.bad {
			if d.off == nil {
				d.off = map[string]bool{}
			}
			if !d.off[l] {
				d.off[l] = true
				log.Printf("Hamlib: radio odrzuca odczyt poziomu %s – pomijam go do następnego połączenia", l)
			}
		}
		s.bad = nil
	}
}

// Busy: rigctld nie nadąża z odpowiedziami – odpytywanie czeka (polecenia użytkownika i PTT idą zawsze).
func (d *hamlibDrv) Busy() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.slow.wait >= hamlibMaxWait && time.Since(d.slow.last) < hamlibWaitMax
}
