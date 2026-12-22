// SPDX-License-Identifier: GPL-3.0-only
//go:build windows || ((linux || darwin) && cgo)

// Odczyt widma FT-710 przez wewnętrzny układ FTDI FT4222 (USB->SPI).
//
// Sekwencja otwarcia i parametry SPI przeniesione 1:1 z wfview src/ft4222handler.cpp
// (GPLv3, W6EL i M0VSE), te same w MRRC Modern backends/ft710/scope_pipe.py
// i n1mm-scope-bridge transport/ft4222.py:
//
//	FT_OpenEx("FT4222 A", FT_OPEN_BY_DESCRIPTION)
//	FT_SetTimeouts(100, 100), FT_SetLatencyTimer(2)
//	FT4222_SPIMaster_Init(SPI_IO_SINGLE=1, CLK_DIV_64=6, CLK_IDLE_HIGH=1, CLK_LEADING=0, ssoMap=0x01)
//	FT4222_SetClock(SYS_CLK_24=1)
//	FT4222_SPIMaster_SingleRead(4096 B, isEndTransaction=false)
//
// Program TYLKO czyta. Nie wysyła nic na SPI ani CAT.
// Biblioteki FTDI (Windows: LibFT4222-64.dll + ftd2xx.dll, Linux: libft4222.so z wbudowanym D2XX) są
// zamknięte, nie dołączamy ich — ładujemy je dynamicznie (ft4222_windows.go / ft4222_linux.go).
package main

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
	"sync"
	"time"
	"unsafe"
)

const (
	ftOK                     = 0
	ftDeviceNotFound         = 2
	ftDeviceNotOpened        = 3
	ftOpenByDescription      = 2
	ft4222TransferInProgress = 10 // jak w MRRC scope_pipe.py
	spiIOSingle              = 1
	clkDiv64                 = 6
	clkIdleHigh              = 1
	clkLeading               = 0
	sysClk24                 = 1
	readTimeoutMs            = 100
	writeTimeoutMs           = 100
	latencyMs                = 2
	ssoMap                   = 0x01
	maxConsecutiveReadErrors = 50              // MRRC
	stallTimeout             = 2 * time.Second // MRRC
	resyncSettle             = 1 * time.Second // MRRC: zamknij, odczekaj, otwórz
	maxBadFramesBeforeReopen = 8
)

var ftDesc = []byte("FT4222 A\x00")

// ftdiLib: funkcje bibliotek FTDI; ftProc = *syscall.Proc (Windows) albo *dlProc (Linux) – wywołania
// zawsze statyczne (Call z //go:uintptrescapes), żeby wskaźniki do zmiennych żyły przez całe wywołanie.
type ftdiLib struct {
	d2xxPath, f4Path                                                string
	openEx, closeH, setTimeouts, setLatency, createList, infoDetail ftProc
	uninit, spiInit, spiRead, setClock                              ftProc
}

type ftNamedProc struct {
	n string
	p *ftProc
}

// procs: nazwy funkcji D2XX i LibFT4222 → pola ftdiLib (wspólne dla obu systemów).
func (l *ftdiLib) procs() (d2xx, f4 []ftNamedProc) {
	d2xx = []ftNamedProc{{"FT_OpenEx", &l.openEx}, {"FT_Close", &l.closeH}, {"FT_SetTimeouts", &l.setTimeouts},
		{"FT_SetLatencyTimer", &l.setLatency}, {"FT_CreateDeviceInfoList", &l.createList}, {"FT_GetDeviceInfoDetail", &l.infoDetail}}
	f4 = []ftNamedProc{{"FT4222_UnInitialize", &l.uninit}, {"FT4222_SPIMaster_Init", &l.spiInit},
		{"FT4222_SPIMaster_SingleRead", &l.spiRead}, {"FT4222_SetClock", &l.setClock}}
	return
}

var loadedLib *ftdiLib

// findLocalLib: biblioteka z kopii „Wskaż folder” (ftdiLibDir/name) albo z folderu programu (także
// w rozpakowanej paczce FTDI w podfolderach). match: nazwa pliku małymi literami.
func findLocalLib(name string, match func(lower string) bool) string {
	if p := filepath.Join(ftdiLibDir(), name); fileExists(p) { // 2.0.0: kopia z „Wskaż folder” (pełna ścieżka)
		return p
	}
	var cands []string
	for _, root := range ftdiSearchRoots() {
		if root == "" {
			continue
		}
		if p := filepath.Join(root, name); fileExists(p) {
			return p
		}
		base := strings.Count(root, string(os.PathSeparator))
		filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if d.IsDir() && strings.Count(p, string(os.PathSeparator))-base > 6 {
				return filepath.SkipDir
			}
			if !d.IsDir() && match(strings.ToLower(d.Name())) {
				cands = append(cands, p)
			}
			return nil
		})
	}
	for _, c := range cands { // preferuj 64-bit (amd64), odrzuć i386
		lc := strings.ToLower(c)
		if strings.Contains(lc, "amd64") || strings.Contains(lc, "x64") {
			return c
		}
	}
	for _, c := range cands {
		if !strings.Contains(strings.ToLower(c), "i386") {
			return c
		}
	}
	return ""
}

func mustWd() string           { w, _ := os.Getwd(); return w }
func fileExists(p string) bool { st, err := os.Stat(p); return err == nil && !st.IsDir() }

type libErr struct{ code, detail string }

func (e libErr) Error() string { return e.code + ": " + e.detail }

// Lista urządzeń FTDI (tylko odczyt opisów) — do komunikatu diagnostycznego.
func (l *ftdiLib) listDevices() (int, []string) {
	var n uint32
	r, _, _ := l.createList.Call(uintptr(unsafe.Pointer(&n)))
	if uint32(r) != ftOK {
		return -1, nil
	}
	var names []string
	for i := uint32(0); i < n && i < 16; i++ {
		var flags, typ, id, loc uint32
		var serial [16]byte
		var desc [64]byte
		var hnd uintptr
		r, _, _ := l.infoDetail.Call(uintptr(i), uintptr(unsafe.Pointer(&flags)), uintptr(unsafe.Pointer(&typ)),
			uintptr(unsafe.Pointer(&id)), uintptr(unsafe.Pointer(&loc)), uintptr(unsafe.Pointer(&serial[0])),
			uintptr(unsafe.Pointer(&desc[0])), uintptr(unsafe.Pointer(&hnd)))
		if uint32(r) == ftOK {
			d := string(desc[:bytes.IndexByte(append(desc[:], 0), 0)])
			names = append(names, fmt.Sprintf("%q (VID_PID %04X_%04X%s)", d, id>>16, id&0xFFFF, map[bool]string{true: ", zajęte", false: ""}[flags&1 != 0]))
		}
	}
	return int(n), names
}

type ftDev struct {
	l  *ftdiLib
	h  uintptr
	io *ftIO
}

// ftIO: pamięć, do której pisze biblioteka FTDI. Awaria 3.3.1 (22.12): w trakcie odczytu, po kilku ponownych otwarciach,
// ktoś nadpisał stos programu – podejrzenie: spóźniony zapis biblioteki do bufora sprzed zamknięcia, już oddanego
// i użytego ponownie. Dlatego każde otwarcie ma własną pamięć, której program nigdy nie zwalnia (ftKeep, ok. 4 KB).
type ftIO struct {
	buf [FrameSize]byte
	h   uintptr
	got uint16
}

var (
	ftKeepMu sync.Mutex
	ftKeep   []*ftIO
)

func newFtIO() *ftIO {
	io := &ftIO{}
	ftKeepMu.Lock()
	ftKeep = append(ftKeep, io)
	ftKeepMu.Unlock()
	return io
}

// open: otwarcie FT4222. Najpierw kontrola zależna od systemu (Linux: układ w sysfs i prawo do
// /dev/bus/usb – bez tego libft4222 bywa, że pada w FT_OpenEx), potem właściwe otwarcie.
func (l *ftdiLib) open() (*ftDev, string, string) {
	if code, detail := ftPreOpen(); code != "" {
		return nil, code, detail
	}
	return l.openRaw()
}

func (l *ftdiLib) openRaw() (*ftDev, string, string) {
	io := newFtIO()
	r, _, _ := l.openEx.Call(uintptr(unsafe.Pointer(&ftDesc[0])), ftOpenByDescription, uintptr(unsafe.Pointer(&io.h)))
	h := io.h
	if st := uint32(r); st != ftOK {
		n, names := l.listDevices()
		detail := fmt.Sprintf("FT_OpenEx(\"FT4222 A\") = %d; urządzeń FTDI: %d %s", st, n, strings.Join(names, ", "))
		switch {
		case n == 0:
			return nil, "dev_none", detail
		case st == ftDeviceNotOpened:
			return nil, "dev_busy", detail
		default:
			// Jeśli "FT4222 A" jest na liście, a nie da się otworzyć — prawdopodobnie zajęte.
			for _, s := range names {
				if strings.Contains(s, "FT4222 A") {
					return nil, "dev_busy", detail
				}
			}
			return nil, "dev_none", detail
		}
	}
	d := &ftDev{l, h, io}
	if r, _, _ := l.setTimeouts.Call(h, readTimeoutMs, writeTimeoutMs); uint32(r) != ftOK {
		d.close()
		return nil, "spi_init", fmt.Sprintf("FT_SetTimeouts = %d", uint32(r))
	}
	if r, _, _ := l.setLatency.Call(h, latencyMs); uint32(r) != ftOK {
		d.close()
		return nil, "spi_init", fmt.Sprintf("FT_SetLatencyTimer = %d", uint32(r))
	}
	if r, _, _ := l.spiInit.Call(h, spiIOSingle, clkDiv64, clkIdleHigh, clkLeading, ssoMap); uint32(r) != ftOK {
		d.close()
		return nil, "spi_init", fmt.Sprintf("FT4222_SPIMaster_Init = %d", uint32(r))
	}
	if r, _, _ := l.setClock.Call(h, sysClk24); uint32(r) != ftOK {
		d.close()
		return nil, "spi_init", fmt.Sprintf("FT4222_SetClock = %d", uint32(r))
	}
	return d, "", ""
}

func (d *ftDev) read(buf []byte) (int, uint32) {
	if len(buf) == 0 {
		return 0, ftOK
	}
	d.io.got = 0
	r, _, _ := d.l.spiRead.Call(d.h, uintptr(unsafe.Pointer(&buf[0])), uintptr(uint16(len(buf))),
		uintptr(unsafe.Pointer(&d.io.got)), 0 /* isEndTransaction = false, jak wfview */)
	return min(int(d.io.got), len(buf)), uint32(r)
}

func (d *ftDev) close() {
	if d == nil || d.h == 0 {
		return
	}
	d.l.uninit.Call(d.h)
	d.l.closeH.Call(d.h)
	d.h = 0
}

// ---------- Źródło RADIO ----------

type RadioSource struct{}

func (RadioSource) Name() string { return "radio" }

func sleepOrStop(stop <-chan struct{}, d time.Duration) bool {
	select {
	case <-stop:
		return true
	case <-time.After(d):
		return false
	}
}

func (RadioSource) Run(stop <-chan struct{}, h *Hub) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	for {
		l, err := loadFTDI()
		if err != nil {
			var le libErr
			if errors.As(err, &le) {
				h.SetState("error", le.code, le.detail)
			} else {
				h.SetState("error", "dll_missing", err.Error())
			}
			if sleepOrStop(stop, 3*time.Second) {
				return
			}
			continue
		}
		h.SetLib(l.f4Path + " + " + l.d2xxPath)
		dev, code, detail := l.open()
		if dev == nil {
			h.SetState("error", code, detail)
			if sleepOrStop(stop, 2*time.Second) {
				return
			}
			continue
		}
		h.SetState("wait", "opened", "")
		gone := scopeGuard(func() bool { return readLoop(stop, h, l, &dev) })
		dev.close()
		if !gone {
			return // zatrzymane przez użytkownika
		}
		if sleepOrStop(stop, resyncSettle) {
			return
		}
	}
}

// scopeGuard: błąd programu w odbiorze widma nie wyłącza całego programu (radio, CAT, audio) – wpis do dziennika
// i widmo otwierane od nowa (true).
func scopeGuard(loop func() bool) (again bool) {
	defer func() {
		if e := recover(); e != nil {
			log.Printf("AWARIA odbioru widma: %v – otwieram FT4222 od nowa\n%s", e, debug.Stack())
			again = true
		}
	}()
	return loop()
}

// readLoop: zwraca true, gdy urządzenie trzeba otworzyć od nowa (zniknęło), false przy stop.
func readLoop(stop <-chan struct{}, h *Hub, l *ftdiLib, devp **ftDev) bool {
	buf := (*devp).io.buf[:]
	have := 0
	consecErr, badInRow := 0, 0
	var frames uint64
	lastOK := time.Now()
	opened := time.Now()
	var lag scopeLag
	empty, busy := 0, 0 // puste odczyty i „transfer w toku” od otwarcia (diagnostyka spóźnień)

	reopen := func(why string) bool {
		h.Count("reopen")
		h.SetState("wait", why, "zamykam i ponownie otwieram FT4222")
		(*devp).close()
		if sleepOrStop(stop, resyncSettle) {
			return false
		}
		d, code, detail := l.open()
		if d == nil {
			h.SetState("error", code, detail)
			return false
		}
		*devp = d
		buf = d.io.buf[:] // nowe otwarcie = nowa pamięć (ftIO)
		have, consecErr, badInRow = 0, 0, 0
		lastOK, opened = time.Now(), time.Now()
		empty, busy = 0, 0
		return true
	}

	for {
		select {
		case <-stop:
			return false
		default:
		}
		// Zawieszenie strumienia (np. podczas TX) — MRRC: >2 s bez ramki => ponowne otwarcie.
		if frames > 0 && time.Since(lastOK) > stallTimeout {
			if !reopen("stalled") {
				return !isStopped(stop)
			}
			continue
		}
		if frames == 0 && time.Since(opened) > 5*time.Second {
			h.SetState("error", "no_frames", fmt.Sprintf("FT4222 otwarty, ale brak poprawnych ramek od %s", time.Since(opened).Round(time.Second)))
			if !reopen("no_frames") {
				return !isStopped(stop)
			}
			continue
		}

		n, st := (*devp).read(buf[have:])
		if n > 0 || st != ftOK {
			h.RawRead(st, buf[have:have+n])
		}
		if st == ft4222TransferInProgress {
			busy++
			time.Sleep(2 * time.Millisecond)
			continue
		}
		if st != ftOK {
			h.Count("readerr")
			consecErr++
			if consecErr >= maxConsecutiveReadErrors {
				h.SetState("error", "read_err", fmt.Sprintf("FT4222_SPIMaster_SingleRead = %d (%d razy z rzędu)", st, consecErr))
				return true // otwórz od nowa w pętli zewnętrznej
			}
			time.Sleep(5 * time.Millisecond)
			continue
		}
		consecErr = 0
		if n == 0 {
			empty++
			time.Sleep(2 * time.Millisecond)
			continue
		}
		have += n
		if have < FrameSize {
			h.Count("short")
			continue
		}
		have = 0
		if bytes.HasSuffix(buf, SyncTail) {
			f, err := ParseFrame(buf)
			if err != nil {
				h.Count("sync")
				h.SetState("wait", "bad_frame", err.Error())
				continue
			}
			badInRow = 0
			frames++
			lastOK = time.Now()
			h.Frame(f)
			rs := rigState()
			if d := lag.late(f.VFOA, uint32(rs.FA), rs.Connected && rs.TX == 0 && !rs.RadioTX, time.Now()); d > 0 {
				log.Printf("widmo spóźnione o %.1f s względem CAT – otwieram FT4222 od nowa (puste odczyty %d, transfer w toku %d)", d.Seconds(), empty, busy)
				if !reopen("stalled") {
					return !isStopped(stop)
				}
			}
			continue
		}
		// Utrata synchronizacji: znajdź FF 01 EE 01 (i jego powtórzenia) w tym, co już przyszło;
		// bajty za znacznikiem to początek następnej ramki (jak n1mm-scope-bridge, ale bez
		// czytania po 1 bajcie). Po kilku nieudanych próbach — zamknij/otwórz jak MRRC.
		h.Count("sync")
		badInRow++
		h.SetState("wait", "sync_lost", fmt.Sprintf("ramka bez znacznika końca (%d z rzędu)", badInRow))
		if badInRow >= maxBadFramesBeforeReopen {
			if !reopen("sync_lost") {
				return !isStopped(stop)
			}
			continue
		}
		if i := bytes.Index(buf, SyncTail); i >= 0 { // pierwszy znacznik + pominięcie jego powtórzeń
			rest := buf[i+4:]
			for bytes.HasPrefix(rest, SyncTail) {
				rest = rest[4:]
			}
			have = copy(buf, append([]byte(nil), rest...))
		}
	}
}
