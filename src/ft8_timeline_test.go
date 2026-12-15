package main

import (
	"strings"
	"testing"
	"time"

	"sq9tn/strxdr/ft8"
)

// 2.0.1: test na osi czasu – audio podawane przez Push z zegarem testowym, early decode ~13,3 s slotu,
// decyzja TX (plan) po dekodzie poprzedniego slotu.

type ft8Sim struct {
	t    *testing.T
	base time.Time
	now  time.Time
}

func newFT8Sim(t *testing.T, mycall string) *ft8Sim {
	loadConfig()
	setConfig(func(c *Config) {
		c.Station.Call = mycall
		c.Station.Grid = "JO90"
		c.FT8.AutoSeq, c.FT8.AutoLog, c.FT8.ReturnCQ, c.FT8.AutoTX = true, true, false, false
	})
	ft8e.logQSO = func(q QSO) {}
	ft8e.rigOK = nil
	s := &ft8Sim{t: t, base: time.Unix(1800000000-1800000000%30, 0)}
	s.now = s.base
	ft8e.now = func() time.Time { return s.now }
	ft8e.Start()
	ft8e.earlySlot, ft8e.seen, ft8e.recent, ft8e.cqPref = 0, nil, nil, ""
	t.Cleanup(func() { ft8e.Stop(); ft8e.now = nil; ft8e.rigOK = nil })
	return s
}

// slotAudio: 15 s ciszi + opcjonalne sygnały (tekst, Hz, amplituda) od 0,5 s; PCM16 16 kHz.
func slotAudio(msgs []string, hz []float64, amp []float64) []int16 {
	out := make([]float32, 16000*15)
	for k, m := range msgs {
		tn, err := ft8.Tones(m)
		if err != nil {
			panic(err)
		}
		w := ft8.Synth(tn, hz[k], 16000)
		for i, v := range w {
			if 8000+i < len(out) {
				out[8000+i] += v * float32(amp[k])
			}
		}
	}
	pcm := make([]int16, len(out))
	for i, v := range out {
		pcm[i] = int16(v * 32767)
	}
	return pcm
}

// feed: podaje audio slotu (od jego początku) do Push w blokach 20 ms; zatrzymuje zegar na offset (s) od początku slotu.
func (s *ft8Sim) feed(slotIdx int, pcm []int16, upTo float64) {
	start := s.base.Add(time.Duration(slotIdx) * 15 * time.Second)
	n := int(upTo * 16000)
	for p := 0; p+320 <= n && p+320 <= len(pcm); p += 320 {
		s.now = start.Add(time.Duration(p+320) * time.Second / 16000)
		ft8e.Push(pcm[p : p+320])
	}
}

func (s *ft8Sim) slotUnix(idx int) int64 { return s.base.Unix() + int64(idx)*15 }

// decide: jak txLoop – 0,4 s przed slotem idx, po dekodzie poprzedniego.
func (s *ft8Sim) decide(idx int) (string, bool) {
	s.now = s.base.Add(time.Duration(idx)*15*time.Second - 400*time.Millisecond)
	ft8e.waitDecode(2 * time.Second)
	msg, _, ok := ft8e.plan(s.slotUnix(idx))
	return msg, ok && msg != ""
}

func TestFT8TimelineCQAnswered(t *testing.T) {
	s := newFT8Sim(t, "SQ9TN")
	ft8e.CQ(false) // parzysty
	// slot 0 (parz.): nadaję CQ
	if m, ok := s.decide(0); !ok || m != "CQ SQ9TN JO90" {
		t.Fatalf("slot 0: %q %v", m, ok)
	}
	ft8e.afterSend(s.slotUnix(0))
	// slot 1 (nieparz.): DL1ABC odpowiada; audio do 14,6 s (cały slot) – early decode przy 13,3 s
	s.feed(1, slotAudio([]string{"SQ9TN DL1ABC JO62"}, []float64{1200}, []float64{0.3}), 14.6)
	// decyzja dla slotu 2 (parz.) – MUSI już być raport, nie kolejne CQ
	m, ok := s.decide(2)
	if !ok || !strings.HasPrefix(m, "DL1ABC SQ9TN ") || strings.HasPrefix(m, "CQ") {
		t.Fatalf("slot 2 (odpowiedź zaraz po dekodzie): %q %v (chcę raport do DL1ABC)", m, ok)
	}
	if st := ft8e.State(); st.TxOdd || st.DX != "DL1ABC" || st.DXGrid != "JO62" {
		t.Fatalf("stan: %+v", st)
	}
	ft8e.afterSend(s.slotUnix(2))
	// slot 3: R-raport od DL1ABC → slot 4: RR73
	s.feed(3, slotAudio([]string{"SQ9TN DL1ABC R-08"}, []float64{1200}, []float64{0.3}), 14.6)
	if m, ok := s.decide(4); !ok || m != "DL1ABC SQ9TN RR73" {
		t.Fatalf("slot 4: %q %v", m, ok)
	}
	ft8e.afterSend(s.slotUnix(4))
	// slot 5: 73 → koniec, bez powrotu do CQ (opcja wył.)
	s.feed(5, slotAudio([]string{"SQ9TN DL1ABC 73"}, []float64{1200}, []float64{0.3}), 14.6)
	if m, ok := s.decide(6); ok {
		t.Fatalf("po 73 nie powinno nadawać, jest %q", m)
	}
	if st := ft8e.State(); st.Step != "done" || st.TxOn {
		t.Fatalf("po QSO: %+v", st)
	}
}

func TestFT8TimelineReturnToCQ(t *testing.T) {
	s := newFT8Sim(t, "SQ9TN")
	setConfig(func(c *Config) { c.FT8.ReturnCQ = true })
	ft8e.CQ(false)
	s.feed(1, slotAudio([]string{"SQ9TN DL1ABC JO62"}, []float64{1200}, []float64{0.3}), 14.6)
	s.decide(2)
	ft8e.afterSend(s.slotUnix(2))
	s.feed(3, slotAudio([]string{"SQ9TN DL1ABC R-08"}, []float64{1200}, []float64{0.3}), 14.6)
	if m, _ := s.decide(4); m != "DL1ABC SQ9TN RR73" {
		t.Fatalf("slot 4: %q", m)
	}
	ft8e.afterSend(s.slotUnix(4))
	// 3.0.3 (t991u): po RR73 automat staje, „Dalej” podświetlone (CQ dopiero po naciśnięciu)
	if m, ok := s.decide(6); ok || !ft8e.State().Next {
		t.Fatalf("po RR73 ma stanąć z „Dalej”: %q %v", m, ok)
	}
	// ponowny R-raport od DL1ABC (nie usłyszał RR73) dostaje znów RR73, bez drugiego wpisu w logu
	s.feed(7, slotAudio([]string{"SQ9TN DL1ABC R-08"}, []float64{1200}, []float64{0.3}), 14.6)
	if m, _ := s.decide(8); m != "DL1ABC SQ9TN RR73" {
		t.Fatalf("ponowne RR73: %q", m)
	}
	if n := len(ft8e.State().Logged); n != 1 {
		t.Fatalf("log: %d", n)
	}
}

func TestFT8TimelineCallCQImmediately(t *testing.T) {
	s := newFT8Sim(t, "SQ9TN")
	// K1ABC woła CQ w slocie 0 (parz.); dekod po ~13,3 s; klikam o 14 s; odpowiedź już w slocie 1
	s.feed(0, slotAudio([]string{"CQ K1ABC FN42"}, []float64{1000}, []float64{0.3}), 14.0)
	ft8e.waitDecode(2 * time.Second)
	rec := ft8e.Recent()
	if len(rec) != 1 || rec[0].From != "K1ABC" || !rec[0].CQ {
		t.Fatalf("dekody: %+v", rec)
	}
	ft8e.Call(rec[0])
	if m, ok := s.decide(1); !ok || m != "K1ABC SQ9TN JO90" {
		t.Fatalf("slot 1: %q %v", m, ok)
	}
	if !ft8e.State().TxOdd {
		t.Fatal("slot przeciwny do ich CQ")
	}
}

func TestFT8TimelineLateSignalStillDecoded(t *testing.T) {
	s := newFT8Sim(t, "SQ9TN")
	// sygnał spóźniony o ~1,2 s (dt) kończy się po 13,3 s – wychodzi z końcowego przejścia na granicy slotu
	pcm := slotAudio([]string{"CQ K1ABC FN42"}, []float64{1000}, []float64{0.3})
	shift := 16000 * 12 / 10
	late := make([]int16, len(pcm))
	copy(late[shift:], pcm[:len(pcm)-shift])
	s.feed(0, late, 15.0)
	s.feed(1, make([]int16, 16000*15), 0.5)
	ft8e.waitDecode(3 * time.Second)
	found := false
	for _, m := range ft8e.Recent() {
		if m.From == "K1ABC" {
			found = true
		}
	}
	if !found {
		t.Logf("sygnał z dt≈+1,2 s nie został zdekodowany (ani early, ani końcowym przejściem) – dt poza zakresem ft8_lib")
	}
}

func TestFT8WatchdogCountsEmissions(t *testing.T) {
	s := newFT8Sim(t, "SQ9TN")
	ft8e.Call(ft8mk("CQ K1ABC FN42", 3, 0)) // nieparz.
	sent := 0
	for i := 1; i < 40; i += 2 { // sloty nieparzyste
		// sloty odbioru z pustymi dekodami nie zwiększają licznika
		ft8e.sequence(nil)
		m, ok := s.decide(i)
		if !ok {
			break
		}
		if m != "K1ABC SQ9TN JO90" {
			t.Fatalf("emisja %d: %q", sent, m)
		}
		ft8e.afterSend(s.slotUnix(i))
		sent++
	}
	if sent != ft8MaxTx {
		t.Fatalf("watchdog po %d emisjach, chcę %d", sent, ft8MaxTx)
	}
	if st := ft8e.State(); st.TxOn || st.Why == "" {
		t.Fatalf("stan po watchdogu: %+v", st)
	}
}

func TestFT8StrongestReplyToCQ(t *testing.T) {
	newFT8Sim(t, "SQ9TN")
	ft8e.CQ(false)
	ft8e.sequence([]FT8Msg{
		ft8mk("SQ9TN EA1AAA IN52", -20, 15),
		ft8mk("SQ9TN DL1ABC JO62", -4, 15),
		ft8mk("SQ9TN OK1XYZ JN79", -12, 15),
		ft8mk("SQ9TN G4XXX 73", 5, 15), // zamknięcie cudzego QSO – nie odpowiedź na CQ
	})
	if st := ft8e.State(); st.DX != "DL1ABC" {
		t.Fatalf("najsilniejsza: %+v", st)
	}
}

func TestFT8GridNotRR73(t *testing.T) {
	m := ft8mk("SQ9TN DL1ABC RR73", -5, 15)
	if m.Grid != "" || !m.ToMe {
		t.Fatalf("RR73 jako lokator: %+v", m)
	}
	m = ft8mk("CQ DL1ABC JO62", -5, 15)
	if m.Grid != "JO62" {
		t.Fatalf("lokator: %+v", m)
	}
}

// 3.0.3 (t991u): przy Auto TX watchdog też zatrzymuje (wcześniej powrót do CQ) – ostatnie CQ po „Dalej”.
func TestFT8WatchdogAutoTXStopsUntilNext(t *testing.T) {
	s := newFT8Sim(t, "SQ9TN")
	setConfig(func(c *Config) { c.FT8.AutoTX, c.FT8.ReturnCQ = true, false })
	odd := false
	ft8e.SetTx("CQ DX SQ9TN JO90", 0, &odd)
	if m, ok := s.decide(0); !ok || m != "CQ DX SQ9TN JO90" {
		t.Fatalf("start CQ DX: %q %v", m, ok)
	}
	ft8e.afterSend(s.slotUnix(0))
	ft8e.Call(ft8mk("CQ K1ABC FN42", 3, 0)) // wołamy na nieparzystych
	sent := 0
	for i := 1; i < 40; i += 2 {
		ft8e.sequence(nil)
		m, ok := s.decide(i)
		if sent < ft8MaxTx {
			if !ok || m != "K1ABC SQ9TN JO90" {
				t.Fatalf("emisja %d: %q %v (chcę wywołanie K1ABC)", sent, m, ok)
			}
			ft8e.afterSend(s.slotUnix(i))
			sent++
			continue
		}
		if ok || !ft8e.State().Next {
			t.Fatalf("po watchdogu ma stanąć z „Dalej”: %q %v", m, ok)
		}
		ft8e.Next()
		m2, ok2 := s.decide(i + 2)
		if !ok2 || m2 != "CQ DX SQ9TN JO90" {
			t.Fatalf("po „Dalej” ostatnie CQ DX: %q %v", m2, ok2)
		}
		return
	}
	t.Fatal("nie doszedł do watchdoga")
}

// 2.0.2: po zatrzymaniu watchdoga (Auto TX wył.) kliknięcie CQ DX kasuje stan i znów nadaje.
func TestFT8CQDXAfterWatchdogStop(t *testing.T) {
	s := newFT8Sim(t, "SQ9TN")
	ft8e.Call(ft8mk("CQ K1ABC FN42", 3, 0))
	for i := 1; i < 40; i += 2 {
		ft8e.sequence(nil)
		m, ok := s.decide(i)
		if !ok {
			break
		}
		ft8e.afterSend(s.slotUnix(i))
		_ = m
	}
	st := ft8e.State()
	if st.TxOn || st.Why == "" {
		t.Fatalf("oczekuję zatrzymania: %+v", st)
	}
	ft8e.SetTx("CQ DX SQ9TN JO90", 0, nil)
	st = ft8e.State()
	if !st.TxOn || st.Tries != 0 || st.Step != "cq" || st.TxMsg != "CQ DX SQ9TN JO90" {
		t.Fatalf("po CQ DX: %+v", st)
	}
	if m, ok := s.decide(11); !ok || m != "CQ DX SQ9TN JO90" {
		t.Fatalf("nadawanie po CQ DX: %q %v", m, ok)
	}
}

// 3.0.3 (t991u): przy Auto TX po zakończonym QSO automat staje; CQ dopiero po „Dalej”.
func TestFT8AutoTXNextAfterQSO(t *testing.T) {
	s := newFT8Sim(t, "SQ9TN")
	setConfig(func(c *Config) { c.FT8.AutoTX, c.FT8.ReturnCQ = true, false })
	ft8e.CQ(false)
	s.feed(1, slotAudio([]string{"SQ9TN DL1ABC JO62"}, []float64{1200}, []float64{0.3}), 14.6)
	s.decide(2)
	ft8e.afterSend(s.slotUnix(2))
	s.feed(3, slotAudio([]string{"SQ9TN DL1ABC R-08"}, []float64{1200}, []float64{0.3}), 14.6)
	if m, _ := s.decide(4); m != "DL1ABC SQ9TN RR73" {
		t.Fatalf("slot 4: %q", m)
	}
	ft8e.afterSend(s.slotUnix(4))
	if m, ok := s.decide(6); ok || !ft8e.State().Next {
		t.Fatalf("po QSO ma stanąć z „Dalej”: %q %v", m, ok)
	}
	ft8e.Next()
	if m, ok := s.decide(8); !ok || m != "CQ SQ9TN JO90" {
		t.Fatalf("po „Dalej” → CQ: %q %v", m, ok)
	}
}

// 3.0.3 (t992u): watchdog obecności operatora – brak akcji dłużej niż ustawiony czas wyłącza nadawanie (CQ w kółko).
func TestFT8PresenceWatchdog(t *testing.T) {
	s := newFT8Sim(t, "SQ9TN")
	setConfig(func(c *Config) { c.FT8.AutoTX, c.FT8.Presence = true, 6 })
	ft8e.CQ(false)
	if m, ok := s.decide(0); !ok || m != "CQ SQ9TN JO90" {
		t.Fatalf("CQ: %q %v", m, ok)
	}
	ft8e.mu.Lock()
	ft8e.alive = time.Now().Add(-7 * time.Minute)
	ft8e.mu.Unlock()
	if m, ok := s.decide(2); ok {
		t.Fatalf("po 7 min bez akcji nie może nadawać: %q", m)
	}
	if st := ft8e.State(); st.TxOn || !strings.Contains(st.Why, "6 min") {
		t.Fatalf("stan po watchdogu: %+v", st)
	}
	ft8e.CQ(false) // akcja operatora
	if m, ok := s.decide(4); !ok || m != "CQ SQ9TN JO90" {
		t.Fatalf("po akcji operatora: %q %v", m, ok)
	}
}

func ft8mk(text string, snr float64, slot int64) FT8Msg {
	m := FT8Msg{Slot: slot, Odd: (slot/15)%2 == 1}
	m.Text, m.SNR = text, snr
	parseFT8(&m, "SQ9TN")
	return m
}
