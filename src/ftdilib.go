// SPDX-License-Identifier: GPL-3.0-only
package main

// 2.0.0 (PLAN-V2 krok 3): biblioteki FTDI dla widma FT-710 – użytkownik wskazuje JEDEN folder (np. rozpakowany
// LibFT4222-v1.4.8), przeglądarka wybiera z niego LibFT4222-64.dll i ftd2xx.dll (amd64), program sprawdza
// (PE 64-bit, wydawca FTDI w zasobach wersji) i kopiuje do %APPDATA%\sTRXdr\lib; ładowanie pełną ścieżką, ftd2xx najpierw.
// Linux: z rozpakowanego „libft4222-linux-…” przeglądarka wybiera build-x86_64/libft4222.so.<wersja>,
// program sprawdza (ELF 64-bit x86-64 z funkcjami FT4222) i kopiuje jako ~/.config/sTRXdr/lib/libft4222.so.
// macOS: z paczki FTDI dla Mac przeglądarka wybiera libft4222.*.dylib i libftd2xx.*.dylib (Mach-O 64-bit, thin lub fat),
// zapis jako ~/Library/Application Support/sTRXdr/lib/libft4222.dylib i libftd2xx.dylib.
// Bibliotek FTDI nie dołączamy (licencja zamknięta).

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf16"
)

func ftdiLibDir() string { return filepath.Join(dataDir(), "lib") }

var ftdiNames = map[string]string{"libft4222-64.dll": "LibFT4222-64.dll", "ftd2xx.dll": "ftd2xx.dll", "ftd2xx64.dll": "ftd2xx.dll"}

// ftdiName: nazwa zapisu dla przesłanego pliku ("" = nieobsługiwany); libft4222.so.1.4.4.232 → libft4222.so.
func ftdiName(n string) string {
	n = strings.ToLower(filepath.Base(n))
	switch {
	case strings.HasPrefix(n, "libft4222.so"):
		return "libft4222.so"
	case strings.HasPrefix(n, "libft4222.") && strings.HasSuffix(n, ".dylib"):
		return "libft4222.dylib"
	case strings.HasPrefix(n, "libftd2xx.") && strings.HasSuffix(n, ".dylib"):
		return "libftd2xx.dylib"
	}
	return ftdiNames[n]
}

// checkFTDILib: Windows – DLL (PE), Linux – biblioteka .so (ELF), macOS – .dylib (Mach-O).
func checkFTDILib(name string, b []byte) error {
	switch {
	case strings.HasSuffix(name, ".so"):
		return checkFTDISO(b)
	case strings.HasSuffix(name, ".dylib"):
		return checkFTDIDylib(name, b)
	}
	return checkFTDIDLL(b)
}

// checkFTDIDylib: Mach-O 64-bit (x86_64 / arm64, thin albo fat) z funkcją właściwą dla biblioteki:
// libft4222 → FT4222_SPIMaster_Init, libftd2xx → FT_OpenEx.
func checkFTDIDylib(name string, b []byte) error {
	if len(b) < 32 {
		return errors.New("to nie jest biblioteka macOS (.dylib)")
	}
	switch magic := binary.BigEndian.Uint32(b); magic {
	case 0xcffaedfe: // thin 64-bit, little-endian
		if cpu := binary.LittleEndian.Uint32(b[4:]); cpu != 0x01000007 && cpu != 0x0100000c {
			return errors.New("potrzebna wersja 64-bitowa (x86_64 lub arm64)")
		}
	case 0xcafebabe: // fat: liczba architektur < 20 (inaczej to klasa Javy)
		if binary.BigEndian.Uint32(b[4:]) > 20 {
			return errors.New("to nie jest biblioteka macOS (.dylib)")
		}
	default:
		return errors.New("to nie jest biblioteka macOS (.dylib)")
	}
	fn := "FT4222_SPIMaster_Init"
	if name == "libftd2xx.dylib" {
		fn = "FT_OpenEx"
	}
	if !bytes.Contains(b, []byte(fn)) {
		return errors.New("plik nie jest właściwą biblioteką FTDI (brak " + fn + ")")
	}
	return nil
}

// checkFTDISO: biblioteka Linux ELF64 x86-64 z funkcjami FT4222 i wbudowanym D2XX.
func checkFTDISO(b []byte) error {
	if len(b) < 64 || string(b[:4]) != "ELF" {
		return errors.New("to nie jest biblioteka Linux (.so)")
	}
	if b[4] != 2 || binary.LittleEndian.Uint16(b[18:]) != 0x3e {
		return errors.New("potrzebna wersja 64-bitowa x86_64 (build-x86_64)")
	}
	for _, f := range []string{"FT4222_SPIMaster_Init", "FT_OpenEx"} {
		if !bytes.Contains(b, []byte(f)) {
			return errors.New("plik nie jest biblioteką LibFT4222 (brak " + f + ")")
		}
	}
	return nil
}

func utf16le(s string) []byte {
	u := utf16.Encode([]rune(s))
	b := make([]byte, 2*len(u))
	for i, v := range u {
		binary.LittleEndian.PutUint16(b[2*i:], v)
	}
	return b
}

// checkFTDIDLL: biblioteka Windows x64 (PE32+, AMD64) z zasobem wersji FTDI („Future Technology Devices”).
func checkFTDIDLL(b []byte) error {
	if len(b) < 0x200 || b[0] != 'M' || b[1] != 'Z' {
		return errors.New("to nie jest biblioteka Windows (DLL)")
	}
	off := int(binary.LittleEndian.Uint32(b[0x3c:]))
	if off <= 0 || off+26 > len(b) || string(b[off:off+4]) != "PE\x00\x00" {
		return errors.New("uszkodzony plik DLL")
	}
	if m := binary.LittleEndian.Uint16(b[off+4:]); m != 0x8664 {
		return errors.New("to wersja 32-bitowa (i386) – potrzebna 64-bitowa (amd64)")
	}
	if !bytes.Contains(b, utf16le("Future Technology Devices")) && !bytes.Contains(b, []byte("Future Technology Devices")) {
		return errors.New("plik nie pochodzi od FTDI")
	}
	return nil
}

// handleFTDILib: POST /api/ftdilib?name=LibFT4222-64.dll – zapis sprawdzonej biblioteki (tylko z komputera).
func handleFTDILib(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost || !isLocalReq(r) {
		http.Error(w, "tylko z komputera (POST)", http.StatusForbidden)
		return
	}
	name := ftdiName(r.URL.Query().Get("name"))
	if name == "" {
		http.Error(w, "nieobsługiwana nazwa pliku", http.StatusBadRequest)
		return
	}
	b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 16<<20))
	if err != nil {
		http.Error(w, "plik za duży", http.StatusBadRequest)
		return
	}
	if err := checkFTDILib(name, b); err != nil {
		http.Error(w, name+": "+err.Error(), http.StatusBadRequest)
		return
	}
	os.MkdirAll(ftdiLibDir(), 0o755)
	if err := os.WriteFile(filepath.Join(ftdiLibDir(), name), b, 0o644); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	io.WriteString(w, "ok")
}
