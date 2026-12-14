package ft8

import (
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func loadWav(t *testing.T, p string) []float32 {
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	i := 12
	var rate, bits uint32
	for i+8 <= len(b) {
		id := string(b[i : i+4])
		sz := int(binary.LittleEndian.Uint32(b[i+4:]))
		if id == "fmt " {
			rate = binary.LittleEndian.Uint32(b[i+12:])
			bits = uint32(binary.LittleEndian.Uint16(b[i+22:]))
		}
		if id == "data" {
			if i+8+sz > len(b) {
				sz = len(b) - i - 8
			}
			d := b[i+8 : i+8+sz]
			if bits != 16 {
				t.Skipf("format %d bit", bits)
			}
			out := make([]float32, len(d)/2)
			for k := range out {
				out[k] = float32(int16(binary.LittleEndian.Uint16(d[2*k:]))) / 32768
			}
			return Resample(out, int(rate), SampleRate)
		}
		i += 8 + sz
	}
	t.Fatal("brak data")
	return nil
}

// Prawdziwe nagrania FT8 (ft8_lib/test/wav): porównanie z listą dekodów WSJT-X (pliki .txt).
func TestDecodeRealRecordings(t *testing.T) {
	files, _ := filepath.Glob("testdata/*.wav")
	more, _ := filepath.Glob("testdata/20m_busy/*.wav")
	files = append(files, more...)
	totalExp, totalHit := 0, 0
	for _, f := range files {
		sig := loadWav(t, f)
		got := DecodeSlot(sig)
		exp, _ := os.ReadFile(strings.TrimSuffix(f, ".wav") + ".txt")
		set := map[string]bool{}
		for _, d := range got {
			set[strings.Join(strings.Fields(d.Text), " ")] = true
		}
		hit, n := 0, 0
		for _, line := range strings.Split(string(exp), "\n") {
			fs := strings.Fields(line)
			if len(fs) < 6 {
				continue
			}
			// format WSJT-X: hhmmss snr dt freq ~ wiadomość
			k := 0
			for k < len(fs) && fs[k] != "~" {
				k++
			}
			if k >= len(fs)-1 {
				continue
			}
			msg := strings.Join(fs[k+1:], " ")
			n++
			if set[msg] {
				hit++
			}
		}
		totalExp += n
		totalHit += hit
		t.Logf("%s: %d dekodów, zgodnych z WSJT-X %d/%d", filepath.Base(f), len(got), hit, n)
	}
	if totalExp == 0 || float64(totalHit) < 0.6*float64(totalExp) {
		t.Fatalf("za mało dekodów: %d/%d", totalHit, totalExp)
	}
	t.Logf("RAZEM: %d/%d (%.0f%%)", totalHit, totalExp, 100*float64(totalHit)/float64(totalExp))
}

// Round-trip: koder -> synteza GFSK -> szum -> dekoder.
func TestRoundTrip(t *testing.T) {
	msgs := []string{"CQ SQ9TN JO90", "DL1ABC SQ9TN -12", "SQ9TN DL1ABC R-08", "DL1ABC SQ9TN RR73", "SQ9TN DL1ABC 73"}
	sig := make([]float32, 15*SampleRate)
	seed := uint32(1)
	for i := range sig {
		seed = seed*1664525 + 1013904223
		sig[i] = (float32(seed>>8)/float32(1<<24) - 0.5) * 0.3
	}
	for k, m := range msgs {
		tn, err := Tones(m)
		if err != nil {
			t.Fatalf("%s: %v", m, err)
		}
		w := Synth(tn, 600+float64(k)*350, SampleRate)
		off := int(0.5 * SampleRate)
		for i, v := range w {
			sig[off+i] += v * 0.05
		}
	}
	got := DecodeSlot(sig)
	set := map[string]bool{}
	for _, d := range got {
		set[d.Text] = true
		if math.Abs(d.DT) > 0.3 {
			t.Errorf("DT %v dla %s", d.DT, d.Text)
		}
	}
	for _, m := range msgs {
		if !set[m] {
			t.Errorf("nie zdekodowano %q (mam %v)", m, got)
		}
	}
	t.Logf("round-trip: %v", got)
}
