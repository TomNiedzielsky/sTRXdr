// SPDX-License-Identifier: GPL-3.0-only
//go:build !windows && !((linux || darwin) && cgo)

package main

// Bez Windows, bez Linuksa i macOS z cgo: brak odczytu FT4222 (tylko odtwarzanie zrzutu).
type RadioSource struct{}

func (RadioSource) Name() string { return "radio" }

func (RadioSource) Run(stop <-chan struct{}, h *Hub) {
	h.SetState("error", "not_windows", "odczyt FT4222 działa w Windows, Linuksie (x86_64) i macOS")
	<-stop
}
