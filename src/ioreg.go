// SPDX-License-Identifier: GPL-3.0-only
// macOS: porty szeregowe z VID/PID/nazwą produktu bez IOKit (cgo + SDK Apple) – z tekstowego wyniku
// `ioreg -l -w0 -p IOService`. Czysty parser (bez tagów budowania), żeby dało się go testować na każdym systemie.
package main

import (
	"regexp"
	"strconv"
	"strings"
)

var (
	reIoNode = regexp.MustCompile(`^([ |]*)\+-o `)
	reIoProp = regexp.MustCompile(`^[ |]*"([^"]+)" = (.*)$`)
)

type ioNode struct {
	col                        int
	vid, pid                   int
	product, iface, calloutDev string
}

// ioregPorts: nazwa urządzenia (/dev/cu.*) → VID/PID (hex, wielkie litery jak w enumeratorze) i nazwa produktu.
// Dla dwuportowych układów (CP2105: Enhanced/Standard) bierze nazwę interfejsu USB, a gdy jej brak – nazwę produktu.
func ioregPorts(text string) map[string]portInfo {
	out := map[string]portInfo{}
	var stack []*ioNode
	for _, ln := range strings.Split(text, "\n") {
		if m := reIoNode.FindStringSubmatch(ln); m != nil {
			col := len(m[1])
			for len(stack) > 0 && stack[len(stack)-1].col >= col {
				stack = stack[:len(stack)-1]
			}
			stack = append(stack, &ioNode{col: col})
			continue
		}
		m := reIoProp.FindStringSubmatch(ln)
		if m == nil || len(stack) == 0 {
			continue
		}
		cur := stack[len(stack)-1]
		val := strings.Trim(strings.TrimSpace(m[2]), `"`)
		switch m[1] {
		case "idVendor":
			cur.vid, _ = strconv.Atoi(val)
		case "idProduct":
			cur.pid, _ = strconv.Atoi(val)
		case "USB Product Name":
			cur.product = val
		case "USB Interface Name":
			cur.iface = val
		case "IOCalloutDevice":
			p := portInfo{Name: val}
			for i := len(stack) - 1; i >= 0; i-- {
				n := stack[i]
				if p.Product == "" && n.iface != "" {
					p.Product = n.iface
				}
				if n.vid != 0 {
					p.VID, p.PID = strings.ToUpper(hex4(n.vid)), strings.ToUpper(hex4(n.pid))
					if p.Product == "" {
						p.Product = n.product
					}
					break
				}
			}
			out[val] = p
		}
	}
	return out
}

func hex4(v int) string { return strings.ToUpper(strconv.FormatInt(int64(v)+0x10000, 16)[1:]) }

// macSerialName: tylko porty wywoławcze (cu.*) prawdziwych urządzeń – bez Bluetooth i konsoli debugowej.
func macSerialName(n string) bool {
	return strings.HasPrefix(n, "/dev/cu.") && !strings.Contains(n, "Bluetooth") && !strings.Contains(n, "debug-console")
}
