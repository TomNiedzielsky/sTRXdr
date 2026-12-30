// SPDX-License-Identifier: GPL-3.0-only
// Pierwsze sekundy po połączeniu CAT: kopia ustawień radia (ok. 70 odczytów) nie może wypchnąć poleceń użytkownika.
package main

import (
	"bufio"
	"net"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

// radio101: udawany FTDX101D po TCP – odpowiada na każdy odczyt; PC KEYING = DTR (ustawił użytkownik).
type radio101 struct {
	mu  sync.Mutex
	got []string
}

func (r *radio101) sent() []string { r.mu.Lock(); defer r.mu.Unlock(); return slices.Clone(r.got) }

func (r *radio101) serve(c net.Conn) {
	ans := map[string]string{"ID;": "ID0681;", "FA;": "FA014074000;", "FB;": "FB007074000;", "MD0;": "MD02;", "SM0;": "SM0050;",
		"TX;": "TX0;", "PC;": "PC050;", "PL;": "PL060;", "SH0;": "SH0010;", "BI;": "BI1;", cwPCKey + ";": cwPCKey + "3;"}
	in := bufio.NewReader(c)
	for {
		cmd, err := in.ReadString(';')
		if err != nil {
			return
		}
		r.mu.Lock()
		r.got = append(r.got, cmd)
		r.mu.Unlock()
		a := ans[cmd]
		if a == "" && (len(cmd) <= 5 || strings.HasPrefix(cmd, "EX") && len(cmd) == 9) {
			a = strings.TrimSuffix(cmd, ";") + "0;"
		}
		if a != "" {
			c.Write([]byte(a))
		}
	}
}

func startRadio101(t *testing.T) *radio101 {
	t.Helper()
	old := getConfig()
	t.Cleanup(func() {
		setConfig(func(c *Config) { c.Radio, c.CAT, c.CW = old.Radio, old.CAT, old.CW })
		resetDriver()
	})
	setConfig(func(c *Config) { switchRadio(c, "ftdx101d"); c.Radio.Scope, c.CW.Port = "none", "TESTCW" })
	resetDriver()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	r := &radio101{}
	go func() {
		if c, err := ln.Accept(); err == nil {
			r.serve(c)
			c.Close()
		}
	}()
	c, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	oldDone, done := onCatConnected, make(chan struct{}, 1)
	onCatConnected = func() { done <- struct{}{} } // wołane po skończonej kopii ustawień
	if err := cat.attach(&hamlibPort{conn: c}, "TEST101", 38400, 1, false, false); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		select { // kopia pracuje w tle: poczekaj, żeby nie weszła w folder danych następnego testu (wyścig przy -race)
		case <-done:
			onCatConnected = oldDone
		case <-time.After(15 * time.Second):
			t.Error("kopia ustawień radia nie skończyła się w 15 s")
		}
		cat.Disconnect()
		ln.Close()
	})
	for i := 0; i < 80 && !slices.Contains(r.sent(), "NB0;"); i++ { // kopia ustawień ruszyła
		time.Sleep(50 * time.Millisecond)
	}
	time.Sleep(200 * time.Millisecond)
	return r
}

func TestUserCommandsDuringBackup(t *testing.T) {
	r := startRadio101(t)
	cat.SetMode("3")
	cat.SetWidth(10)
	cat.SetPower(45)
	if err := cat.Set("NB01;"); err != nil {
		t.Error("NB01:", err)
	}
	time.Sleep(700 * time.Millisecond)
	got := r.sent()
	for _, w := range []string{"MD03;", "SH0010;", "PC045;", "NB01;"} {
		if !slices.Contains(got, w) {
			t.Errorf("radio nie dostało %s w 0,7 s", w)
		}
	}
	// kopia mimo to pełna: ostatni odczyt z listy też wychodzi
	var all []string // tak, jak idą do FTDX101D (inne numery menu EX niż w FT-710)
	for _, q := range filterSupported(cat.curDrv(), backupReads()) {
		b, _ := cat.curDrv().Encode(q)
		all = append(all, strings.SplitAfter(strings.TrimSuffix(string(b), ";")+";", ";")...)
	}
	all = slices.DeleteFunc(all, func(s string) bool { return s == "" })
	last := all[len(all)-1]
	for i := 0; i < 120 && !slices.Contains(r.sent(), last); i++ {
		time.Sleep(50 * time.Millisecond)
	}
	got = r.sent()
	for _, q := range all {
		if !slices.Contains(got, q) {
			t.Errorf("kopia ustawień: brak odczytu %s", q)
		}
	}
}

// CW włączone zaraz po połączeniu: DTR w radiu jest ustawiony, więc nie wolno prosić użytkownika o DTR.
func TestCWDuringBackup(t *testing.T) {
	startRadio101(t)
	oldOpen := cwPortOpen
	cwPortOpen = func(string) (cwLine, error) { return &fakeLine{}, nil }
	defer func() { cwPortOpen = oldOpen }()
	if err := ModeEnter("cw"); err != nil {
		t.Fatal(err)
	}
	defer ModeExit()
	if !cwPortReady() {
		t.Errorf("port CW nieprzygotowany: %q", cwPort.err)
	}
	saved := getConfig().Modes.Saved
	for _, k := range []string{"MD0", "NR0", "AO", "KR"} {
		if saved[k] == "" {
			t.Errorf("nie zapamiętano %s – po wyjściu nie wróci (mam %v)", k, saved)
		}
	}
}

// Moduł włączony w pierwszych sekundach po połączeniu (trwa kopia ustawień) to nie ślad po awarii: ma zostać włączony,
// a radio w DATA. Ustawienia, które zostały po awarii programu, nadal wracają po połączeniu.
func TestModeEnteredDuringBackupStays(t *testing.T) {
	r := startRadio101(t)
	if err := ModeEnter("ft8"); err != nil {
		t.Fatal(err)
	}
	defer ModeExit()
	n := len(r.sent())
	modeRecoverOnConnect() // tak woła go koniec kopii ustawień
	if a := getConfig().Modes.Active; a != "ft8" {
		t.Errorf("moduł FT8 wyłączył się sam po połączeniu (aktywny: %q)", a)
	}
	if got := r.sent()[n:]; slices.Contains(got, "MD02;") {
		t.Errorf("radio cofnięte z DATA na USB: %v", got)
	}
}

func TestModeLeftAfterCrashIsRestored(t *testing.T) {
	old := getConfig().Modes
	t.Cleanup(func() { setConfig(func(c *Config) { c.Modes = old }) })
	setConfig(func(c *Config) { switchRadio(c, "ftdx101d") })
	setConfig(func(c *Config) { c.Modes.Active, c.Modes.Saved = "ft8", map[string]string{"MD0": "MD02"} })
	r := startRadio101(t)
	modeRecoverOnConnect()
	if a := getConfig().Modes.Active; a != "" || !slices.Contains(r.sent(), "MD02;") {
		t.Errorf("po awarii: aktywny %q, ramki %v", a, r.sent())
	}
}
