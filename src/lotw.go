// SPDX-License-Identifier: GPL-3.0-only
// LoTW przez TQSL zainstalowany u użytkownika (certyfikat i hasła zostają w TQSL): plik z łącznościami, podpis i wysłanie
// jednym poleceniem, wynik z ostatniego wiersza „Final Status: … (kod)”. Opis: lotw.arrl.org/lotw-help/cmdline. Testy: logsend_test.go.
package main

import (
	"context"
	"encoding/xml"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"
)

var (
	tqslFind   = tqslPath // zmienne: testy
	tqslWait   = 10 * time.Minute
	reTqslStat = regexp.MustCompile(`Final Status:\s*(.*?)\s*\((\d+)\)`)
	reTqslBad  = regexp.MustCompile(`(?m)^CALL: ([A-Z0-9/]+)\s*$`)
)

func tqslPath() string {
	var try []string
	switch runtime.GOOS {
	case "windows":
		for _, e := range []string{"ProgramFiles(x86)", "ProgramFiles"} {
			if d := os.Getenv(e); d != "" {
				try = append(try, filepath.Join(d, "TrustedQSL", "tqsl.exe"))
			}
		}
	case "darwin":
		try = []string{"/Applications/TrustedQSL/tqsl.app/Contents/MacOS/tqsl", "/Applications/tqsl.app/Contents/MacOS/tqsl"}
	}
	for _, p := range try {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p
		}
	}
	p, _ := exec.LookPath("tqsl")
	return p
}

type lotwLoc struct {
	Name string `xml:"name,attr" json:"name"`
	Call string `xml:"CALL" json:"call"`
}

// lotwLocs: „Station Locations” zapisane w TQSL (plik station_data).
func lotwLocs() []lotwLoc {
	dir := filepath.Join(os.Getenv("APPDATA"), "TrustedQSL")
	if runtime.GOOS != "windows" {
		h, _ := os.UserHomeDir()
		dir = filepath.Join(h, ".tqsl")
	}
	b, err := os.ReadFile(filepath.Join(dir, "station_data"))
	if err != nil {
		return nil
	}
	var f struct {
		L []lotwLoc `xml:"StationData"`
	}
	xml.Unmarshal(b, &f)
	return f.L
}

func lotwInfo() map[string]any {
	return map[string]any{"tqsl": tqslFind() != "", "locs": lotwLocs()}
}

func sendLotw(c LogSend, qs []QSO) (map[int64]string, error) {
	exe := tqslFind()
	if exe == "" {
		return nil, &sendErr{Code: "notqsl", Dead: true}
	}
	f, err := os.CreateTemp("", "sTRXdr-lotw-*.adi")
	if err != nil {
		return nil, &sendErr{Code: "save", Text: err.Error()}
	}
	defer os.Remove(f.Name())
	_, err = f.WriteString(sendFile(qs))
	if e := f.Close(); err != nil || e != nil {
		return nil, &sendErr{Code: "save", Text: errors.Join(err, e).Error()}
	}
	ctx, stop := context.WithTimeout(context.Background(), tqslWait)
	defer stop()
	cmd := hidden(exec.CommandContext(ctx, exe, "-x", "-d", "-u", "-a", "compliant", "-l", c.LotwLoc, f.Name()))
	cmd.WaitDelay = 5 * time.Second
	out, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		return nil, &sendErr{Code: "lotwslow", Dead: true}
	}
	// odrzucone łączności (np. nieznana emisja) TQSL wypisuje polami „CALL: …”, resztę wysyła
	bad := map[int64]string{}
	for _, m := range reTqslBad.FindAllStringSubmatch(string(out), -1) {
		for _, q := range qs {
			if q.Call == m[1] {
				bad[q.ID] = "TQSL"
			}
		}
	}
	if len(bad) == len(qs) {
		return bad, nil
	}
	return bad, tqslResult(string(out), err)
}

// tqslResult: 0 = wysłane; 9 = wysłane, a pominięte to powtórki albo łączności spoza dat certyfikatu. 8 = nie wysłano nic i TQSL
// nie mówi jednoznacznie dlaczego: bywa, że wszystko już tam jest, ale tak samo kończy się brak certyfikatu (sprawdzone na TQSL 2.7.2).
func tqslResult(out string, err error) error {
	code, text := -1, ""
	if m := reTqslStat.FindAllStringSubmatch(out, -1); m != nil {
		l := m[len(m)-1]
		code, _ = strconv.Atoi(l[2])
		text = l[1]
	} else {
		var x *exec.ExitError
		if errors.As(err, &x) {
			code = x.ExitCode()
		} else if err == nil {
			code = 0
		} else {
			text = err.Error()
		}
	}
	switch code {
	case 0, 9:
		return nil
	case 11:
		return &sendErr{Code: "net", Text: text}
	}
	// pierwszy wiersz po wersji mówi zwykle, o co chodzi (np. nie ma takiej lokalizacji, brak certyfikatu)
	for _, l := range strings.Split(out, "\n") {
		l = strings.TrimSpace(l)
		if l != "" && !strings.HasPrefix(l, "TQSL Version") && !strings.Contains(l, "Final Status") {
			text = l
			break
		}
	}
	if code == 8 && strings.HasPrefix(text, "No records to upload") { // bez żadnego powodu = wszystkie już są w LoTW
		return nil
	}
	if code == 8 {
		return &sendErr{Code: "lotwnone", Text: cleanStr(text, 200), Dead: true}
	}
	return &sendErr{Code: "tqsl", Text: cleanStr(text, 200) + " (" + strconv.Itoa(code) + ")", Dead: code != 3}
}
