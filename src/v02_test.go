// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"testing"
	"time"
)

func TestParseDXLine(t *testing.T) {
	now := time.Date(2026, 11, 21, 22, 0, 0, 0, time.UTC)
	cases := []struct {
		l    string
		f    uint32
		call string
		ok   bool
	}{
		{"DX de SP9KR:      3755.0  SQ9XYZ       CQ contest                    2152Z", 3755000, "SQ9XYZ", true},
		{"DX de DL1ABC-#:  14025.1  ok1rr        CW 22 dB 28 WPM CQ             2159Z JO60", 14025100, "OK1RR", true},
		{"DX de W3LPL:     28495.0  WH7Z         USB                            0001Z", 28495000, "WH7Z", true},
		{"To ALL de SP9KR: hello", 0, "", false},
	}
	for _, c := range cases {
		s, ok := ParseDXLine(c.l, now)
		if ok != c.ok {
			t.Fatalf("%q: ok=%v", c.l, ok)
		}
		if ok && (s.Freq != c.f || s.Call != c.call) {
			t.Errorf("%q -> %d %s", c.l, s.Freq, s.Call)
		}
		if ok && s.Call == "WH7Z" && time.UnixMilli(s.Time).UTC().Day() != 21 {
			t.Errorf("0001Z powinno być dziś (21.)")
		}
	}
}

func TestFormatFAAndWhitelist(t *testing.T) {
	s, err := FormatFA(3750000)
	if err != nil || s != "FA003750000;" {
		t.Fatalf("FA: %q %v", s, err)
	}
	if s, _ := FormatFA(14250000); s != "FA014250000;" {
		t.Fatalf("FA 14.25: %q", s)
	}
	for _, bad := range []string{"TX1;", "TX0;", "MX1;", "FA1;", "FA0142500000;", "AC003;", "KY05;TX1;", "FA014250000;TX1;"} {
		if catAllowedCmd(bad) {
			t.Errorf("biała lista przepuściła %q", bad)
		}
	}
	for _, ok := range []string{"FA;", "MD0;", "FA003750000;"} {
		if !catAllowedCmd(ok) {
			t.Errorf("biała lista odrzuciła %q", ok)
		}
	}
}

// Fałszywy węzeł DXSpider: zachęta "login:", potem spoty.
func TestTelnetFakeNode(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	gotLogin := make(chan string, 1)
	go func() {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		defer c.Close()
		c.Write([]byte{255, 251, 1}) // IAC WILL ECHO
		c.Write([]byte("Welcome to TEST node\r\nlogin: "))
		r := bufio.NewReader(c)
		l, _ := r.ReadString('\n')
		gotLogin <- strings.TrimSpace(l)
		c.Write([]byte("Hello SQ9TN\r\nDX de SP9KR:      3755.0  SQ9XYZ       CQ contest                    2152Z\r\n"))
		c.Write([]byte("DX de OK2PAY:     3741.5  OK1RR        59                             2153Z\r\n"))
		time.Sleep(2 * time.Second)
	}()
	cl := &Cluster{spots: map[string]*Spot{}}
	var cf Config
	cf.Cluster.Telnet, cf.Cluster.Node, cf.Cluster.Call = true, fmt.Sprintf("127.0.0.1:%d", ln.Addr().(*net.TCPAddr).Port), "SQ9TN"
	cl.Restart(cf)
	select {
	case l := <-gotLogin:
		if l != "SQ9TN" {
			t.Fatalf("login %q", l)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("brak loginu")
	}
	time.Sleep(500 * time.Millisecond)
	sp := cl.List(100000)
	if len(sp) != 2 || sp[0].Call != "OK1RR" || sp[1].Freq != 3755000 {
		t.Fatalf("spoty: %+v", sp)
	}
	cl.Restart(Config{})
}
