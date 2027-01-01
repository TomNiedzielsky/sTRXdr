// SPDX-License-Identifier: GPL-3.0-only
// Wysyłanie logu do LoTW, eQSL i Club Log: udawane serwery i udawany TQSL (skrypt). Prawdziwych kont testy nie dotykają.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
	"time"
)

func sendSetup(t *testing.T, ls LogSend, calls ...string) []QSO {
	t.Helper()
	huntSetup(t, nil)
	c := getConfig()
	ol, os, gap := c.LogSend, c.Station, sendGap
	sendGap = 0
	setConfig(func(c *Config) { c.LogSend = ls; c.Station.Call = "SQ9TN"; c.Station.Grid = "KO00AA" })
	t.Cleanup(func() { sendGap = gap; setConfig(func(c *Config) { c.LogSend, c.Station = ol, os }) })
	var out []QSO
	for i, k := range calls {
		q, err := logbook.Add(QSO{T: time.Now().Add(-time.Duration(10+i) * time.Minute).UnixMilli(), Call: k, Freq: 14074000, Mode: "FT8", RstS: "-10", RstR: "-12", Name: "TAJNE", Note: "PRYWATNE"})
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, q)
	}
	return out
}

func sendServer(t *testing.T, u *string, h http.HandlerFunc) {
	s := httptest.NewServer(h)
	old := *u
	*u = s.URL
	t.Cleanup(func() { s.Close(); *u = old })
}

func all(QSO) bool   { return true }
func quiet(int, int) {}
func outOf(c string) uint8 {
	return logbook.Find(func(q QSO) bool { return q.Call == c })[0].Out
}

func TestSendRecordPrivate(t *testing.T) {
	q := sendSetup(t, LogSend{}, "DL1ABC")[0]
	r := sendRecord(q)
	for _, s := range []string{"TAJNE", "PRYWATNE", "MY_GRIDSQUARE"} {
		if strings.Contains(r, s) {
			t.Fatalf("%s w %s", s, r)
		}
	}
	for _, s := range []string{"<CALL:6>DL1ABC", "<BAND:3>20M", "<MODE:3>FT8", "<STATION_CALLSIGN:5>SQ9TN"} {
		if !strings.Contains(r, s) {
			t.Fatalf("brak %s w %s", s, r)
		}
	}
	if sendable(QSO{Call: "161SD101", T: 1, Freq: 27555000}) || !sendable(q) {
		t.Fatal("CB nie wychodzi, reszta tak")
	}
}

func TestSendEqsl(t *testing.T) {
	sendSetup(t, LogSend{EqslUser: "SQ9TN", EqslPass: "has&ło"}, "DL1ABC", "EA1AA", "F5ZZZ", "OK1BAD", "SP1A")
	n, auth := 0, true
	sendServer(t, &eqslURL, func(w http.ResponseWriter, r *http.Request) {
		n++
		if r.FormValue("EQSL_USER") != "SQ9TN" || r.FormValue("EQSL_PSWD") != "has&ło" {
			t.Error("login")
		}
		if !auth {
			fmt.Fprint(w, "<HTML>Error: No match on eQSL_User/eQSL_Pswd<BR>")
			return
		}
		f, _, err := r.FormFile("Filename")
		if err != nil {
			t.Error(err)
			return
		}
		b, _ := io.ReadAll(f)
		recs := strings.Count(string(b), "<EOR>")
		bad, dup := strings.Count(string(b), "OK1BAD"), strings.Count(string(b), "EA1AA")
		if bad > 0 {
			fmt.Fprint(w, "Warning: Y=2027 M=01 D=01 OK1BAD Bad Mode: XX<BR>")
		}
		if dup > 0 {
			fmt.Fprint(w, "Warning: Y=2027 M=01 D=01 EA1AA Bad record: Duplicate<BR>")
		}
		fmt.Fprintf(w, "Result: %d out of %d records added<BR>", recs-bad-dup, recs)
	})
	s := logSvcOf("eqsl")
	sent, bad, err := s.run(all, quiet)
	if err != nil || sent != 4 || len(bad) != 1 || outOf("OK1BAD") != 0 || outOf("EA1AA") != 2 || outOf("SP1A") != 2 {
		t.Fatal(sent, bad, err)
	}
	// drugi raz idzie tylko odrzucona; złe hasło niczego nie oznacza i kończy próby
	auth = false
	_, _, err = s.run(all, quiet)
	var se *sendErr
	if !errors.As(err, &se) || se.Code != "auth" || !se.Dead || outOf("OK1BAD") != 0 {
		t.Fatal(err)
	}
	// poprawiona łączność idzie ponownie
	q := logbook.Find(func(q QSO) bool { return q.Call == "SP1A" })[0]
	q.Mode = "FT4"
	logbook.Update(q)
	if outOf("SP1A") != 0 {
		t.Fatal("poprawiona ma być niewysłana")
	}
}

// Stary log: łączności sprzed założenia konta nie zatrzymują nowszych, a złe hasło dalej kończy po jednej próbie.
func TestSendEqslOldLog(t *testing.T) {
	sendSetup(t, LogSend{EqslUser: "SQ9TN", EqslPass: "x"}, "DL1ABC", "EA1AA")
	for i := 0; i < 205; i++ {
		logbook.Add(QSO{T: time.Date(1984, 5, 1, 12, i, 0, 0, time.UTC).UnixMilli(), Call: "F5OLD", Freq: 7e6, Mode: "CW"})
	}
	n, ok := 0, false
	reT := regexp.MustCompile(`<QSO_DATE:8>(\d+) <TIME_ON:6>(\d\d)(\d\d)`)
	sendServer(t, &eqslURL, func(w http.ResponseWriter, r *http.Request) {
		n++
		f, _, _ := r.FormFile("Filename")
		b, _ := io.ReadAll(f)
		m := reT.FindAllStringSubmatch(string(b), -1)
		for _, x := range m {
			if !ok || x[1] < "2000" {
				fmt.Fprintf(w, "Information: Received 9 bytes<BR>\n Error: No match on eQSL_User/eQSL_Pswd for date %s %s:%s \n</BODY>", x[1], x[2], x[3])
				return
			}
		}
		fmt.Fprintf(w, "Result: %d out of %d records added<BR>", len(m), len(m))
	})
	s := logSvcOf("eqsl")
	_, _, err := s.run(all, quiet)
	var se *sendErr
	if !errors.As(err, &se) || se.Code != "eqsldate" || !se.Dead || n != 1 {
		t.Fatal(n, err)
	}
	ok = true
	sent, bad, err := s.run(all, quiet)
	if err != nil || sent != 2 || len(bad) != 205 || n > 6 || outOf("DL1ABC") != 2 || outOf("F5OLD") != 0 {
		t.Fatal(sent, len(bad), n, err)
	}
}

func TestSendClub(t *testing.T) {
	sendSetup(t, LogSend{ClubKey: "cl_x"}, "DL1ABC", "EA1AA", "OK1BAD")
	code := 200
	var got string
	sendServer(t, &clubURL, func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		got = r.Header.Get("Authorization") + string(b)
		w.WriteHeader(code)
		switch code {
		case 200:
			var in struct{ QSOs []struct{ Call, Adif string } }
			json.Unmarshal(b, &in)
			var out []map[string]any
			for _, q := range in.QSOs {
				st := "created"
				if strings.Contains(q.Adif, "OK1BAD") {
					st = "rejected"
				} else if strings.Contains(q.Adif, "EA1AA") {
					st = "duplicate"
				}
				out = append(out, map[string]any{"status": st, "qsoid": 7, "message": "m"})
			}
			json.NewEncoder(w).Encode(map[string]any{"count": len(out), "results": out})
		default:
			fmt.Fprintf(w, `{"error":{"code":"x","message":"powód %d","details":null}}`, code)
		}
	})
	s := logSvcOf("club")
	sent, bad, err := s.run(all, quiet)
	if err != nil || sent != 2 || len(bad) != 1 || outOf("EA1AA") != 4 || outOf("OK1BAD") != 0 {
		t.Fatal(sent, bad, err)
	}
	if !strings.HasPrefix(got, "Bearer cl_x") || !strings.Contains(got, `"call":"SQ9TN"`) {
		t.Fatal(got)
	}
	for c, want := range map[int]string{401: "auth", 403: "call", 429: "limit", 500: "err"} {
		code = c
		_, _, err := s.run(all, quiet)
		var se *sendErr
		if !errors.As(err, &se) || se.Code != want || se.Dead != (c == 401 || c == 403) || se.Text != fmt.Sprintf("powód %d", c) {
			t.Fatal(c, err)
		}
	}
}

// Łączność czeka minutę, starsze niż włączenie nie idą same, po złym kluczu cisza aż do nowego.
func TestSendAuto(t *testing.T) {
	now := time.Now()
	sendSetup(t, LogSend{ClubKey: "zly", ClubAuto: now.Add(-15 * time.Minute).UnixMilli()}, "DL1ABC", "EA1AA") // 10 i 11 min temu
	logbook.Add(QSO{T: now.Add(-time.Hour).UnixMilli(), Call: "F1OLD", Freq: 7e6, Mode: "CW"})
	logbook.Add(QSO{T: now.UnixMilli(), Call: "F2NEW", Freq: 7e6, Mode: "CW"})
	n := 0
	sendServer(t, &clubURL, func(w http.ResponseWriter, r *http.Request) {
		n++
		if r.Header.Get("Authorization") == "Bearer zly" {
			w.WriteHeader(401)
			return
		}
		fmt.Fprint(w, `{"qsos":[{"status":"created"},{"status":"created"}]}`)
	})
	var a autoSend
	s := logSvcOf("club")
	a.step(s, now)
	a.step(s, now.Add(time.Hour))
	if n != 1 || !a.dead {
		t.Fatal("zły klucz: jedna próba, było", n)
	}
	setConfig(func(c *Config) { c.LogSend.ClubKey = "dobry" })
	a.step(s, now)
	a.step(s, now.Add(time.Second))
	if n != 2 || outOf("DL1ABC") != 4 || outOf("F1OLD") != 0 || outOf("F2NEW") != 0 {
		t.Fatal(n, outOf("DL1ABC"), outOf("F1OLD"), outOf("F2NEW"))
	}
}

func TestSendLotw(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("skrypt powłoki")
	}
	sendSetup(t, LogSend{LotwLoc: "Dom i ogród"}, "DL1ABC", "EA1AA")
	d := t.TempDir()
	exe := filepath.Join(d, "tqsl")
	os.WriteFile(exe, []byte("#!/bin/sh\nprintf '%s|' \"$@\" > "+d+"/args\nfor f; do :; done\ncp \"$f\" "+d+"/plik\ncat "+d+"/wynik >&2\n"), 0o755)
	old := tqslFind
	t.Cleanup(func() { tqslFind = old })
	s := logSvcOf("lotw")
	tqslFind = func() string { return "" }
	_, _, err := s.run(all, quiet)
	var se *sendErr
	if !errors.As(err, &se) || se.Code != "notqsl" {
		t.Fatal(err)
	}
	tqslFind = func() string { return exe }
	say := func(x string) { os.WriteFile(d+"/wynik", []byte(x), 0o644) }
	// prawdziwa odpowiedź TQSL 2.7.2 bez certyfikatu: kod 8, a nic nie wyszło
	say("TQSL Version 2.7.2 [unknown]\nThere are no valid callsign certificates for callsign SQ9TN in entity -NONE-.\nSigning aborted.\nNo records to upload\nFinal Status: No QSOs written(8)\n")
	if _, _, err = s.run(all, quiet); !errors.As(err, &se) || se.Code != "lotwnone" || !strings.Contains(se.Text, "no valid callsign") || outOf("DL1ABC") != 0 {
		t.Fatal(err)
	}
	if e := tqslResult("No records to upload\nFinal Status: No QSOs written(8)\n", nil); e != nil { // same powtórki
		t.Fatal(e)
	}
	say("TQSL Version 2.7.2 [unknown]\nStation Location does not exist\nFinal Status: Command Syntax Error(10)\n")
	if _, _, err = s.run(all, quiet); !errors.As(err, &se) || se.Code != "tqsl" || !strings.Contains(se.Text, "Station Location") || outOf("DL1ABC") != 0 {
		t.Fatal(err)
	}
	say("10:00:00 AM: Final Status: LoTW Connection error (no network or LoTW is unreachable) (11)\n")
	if _, _, err = s.run(all, quiet); !errors.As(err, &se) || se.Code != "net" || se.Dead {
		t.Fatal(err)
	}
	say("10:00:00 AM: Final Status: Some QSOs were duplicates or out of date range (9)\n")
	n, _, err := s.run(all, quiet)
	if err != nil || n != 2 || outOf("DL1ABC") != 1 {
		t.Fatal(n, err)
	}
	logbook.Add(QSO{T: time.Now().UnixMilli(), Call: "G3XYZ", Freq: 7e6, Mode: "DZIWNA"})
	logbook.Add(QSO{T: time.Now().UnixMilli(), Call: "I1AA", Freq: 7e6, Mode: "CW"})
	say("Invalid MODE (DZIWNA) on line 3\nCALL: G3XYZ\nMODE: DZIWNA\nFinal Status: Some QSOs suppressed(9)\n")
	if n, bad, err := s.run(all, quiet); err != nil || n != 1 || len(bad) != 1 || outOf("G3XYZ") != 0 || outOf("I1AA") != 1 {
		t.Fatal(n, bad, err)
	}
	a, _ := os.ReadFile(d + "/args")
	p, _ := os.ReadFile(d + "/plik")
	if !strings.HasPrefix(string(a), "-x|-d|-u|-a|compliant|-l|Dom i ogród|") || strings.Count(string(p), "<EOR>") != 2 {
		t.Fatal(string(a), string(p))
	}
	if l, _ := filepath.Glob(filepath.Join(os.TempDir(), "sTRXdr-lotw-*")); len(l) > 0 {
		t.Fatal("plik roboczy został", l)
	}
}

func TestLotwLocs(t *testing.T) {
	d := t.TempDir()
	t.Setenv("HOME", d)
	t.Setenv("APPDATA", d)
	sub := ".tqsl"
	if runtime.GOOS == "windows" {
		sub = "TrustedQSL"
	}
	os.Mkdir(filepath.Join(d, sub), 0o755)
	os.WriteFile(filepath.Join(d, sub, "station_data"), []byte(`<StationDataFile><StationData name="Dom &amp; działka"><CALL>SQ9TN</CALL><DXCC>269</DXCC></StationData><StationData name="P"><CALL>SQ9TN/P</CALL></StationData></StationDataFile>`), 0o644)
	if l := lotwLocs(); len(l) != 2 || l[0] != (lotwLoc{"Dom & działka", "SQ9TN"}) {
		t.Fatal(l)
	}
}

func TestSendMarkAndCmd(t *testing.T) {
	sendSetup(t, LogSend{}, "DL1ABC")
	logSendCmd("lotw", "mark")
	logSendCmd("nie-ma", "mark")
	if outOf("DL1ABC") != 1 {
		t.Fatal(outOf("DL1ABC"))
	}
	ol := getConfig().Lookup
	t.Cleanup(func() { setConfig(func(c *Config) { c.Lookup = ol }) })
	m := cmdMsg{Cmd: "lookupCfg"}
	handleCmdX(nil, &Client{Local: true}, &m, []byte(`{"cmd":"lookupCfg","lk":{"ClubKey":" k ","ClubAuto":true,"EqslUser":"SQ9TN","EqslPass":"x","LotwLoc":"Dom"}}`))
	l := getConfig().LogSend
	if l.ClubKey != "k" || l.ClubAuto == 0 || l.LotwAuto != 0 || l.EqslPass != "x" || l.LotwLoc != "Dom" {
		t.Fatalf("%+v", l)
	}
	if b := string(jsonMsg(PublicConfig(true))); strings.Contains(b, `"eqslPass"`) || !strings.Contains(b, `"clubKeySet":true`) {
		t.Fatal("hasło w konfiguracji okna")
	}
}
