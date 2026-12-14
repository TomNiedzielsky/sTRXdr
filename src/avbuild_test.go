// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"os"
	"strings"
	"testing"
)

// 1.1.4: budowa i start bez typowych heurystyk AV (UPX, strip, rundll32, ukryty powershell/taskkill).
func TestBuildAvoidsAVHeuristics(t *testing.T) {
	b, err := os.ReadFile("build.sh")
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(string(b), "\n") {
		tline := strings.TrimSpace(line)
		if strings.HasPrefix(tline, "#") {
			continue
		}
		low := strings.ToLower(tline)
		if strings.Contains(low, "upx ") || strings.HasPrefix(low, "upx") {
			t.Fatal("build.sh nie może używać UPX")
		}
		if strings.Contains(tline, "go build") && strings.Contains(tline, "-s -w") {
			t.Fatal("go build nie powinien obcinać symboli (strip) – heurystyka AV")
		}
	}
	sh := string(b)
	if !strings.Contains(sh, "-trimpath") {
		t.Fatal("brak -trimpath")
	}
	if !strings.Contains(sh, "-H windowsgui") {
		t.Fatal("brak -H windowsgui (okno bez konsoli)")
	}
	for _, name := range []string{"window.go", "window_windows.go", "window_other.go", "cmdx.go"} {
		raw, err := os.ReadFile(name)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			t.Fatal(err)
		}
		s := string(raw)
		for _, bad := range []string{
			`exec.Command("rundll32"`,
			`exec.Command("powershell"`,
			`exec.Command("taskkill"`,
			`exec.Command("cmd"`,
			"cmd /c start",
		} {
			if strings.Contains(s, bad) {
				t.Errorf("%s zawiera podejrzane uruchamianie: %s", name, bad)
			}
		}
	}
}
