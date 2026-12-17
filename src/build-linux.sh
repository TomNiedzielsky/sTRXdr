#!/bin/sh
# Budowanie wersji Linux x86_64: testy, binarka (cgo – moduł FT8, ft8_lib) i JEDEN plik AppImage
# ../paczka/linux/sTRXdr-<wersja>-x86_64.AppImage (ikona + plik .desktop). Bez Raspberry Pi.
# Wersja: jedno źródło (const Version w main.go); LABEL=… zmienia tylko nazwę pliku (np. wersja testowa).
# Wymaga: gcc, curl (narzędzia AppImage pobierane raz do ../linux-work/tools). Bez FUSE (extract-and-run).
# Biblioteki FTDI (libft4222.so) NIE trafiają do AppImage – licencja FTDI; użytkownik wskazuje je w programie.
set -e
cd "$(dirname "$0")"
V=$(sed -n 's/^const Version = "\([0-9A-Za-z.-]*\)".*/\1/p' main.go)
[ -n "$V" ] || { echo "brak wersji w main.go"; exit 1; }
LABEL=${LABEL:-$V}
OUT=../paczka/linux
APPDIR=$OUT/AppDir
TOOLS=${APPIMAGE_TOOLS:-../linux-work/tools}
AIT=$TOOLS/appimagetool-x86_64.AppImage
RT=$TOOLS/runtime-x86_64
mkdir -p "$TOOLS" "$OUT"
[ -x "$AIT" ] || { curl -fsSL -o "$AIT" https://github.com/AppImage/appimagetool/releases/download/continuous/appimagetool-x86_64.AppImage; chmod +x "$AIT"; }
[ -s "$RT" ] || curl -fsSL -o "$RT" https://github.com/AppImage/type2-runtime/releases/download/continuous/runtime-x86_64

[ "$SKIP_TESTS" = 1 ] || CGO_ENABLED=1 go test ./...
BD=$(date -u '+%Y-%m-%d %H:%M UTC')
rm -rf "$APPDIR"
mkdir -p "$APPDIR/usr/bin" "$APPDIR/usr/share/applications" "$APPDIR/usr/share/icons/hicolor/256x256/apps" "$APPDIR/usr/share/doc/sTRXdr"
CGO_ENABLED=1 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags "-X 'main.BuildDate=$BD'" -o "$APPDIR/usr/bin/sTRXdr" .
cp winres/icon-256.png "$APPDIR/usr/share/icons/hicolor/256x256/apps/strxdr.png"
cp winres/icon-256.png "$APPDIR/strxdr.png"
cp linux/sTRXdr.desktop "$APPDIR/sTRXdr.desktop"
cp linux/sTRXdr.desktop "$APPDIR/usr/share/applications/sTRXdr.desktop"
cp linux/AppRun "$APPDIR/AppRun"
chmod +x "$APPDIR/AppRun"
cp ../LICENSE "$APPDIR/usr/share/doc/sTRXdr/"
cp -r ../licencje "$APPDIR/usr/share/doc/sTRXdr/"
cp linux/99-strxdr.rules "$APPDIR/usr/share/doc/sTRXdr/"
cp PRZECZYTAJ-READ-ME.txt "$APPDIR/usr/share/doc/sTRXdr/" # 3.0.3: emisje cyfrowe, nadzór operatora
# glibc: binarka wymaga wersji z hosta budowania – wypisz najwyższą (zgodność dystrybucji)
GL=$(objdump -T "$APPDIR/usr/bin/sTRXdr" 2>/dev/null | grep -o 'GLIBC_[0-9.]*' | sort -t. -k2,2n -k3,3n -u | tail -1)
AI=$OUT/sTRXdr-$LABEL-x86_64.AppImage
rm -f "$AI"
ARCH=x86_64 "$AIT" --appimage-extract-and-run --no-appstream --runtime-file "$RT" "$APPDIR" "$AI" >/dev/null
[ -s "$AI" ] || { echo "BŁĄD: nie powstał $AI"; exit 1; }
# kontrola: wersja binarki w AppImage = main.go
T=$(mktemp -d)
( cd "$T" && "$OLDPWD/$AI" --appimage-extract usr/bin/sTRXdr >/dev/null )
grep -aq "$V" "$T/squashfs-root/usr/bin/sTRXdr" || { echo "BŁĄD: w AppImage nie ma wersji $V"; rm -rf "$T"; exit 1; }
rm -rf "$T"
echo "OK: $AI ($(du -h "$AI" | cut -f1), program $V, $BD, wymaga $GL)"
