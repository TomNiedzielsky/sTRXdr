// SPDX-License-Identifier: GPL-3.0-only
//
// Długie znaki (SN100PZK, 161AT101) w nadawaniu FT8/FT4: obca stacja ma widzieć pełny znak,
// a emisje zwykłych znaków mają zostać co do tonu takie jak przed poprawką (testdata/krotkie.txt).
package ft8

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

const krotkiePlik = "testdata/krotkie.txt"

// Wiadomości, których poprawka nie może ruszyć: zwykłe znaki, raporty, zwykły znak do stacji o długim znaku.
var krotkie = []string{
	"CQ SQ9TN JO90", "CQ SQ9TN", "CQ DX SQ9TN JO90", "CQ POTA SQ9TN JO90", "CQ 123 SQ9TN JO90", "CQ SQ9TN/P JO90", "CQ SQ9TN/R JO90",
	"CQ PJ4/SQ9TN", "CQ K1ABC FN42", "CQ 3DA0XY KG53", "CQ 4U1UN FN30",
	"SP9ABC SQ9TN JO90", "SP9ABC SQ9TN", "SP9ABC SQ9TN -10", "SP9ABC SQ9TN R+05", "SP9ABC SQ9TN RRR", "SP9ABC SQ9TN RR73", "SP9ABC SQ9TN 73",
	"SP9ABC/P SQ9TN -10", "SN100PZK SQ9TN JO90", "SN100PZK SQ9TN -10", "SN100PZK SQ9TN R-10", "SN100PZK SQ9TN RR73", "SN100PZK SQ9TN 73",
	"PJ4/SP9ABC SQ9TN -10", "SP9ABC SN100PZK -10", "SP9ABC SN100PZK R-10", "TNX 73 GL",
}

func tonyTekst(msg string) string {
	var b strings.Builder
	for _, f := range []func(string) ([]byte, error){Tones, Tones4} {
		t, err := f(msg)
		if err != nil {
			fmt.Fprintf(&b, "%s|błąd\n", msg)
			continue
		}
		fmt.Fprintf(&b, "%s|", msg)
		for _, x := range t {
			b.WriteByte('0' + x)
		}
		b.WriteByte('\n')
	}
	return b.String()
}

// Nowy zapis tylko świadomie: KROTKIE=1 go test ./ft8 -run TestKrotkieZnakiBezZmian
func TestKrotkieZnakiBezZmian(t *testing.T) {
	var b strings.Builder
	for _, m := range krotkie {
		b.WriteString(tonyTekst(m))
	}
	if os.Getenv("KROTKIE") == "1" {
		if err := os.WriteFile(krotkiePlik, []byte(b.String()), 0644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(krotkiePlik)
	if err != nil {
		t.Fatal(err)
	}
	w, g := strings.Split(strings.ReplaceAll(string(want), "\r\n", "\n"), "\n"), strings.Split(b.String(), "\n")
	if len(w) != len(g) {
		t.Fatalf("linii %d, zapisano %d", len(g), len(w))
	}
	for i := range w {
		if w[i] != g[i] {
			t.Errorf("emisja inna niż przed poprawką:\n było %s\n jest %s", w[i], g[i])
		}
	}
}

// obca: co dekoduje stacja, która słyszy kolejne wiadomości i żadnego znaku wcześniej nie znała (poza własnym).
func obca(t *testing.T, ft4 bool, me string, msgs ...string) []string {
	t.Helper()
	var sig [][]float32
	for _, m := range msgs {
		tn, synth, n := Tones, Synth, 15*SampleRate
		if ft4 {
			tn, synth, n = Tones4, Synth4, 7*SampleRate
		}
		x, err := tn(m)
		if err != nil {
			t.Fatalf("%s: %v", m, err)
		}
		b := make([]float32, n)
		for i, v := range synth(x, 1000, SampleRate) {
			if i+SampleRate/2 < n {
				b[i+SampleRate/2] = v * 0.5
			}
		}
		sig = append(sig, b)
	}
	forgetCalls()
	Remember(me)
	var out []string
	for i, b := range sig {
		dec := DecodeSlot
		if ft4 {
			dec = DecodeFT4
		}
		d := dec(b)
		if len(d) != 1 {
			t.Fatalf("%s: dekodów %d", msgs[i], len(d))
		}
		out = append(out, d[0].Text)
	}
	return out
}

func TestDlugiZnakWidoczny(t *testing.T) {
	for _, ft4 := range []bool{false, true} {
		for _, c := range []struct{ msg, widac string }{
			{"CQ SN100PZK", "SN100PZK"}, {"CQ SN100PZK JO90", "SN100PZK"}, {"CQ DX SN100PZK JO90", "SN100PZK"}, {"CQ HF2026XM JO90", "HF2026XM"},
			{"CQ 161SD101 JO90", "161SD101"}, {"CQ 161AT101", "161AT101"},
			{"SP9ABC SN100PZK JO90", "SN100PZK"}, {"SP9ABC SN100PZK", "SN100PZK"}, {"SP9ABC PJ4/SQ9TN JO90", "PJ4/SQ9TN"},
			{"SP9ABC SN100PZK RRR", "SN100PZK"}, {"SP9ABC SN100PZK RR73", "SN100PZK"}, {"SP9ABC SN100PZK 73", "SN100PZK"},
			{"SP9ABC 161AT101 RR73", "161AT101"},
		} {
			got := obca(t, ft4, "SP9ABC", c.msg)[0]
			f := strings.Fields(got)
			if len(f) < 2 || f[1] != c.widac || strings.Contains(got, "...") {
				t.Errorf("ft4=%v %q: obca stacja widzi %q", ft4, c.msg, got)
			}
			if strings.HasPrefix(c.msg, "SP9ABC") && strings.Trim(f[0], "<>") != "SP9ABC" {
				t.Errorf("ft4=%v %q: adresat nie rozpozna siebie: %q", ft4, c.msg, got)
			}
			if w := strings.Fields(c.msg); strings.HasSuffix(c.msg, "73") || strings.HasSuffix(c.msg, "RRR") {
				if f[len(f)-1] != w[len(w)-1] {
					t.Errorf("%q: zgubione zakończenie: %q", c.msg, got)
				}
			}
		}
	}
}

// Raport nadal idzie ze skrótem znaku (tak ma FT8), ale po usłyszanym CQ skrót da się rozwinąć.
func TestDlugiZnakRaportPoCQ(t *testing.T) {
	for _, ft4 := range []bool{false, true} {
		got := obca(t, ft4, "161SD102", "CQ 161AT101", "161SD102 161AT101 -10", "161SD102 161AT101 RR73")
		if strings.Contains(strings.Join(got, "|"), "...") || !strings.HasSuffix(got[1], " -10") || !strings.HasSuffix(got[2], " RR73") {
			t.Errorf("ft4=%v: %q", ft4, got)
		}
	}
}
