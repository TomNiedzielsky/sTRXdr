// SPDX-License-Identifier: GPL-3.0-only
//
// Autopołączenie CAT (1.0.7). Wcześniej przy starcie była JEDNA próba z zapisanym portem COM – gdy
// Windows jeszcze nie wystawił portu CP2105 (sterownik/USB gotowy później niż program, radio włączone
// po programie) albo port ma na tym komputerze inny numer COM, próba kończyła się błędem tylko w logu
// i trzeba było łączyć ręcznie. Do tego „Rozłącz” w Ustawieniach po cichu wyłączał zapisane „auto”.
// Teraz: próby co 1,5 s przez pierwsze 15 s, potem co 10 s (radio włączone później też się połączy),
// port wybierany: zapisany, jeśli jest na liście; inaczej CP2105 (VID 10C4, PID EA70) „Enhanced COM
// Port” (port CAT FT-710), a bez nazwy – najniższy numer COM tego układu. Znaleziony port zapisujemy.
// „Rozłącz” wstrzymuje autopołączenie tylko do końca sesji (nie zmienia zapisanego ustawienia).
package main

import (
	"log"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

type portInfo struct {
	Name, VID, PID, Product string
}

var catManualOff atomic.Bool // „Rozłącz” w tej sesji – bez autopołączenia do restartu / ręcznego „Połącz”

func comNum(n string) int {
	n = strings.ToUpper(strings.TrimSpace(n))
	if !strings.HasPrefix(n, "COM") {
		return 1 << 20
	}
	v, err := strconv.Atoi(n[3:])
	if err != nil {
		return 1 << 20
	}
	return v
}

// resolveCatPort: wybór portu CAT (czysta funkcja – testy).
func resolveCatPort(saved string, ports []portInfo) string {
	for _, p := range ports {
		if saved != "" && strings.EqualFold(p.Name, saved) {
			return p.Name
		}
	}
	caps := capsOf(getConfig().Radio.Model) // Yaesu: CP2105 10C4:EA70, IC-7300: CP2102 10C4:EA60
	var cp []portInfo
	for _, p := range ports {
		if !strings.EqualFold(p.VID, caps.USBVID) {
			continue
		}
		ok := p.PID == "" || len(caps.USBPIDs) == 0 // 2.2.2: IC-7300MK2 – sam VID (PID nieznany)
		for _, pid := range caps.USBPIDs {
			ok = ok || strings.EqualFold(p.PID, pid)
		}
		if ok {
			cp = append(cp, p)
		}
	}
	for _, p := range cp {
		if strings.Contains(strings.ToLower(p.Product), "enhanced") {
			return p.Name
		}
	}
	var only []portInfo
	for _, p := range cp {
		if !strings.Contains(strings.ToLower(p.Product), "standard") {
			only = append(only, p)
		}
	}
	if len(only) == 0 {
		return ""
	}
	sort.Slice(only, func(i, j int) bool { // COM wg numeru; poza Windows (równe klucze) wg nazwy: interfejs 0 = Enhanced
		if a, b := comNum(only[i].Name), comNum(only[j].Name); a != b {
			return a < b
		}
		return only[i].Name < only[j].Name
	})
	return only[0].Name
}

var listPortInfo = func() []portInfo {
	out, _ := detailedPorts()
	return out
}

func (c *Cat) isOpen() bool { c.mu.Lock(); defer c.mu.Unlock(); return c.port != nil }

// stale: port otwarty, ale radio milczy i są błędy odczytu (np. radio wyłączone / USB odłączone).
func (c *Cat) stale() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.port != nil && c.st.Err != "" && (c.lastRx.IsZero() || time.Since(c.lastRx) > 10*time.Second)
}

// catConnectSaved: połączenie z zapisanymi ustawieniami (autopołączenie i przycisk „Połącz CAT” u góry).
func catConnectSaved(why string) (string, error) {
	cf := getConfig()
	if cf.Radio.Model == "hamlib" { // 2.2.1 (E8): rigctld zamiast portu COM – tylko w profilu Hamlib
		return "Hamlib", cat.ConnectHamlib(cf.Radio.Hamlib)
	}
	port := resolveCatPort(cf.CAT.Port, listPortInfo())
	if port == "" {
		port = cf.CAT.Port // brak listy (np. inne OS) – spróbuj zapisanego
	}
	rts := cf.CAT.RTS
	if capsOf(cf.Radio.Model).DefaultRTS && !portIsStandard(port, listPortInfo()) {
		rts = true // FTDX101: radio z fabrycznym CAT RTS=ON milczy przy nieaktywnym RTS (OM s. 97)
	}
	if err := catConnectProbe(port, cf.CAT.Baud, cf.CAT.StopBits, rts); err != nil {
		return port, err
	}
	if rts && !cf.CAT.RTS {
		setConfig(func(cc *Config) { cc.CAT.RTS = true })
		cf = getConfig()
	}
	if !strings.EqualFold(port, cf.CAT.Port) {
		log.Printf("CAT (%s): port %s zamiast zapisanego %q – zapisuję", why, port, cf.CAT.Port)
		setConfig(func(cc *Config) { cc.CAT.Port = port })
	}
	return port, nil
}

func catAutoLoop() {
	start := time.Now()
	lastErr := ""
	for {
		wait := 10 * time.Second
		if time.Since(start) < 15*time.Second {
			wait = 1500 * time.Millisecond
		}
		cf := getConfig()
		if cf.CAT.AutoConnect && cf.Remote.Mode != "client" && !catManualOff.Load() && !catProbing.Load() && (!cat.isOpen() || cat.stale()) {
			if p, err := catConnectSaved("auto"); err != nil {
				if err.Error() != lastErr {
					log.Printf("CAT autopołączenie (%s): %v – ponawiam", p, err)
					lastErr = err.Error()
				}
			} else {
				lastErr = ""
			}
		}
		time.Sleep(wait)
	}
}

// catAutoSet: ptaszek „Łącz automatycznie przy starcie”. Do 3.5.1 zapisywał się tylko razem z „Połącz CAT”, więc
// samo zaznaczenie ginęło i po restarcie komputera radio nie łączyło się samo (zgłoszenie 161OS222).
func catAutoSet(on bool) {
	setConfig(func(cc *Config) { cc.CAT.AutoConnect = on })
	log.Printf("CAT: łączenie automatyczne przy starcie: %v", on)
}

// catUserDisconnect: „Rozłącz” w Ustawieniach – TX0, rozłączenie, wstrzymanie autopołączenia do końca sesji.
// (do 1.0.6 kasowało też zapisane „auto”, przez co po restarcie nie było autopołączenia)
func catUserDisconnect() {
	ptt.ForceOff("rozłączenie CAT")
	catManualOff.Store(true)
	cat.Disconnect()
}
