// SPDX-License-Identifier: GPL-3.0-only
// Testy profili radiostacji (rigprof.go): zapis, przełączanie, auto-zapis profilu w użyciu, usuwanie, JSON.
package main

import (
	"encoding/json"
	"testing"
)

func TestRigProfSaveUse(t *testing.T) {
	c := defaultConfig()
	c.Radio.Model = "ft710"
	c.CAT = CATConf{Port: "COM5", Baud: 38400, StopBits: 1, AutoConnect: true}
	c.Station.Rig = "FT-710"
	c.Modes.FT8Conf = map[string]string{"a": "710"}
	if e := rigProfSave(&c, " FT-710 dom "); e != "" {
		t.Fatal(e)
	}
	if c.RigProf != "FT-710 dom" {
		t.Fatalf("bieżący profil %q", c.RigProf)
	}
	// drugie radio ustawione ręcznie
	switchRadio(&c, "ic7300")
	c.CAT.Port, c.CAT.Baud = "COM9", 115200
	c.Radio.CIVAddr = 0x94
	c.Station.Rig = "IC-7300"
	c.Modes.FT8Conf = map[string]string{"a": "7300"}
	if e := rigProfSave(&c, "IC-7300"); e != "" {
		t.Fatal(e)
	}
	if len(c.RigProfs) != 2 {
		t.Fatalf("profili %d", len(c.RigProfs))
	}
	// przełącz na FT-710
	if e := rigProfUse(&c, "ft-710 DOM"); e != "" {
		t.Fatal(e)
	}
	if c.Radio.Model != "ft710" || c.CAT.Port != "COM5" || c.CAT.Baud != 38400 || c.Station.Rig != "FT-710" || c.RigProf != "FT-710 dom" {
		t.Fatalf("po przełączeniu: %s %+v %s %s", c.Radio.Model, c.CAT, c.Station.Rig, c.RigProf)
	}
	if c.Modes.FT8Conf["a"] != "710" {
		t.Fatalf("FT8 nie z FT-710: %v", c.Modes.FT8Conf)
	}
	// zmiana portu bez zapisu – przy przełączeniu trafia do profilu w użyciu
	c.CAT.Port = "COM6"
	if e := rigProfUse(&c, "IC-7300"); e != "" {
		t.Fatal(e)
	}
	if c.Radio.Model != "ic7300" || c.CAT.Port != "COM9" || c.CAT.Baud != 115200 || c.Modes.FT8Conf["a"] != "7300" {
		t.Fatalf("IC-7300: %s %+v %v", c.Radio.Model, c.CAT, c.Modes.FT8Conf)
	}
	if c.RigProfs[0].CAT.Port != "COM6" {
		t.Fatalf("auto-zapis profilu w użyciu: %q", c.RigProfs[0].CAT.Port)
	}
}

func TestRigProfSweepNeedsConsent(t *testing.T) {
	c := defaultConfig()
	c.Radio.Scope, c.Radio.SweepOK = "sweep", true
	rigProfSave(&c, "A")
	if c.RigProfs[0].Radio.SweepOK {
		t.Fatal("profil nie może pamiętać zgody na sweep")
	}
	c.RigProf = ""
	rigProfUse(&c, "A")
	if c.Radio.SweepOK {
		t.Fatal("po przełączeniu sweep bez ponownej zgody")
	}
}

func TestRigProfErrorsAndDel(t *testing.T) {
	c := defaultConfig()
	if rigProfSave(&c, "   ") != "rp_name_err" {
		t.Fatal("pusta nazwa")
	}
	if rigProfUse(&c, "brak") != "rp_none_err" || rigProfDel(&c, "brak") != "rp_none_err" {
		t.Fatal("brak profilu")
	}
	for i := 0; i < rigProfMax; i++ {
		if e := rigProfSave(&c, string(rune('A'+i))); e != "" {
			t.Fatal(e)
		}
	}
	if rigProfSave(&c, "za dużo") != "rp_max_err" {
		t.Fatal("limit profili")
	}
	if rigProfSave(&c, "B") != "" { // nadpisanie istniejącego mimo limitu
		t.Fatal("nadpisanie")
	}
	c.RigProf = "C"
	if rigProfDel(&c, "c") != "" || len(c.RigProfs) != rigProfMax-1 || c.RigProf != "" {
		t.Fatalf("usuwanie: %d %q", len(c.RigProfs), c.RigProf)
	}
	c.RigProfs[0].Radio.Model = "zle"
	if rigProfUse(&c, "A") != "rp_none_err" {
		t.Fatal("nieznany model w profilu")
	}
}

func TestRigProfJSON(t *testing.T) {
	c := defaultConfig()
	c.CAT.Port = "/dev/ttyUSB0"
	rigProfSave(&c, "Mój FT-710")
	b, _ := json.Marshal(c)
	var d Config
	if err := json.Unmarshal(b, &d); err != nil {
		t.Fatal(err)
	}
	if len(d.RigProfs) != 1 || d.RigProfs[0].CAT.Port != "/dev/ttyUSB0" || d.RigProf != "Mój FT-710" {
		t.Fatalf("JSON: %+v", d.RigProfs)
	}
	pub := rigProfPublic(d)
	if pub[0]["name"] != "Mój FT-710" || pub[0]["port"] != "/dev/ttyUSB0" {
		t.Fatalf("lista: %v", pub)
	}
}

// Polecenie z okna: tylko lokalnie, nie w trakcie modułu (kopia ustawień radia), zapis i przełączenie.
func TestRigProfCmdGuards(t *testing.T) {
	old := getConfig()
	defer setConfig(func(c *Config) { *c = old })
	setConfig(func(c *Config) { c.RigProfs, c.RigProf, c.Modes.Active = nil, "", "" })
	code := func(b []byte) string {
		var m map[string]string
		json.Unmarshal(b, &m)
		return m["code"]
	}
	if m, ok := rigProfCmd(nil, false, []byte(`{"op":"save","name":"A"}`)); ok || code(m) != "local_only" {
		t.Fatal("zdalnie nie wolno")
	}
	if m, ok := rigProfCmd(nil, true, []byte(`{"op":"save","name":"A"}`)); !ok || code(m) != "rp_save_ok" {
		t.Fatalf("zapis: %s", m)
	}
	setConfig(func(c *Config) { c.Modes.Active = "ft8" })
	if m, ok := rigProfCmd(nil, true, []byte(`{"op":"use","name":"A"}`)); ok || code(m) != "rp_mode_err" {
		t.Fatalf("moduł aktywny: %s", m)
	}
	setConfig(func(c *Config) { c.Modes.Active = "" })
	if m, ok := rigProfCmd(nil, true, []byte(`{"op":"use","name":"A"}`)); !ok || code(m) != "rp_use_ok" {
		t.Fatalf("przełączenie: %s", m)
	}
	if m, ok := rigProfCmd(nil, true, []byte(`{"op":"del","name":"A"}`)); !ok || code(m) != "rp_del_ok" || len(getConfig().RigProfs) != 0 {
		t.Fatalf("usuwanie: %s", m)
	}
}
