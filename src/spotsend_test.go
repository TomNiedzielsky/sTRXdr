// SPDX-License-Identifier: GPL-3.0-only
// Spot do klastra: dokładna treść polecenia, brak możliwości dopisania drugiego polecenia, blokady i odpowiedź węzła – na prawdziwym połączeniu TCP.
package main

import (
	"bufio"
	"net"
	"strings"
	"testing"
	"time"
)

func TestSpotLine(t *testing.T) {
	if l, err := spotLine("sp9abc", 14205040, "Żółw 59\r\nset/name X"); err != nil || l != "DX 14205.0 SP9ABC Zolw 59 set/name X" {
		t.Fatalf("%q %v", l, err)
	}
	if l, _ := spotLine("K1ABC", 7012300, strings.Repeat("x", 80)); l != "DX 7012.3 K1ABC "+strings.Repeat("x", 30) {
		t.Fatalf("%q", l)
	}
	for _, x := range []struct {
		c string
		f uint32
	}{{"", 14200000}, {"DX DE", 14200000}, {"SP9ABC", 27555000}, {"SP9ABC", 0}} {
		if l, err := spotLine(x.c, x.f, ""); err == nil {
			t.Errorf("%v → %q, ma być błąd", x, l)
		}
	}
}

func TestSpotSendTelnet(t *testing.T) {
	old := getConfig()
	t.Cleanup(func() {
		setConfig(func(c *Config) { *c = old })
		spotConn(nil)
		spotTx.sent = nil
		spotTx.last = time.Time{}
	})
	setConfig(func(c *Config) { c.Cluster.Call, c.Cluster.Node = "SQ9TN", "test:1" })
	now := time.Now()
	if err := spotSend("K1ABC", 14200000, "", now, nil); err == nil {
		t.Fatal("bez połączenia ma być błąd")
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	lines := make(chan string, 9)
	go func() {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		c.Write([]byte("login: "))
		r := bufio.NewReader(c)
		for {
			l, err := r.ReadString('\n')
			if err != nil {
				return
			}
			lines <- strings.TrimSpace(l)
			if strings.HasPrefix(l, "DX ") {
				c.Write([]byte("Sorry, you are not registered\r\n"))
			}
		}
	}()
	conn, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	stop := make(chan struct{})
	cl := &Cluster{spots: map[string]*Spot{}}
	cl.st.Srcs = map[string]SrcState{}
	done := make(chan struct{})
	go func() { cl.telnetSession(stop, conn, "SQ9TN"); close(done) }()
	want := func(s string) {
		t.Helper()
		select {
		case l := <-lines:
			if l != s {
				t.Fatalf("węzeł dostał %q, ma być %q", l, s)
			}
		case <-time.After(5 * time.Second):
			t.Fatalf("brak %q", s)
		}
	}
	want("SQ9TN")
	got := make(chan string, 1)
	for i := 0; ; i++ {
		if err = spotSend("K1ABC", 14200000, "CW", now, func(s string) { got <- s }); err == nil || i > 50 {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if err != nil {
		t.Fatal(err)
	}
	want("DX 14200.0 K1ABC CW")
	select {
	case s := <-got:
		if !strings.Contains(s, "not registered") {
			t.Fatal(s)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("odpowiedź węzła nie dotarła do okna")
	}
	if spotSend("K1ABC", 14210000, "", now.Add(time.Minute), nil) == nil || spotSend("K2ABC", 14210000, "", now.Add(time.Second), nil) == nil {
		t.Fatal("powtórka i zbyt szybki następny spot mają być odrzucone")
	}
	close(stop)
	<-done
	if spotSend("K3ABC", 14210000, "", now.Add(time.Hour), nil) == nil {
		t.Fatal("po rozłączeniu ma być błąd")
	}
}
