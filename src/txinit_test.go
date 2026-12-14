// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"os"
	"path/filepath"
	"testing"
)

// Zapisane nadawanie (sTRXdr.json) jest w runtime od razu po starcie – bez komendy txEnable / Zastosuj.
func TestSavedTxConfigAppliedAtInit(t *testing.T) {
	d := t.TempDir()
	dataDirOverride = d
	t.Cleanup(func() { dataDirOverride = "" })
	js := `{
  "tx": {"enabled": true, "maxSec": 120, "swrLimit": 3.5},
  "remote": {"enabled": true, "allowTx": true}
}`
	if err := os.WriteFile(filepath.Join(d, "sTRXdr.json"), []byte(js), 0o600); err != nil {
		t.Fatal(err)
	}
	loadConfig()
	setupRuntime(NewHub())
	c := getConfig()
	if !c.TX.Enabled || c.TX.MaxSec != 120 || c.TX.SWRLimit != 3.5 {
		t.Fatalf("config po starcie: %+v", c.TX)
	}
	en, max, rem := ptt.settings()
	if !en || max != 120 || !rem {
		t.Fatalf("PTT.Settings po starcie bez Zastosuj: enabled=%v max=%d remote=%v", en, max, rem)
	}
	pub := PublicConfig(true)
	if pub["tx"] == nil {
		t.Fatal("PublicConfig bez tx")
	}
}
