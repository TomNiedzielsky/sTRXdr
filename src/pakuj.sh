#!/bin/sh
# Pakowanie instalatora NSIS sTRXdr-<wersja>-setup.exe (tę nazwę mają strona i latest.json).
# Zawsze kopiuje świeży src/sTRXdr.exe do ../paczka/sTRXdr-inst/ i przerywa,
# gdy wersja (ProductVersion w zasobach exe) ≠ const Version w main.go.
# Na końcu rozpakowuje instalator (7z) i sprawdza wersję exe w środku.
# Tylko instalator: bez PDF, bez pliku sumy kontrolnej.
set -e
cd "$(dirname "$0")"
V=$(sed -n 's/^const Version = "\([0-9A-Za-z.-]*\)".*/\1/p' main.go)
[ -n "$V" ] || { echo "BŁĄD: brak wersji w main.go"; exit 1; }
INST=../paczka/sTRXdr-inst
OUT=../paczka/sTRXdr-$V-setup.exe

# ProductVersion z zasobów VERSIONINFO (UTF-16LE)
exe_ver() {
python3 - "$1" <<'PY'
import sys
d = open(sys.argv[1], 'rb').read()
k = 'ProductVersion'.encode('utf-16le'); i = d.find(k)
if i < 0: sys.exit(0)
j = i + len(k)
while d[j:j+2] == b'\0\0': j += 2
e = j
while d[e:e+2] != b'\0\0': e += 2
print(d[j:e].decode('utf-16le', errors='ignore'))
PY
}
check() {  # $1 plik, $2 opis
  EV=$(exe_ver "$1")
  if [ "$EV" != "$V" ]; then
    echo "BŁĄD: $2 ($1) ma wersję '${EV:-?}', a main.go ma '$V'. Przerwij – przebuduj exe (build.sh)."; exit 1
  fi
  echo "OK: $2 = $EV"
}

[ -f sTRXdr.exe ] || { echo "BŁĄD: brak src/sTRXdr.exe – najpierw zbuduj (build.sh)"; exit 1; }
# exe nie może być starszy niż źródła
NEW=$(find . -type f \( -name '*.go' -o -path './web/*' -o -path './winres/*' \) -newer sTRXdr.exe -not -name '*_test.go' | head -5)
[ -z "$NEW" ] || { echo "BŁĄD: src/sTRXdr.exe jest starszy niż źródła:"; echo "$NEW"; exit 1; }
check sTRXdr.exe "src/sTRXdr.exe"

mkdir -p "$INST"
cp -f sTRXdr.exe "$INST/sTRXdr.exe"
# 3.0.5: licencje zawsze świeże z repozytorium (jedno źródło: ../LICENSE, ../licencje)
cp -f ../LICENSE "$INST/LICENSE"
mkdir -p "$INST/licencje" && cp -f ../licencje/*.txt "$INST/licencje/"
cmp -s sTRXdr.exe "$INST/sTRXdr.exe" || { echo "BŁĄD: kopiowanie do $INST nie powiodło się"; exit 1; }
check "$INST/sTRXdr.exe" "paczka/sTRXdr-inst/sTRXdr.exe"

command -v makensis >/dev/null || { echo "BŁĄD: brak makensis"; exit 1; }
( cd ../instalator && makensis -V2 sTRXdr.nsi )
[ -f "$OUT" ] || { echo "BŁĄD: nie powstał $OUT"; exit 1; }

# weryfikacja zawartości instalatora
if command -v 7z >/dev/null; then
  T=$(mktemp -d)
  7z x -y -o"$T" "$OUT" sTRXdr.exe >/dev/null
  check "$T/sTRXdr.exe" "exe wewnątrz instalatora"
  cmp -s sTRXdr.exe "$T/sTRXdr.exe" || { echo "BŁĄD: exe w instalatorze różni się od src/sTRXdr.exe"; rm -rf "$T"; exit 1; }
  if [ -n "$(find "$T" -iname '*.pdf' -o -iname '*sha256*' -o -iname '*sums*')" ]; then echo "BŁĄD: w instalatorze jest PDF/plik sumy"; rm -rf "$T"; exit 1; fi
  # 3.0.5: licencje programów SDR (GPL/LGPL) muszą być w instalatorze
  for f in SDR-programy.txt GPL-2.0.txt LGPL-2.1.txt; do
    7z l "$OUT" | grep -q "$f" || { echo "BŁĄD: w instalatorze brak licencje/$f"; rm -rf "$T"; exit 1; }
  done
  rm -rf "$T"
else
  echo "UWAGA: brak 7z – nie sprawdzono zawartości instalatora"
fi
echo "OK: $OUT (sTRXdr $V)"
