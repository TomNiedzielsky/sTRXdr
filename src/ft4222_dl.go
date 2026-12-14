// SPDX-License-Identifier: GPL-3.0-only
//go:build (linux || darwin) && cgo

// Ładowanie biblioteki FTDI pod Linuksem i macOS przez dlopen. Linux: libft4222.so (pakiet „libft4222-linux”
// ze strony FTDI, D2XX jest w niej wbudowane). macOS: libft4222.dylib + libftd2xx.dylib (pakiet FTDI dla Mac).
// Odczyt widma (wspólny): ft4222.go. Biblioteki nie dołączamy (licencja FTDI) – użytkownik wskazuje folder
// albo instaluje ją w systemie.
package main

/*
#cgo LDFLAGS: -ldl
#include <dlfcn.h>
#include <stdint.h>
#include <stdlib.h>
typedef uintptr_t (*ftfn8)(uintptr_t, uintptr_t, uintptr_t, uintptr_t, uintptr_t, uintptr_t, uintptr_t, uintptr_t);
static uintptr_t ftcall8(void *f, uintptr_t a0, uintptr_t a1, uintptr_t a2, uintptr_t a3,
                         uintptr_t a4, uintptr_t a5, uintptr_t a6, uintptr_t a7) {
	return ((ftfn8)f)(a0, a1, a2, a3, a4, a5, a6, a7);
}
static void *ftopen(const char *p) { return dlopen(p, RTLD_NOW | RTLD_LOCAL); }
static void *ftopenG(const char *p) { return dlopen(p, RTLD_NOW | RTLD_GLOBAL); } // zależność (libftd2xx.dylib)
static const char *fterr(void) { const char *e = dlerror(); return e ? e : ""; }
*/
import "C"

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"unsafe"
)

// dlProc: funkcja z biblioteki ładowanej przez dlopen. Wszystkie argumenty funkcji FTDI to liczby
// całkowite albo wskaźniki (ABI x86-64: rejestry/stos po 8 B), wynik czytamy jako uint32.
type dlProc struct {
	name string
	f    unsafe.Pointer
}

type ftProc = *dlProc

// Call: jak syscall.Proc.Call (do 8 argumentów).
//
//go:uintptrescapes
func (p *dlProc) Call(a ...uintptr) (uintptr, uintptr, error) {
	var x [8]uintptr
	copy(x[:], a)
	r := C.ftcall8(p.f, C.uintptr_t(x[0]), C.uintptr_t(x[1]), C.uintptr_t(x[2]), C.uintptr_t(x[3]),
		C.uintptr_t(x[4]), C.uintptr_t(x[5]), C.uintptr_t(x[6]), C.uintptr_t(x[7]))
	return uintptr(r), 0, nil
}

// ftLibExt: rozszerzenie biblioteki dzielonej w tym systemie; ftSoName: nazwa po „Wskaż folder”.
func ftLibExt() string {
	if runtime.GOOS == "darwin" {
		return ".dylib"
	}
	return ".so"
}

func ftSoName() string { return "libft4222" + ftLibExt() }

// ftLibMatch: libft4222.so.1.4.4.x (Linux) albo libft4222.1.4.4.x.dylib (macOS) – nazwa małymi literami.
func ftLibMatch(prefix string) func(string) bool {
	return func(n string) bool { return strings.HasPrefix(n, prefix) && strings.Contains(n, ftLibExt()) }
}

// ftdiSearchRoots: folder programu; Linux: folder pliku AppImage; macOS: folder, w którym leży sTRXdr.app.
func ftdiSearchRoots() []string {
	r := []string{exeDir()}
	if ai := os.Getenv("APPIMAGE"); ai != "" {
		r = append(r, filepath.Dir(ai))
	}
	if runtime.GOOS == "darwin" { // …/sTRXdr.app/Contents/MacOS → folder z aplikacją
		r = append(r, filepath.Dir(filepath.Dir(filepath.Dir(exeDir()))))
	}
	return r
}

func loadFTDI() (*ftdiLib, error) {
	if loadedLib != nil {
		return loadedLib, nil
	}
	so := ftSoName()
	l := &ftdiLib{d2xxPath: "wbudowane w " + so}
	if runtime.GOOS == "darwin" { // libft4222.dylib wymaga libftd2xx.dylib – ładujemy ją najpierw (brak = błąd dopiero przy libft4222)
		l.d2xxPath = "libftd2xx.dylib"
		if p := findLocalLib("libftd2xx.dylib", ftLibMatch("libftd2xx")); p != "" {
			cs := C.CString(p)
			C.ftopenG(cs)
			C.free(unsafe.Pointer(cs))
		}
	}
	var cands []string
	if p := findLocalLib(so, ftLibMatch("libft4222")); p != "" {
		cands = append(cands, p)
	}
	cands = append(cands, so, "/usr/local/lib/"+so, "/usr/lib/"+so) // instalacja systemowa (install.sh FTDI)
	var h unsafe.Pointer
	var errs []string
	for _, c := range cands {
		cs := C.CString(c)
		h = C.ftopen(cs)
		C.free(unsafe.Pointer(cs))
		if h != nil {
			l.f4Path = c
			break
		}
		errs = append(errs, C.GoString(C.fterr()))
	}
	if h == nil {
		detail := strings.Join(errs, "; ")
		if strings.Contains(detail, "wrong ELF class") || strings.Contains(detail, "incompatible architecture") {
			return nil, libErr{"dll_32bit", detail}
		}
		if runtime.GOOS == "darwin" {
			return nil, libErr{"mac_lib", detail}
		}
		return nil, libErr{"lin_lib", detail}
	}
	pd, pf := l.procs()
	for _, x := range append(pd, pf...) {
		cs := C.CString(x.n)
		f := C.dlsym(h, cs)
		C.free(unsafe.Pointer(cs))
		if f == nil {
			return nil, libErr{"dll_bad", fmt.Sprintf("%s: brak funkcji %s", l.f4Path, x.n)}
		}
		*x.p = &dlProc{x.n, f}
	}
	loadedLib = l
	return l, nil
}
