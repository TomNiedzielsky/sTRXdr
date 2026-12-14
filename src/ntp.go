// SPDX-License-Identifier: GPL-3.0-only
//
// Czas dla FT8: SNTP (RFC 4330) – mierzymy przesunięcie zegara komputera i używamy go w programie
// (bez zmiany zegara Windows, co wymagałoby uprawnień administratora).
package main

import (
	"encoding/binary"
	"log"
	"net"
	"sync/atomic"
	"time"
)

var ntpOffsetNs atomic.Int64 // czas_prawdziwy - czas_komputera
var ntpOK atomic.Bool
var ntpServer atomic.Value

func ntpNow() time.Time { return time.Now().Add(time.Duration(ntpOffsetNs.Load())) }

func sntpQuery(server string) (time.Duration, error) {
	if netOffline() {
		return 0, errOffline
	}
	conn, err := net.DialTimeout("udp", net.JoinHostPort(server, "123"), 3*time.Second)
	if err != nil {
		return 0, err
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(3 * time.Second))
	req := make([]byte, 48)
	req[0] = 0x1B // LI 0, VN 3, Mode 3 (klient)
	t1 := time.Now()
	if _, err := conn.Write(req); err != nil {
		return 0, err
	}
	resp := make([]byte, 48)
	if _, err := conn.Read(resp); err != nil {
		return 0, err
	}
	t4 := time.Now()
	ts := func(b []byte) time.Time {
		sec := binary.BigEndian.Uint32(b[0:4])
		frac := binary.BigEndian.Uint32(b[4:8])
		return time.Unix(int64(sec)-2208988800, int64(uint64(frac)*1e9>>32))
	}
	t2, t3 := ts(resp[32:40]), ts(resp[40:48])
	off := (t2.Sub(t1) + t3.Sub(t4)) / 2
	return off, nil
}

// ntpLoop: synchronizacja przy starcie i co 15 min.
func ntpLoop() {
	servers := []string{"pool.ntp.org", "tempus1.gum.gov.pl", "time.google.com", "time.windows.com"}
	for {
		for _, s := range servers {
			if off, err := sntpQuery(s); err == nil {
				ntpOffsetNs.Store(int64(off))
				ntpOK.Store(true)
				ntpServer.Store(s)
				log.Printf("NTP %s: przesunięcie zegara %.3f s", s, off.Seconds())
				break
			}
		}
		time.Sleep(15 * time.Minute)
	}
}

func ntpInfo() map[string]any {
	s, _ := ntpServer.Load().(string)
	return map[string]any{"ok": ntpOK.Load(), "offset": float64(ntpOffsetNs.Load()) / 1e9, "server": s}
}
