// SPDX-License-Identifier: GPL-3.0-only
//
// 1.0.2: gdy radio Yaesu po połączeniu w ogóle nie odpowiada (np. FTDX101D z fabrycznym „CAT RTS = ON” przy wyłączonej
// linii RTS w porcie, albo inna prędkość / bity stopu), program sam próbuje kilku ustawień portu i zapamiętuje te,
// przy których radio odpowiada. Dotyczy tylko protokołu Yaesu; DTR zawsze wyłączony, RTS włączany tylko na porcie
// innym niż „Standard” (Standard = PTT/kluczowanie, instrukcja FTDX101 – dwa porty COM).
package main

import (
	"fmt"
	"log"
	"strings"
	"sync/atomic"
	"time"
)

var catProbing atomic.Bool

type catVariant struct {
	Baud, Stop int
	RTS        bool
}

func (v catVariant) String() string {
	return fmt.Sprintf("%d bd, stop %d, RTS %v", v.Baud, v.Stop, v.RTS)
}

// catVariants: kolejność prób po braku odpowiedzi (bez ustawienia bazowego). Najpierw ta sama prędkość (RTS, bity stopu),
// potem pozostałe prędkości z listy radia. allowRTS=false (port „Standard”): RTS zostaje wyłączony.
func catVariants(base catVariant, bauds []int, allowRTS bool) []catVariant {
	other := 3 - base.Stop
	var out []catVariant
	add := func(v catVariant) {
		if v == base || (v.RTS && !allowRTS) {
			return
		}
		for _, o := range out {
			if o == v {
				return
			}
		}
		out = append(out, v)
	}
	add(catVariant{base.Baud, base.Stop, !base.RTS})
	add(catVariant{base.Baud, other, base.RTS})
	add(catVariant{base.Baud, other, !base.RTS})
	for i := len(bauds) - 1; i >= 0; i-- { // od największej: 38400, 19200, 9600, 4800
		b := bauds[i]
		if b == base.Baud {
			continue
		}
		add(catVariant{b, 1, allowRTS})
		add(catVariant{b, 2, allowRTS})
	}
	return out
}

// hasReply: radio odpowiedziało jakąkolwiek ramką od ostatniego Connect.
func (c *Cat) hasReply() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.port != nil && !c.lastRx.IsZero()
}

func (c *Cat) waitReply(d time.Duration) bool {
	end := time.Now().Add(d)
	for time.Now().Before(end) {
		if c.hasReply() {
			return true
		}
		if catManualOff.Load() {
			return false
		}
		time.Sleep(50 * time.Millisecond)
	}
	return c.hasReply()
}

// portIsStandard: port „Standard” CP2105 (PTT/kluczowanie) – na nim nie ruszamy RTS.
func portIsStandard(port string, ports []portInfo) bool {
	for _, p := range ports {
		if strings.EqualFold(p.Name, port) && strings.Contains(strings.ToLower(p.Product), "standard") {
			return true
		}
	}
	return false
}

// catConnectProbe: Connect z zapisanymi ustawieniami + w tle próby innych ustawień, jeśli radio Yaesu milczy.
func catConnectProbe(port string, baud, stop int, rts bool) error {
	if cf := getConfig(); cf.Radio.Model == "hamlib" { // 2.2.1 (E8): profil Hamlib – port COM ustawia się w Ustawienia → Radio
		return cat.ConnectHamlib(cf.Radio.Hamlib)
	}
	// 1.0.4: radia z fabrycznym „CAT RTS = ON” (FTDX101D) na porcie Enhanced zawsze z aktywnym RTS – przy CAT RTS = OFF w radiu
	// aktywny RTS nic nie zmienia, a zapisane „RTS false” (stary zapis, ręczne połączenie bez ptaszka) dawało ciszę.
	if k := capsOf(getConfig().Radio.Model); k.Proto == "yaesu" && k.DefaultRTS && !rts && !portIsStandard(port, listPortInfo()) {
		diagf("RTS wymuszony na true (radio %s, port %s nie jest „Standard”; zapisane było false)", k.Model, port)
		rts = true
	}
	err := cat.Connect(port, baud, stop, rts)
	// 2.0.0 (log t536): „Serial port busy” zaraz po własnym rozłączeniu (Windows zwalnia port z opóźnieniem) – krótkie ponowienia;
	// jeśli nadal zajęty – czytelny komunikat, że port trzyma inny program (np. s710dr).
	for i := 0; i < 3 && err != nil && portBusyErr(err); i++ {
		diagf("Connect %s: port zajęty – ponawiam za 0,7 s (%d/3)", port, i+1)
		time.Sleep(700 * time.Millisecond)
		err = cat.Connect(port, baud, stop, rts)
	}
	if err != nil {
		diagf("Connect %s %d bd stop %d RTS %v: BŁĄD %v", port, baud, stop, rts, err)
		if portBusyErr(err) {
			return fmt.Errorf("port %s jest zajęty przez inny program (np. s710dr, WSJT-X, N1MM, drugie okno sTRXdr) – zamknij go i kliknij Połącz CAT / port %s is used by another program (e.g. s710dr) – close it and connect again", port, port)
		}
		return err
	}
	if capsOf(getConfig().Radio.Model).Proto == "yaesu" {
		go catProbe(port, catVariant{baud, stop, rts})
	}
	return nil
}

func catProbe(port string, base catVariant) {
	if !catProbing.CompareAndSwap(false, true) {
		return
	}
	defer catProbing.Store(false)
	if cat.waitReply(2 * time.Second) {
		return
	}
	caps := capsOf(getConfig().Radio.Model)
	allowRTS := !portIsStandard(port, listPortInfo())
	vars := catVariants(base, caps.Bauds, allowRTS)
	log.Printf("CAT: radio nie odpowiada na %s – próbuję %d innych ustawień portu", base, len(vars))
	for _, v := range vars {
		if catManualOff.Load() || getConfig().Radio.Model != caps.ID {
			return
		}
		cat.Disconnect()
		time.Sleep(400 * time.Millisecond) // Windows: uchwyt poprzedniego otwarcia zamyka się z opóźnieniem
		diagf("PRÓBA ustawień portu: %s", v)
		if err := cat.Connect(port, v.Baud, v.Stop, v.RTS); err != nil {
			diagf("PRÓBA %s: błąd otwarcia %v", v, err)
			continue
		}
		if cat.waitReply(1500 * time.Millisecond) {
			log.Printf("CAT: radio odpowiada przy ustawieniach %s – zapisuję", v)
			setConfig(func(cc *Config) { cc.CAT.Baud, cc.CAT.StopBits, cc.CAT.RTS = v.Baud, v.Stop, v.RTS })
			return
		}
	}
	if catManualOff.Load() {
		return
	}
	_ = cat.Connect(port, base.Baud, base.Stop, base.RTS)
	cat.mu.Lock()
	cat.st.IDNote = fmt.Sprintf("radio nie odpowiada (sprawdzono %d ustawień portu %s) – patrz Ustawienia → CAT", len(vars)+1, port)
	cat.mu.Unlock() // celowo nie w st.Err: Err uruchamia ponowne łączenie (stale) i kolejne próby w pętli
	log.Printf("CAT: %s", cat.State().IDNote)
}

// idMismatchNote: opis niezgodności odpowiedzi ID z modelem wybranym w programie ("" = zgodne / nieznane).
func idMismatchNote(d Driver, id string) string {
	if d == nil {
		return ""
	}
	caps := d.Caps()
	if len(caps.IDs) == 0 {
		return ""
	}
	for _, x := range caps.IDs {
		if x == id {
			return ""
		}
	}
	got := map[string]string{"0681": "FTDX101D", "0682": "FTDX101MP", "0800": "FT-710"}[id]
	if got != "" {
		return fmt.Sprintf("radio odpowiada ID%s (%s), a w programie wybrano %s", id, got, caps.Model)
	}
	return fmt.Sprintf("radio odpowiada ID%s, oczekiwano %s dla %s", id, strings.Join(caps.IDs, "/"), caps.Model)
}

// portBusyErr: port COM otwarty przez inny proces (go.bug.st/serial: „Serial port busy”; Windows: Access is denied).
func portBusyErr(err error) bool {
	l := strings.ToLower(err.Error())
	return strings.Contains(l, "busy") || strings.Contains(l, "access is denied") || strings.Contains(l, "odmowa dostępu")
}
