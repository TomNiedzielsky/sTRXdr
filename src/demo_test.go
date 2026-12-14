// SPDX-License-Identifier: GPL-3.0-only
package main

// 2.1.0: tryb DEMO usunięty z programu; symulator widma i wirtualne radio zostają tylko dla testów.

import (
	"errors"
	"fmt"
	"math"
	"math/rand"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// ---------- DEMO: dane symulowane w dokładnie tym samym formacie co z radia ----------

type DemoSource struct{}

func (DemoSource) Name() string { return "demo" }

// demoVFO: wirtualne radio w trybie DEMO (strojenie kliknięciem działa bez CAT).
var demoVFO atomic.Uint32

type demoStation struct {
	f       float64 // częstotliwość nośnej (Hz)
	lvl     float64
	call    string
	comment string
	mode    string // lsb | cw | carrier
	ph      float64
}

var demoStations = []demoStation{
	{3725500, 120, "LY7Z", "CQ TEST", "lsb", 0.3},
	{3729800, 95, "YT0A", "59 contest", "lsb", 1.1},
	{3735000, 150, "SP9KR", "CQ SP contest", "lsb", 2.0},
	{3741500, 110, "OK1RR", "", "lsb", 0.7},
	{3748000, 165, "DL5XL", "tnx QSO", "lsb", 1.6},
	{3753700, 85, "", "", "lsb", 2.9},
	{3756000, 135, "HA8EK", "CQ HA", "lsb", 0.1},
	{3762500, 100, "S53A", "running", "lsb", 2.4},
	{3768000, 125, "OM3RM", "CQ TEST", "lsb", 1.3},
	{3772200, 90, "9A1A", "", "lsb", 0.9},
	{3751200, 150, "", "", "carrier", 0},
	{3700500, 140, "SP5ZCC", "CW", "cw", 0.5},
	{3790000, 120, "G4ABC", "QSX up", "lsb", 1.9},
}

func demoSpots() {
	now := time.Now()
	spotters := []string{"SP9PKL", "OK2PAY", "DL1NUX", "HA5KDQ", "OE3XRA", "SQ9IAU"}
	for i, s := range demoStations {
		if s.call == "" {
			continue
		}
		cluster.Add(&Spot{Freq: uint32(s.f), Call: s.call, Spotter: spotters[i%len(spotters)], Comment: s.comment,
			Time: now.Add(-time.Duration(i*2+1) * time.Minute).UnixMilli(), Src: "demo"})
	}
}

func (DemoSource) Run(stop <-chan struct{}, h *Hub) {
	h.SetState("ok", "demo", "")
	if demoVFO.Load() == 0 {
		demoVFO.Store(3750000)
	}
	demoSpots()
	defer cluster.ClearSrc("demo")
	const spanIdx = 5
	span := float64(SpanHz[spanIdx])
	binHz := span / WFSize
	rnd := rand.New(rand.NewSource(710))
	tk := time.NewTicker(time.Second / 25)
	defer tk.Stop()
	t0 := time.Now()
	lastSpots := time.Now()
	lv := make([]float64, WFSize)
	for {
		select {
		case <-stop:
			return
		case <-tk.C:
		}
		if time.Since(lastSpots) > 60*time.Second {
			demoSpots()
			lastSpots = time.Now()
		}
		t := time.Since(t0).Seconds()
		vfo := float64(demoVFO.Load())
		start := vfo - span/2
		bin := func(f float64) float64 { return (f - start) / binHz }
		for i := range lv {
			fa := start + float64(i)*binHz // szum zależny od częstotliwości bezwzględnej (stały przy strojeniu)
			lv[i] = 80 + 4*math.Sin(fa/7300) + rnd.NormFloat64()*5.5
		}
		add := func(fc, width, lvl float64) {
			c := bin(fc)
			w := width / binHz
			if w < 0.6 {
				w = 0.6
			}
			for i := int(c - 4*w); i <= int(c+4*w); i++ {
				if i >= 0 && i < WFSize {
					d := (float64(i) - c) / w
					v := 80 + lvl*math.Exp(-d*d/2)
					if v > lv[i] {
						lv[i] = v + rnd.NormFloat64()*2
					}
				}
			}
		}
		for k, s := range demoStations {
			switch s.mode {
			case "lsb": // mowa: sylaby (szum wartości ~6 Hz), pauzy w zdaniach, dryfujące formanty 300–2800 Hz pod nośną
				seed := float64(k*977 + 13)
				talk := vnoise(t*0.35, seed)                        // zdania / pauzy
				syl := math.Max(0, vnoise(t*6.5, seed+50)*1.6-0.35) // sylaby
				env := 0.0
				if talk > 0.32 {
					env = math.Min(1, syl) * math.Min(1, (talk-0.32)*6)
				}
				if env > 0.03 {
					f1 := 450 + 500*vnoise(t*2.1, seed+100)
					f2 := 1500 + 900*vnoise(t*1.7, seed+200)
					for a := 250.0; a < 2850; a += 60 {
						shape := 0.25 + math.Exp(-math.Pow((a-f1)/260, 2)) + 0.6*math.Exp(-math.Pow((a-f2)/380, 2))
						roll := 1.0
						if a > 2500 {
							roll = math.Max(0, 1-(a-2500)/350)
						}
						add(s.f-a, 55, s.lvl*env*math.Min(1, shape)*roll*(0.8+0.2*rnd.Float64()))
					}
				}
			case "cw":
				n := int(t / 0.06)
				if (n*7+k*13+n/5)%3 != 0 && (n/40)%4 != 3 {
					add(s.f, 20, s.lvl)
				}
			case "carrier":
				add(s.f+300*math.Sin(t/9), 20, s.lvl)
			}
		}
		sm := byte(60 + 40*math.Abs(math.Sin(t/3)))
		raw := BuildFrame(lv, uint32(vfo), spanIdx, 0, sm) // LSB
		h.RawRead(0, raw)
		if f, err := ParseFrame(raw); err == nil {
			h.Frame(f)
		}
	}
}

// vnoise: gładki szum wartości 0..1 (interpolacja kosinusowa), deterministyczny dla seed.
func vnoise(x, seed float64) float64 {
	h := func(i float64) float64 {
		v := math.Sin(i*127.1+seed*311.7) * 43758.5453
		return v - math.Floor(v)
	}
	i := math.Floor(x)
	f := x - i
	u := (1 - math.Cos(f*math.Pi)) / 2
	return h(i)*(1-u) + h(i+1)*u
}

// ---------- wirtualne radio DEMO ----------

type DemoRig struct {
	mu sync.Mutex
	st RigState
	x  map[string]string
}

// Set (DEMO): przyjmuje te same ramki co radio i pokazuje stan w oknie.
func (d *DemoRig) Set(cmd string) error {
	if !catAllowedSet(cmd) {
		return fmt.Errorf("niedozwolona komenda CAT %q", cmd)
	}
	s := strings.TrimSuffix(cmd, ";")
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.x == nil {
		d.x = map[string]string{}
	}
	switch {
	case strings.HasPrefix(s, "AC00"):
		d.x["AC"] = s
	case strings.HasPrefix(s, "FB") && len(s) == 11:
		var v uint32
		fmt.Sscanf(s[2:], "%d", &v)
		d.st.FB = v
	case s == "SV":
		a := demoVFO.Load()
		if d.st.FB == 0 {
			d.st.FB = a
		}
		demoVFO.Store(d.st.FB)
		d.st.FB = a
	case s == "AB":
		d.st.FB = demoVFO.Load()
	case s == "BA":
		if d.st.FB != 0 {
			demoVFO.Store(d.st.FB)
		}
	default:
		if k := ansKey(s); k != "" {
			d.x[k] = s
		}
	}
	return nil
}

var demoRig = &DemoRig{st: RigState{Src: "demo", Connected: true, MD: "1", Width: 0, Power: 100, SM: 60, SWR: 18, ID: "0800 (DEMO)"}}

func (d *DemoRig) State() RigState {
	d.mu.Lock()
	defer d.mu.Unlock()
	s := d.st
	s.FA = demoVFO.Load()
	t := float64(time.Now().UnixMilli()) / 1000
	if s.TX != 0 {
		env := math.Max(0, math.Sin(t*5.1)) * (0.6 + 0.4*math.Sin(t*0.7))
		s.PO = int(float64(s.Power)/100*200*env) + rand.Intn(6)
		s.ALC = int(60 * env)
		s.COMP = int(40 * env)
		s.SWR = 22 + rand.Intn(3)
		s.IDD = int(120 * env)
		s.SM = 0
	} else {
		s.SM = 40 + int(50*math.Abs(math.Sin(t/3))) + rand.Intn(8)
		s.PO, s.ALC, s.COMP, s.IDD = 0, 0, 0, 0
	}
	s.VDD = 190
	s.LastRx = 0
	if s.FB == 0 {
		s.FB = 14074000
	}
	if len(d.x) > 0 {
		s.X = make(map[string]string, len(d.x))
		for k, v := range d.x {
			s.X[k] = v
		}
	}
	return s
}

func (d *DemoRig) Tune(hz uint32) error {
	if hz < 1000000 || hz > 60000000 {
		return errors.New("poza zakresem DEMO")
	}
	demoVFO.Store(hz)
	return nil
}
func (d *DemoRig) SetMode(c string) error {
	if !validMode(c) {
		return errors.New("zły tryb")
	}
	d.mu.Lock()
	d.st.MD = c
	d.mu.Unlock()
	return nil
}
func (d *DemoRig) SetWidth(i int) error {
	if i < 0 || i > 23 {
		return errors.New("zła szerokość")
	}
	d.mu.Lock()
	d.st.Width = i
	d.mu.Unlock()
	return nil
}
func (d *DemoRig) SetPower(w int) error {
	if w < 5 || w > 100 {
		return errors.New("moc 5–100 W")
	}
	d.mu.Lock()
	d.st.Power = w
	d.mu.Unlock()
	return nil
}
func (d *DemoRig) SetClar(on bool, hz int) error {
	if hz < -9999 || hz > 9999 {
		return errors.New("RIT ±9999 Hz")
	}
	d.mu.Lock()
	d.st.ClarRX, d.st.Clar = on, hz
	d.mu.Unlock()
	return nil
}
func (d *DemoRig) Band(code string) error {
	f, ok := bandDefault[code]
	if !ok {
		return errors.New("złe pasmo")
	}
	demoVFO.Store(f)
	return nil
}
func (d *DemoRig) MemRecall(ch int) error {
	if ch < 1 || ch > 99 {
		return errors.New("kanał 1–99")
	}
	return nil
}
func (d *DemoRig) Key(on bool) error {
	d.mu.Lock()
	if on {
		d.st.TX = 1
	} else {
		d.st.TX = 0
	}
	d.mu.Unlock()
	return nil
}

// kody BS (CAT OM str. 7) -> domyślna częstotliwość dla DEMO
var bandDefault = map[string]uint32{"00": 1840000, "01": 3750000, "02": 5357000, "03": 7150000, "04": 10120000,
	"05": 14250000, "06": 18130000, "07": 21300000, "08": 24950000, "09": 28500000, "10": 50150000}
