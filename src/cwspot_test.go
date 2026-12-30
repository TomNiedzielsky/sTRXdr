package main

import (
	"os/exec"
	"testing"
)

// Podpowiedź znaku w czacie CW z klastra i wcześniej słyszanych stacji (web/cwspot.js)
func TestCwSpotJS(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("brak node")
	}
	for _, f := range []string{"testdata/cwspot_test.js", "testdata/cwturns_test.js"} {
		if out, err := exec.Command("node", f).CombinedOutput(); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
	}
}
