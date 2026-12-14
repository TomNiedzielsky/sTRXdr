// SPDX-License-Identifier: GPL-3.0-only
package main

// SZKIELET (sTRXdr 1.0.0-beta, nieużywany w interfejsie): widmo FTDX101D z gniazda ACC (tor SCU-LAN10).
// Opis, źródła i ryzyka: ../docs/SCU-LAN10.md. Nic tu nie nadaje i nie pisze do radia przez CAT.
//
// Tor danych (FTDX10_WF, MIT, sprawdzone na FTDX10; FTDX101 „teoretycznie” – do sprawdzenia na radiu):
//   1) ACC pin 11 (CNT RX) / pin 12 (CNT TX), UART 115200: radio co 1 s wysyła "alive\0"; odpowiedź tym samym
//      pakietem w ciągu 10 ms (albo zwora pin 11–12) – bez podtrzymania radio przestaje wysyłać po 2–3 s.
//   2) Po 2–3 uzgodnieniach radio jako SPI MASTER (tryb 1: CPOL=0, CPHA=1, 2 MHz; pin 4 MOSI, 5 CLK, 6 CS)
//      wysyła ramki 4096 B w układzie FT-710: MAIN 0–849, SUB 850–1699 (FTDX101), audio FFT/waveform dalej.
//   Komputer musi być SPI SLAVE (np. FT4222H w trybie slave albo ESP32-S3 jako mostek USB) – w FT-710 jest odwrotnie
//   (FT4222 w radiu, komputer master), dlatego RadioSource nie wystarcza.
// UWAGA: ACC pin 8 = 13,8 V (bezpiecznik 3,15 A w radiu) – zwarcie wymaga serwisu.

import (
	"bytes"
	"errors"
	"time"

	"go.bug.st/serial"
)

var accAlive = []byte("alive\x00")

var errAccNotImplemented = errors.New("widmo FTDX101D z ACC: odczyt SPI (slave) jeszcze niezaimplementowany – zob. docs/SCU-LAN10.md")

// accHeartbeat: podtrzymanie toru ACC – odsyła "alive\0" zaraz po odebraniu (port szeregowy podłączony do pinów 11/12).
// Kończy się po zamknięciu stop albo błędzie portu.
func accHeartbeat(port string, stop <-chan struct{}) error {
	p, err := serial.Open(port, &serial.Mode{BaudRate: 115200, DataBits: 8, StopBits: serial.OneStopBit})
	if err != nil {
		return err
	}
	defer p.Close()
	_ = p.SetReadTimeout(200 * time.Millisecond)
	var acc []byte
	buf := make([]byte, 64)
	for {
		select {
		case <-stop:
			return nil
		default:
		}
		n, err := p.Read(buf)
		if err != nil {
			return err
		}
		acc = append(acc, buf[:n]...)
		if i := bytes.Index(acc, accAlive); i >= 0 {
			if _, err := p.Write(accAlive); err != nil {
				return err
			}
			acc = acc[i+len(accAlive):]
		}
		if len(acc) > 256 {
			acc = acc[len(acc)-16:]
		}
	}
}

// accSubFrame: z ramki ACC wybiera odbiornik (0 = MAIN, 1 = SUB) do widoku w układzie FT-710 (bajty 0–849).
func accSubFrame(raw []byte, rx int) []byte {
	if len(raw) != FrameSize || rx != 1 {
		return raw
	}
	out := append([]byte(nil), raw...)
	copy(out[0:WFSize], raw[WFSize:2*WFSize])
	return out
}

// accReadFrame: miejsce na odczyt SPI slave (FT4222_SPISlave_InitEx / ESP32-S3) – w 1.0.0-beta zwraca błąd.
func accReadFrame() ([]byte, error) { return nil, errAccNotImplemented }
