package main

import "testing"

// 2.0.0: panel FM 10 m – tylko ramki z instrukcji CAT (OS, CT, CN Table 1, EX010318 10 kHz/step)
func TestFM10AllowList(t *testing.T) {
	ok := []string{"MD04;", "FA029620000;", "OS00;", "OS01;", "OS02;", "OS0;", "CT00;", "CT02;", "CT0;", "CN00012;", "CN00049;", "CN00;", "EX0103180100;", "EX0103181000;", "EX0103180000;", "EX010318;"}
	bad := []string{"OS03;", "OS10;", "CT03;", "CT10;", "CN00050;", "CN01012;", "CN10012;", "EX0103180105;", "EX0103181010;", "EX010318100;"}
	for _, s := range ok {
		if !catAllowedSet(s) {
			t.Errorf("powinno przejść: %s", s)
		}
	}
	for _, s := range bad {
		if catAllowedSet(s) {
			t.Errorf("powinno być zablokowane: %s", s)
		}
	}
	for s, k := range map[string]string{"OS02;": "OS0", "CT02;": "CT0", "CN00012;": "CN00", "EX0103180100;": "EX010318"} {
		if g := ansKey(s); g != k {
			t.Errorf("ansKey(%s)=%s, chcę %s", s, g, k)
		}
	}
}
