// SPDX-License-Identifier: GPL-3.0-only
package main

import "testing"

// 2.2.4: czyszczenie starego PR0 w zapisanej konfiguracji dla wszystkich profili Yaesu (101D, FTDX10, FTDX3000);
// FT-710 i Icom bez zmian.
func TestNormalizeConfigStripsPROnYaesuProfiles(t *testing.T) {
	for model, strip := range map[string]bool{"ftdx101d": true, "ftdx10": true, "ftdx3000": true, "ft710": false, "ic7300": false, "ic7610": false} {
		c := defaultConfig()
		c.Radio.Model = model
		c.Modes.FT8Conf = map[string]string{"PR0": "PR01", "PL": "PL001"}
		c.Modes.CWConf = map[string]string{"PR0": "PR01"}
		c.Modes.SSTVConf = map[string]string{"PR0": "PR01"}
		c.Modes.Saved = map[string]string{"PR0": "PR01", "FA": "FA014250000"}
		normalizeConfig(&c)
		_, has := c.Modes.FT8Conf["PR0"]
		_, hasCW := c.Modes.CWConf["PR0"]
		_, hasSSTV := c.Modes.SSTVConf["PR0"]
		_, hasSaved := c.Modes.Saved["PR0"]
		if has == strip || hasCW == strip || hasSSTV == strip || hasSaved == strip {
			t.Fatalf("%s: strip=%v, a PR0 w FT8=%v CW=%v SSTV=%v Saved=%v", model, strip, has, hasCW, hasSSTV, hasSaved)
		}
		if c.Modes.Saved["FA"] != "FA014250000" || c.Modes.FT8Conf["PL"] != "PL001" {
			t.Fatalf("%s: inne klucze zmienione: %v %v", model, c.Modes.Saved, c.Modes.FT8Conf)
		}
	}
}

// 2.2.4: IF OUT dla SDR z danych modelu (Caps.IFHz): tylko FTDX101D (9,005 MHz, OM s. 13); FTDX10 nie ma IF OUT;
// FTDX3000/IC-7610 – brak potwierdzonej wartości w dokumentacji, więc bez auto-przełączenia.
func TestCapsIFHz(t *testing.T) {
	for _, id := range radioIDs {
		want := 0
		if id == "ftdx101d" {
			want = 9005000
		}
		if got := capsOf(id).IFHz; got != want {
			t.Fatalf("%s: IFHz=%d, oczekiwano %d", id, got, want)
		}
	}
	if capsOf("ftdx10").IFOut != "" {
		t.Fatal("FTDX10 nie ma IF OUT")
	}
	for _, m := range radioPublic(defaultConfig())["list"].([]map[string]any) {
		if (m["id"] == "ftdx101d") != (m["ifHz"].(int) > 0) {
			t.Fatalf("lista transceiverów: %v", m)
		}
	}
}

// switchRadio / migrateV2: SDR na IF tylko tam, gdzie model ma udokumentowany IF OUT.
func TestSwitchRadioSDRFeedFromCaps(t *testing.T) {
	for id, want := range map[string]string{"ftdx101d": "if", "ftdx10": "rf", "ftdx3000": "rf", "ft710": "rf"} {
		c := defaultConfig()
		switchRadio(&c, id)
		if c.Radio.SDR.Feed != want {
			t.Fatalf("%s: Feed=%s", id, c.Radio.SDR.Feed)
		}
		if id == "ftdx101d" && c.Radio.SDR.IFHz != 9005000 {
			t.Fatalf("IFHz=%d", c.Radio.SDR.IFHz)
		}
	}
}
