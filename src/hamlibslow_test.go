// SPDX-License-Identifier: GPL-3.0-only
// 30.12 (zgłoszenie SP7LK, FT-450D przez Hamlib): radio nie zna odczytu AF/RF/SQL, rigctld ponawia go kilka sekund
// i w tym czasie milczy – w oknie „CAT” gasł co 2 s. Prawdziwy rigctld 4.5.5: ok. 5 s i RPRT -9; tu skrócone.
package main

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"sync"
	"testing"
	"time"
)

type slowRigctld struct {
	mu   sync.Mutex
	n    map[string]int
	dead bool // radio wyłączone: na wszystko błąd
}

func (r *slowRigctld) count(k string) int { r.mu.Lock(); defer r.mu.Unlock(); return r.n[k] }

func (r *slowRigctld) serve(c net.Conn) {
	in := bufio.NewReader(c)
	ok := map[string]string{"f": "get_freq:\nFrequency: 7074000", "m": "get_mode:\nMode: USB\nPassband: 2400", "t": "get_ptt:\nPTT: 0",
		"l STRENGTH": "get_level: STRENGTH\n-13", "l RFPOWER": "get_level: RFPOWER\n1.0", "l SWR": "get_level: SWR\n1.0", "l AF": "get_level: AF\n0.5"}
	for {
		l, err := in.ReadString('\n')
		if err != nil {
			return
		}
		q := strings.TrimPrefix(strings.TrimSpace(l), "+")
		r.mu.Lock()
		r.n[q]++
		dead := r.dead
		r.mu.Unlock()
		name := map[byte]string{'f': "get_freq:", 'm': "get_mode:", 't': "get_ptt:"}[q[0]]
		switch {
		case q == "l RF" || q == "l SQL":
			time.Sleep(400 * time.Millisecond)
			fmt.Fprintf(c, "get_level: %s\nRPRT -9\n", q[2:])
		case dead && name != "":
			fmt.Fprintf(c, "%s\nRPRT -5\n", name)
		case dead:
			fmt.Fprintf(c, "get_level: %s\nRPRT -5\n", strings.TrimPrefix(q, "l "))
		case ok[q] != "":
			fmt.Fprintf(c, "%s\nRPRT 0\n", ok[q])
		default:
			fmt.Fprintf(c, "%s:\nRPRT -11\n", q)
		}
	}
}

func startSlowRigctld(t *testing.T) *slowRigctld {
	r := &slowRigctld{n: map[string]int{}}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go r.serve(c)
		}
	}()
	useRadio(t, "hamlib", HamlibConf{Mode: "external", Host: "127.0.0.1", TCPPort: ln.Addr().(*net.TCPAddr).Port})
	if err := cat.ConnectHamlib(getConfig().Radio.Hamlib); err != nil {
		t.Fatal(err)
	}
	hlWait(t, "odczyt FA", 3*time.Second, func() bool { return cat.State().FA == 7074000 })
	return r
}

func TestHamlibRejectedLevelAskedOnce(t *testing.T) {
	r := startSlowRigctld(t)
	hlWait(t, "odczyt AF, RF i SQL", 6*time.Second, func() bool { return r.count("l AF") > 0 && r.count("l RF") > 0 && r.count("l SQL") > 0 })
	time.Sleep(1500 * time.Millisecond)
	f0, a0 := r.count("f"), r.count("l AF")
	time.Sleep(2500 * time.Millisecond)
	if rf, sql := r.count("l RF"), r.count("l SQL"); rf != 1 || sql != 1 {
		t.Errorf("odrzucone odczyty ponawiane: RF %d razy, SQL %d razy, chcę po 1", rf, sql)
	}
	if f, a := r.count("f")-f0, r.count("l AF")-a0; f < 8 || a < 1 {
		t.Errorf("w 2,5 s: częstotliwość %d odczytów (chcę ≥ 8), działający AF %d (chcę ≥ 1)", f, a)
	}
}

// Radio wyłączone na chwilę (błąd na wszystko): po włączeniu działający AF dalej jest odczytywany.
func TestHamlibLevelsAfterRadioOff(t *testing.T) {
	r := startSlowRigctld(t)
	hlWait(t, "odczyt AF", 6*time.Second, func() bool { return r.count("l AF") > 0 && r.count("l RF") > 0 && r.count("l SQL") > 0 })
	r.mu.Lock()
	r.dead = true
	a0 := r.n["l AF"]
	r.mu.Unlock()
	hlWait(t, "AF przy wyłączonym radiu", 6*time.Second, func() bool { return r.count("l AF") > a0 })
	time.Sleep(500 * time.Millisecond)
	r.mu.Lock()
	r.dead = false
	a0 = r.n["l AF"]
	r.mu.Unlock()
	hlWait(t, "AF po włączeniu radia", 5*time.Second, func() bool { return r.count("l AF") > a0+1 })
}
