package cw

import (
	"encoding/binary"
	"encoding/json"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func synth(text string, wpm int, f0 float64, rate int, snrNoise float64, seed int64) []float32 {
	dit := 1.2 / float64(wpm)
	var out []float32
	r := rand.New(rand.NewSource(seed))
	add := func(on bool, units float64) {
		n := int(units * dit * float64(rate))
		for i := 0; i < n; i++ {
			v := 0.0
			if on {
				v = 0.5 * math.Sin(2*math.Pi*f0*float64(len(out))/float64(rate))
			}
			v += r.NormFloat64() * snrNoise
			out = append(out, float32(v))
		}
	}
	add(false, 10)
	for _, c := range Encode(text) {
		if c == " " {
			add(false, 4)
			continue
		}
		for i, e := range c {
			if i > 0 {
				add(false, 1)
			}
			if e == '.' {
				add(true, 1)
			} else {
				add(true, 3)
			}
		}
		add(false, 3)
	}
	add(false, 10)
	return out
}

func lev(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	d := make([]int, len(rb)+1)
	for j := range d {
		d[j] = j
	}
	for i := 1; i <= len(ra); i++ {
		prev := d[0]
		d[0] = i
		for j := 1; j <= len(rb); j++ {
			t := d[j]
			c := 1
			if ra[i-1] == rb[j-1] {
				c = 0
			}
			d[j] = min(d[j]+1, d[j-1]+1, prev+c)
			prev = t
		}
	}
	return d[len(rb)]
}

func decodeAll(x []float32, rate int) string {
	d := New(rate)
	var b strings.Builder
	for i := 0; i < len(x); i += 320 {
		e := min(i+320, len(x))
		b.WriteString(d.Push(x[i:e]))
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

func TestSynthetic(t *testing.T) {
	text := "CQ CQ DE SQ9TN SQ9TN K"
	for _, wpm := range []int{15, 22, 30} {
		got := decodeAll(synth(text, wpm, 650, 16000, 0.05, 1), 16000)
		cer := float64(lev(got, text)) / float64(len(text))
		t.Logf("%d WPM: %q CER %.0f%%", wpm, got, cer*100)
		if cer > 0.15 {
			t.Errorf("%d WPM: za dużo błędów: %q", wpm, got)
		}
	}
}

// Zestaw cw-lab (240 nagrań syntetycznych z szumem/QSB/QRM): CER porównywalny z ours-v1.
func TestCWLab(t *testing.T) {
	if os.Getenv("CWLAB") == "" {
		t.Skip("ustaw CWLAB=1 (pełny zestaw cw-lab, ~4 min)")
	}
	dir := "../../../../cw-lab/data/synth"
	b, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		t.Skip("brak cw-lab")
	}
	var man []struct {
		File     string `json:"file"`
		TextNorm string `json:"text_norm"`
		Fs       int    `json:"fs"`
		SNR      int    `json:"snr_db"`
	}
	json.Unmarshal(b, &man)
	var errs, tot int
	bySNR := map[int][2]int{}
	for _, m := range man {
		raw, err := os.ReadFile(filepath.Join(dir, m.File))
		if err != nil || len(raw) < 44 {
			continue
		}
		n := (len(raw) - 44) / 2
		x := make([]float32, n)
		for i := range x {
			x[i] = float32(int16(binary.LittleEndian.Uint16(raw[44+2*i:]))) / 32768
		}
		ref := strings.ReplaceAll(m.TextNorm, "*", "")
		got := decodeAll(x, m.Fs)
		e := lev(got, strings.Join(strings.Fields(ref), " "))
		errs += e
		tot += len(ref)
		v := bySNR[m.SNR]
		bySNR[m.SNR] = [2]int{v[0] + e, v[1] + len(ref)}
	}
	if tot == 0 {
		t.Skip("brak plików")
	}
	t.Logf("cw-lab synth: CER %.1f%% (%d plików)", 100*float64(errs)/float64(tot), len(man))
	for _, snr := range []int{20, 10, 0, -5, -10} {
		if v := bySNR[snr]; v[1] > 0 {
			t.Logf("  SNR %+d dB: CER %.1f%%", snr, 100*float64(v[0])/float64(v[1]))
		}
	}
}
