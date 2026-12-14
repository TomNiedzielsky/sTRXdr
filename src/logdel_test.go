// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// ✕ w logu: ID musi przejść przez JavaScript (float64) bez zmiany, a usunięcie trwale zapisane.
func TestLogDeleteSingle(t *testing.T) {
	dataDirOverride = t.TempDir()
	defer func() { dataDirOverride = "" }()
	lb := &Logbook{}
	a, _ := lb.Add(QSO{Call: "SP9ABC", Freq: 14200000, Mode: "SSB"})
	b, _ := lb.Add(QSO{Call: "DL1XYZ", Freq: 7074000, Mode: "FT8"})
	for _, q := range []QSO{a, b} {
		if q.ID > maxSafeID || int64(float64(q.ID)) != q.ID {
			t.Fatalf("ID %d nie jest bezpieczne dla JavaScript", q.ID)
		}
	}
	if a.ID == b.ID {
		t.Fatal("powtórzone ID")
	}
	// jak przeglądarka: id z JSON → Number → JSON
	var js map[string]float64
	raw, _ := json.Marshal(map[string]any{"id": b.ID})
	json.Unmarshal(raw, &js)
	var m cmdMsg
	raw2, _ := json.Marshal(map[string]any{"cmd": "logDel", "id": js["id"]})
	json.Unmarshal(raw2, &m)
	if err := lb.Del(m.ID); err != nil {
		t.Fatalf("usuwanie: %v", err)
	}
	lb2 := &Logbook{}
	lb2.Load()
	if l := lb2.List(); len(l) != 1 || l[0].Call != "SP9ABC" {
		t.Fatalf("po usunięciu i ponownym wczytaniu: %+v", l)
	}
}

// Stare logi (ID = UnixNano) są przy wczytaniu zamieniane na bezpieczne ID i dają się usuwać.
func TestLogOldIDsMigrated(t *testing.T) {
	dataDirOverride = t.TempDir()
	defer func() { dataDirOverride = "" }()
	old := []QSO{{ID: 1764356400123456789, Call: "SP1AAA", T: 1}, {ID: 1764356400123456790, Call: "SP2BBB", T: 2}}
	b, _ := json.Marshal(old)
	os.WriteFile(logPath(), b, 0o644)
	lb := &Logbook{}
	lb.Load()
	l := lb.List()
	if len(l) != 2 || l[0].ID > maxSafeID || l[1].ID > maxSafeID || l[0].ID == l[1].ID {
		t.Fatalf("migracja ID: %+v", l)
	}
	if err := lb.Del(int64(float64(l[0].ID))); err != nil {
		t.Fatal(err)
	}
}

// Wyczyść log: najpierw kopia ADIF na Pulpit, potem pusty log (trwale).
func TestLogClearBackup(t *testing.T) {
	dataDirOverride = t.TempDir()
	desktopDirOverride = t.TempDir()
	defer func() { dataDirOverride, desktopDirOverride = "", "" }()
	lb := &Logbook{}
	lb.Add(QSO{Call: "SP9ABC", Freq: 14200000, Mode: "SSB"})
	lb.Add(QSO{Call: "OK1RR", Freq: 3750000, Mode: "SSB"})
	p, err := lb.Clear()
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(p)
	if err != nil || !strings.Contains(string(b), "SP9ABC") || !strings.Contains(string(b), "OK1RR") || !strings.HasPrefix(p, desktopDirOverride) {
		t.Fatalf("kopia ADIF %s: %v", p, err)
	}
	lb2 := &Logbook{}
	lb2.Load()
	if len(lb2.List()) != 0 {
		t.Fatal("log nie wyczyszczony")
	}
	desktopDirOverride = "/nonexistent/dir/x"
	lb2.Add(QSO{Call: "SP9ABC", Freq: 14200000})
	if _, err := lb2.Clear(); err == nil || len(lb2.List()) != 1 {
		t.Fatal("bez kopii log nie może być wyczyszczony")
	}
}
