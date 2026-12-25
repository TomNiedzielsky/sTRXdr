// SPDX-License-Identifier: GPL-3.0-only
//
// SSTV – odbiór: ręczny wybór trybu, komunikat o nieznanym kodzie VIS i wstęga właściwa dla pasma.
package main

import (
	"log"

	"sq9tn/strxdr/sstv"
)

// sstvSideband: SSTV na 80 i 40 m (i 160 m) nadaje się na LSB – DATA-L zamiast DATA-U; w złej wstędze obraz jest
// odwrócony i nie do zdekodowania. 60 m i od 30 m w górę: USB. Inna emisja wpisana w „Ustawienia SSTV” zostaje.
func sstvSideband(conf map[string]string, hz uint32) {
	if hz > 0 && hz < 10000000 && BandOfR1(hz) != "60" && conf["MD0"] == "MD0C" && curDriver().Supports("MD08;") {
		conf["MD0"] = "MD08"
	}
}

func sstvRxModeMsg(mode string) {
	clients.Broadcast(jsonMsg(map[string]any{"type": "sstvRxMode", "mode": mode}))
}

// sstvSetRxMode: "" = Auto (nagłówek VIS albo rytm linii).
func sstvSetRxMode(name string) {
	m := sstv.ByName(name)
	if m == nil {
		name = ""
	}
	sstvState.Lock()
	defer sstvState.Unlock()
	if sstvState.dec == nil {
		return
	}
	sstvState.dec.SetMode(m)
	sstvRxModeMsg(name)
}

func sstvUnknown(vis int) {
	log.Printf("SSTV: nieobsługiwany tryb, VIS %d %s", vis, sstv.VISName(vis))
	clients.Broadcast(jsonMsg(map[string]any{"type": "sstvUnk", "vis": vis, "name": sstv.VISName(vis)}))
}
