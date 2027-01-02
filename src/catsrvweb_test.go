// SPDX-License-Identifier: GPL-3.0-only
//
// Serwer CAT nie słucha przeglądarki (strona WWW otwarta na tym komputerze mogłaby w treści zapytania wysłać polecenia).
package main

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"strings"
	"testing"
	"time"
)

func TestCatSrvRejectsWeb(t *testing.T) {
	rig := newCsRig()
	csTestPTT(t, rig, true)
	s := csStart(t)
	body := "F 7100000\nM CW 0\nT 1\nf\n"
	for _, first := range []string{
		"POST / HTTP/1.1\r\n", "GET /F%207100000 HTTP/1.1\r\n", "OPTIONS / HTTP/1.1\r\n", "PRI * HTTP/2.0\r\n",
		"\x16\x03\x01\x02\x00\n", // początek https
		"\x00\x03\x00\x00\n",     // WebRTC (TURN przez TCP)
	} {
		c, err := net.Dial("tcp", fmt.Sprintf("127.0.0.1:%d", s.port()))
		if err != nil {
			t.Fatal(err)
		}
		c.SetDeadline(time.Now().Add(3 * time.Second))
		io.WriteString(c, first+"Host: 127.0.0.1:4532\r\nContent-Type: text/plain\r\n\r\n"+body)
		b, err := io.ReadAll(c)
		if ne, ok := err.(net.Error); ok && ne.Timeout() {
			t.Errorf("%q: klient nierozłączony", first)
		}
		if len(b) > 0 {
			t.Errorf("%q: serwer odpowiedział %q", first, b)
		}
		c.Close()
	}
	rig.mu.Lock()
	tunes, modes, keys := len(rig.tunes), len(rig.modes), len(rig.keys)
	rig.mu.Unlock()
	if tunes+modes+keys > 0 || ptt.State().On {
		t.Errorf("polecenia ze strony WWW doszły do radia: strojenie %d, emisja %d, PTT %d", tunes, modes, keys)
	}

	// zwykły program (też z pustą linią i końcem \r\n) steruje jak dotąd
	c, err := net.Dial("tcp", fmt.Sprintf("127.0.0.1:%d", s.port()))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(3 * time.Second))
	r := bufio.NewReader(c)
	for _, q := range [][2]string{{"F 7100000\r\n", "RPRT 0"}, {"f\n", "7100000"}} {
		io.WriteString(c, q[0])
		if l, err := r.ReadString('\n'); err != nil || strings.TrimSpace(l) != q[1] {
			t.Errorf("%q: %q %v", q[0], l, err)
		}
	}
}
