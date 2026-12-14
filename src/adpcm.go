// SPDX-License-Identifier: GPL-3.0-only
//
// IMA ADPCM 4 bit (8 kHz => 32 kb/s) – kodek dla słabego łącza (kodek 3).
// Ramka 'A': [0]='A' [1]=3 [2:4]=seq [4:6]=predyktor int16 LE [6]=indeks kroku [7]=0 [8:]=próbki (2 na bajt, młodszy półbajt pierwszy).
package main

import "encoding/binary"

const CodecADPCM8k = 3

var imaIndex = [16]int{-1, -1, -1, -1, 2, 4, 6, 8, -1, -1, -1, -1, 2, 4, 6, 8}
var imaStep = [89]int{7, 8, 9, 10, 11, 12, 13, 14, 16, 17, 19, 21, 23, 25, 28, 31, 34, 37, 41, 45, 50, 55, 60, 66, 73, 80, 88, 97, 107, 118,
	130, 143, 157, 173, 190, 209, 230, 253, 279, 307, 337, 371, 408, 449, 494, 544, 598, 658, 724, 796, 876, 963, 1060, 1166, 1282, 1411,
	1552, 1707, 1878, 2066, 2272, 2499, 2749, 3024, 3327, 3660, 4026, 4428, 4871, 5358, 5894, 6484, 7132, 7845, 8630, 9493, 10442, 11487,
	12635, 13899, 15289, 16818, 18500, 20350, 22385, 24623, 27086, 29794, 32767}

type adpcmEnc struct {
	pred int
	idx  int
}

func (e *adpcmEnc) encode(pcm []int16, seq uint16) []byte {
	out := make([]byte, 8+(len(pcm)+1)/2)
	out[0], out[1] = 'A', CodecADPCM8k
	binary.LittleEndian.PutUint16(out[2:], seq)
	binary.LittleEndian.PutUint16(out[4:], uint16(int16(e.pred)))
	out[6] = byte(e.idx)
	for i, s := range pcm {
		step := imaStep[e.idx]
		diff := int(s) - e.pred
		code := 0
		if diff < 0 {
			code = 8
			diff = -diff
		}
		vd := step >> 3
		if diff >= step {
			code |= 4
			diff -= step
			vd += step
		}
		step >>= 1
		if diff >= step {
			code |= 2
			diff -= step
			vd += step
		}
		step >>= 1
		if diff >= step {
			code |= 1
			vd += step
		}
		if code&8 != 0 {
			e.pred -= vd
		} else {
			e.pred += vd
		}
		if e.pred > 32767 {
			e.pred = 32767
		} else if e.pred < -32768 {
			e.pred = -32768
		}
		e.idx += imaIndex[code]
		if e.idx < 0 {
			e.idx = 0
		} else if e.idx > 88 {
			e.idx = 88
		}
		if i%2 == 0 {
			out[8+i/2] = byte(code)
		} else {
			out[8+i/2] |= byte(code << 4)
		}
	}
	return out
}

// adpcmDecode: do testów (dekoder w przeglądarce: audio.js / m.js).
func adpcmDecode(b []byte) []int16 {
	if len(b) < 8 {
		return nil
	}
	pred := int(int16(binary.LittleEndian.Uint16(b[4:])))
	idx := int(b[6])
	out := make([]int16, 0, 2*(len(b)-8))
	for _, by := range b[8:] {
		for _, code := range []int{int(by & 15), int(by >> 4)} {
			step := imaStep[idx]
			vd := step >> 3
			if code&4 != 0 {
				vd += step
			}
			if code&2 != 0 {
				vd += step >> 1
			}
			if code&1 != 0 {
				vd += step >> 2
			}
			if code&8 != 0 {
				pred -= vd
			} else {
				pred += vd
			}
			if pred > 32767 {
				pred = 32767
			} else if pred < -32768 {
				pred = -32768
			}
			idx += imaIndex[code]
			if idx < 0 {
				idx = 0
			} else if idx > 88 {
				idx = 88
			}
			out = append(out, int16(pred))
		}
	}
	return out
}
