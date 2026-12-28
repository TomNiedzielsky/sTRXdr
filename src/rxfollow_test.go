// SPDX-License-Identifier: GPL-3.0-only
// Odbiór audio przechodzi na kartę radia włączonego po programie (web/panel.js rxFollow).
package main

import (
	"os/exec"
	"testing"
)

func TestRxFollowJS(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("brak node")
	}
	if out, err := exec.Command("node", "testdata/rxfollow_test.js").CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
}
