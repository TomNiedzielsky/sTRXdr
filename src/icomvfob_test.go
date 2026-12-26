// SPDX-License-Identifier: GPL-3.0-only
// Emisja drugiego VFO (MD1): tylko Icom w trybie MAIN; kolejność „Ustaw radio” z panelu FM 10 m.
package main

import (
	"os/exec"
	"testing"
)

func TestMD1OnlyIcom(t *testing.T) {
	fmTestDir(t)
	loadConfig()
	old := getConfig().Radio.Model
	t.Cleanup(func() { // następne testy mają dostać to samo radio co przed tym testem
		rxSub.Store(false)
		setConfig(func(c *Config) { c.Radio.Model = old })
		resetDriver()
	})
	for id, want := range map[string]bool{"ft710": false, "ftdx101d": false, "ic7300": true, "ic7610": true} {
		setConfig(func(c *Config) { c.Radio.Model = id })
		resetDriver()
		for _, s := range []string{"MD1;", "MD14;"} {
			if got := catAllowedSet(s); got != want {
				t.Errorf("%s %s: dozwolone=%v, chcę %v", id, s, got, want)
			}
		}
	}
	d := newIcom(icProf7610, 0)
	rxSub.Store(true)
	if _, err := d.Encode("MD14;"); err == nil {
		t.Error("IC-7610 SUB: MD1 zmieniłoby odbiornik, którym steruje program")
	}
	out := exitSaved("fm", map[string]string{"FA": "FA014074000", "FB": "FB014200000", "MD1": "MD12"}, 29620000)
	if out["FB"] != "" || out["MD1"] != "" || out["FA"] == "" {
		t.Errorf("wyjście w trybie SUB: %v", out)
	}
}

func TestFMIcomJS(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("brak node")
	}
	if out, err := exec.Command("node", "testdata/fmicom_test.js").CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
}
