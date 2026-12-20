// SPDX-License-Identifier: GPL-3.0-only
// Test wyjścia audio na wybraną kartę także w Firefoksie (web/sinkout.js, zgłoszenie SP2CHA 20.12).
package main

import (
	"os/exec"
	"testing"
)

func TestSinkOutJS(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("brak node")
	}
	out, err := exec.Command(node, "testdata/sinkout_test.js").CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
}
