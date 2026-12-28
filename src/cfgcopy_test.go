// SPDX-License-Identifier: GPL-3.0-only
// Kopia ustawień programu: przenosi radio, profile, wygląd i pamięci; nie wynosi haseł, PIN-u ani numeru statystyk;
// wczytanie działa przy starcie i nie włącza nadawania.
package main

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func cfgCopySample() Config {
	c := defaultConfig()
	c.Radio.Model, c.CAT.Port, c.Station.Grid = "ic7300", "COM7", "KO00AB"
	c.Lookup.QRZUser, c.Lookup.QRZPass, c.Lookup.QRZLogKey, c.Lookup.HamQTHPass, c.Winlink.Pass = "sq9tn", "tajne1", "tajne2", "tajne3", "tajne4"
	c.Remote.Enabled, c.Remote.PinHash, c.Remote.PinSalt, c.Remote.Sessions = true, "tajnypin", "tajnasol", []sess{{Hash: "tajnasesja"}}
	c.TX.Enabled, c.TX.MaxSec, c.Stats.ID = true, 240, "tajnyid"
	c.QMB[0] = QMBSlot{F: 14200000, MD: "2", Desc: "DX net"}
	c.UI = json.RawMessage(`{"palette":"ogien","vfoSz":40}`)
	return c
}

func TestCfgCopyNoSecrets(t *testing.T) {
	b := string(cfgCopyMake(cfgCopySample(), time.Now()))
	if strings.Contains(b, "tajn") {
		t.Fatalf("w kopii są tajne dane:\n%s", b)
	}
	if !strings.Contains(b, "COM7") || !strings.Contains(b, "DX net") || !strings.Contains(b, "ogien") {
		t.Fatal("w kopii brakuje ustawień")
	}
}

func TestCfgCopyLoadAtStart(t *testing.T) {
	zestawyTmp(t)
	old := getConfig()
	t.Cleanup(func() { cfgMu.Lock(); cfg = old; cfgMu.Unlock() })
	kopia := cfgCopyMake(cfgCopySample(), time.Now())
	setConfig(func(c *Config) {
		*c = defaultConfig()
		c.V2, c.Lookup.QRZPass, c.Remote.PinHash, c.Stats.ID = true, "moje", "mojpin", "mojid"
	})
	r := httptest.NewRequest("POST", "http://127.0.0.1:8712/api/cfgcopy/wczytaj", strings.NewReader(string(kopia)))
	r.RemoteAddr = "127.0.0.1:5000"
	w := httptest.NewRecorder()
	handleCfgCopy(w, r)
	if w.Code != 200 {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	if getConfig().CAT.Port == "COM7" {
		t.Fatal("wczytanie nie może zmieniać ustawień działającego programu")
	}
	loadConfig()
	c := getConfig()
	if c.Radio.Model != "ic7300" || c.CAT.Port != "COM7" || c.QMB[0].Desc != "DX net" || c.TX.MaxSec != 240 || !strings.Contains(string(c.UI), "ogien") || c.UIImport == "" {
		t.Fatalf("ustawienia z kopii nie weszły: %+v", c.Radio)
	}
	if c.Lookup.QRZPass != "moje" || c.Remote.PinHash != "mojpin" || c.Stats.ID != "mojid" || c.TX.Enabled || c.Remote.Enabled {
		t.Fatal("hasła, PIN, numer statystyk i zgoda na nadawanie mają zostać z tego komputera")
	}
	if _, err := os.Stat(cfgCopyPending()); err == nil {
		t.Fatal("kopia ma się wczytać tylko raz")
	}
	if _, err := os.Stat(filepath.Join(dataDir(), "sTRXdr-przed-wczytaniem.json")); err != nil {
		t.Fatal("poprzednie ustawienia mają zostać w pliku")
	}
	loadConfig()
	if getConfig().CAT.Port != "COM7" {
		t.Fatal("ustawienia z kopii mają zostać po następnym starcie")
	}
}

func TestCfgCopyBadFile(t *testing.T) {
	zestawyTmp(t)
	for _, s := range []string{"", "{}", `{"typ":"zestaw-audio","dsp":{}}`, `{"typ":"ustawienia-sTRXdr","ustawienia":{"cat":5}}`} {
		if _, err := cfgCopyRead([]byte(s), defaultConfig()); err == nil {
			t.Errorf("%q przyjęte jako kopia", s)
		}
	}
	r := httptest.NewRequest("POST", "http://strxdr/api/cfgcopy/zapisz", nil)
	r.RemoteAddr = "100.64.0.9:5000"
	w := httptest.NewRecorder()
	handleCfgCopy(w, r)
	if w.Code != 403 {
		t.Fatalf("zdalnie: %d", w.Code)
	}
}
