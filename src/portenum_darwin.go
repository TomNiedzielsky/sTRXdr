// SPDX-License-Identifier: GPL-3.0-only
//go:build darwin

package main

import (
	"context"
	"os/exec"
	"sort"
	"sync"
	"time"

	"go.bug.st/serial"
)

// macOS: enumerator go.bug.st wymaga cgo z IOKit (SDK Apple), którego nie ma przy budowie na Linuksie.
// Lista = /dev/cu.* (glob), VID/PID i nazwa produktu z ioreg (ioreg.go); bez ioreg – same nazwy.
var (
	portCacheMu sync.Mutex
	portCacheAt time.Time
	portCache   []portInfo
)

func detailedPorts() ([]portInfo, error) {
	portCacheMu.Lock()
	defer portCacheMu.Unlock()
	if time.Since(portCacheAt) < 2*time.Second { // kilka wywołań naraz (autopołączenie, sonda) = jeden ioreg
		return portCache, nil
	}
	names, err := serial.GetPortsList()
	if err != nil {
		return nil, err
	}
	sort.Strings(names)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	txt, _ := exec.CommandContext(ctx, "ioreg", "-l", "-w0", "-p", "IOService").Output()
	info := ioregPorts(string(txt))
	var out []portInfo
	for _, n := range names {
		if !macSerialName(n) {
			continue
		}
		p, ok := info[n]
		if !ok {
			p = portInfo{Name: n}
		}
		out = append(out, p)
	}
	portCache, portCacheAt = out, time.Now()
	return out, nil
}
