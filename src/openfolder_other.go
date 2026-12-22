// SPDX-License-Identifier: GPL-3.0-only
//go:build !windows

package main

// raiseFolder: poza Windows menedżer plików sam otwiera się na wierzchu.
func raiseFolder(string) func() { return func() {} }
