#!/bin/sh
# Budowanie wersji macOS (beta): jedna binarka uniwersalna (Intel x86_64 + Apple M arm64) w sTRXdr.app
# → ../paczka/macos/sTRXdr-<wersja>-macOS-beta.zip. Budowa krzyżowa na Linuksie, bez Maca i bez Xcode:
#   - cgo (moduł FT8, dlopen FTDI): zig cc jako kompilator C i konsolidator (zig pobierany raz do ../mac-work/tools),
#   - frameworki, których wymaga Go (CoreFoundation, Security, libresolv): tylko pliki .tbd z listą symboli, zrobione
#     z dyrektyw cgo_import_dynamic w źródłach Go – kodu Apple nie ma w budowie (na Macu działają prawdziwe),
#   - porty szeregowe na macOS: ioreg + glob /dev/cu.* (portenum_darwin.go) – bez IOKit/cgo,
#   - lipo/ikona/zip/kontrola: mac/mactool.py (Python 3).
# Wersja: jedno źródło (const Version w main.go); LABEL=… zmienia tylko nazwę pliku. Aplikacja NIE jest podpisana
# certyfikatem Apple – cały pakiet ma podpis ad hoc (rcodesign, niżej); pierwsze uruchomienie: patrz instrukcja.
set -e
cd "$(dirname "$0")"
V=$(sed -n 's/^const Version = "\([0-9A-Za-z.-]*\)".*/\1/p' main.go)
[ -n "$V" ] || { echo "brak wersji w main.go"; exit 1; }
VN=$(echo "$V" | sed 's/[^0-9.].*//')
LABEL=${LABEL:-$V}
OUT=../paczka/macos
WORK=${MAC_WORK:-../mac-work}
ZIGV=0.17.1
ZIGSHA=3581863e3cbcfd0fce0efc682ce7e9e93da96668a977791d356a26d2a7e9b17a
ZIG=${ZIG:-$WORK/tools/zig-x86_64-linux-$ZIGV/zig}
MT="python3 mac/mactool.py"
MINOS=13.0   # najstarszy macOS, który obsługuje bieżące Go

if [ ! -x "$ZIG" ]; then
	mkdir -p "$WORK/tools"
	curl -fsSL -o "$WORK/tools/zig.tar.xz" "https://ziglang.org/download/$ZIGV/zig-x86_64-linux-$ZIGV.tar.xz"
	echo "$ZIGSHA  $WORK/tools/zig.tar.xz" | sha256sum -c - >/dev/null || { echo "BŁĄD: suma zig"; exit 1; }
	python3 -c "import tarfile,sys;tarfile.open(sys.argv[1]).extractall(sys.argv[2])" "$WORK/tools/zig.tar.xz" "$WORK/tools"
	rm -f "$WORK/tools/zig.tar.xz"
fi
[ "$SKIP_TESTS" = 1 ] || CGO_ENABLED=1 go test ./...

# kikuty bibliotek systemowych (.tbd): nazwy symboli z //go:cgo_import_dynamic w bibliotece standardowej Go
STUB=$WORK/stub; rm -rf "$STUB"; mkdir -p "$STUB"
GR=$(go env GOROOT)
mktbd() { # ścieżka-biblioteki plik-wyjściowy
	syms=$(grep -rh "cgo_import_dynamic.*\"$1\"" "$GR/src/crypto/x509/internal/macos" "$GR/src/internal/syscall/unix" | awk '{print "_"$3}' | sort -u | paste -sd, - | sed 's/,/, /g')
	[ -n "$syms" ] || { echo "BŁĄD: Go nie importuje $1 – zmiana w Go, popraw build-mac.sh"; exit 1; }
	mkdir -p "$(dirname "$2")"
	printf -- "--- !tapi-tbd\ntbd-version: 4\ntargets: [ x86_64-macos, arm64-macos ]\ninstall-name: '%s'\ncurrent-version: 1\nexports:\n  - targets: [ x86_64-macos, arm64-macos ]\n    symbols: [ %s ]\n...\n" "$1" "$syms" > "$2"
}
for fw in CoreFoundation Security; do mktbd "/System/Library/Frameworks/$fw.framework/Versions/A/$fw" "$STUB/$fw.framework/$fw.tbd"; done
mktbd /usr/lib/libresolv.9.dylib "$STUB/libresolv.tbd"

# zig cc jako CC dla obu architektur
mkdir -p "$WORK/cc"
for t in arm64:aarch64 amd64:x86_64; do
	printf '#!/bin/sh\nexec "%s" cc -target %s-macos.%s "$@"\n' "$(cd "$(dirname "$ZIG")" && pwd)/zig" "${t#*:}" "$MINOS" > "$WORK/cc/zcc-${t%%:*}"
	chmod +x "$WORK/cc/zcc-${t%%:*}"
done

BD=$(date -u '+%Y-%m-%d %H:%M UTC')
T=$(mktemp -d)
for a in arm64 amd64; do
	CGO_ENABLED=1 GOOS=darwin GOARCH=$a CC="$(cd "$WORK/cc" && pwd)/zcc-$a" CGO_LDFLAGS="-F$(cd "$STUB" && pwd) -L$(cd "$STUB" && pwd)" \
		go build -trimpath -ldflags "-s -w -X 'main.BuildDate=$BD'" -o "$T/sTRXdr-$a" .
done

APP=$OUT/sTRXdr.app
rm -rf "$APP"; mkdir -p "$APP/Contents/MacOS" "$APP/Contents/Resources"
$MT lipo "$APP/Contents/MacOS/sTRXdr" "$T/sTRXdr-arm64" "$T/sTRXdr-amd64"
sed "s/@VN@/$VN/g" mac/Info.plist.in > "$APP/Contents/Info.plist"
$MT icns "$APP/Contents/Resources/sTRXdr.icns" winres/icon-256.png
cp ../LICENSE "$APP/Contents/Resources/"
cp -r ../licencje "$APP/Contents/Resources/"
cp PRZECZYTAJ-READ-ME.txt "$APP/Contents/Resources/" # 3.0.3: emisje cyfrowe, nadzór operatora
printf 'APPL????' > "$APP/Contents/PkgInfo"
# 3.0.5: podpis ad hoc CAŁEGO pakietu (identyfikator pl.sq9tn.strxdr, Info.plist związany z podpisem). Bez tego macOS
# (TCC) zamykał Chrome przy mikrofonie – zgłoszenie SQ7OTH, sprawdzone u niego na Macu: opis mikrofonu w Info.plist
# + „codesign --force --deep --sign -”. rcodesign robi to samo na Linuksie (cargo install apple-codesign --bin rcodesign).
RCS=${RCODESIGN:-rcodesign}
command -v "$RCS" >/dev/null || { echo "BŁĄD: brak rcodesign (cargo install apple-codesign --bin rcodesign)"; exit 1; }
"$RCS" sign "$APP" > "$T/sign.txt" 2>&1 || { cat "$T/sign.txt"; echo "BŁĄD: podpis pakietu"; exit 1; }
"$RCS" print-signature-info "$APP/Contents/MacOS/sTRXdr" > "$T/sig.txt" 2>&1
[ "$(grep -c 'identifier: pl.sq9tn.strxdr' "$T/sig.txt")" -ge 2 ] && [ "$(grep -c "'Info (1): " "$T/sig.txt")" -ge 2 ] \
	|| { cat "$T/sig.txt"; echo "BŁĄD: podpis bez identyfikatora pl.sq9tn.strxdr albo bez Info.plist"; exit 1; }

# kontrola: dwie architektury, wersja w binarce, podpis arm64, wymagane biblioteki
$MT info "$APP/Contents/MacOS/sTRXdr" "$V" | tee "$T/info.txt"
grep -q 'arch=arm64.*podpis=tak' "$T/info.txt" && grep -q 'arch=x86_64' "$T/info.txt" || { echo "BŁĄD: brak architektury albo podpisu arm64"; exit 1; }
grep -q "ciąg '$V': [1-9]" "$T/info.txt" || { echo "BŁĄD: w binarce nie ma wersji $V"; exit 1; }
ZIP=$OUT/sTRXdr-$LABEL-macOS-beta.zip
rm -f "$ZIP"; $MT zip "$ZIP" "$APP"
rm -rf "$T" ./-.o   # -.o: śmieć po sondzie cgo (zig cc -o -)
echo "OK: $ZIP ($(du -h "$ZIP" | cut -f1), program $V, $BD)"
