// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"bytes"
	"testing"
)

// 2.2.0 (t607): MD0C na IC-7300 = dwie ramki (06 01 01 i 1A 06 01 01) – muszą iść osobnymi zapisami.
func TestCIVMultiFrameSplit(t *testing.T) {
	b, err := newIC7300(0x94).Encode("MD0C;")
	if err != nil {
		t.Fatal(err)
	}
	fr := civFrames(b)
	if len(fr) != 2 || !bytes.Equal(fr[1], []byte{0xFE, 0xFE, 0x94, 0xE0, 0x1A, 0x06, 0x01, 0x01, 0xFD}) {
		t.Fatalf("ramki: % X", fr)
	}
	civGap = 0
	var w recW
	if err := writeFrames(&w, b); err != nil {
		t.Fatal(err)
	}
	if len(w.w) != 2 || !bytes.Equal(bytes.Join(w.w, nil), b) {
		t.Fatalf("zapisy: % X", w.w)
	}
	w = recW{}
	writeFrames(&w, []byte("MD02;"))
	if len(w.w) != 1 {
		t.Fatal("Yaesu: jeden zapis")
	}
}

type recW struct{ w [][]byte }

func (r *recW) Write(p []byte) (int, error) {
	r.w = append(r.w, append([]byte(nil), p...))
	return len(p), nil
}
