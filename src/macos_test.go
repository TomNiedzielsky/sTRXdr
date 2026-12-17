// SPDX-License-Identifier: GPL-3.0-only
// Testy elementów wersji macOS, które dają się sprawdzić na każdym systemie (parser ioreg, nazwy portów,
// biblioteki FTDI .dylib, manifest aktualizacji). Prawdziwy test na Macu: lista „co niesprawdzone” w USTALENIA.md.
package main

import (
	"encoding/binary"
	"encoding/json"
	"testing"
)

const ioregSample = `
+-o Root  <class IORegistryEntry, id 0x100000100, retain 28>
  +-o AppleUSBXHCI  <class AppleUSBXHCI, id 0x100000500>
    +-o CP2105 Dual USB to UART Bridge Controller@01100000  <class IOUSBHostDevice, id 0x100000a00, registered>
      | {
      |   "idVendor" = 4292
      |   "idProduct" = 60016
      |   "USB Product Name" = "CP2105 Dual USB to UART Bridge Controller"
      | }
      |
      +-o Enhanced Interface@0  <class IOUSBHostInterface, id 0x100000b00>
      | | {
      | |   "USB Interface Name" = "CP2105 Enhanced Interface"
      | | }
      | |
      | +-o SLAB_USBtoUART  <class IOSerialBSDClient, id 0x100000c00>
      |     {
      |       "IOCalloutDevice" = "/dev/cu.SLAB_USBtoUART"
      |       "IODialinDevice" = "/dev/tty.SLAB_USBtoUART"
      |     }
      |
      +-o Standard Interface@1  <class IOUSBHostInterface, id 0x100000b01>
        | {
        |   "USB Interface Name" = "CP2105 Standard Interface"
        | }
        |
        +-o SLAB_USBtoUART2  <class IOSerialBSDClient, id 0x100000c01>
            {
              "IOCalloutDevice" = "/dev/cu.SLAB_USBtoUART2"
            }
  +-o OtherUART  <class IOSerialBSDClient, id 0x100000d00>
      {
        "IOCalloutDevice" = "/dev/cu.Bluetooth-Incoming-Port"
      }
`

func TestIoregPorts(t *testing.T) {
	m := ioregPorts(ioregSample)
	a, b := m["/dev/cu.SLAB_USBtoUART"], m["/dev/cu.SLAB_USBtoUART2"]
	if a.VID != "10C4" || a.PID != "EA70" || a.Product != "CP2105 Enhanced Interface" {
		t.Fatalf("Enhanced: %+v", a)
	}
	if b.VID != "10C4" || b.PID != "EA70" || b.Product != "CP2105 Standard Interface" {
		t.Fatalf("Standard: %+v", b)
	}
	if o := m["/dev/cu.Bluetooth-Incoming-Port"]; o.VID != "" {
		t.Fatalf("port bez USB nie może dziedziczyć VID: %+v", o)
	}
	if !macSerialName("/dev/cu.usbserial-0001") || macSerialName("/dev/tty.usbserial-0001") || macSerialName("/dev/cu.Bluetooth-Incoming-Port") {
		t.Fatal("macSerialName")
	}
}

// Wybór portu CAT na Macu: po VID/PID, z preferencją Enhanced; bez nazw produktu – pierwszy wg nazwy (interfejs 0).
func TestResolveCatPortMac(t *testing.T) {
	m := ioregPorts(ioregSample)
	ports := []portInfo{m["/dev/cu.SLAB_USBtoUART2"], m["/dev/cu.SLAB_USBtoUART"]}
	if got := resolveCatPort("", ports); got != "/dev/cu.SLAB_USBtoUART" {
		t.Fatalf("Enhanced: %q", got)
	}
	for i := range ports {
		ports[i].Product = "CP2105 Dual USB to UART Bridge Controller"
	}
	if got := resolveCatPort("", ports); got != "/dev/cu.SLAB_USBtoUART" {
		t.Fatalf("bez nazw interfejsów: %q", got)
	}
}

func TestFTDIDylib(t *testing.T) {
	if ftdiName("libft4222.1.4.4.232.dylib") != "libft4222.dylib" || ftdiName("libftd2xx.1.4.30.dylib") != "libftd2xx.dylib" || ftdiName("libftd2xx.so") != "" {
		t.Fatal("ftdiName dylib")
	}
	thin := make([]byte, 64)
	binary.BigEndian.PutUint32(thin, 0xcffaedfe)
	binary.LittleEndian.PutUint32(thin[4:], 0x0100000c) // arm64
	copy(thin[32:], "FT4222_SPIMaster_Init")
	if err := checkFTDILib("libft4222.dylib", thin); err != nil {
		t.Fatalf("thin arm64: %v", err)
	}
	if checkFTDILib("libftd2xx.dylib", thin) == nil {
		t.Fatal("libftd2xx bez FT_OpenEx przyjęta")
	}
	fat := make([]byte, 64)
	binary.BigEndian.PutUint32(fat, 0xcafebabe)
	binary.BigEndian.PutUint32(fat[4:], 2)
	copy(fat[32:], "FT_OpenEx")
	if err := checkFTDILib("libftd2xx.dylib", fat); err != nil {
		t.Fatalf("fat: %v", err)
	}
	if checkFTDILib("libft4222.dylib", []byte("MZ................................................")) == nil {
		t.Fatal("przyjęto nie-Mach-O")
	}
}

func TestManifestMac(t *testing.T) {
	var m updManifest
	if err := json.Unmarshal([]byte(`{"version":"3.0.0","url":"w","linux":{"url":"l"},"mac":{"url":"m"}}`), &m); err != nil {
		t.Fatal(err)
	}
	if m.Mac.URL != "m" {
		t.Fatalf("mac.url: %+v", m)
	}
}

// Zgłoszenia macOS 3.0.2–3.0.4: Chrome uruchamiany jako dziecko sTRXdr był zamykany przez TCC przy mikrofonie.
// Okno ma startować przez LaunchServices (open -n -a <pakiet .app> --args …).
func TestMacOpenArgs(t *testing.T) {
	got := macOpenArgs("/Applications/Google Chrome.app/Contents/MacOS/Google Chrome", []string{"--app=http://x", "--no-first-run"})
	want := []string{"-n", "-a", "/Applications/Google Chrome.app", "--args", "--app=http://x", "--no-first-run"}
	if len(got) != len(want) {
		t.Fatalf("%q", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("%d: %q != %q (%q)", i, got[i], want[i], got)
		}
	}
}
