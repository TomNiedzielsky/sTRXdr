// SPDX-License-Identifier: GPL-3.0-only
// Pierwsze uruchomienie: dopóki użytkownik nie wybierze radia (Config.RadioAsk), program nie szuka widma FT-710
// (biblioteki FTDI), tylko prosi o wybór radia. Wybór = „Zapisz i zastosuj” w Ustawienia → Radio, użycie profilu
// albo połączenie CAT, w którym odpowie FT-710 (radio domyślne).
package main

import (
	"log"
	"time"
)

type PickRadioSource struct{}

func (PickRadioSource) Name() string { return "none" }
func (PickRadioSource) Run(stop <-chan struct{}, h *Hub) {
	h.SetState("wait", "pick_radio", "")
	for !sleepOrStop(stop, 500*time.Millisecond) {
		if st := cat.State(); defaultRadioAnswers(st.Connected, st.ID) {
			setConfig(func(c *Config) { c.RadioAsk = false })
			log.Printf("radio: odpowiada %s – wybór radia potwierdzony", capsOf(getConfig().Radio.Model).Model)
			go h.StartSource(scopeSource())
			return
		}
	}
}

// defaultRadioAnswers: na CAT odpowiada to radio, które jest ustawione w programie.
func defaultRadioAnswers(connected bool, id string) bool {
	if !connected || id == "" {
		return false
	}
	for _, x := range capsOf(getConfig().Radio.Model).IDs {
		if x == id {
			return true
		}
	}
	return false
}
