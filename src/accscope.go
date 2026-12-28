// SPDX-License-Identifier: GPL-3.0-only
// Widmo FTDX10 i FTDX101D z gniazda ACC przez małą płytkę (ESP32-S3 / STM32 / RP2040) podłączoną do USB komputera.
// Radio wysyła przez ACC te same ramki 4096 B co FT-710, tylko ze strojeniem w innych bajtach; płytka przekazuje je
// jako port szeregowy. Program tylko czyta z płytki, nic do niej ani do radia tędy nie wysyła.
// Układ ramki: github.com/mm5agm/Yaesu_ACC_Spectrum (docs/protocol.md, pomiary YO9VA). Szczegóły: ../docs/SCU-LAN10.md.
package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"go.bug.st/serial"
)

// AccConf: płytka wybrana w Ustawienia → Radio.
type AccConf struct {
	Board string `json:"board"` // klucz accBoards
	Port  string `json:"port"`  // port szeregowy płytki
}

// accBoard: jak otworzyć port płytki i jak wyciąć ramkę ze strumienia.
type accBoard struct {
	dtr  bool                                  // program płytki wysyła dane dopiero przy DTR
	next func(buf []byte) (frame, rest []byte) // frame == nil: za mało danych, rest = co zostawić
}

var accBoards = map[string]accBoard{
	"mm5agm":  {false, accNextMM5}, // ESP32-S3, własne USB: zmiany DTR/RTS resetują płytkę
	"hub":     {true, accNextHub},  // SLTPLAN/FTDX10_WF_HUB: ESP32-S3 i STM32F103
	"dx10con": {true, accNextDX10}, // DX10 Console (dx10console.pl): ESP32-S3
	"rp2040":  {true, accNextRP},   // rysiekuk/FTDX10_RP2040_SPI_USB
}

func (a *AccConf) norm() {
	if _, ok := accBoards[a.Board]; !ok {
		a.Board = "mm5agm"
	}
	a.Port = strings.TrimSpace(a.Port)
}

// ---------- wycinanie ramek ze strumienia ----------

// accKeep: nagłówek nieznaleziony – zostaje tylko końcówka, w której mógł się zacząć.
func accKeep(buf []byte, n int) []byte {
	if len(buf) > n {
		return buf[len(buf)-n:]
	}
	return buf
}

// accNextMM5: „YA”, typ (F = ramka, T = tekst), znaczniki, długość LE, numer LE, dane.
func accNextMM5(buf []byte) (frame, rest []byte) {
	const hdr = 8
	for {
		i := bytes.Index(buf, []byte("YA"))
		if i < 0 {
			return nil, accKeep(buf, 1)
		}
		buf = buf[i:]
		if len(buf) < hdr {
			return nil, buf
		}
		n := int(binary.LittleEndian.Uint16(buf[4:]))
		if !(buf[2] == 'F' && n == FrameSize || buf[2] == 'T' && n < 1024) {
			buf = buf[1:]
			continue
		}
		if len(buf) < hdr+n {
			return nil, buf
		}
		if buf[2] == 'F' {
			return buf[hdr : hdr+n], buf[hdr+n:]
		}
		buf = buf[hdr+n:]
	}
}

// accNextHub: 66 CC FF, długość BE, XOR danych, dane.
func accNextHub(buf []byte) (frame, rest []byte) {
	const hdr = 6
	for {
		i := bytes.Index(buf, []byte{0x66, 0xCC, 0xFF})
		if i < 0 {
			return nil, accKeep(buf, 2)
		}
		buf = buf[i:]
		if len(buf) < hdr {
			return nil, buf
		}
		if binary.BigEndian.Uint16(buf[3:]) != FrameSize { // ramka niepełna albo przypadkowe 66 CC FF
			buf = buf[1:]
			continue
		}
		if len(buf) < hdr+FrameSize {
			return nil, buf
		}
		var x byte
		for _, b := range buf[hdr : hdr+FrameSize] {
			x ^= b
		}
		if x == buf[5] {
			return buf[hdr : hdr+FrameSize], buf[hdr+FrameSize:]
		}
		buf = buf[1:]
	}
}

// accNextDX10: AA 55, długość LE (00 10 = 4096), dane. Bez sumy kontrolnej; opis od użytkownika płytki (28.12.2026).
func accNextDX10(buf []byte) (frame, rest []byte) {
	hdr := []byte{0xAA, 0x55, FrameSize & 0xFF, FrameSize >> 8}
	i := bytes.Index(buf, hdr)
	if i < 0 {
		return nil, accKeep(buf, len(hdr)-1)
	}
	buf = buf[i:]
	if len(buf) < len(hdr)+FrameSize {
		return nil, buf
	}
	buf = buf[len(hdr):]
	return buf[:FrameSize], buf[FrameSize:]
}

// accNextRP: gołe ramki 4096 B; płytka wpisuje na końcu 4 × FF 01 EE 01.
func accNextRP(buf []byte) (frame, rest []byte) {
	tail := bytes.Repeat(SyncTail, 4)
	for {
		i := bytes.Index(buf, tail)
		if i < 0 {
			return nil, accKeep(buf, FrameSize)
		}
		end := i + len(tail)
		if end >= FrameSize {
			return buf[end-FrameSize : end], buf[end:]
		}
		buf = buf[end:] // początek strumienia w środku ramki
	}
}

// accLayout: gdzie w ramce leży widmo i strojenie jednego odbiornika (numery bajtów).
type accLayout struct {
	bins, mode, span, vfo, left int
	span2                       int                               // drugie miejsce spanu (0 = brak): ważniejsze, gdy niezerowe
	op                          int                               // emisja: numer jak OpModeNames (0 = nieznane miejsce)
	center                      byte                              // numer trybu CENTER w dwóch górnych bitach bajtu span
	same                        func(raw []byte, vfo uint32) bool // druga kopia VFO w ramce – sprawdza, czy to to radio
}

// accBCD: druga kopia VFO w FTDX101 – 8 cyfr BCD, Hz.
func accBCD(at int) func([]byte, uint32) bool {
	return func(raw []byte, vfo uint32) bool {
		v, err := decodeBCD(raw[at : at+4])
		return err == nil && v == vfo
	}
}

// accRadios: radia z widmem na gnieździe ACC → odbiorniki [MAIN, SUB]. FT-710 nie ma tego gniazda (widmo idzie po USB).
var accRadios = map[string][]accLayout{
	"ftdx10": {{0, 2917, 3030, 3038, 3046, 0, 2960, 0, func(raw []byte, vfo uint32) bool {
		return binary.BigEndian.Uint32(raw[3042:]) == vfo
	}}},
	"ftdx101d": {{0, 2917, 3062, 3068, 3076, 0, 0, 1, accBCD(2961)}, {850, 2918, 3084, 3094, 3098, 0, 0, 1, accBCD(3009)}},
}

func accModel(id string) bool { return len(accRadios[id]) > 0 }

// accRx: odbiornik, którego widmo pokazuje okno (FTDX101D: przyciski MAIN/SUB).
func accRx(model, board string) accLayout {
	rx := accRadios[model]
	l := rx[0]
	if len(rx) > 1 && rxSub.Load() {
		l = rx[1]
	}
	if model == "ftdx10" && board == "dx10con" {
		l.span2 = DataOffset + 62 // tak odczytał to użytkownik płytki DX10 Console; w innych nagraniach FTDX10 jest tu 0
	}
	return l
}

// spanByCAT: gdy oba miejsca spanu się różnią, a radio podaje przez CAT ten z l.span, drugie miejsce nie jest spanem.
func (l accLayout) spanByCAT(raw []byte, ss05 string) accLayout {
	if len(ss05) >= 5 && len(raw) == FrameSize && raw[l.span]&0x0F == ss05[4]-'0' {
		l.span2 = 0
	}
	return l
}

// parseAccFrame: ramka z gniazda ACC. Częstotliwości w Hz (BE); widmo i oś jak w FT-710 (oś przelicza Hub.Frame).
func parseAccFrame(raw []byte, l accLayout) (*Frame, error) {
	if len(raw) != FrameSize {
		return nil, fmt.Errorf("ramka ma %d B zamiast %d", len(raw), FrameSize)
	}
	be := func(i int) uint32 { return binary.BigEndian.Uint32(raw[i:]) }
	vfo, idx, mode := be(l.vfo), int(raw[l.span]&0x0F), raw[l.mode]
	if l.span2 > 0 && raw[l.span2]&0x0F != 0 {
		idx = int(raw[l.span2] & 0x0F)
	}
	if vfo == 0 || vfo > 500_000_000 || !l.same(raw, vfo) || idx >= len(SpanHz) || mode > 11 {
		return nil, errors.New("to nie jest ramka wybranego radia")
	}
	f := &Frame{SpanIdx: byte(idx), SpanHz: SpanHz[idx], VFOA: vfo, VFOABin: vfo, ScopeStart: be(l.left),
		Raw32: raw[l.span], Raw17: mode, ScopeCode: "0123456789AB"[mode]}
	if l.op > 0 {
		f.OpMode = raw[l.op]
	}
	for i := range f.Bins {
		f.Bins[i] = ^raw[l.bins+i]
	}
	if raw[l.span]>>6 == l.center { // CENTER: lewy brzeg w ramce bywa nieaktualny, środek = VFO
		half := f.SpanHz / 2
		if vfo < half {
			return nil, errors.New("VFO mniejsze niż pół spanu")
		}
		f.Family, f.StartHz = FamCenter, vfo-half
	} else { // CURSOR i FIX: radio podaje lewy brzeg, więc oś jest dokładna i nie trzeba przełączać radia na CENTER
		f.Family, f.StartHz = FamFixed, f.ScopeStart
	}
	f.EndHz = f.StartHz + f.SpanHz
	return f, nil
}

// ---------- port ----------

// accPortErr: kod komunikatu, gdy portu nie wolno otworzyć. Portów radia (CAT, CW, każdy CP210x) nie otwieramy nigdy:
// zmiana DTR/RTS na nich mogłaby włączyć nadawanie.
func accPortErr(port string, c Config, det []portInfo) string {
	if port == "" {
		return "acc_port"
	}
	for _, p := range []string{c.CAT.Port, c.CW.Port} {
		if strings.EqualFold(port, strings.TrimSpace(p)) {
			return "acc_radio"
		}
	}
	for _, p := range det {
		if strings.EqualFold(port, p.Name) && strings.EqualFold(p.VID, "10C4") {
			return "acc_radio"
		}
	}
	return ""
}

// accRTS: DX10 Console – obie linie włączone, jak w programie, z którym płytka działała u użytkownika.
// Tylko na własnym USB układu Espressif: na innym porcie RTS mógłby włączyć nadawanie.
func accRTS(board, port string, det []portInfo) bool {
	for _, p := range det {
		if board == "dx10con" && strings.EqualFold(port, p.Name) && strings.EqualFold(p.VID, "303A") {
			return true
		}
	}
	return false
}

func accOpen(port string, dtr, rts bool) (serial.Port, error) {
	mode := &serial.Mode{BaudRate: 115200, DataBits: 8, StopBits: serial.OneStopBit,
		InitialStatusBits: &serial.ModemOutputBits{RTS: rts, DTR: dtr}}
	p, err := serial.Open(port, mode)
	if err != nil && strings.Contains(err.Error(), "modem bits") {
		mode.InitialStatusBits = nil
		p, err = serial.Open(port, mode)
	}
	if err != nil {
		return nil, err
	}
	if err := p.SetReadTimeout(300 * time.Millisecond); err != nil {
		p.Close()
		return nil, err
	}
	return p, nil
}

// ---------- źródło widma ----------

type AccSource struct{}

func (AccSource) Name() string { return "acc" }

func (AccSource) Run(stop <-chan struct{}, h *Hub) {
	for {
		cf := getConfig()
		if !accModel(cf.Radio.Model) { // zmiana radia w toku – źródło zaraz zostanie zatrzymane
			if sleepOrStop(stop, 200*time.Millisecond) {
				return
			}
			continue
		}
		a, det := cf.Radio.Acc, listPortInfo()
		if code := accPortErr(a.Port, cf, det); code != "" {
			h.SetState("wait", code, a.Port)
		} else if p, err := accOpen(a.Port, accBoards[a.Board].dtr, accRTS(a.Board, a.Port, det)); err != nil {
			h.SetState("wait", "acc_open", a.Port+": "+err.Error())
		} else {
			log.Printf("widmo ACC: płytka %s, port %s", a.Board, a.Port)
			h.SetState("wait", "acc", a.Port)
			err := accRead(stop, h, p, a.Board, cf.Radio.Model)
			p.Close()
			if err == nil {
				return // zatrzymane przez użytkownika
			}
			h.SetState("wait", "acc_open", a.Port+": "+err.Error())
		}
		if sleepOrStop(stop, 2*time.Second) {
			return
		}
	}
}

// accRead: czyta ramki do zatrzymania (nil) albo błędu portu (np. płytka odłączona).
func accRead(stop <-chan struct{}, h *Hub, p serial.Port, board, model string) error {
	b := accBoards[board]
	const quiet = 4 * time.Second
	var buf []byte
	chunk := make([]byte, 16384)
	good, got := time.Now(), 0 // ostatnia dobra ramka; bajty od tego czasu
	for {
		select {
		case <-stop:
			return nil
		default:
		}
		n, err := p.Read(chunk)
		if err != nil {
			return err
		}
		got += n
		buf = append(buf, chunk[:n]...)
		for {
			raw, rest := b.next(buf)
			if raw == nil {
				buf = append(buf[:0:0], rest...)
				break
			}
			st := rigState()
			if f, err := parseAccFrame(raw, accRx(model, board).spanByCAT(raw, st.X["SS05"])); err != nil {
				h.Count("sync")
			} else {
				f.VFOB = st.FB
				if st.SM >= 0 {
					f.SMeter = byte(st.SM)
				}
				h.Frame(f)
				good, got = time.Now(), 0
			}
			buf = rest
		}
		if time.Since(good) > quiet {
			if got > 0 {
				h.SetState("wait", "acc_bad", "") // coś przychodzi, ale nie ramki tej płytki
			} else {
				h.SetState("wait", "acc_nodata", "")
			}
			good, got = time.Now(), 0
		}
	}
}
