package psk

// Symulacja toru TX PSK31 (jak w programie: Modulate 16 kHz ×0,5 → int16 → WebAudio 48 kHz (interpolacja liniowa),
// HP 120 Hz / LP 2900 Hz (biquad Q 0,7), kompresor opcjonalny) + zakłócenia po stronie radia; dekoder programu.
import (
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"testing"
)

type biq struct{ b0, b1, b2, a1, a2, x1, x2, y1, y2 float64 }

func newBiq(kind string, f, q, fs float64) *biq {
	w := 2 * math.Pi * f / fs
	al := math.Sin(w) / (2 * q)
	c := math.Cos(w)
	var b0, b1, b2 float64
	if kind == "lp" {
		b0, b1, b2 = (1-c)/2, 1-c, (1-c)/2
	} else {
		b0, b1, b2 = (1+c)/2, -(1 + c), (1+c)/2
	}
	a0 := 1 + al
	return &biq{b0: b0 / a0, b1: b1 / a0, b2: b2 / a0, a1: -2 * c / a0, a2: (1 - al) / a0}
}
func (b *biq) run(x float64) float64 {
	y := b.b0*x + b.b1*b.x1 + b.b2*b.x2 - b.a1*b.y1 - b.a2*b.y2
	b.x2, b.x1, b.y2, b.y1 = b.x1, x, b.y1, y
	return y
}

// progChain: tor programu do wyjścia karty (48 kHz).
func progChain(text string, fc float64, comp bool) []float64 {
	sig := Modulate(" "+text+" ", fc, 16000, 31.25)
	q := make([]float64, len(sig))
	for i, v := range sig {
		q[i] = float64(int16(float64(v)*0.5*32767)) / 32768
	}
	out := make([]float64, 0, 3*len(q)+48000)
	out = append(out, make([]float64, 14400)...) // 300 ms opóźnienia startu (ramka 'T')
	hp, lp := newBiq("hp", 120, 0.7, 48000), newBiq("lp", 2900, 0.7, 48000)
	env, g := 0.0, 1.0
	for i := 0; i < 3*len(q); i++ {
		p := float64(i) / 3
		k := int(p)
		a := q[k]
		if k+1 < len(q) {
			a += (q[k+1] - q[k]) * (p - float64(k))
		}
		y := lp.run(hp.run(a))
		if comp { // DynamicsCompressor: próg -24 dB, 4:1, atak 5 ms, zwolnienie 150 ms (uproszczony)
			lv := math.Abs(y)
			if lv > env {
				env += (lv - env) * (1 - math.Exp(-1/(0.005*48000)))
			} else {
				env += (lv - env) * (1 - math.Exp(-1/(0.15*48000)))
			}
			db := 20 * math.Log10(env+1e-9)
			gdb := 0.0
			if db > -24 {
				gdb = (-24 + (db+24)/4) - db
			}
			g = math.Pow(10, gdb/20)
			y *= g
		}
		out = append(out, y)
	}
	return append(out, make([]float64, 14400)...)
}

func decode48(x []float64, fc float64) string {
	// odbiornik: 48 kHz → 16 kHz (filtr + decymacja), dekoder programu
	lp := newBiq("lp", 6000, 0.7, 48000)
	lp2 := newBiq("lp", 6000, 0.7, 48000)
	f := make([]float32, 0, len(x)/3)
	for i, v := range x {
		y := lp2.run(lp.run(v))
		if i%3 == 0 {
			f = append(f, float32(y))
		}
	}
	d := NewDecoder(16000, 31.25, fc)
	s := ""
	for i := 0; i < len(f); i += 320 {
		e := i + 320
		if e > len(f) {
			e = len(f)
		}
		s += d.Push(f[i:e])
	}
	return s
}

func wav(name string, x []float64) {
	f, err := os.Create(name)
	if err != nil {
		return
	}
	defer f.Close()
	n := len(x)
	h := []byte("RIFF\x00\x00\x00\x00WAVEfmt \x10\x00\x00\x00\x01\x00\x01\x00\x80\xbb\x00\x00\x00\x77\x01\x00\x02\x00\x10\x00data\x00\x00\x00\x00")
	binary.LittleEndian.PutUint32(h[4:], uint32(36+2*n))
	binary.LittleEndian.PutUint32(h[40:], uint32(2*n))
	f.Write(h)
	b := make([]byte, 2*n)
	for i, v := range x {
		v = math.Max(-1, math.Min(1, v))
		binary.LittleEndian.PutUint16(b[2*i:], uint16(int16(v*32767)))
	}
	f.Write(b)
}

func TestSimTX(t *testing.T) {
	if os.Getenv("PSKSIM") == "" {
		t.Skip("PSKSIM=1")
	}
	os.MkdirAll("/tmp/psksim", 0o755)
	msg := "HALO HALO PIOTREK TU SQ9TN TEST PSK31 1234567890"
	fc := 1500.0
	base := progChain(msg, fc, false)
	type imp struct {
		name string
		f    func([]float64) []float64
	}
	clip := func(lvl float64) func([]float64) []float64 {
		return func(x []float64) []float64 {
			y := make([]float64, len(x))
			for i, v := range x {
				y[i] = math.Max(-lvl, math.Min(lvl, v))
			}
			return y
		}
	}
	rate := func(r float64) func([]float64) []float64 { // inne tempo karty (np. 44,1 vs 48 kHz)
		return func(x []float64) []float64 {
			n := int(float64(len(x)) / r)
			y := make([]float64, n)
			for i := range y {
				p := float64(i) * r
				k := int(p)
				if k+1 < len(x) {
					y[i] = x[k] + (x[k+1]-x[k])*(p-float64(k))
				}
			}
			return y
		}
	}
	gaps := func(every, ms int) func([]float64) []float64 { // przerwy (underrun) co every ms na ms
		return func(x []float64) []float64 {
			y := append([]float64{}, x...)
			for s := every * 48; s < len(y); s += every * 48 {
				for i := s; i < s+ms*48 && i < len(y); i++ {
					y[i] = 0
				}
			}
			return y
		}
	}
	agc := func(att, rel float64) func([]float64) []float64 { // AMC/ALC jako szybka ARW do stałej obwiedni
		return func(x []float64) []float64 {
			y := make([]float64, len(x))
			env := 0.3
			for i, v := range x {
				lv := math.Abs(v)
				if lv > env {
					env += (lv - env) * (1 - math.Exp(-1/(att*48000)))
				} else {
					env += (lv - env) * (1 - math.Exp(-1/(rel*48000)))
				}
				y[i] = v * 0.3 / math.Max(env, 0.003)
			}
			return y
		}
	}
	for _, c := range []imp{
		{"tor programu (101D = FTDX10 = FT-710)", func(x []float64) []float64 { return x }},
		{"kompresor programowy TX wł.", func([]float64) []float64 { return progChain(msg, fc, true) }},
		{"ALC: obcięcie do 50% szczytu", clip(0.25)},
		{"ALC: obcięcie do 10% szczytu", clip(0.05)},
		{"tempo karty 44,1/48", rate(44100.0 / 48000)},
		{"tempo karty 0,5%", rate(1.005)},
		{"tempo karty 1%", rate(1.01)},
		{"tempo karty 2%", rate(1.02)},
		{"tempo karty 4%", rate(1.04)},
		{"przerwy 10 ms co 100 ms", gaps(100, 10)},
		{"przerwy 2 ms co 20 ms", gaps(20, 2)},
		{"ARW szybka (1 ms / 10 ms)", agc(0.001, 0.010)},
		{"ARW AMC (5 ms / 150 ms)", agc(0.005, 0.15)},
	} {
		y := c.f(base)
		wav(fmt.Sprintf("/tmp/psksim/%02d.wav", len(c.name)%100), y)
		fc2 := fc
		if m := map[string]float64{"tempo karty 44,1/48": 48000.0 / 44100, "tempo karty 0,5%": 1.005, "tempo karty 1%": 1.01, "tempo karty 2%": 1.02, "tempo karty 4%": 1.04}[c.name]; m > 0 {
			fc2 = fc * m
		}
		fmt.Printf("%-40s → %q\n", c.name, decode48(y, fc2))
	}
	wav("/tmp/psksim/base.wav", base)
}

// TestTXChainDecodes: tor TX programu (ten sam dla FT-710, FTDX101D i FTDX10) – tekst wraca bez błędów,
// także z kompresorem programowym.
func TestTXChainDecodes(t *testing.T) {
	msg := "HALO HALO PIOTREK TU SQ9TN TEST PSK31 1234567890"
	for _, comp := range []bool{false, true} {
		if got := decode48(progChain(msg, 1500, comp), 1500); got != " "+msg+" " {
			t.Errorf("kompresor=%v: %q", comp, got)
		}
	}
}
