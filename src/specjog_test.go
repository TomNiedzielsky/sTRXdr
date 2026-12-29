// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"os/exec"
	"testing"
)

// Strojenie przytrzymaniem na widmie (web/specjog.js).
func TestSpecJogJS(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("brak node")
	}
	if b, err := exec.Command("node", "testdata/specjog_test.js").CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, b)
	}
}
