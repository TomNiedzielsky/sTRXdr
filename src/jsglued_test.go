// SPDX-License-Identifier: GPL-3.0-only
//
// Test plików JS interfejsu: kod „sklejony” z komentarzem w jednej linii (po // dalszy kod nie działa).
// Tak w 3.0.4 zniknął przycisk „Ustaw zegar radia” (web/radio.js: show($("rigClockRow")…) w komentarzu).
package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// gluedJS: komentarz po kodzie, a w komentarzu odwołanie do elementu strony $("…") – prawie na pewno sklejone linie.
var gluedJS = regexp.MustCompile(`[;})]\s*//.*\$\("[\w-]+"\)`)

func TestJSNoGluedLines(t *testing.T) {
	if !gluedJS.MatchString(`{if(cb)cb.disabled=!!s} // 3.0.3: sweep tylko w FIXshow($("rigClockRow"),!!h.clock);`) {
		t.Fatal("wzorzec nie wykrywa przypadku z 3.0.4")
	}
	err := filepath.WalkDir("web", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".js") {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		for i, l := range strings.Split(string(b), "\n") {
			if gluedJS.MatchString(l) {
				t.Errorf("%s:%d: kod po komentarzu // (sklejone linie?)", p, i+1)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
