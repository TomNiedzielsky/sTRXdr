// SPDX-License-Identifier: GPL-3.0-only
package main

import (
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
