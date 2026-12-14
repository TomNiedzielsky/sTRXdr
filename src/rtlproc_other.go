// SPDX-License-Identifier: GPL-3.0-only
//go:build !windows

package main

import "errors"

func portOwner(port int) (string, int) { return "", 0 }
func processNames() []string           { return testProcNames }
func startZadig(path string) error     { return errors.New("Zadig tylko w Windows") }
