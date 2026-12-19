// SPDX-License-Identifier: GPL-3.0-only
// ft4.go: FT4 (3.2.0) na tym samym ft8_lib – sloty 7,5 s, 4 tony co 20,83 Hz, 105 symboli po 48 ms.
// Jedna runda dekodowania (bez odejmowania jak w FT8 – FT4 to krótkie sloty i mniej stacji).
package ft8

// FT4Samples: próbek 12 kHz w slocie FT4 (7,5 s).
const FT4Samples = SampleRate * 15 / 2

// DecodeFT4: dekoduje slot FT4 (do 7,5 s audio 12 kHz, mono float ±1). Pasmo 100–3000 Hz.
func DecodeFT4(sig []float32) []Decode {
	if len(sig) < SampleRate*3 {
		return nil
	}
	mu.Lock()
	defer mu.Unlock()
	r := decodeP(sig, 60, true, true)
	out := make([]Decode, 0, len(r))
	seen := map[string]bool{}
	for _, x := range r {
		if !seen[x.d.Text] {
			out = append(out, x.d)
			seen[x.d.Text] = true
		}
	}
	return out
}

// Tones4: 105 symboli FT4 (0–3, z symbolami narastania) dla wiadomości tekstowej.
func Tones4(text string) ([]byte, error) { return tonesP(text, true) }

// Synth4: sygnał FT4 (GFSK BT=1, 48 ms/symbol, odstęp tonów 20,83 Hz).
func Synth4(tones []byte, f0 float64, rate int) []float32 { return synthP(tones, f0, rate, 0.048, 1.0) }
