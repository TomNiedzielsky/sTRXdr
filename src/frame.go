// SPDX-License-Identifier: GPL-3.0-only
// sTRXdr — test widma FT-710 (SQ9TN)
//
// Ramka widma FT-710 (FT4222/SPI). Układ ramki i bloku parametrów przeniesiony z:
//   - wfview (GPLv3, W6EL i M0VSE): include/packettypes.h (yaesu_scope_data),
//     src/radio/yaesucommander.cpp (haveScopeData), rigs/FT-710.rig (spany),
//   - n1mm-scope-bridge (GPLv3, N0RC): docs/protocol-yaesu-ft4222.md
//     (offsety zweryfikowane na prawdziwym FT-710: 32 nibble, 52, 132, 144).
package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
)

const (
	FrameSize  = 4096
	WFSize     = 850  // wf1: widmo głównego odbiornika
	DataOffset = 2900 // 850+850+200+400+200+400
	DataLen    = 150
)

var SyncTail = []byte{0xFF, 0x01, 0xEE, 0x01}

// Spany z wfview rigs/FT-710.rig (indeks 0..9).
var SpanHz = [10]uint32{1000, 2000, 5000, 10000, 20000, 50000, 100000, 200000, 500000, 1000000}

// Kody emisji w bloku parametrów (bajt 60), wg komentarza w wfview haveScopeData.
var OpModeNames = []string{"LSB", "USB", "CW-L", "CW-U", "AM", "AM-N", "FM", "FM-N",
	"DATA-L", "DATA-U", "DATA-FM", "DATA-FM-N", "RTTY-L", "RTTY-U", "PSK"}

// Kody trybu widma (pierwsza cyfra hex bajtu 17), wg rigs/FT-710.rig.
var ScopeModeNames = map[byte]string{
	'0': "3DSS Center", '1': "3DSS Cursor", '2': "3DSS Fixed",
	'3': "Center (Expand)", '4': "Center (Normal)", '5': "Center (Expand)",
	'6': "Cursor (Expand)", '7': "Cursor (Normal)", '8': "Cursor (Expand)",
	'9': "Fixed (Expand)", 'A': "Fixed (Normal)",
}

const (
	FamCenter = 0
	FamCursor = 1
	FamFixed  = 2
)

type Frame struct {
	Bins        [WFSize]byte // już odwrócone (~b), większa wartość = silniejszy sygnał
	ScopeCode   byte         // znak '0'..'A'
	Family      byte         // bajt 52: 0 center, 1 cursor, 2 fixed
	SpanIdx     byte
	SpanHz      uint32
	OpMode      byte
	VFOA, VFOB  uint32
	VFOABin     uint32
	ScopeStart  uint32
	SMeter      byte
	Preamp, Att byte
	Raw27       byte
	Raw32       byte
	Raw17       byte
	TXGuess     bool // bajt 22 bit 7 (wg komentarza wfview "00 08 -> 80 28" przy TX) — NIEPOTWIERDZONE
	StartHz     uint32
	EndHz       uint32
	Param       [DataLen]byte // surowy blok parametrów (panel diagnostyczny osi FIX)
	EdgesApprox bool          // tryb Cursor: krawędzie przybliżone (pozycja kursora nieodczytana)
	Prepared    bool          // sTRXdr: ramka z CI-V/SDR/sweep – oś już w konwencji okna (bez applyAxisK)
}

func HasSync(raw []byte) bool { return len(raw) == FrameSize && bytes.HasSuffix(raw, SyncTail) }

func decodeBCD(b []byte) (uint32, error) {
	var v uint64
	for _, x := range b {
		hi, lo := x>>4, x&0x0F
		if hi > 9 || lo > 9 {
			return 0, fmt.Errorf("zły bajt BCD 0x%02X", x)
		}
		v = v*100 + uint64(hi)*10 + uint64(lo)
	}
	return uint32(v), nil
}

// ParseFrame dekoduje jedną surową ramkę 4096 B (taką, jak przyszła z SPI).
func ParseFrame(raw []byte) (*Frame, error) {
	if len(raw) != FrameSize {
		return nil, fmt.Errorf("ramka ma %d B zamiast %d", len(raw), FrameSize)
	}
	if !bytes.HasSuffix(raw, SyncTail) {
		return nil, errors.New("brak znacznika końca FF 01 EE 01")
	}
	f := &Frame{}
	for i := 0; i < WFSize; i++ {
		f.Bins[i] = ^raw[i]
	}
	d := raw[DataOffset : DataOffset+DataLen]
	copy(f.Param[:], d)
	f.ScopeCode = fmt.Sprintf("%X", d[17])[0]
	f.Family = d[52]
	f.SpanIdx = d[32] & 0x0F
	f.OpMode = d[60]
	f.SMeter = d[110]
	// Bajt 27: wfview opisuje "preamp first 2 bits / atten second 2 bits". Test u SQ9TN (IPO + ATT)
	// dał 0x?1, czyli bity 0-1 = ATT, bity 2-3 = PRE (0 IPO, 1 AMP1, 2 AMP2). Do potwierdzenia — okno pokazuje też surowy bajt.
	f.Raw27 = d[27]
	f.Raw32, f.Raw17 = d[32], d[17]
	f.Att = d[27] & 0x03
	f.Preamp = (d[27] >> 2) & 0x03
	f.TXGuess = d[22]&0x80 != 0
	var err error
	if f.VFOA, err = decodeBCD(d[64:69]); err != nil {
		return nil, fmt.Errorf("VFO-A: %w", err)
	}
	f.VFOB, _ = decodeBCD(d[89:94])
	f.VFOABin = binary.BigEndian.Uint32(d[132:136])
	f.ScopeStart = binary.BigEndian.Uint32(d[144:148])
	if int(f.SpanIdx) >= len(SpanHz) {
		return nil, fmt.Errorf("nieznany indeks spanu %d", f.SpanIdx)
	}
	f.SpanHz = SpanHz[f.SpanIdx]
	if f.Family > FamFixed { // nieznana rodzina: zgadnij z kodu trybu
		switch f.ScopeCode {
		case '2', '9', 'A':
			f.Family = FamFixed
		case '1', '6', '7', '8':
			f.Family = FamCursor
		default:
			f.Family = FamCenter
		}
	}
	if f.Family == FamFixed {
		f.StartHz = f.ScopeStart
		f.EndHz = f.ScopeStart + f.SpanHz
	} else {
		half := f.SpanHz / 2
		if f.VFOA < half {
			return nil, errors.New("VFO-A mniejsze niż pół spanu")
		}
		f.StartHz = f.VFOA - half
		f.EndHz = f.VFOA + (f.SpanHz - half)
		f.EdgesApprox = f.Family == FamCursor
	}
	return f, nil
}

func (f *Frame) OpModeName() string {
	if int(f.OpMode) < len(OpModeNames) {
		return OpModeNames[f.OpMode]
	}
	return fmt.Sprintf("?%02X", f.OpMode)
}

// Wiadomość binarna do przeglądarki (wersja 2), little-endian:
// 0 ver=2, 1 flagi (b0 TX?, b1 replay, b2 krawędzie przybliżone, b3 widmo zmniejszone o połowę),
// 2 spanIdx, 3 opMode, 4 family, 5 smeter, 6 scopeCode (ASCII), 7 surowy bajt 27 (PRE/ATT),
// 8 startHz u32, 12 endHz u32, 16 vfoA u32, 20 vfoB u32,
// 24 surowy start zakresu (bajt 144, BE->u32), 28 surowe VFO-A binarnie (bajt 132), 32 surowy bajt 32, 33 surowy bajt 17,
// 34 liczba punktów u16, 36.. punkty widma (850 albo 425).
const WireHdr = 36
const WireSize = WireHdr + WFSize

func (f *Frame) Wire(simulated, lite bool) []byte {
	n := WFSize
	if lite {
		n = WFSize / 2
	}
	b := make([]byte, WireHdr+n)
	b[0] = 2
	if f.TXGuess {
		b[1] |= 1
	}
	if simulated {
		b[1] |= 2
	}
	if f.EdgesApprox {
		b[1] |= 4
	}
	if lite {
		b[1] |= 8
	}
	b[2], b[3], b[4], b[5], b[6] = f.SpanIdx, f.OpMode, f.Family, f.SMeter, f.ScopeCode
	b[7] = f.Raw27
	binary.LittleEndian.PutUint32(b[8:], f.StartHz)
	binary.LittleEndian.PutUint32(b[12:], f.EndHz)
	binary.LittleEndian.PutUint32(b[16:], f.VFOA)
	binary.LittleEndian.PutUint32(b[20:], f.VFOB)
	binary.LittleEndian.PutUint32(b[24:], f.ScopeStart)
	binary.LittleEndian.PutUint32(b[28:], f.VFOABin)
	b[32], b[33] = f.Raw32, f.Raw17
	binary.LittleEndian.PutUint16(b[34:], uint16(n))
	if lite {
		for i := 0; i < n; i++ { // maksimum z pary – sygnały nie znikają przy zmniejszeniu
			a, c := f.Bins[2*i], f.Bins[2*i+1]
			if c > a {
				a = c
			}
			b[WireHdr+i] = a
		}
	} else {
		copy(b[WireHdr:], f.Bins[:])
	}
	return b
}
