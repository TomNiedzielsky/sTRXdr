package main

// Test identyczności FT-710 (sTRXdr 2.0.0 vs s710dr 2.1.1): ten sam skrypt, to samo „radio” (socat),
// zapis wszystkich komend, które dotarły do radia. Uruchamiany tylko z IDENT_OUT=plik.json.

import (
	"encoding/json"
	"os"
	"os/exec"
	"strings"
	"sync"
	"testing"
	"time"

	"go.bug.st/serial"
)

func TestIdentFT710(t *testing.T) {
	out := os.Getenv("IDENT_OUT") // ustawione: zapisz przebieg; puste: porównaj ze wzorcem s710dr 2.1.1 (testdata/ident_ft710_cat.json)
	if _, err := exec.LookPath("socat"); err != nil {
		t.Skip("brak socat")
	}
	if testing.Short() {
		t.Skip("-short")
	}
	setConfig(func(c *Config) { c.Radio.Model = "ft710" })
	resetDriver()
	a, b := ptyPaths(t)
	cmd := exec.Command("socat", "pty,raw,echo=0,link="+a, "pty,raw,echo=0,link="+b)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer cmd.Process.Kill()
	for i := 0; i < 50; i++ {
		if _, err := os.Stat(b); err == nil {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	radio, err := serial.Open(b, &serial.Mode{BaudRate: 38400})
	if err != nil {
		t.Fatal(err)
	}
	defer radio.Close()
	radio.SetReadTimeout(20 * time.Millisecond)
	ans := map[string]string{"ID;": "ID0800;", "FA;": "FA014074000;", "FB;": "FB007074000;", "MD0;": "MD02;", "SM0;": "SM0050;",
		"TX;": "TX0;", "PC;": "PC050;", "PL;": "PL060;", "SH0;": "SH0010;", "RI0;": "RI00;", "IF;": "IF001014074000+000000200000;",
		"RM1;": "RM1050000;", "AC;": "AC000;", "KS;": "KS022;", "BI;": "BI0;", "ST;": "ST0;", "FN;": "FN0;", "FT;": "FT0;"}
	seen := map[string]bool{}
	var mu sync.Mutex
	var got []string
	done := make(chan struct{})
	go func() {
		buf, acc := make([]byte, 512), ""
		for {
			select {
			case <-done:
				return
			default:
			}
			n, _ := radio.Read(buf)
			acc += string(buf[:n])
			for {
				i := strings.IndexByte(acc, ';')
				if i < 0 {
					break
				}
				c := acc[:i+1]
				acc = acc[i+1:]
				mu.Lock()
				got = append(got, c)
				mu.Unlock()
				body := strings.TrimSuffix(c, ";")
				if len(c) > 5 { // ustawienie: radio pamięta wartość (odczyt prefiksu oddaje ostatnio ustawioną)
					for k := len(body) - 1; k >= 2; k-- {
						if seen[body[:k]+";"] {
							ans[body[:k]+";"] = c
							break
						}
					}
				} else {
					seen[c] = true
				}
				if r, ok := ans[c]; ok {
					radio.Write([]byte(r))
				} else if len(c) <= 5 { // odczyt bez tabeli: echo z zerami
					radio.Write([]byte(strings.TrimSuffix(c, ";") + "0;"))
				}
			}
		}
	}()
	defer close(done)
	catModemLines = false
	defer func() { catModemLines = true }()
	if err := cat.Connect(a, 38400, 2, false); err != nil {
		t.Fatal(err)
	}
	defer cat.Disconnect()
	time.Sleep(9 * time.Second) // kopia ustawień radia kończy się ~7 s po połączeniu
	mark := func(s string) { mu.Lock(); got = append(got, "#"+s); mu.Unlock() }
	mark("tune")
	cat.Tune(14078500)
	time.Sleep(400 * time.Millisecond)
	mark("set")
	cat.Set("PC045;")
	cat.Set("NB01;")
	time.Sleep(400 * time.Millisecond)
	for _, m := range []string{"ft8", "psk31", "sstv"} {
		mark("enter " + m)
		if err := ModeEnter(m); err != nil {
			mark("err " + err.Error())
		}
		time.Sleep(600 * time.Millisecond)
		cat.Set("PL060;") // ma zostać zamienione na PL001
		time.Sleep(300 * time.Millisecond)
		mark("exit " + m)
		ModeExit()
		time.Sleep(600 * time.Millisecond)
	}
	mu.Lock()
	run := append([]string(nil), got...)
	mu.Unlock()
	if out != "" {
		b2, _ := json.Marshal(run)
		os.WriteFile(out, b2, 0644)
		return
	}
	var want []string
	b2, err := os.ReadFile("testdata/ident_ft710_cat.json")
	if err != nil {
		t.Fatal(err)
	}
	json.Unmarshal(b2, &want)
	// Ogon kopii ustawień (odczyty EXnnnnnn; z tej samej listy backupReads w obu programach) urywa się
	// po 6 s ReadNow zależnie od tempa fałszywego radia – to odczyty, nie ustawienia; pomijamy je w porównaniu.
	tail := map[string]bool{}
	for _, r := range backupReads() {
		if strings.HasPrefix(r, "EX") || strings.HasPrefix(r, "CO") { // CO00;/CO01; to też odczyty (liczba zależy od taktu)
			tail[r] = true
		}
	}
	drop := func(l []string) []string {
		var o []string
		for _, c := range l {
			if !tail[c] {
				o = append(o, c)
			}
		}
		return o
	}
	ws, wk := identSets(drop(want))
	gs, gk := identSets(drop(run))
	// NB01 z testu trafia do radia przed albo po migawce modułu zależnie od taktu kolejki (tak samo w s710dr):
	// porównujemy łączną liczbę ustawień NB0x (te same komendy, ten sam stan końcowy sprawdza test modułów).
	for _, m := range []map[string]int{ws, gs} {
		m["NB0x;"] = m["NB00;"] + m["NB01;"]
		delete(m, "NB00;")
		delete(m, "NB01;")
	}
	for c, n := range ws {
		if c == "PL001;" && gs[c] >= n-1 && gs[c] <= n+1 { // podtrzymanie PL001 po odczycie PL – ±1 zależnie od taktu odpytywania
			continue
		}
		if gs[c] != n {
			t.Errorf("ustawienie %s: %d× (s710dr: %d×)", c, gs[c], n)
		}
	}
	for c, n := range gs {
		if _, ok := ws[c]; !ok {
			t.Errorf("ustawienie %s: %d× – s710dr tego nie wysyła", c, n)
		}
	}
	for c := range gk {
		if !wk[c] {
			t.Errorf("komenda %s – s710dr jej nie wysyła", c)
		}
	}
	for c := range wk {
		if !gk[c] {
			t.Errorf("komenda %s z s710dr nie została wysłana", c)
		}
	}
}

// identSets: ustawienia (z parametrem) z krotnością i zbiór wszystkich rodzajów komend.
func identSets(x []string) (map[string]int, map[string]bool) {
	sets, kinds := map[string]int{}, map[string]bool{}
	for _, c := range x {
		if strings.HasPrefix(c, "#") {
			continue
		}
		kinds[c] = true
		body := strings.TrimSuffix(c, ";")
		short := len(body) <= 4
		if len(body) == 4 && strings.Contains("NB NR BC NA RL PA RA GT IS CO", body[:2]) && body[2] >= '0' && body[2] <= '9' && body[3] >= '0' && body[3] <= '9' {
			short = false
		}
		if !short {
			sets[c]++
		}
	}
	return sets, kinds
}
