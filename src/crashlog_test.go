package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Proces potomny: włącza enableCrashLog i wywołuje niezłapaną panikę w gorutynie.
func TestCrashLogHelper(t *testing.T) {
	p := os.Getenv("STRXDR_CRASH_HELPER")
	if p == "" {
		t.Skip("tylko jako proces pomocniczy")
	}
	enableCrashLog(p, "9.9.9")
	done := make(chan struct{})
	go func() { panic("test-awarii-sTRXdr") }()
	<-done
}

func crashRun(t *testing.T, p string) string {
	cmd := exec.Command(os.Args[0], "-test.run=TestCrashLogHelper")
	cmd.Env = append(os.Environ(), "STRXDR_CRASH_HELPER="+p)
	if err := cmd.Run(); err == nil {
		t.Fatal("proces pomocniczy powinien paść")
	}
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestCrashLogWritesPanic(t *testing.T) {
	s := crashRun(t, filepath.Join(t.TempDir(), crashLogFile))
	for _, want := range []string{"sTRXdr 9.9.9", "panic: test-awarii-sTRXdr", "goroutine "} {
		if !strings.Contains(s, want) {
			t.Errorf("w śladzie awarii brak %q:\n%s", want, s)
		}
	}
}

// Ślad awarii z poprzedniego uruchomienia ma trafić do wspólnego dziennika (a plik pomocniczy zostać pusty).
func TestCrashLogMergedIntoDiag(t *testing.T) {
	dir := t.TempDir()
	old := dataDirOverride
	dataDirOverride = dir
	defer func() { dataDirOverride = old }()
	diag.mu.Lock()
	if diag.f != nil {
		diag.f.Close()
		diag.f = nil
	}
	diag.mu.Unlock()
	p := filepath.Join(dir, crashLogFile)
	crashRun(t, p)
	if n, ver := mergeCrashLog(p); n == 0 || ver != "9.9.9" {
		t.Fatalf("nic nie dołączono albo zła wersja: %d %q", n, ver)
	}
	b, _ := os.ReadFile(diagPath())
	s := string(b)
	for _, want := range []string{"ŚLAD AWARII", "start", "sTRXdr 9.9.9", "panic: test-awarii-sTRXdr", "koniec śladu"} {
		if !strings.Contains(s, want) {
			t.Errorf("w dzienniku brak %q:\n%s", want, s)
		}
	}
	if st, err := os.Stat(p); err != nil || st.Size() != 0 {
		t.Errorf("plik pomocniczy ma zostać pusty: %v", err)
	}
	if n, _ := mergeCrashLog(p); n != 0 {
		t.Errorf("drugie dołączenie nic nie powinno dodać: %d", n)
	}
}

// Sam nagłówek startowy (bez awarii) nie jest śladem awarii.
func TestCrashLogHeaderOnlyIgnored(t *testing.T) {
	dir := t.TempDir()
	old := dataDirOverride
	dataDirOverride = dir
	defer func() { dataDirOverride = old }()
	p := filepath.Join(dir, crashLogFile)
	os.WriteFile(p, []byte("=== start 2026-12-14 10:00:00 sTRXdr 9.9.9\n"), 0o644)
	if n, _ := mergeCrashLog(p); n != 0 {
		t.Fatalf("sam nagłówek: dołączono %d", n)
	}
}
