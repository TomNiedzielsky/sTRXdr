// SPDX-License-Identifier: GPL-3.0-only
// Testy PTT przez RTS/DTR w profilu Hamlib (hamlibptt.go): argumenty rigctld, ustawienia, profile, strażnik po awarii.
package main

import (
	"encoding/json"
	"os/exec"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestHamlibPTTArgs(t *testing.T) {
	base := HamlibConf{Model: 3014, Port: "COM3", Baud: 9600}
	const pre, post = "-m 3014 -r COM3 -s 9600", " -T 127.0.0.1 -t 4540"
	for _, x := range []struct{ ptt, port, want string }{
		{"", "", ""},
		{"", "COM5", ""}, // PTT przez CAT: samo -p włączyłoby w Hamlib RTS
		{"zle", "COM5", ""},
		{"RTS", "", " -P RTS -C serial_handshake=None"},
		{"RTS", "com3", " -P RTS -C serial_handshake=None"}, // ten sam port, inna wielkość liter
		{"DTR", "COM3", " -P DTR"},
		{"RTS", "COM5", " -P RTS -p COM5"},
		{"DTR", "COM5", " -P DTR -p COM5"},
	} {
		h := base
		h.PTT, h.PTTPort = x.ptt, x.port
		if a := strings.Join(hamlibArgs(h, 4540), " "); a != pre+x.want+post {
			t.Errorf("%q %q: %s", x.ptt, x.port, a)
		}
	}
}

func TestHamlibPTTNoPort(t *testing.T) {
	if _, _, err := hamlibDial(HamlibConf{Mode: "local", Model: 1, PTT: "RTS"}); err == nil || !strings.Contains(err.Error(), "portu COM") {
		t.Fatalf("RTS bez portu: %v", err)
	}
	for _, h := range []HamlibConf{{Model: 1}, {PTT: "RTS", Port: "COM3"}, {PTT: "DTR", PTTPort: "COM4"}} {
		if err := hamlibPTTCheck(h); err != nil {
			t.Errorf("%+v: %v", h, err)
		}
	}
}

// Ustawienia: stare pliki bez zmian, wartości porządkowane, wybór zapisany w profilu radiostacji.
func TestHamlibPTTConfig(t *testing.T) {
	useRadio(t, "hamlib", HamlibConf{Mode: "local", Model: 3014, Port: "COM3", PTT: " rts ", PTTPort: " COM4 "})
	c := getConfig()
	if h := c.Radio.Hamlib; h.PTT != "RTS" || h.PTTPort != "COM4" {
		t.Fatalf("po zapisie: %+v", h)
	}
	if e := rigProfSave(&c, "IC-725"); e != "" {
		t.Fatal(e)
	}
	c.Radio.Hamlib.PTT, c.Radio.Hamlib.PTTPort = "", ""
	c.RigProf = ""
	if e := rigProfUse(&c, "IC-725"); e != "" || c.Radio.Hamlib.PTT != "RTS" || c.Radio.Hamlib.PTTPort != "COM4" {
		t.Fatalf("profil: %q %+v", e, c.Radio.Hamlib)
	}
	b, _ := json.Marshal(HamlibConf{Mode: "local", Model: 1})
	if strings.Contains(string(b), "ptt") {
		t.Fatalf("PTT przez CAT nie zmienia pliku ustawień: %s", b)
	}
}

// Strażnik (Linux/macOS): koniec programu (zamknięty potok) zamyka rigctld; zwykłe zakończenie nic nie zabija.
func TestHamlibPTTGuard(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows: obiekt zadania")
	}
	proc := exec.Command("sleep", "60") // w miejscu rigctld
	if err := proc.Start(); err != nil {
		t.Fatal(err)
	}
	dead := make(chan struct{})
	go func() { proc.Wait(); close(dead) }()
	defer proc.Process.Kill()
	g, w, err := hamlibGuardStart(proc.Process.Pid)
	if err != nil {
		t.Fatal(err)
	}
	select {
	case <-dead:
		t.Fatal("strażnik zabił rigctld przy działającym programie")
	case <-time.After(300 * time.Millisecond):
	}
	w.Close()
	select {
	case <-dead:
	case <-time.After(5 * time.Second):
		t.Fatal("rigctld żyje po końcu programu")
	}
	g.Wait()
}
