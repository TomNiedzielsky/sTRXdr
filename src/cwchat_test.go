// SPDX-License-Identifier: GPL-3.0-only
package main

import "testing"

func TestCwChatPersist(t *testing.T) {
	dataDirOverride = t.TempDir()
	defer func() { dataDirOverride = "" }()
	in := []cwChatEntry{{K: "rx", T: "CQ DE I8DFP K", Ts: 1, F: 3555000}, {K: "tx", T: "I8DFP DE SQ9TN K", Ts: 2}, {K: "sep", Ts: 3, Dx: "I8DFP"}, {K: "bad", T: "x"}}
	if err := cwChatStore(in); err != nil {
		t.Fatal(err)
	}
	out := cwChatLoad() // jak po restarcie
	if len(out) != 3 || out[0].T != "CQ DE I8DFP K" || out[2].K != "sep" || out[2].Dx != "I8DFP" || out[0].F != 3555000 {
		t.Fatalf("%+v", out)
	}
	if err := cwChatStore(nil); err != nil || len(cwChatLoad()) != 0 {
		t.Fatal("wyczyszczenie nie zadziałało")
	}
	big := make([]cwChatEntry, cwChatMax+50)
	for i := range big {
		big[i] = cwChatEntry{K: "rx", T: "X", Ts: int64(i)}
	}
	cwChatStore(big)
	if l := cwChatLoad(); len(l) != cwChatMax || l[0].Ts != 50 {
		t.Fatalf("limit: %d", len(l))
	}
}
