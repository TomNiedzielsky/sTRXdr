package cw

import (
	"encoding/binary"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDbg(t *testing.T) {
	pat := os.Getenv("CWDBG")
	if pat == "" {
		t.Skip()
	}
	dir := "../../../../cw-lab/data/synth"
	b, _ := os.ReadFile(filepath.Join(dir, "manifest.json"))
	var man []struct {
		File     string `json:"file"`
		TextNorm string `json:"text_norm"`
		Fs       int    `json:"fs"`
	}
	json.Unmarshal(b, &man)
	bc := map[string][2]int{}
	for _, m := range man {
		if !strings.Contains(m.File, pat) {
			continue
		}
		raw, _ := os.ReadFile(filepath.Join(dir, m.File))
		n := (len(raw) - 44) / 2
		x := make([]float32, n)
		for i := range x {
			x[i] = float32(int16(binary.LittleEndian.Uint16(raw[44+2*i:]))) / 32768
		}
		ref := strings.Join(strings.Fields(strings.ReplaceAll(m.TextNorm, "*", "")), " ")
		got := decodeAll(x, m.Fs)
		e := lev(got, ref)
		cond := m.File[strings.LastIndex(m.File, "_")+1:]
		v := bc[cond]
		bc[cond] = [2]int{v[0] + e, v[1] + len(ref)}
		if os.Getenv("CWV") != "" {
			t.Logf("%s CER %.0f%%\n ref: %.80s\n got: %.80s", m.File, 100*float64(e)/float64(len(ref)), ref, got)
		}
	}
	for k, v := range bc {
		t.Logf("%-14s CER %.1f%%", k, 100*float64(v[0])/float64(v[1]))
	}
}
