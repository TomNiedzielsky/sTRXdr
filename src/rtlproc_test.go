// SPDX-License-Identifier: GPL-3.0-only
package main

// t510: przypadki rtl_tcp na symulowanym wyjściu (skrypt udający rtl_tcp.exe) i symulowany serwer rtl_tcp.
import (
	"encoding/binary"
	"fmt"
	"math"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

const outV4 = `Found 1 device(s):
  0:  RTLSDRBlog, Blog V4, SN: 00000001

Using device 0: Generic RTL2832U OEM
Found Rafael Micro R828D tuner
RTL-SDR Blog V4 Detected
Tuned to 100000000 Hz.
listening...
Use the device argument 'rtl_tcp=127.0.0.1:%PORT%' in OsmoSDR (gr-osmosdr) source
to receive samples in GRC and control rtl_tcp parameters (frequency, gain, ...).`

const outBDA = `Found 1 device(s):
  0:  Realtek, RTL2838UHIDIR, SN: 00000001

Using device 0: Generic RTL2832U OEM
usb_open error -12
Failed to open rtlsdr device #0.`

const outNoDev = `No supported devices found.`

const outBusy = `Found 1 device(s):
  0:  Realtek, RTL2838UHIDIR, SN: 00000001

Using device 0: Generic RTL2832U OEM
usb_claim_interface error -6
Failed to open rtlsdr device #0.`

func TestClassifyRTL(t *testing.T) {
	for line, want := range map[string]string{
		"listening...": rtlListening, "usb_open error -12": rtlWrongDrv, "LIBUSB_ERROR_NOT_SUPPORTED": rtlWrongDrv,
		"No supported devices found.": rtlNoDevice, "usb_claim_interface error -6": rtlBusy, "usb_open error -3": rtlBusy,
		"Failed to open rtlsdr device #0.": rtlOpenFail, "RTL-SDR Blog V4 Detected": rtlInfoV4,
		"Found Rafael Micro R828D tuner": rtlInfoTuner, "Found Elonics E4000 tuner": rtlInfoTuner, "bind: Address already in use": rtlBindFail,
		"Tuned to 100000000 Hz.": rtlNone,
	} {
		if g := classifyRTL(line); g != want {
			t.Errorf("%q → %q, chcę %q", line, g, want)
		}
	}
}

// fakeRTL: skrypt udający rtl_tcp – wypisuje podany tekst (z %PORT% = argument -p) i czeka.
func fakeRTL(t *testing.T, out string) {
	if runtime.GOOS == "windows" {
		t.Skip("symulacja skryptem sh")
	}
	d := t.TempDir()
	p := filepath.Join(d, "rtl_tcp.exe")
	txt := strings.ReplaceAll(out, "%PORT%", "$PORT")
	script := "#!/bin/sh\nPORT=0\nwhile [ $# -gt 0 ]; do [ \"$1\" = -p ] && PORT=$2; shift; done\ncat >&2 <<EOT\n" + txt + "\nEOT\nexec sleep 4\n"
	os.WriteFile(p, []byte(script), 0o755)
	old := rtlExe
	rtlExe = func() string { return p }
	testNoSearch = true
	t.Cleanup(func() { stopRTL(); rtlExe = old; testNoSearch = false })
}

// 2.0.0 (t535): serwer, który NIE wypisuje „listening” (stdout buforowany w potoku), ale nasłuchuje na porcie –
// wcześniej startRTL czekał 8 s na linię i zabijał działający rtl_tcp („z CMD działa, z programu nie”).
func TestSDRReadyByPortWithoutListeningLine(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symulacja skryptem sh")
	}
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("brak python3")
	}
	d := t.TempDir()
	p := filepath.Join(d, "rtl_tcp.exe")
	script := "#!/bin/sh\nPORT=0\nwhile [ $# -gt 0 ]; do [ \"$1\" = -p ] && PORT=$2; shift; done\necho 'Found Rafael Micro R828D tuner' >&2\n" +
		"exec python3 -c \"import socket,time,sys;s=socket.socket();s.setsockopt(socket.SOL_SOCKET,socket.SO_REUSEADDR,1);s.bind(('127.0.0.1',int(sys.argv[1])));s.listen(1);time.sleep(5)\" $PORT\n"
	os.WriteFile(p, []byte(script), 0o755)
	old := rtlExe
	rtlExe = func() string { return p }
	testNoSearch = true
	defer func() { stopRTL(); rtlExe = old; testNoSearch = false }()
	t0 := time.Now()
	port, inf, err := startSDRServer("rtl", "rtl-v3", 12350)
	if err != nil || port != 12350 || !strings.Contains(inf.Tuner, "R828D") || time.Since(t0) > 5*time.Second {
		t.Fatalf("port %d inf %+v err %v po %v", port, inf, err, time.Since(t0))
	}
}

func TestSDRRspNoAPI(t *testing.T) {
	fakeRTL(t, "Cannot connect to API service")
	d := filepath.Dir(rtlExe())
	rsp := filepath.Join(d, "rsp_tcp.exe")
	b, _ := os.ReadFile(rtlExe())
	os.WriteFile(rsp, append(b, []byte("\n# sdrplay_api_Open RSP1B\n")...), 0o755)
	old := rspExe
	rspExe = func() string { return rsp }
	defer func() { rspExe = old }()
	_, _, err := startSDRServer("rsp", "rsp1b", 12352)
	if fe, ok := err.(*rtlFatal); !ok || fe.kind != sdrNoAPI || !strings.Contains(fe.msg, "SDRplay API") {
		t.Fatalf("%v", err)
	}
}

func TestSDRCandV4NeedsBlogLib(t *testing.T) {
	d := t.TempDir()
	exe := filepath.Join(d, "rtl_tcp.exe")
	os.WriteFile(exe, []byte("MZ rtlsdr.dll"), 0o644)
	os.WriteFile(filepath.Join(d, "rtlsdr.dll"), []byte("osmocom librtlsdr"), 0o644)
	if ok, _ := checkCand("rtl", "rtl-v4", exe); ok {
		t.Fatal("stara librtlsdr nie nadaje się do V4")
	}
	if ok, _ := checkCand("rtl", "rtl-v3", exe); !ok {
		t.Fatal("V3 z osmocom – OK")
	}
	os.WriteFile(filepath.Join(d, "rtlsdr.dll"), []byte("RTL-SDR Blog V4 Detected"), 0o644)
	if ok, _ := checkCand("rtl", "rtl-v4", exe); !ok {
		t.Fatal("librtlsdr Blog – OK dla V4")
	}
}

func TestRTLStartV4(t *testing.T) {
	fakeRTL(t, outV4)
	port, inf, err := startRTL(12340)
	if err != nil || port != 12340 || !inf.V4 || !strings.Contains(inf.Tuner, "R828D") {
		t.Fatalf("port %d info %+v err %v", port, inf, err)
	}
}

func TestRTLWrongDriverOpensZadig(t *testing.T) {
	fakeRTL(t, outBDA)
	_, _, err := startRTL(12341)
	fe, ok := err.(*rtlFatal)
	if !ok || fe.kind != rtlWrongDrv || !strings.Contains(fe.msg, "Zadig") {
		t.Fatalf("%v", err)
	}
}

func TestRTLNoDevice(t *testing.T) {
	fakeRTL(t, outNoDev)
	_, _, err := startRTL(12342)
	if fe, ok := err.(*rtlFatal); !ok || fe.kind != rtlNoDevice || !strings.Contains(fe.msg, "Zadig") {
		t.Fatalf("%v", err)
	}
}

func TestRTLBusyNamesProgram(t *testing.T) {
	fakeRTL(t, outBusy)
	testProcNames = []string{"explorer.exe", "SDRSharp.exe", "sdrpp.exe"}
	defer func() { testProcNames = nil }()
	_, _, err := startRTL(12343)
	fe, ok := err.(*rtlFatal)
	if !ok || fe.kind != rtlBusy || !strings.Contains(fe.msg, "SDR#") || !strings.Contains(fe.msg, "SDR++") {
		t.Fatalf("%v", err)
	}
}

func TestRTLPortBusyUsesNextPort(t *testing.T) {
	fakeRTL(t, outV4)
	l, err := net.Listen("tcp", "127.0.0.1:12344")
	if err != nil {
		t.Skip(err)
	}
	defer l.Close()
	port, _, err := startRTL(12344)
	if err != nil || port != 12345 {
		t.Fatalf("port %d err %v", port, err)
	}
}

func TestRTLMissingExe(t *testing.T) {
	old := rtlExe
	rtlExe = func() string { return "/nie/ma/rtl_tcp.exe" }
	defer func() { rtlExe = old }()
	if _, _, err := startRTL(12346); err == nil || !strings.Contains(err.Error(), "dołączonego") {
		t.Fatal(err)
	}
}

func TestRTLRestartLimit(t *testing.T) {
	var r rtlRestarts
	now := time.Now()
	if !r.allow(now) || !r.allow(now) || !r.allow(now) || r.allow(now) {
		t.Fatal("limit 3/min")
	}
	if !r.allow(now.Add(61 * time.Second)) {
		t.Fatal("po minucie znów wolno")
	}
}

func TestPickSDRModel(t *testing.T) {
	if m := pickSDRModel(6, true, 8990000, 2); m.ds != 0 || !m.hf {
		t.Errorf("V4: %+v", m)
	}
	if m := pickSDRModel(5, false, 8990000, 0); m.ds != 2 || !m.rtlAGC {
		t.Errorf("V3 KF: %+v", m)
	}
	if m := pickSDRModel(5, false, 144000000, 0); m.ds != 0 || m.rtlAGC {
		t.Errorf("V3 VHF: %+v", m)
	}
	if m := pickSDRModel(1, false, 8990000, 0); m.hf || m.warning == "" {
		t.Errorf("E4000: %+v", m)
	}
	if !useOwnRTL(SDRConf{Host: "127.0.0.1"}) || useOwnRTL(SDRConf{Host: "127.0.0.1", External: true}) || useOwnRTL(SDRConf{Host: "192.168.1.5"}) {
		t.Error("useOwnRTL")
	}
}

// Symulowany serwer rtl_tcp (V4, R828D): nagłówek RTL0, IQ z tonem +10 kHz; sprawdza komendy i ramki widma.
func TestSDRSessionSimulated(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Skip(err)
	}
	defer l.Close()
	port := l.Addr().(*net.TCPAddr).Port
	var mu sync.Mutex
	var cmds [][5]byte
	go func() {
		c, err := l.Accept()
		if err != nil {
			return
		}
		defer c.Close()
		hdr := []byte("RTL0\x00\x00\x00\x06\x00\x00\x00\x1d")
		c.Write(hdr)
		go func() {
			var b [5]byte
			for {
				if _, err := c.Read(b[:1]); err != nil {
					return
				}
				if _, err := c.Read(b[1:]); err != nil {
					return
				}
				mu.Lock()
				cmds = append(cmds, b)
				mu.Unlock()
			}
		}()
		const rate = 2048000.0
		buf := make([]byte, 65536)
		ph := 0.0
		for {
			for i := 0; i < len(buf); i += 2 {
				// IF 9 005 000 Hz, SDR stroi się na IF − rate/4 → ton przy IF+10 kHz = rate/4+10 kHz od środka
				ph += 2 * math.Pi * (rate/4 + 10000) / rate
				buf[i] = byte(127.4 + 40*math.Cos(ph) + float64(i%7) - 3)
				buf[i+1] = byte(127.4 + 40*math.Sin(ph) + float64(i%5) - 2)
			}
			if _, err := c.Write(buf); err != nil {
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
	}()
	setConfig(func(c *Config) {
		c.Radio.SDR = SDRConf{Host: "127.0.0.1", Port: port, External: true, Feed: "if", IFHz: 9005000, Rate: 2048000, Span: 100000}
	})
	cat.mu.Lock()
	oldFA := cat.st.FA
	cat.st.FA = 7074000
	cat.mu.Unlock()
	defer func() { cat.mu.Lock(); cat.st.FA = oldFA; cat.mu.Unlock() }()
	h := NewHub()
	var fmu sync.Mutex
	var last *Frame
	nf := 0
	h.OnFrame = func(f *Frame, _ bool) { fmu.Lock(); last = f; nf++; fmu.Unlock() }
	stop := make(chan struct{})
	go SDRSource{}.Run(stop, h)
	time.Sleep(1500 * time.Millisecond)
	close(stop)
	time.Sleep(100 * time.Millisecond)
	mu.Lock()
	defer mu.Unlock()
	seen := map[byte]uint32{}
	for _, c := range cmds {
		seen[c[0]] = binary.BigEndian.Uint32(c[1:])
		if c[0] == 0x0a {
			t.Fatal("wysłano 0x0a (offset tuning = bias-T w sterowniku Blog)")
		}
	}
	if v, ok := seen[0x0e]; !ok || v != 0 {
		t.Errorf("bias-T nie wyłączony: %v", seen)
	}
	if seen[0x09] != 0 {
		t.Errorf("V4: direct sampling musi być 0, jest %d", seen[0x09])
	}
	if seen[0x01] != 9005000-512000 {
		t.Errorf("strojenie %d", seen[0x01])
	}
	fmu.Lock()
	defer fmu.Unlock()
	if nf < 5 || last == nil {
		t.Fatalf("za mało ramek: %d", nf)
	}
	mx, sum := 0, 0
	for _, b := range last.Bins {
		sum += int(b)
		if int(b) > mx {
			mx = int(b)
		}
	}
	if avg := sum / len(last.Bins); mx-avg < 40 {
		t.Errorf("brak wyraźnego szczytu tonu: max %d, średnio %d", mx, avg)
	}
	fmt.Fprintf(os.Stderr, "SDR symulacja: %d ramek, max %d\n", nf, mx)
}

// 2.0.0: oryginalny libpthread.dll wymaga MSVCR110 – bez VC++ 2012 wybierany jest rsp\lite (własny libpthread).
func TestSDRRspLiteWithoutVC110(t *testing.T) {
	d := t.TempDir()
	mk := func(dir, lib string) string {
		os.MkdirAll(dir, 0o755)
		exe := filepath.Join(dir, exeName("rsp_tcp"))
		os.WriteFile(exe, []byte("MZ sdrplay_api_Open RSP1B libpthread.dll"), 0o644)
		os.WriteFile(filepath.Join(dir, "libpthread.dll"), []byte(lib), 0o644)
		return exe
	}
	orig := mk(filepath.Join(d, "rsp"), "MZ MSVCR110.dll")
	mk(filepath.Join(d, "rsp", "lite"), "MZ KERNEL32.dll")
	oldExe, oldVC, oldNS := rspExe, vc110OK, testNoSearch
	defer func() { rspExe, vc110OK, testNoSearch = oldExe, oldVC, oldNS }()
	rspExe = func() string { return orig }
	testNoSearch = true
	vc110OK = func() bool { return false }
	c := findServers("rsp", "rsp1b")
	if len(c) != 2 || c[0].OK || !c[1].OK || !strings.Contains(c[1].Path, "lite") {
		t.Fatalf("bez VC++ 2012: %+v", c)
	}
	vc110OK = func() bool { return true }
	c = findServers("rsp", "rsp1b")
	if len(c) != 2 || !c[0].OK || strings.Contains(c[0].Path, "lite") {
		t.Fatalf("z VC++ 2012 najpierw oryginał: %+v", c)
	}
}

func TestMergeS710dr(t *testing.T) {
	d := t.TempDir()
	src, dst := filepath.Join(d, "s.json"), filepath.Join(d, "d.json")
	os.WriteFile(src, []byte(`{"station":{"call":"SQ9TN","grid":"JO90MT"},"tx":{"enabled":true},"ui":{"aIn":"X","theme":"light"}}`), 0o644)
	os.WriteFile(dst, []byte(`{"station":{"call":""},"ui":{"aIn":"Y"}}`), 0o644)
	if n := mergeS710dr(src, dst); n == "" {
		t.Fatal("nic nie przeniesiono")
	}
	b, _ := os.ReadFile(dst)
	s := strings.NewReplacer(" ", "", "\n", "").Replace(string(b))
	if !strings.Contains(s, "SQ9TN") || !strings.Contains(s, "JO90MT") || strings.Contains(s, `"enabled":true`) || !strings.Contains(s, `"aIn":"Y"`) || !strings.Contains(s, "light") {
		t.Fatalf("wynik: %s", s)
	}
}
