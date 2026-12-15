package main

import (
	"os"
	"regexp"
	"strings"
	"testing"
	"time"
)

// 2.0.4: pełna sekwencja jak w WSJT-X przy włączonym Auto TX (Auto TX nadaje w kolejnych slotach,
// ale treść wynika z sekwencji – nie zawsze CQ).

func autoTXSim(t *testing.T) *ft8Sim {
	s := newFT8Sim(t, "SQ9TN")
	setConfig(func(c *Config) { c.FT8.AutoTX, c.FT8.ReturnCQ = true, false })
	return s
}

// klik na CQ stacji → Tx1, raport od niej → R+raport, RR73 → 73, potem CQ.
func TestFT8SeqClickCQFull(t *testing.T) {
	s := autoTXSim(t)
	odd := false
	ft8e.SetTx("CQ DX SQ9TN JO90", 0, &odd) // makro CQ DX, sloty parzyste
	if m, ok := s.decide(0); !ok || m != "CQ DX SQ9TN JO90" {
		t.Fatalf("slot 0: %q %v", m, ok)
	}
	ft8e.afterSend(s.slotUnix(0))
	// K1ABC woła CQ w slocie 1 (nieparz.) – klikam
	ft8e.Call(ft8mk("CQ K1ABC FN42", -7, s.slotUnix(1)))
	if m, ok := s.decide(2); !ok || m != "K1ABC SQ9TN JO90" {
		t.Fatalf("slot 2 po kliknięciu CQ: %q %v", m, ok)
	}
	ft8e.afterSend(s.slotUnix(2))
	if st := ft8e.State(); st.TxMsg != "K1ABC SQ9TN JO90" || st.Step != "call" {
		t.Fatalf("po nadaniu Tx1 pole TX: %+v", st)
	}
	s.feed(3, slotAudio([]string{"SQ9TN K1ABC -05"}, []float64{1200}, []float64{0.3}), 14.6)
	if m, ok := s.decide(4); !ok || m != "K1ABC SQ9TN R-07" {
		t.Fatalf("slot 4 (R+raport): %q %v", m, ok)
	}
	ft8e.afterSend(s.slotUnix(4))
	s.feed(5, slotAudio([]string{"SQ9TN K1ABC RR73"}, []float64{1200}, []float64{0.3}), 14.6)
	if m, ok := s.decide(6); !ok || m != "K1ABC SQ9TN 73" {
		t.Fatalf("slot 6 (73): %q %v", m, ok)
	}
	ft8e.afterSend(s.slotUnix(6))
	if st := ft8e.State(); st.TxMsg != "K1ABC SQ9TN 73" {
		t.Fatalf("w trakcie nadawania 73 pole TX nie może przeskoczyć na CQ: %q", st.TxMsg)
	}
	// 3.0.3 (t991u): po QSO automat staje; powrót do CQ DX po „Dalej”
	if m, ok := s.decide(8); ok || !ft8e.State().Next {
		t.Fatalf("slot 8 – po QSO ma stanąć z „Dalej”: %q %v", m, ok)
	}
	ft8e.Next()
	if m, ok := s.decide(10); !ok || m != "CQ DX SQ9TN JO90" {
		t.Fatalf("slot 10 – po „Dalej” CQ DX: %q %v", m, ok)
	}
}

// klik na stację, która mi odpowiada → właściwy krok; RR73 trzyma się, dopóki DX powtarza R-raport.
func TestFT8SeqClickReplyAndRR73(t *testing.T) {
	s := autoTXSim(t)
	ft8e.CQ(false)
	s.decide(0)
	ft8e.afterSend(s.slotUnix(0))
	ft8e.Call(ft8mk("SQ9TN DL1ABC JO62", -3, s.slotUnix(1)))
	if m, ok := s.decide(2); !ok || m != "DL1ABC SQ9TN -03" {
		t.Fatalf("klik na odpowiedź na CQ → raport: %q %v", m, ok)
	}
	ft8e.afterSend(s.slotUnix(2))
	ft8e.Call(ft8mk("SQ9TN DL1ABC R-08", -3, s.slotUnix(3)))
	if m, ok := s.decide(4); !ok || m != "DL1ABC SQ9TN RR73" {
		t.Fatalf("klik na R-raport → RR73: %q %v", m, ok)
	}
	ft8e.afterSend(s.slotUnix(4))
	if st := ft8e.State(); st.TxMsg != "DL1ABC SQ9TN RR73" {
		t.Fatalf("w trakcie nadawania RR73 pole TX pokazuje %q", st.TxMsg)
	}
	// DX nie usłyszał RR73 – powtarza R-raport → znów RR73
	s.feed(5, slotAudio([]string{"SQ9TN DL1ABC R-08"}, []float64{1200}, []float64{0.3}), 14.6)
	if m, ok := s.decide(6); !ok || m != "DL1ABC SQ9TN RR73" {
		t.Fatalf("powtórzony R-raport → RR73: %q %v", m, ok)
	}
	ft8e.afterSend(s.slotUnix(6))
	// cisza / 73 → stop i „Dalej” (3.0.3), CQ po naciśnięciu
	if m, ok := s.decide(8); ok || !ft8e.State().Next {
		t.Fatalf("po RR73 bez odpowiedzi ma stanąć z „Dalej”: %q %v", m, ok)
	}
	ft8e.Next()
	if m, ok := s.decide(10); !ok || m != "CQ SQ9TN JO90" {
		t.Fatalf("po „Dalej” → CQ: %q %v", m, ok)
	}
	if len(ft8e.State().Logged) != 1 {
		t.Fatalf("QSO zalogowane raz: %v", ft8e.State().Logged)
	}
}

// odebrany raport (bez klikania) → R-raport; 73 od DX po moim RR73 → CQ.
func TestFT8SeqReplyToCQReport(t *testing.T) {
	s := autoTXSim(t)
	ft8e.CQ(true)
	s.decide(1)
	ft8e.afterSend(s.slotUnix(1))
	s.feed(2, slotAudio([]string{"SQ9TN OK1XYZ JN79"}, []float64{900}, []float64{0.3}), 14.6)
	if m, _ := s.decide(3); !strings.HasPrefix(m, "OK1XYZ SQ9TN ") || strings.HasSuffix(m, "JO90") {
		t.Fatalf("raport: %q", m)
	}
	ft8e.afterSend(s.slotUnix(3))
	s.feed(4, slotAudio([]string{"SQ9TN OK1XYZ R-11"}, []float64{900}, []float64{0.3}), 14.6)
	if m, _ := s.decide(5); m != "OK1XYZ SQ9TN RR73" {
		t.Fatalf("RR73: %q", m)
	}
	ft8e.afterSend(s.slotUnix(5))
	s.feed(6, slotAudio([]string{"SQ9TN OK1XYZ 73"}, []float64{900}, []float64{0.3}), 14.6)
	// 3.0.3 (t991u): po zakończonym QSO automat staje – CQ dopiero po „Dalej”
	if m, ok := s.decide(7); ok {
		t.Fatalf("po 73 bez „Dalej” nie może nadawać: %q", m)
	}
	if !ft8e.State().Next {
		t.Fatal("po 73 „Dalej” ma być podświetlone")
	}
	ft8e.Next()
	if m, ok := s.decide(9); !ok || m != "CQ SQ9TN JO90" || ft8e.State().Next {
		t.Fatalf("po „Dalej” → CQ: %q %v", m, ok)
	}
}

// Auto TX: wybrana wiadomość idzie w kolejnych slotach (nie CQ) aż do watchdoga; potem CQ.
func TestFT8SeqNextSlotSendsSelected(t *testing.T) {
	s := autoTXSim(t)
	odd := false
	ft8e.SetTx("CQ DX SQ9TN JO90", 0, &odd)
	ft8e.Call(ft8mk("CQ K1ABC FN42", -7, s.slotUnix(1)))
	for i := 0; i < ft8MaxTx; i++ {
		idx := 2 + 2*i
		if m, ok := s.decide(idx); !ok || m != "K1ABC SQ9TN JO90" {
			t.Fatalf("emisja %d: %q %v", i+1, m, ok)
		}
		ft8e.afterSend(s.slotUnix(idx))
	}
	// 3.0.3 (t991u): po watchdogu sekwencja staje także przy Auto TX; CQ DX po „Dalej”
	if m, ok := s.decide(2 + 2*ft8MaxTx); ok || !ft8e.State().Next {
		t.Fatalf("po %d emisjach bez odpowiedzi ma stanąć: %q %v", ft8MaxTx, m, ok)
	}
	ft8e.Next()
	if m, ok := s.decide(4 + 2*ft8MaxTx); !ok || m != "CQ DX SQ9TN JO90" {
		t.Fatalf("po „Dalej” → CQ DX: %q %v", m, ok)
	}
}

// Wyścig: decyzja zapadła z CQ DX, a kliknięcie / późny dekod zmienia wiadomość na początku mojego slotu
// → txLoop nadaje od razu nową (lateMsg), a nie dokańcza CQ DX.
func TestFT8LateChangeSendsSelected(t *testing.T) {
	s := autoTXSim(t)
	odd := false
	ft8e.SetTx("CQ DX SQ9TN JO90", 0, &odd)
	m, ok := s.decide(2)
	if !ok || m != "CQ DX SQ9TN JO90" {
		t.Fatalf("decyzja: %q %v", m, ok)
	}
	ft8e.afterSend(s.slotUnix(2))
	if lm, _ := ft8e.lateMsg(s.slotUnix(2), m); lm != "" {
		t.Fatalf("bez zmian nie ma ponownego nadania: %q", lm)
	}
	s.now = s.base.Add(30*time.Second + 800*time.Millisecond)
	ft8e.Call(ft8mk("SQ9TN DL1ABC JO62", -3, s.slotUnix(1))) // odpowiedź z nieparz. slotu → nadaję w parz.
	if lm, _ := ft8e.lateMsg(s.slotUnix(2), m); lm != "DL1ABC SQ9TN -03" {
		t.Fatalf("późna zmiana powinna nadać raport od razu: %q", lm)
	}
	// klik stacji o tej samej parzystości co mój slot → nie nadajemy na jej slocie
	ft8e.Call(ft8mk("CQ K1ABC FN42", -7, s.slotUnix(2)))
	if lm, _ := ft8e.lateMsg(s.slotUnix(2), m); lm != "" {
		t.Fatalf("zła parzystość – brak późnego startu: %q", lm)
	}
	if m, ok := s.decide(3); !ok || m != "K1ABC SQ9TN JO90" {
		t.Fatalf("Tx1 w slocie przeciwnym do stacji: %q %v", m, ok)
	}
}

// emit: wysłana emisja to wybrana wiadomość (PCM do hosta), Tries liczone raz.
func TestFT8EmitSendsSelected(t *testing.T) {
	s := autoTXSim(t)
	var got [][]byte
	old := ft8e.sendTx
	ft8e.sendTx = func(slot int64, pcm []byte) error { got = append(got, pcm); return nil }
	t.Cleanup(func() { ft8e.sendTx = old })
	ft8e.Call(ft8mk("CQ K1ABC FN42", -7, s.slotUnix(1)))
	m, hz, ok := ft8e.plan(s.slotUnix(2))
	if !ok || m != "K1ABC SQ9TN JO90" {
		t.Fatalf("plan: %q", m)
	}
	if !ft8e.emit(s.slotUnix(2), m, hz, time.Now()) || len(got) != 1 || got[0][0] != 'T' {
		t.Fatalf("emit: %d", len(got))
	}
	if st := ft8e.State(); st.Tries != 1 || st.TxMsg != m {
		t.Fatalf("stan po emisji: %+v", st)
	}
}

// UI: kliknięcie dekodu wysyła tylko ft8Call (silnik wybiera krok); żaden timer nie wysyła CQ ani ft8Tx.
func TestFT8UIClickSendsCall(t *testing.T) {
	b, err := os.ReadFile("web/v1.js")
	if err != nil {
		t.Fatal(err)
	}
	js := string(b)
	if !strings.Contains(js, `send({cmd:"ft8Call",msg:d})`) {
		t.Fatal("klik dekodu musi wysyłać ft8Call z dekodem")
	}
	for _, re := range []string{`setInterval\([^)]*ft8(CQ|Tx)`, `setTimeout\([^)]*cmd:"ft8(CQ|Tx)"`} {
		if regexp.MustCompile(re).MatchString(js) {
			t.Fatalf("timer wysyła komendę FT8: %s", re)
		}
	}
}
