// SPDX-License-Identifier: GPL-3.0-only
// Testy JS audio: wyjście na wybraną kartę w Firefoksie (web/sinkout.js, SP2CHA 20.12) i karty Winlink (web/wlcard.js).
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

// Winlink: lista kart dźwiękowych dla ardopcf (web/wlcard.js, zgłoszenie Tomka 20.12).
func TestWlCardJS(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("brak node")
	}
	out, err := exec.Command(node, "testdata/wlcard_test.js").CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
}
