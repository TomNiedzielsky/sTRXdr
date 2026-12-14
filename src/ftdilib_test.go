// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"encoding/binary"
	"testing"
)

func fakePE(machine uint16, ftdi bool) []byte {
	b := make([]byte, 0x400)
	b[0], b[1] = 'M', 'Z'
	binary.LittleEndian.PutUint32(b[0x3c:], 0x80)
	copy(b[0x80:], "PE\x00\x00")
	binary.LittleEndian.PutUint16(b[0x84:], machine)
	if ftdi {
		copy(b[0x200:], utf16le("Future Technology Devices Ltd."))
	}
	return b
}

func TestCheckFTDIDLL(t *testing.T) {
	if err := checkFTDIDLL(fakePE(0x8664, true)); err != nil {
		t.Fatal(err)
	}
	if checkFTDIDLL(fakePE(0x14c, true)) == nil {
		t.Fatal("32-bit przyjęty")
	}
	if checkFTDIDLL(fakePE(0x8664, false)) == nil {
		t.Fatal("bez FTDI przyjęty")
	}
	if checkFTDIDLL([]byte("hello")) == nil {
		t.Fatal("śmieci przyjęte")
	}
}
