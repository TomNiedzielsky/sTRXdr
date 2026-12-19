// SPDX-License-Identifier: GPL-3.0-only
//
// Kopia ustawień radia (CAT): lista odczytów do kopii, zapis kopii z datą w katalogu danych,
// lista i wczytanie zapisanych kopii. Odtworzenie kopii robi Cat.Restore w catx.go.
package main

import (
	"encoding/json"
	"errors"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// backupSkip: 3.2.0 – głośność AF poza kopią/eksportem: to bieżące ustawienie pokrętła (wczytanie starej kopii
// nie może nagle zmienić głośności). 19.12: suwaki RF GAIN / SQL usunięte (decyzja Tomka – w wielu radiach to jedna gałka).
var backupSkip = map[string]bool{"AG0;": true, "AG1;": true}

// backupReads: pełna kopia ustawień zmienianych przez program (przy każdym połączeniu CAT).
func backupReads() []string {
	var r []string
	for _, c := range pollSlow {
		if !backupSkip[c] {
			r = append(r, c)
		}
	}
	r = append(r, "SD;", "KP;", "PC;", "MD0;", "SH0;")
	ids := make([]string, 0, len(exAllowed))
	for id := range exAllowed {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		r = append(r, "EX"+id+";")
	}
	return r
}

// ---------- kopia ustawień radia ----------

type RadioBackup struct {
	Time    string            `json:"time"`
	RadioID string            `json:"radioId"`
	Values  map[string]string `json:"values"`
}

func backupDir() string { return filepath.Join(dataDir(), "kopie-ustawien-radia") }

// BackupRadio: odczyt i zapis kopii z datą; pierwsza kopia zostaje jako „stan-pierwszego-uruchomienia.json”.
func (c *Cat) BackupRadio() (string, error) {
	vals := c.ReadNow(backupReads(), 6*time.Second)
	if len(vals) < 5 {
		return "", errors.New("radio nie odpowiedziało na odczyt ustawień")
	}
	b := RadioBackup{Time: time.Now().Format(time.RFC3339), RadioID: c.State().ID, Values: vals}
	js, _ := json.MarshalIndent(b, "", " ")
	dir := backupDir()
	os.MkdirAll(dir, 0o755)
	first := filepath.Join(dir, "stan-pierwszego-uruchomienia.json")
	if !fileExistsAny(first) {
		os.WriteFile(first, js, 0o644)
	}
	pre := c.curDrv().ID() + "-"
	name := filepath.Join(dir, pre+time.Now().Format("2006-01-02_150405")+".json")
	if err := os.WriteFile(name, js, 0o644); err != nil {
		return "", err
	}
	// zostaw 30 najnowszych
	if ls, _ := filepath.Glob(filepath.Join(dir, pre+"*.json")); len(ls) > 30 {
		sort.Strings(ls)
		for _, f := range ls[:len(ls)-30] {
			os.Remove(f)
		}
	}
	log.Printf("kopia ustawień radia: %s (%d wartości)", name, len(vals))
	return name, nil
}

func listBackups() []string {
	ls, _ := filepath.Glob(filepath.Join(backupDir(), "*.json"))
	sort.Sort(sort.Reverse(sort.StringSlice(ls)))
	out := make([]string, 0, len(ls))
	for _, f := range ls {
		out = append(out, filepath.Base(f))
	}
	return out
}

func loadBackup(name string) (*RadioBackup, error) {
	if strings.ContainsAny(name, `/\`) || !strings.HasSuffix(name, ".json") {
		return nil, errors.New("zła nazwa kopii")
	}
	b, err := os.ReadFile(filepath.Join(backupDir(), name))
	if err != nil {
		return nil, err
	}
	var rb RadioBackup
	if err := json.Unmarshal(b, &rb); err != nil {
		return nil, err
	}
	return &rb, nil
}
