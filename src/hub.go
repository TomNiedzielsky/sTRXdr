// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"log"
	"math"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Status: stan programu wysyłany do okna co 0,5 s (JSON).
type Status struct {
	Type       string       `json:"type"`
	Version    string       `json:"version"`
	Build      string       `json:"build,omitempty"` // 1.0.10: data zbudowania
	Source     string       `json:"source"`          // radio | replay
	State      string       `json:"state"`           // ok | wait | error
	Code       string       `json:"code"`            // kod komunikatu, tłumaczony w oknie (PL/ENG)
	Detail     string       `json:"detail"`          // szczegóły techniczne (status FTDI itp.)
	FPS        float64      `json:"fps"`
	Frames     uint64       `json:"frames"`
	SyncLoss   uint64       `json:"syncLoss"`
	Reopens    uint64       `json:"reopens"`
	ShortReads uint64       `json:"shortReads"`
	ReadErrors uint64       `json:"readErrors"`
	Lib        string       `json:"lib"`
	Dumping    bool         `json:"dumping"`
	DumpLeft   int          `json:"dumpLeft"`
	DumpFile   string       `json:"dumpFile"`
	OS         string       `json:"os"`
	ExeDir     string       `json:"exeDir"`
	Rig        RigState     `json:"rig"`
	Cat        RigState     `json:"cat"`
	Cluster    ClusterState `json:"cluster"`
	MaxAge     int          `json:"maxAge"`
	PTT        PTTState     `json:"ptt"`
	Audio      AudioState   `json:"audio"`
	Remote     RemoteInfo   `json:"remote"`
	Keyer      [4]bool      `json:"keyer"`
	LogVer     uint64       `json:"logVer"`
	CatSrv     *CatSrvState `json:"catSrv,omitempty"` // 3.2.0: serwer CAT (tylko gdy włączony)
	HRD        *CatSrvState `json:"hrd,omitempty"`    // port dla HRD Logbook (tylko gdy włączony)
	Sweep      *SweepState  `json:"sweep,omitempty"`  // 3.0.3: sweep S-metrem (tylko gdy jest źródłem widma)
	Rotor      *RotorState  `json:"rotor,omitempty"`  // rotor (rotor.go; tylko gdy włączony)
	AutoRF     *AutoRFState `json:"autoRF,omitempty"` // Auto RF Gain (autorf.go; tylko gdy włączone)
	ParamHex   string       `json:"paramHex"`         // surowy blok parametrów ostatniej ramki (diagnostyka)
}

type Source interface {
	Name() string
	Run(stop <-chan struct{}, h *Hub)
}

type Hub struct {
	mu        sync.Mutex
	st        Status
	simulated bool

	fpsCount int
	fpsT     time.Time

	dumpF     *os.File
	dumpStart time.Time

	stop chan struct{}
	done chan struct{}

	OnFrame func(f *Frame, simulated bool)
	param   [DataLen]byte
}

func NewHub() *Hub {
	return &Hub{st: Status{Type: "status", Version: Version, Build: buildDate(), ExeDir: dataDir()}}
}

func (h *Hub) Snapshot() Status {
	h.mu.Lock()
	s := h.st
	if time.Since(h.fpsT) > 3*time.Second {
		s.FPS = 0
	}
	h.mu.Unlock()
	s.Cat = cat.State()
	s.Rig = rigState()
	s.Cluster = cluster.State()
	s.MaxAge = getConfig().Cluster.MaxAge
	s.PTT = ptt.State()
	s.Audio = audio.State()
	s.Remote = clients.Info()
	s.Keyer = keyerHasCached()
	s.LogVer = logbook.Ver()
	s.Sweep = sweep.State()
	s.CatSrv, s.HRD = catSrv.state(getConfig().CatSrv), hrdSrv.state(getConfig().HRD)
	s.AutoRF = autoRFc.State()
	s.Rotor = rotorState()
	h.mu.Lock()
	s.ParamHex = hex.EncodeToString(h.param[:])
	h.mu.Unlock()
	return s
}

// SetState: kod komunikatu + szczegóły (log tylko przy zmianie).
func (h *Hub) SetState(state, code, detail string) {
	h.mu.Lock()
	changed := h.st.Code != code || h.st.Detail != detail
	h.st.State, h.st.Code, h.st.Detail = state, code, detail
	h.mu.Unlock()
	if changed {
		log.Printf("[%s] %s %s", state, code, detail)
	}
}

func (h *Hub) SetLib(s string) { h.mu.Lock(); h.st.Lib = s; h.mu.Unlock() }

func (h *Hub) Count(field string) {
	h.mu.Lock()
	switch field {
	case "sync":
		h.st.SyncLoss++
	case "reopen":
		h.st.Reopens++
	case "short":
		h.st.ShortReads++
	case "readerr":
		h.st.ReadErrors++
	}
	h.mu.Unlock()
}

// StartSource zatrzymuje bieżące źródło i uruchamia nowe.
func (h *Hub) StartSource(s Source) {
	h.mu.Lock()
	stop, done := h.stop, h.done
	h.mu.Unlock()
	if stop != nil {
		close(stop)
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			log.Printf("poprzednie źródło nie zatrzymało się w 5 s")
		}
	}
	h.mu.Lock()
	h.stop, h.done = make(chan struct{}), make(chan struct{})
	h.st.Source = s.Name()
	h.st.Frames, h.st.SyncLoss, h.st.Reopens, h.st.ShortReads, h.st.ReadErrors, h.st.FPS = 0, 0, 0, 0, 0, 0
	h.st.Lib = ""
	h.simulated = !realSource(s.Name())
	stop, done = h.stop, h.done
	h.mu.Unlock()
	log.Printf("źródło: %s", s.Name())
	go func() { defer close(done); s.Run(stop, h) }()
}

// RawRead: każdy surowy odczyt SPI (przed sprawdzeniem synchronizacji) — do zrzutu.
// Format pliku jak w n1mm-scope-bridge ("N1MMSB1-RAW"), żeby dało się go analizować tymi samymi narzędziami.
func (h *Hub) RawRead(status uint32, data []byte) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.dumpF == nil {
		return
	}
	var hdr [16]byte
	binary.LittleEndian.PutUint64(hdr[0:], math.Float64bits(time.Since(h.dumpStart).Seconds()))
	binary.LittleEndian.PutUint32(hdr[8:], status)
	binary.LittleEndian.PutUint32(hdr[12:], uint32(len(data)))
	h.dumpF.Write(hdr[:])
	h.dumpF.Write(data)
	h.st.DumpLeft--
	if h.st.DumpLeft <= 0 {
		h.closeDumpLocked()
	}
}

func (h *Hub) closeDumpLocked() {
	if h.dumpF != nil {
		h.dumpF.Close()
		h.dumpF = nil
		log.Printf("zrzut zapisany: %s", h.st.DumpFile)
	}
	h.st.Dumping = false
	h.st.DumpLeft = 0
}

func (h *Hub) StartDump(n int) error {
	if n <= 0 || n > 5000 {
		n = 300
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.dumpF != nil {
		return nil
	}
	name := filepath.Join(dataDir(), fmt.Sprintf("zrzut-widma-%s-%s.raw", h.st.Source, time.Now().Format("20060102-150405")))
	f, err := os.Create(name)
	if err != nil {
		return err
	}
	fmt.Fprintf(f, "N1MMSB1-RAW FT-710 %d\n", FrameSize)
	h.dumpF, h.dumpStart = f, time.Now()
	h.st.Dumping, h.st.DumpLeft, h.st.DumpFile = true, n, name
	log.Printf("zrzut %d odczytów do %s", n, name)
	return nil
}

// Frame: poprawna ramka — licz i roześlij do okien.
func (h *Hub) Frame(f *Frame) {
	beat(&beatSpec) // watchdog zawieszenia
	specSeen.Store(true)
	cursorRedirect(f) // 1.0.4: CURSOR nieobsługiwany → CENTER
	h.mu.Lock()
	if !f.Prepared {
		applyAxisK(f) // tylko ramki FT4222 (FT-710) – własne źródła sTRXdr mają oś już przeliczoną
	}
	h.st.Frames++
	now := time.Now()
	if h.fpsT.IsZero() {
		h.fpsT = now
	}
	h.fpsCount++
	if dt := now.Sub(h.fpsT).Seconds(); dt >= 1 {
		h.st.FPS = math.Round(float64(h.fpsCount)/dt*10) / 10
		h.fpsCount, h.fpsT = 0, now
	}
	if h.st.Code != "ok" && h.st.Code != "replay" {
		// pierwsza dobra ramka po błędzie
		if h.simulated {
			h.st.State, h.st.Code, h.st.Detail = "ok", h.st.Source, ""
		} else {
			h.st.State, h.st.Code, h.st.Detail = "ok", "ok", ""
		}
	}
	h.param = f.Param
	sim, cb := h.simulated, h.OnFrame
	h.mu.Unlock()
	if cb != nil {
		cb(f, sim)
	}
}

// Counters: liczba ramek i FPS (lekki odczyt do STAT; bez pełnej migawki stanu).
func (h *Hub) Counters() (frames uint64, fps float64) {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.st.Frames, h.st.FPS
}

func (h *Hub) SourceName() string { h.mu.Lock(); defer h.mu.Unlock(); return h.st.Source }

func exeDir() string {
	p, err := os.Executable()
	if err != nil {
		return "."
	}
	if r, err := filepath.EvalSymlinks(p); err == nil {
		p = r
	}
	return filepath.Dir(p)
}

// Oś widma (pomiar SQ9TN, ANALIZA.md §10): 850 binów radia obejmuje span/0,93 wokół środka okna.
// Krawędzie w ramce = prawdziwy zakres binów; okna przeglądarki pokazują nominalny span (biny poza nim obcięte).
const axisK = 0.93

func applyAxisK(f *Frame) {
	if f.SpanHz == 0 || f.EndHz <= f.StartHz {
		return
	}
	c := (uint64(f.StartHz) + uint64(f.EndHz)) / 2
	half := uint64(float64(f.EndHz-f.StartHz) / axisK / 2)
	if c <= half {
		return
	}
	f.StartHz, f.EndHz = uint32(c-half), uint32(c+half)
}
