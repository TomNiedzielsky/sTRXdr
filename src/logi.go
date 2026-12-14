// SPDX-License-Identifier: GPL-3.0-only
// Paczka dzienników do wysłania autorowi: zip w %APPDATA%\sTRXdr\logi z wspólnym dziennikiem programu
// (sTRXdr-diag.txt i poprzednią częścią sTRXdr-diag-1.txt) oraz ewentualnymi starszymi plikami z tego folderu (<2.3.0).
// Dziennik jest jeden (diag.go); AppLog tylko dopisuje do niego wpisy z etykietą rodzaju. Bez haseł i tokenów.
package main

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

var secretRe = regexp.MustCompile(`(?i)(pass(word)?|pin|token|key|secret|sesid|session)\s*[=:]\s*\S+`)

func logiDir() string { return filepath.Join(dataDir(), "logi") }

func redactLog(s string) string {
	return secretRe.ReplaceAllStringFunc(s, func(m string) string {
		if i := strings.IndexAny(m, "=: "); i >= 0 {
			return m[:i+1] + " ***"
		}
		return "***"
	})
}

// AppLog: kind = cat | audio | modules | exceptions. Od 2.3.0 wpis idzie do wspólnego dziennika (sTRXdr-diag.txt),
// z etykietą rodzaju; osobne pliki w folderze logi nie są już zapisywane.
func AppLog(kind, format string, args ...any) {
	diagf("[%s] %s", kind, redactLog(fmt.Sprintf(format, args...)))
}

func packLogs() (string, error) {
	dir := logiDir()
	_ = os.MkdirAll(dir, 0o755)
	out := filepath.Join(dir, "sTRXdr-logi-"+time.Now().Format("20060102-150405")+".zip")
	zf, err := os.Create(out)
	if err != nil {
		return "", err
	}
	defer zf.Close()
	w := zip.NewWriter(zf)
	defer w.Close()
	files := []string{diagPath(), strings.TrimSuffix(diagPath(), ".txt") + "-1.txt"}
	ents, _ := os.ReadDir(dir)
	for _, e := range ents {
		if !e.IsDir() && !strings.HasSuffix(e.Name(), ".zip") {
			files = append(files, filepath.Join(dir, e.Name()))
		}
	}
	for _, p := range files {
		r, err := os.Open(p)
		if err != nil {
			continue
		}
		if zw, err := w.Create(filepath.Base(p)); err == nil {
			_, _ = io.Copy(zw, r)
		}
		r.Close()
	}
	return out, nil
}
