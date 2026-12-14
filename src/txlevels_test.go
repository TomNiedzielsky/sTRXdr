// SPDX-License-Identifier: GPL-3.0-only
package main

import "testing"

// 1.1.3: oficjalne CAT MG / PL / AO (0–100), odczyt w pollSlow; bez zapisu przy starcie.
func TestTxLevelCATCommands(t *testing.T) {
	for _, ok := range []string{"MG;", "MG000;", "MG065;", "MG100;", "PL;", "PL001;", "PL065;", "PL100;", "AO;", "AO000;", "AO050;", "AO100;"} {
		if !catAllowedCmd(ok) {
			t.Errorf("oficjalne polecenie odrzucone: %s", ok)
		}
	}
	for _, bad := range []string{"MG255;", "PL000;", "PL255;", "AO101;", "AM050;", "EX030301050;"} {
		if catAllowedCmd(bad) {
			t.Errorf("nielegalne polecenie przepuszczone: %s", bad)
		}
	}
	found := map[string]bool{}
	for _, c := range pollSlow {
		found[c] = true
	}
	for _, c := range []string{"MG;", "PL;", "AO;"} {
		if !found[c] {
			t.Errorf("brak odczytu %s w pollSlow", c)
		}
	}
	if ansKey("AO050") != "AO" || ansKey("PL065") != "PL" || ansKey("MG045") != "MG" {
		t.Fatalf("ansKey: AO=%q PL=%q MG=%q", ansKey("AO050"), ansKey("PL065"), ansKey("MG045"))
	}
}
