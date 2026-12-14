package main

import "testing"

func TestPSKSquelch(t *testing.T) {
	if pskSquelched(0, 0) || pskSquelched(3, 0) {
		t.Error("squelch 0 = wyłączony")
	}
	if !pskSquelched(2, 6) || pskSquelched(8, 6) {
		t.Error("próg 6 dB")
	}
	if pskSNRdB(0.5) != 0 || pskSNRdB(10) < 19.9 || pskSNRdB(10) > 20.1 {
		t.Errorf("SNR dB: %v %v", pskSNRdB(0.5), pskSNRdB(10))
	}
}
