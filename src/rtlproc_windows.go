// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"encoding/csv"
	"os/exec"
	"strconv"
	"strings"
)

// portOwner: proces słuchający na 127.0.0.1/0.0.0.0:port (netstat -ano + tasklist), "" gdy nie wiadomo.
func portOwner(port int) (string, int) {
	out, err := hidden(exec.Command("netstat", "-ano", "-p", "TCP")).Output()
	if err != nil {
		return "", 0
	}
	suf := ":" + strconv.Itoa(port)
	for _, ln := range strings.Split(string(out), "\n") {
		f := strings.Fields(ln)
		if len(f) >= 5 && strings.HasSuffix(f[1], suf) && strings.EqualFold(f[3], "LISTENING") {
			pid, _ := strconv.Atoi(f[4])
			return pidName(pid), pid
		}
	}
	return "", 0
}

func pidName(pid int) string {
	if pid <= 0 {
		return ""
	}
	out, err := hidden(exec.Command("tasklist", "/FI", "PID eq "+strconv.Itoa(pid), "/FO", "CSV", "/NH")).Output()
	if err != nil {
		return ""
	}
	r, err := csv.NewReader(strings.NewReader(string(out))).Read()
	if err != nil || len(r) == 0 || strings.HasPrefix(r[0], "INFO") {
		return ""
	}
	return r[0]
}

func processNames() []string {
	out, err := hidden(exec.Command("tasklist", "/FO", "CSV", "/NH")).Output()
	if err != nil {
		return nil
	}
	recs, _ := csv.NewReader(strings.NewReader(string(out))).ReadAll()
	var n []string
	for _, r := range recs {
		if len(r) > 0 {
			n = append(n, r[0])
		}
	}
	return n
}

// startZadig: dołączony Zadig (wymaga uprawnień administratora – „start” pokaże okno UAC).
func startZadig(path string) error {
	return hidden(exec.Command("cmd", "/c", "start", "", path)).Start()
}
