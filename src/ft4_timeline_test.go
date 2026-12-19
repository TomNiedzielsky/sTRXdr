package main

import (
	"strings"
	"testing"
	"time"

	"sq9tn/strxdr/ft8"
)

// 3.2.0: FT4 na wspólnym silniku – sloty 7,5 s (x:00 / x:07.5), wczesny dekod przy 6 s, ta sama sekwencja co FT8.

// Sloty: FT8 dokładnie jak dawniej ((slot/15)%2, now.Unix()/15*15); FT4 – numery i parzystość co 7,5 s.
func TestFTProtoSlots(t *testing.T) {
	e := &FT8Engine{}
	base := time.Unix(1800000000-1800000000%30, 0)
	for ms := int64(0); ms < 120000; ms += 250 {
		now := base.Add(time.Duration(ms) * time.Millisecond)
		s := e.slotOf(now)
		if s != now.Unix()/15*15 || e.odd(s) != ((s/15)%2 == 1) || !e.slotStart(s).Equal(time.Unix(s, 0)) {
			t.Fatalf("FT8 slot zmieniony przy %d ms: %d", ms, s)
		}
	}
	e.SetProto("ft4")
	defer e.SetProto("ft8")
	seen := map[int64]bool{}
	for k := int64(0); k < 16; k++ {
		st := base.Add(time.Duration(k) * 7500 * time.Millisecond)
		s := e.slotOf(st.Add(3 * time.Second))
		if seen[s] || !e.slotStart(s).Equal(st) || e.odd(s) != (k%2 == 1) {
			t.Fatalf("FT4 slot %d: %d start %v odd %v", k, s, e.slotStart(s), e.odd(s))
		}
		seen[s] = true
	}
	if e.slotN() != 120000 {
		t.Fatalf("próbek w slocie FT4: %d", e.slotN())
	}
}

func ft4Audio(msg string, hz float64) []int16 {
	out := make([]float32, 16000*15/2)
	tn, err := ft8.Tones4(msg)
	if err != nil {
		panic(err)
	}
	for i, v := range ft8.Synth4(tn, hz, 16000) {
		if 8000+i < len(out) {
			out[8000+i] += v * 0.3
		}
	}
	pcm := make([]int16, len(out))
	for i, v := range out {
		pcm[i] = int16(v * 32767)
	}
	return pcm
}

// Pełne QSO FT4 z osią czasu: CQ → odpowiedź → raport → RR73, log z emisją FT4.
func TestFT4TimelineQSO(t *testing.T) {
	loadConfig()
	setConfig(func(c *Config) {
		c.Station.Call, c.Station.Grid = "SQ9TN", "JO90"
		c.FT8.AutoSeq, c.FT8.AutoLog, c.FT8.ReturnCQ, c.FT8.AutoTX = true, true, false, false
	})
	logged := make(chan QSO, 4)
	ft8e.logQSO = func(q QSO) { logged <- q }
	ft8e.rigOK = nil
	base := time.Unix(1800000000-1800000000%30, 0)
	now := base
	ft8e.now = func() time.Time { return now }
	ft8e.SetProto("ft4")
	ft8e.Start()
	ft8e.earlySlot, ft8e.seen, ft8e.recent, ft8e.cqPref = 0, nil, nil, ""
	t.Cleanup(func() { ft8e.Stop(); ft8e.SetProto("ft8"); ft8e.now = nil })
	slotStart := func(k int) time.Time { return base.Add(time.Duration(k) * 7500 * time.Millisecond) }
	slotKey := func(k int) int64 { return ft8e.slotOf(slotStart(k)) }
	feed := func(k int, pcm []int16) {
		st := slotStart(k)
		for p := 0; p+320 <= len(pcm) && p+320 <= 16000*7; p += 320 {
			now = st.Add(time.Duration(p+320) * time.Second / 16000)
			ft8e.Push(pcm[p : p+320])
		}
	}
	decide := func(k int) (string, bool) {
		now = slotStart(k).Add(-400 * time.Millisecond)
		ft8e.waitDecode(2 * time.Second)
		m, _, ok := ft8e.plan(slotKey(k))
		return m, ok && m != ""
	}
	if st := ft8e.State(); st.Proto != "FT4" {
		t.Fatalf("stan: proto %q", st.Proto)
	}
	ft8e.CQ(false)
	if m, ok := decide(0); !ok || m != "CQ SQ9TN JO90" {
		t.Fatalf("slot 0: %q %v", m, ok)
	}
	ft8e.afterSend(slotKey(0))
	feed(1, ft4Audio("SQ9TN DL1ABC JO62", 1200)) // slot nieparzysty zaczyna się w x:07.5
	m, ok := decide(2)
	if !ok || !strings.HasPrefix(m, "DL1ABC SQ9TN ") {
		t.Fatalf("slot 2: %q %v (chcę raport do DL1ABC)", m, ok)
	}
	rec := ft8e.Recent()
	if len(rec) == 0 || rec[len(rec)-1].Slot != slotKey(1) || !rec[len(rec)-1].Odd {
		t.Fatalf("dekod FT4: %+v", rec)
	}
	ft8e.afterSend(slotKey(2))
	feed(3, ft4Audio("SQ9TN DL1ABC R-08", 1200))
	if m, ok := decide(4); !ok || m != "DL1ABC SQ9TN RR73" {
		t.Fatalf("slot 4: %q %v", m, ok)
	}
	select {
	case q := <-logged:
		if q.Mode != "FT4" || q.Call != "DL1ABC" {
			t.Fatalf("log: %+v", q)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("brak wpisu w logu")
	}
	if a, s := adifModeSub("FT4"); a != "MFSK" || s != "FT4" {
		t.Fatalf("ADIF FT4: %s/%s", a, s)
	}
}

// Wejście w moduł FT4 przestraja na częstotliwość FT4 pasma (jak FT8).
func TestFT4PlanFreq(t *testing.T) {
	cases := map[uint32]uint32{14074000: 14080000, 7074000: 7047500, 3573000: 3575000, 28074000: 28180000, 1840000: 0}
	for at, want := range cases {
		if got := PlanFreq("ft4", at); got != want {
			t.Errorf("PlanFreq(ft4,%d)=%d, chcę %d", at, got, want)
		}
	}
	if !planOnEnter("ft4") || !digitalMode("ft4") || modeConf("ft4")["MD0"] != modeConf("ft8")["MD0"] {
		t.Fatal("FT4: przestrojenie / DATA / FT8 conf")
	}
}

// Zmiana FT8 → FT4 czyści listę dekodów (bez mieszania emisji); ta sama emisja – lista zostaje.
func TestFTProtoSwitchClears(t *testing.T) {
	e := &FT8Engine{}
	e.SetProto("ft8")
	e.recent = []FT8Msg{{From: "DL1ABC"}}
	e.SetProto("ft8")
	if len(e.recent) != 1 {
		t.Fatal("ta sama emisja nie czyści listy")
	}
	e.SetProto("ft4")
	if len(e.recent) != 0 || e.pr().Name != "FT4" {
		t.Fatalf("FT4: lista %v, proto %s", e.recent, e.pr().Name)
	}
}
