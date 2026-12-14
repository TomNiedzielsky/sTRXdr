// SPDX-License-Identifier: GPL-3.0-only
package main

// t507: funkcje s710dr 2.1.1 na każdym radiu – warstwa komend (symulacja bez radia).
// Moduły FT8/PSK31/SSTV/CW/FM: konfiguracja modułu przechodzi przez Supports/Encode radia; musi zostać emisja (MD0)
// i nic nie może być odrzucone przy wysyłaniu. Funkcje bez odpowiednika (np. EX w PSK na IC-7300) są pomijane, moduł działa.
import (
	"fmt"
	"os"
	"sort"
	"strings"
	"testing"
)

func TestFunctionsPerRadio(t *testing.T) {
	old := getConfig()
	defer func() { setConfig(func(c *Config) { *c = old }); resetDriver() }()
	var rep []string
	for _, id := range []string{"ft710", "ftdx101d", "ic7300"} {
		setConfig(func(c *Config) { switchRadio(c, id) })
		resetDriver()
		d := curDriver()
		for _, m := range []string{"ft8", "psk31", "sstv", "cw", "fm"} {
			conf := modeConf(m)
			if _, ok := conf["MD0"]; !ok && m != "cw" {
				t.Errorf("%s %s: brak emisji MD0 w konfiguracji modułu (%v)", id, m, conf)
			}
			var keys []string
			for k, v := range conf {
				if _, err := d.Encode(v + ";"); err != nil {
					t.Errorf("%s %s: %s nie da się wysłać: %v", id, m, v, err)
				}
				keys = append(keys, k)
			}
			sort.Strings(keys)
			rep = append(rep, fmt.Sprintf("%-8s %-5s %s", id, m, strings.Join(keys, ",")))
		}
		// PTT (tylko przez kontroler PTT), strojenie, moc, S-metr
		for _, c := range []string{"TX1;", "TX0;", "FA014074000;", "PC050;", "SM0;", "MD0;", "FA;"} {
			if _, err := d.Encode(c); err != nil {
				t.Errorf("%s: %s: %v", id, c, err)
			}
		}
		// PROC: Yaesu PL001 (PR nigdy), IC-7300 jak 1.0.6 (PR01 + PL000)
		ft8 := modeConf("ft8")
		switch id {
		case "ic7300":
			if ft8["PR0"] != "PR01" || ft8["PL"] != "PL000" {
				t.Errorf("IC-7300 PROC: %v", ft8)
			}
		default:
			if _, ok := ft8["PR0"]; ok || ft8["PL"] != "PL001" {
				t.Errorf("%s PROC: %v", id, ft8)
			}
		}
		if c := d.Caps(); c.ID != id {
			t.Errorf("caps %s", c.ID)
		}
	}
	if os.Getenv("FUNCS_REPORT") != "" {
		os.WriteFile(os.Getenv("FUNCS_REPORT"), []byte(strings.Join(rep, "\n")+"\n"), 0o644)
	}
}
