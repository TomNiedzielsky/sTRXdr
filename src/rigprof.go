// SPDX-License-Identifier: GPL-3.0-only
// sTRXdr 3.2.0: profile radiostacji – zapisane ustawienia kilku transceiverów (model, CI-V, widmo/SDR, Hamlib,
// port i prędkość CAT, port CW, RIG/ANT/PWR) i przełączanie jednym wyborem. Ustawienia modułów (FT8, CW, …)
// i tak są pamiętane osobno dla każdego modelu (switchRadio). Przy przełączeniu bieżące ustawienia zapisują się
// najpierw w profilu, który był w użyciu – nic się nie gubi.
package main

import (
	"encoding/json"
	"log"
	"strings"
	"time"
)

const rigProfMax = 20 // najwięcej profili

// RigProfile: jeden zapisany transceiver.
type RigProfile struct {
	Name   string    `json:"name"`
	Radio  RadioConf `json:"radio"`
	CAT    CATConf   `json:"cat"`
	CWPort string    `json:"cwPort,omitempty"`
	Rig    string    `json:"rig,omitempty"`
	Ant    string    `json:"ant,omitempty"`
	Pwr    string    `json:"pwr,omitempty"`
}

// rigProfSnap: profil z bieżących ustawień.
func rigProfSnap(c *Config, name string) RigProfile {
	r := c.Radio
	r.SweepOK, r.InstStamp = false, ""
	return RigProfile{Name: name, Radio: r, CAT: c.CAT, CWPort: c.CW.Port, Rig: c.Station.Rig, Ant: c.Station.Ant, Pwr: c.Station.Pwr}
}

// rigProfFind: indeks profilu o nazwie (bez rozróżniania wielkości liter) albo -1.
func rigProfFind(c *Config, name string) int {
	for i, p := range c.RigProfs {
		if strings.EqualFold(p.Name, name) {
			return i
		}
	}
	return -1
}

// rigProfName: nazwa po oczyszczeniu (1–40 znaków).
func rigProfName(s string) string { return cleanStr(strings.TrimSpace(s), 40) }

// rigProfSave: zapisuje bieżące ustawienia jako profil (ta sama nazwa = nadpisanie) i ustawia go jako bieżący.
func rigProfSave(c *Config, name string) string {
	name = rigProfName(name)
	if name == "" {
		return "rp_name_err"
	}
	p := rigProfSnap(c, name)
	if i := rigProfFind(c, name); i >= 0 {
		c.RigProfs[i] = p
	} else {
		if len(c.RigProfs) >= rigProfMax {
			return "rp_max_err"
		}
		c.RigProfs = append(c.RigProfs, p)
	}
	c.RigProf = name
	return ""
}

// rigProfUse: przełącza ustawienia na profil (najpierw zapis bieżących do profilu w użyciu).
func rigProfUse(c *Config, name string) string {
	i := rigProfFind(c, name)
	if i < 0 {
		return "rp_none_err"
	}
	p := c.RigProfs[i]
	if !validRadio(p.Radio.Model) {
		return "rp_none_err"
	}
	if j := rigProfFind(c, c.RigProf); j >= 0 && j != i {
		c.RigProfs[j] = rigProfSnap(c, c.RigProfs[j].Name)
	}
	switchRadio(c, p.Radio.Model) // konfiguracje modułów nowego modelu
	sw := c.Radio.Sweep
	c.Radio = p.Radio
	c.Radio.Sweep = sw
	c.Radio.SweepOK = false // sweep przestraja VFO – zawsze ponowna zgoda w Ustawienia → Radio
	c.CAT = p.CAT
	c.CW.Port = p.CWPort
	c.Station.Rig, c.Station.Ant, c.Station.Pwr = p.Rig, p.Ant, p.Pwr
	c.RigProf = p.Name
	c.RadioAsk = false
	return ""
}

// rigProfDel: usuwa profil (ustawienia programu zostają bez zmian).
func rigProfDel(c *Config, name string) string {
	i := rigProfFind(c, name)
	if i < 0 {
		return "rp_none_err"
	}
	c.RigProfs = append(c.RigProfs[:i:i], c.RigProfs[i+1:]...)
	if strings.EqualFold(c.RigProf, name) {
		c.RigProf = ""
	}
	return ""
}

// rigProfPublic: lista dla okna (nazwa, model, port).
func rigProfPublic(c Config) []map[string]any {
	out := []map[string]any{}
	for _, p := range c.RigProfs {
		port := p.CAT.Port
		if p.Radio.Model == "hamlib" {
			port = p.Radio.Hamlib.Port
		}
		out = append(out, map[string]any{"name": p.Name, "model": capsOf(p.Radio.Model).Model, "port": port})
	}
	return out
}

// rigProfCmd: polecenie z okna {cmd:"rigProf", op:"save"|"use"|"del", name}; tylko z komputera przy radiu.
// ok = ustawienia zmienione (okno dostaje nową konfigurację).
func rigProfCmd(h *Hub, local bool, raw []byte) (msg []byte, ok bool) {
	var x struct{ Op, Name string }
	json.Unmarshal(raw, &x)
	if !local {
		return toast("local_only", "rigProf"), false
	}
	old := getConfig()
	if x.Op == "use" && ptt.State().On {
		return toast("rp_tx_err", ""), false // nie przełączamy radia w trakcie nadawania
	}
	if x.Op == "use" && old.Modes.Active != "" {
		return toast("rp_mode_err", old.Modes.Active), false // moduł (FT8/CW…) trzyma kopię ustawień radia – najpierw wyłączyć
	}
	wasOpen := cat.isOpen()
	code := ""
	cf := setConfig(func(cc *Config) {
		switch x.Op {
		case "save":
			code = rigProfSave(cc, x.Name)
		case "use":
			code = rigProfUse(cc, x.Name)
		case "del":
			code = rigProfDel(cc, x.Name)
		default:
			code = "rp_none_err"
		}
	})
	if code != "" {
		return toast(code, x.Name), false
	}
	if x.Op == "use" {
		log.Printf("profil radiostacji: %s (%s, %s)", cf.RigProf, cf.Radio.Model, cf.CAT.Port)
		resetDriver()
		catManualOff.Store(false)
		if wasOpen || cf.CAT.AutoConnect {
			go func() {
				if wasOpen {
					cat.Disconnect()
					time.Sleep(300 * time.Millisecond)
				}
				if p, err := catConnectSaved("profil"); err != nil {
					log.Printf("CAT po zmianie profilu (%s): %v", p, err)
					clients.Broadcast(toast("cat_err", err.Error()))
				} else {
					clients.Broadcast(toast("cat_ok", p))
				}
			}()
		}
		if h != nil && h.SourceName() != "replay" && (old.RadioAsk || old.Radio.Model != cf.Radio.Model || old.Radio.Scope != cf.Radio.Scope ||
			old.Radio.SDR != cf.Radio.SDR || old.Radio.Acc != cf.Radio.Acc || old.CAT.Port != cf.CAT.Port) {
			go h.StartSource(scopeSource())
		}
	}
	done := map[string]string{"save": "rp_save_ok", "use": "rp_use_ok", "del": "rp_del_ok"}[x.Op]
	return toast(done, x.Name), true
}
