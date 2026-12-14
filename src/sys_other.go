// SPDX-License-Identifier: GPL-3.0-only
//go:build !linux

package main

import "strings"

// ardopAudioDev: ardopcf (Windows) szuka karty po fragmencie nazwy wielkimi literami.
func ardopAudioDev(name string) string { return strings.ToUpper(strings.TrimSpace(name)) }

func serialOpenHint(port string, err error) error { return err }
func ftPreOpen() (string, string)                 { return "", "" }
