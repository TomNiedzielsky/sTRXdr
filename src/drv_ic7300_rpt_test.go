// SPDX-License-Identifier: GPL-3.0-only
// Przemiennik FM 10 m na Icomie: spóźniona odpowiedź radia na wcześniejszy odczyt częstotliwości nie może
// przestawić bazy przesunięcia (błąd z CI: TestFM10IcomFakeRadio/ic7610 – nadawanie 13 974 000 zamiast 29 520 000).
package main

import (
	"bytes"
	"testing"
)

func TestIcomRepeaterIgnoresStaleFreqReply(t *testing.T) {
	for _, p := range []*icProf{icProf7300, icProf7610} {
		d := newIcom(p, 0)
		if _, err := d.Encode("FA029620000;"); err != nil {
			t.Fatal(err)
		}
		// odpowiedź radia na odczyt wysłany PRZED przestrojeniem (stara częstotliwość 14,074 MHz)
		stale := append([]byte{0xFE, 0xFE, civCtl, d.addr, 0x03}, freqBCD(14074000)...)
		d.Decode(append(stale, 0xFD), func(string) {})
		b, err := d.Encode("OS02;")
		if err != nil {
			t.Fatal(err)
		}
		want := append([]byte{0x25, 0x01}, freqBCD(29520000)...)
		if !bytes.Contains(b, want) {
			t.Fatalf("%s: nadawanie przemiennika liczone od starej częstotliwości: % X", p.id, b)
		}
	}
}
