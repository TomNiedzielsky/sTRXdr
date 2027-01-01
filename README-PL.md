# sTRXdr

**Panel sterowania transceiverami krótkofalarskimi: CAT / CI-V po USB, audio z karty USB, duże widmo z wodospadem i Peak Hold, wirtualne pokrętło VFO, emisje cyfrowe i praca zdalna z telefonu.**

Wersja 3.7.0 · autor: Tomasz Niedzielski, SQ9TN · licencja GPL-3.0-only

**Gotowe programy i instrukcje (PL / EN) do pobrania: <https://strxdr.netlify.app>**

## Czym jest sTRXdr

sTRXdr to jeden program uruchamiany na komputerze przy transceiverze. Otwiera się we własnym oknie Chrome / Chromium / Edge / Brave (tryb `--app`, bez pasków przeglądarki) i rozmawia z transceiverem przez kabel USB. Interfejs jest domyślnie ciemny, ma motyw jasny i 9 języków (PL, EN, DE, AR, RU, IT, FR, ES, PT).

- Duże **widmo i wodospad** z Peak Hold i paletami kolorów, także jako **widmo 3D** (z transceivera, z odbiornika RTL-SDR / SDRplay albo przemiatanie S-metrem).
- Pełne sterowanie **CAT / CI-V**: VFO A/B, pasma, emisje, filtry, funkcje odbiornika i nadajnika, pamięci, kopie ustawień transceivera.
- **Audio** z karty USB z DSP (sieć neuronowa do redukcji szumu, NB, notch, equalizer, bramka VAD), nagrywanie, opcjonalny tłumacz mowy.
- **Nadawanie z mikrofonu komputera** z zabezpieczeniami: PTT tylko przy przytrzymaniu, watchdog, limit czasu TX i ochrona SWR.
- Moduły: **CW** (keyer, dekoder, czat), **FT8** i **FT4** z automatem QSO, **PSK31**, **RTTY**, **SSTV**, **FM 10 m**, **Winlink** (Pat + ardopcf), klaster DX z powiadomieniami o szukanych znakach i brakujących krajach DXCC, trójwymiarowa kula DX z doradcą pasm, raporty „kto mnie słyszy” (PSK Reporter, RBN), mapa DX, log z zawodami, ADIF / Cabrillo, QRZ / HamQTH oraz wysyłanie do QRZ Logbook i pobieranie z niego.
- **Serwer CAT** dla innych programów (WSJT-X, JTDX, Log4OM), profile kilku radiostacji i rotor anteny przez `rotctld` (jeszcze nie sprawdzony na prawdziwym rotorze).
- **Praca zdalna**: program na komputerze przy transceiverze jest serwerem; klientem jest drugi komputer albo telefon (przeglądarka lub aplikacja) przez Tailscale lub sieć domową, z PIN-em i osobnymi zgodami na nadawanie.

## Obsługiwane transceivery

| Transceiver | Stan |
|---|---|
| Yaesu FT-710 (także widmo przez FT4222) | obsługiwany |
| Yaesu FTDX101D (MAIN/SUB, VC Tune) | obsługiwany; widmo przez małą płytkę w gnieździe ACC albo z SDR |
| Icom IC-7300 | obsługiwany |
| Yaesu FTDX10, Yaesu FTDX3000, Yaesu FT-891, Icom IC-7300MK2, Icom IC-7610 | obsługiwane (oficjalne instrukcje CAT / CI-V); FTDX10: widmo przez małą płytkę w gnieździe ACC albo z SDR |
| Inne transceivery przez Hamlib (`rigctld`) | częstotliwość, emisja, PTT, moc, S-metr i mierniki nadawania oraz przyciski, które dane radio zna (NB, DNR, AMP, ATT, AGC, SPLIT); bez widma z radia |

Używamy wyłącznie komend z oficjalnych instrukcji CAT / CI-V producentów.

## Platformy

| Platforma | Stan | Uwagi |
|---|---|---|
| Windows 10 / 11 (64-bit) | wydanie | instalator `sTRXdr-<wersja>-setup.exe` |
| Linux x86_64 | obsługiwane | jeden plik AppImage, glibc 2.34+ |
| macOS 13+ (Intel i Apple M) | obsługiwane | `sTRXdr.app` w zip, bez płatnego podpisu Apple Developer ID; autor nie ma Maca, więc prosi o informacje, jak działa |
| Telefon z Androidem | wydanie | panel w WebView, odsłuch w tle, PTT pod przyciskiem głośności, Android Auto (aplikacja multimedialna, bez nadawania) |
| Zegarek Wear OS | wydanie | koronka / bezel jako pokrętło VFO, S-metr, PTT przytrzymaniem; działa przez aplikację na telefonie |

Gotowe pliki są na <https://strxdr.netlify.app>. To repozytorium zawiera tylko kod źródłowy.

## Układ repozytorium

```
src/          program w Go, interfejs (src/web), skrypty budowy (build.sh, build-linux.sh, build-mac.sh, pakuj.sh)
android/      aplikacja na telefon, Android Auto i Wear OS (Gradle, Kotlin)
instalator/   skrypt NSIS instalatora dla Windows
mac-work/     notatki o wydaniu na macOS
docs/         źródła instrukcji obsługi (Markdown, PL i EN; PDF-y są na stronie)
licencje/     teksty licencji składników;  THIRD-PARTY.md to zestawienie
```

## Budowanie

Wszystkie skrypty uruchamia się z folderu `src/`. Program jest napisany w Go (wersja w `src/go.mod`) i wymaga cgo (moduł FT8 ma kod w C).

- **Testy:** `cd src && CGO_ENABLED=1 go test ./...`
- **Windows** (budowa krzyżowa na Linuksie; potrzebne `gcc-mingw-w64-x86-64`, `makensis`, `7z`): `./build.sh` buduje `sTRXdr.exe`, instalator NSIS w `../paczka/`, AppImage dla Linuksa i zip dla macOS oraz sprawdza wersję wewnątrz każdego z nich.
- **Linux AppImage:** `./build-linux.sh` (potrzebne gcc i curl; `LABEL=X.Y.Z` zmienia tylko nazwę pliku).
- **macOS:** `./build-mac.sh` buduje na Linuksie uniwersalną (Intel + Apple M) aplikację `sTRXdr.app` przez `zig cc` (zig pobiera się raz do `../mac-work/tools`; nie trzeba Maca ani Xcode).
- **Android:** `cd android` i `./gradlew :app:assembleRelease :wear:assembleRelease` (plik jar Gradle Wrapper jest w repozytorium). Podpis wydania czyta `../android-keys/keystore.properties` (`storeFile`, `storePassword`, `keyAlias`, `keyPassword`). Tego pliku i klucza **nie ma** w repozytorium; bez nich powstają niepodpisane pliki APK.

Numer wersji jest zapisany w jednym miejscu — `const Version` w `src/main.go`; skrypty budowy przepisują go do zasobów Windows, instalatora i nazw plików.

## Składniki zewnętrzne i biblioteki FTDI

Patrz [THIRD-PARTY.md](THIRD-PARTY.md). Bibliotek FTDI (`ftd2xx`, `LibFT4222`) **nie rozpowszechniamy** razem z sTRXdr; każdy użytkownik pobiera je ze strony FTDI i wskazuje programowi (patrz [FTDI-LICENCJA.txt](FTDI-LICENCJA.txt)).

## Prywatność

Od 3.0.5 program raz na dobę wysyła anonimowe statystyki (losowy numer instalacji, wersja, system, model radia, znacznik awarii; strona dopisuje kod kraju, adres IP nie jest zapisywany). Bez znaku, lokatora, logu i innych danych osobowych. Domyślnie włączone; wyłączenie w Ustawienia → Wersja (szczegóły: `docs/INSTRUKCJA-PL.md`, rozdział 3.2). Od 3.3.0 liczone jest też kliknięcie w link z kawą (samo kliknięcie i miejsce, ten sam wyłącznik). W nowszych wersjach liczone jest też sprawdzenie i instalacja wersji z poprawkami (krok i numer wersji, ten sam wyłącznik). Od 3.5.0 przy odinstalowaniu w Windows można dobrowolnie podać powód (wysyłany tylko powód i wersja). Strona liczy wejścia, kliknięcia „Pobierz” i w kawę bez ciasteczek.

## Licencja

sTRXdr jest wolnym oprogramowaniem na licencji **GNU General Public License v3.0 only** — patrz [LICENSE](LICENSE). Program działa bez żadnej gwarancji. Za nadawanie odpowiadasz Ty: sprawdź antenę i SWR oraz ustaw w transceiverze timer TOT.

Wersja angielska tego pliku: [README.md](README.md).

---

<a href="https://www.qrz.com/db/SQ9TN">powered by <b>SQ9TN</b></a> — https://www.qrz.com/db/SQ9TN
