// Wstęga SSB zgodna z pasmem (zgłoszenie Tomka 2.01.2027: 20 m wracało na LSB, 40 m na USB). Radio pamięta emisję osobno dla
// każdego pasma: gdy program przeskoczy na inne pasmo samą częstotliwością, stara wstęga zostaje tam zapisana i wraca po
// kliknięciu przycisku pasma. Tu: wstęga po przeskoku i prostowanie złego zapisu po przycisku pasma. Zmieniane jest tylko
// SSB (LSB ↔ USB wg ssbMD); CW, DATA, RTTY, AM i FM zostają, gałki radia program nie poprawia.
package main

import (
	"log"
	"strings"
	"sync/atomic"
	"time"
)

// bandSeq: kolejne polecenie użytkownika (pasmo, strojenie, emisja) unieważnia czekające sprawdzenie po przycisku pasma.
var bandSeq atomic.Uint64

// sideFor: emisja do wysłania ("1" LSB, "2" USB), gdy SSB md nie pasuje do pasma hz; "" = nic nie zmieniać.
func sideFor(md string, hz uint32) string {
	if want := strings.TrimPrefix(ssbMD(hz), "MD0"); (md == "1" || md == "2") && hz != 0 && md != want {
		return want
	}
	return ""
}

// tuneUser: strojenie z okna lub telefonu. Przeskok na pasmo z inną wstęgą: najpierw częstotliwość, potem emisja.
// Wstęga wybrana ręcznie na tym samym paśmie zostaje.
func tuneUser(r Rig, hz uint32) error {
	bandSeq.Add(1)
	was := r.State()
	if err := r.Tune(hz); err != nil {
		return err
	}
	// moduł emisji sam ustawił emisję; zaraz po jego włączeniu stan radia pokazuje jeszcze dawne USB (METEO 7880 kHz wpadało w LSB)
	if was.FA == 0 || ssbMD(was.FA) == ssbMD(hz) || getConfig().Modes.Active != "" {
		return nil
	}
	if md := sideFor(was.MD, hz); md != "" {
		return r.SetMode(md)
	}
	return nil
}

// bandUser: przycisk pasma. Radio samo przywołuje częstotliwość i emisję; gdy wróci ze złą wstęgą, program ją prostuje.
func bandUser(r Rig, code string) error {
	seq := bandSeq.Add(1)
	if err := r.Band(code); err != nil {
		return err
	}
	if c, ok := r.(*Cat); ok {
		go c.fixBandSide(seq)
	}
	return nil
}

// bandSettle: tyle czekamy po przycisku pasma, zanim uznamy odczyty za odczyty z nowego pasma.
const bandSettle = 600 * time.Millisecond

func (c *Cat) fixBandSide(seq uint64) {
	time.Sleep(bandSettle)
	from := time.Now()
	c.enqueue("FA;")
	c.enqueue("MD0;")
	for end := from.Add(3 * time.Second); time.Now().Before(end) && bandSeq.Load() == seq; time.Sleep(50 * time.Millisecond) {
		c.mu.Lock()
		fresh, st := c.faAt.After(from) && c.mdAt.After(from), c.st
		c.mu.Unlock()
		if !fresh {
			continue
		}
		if md := sideFor(st.MD, st.FA); md != "" && bandSeq.Load() == seq {
			log.Printf("przycisk pasma: radio wróciło na %d Hz z emisją %s, ustawiam %s", st.FA, st.MD, md)
			c.SetMode(md)
		}
		return
	}
}
