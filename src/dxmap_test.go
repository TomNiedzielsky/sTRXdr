// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"encoding/json"
	"math"
	"testing"
)

func TestDXMapLocate(t *testing.T) {
	lat, lon, ok := gridToLatLon("JO90")
	if !ok || math.Abs(lat-50.5) > 0.01 || math.Abs(lon-19) > 0.01 {
		t.Fatalf("JO90: %v %v %v", lat, lon, ok)
	}
	if _, _, ok := gridToLatLon("ZZ99"); ok {
		t.Fatal("zły lokator przyjęty")
	}
	// Kraków (JO90) – Nowy Jork (FN30): ok. 6800 km (środki pól)
	la2, lo2, _ := gridToLatLon("FN30")
	if d := distKm(lat, lon, la2, lo2); d < 6600 || d > 7000 {
		t.Fatalf("dystans %v", d)
	}
	dataDirOverride = t.TempDir()
	defer func() { dataDirOverride = "" }()
	p, ok := locateCall("DL1ABC", "")
	if !ok || p.Src != "cty" || p.Country == "" || p.Lat < 45 || p.Lat > 56 {
		t.Fatalf("DL z cty.dat: %+v", p)
	}
	p, ok = locateCall("DL1ABC", "JO62qm")
	if !ok || p.Src != "grid" || p.Grid != "JO62QM" {
		t.Fatalf("DL z lokatora: %+v", p)
	}
}

// Stopnie przy każdym znaku (prośba Jeffa): bez lokatora stacji kierunek na środek kraju, z lokatorem i we własnym kraju bez podpowiedzi.
func TestLookupNear(t *testing.T) {
	dataDirOverride = t.TempDir()
	defer func() { dataDirOverride = "" }()
	old := getConfig()
	defer setConfig(func(c *Config) { *c = old })
	set := func(call, grid string) { setConfig(func(c *Config) { c.Station.Call, c.Station.Grid = call, grid }) }
	set("K5AAA", "EM12KX")
	n := withNear(CallInfo{Call: "JA1ABC"}).Near
	if len(n) != 2 || n[0] < 9800 || n[0] > 11200 || n[1] < 305 || n[1] > 330 {
		t.Fatalf("Teksas–Japonia: %v", n)
	}
	for _, ci := range []CallInfo{{Call: "JA1ABC", Grid: "PM95"}, {Call: "W1AW"}, {Call: "SQ9TN/MM"}, {Call: "JA1ABC/AM"}, {Call: "???"}} {
		if n := withNear(ci).Near; n != nil {
			t.Errorf("%+v: %v", ci, n)
		}
	}
	set("K5AAA", "")
	if n := withNear(CallInfo{Call: "JA1ABC"}).Near; n != nil {
		t.Errorf("bez własnego lokatora: %v", n)
	}
	b, _ := json.Marshal(withNear(CallInfo{Call: "W1AW", Name: "Hiram"}))
	c, _ := json.Marshal(CallInfo{Call: "W1AW", Name: "Hiram"})
	if string(b) != string(c) {
		t.Errorf("bez kierunku odpowiedź ma być taka jak dotąd: %s / %s", b, c)
	}
}
