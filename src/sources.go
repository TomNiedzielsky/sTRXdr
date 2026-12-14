// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"time"
)

func putBCD(dst []byte, v uint32) {
	s := fmt.Sprintf("%010d", v)
	for i := 0; i < 5; i++ {
		dst[i] = (s[2*i]-'0')<<4 | (s[2*i+1] - '0')
	}
}

// BuildFrame składa surową ramkę 4096 B (bajty widma odwrócone, jak w radiu).
func BuildFrame(levels []float64, vfo uint32, spanIdx byte, opMode byte, smeter byte) []byte {
	raw := make([]byte, FrameSize)
	for i := 0; i < WFSize; i++ {
		v := levels[i]
		if v < 0 {
			v = 0
		}
		if v > 255 {
			v = 255
		}
		raw[i] = ^byte(v)
	}
	for i := WFSize; i < 2*WFSize; i++ {
		raw[i] = 0xFF
	}
	d := raw[DataOffset:]
	d[17] = 0x04 // Center (Normal)
	d[22], d[23] = 0x00, 0x08
	d[32] = spanIdx
	d[52] = FamCenter
	d[60] = opMode
	putBCD(d[64:], vfo)
	d[85] = opMode
	putBCD(d[89:], vfo+1000)
	d[110] = smeter
	binary.BigEndian.PutUint32(d[132:], vfo)
	binary.BigEndian.PutUint32(d[144:], vfo)
	for i := 0; i < 4; i++ { // radio kończy ramkę 4x FF 01 EE 01
		copy(raw[FrameSize-16+4*i:], SyncTail)
	}
	return raw
}

// ---------- REPLAY: odtwarzanie zrzutu (nasz .raw, n1mm-scope-bridge .raw lub surowe 4096 B) ----------

type ReplaySource struct {
	Path string
	FPS  float64
}

func (r ReplaySource) Name() string { return "replay" }

// LoadFrames wyciąga z pliku wszystkie ramki z poprawnym znacznikiem końca.
func LoadFrames(path string) ([][]byte, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var stream []byte
	switch {
	case bytes.HasPrefix(b, []byte("N1MMSB1-RAW ")):
		i := bytes.IndexByte(b, '\n')
		p := b[i+1:]
		for len(p) >= 16 {
			n := int(binary.LittleEndian.Uint32(p[12:16]))
			if 16+n > len(p) {
				break
			}
			stream = append(stream, p[16:16+n]...)
			p = p[16+n:]
		}
	case bytes.HasPrefix(b, []byte("N1MMSB1 ")):
		i := bytes.IndexByte(b, '\n')
		stream = b[i+1:]
	default:
		stream = b
	}
	var frames [][]byte
	for pos := 0; pos+FrameSize <= len(stream); {
		fr := stream[pos : pos+FrameSize]
		if bytes.HasSuffix(fr, SyncTail) {
			frames = append(frames, fr)
			pos += FrameSize
		} else {
			pos++
		}
	}
	if len(frames) == 0 {
		return nil, fmt.Errorf("w pliku nie ma żadnej poprawnej ramki")
	}
	return frames, nil
}

func (r ReplaySource) Run(stop <-chan struct{}, h *Hub) {
	frames, err := LoadFrames(r.Path)
	if err != nil {
		h.SetState("error", "replay_err", err.Error())
		<-stop
		return
	}
	h.SetState("ok", "replay", fmt.Sprintf("%s (%d ramek)", r.Path, len(frames)))
	fps := r.FPS
	if fps <= 0 {
		fps = 11
	}
	tk := time.NewTicker(time.Duration(float64(time.Second) / fps))
	defer tk.Stop()
	for i := 0; ; i = (i + 1) % len(frames) {
		select {
		case <-stop:
			return
		case <-tk.C:
		}
		h.RawRead(0, frames[i])
		f, err := ParseFrame(frames[i])
		if err != nil {
			h.Count("sync")
			continue
		}
		h.Frame(f)
	}
}
