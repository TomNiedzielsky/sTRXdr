// SPDX-License-Identifier: GPL-3.0-only
//go:build !windows

package main

import "go.bug.st/serial"

func escapeRTS(p serial.Port, on bool) string { return "escape: tylko Windows" }
