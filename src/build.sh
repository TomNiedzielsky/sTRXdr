#!/bin/sh
# Budowanie: testy + exe dla Windows 10/11 (64-bit) + AppImage dla Linuksa x86_64 (build-linux.sh) + sTRXdr.app dla macOS (build-mac.sh, zig). Wymaga cgo (moduł FT8, ft8_lib) i mingw-w64.
# Linux: apt install gcc-mingw-w64-x86-64 ; zasoby (ikona, wersja, manifest): winres/sTRXdr.rc
set -e
cd "$(dirname "$0")"
# wersja: jedno źródło (main.go) → zasoby exe, instalator, pakowanie
V=$(sed -n 's/^const Version = "\([0-9A-Za-z.-]*\)".*/\1/p' main.go)
[ -n "$V" ] || { echo "brak wersji w main.go"; exit 1; }
VN=$(echo "$V" | sed 's/[^0-9.].*//')   # część liczbowa (1.0.0-beta → 1.0.0) do pól numerycznych
VC=$(echo "$VN" | tr . ,)
sed -i -E "s/^(FILEVERSION|PRODUCTVERSION) .*/\1 $VC,0/; s/(\"(File|Product)Version\", \")[0-9A-Za-z.-]+/\1$V/" winres/sTRXdr.rc
# manifest: wersja assemblyIdentity (cztery części, tylko cyfry)
sed -i -E "s/(name=\"SQ9TN.sTRXdr\" version=\")[0-9.]+/\1$VN.0/" winres/sTRXdr.manifest
NSI=../instalator/sTRXdr.nsi
[ -f "$NSI" ] && sed -i -E "s/^!define VER \"[0-9A-Za-z.-]+\"/!define VER \"$V\"/; s/^VIProductVersion \"[0-9.]+\"/VIProductVersion \"$VN.0\"/" "$NSI"
# testy po przepisaniu wersji (TestVersionSingleSource sprawdza rc/nsi)
CGO_ENABLED=1 go test ./...
BD=$(date -u '+%Y-%m-%d %H:%M UTC')
# Zasoby Windows: ikona, pełny VersionInfo (CompanyName SQ9TN, ProductName, FileDescription,
# OriginalFilename, …) i manifest asInvoker – windres z winres/sTRXdr.rc.
# Bez UPX. Bez obcinania tablicy symboli (strip), bo w niepodpisanym exe Go bywa to heurystyką AV.
# -H windowsgui zostaje (okno bez konsoli; innej ścieżki bez okna konsoli nie stosujemy).
x86_64-w64-mingw32-windres -O coff -o rsrc_windows_amd64.syso winres/sTRXdr.rc
CGO_ENABLED=1 GOOS=windows GOARCH=amd64 CC=x86_64-w64-mingw32-gcc \
  go build -trimpath -ldflags "-H windowsgui -extldflags=-static -X 'main.BuildDate=$BD'" -o sTRXdr.exe .
echo "OK: sTRXdr.exe $V ($BD)"
# Instalator: świeży exe → ../paczka/sTRXdr-inst/, kontrola wersji, makensis, kontrola exe w instalatorze.
./pakuj.sh
# Linux: ta sama wersja, jeden plik AppImage (testy już przeszły wyżej). Zasada: każda budowa = Windows + Linux.
SKIP_TESTS=1 ./build-linux.sh # 3.2.0: bez „-beta” w nazwie pliku
# macOS: jedna aplikacja uniwersalna Intel + Apple M w zip (zig cc, bez Maca) – patrz build-mac.sh.
SKIP_TESTS=1 ./build-mac.sh
