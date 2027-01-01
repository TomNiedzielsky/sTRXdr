// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// dbl: tekst tak, jak podaje go QRZ Logbook – każda litera spoza ASCII jako dwa znaki.
func dbl(s string) string {
	var d strings.Builder
	for _, c := range []byte(s) {
		d.WriteRune(rune(c))
	}
	return d.String()
}

func TestADIFLetters(t *testing.T) {
	for _, s := range []string{"Chynów", "Puławy", "Dąbrowa Górnicza", "Świnoujście", "Castellón de la Plana", "München", "Częstochowa 1", "“Cudzysłów”", "Õ Ä"} {
		for how, v := range map[string]string{"zwykły": s, "QRZ": dbl(s)} {
			for what, n := range map[string]int{"bajty": len(v), "jak QRZ": len(s), "znaki": len([]rune(v))} {
				if how == "zwykły" && what == "jak QRZ" {
					continue
				}
				adi := fmt.Sprintf("<EOH><CALL:5>SO5CW<QSO_DATE:8>20261211<TIME_ON:4>2220<QTH:%d>%s\n<NAME:3>Jan<COUNTRY:6>Poland<EOR>", n, v)
				q := ParseADIF(adi)
				if len(q) != 1 || q[0].QTH != s || q[0].Name != "Jan" || q[0].Country != "Poland" {
					t.Errorf("%s, długość %s: %q → %+v", how, what, s, q)
				}
			}
		}
	}
}

// Zapisany log: całe nazwy poprawione od razu, ucięte uzupełnione z QRZ, ręczne poprawki nietknięte, kopia zrobiona.
func TestLogTextRepair(t *testing.T) {
	old := dataDirOverride
	dataDirOverride = t.TempDir()
	defer func() { dataDirOverride = old }()
	raw := `[{"id":1,"t":1000,"call":"SO5CW","band":"80m","mode":"CW","qth":"ChynÃ�","country":"Poland"},
{"id":2,"t":1000,"call":"SP1A","band":"80m","mode":"CW","qth":"PuÅ` + "\u0082" + `a","name":"Jó"},
{"id":3,"t":1000,"call":"SP2A","band":"80m","mode":"CW","qth":"SulejÃ³w","note":"Łódź, Ä Õ","name":"Måns Å"},
{"id":4,"t":1000,"call":"SP3A","band":"80m","mode":"CW","qth":"LimbuÅ","name":"HyyrÃ¶nmÃ"}]`
	if err := os.WriteFile(logPath(), []byte(raw), 0o644); err != nil {
		t.Fatal(err)
	}
	l := &Logbook{}
	l.Load()
	at := func(call string) QSO {
		for _, q := range l.List() {
			if q.Call == call {
				return q
			}
		}
		return QSO{}
	}
	if q := at("SP2A"); !l.textFixed || q.QTH != "Sulejów" || q.Note != "Łódź, Ä Õ" || q.Name != "Måns Å" {
		t.Fatalf("naprawa całych nazw: %+v", q)
	}
	if at("SO5CW").QTH != "Chyn" || at("SP1A").QTH != "Puła" || at("SP3A").QTH != "Limbu" || at("SP3A").Name != "Hyyrönm" {
		t.Fatalf("resztki liter: %+v", l.List())
	}
	if f, _ := filepath.Glob(filepath.Join(logBackupDir(), "*przed-naprawa-liter.json")); len(f) != 1 {
		t.Fatal("brak kopii sprzed naprawy")
	}
	full := []QSO{{T: 1000, Call: "SO5CW", Band: "80m", Mode: "CW", QTH: "Chynów"}, {T: 1000, Call: "SP1A", Band: "80m", Mode: "CW", QTH: "Puławy", Name: "Józef"},
		{T: 1000, Call: "SP2A", Band: "80m", Mode: "CW", QTH: "Sulejów Łódzki"}, {T: 1000, Call: "SP3A", Band: "80m", Mode: "CW", QTH: "Limbuś", Name: "Hyyrönmäki"}}
	if n, err := l.fillText(full); n != 4 || err != nil {
		t.Fatal("uzupełniono", n, err)
	}
	if at("SO5CW").QTH != "Chynów" || at("SP1A").QTH != "Puławy" || at("SP1A").Name != "Jó" || at("SP2A").QTH != "Sulejów" || at("SP3A").Name != "Hyyrönmäki" {
		t.Fatalf("po uzupełnieniu: %+v", l.List())
	}
	l2 := &Logbook{}
	l2.Load()
	if l2.textFixed {
		t.Fatal("drugi start naprawia jeszcze raz")
	}
}
