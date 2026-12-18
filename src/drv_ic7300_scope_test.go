package main

// Test widma CI-V (27 00) w formacie z IC-7300MK2 CI-V Reference Guide („Scope waveform data”, przez [USB]):
// 11 części, 1. część = same informacje (15 B), 2.–10. po 53 B (50 punktów), 11. = 28 B (25 punktów), razem 475 punktów.
// Zgłoszenie SQ9PG (IC-7300MK2): częstotliwość działa, wodospadu brak – sprawdzamy, że ramki MK2 dają widmo.

import (
	"testing"
	"time"
)

// mk2ScopeFrames: ramki 27 00 z radia (adres src) dla trybu Center: środek fc, połowa spanu half.
func mk2ScopeFrames(src byte, fc, half uint32) []byte {
	bcd := func(n int) byte { return byte(n/10<<4 | n%10) }
	var out []byte
	fr := func(p ...byte) {
		out = append(out, 0xFE, 0xFE, civCtl, src, 0x27, 0x00)
		out = append(out, p...)
		out = append(out, 0xFD)
	}
	head := append([]byte{0x00, bcd(1), bcd(11), 0x00}, freqBCD(fc)...)
	head = append(head, freqBCD(half)...)
	fr(append(head, 0x00)...)
	for seq := 2; seq <= 11; seq++ {
		n := 50
		if seq == 11 {
			n = 25
		}
		p := []byte{0x00, bcd(seq), bcd(11)}
		for i := 0; i < n; i++ {
			p = append(p, byte(20+i%100))
		}
		fr(p...)
	}
	return out
}

func TestIC7300MK2ScopeFrames(t *testing.T) {
	got := make(chan int, 4)
	var st, en uint32
	setCivScopeSink(func(pts []byte, a, b uint32, c bool) { st, en = a, b; got <- len(pts) })
	defer setCivScopeSink(nil)
	d := newIcom(icProf7300MK2, 0xB6)
	d.Decode(mk2ScopeFrames(0xB6, 21237000, 25000), func(string) {})
	select {
	case n := <-got:
		if n != 475 {
			t.Fatalf("punktów widma %d, chcę 475", n)
		}
		if st != 21212000 || en != 21262000 {
			t.Fatalf("zakres %d–%d", st, en)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("brak widma z ramek IC-7300MK2")
	}
}

// Ponowienie przy braku widma nie może wysyłać „Scope ON” (27 10 01) – to wyrzucało z MENU radia (SQ9PG, IC-7300MK2).
func TestCivScopeRetryNoScopeOn(t *testing.T) {
	d := newIcom(icProf7300MK2, 0xB6)
	on := []byte{0xFE, 0xFE, 0xB6, civCtl, 0x27, 0x10, 0x01, 0xFD}
	data := []byte{0xFE, 0xFE, 0xB6, civCtl, 0x27, 0x11, 0x01, 0xFD}
	if got := civScopeFrames(d, true, false); string(got) != string(data) {
		t.Fatalf("ponowienie: % X, chcę tylko 27 11 01", got)
	}
	if got := civScopeFrames(d, true, true); string(got) != string(append(on, data...)) {
		t.Fatalf("start: % X, chcę 27 10 01 + 27 11 01", got)
	}
}

// Prawdziwa ramka z dziennika SQ9PG (IC-7300MK2, SCROLL-C): 27 00 00 01 11 02 + krawędzie 14,137–14,337 MHz.
// Wcześniej traktowana jak środek + span → zakres ujemny → widmo odrzucane (brak wodospadu).
func TestIC7300MK2ScrollCEdges(t *testing.T) {
	got := make(chan [2]uint32, 1)
	setCivScopeSink(func(pts []byte, a, b uint32, c bool) { got <- [2]uint32{a, b} })
	defer setCivScopeSink(nil)
	d := newIcom(icProf7300MK2, 0xB6)
	in := []byte("\xfe\xfe\xe0\xb6'\x00\x00\x01\x11\x02\x00p\x13\x14\x00\x00p3\x14\x00\x00\xfd")
	for seq := 2; seq <= 11; seq++ {
		n := 50
		if seq == 11 {
			n = 25
		}
		in = append(in, 0xFE, 0xFE, civCtl, 0xB6, 0x27, 0x00, 0x00, byte(seq/10<<4|seq%10), 0x11)
		for i := 0; i < n; i++ {
			in = append(in, 0x10)
		}
		in = append(in, 0xFD)
	}
	d.Decode(in, func(string) {})
	select {
	case r := <-got:
		if r != [2]uint32{14137000, 14337000} {
			t.Fatalf("zakres %v, chcę 14137000–14337000", r)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("ramki SCROLL-C z MK2 nie dały widma")
	}
}
