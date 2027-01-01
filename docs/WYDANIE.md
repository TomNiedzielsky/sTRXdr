# Lista kontrolna wydania sTRXdr

Dla Claude: kolejne kroki wydania nowej wersji (od 3.0.5). Budowa tylko na „budujemy”, publikacja tylko po „OK” Tomka.

## 1. Przed budową
- [ ] **Zapytać Tomka o kawy** (jego prośba 24.12.2026): kto nowy i jak podpisać. Dopisać w `src/web/supporters.js` i na stronie PRZED budową.
- [ ] Numer wersji tylko w `const Version` (`src/main.go`).
- [ ] Publicznie tylko X.Y.0 (wyjątek: krytyczna poprawka X.Y.Z); X.Y.Z to wersje testowe – bez publikacji.
      Na stronie numer krótki („3.1”), w programie i nazwach plików pełny (`3.1.0`).
- [ ] Pełne testy: `cd src && CGO_ENABLED=1 go test ./...` oraz `-race`; `node --test netlify/lib/*.test.mts`.
- [ ] **Nowe wyprawy DX (prośba Tomka 30.12.2026, przy każdej wersji):** pobrać świeżą tabelę z CQRLOG (`git clone --depth 1 https://github.com/ok2cqr/cqrlog`),
      `cd src && DXOLD=<cqrlog>/ctyfiles/CallResolution.tbl go test -run TestMakeDxOld .`; `git diff dxold.txt` pokaże, co doszło.
      Każdą nową wyprawę do rzadkiego kraju dopisać do próbnego logu `src/testdata/wyprawy.txt` (znak, dzień, numer DXCC) i uruchomić `go test -run 'DxOld|Expedition|Dxcc' .`
      Przy okazji sprawdzić, czy jest nowszy `src/cty.dat` (country-files.com; z chmury może być zablokowane – wtedy z komputera Tomka).
- [ ] Lista kontrolna dla Tomka z radiem – tylko punkty dotknięte zmianami.

## 2. Budowa
- [ ] Windows (instalator `sTRXdr-X.Y.Z-setup.exe`), Linux AppImage, macOS zip (najpierw test mikrofonu u SQ7OTH), Android, Wear OS.
- [ ] Okno powitalne: `src/web/news.js` – `v` i krótkie punkty „co nowego” w 9 językach (pilnuje `testdata/thanks_test.js`); zrzut pokazać Tomkowi.
- [ ] `README.md` i `README-PL.md` (numer wersji publicznej i opis nowości) oraz tytuły instrukcji PL/EN. Pilnuje `src/dokumenty_test.go`
      (numery = `strona/latest.json`, w README nie ma funkcji „od” późniejszej wersji).
- [ ] **Pełny przegląd instrukcji PL i EN przed budową PDF (Tomek 1.01.2027, przy KAŻDYM wydaniu):** każda funkcja i nazwa przycisku zgodna z programem, nowe rzeczy opisane,
      tekst „od następnej wersji po X” zamieniony na numer, zrzuty z nowej wersji; prosto, krok po kroku, przy funkcjach „Nie działa? Sprawdź:” z numerem rozdziału
      (`pdf.py` sam robi z niego odnośnik). Ludzi z pytaniami Tomek odsyła do instrukcji. Obejrzeć strony PDF (zlane listy, obrazki).
- [ ] Instrukcje PDF: `python3 docs/pdf.py` (zrzuty w `docs/zrzuty`). Android przy błędzie 429 z Maven Central: skrypt init Gradle
      z lustrem `https://maven-central.storage-download.googleapis.com/maven2/`. macOS: `ZIG=<site-packages>/ziglang/zig`.
- [ ] Instrukcje PDF PL/EN na końcu (`sTRXdr-instrukcja-PL.pdf`, `sTRXdr-manual-EN.pdf` – nazwy BEZ numeru wersji).
- [ ] Sprawdzić wersję w exe instalatora.
- [ ] Do Release dołączyć kod źródłowy programów SDR z instalatora (wersje z `licencje/SDR-programy.txt`):
      `rtl-sdr-blog` V1.4.1, `libwdi`/Zadig 2.9, `RSPTCPServer` V1.1.1 (wersja API 3: Sortam/RSPTCPServer), pthreads-win32 – wymóg GPL/LGPL.
- [ ] Android: `./gradlew :core:test` (m.in. `MediaClientsTest`). Gdy Maven Central odpowiada 429 – spróbować później.
- [ ] Android Auto (od 3.0.5 tylko Android Auto, system i nasza aplikacja): sprawdzić w aucie lub symulatorze DHU,
      że lista (Odbiór, Kroki, Pasma, Tryby) się pokazuje i strojenie działa.
- [ ] **Android i Wear OS podpisane TYM SAMYM kluczem co dotąd** (klucz tylko na Google Drive Tomka: `sTRXdr/Backup`,
      android-keys; nie ma go w repo). Inny klucz = Android odmówi aktualizacji. Bez dostępu do klucza – stop i pytać Tomka.
      Sprawdzenie: `apksigner verify --print-certs <apk>` → SHA-256 certyfikatu musi być
      `a566a7fd21ee6fb7ccbe8e2d334463bd81f38261ab157029010ac592544c5ace` (CN=sTRXdr, O=SQ9TN, ważny do 2057;
      odczytane z APK 3.0.0 telefonu i zegarka, 17.12.2026).
- [ ] Android nie sprawdza aktualizacji sam: w opisie wydania instrukcja „pobierz nowy APK i zainstaluj na starą wersję
      (ustawienia zostają)”.

## 3. Strona (`strona/`) – zanim cokolwiek wgrasz
- [ ] **Rozmiary plików przy przyciskach „Pobierz” (Tomek 1.01.2027: „pilnuj żeby to się zgadzało”):** porównać z prawdziwymi plikami wydania
      (`ls -l`, 1 MB = 1 000 000 B) dla Windows, Linux, macOS, Android i Wear OS, po polsku i angielsku, w `strona/index.html`.
- [ ] 3.3.0: razem z wydaniem idzie nowa sekcja „Inne narzędzia” (gotowa w `strona/index.html`; decyzja Tomka 22.12.2026). Razem z nią idzie licznik kliknięć w kawę: po wgraniu kliknąć kubek na stronie i sprawdzić kartę ☕ w `/staty/`.
- [ ] Każde nowe zdjęcie lub zrzut (strona, opis wydania, posty) najpierw pokaż Tomkowi – bez jego zgody nie wrzucać. Instrukcje: bez pytania, byle obrazek dobrze tłumaczył opis.
- [ ] Zapytaj Tomka, czy zrzut ekranu na stronie (`assets/hero-*.webp`, plansza udostępniania `og-3.0.4.png` zostaje – decyzja Tomka 20.12) jest aktualny.
- [ ] `strona/index.html`: numer wersji w tekstach, `title`/`og:title`/`twitter:title`, nazwy plików w linkach, `softwareVersion` w JSON-LD
      `https://github.com/TomNiedzielsky/sTRXdr/releases/latest/download/<plik>`.
- [ ] `strona/latest.json`: `version`, `date`, `notes` i te same nazwy plików.
- [ ] `strona/latest.json`: `sha256` (Windows), `linux.sha256`, `mac.sha256` – sumy z `sha256sum <plik>` dokładnie tych
      plików, które idą do Release (od 3.0.5 program bez zgodnej sumy NIE zainstaluje aktualizacji).
- [ ] `node --test netlify/lib/strona.test.mts` – sprawdza, że przyciski i `latest.json` się zgadzają.

## Wersja z poprawkami (X.Y.Z między wydaniami publicznymi, tylko na słowo Tomka)
**Najpierw `docs/POPRAWKI.md`** (zasady i spis). W tekstach dla ludzi nie pisać „beta” ani „z błędami” (Tomek 30.12): „wersja z poprawkami” / “version with fixes”.
Program (`src/updfix.go`) i strona patrzą na jedno stałe wydanie GitHub z tagiem `fixes`.
- [ ] Pełne testy (także `-race`), wszystkie systemy z jednym numerem. Wiersz w `docs/POPRAWKI.md`.
- [ ] Tag `vX.Y.Z` na commicie, z którego zbudowano pliki (GPL: kod musi odpowiadać plikom).
- [ ] Wydanie `fixes` ustawione jako **pre-release** – inaczej GitHub uzna je za „latest” i zwykłe pobieranie ze strony przestanie działać. Podmienić pliki, w opisie PL/EN numer, zmiany i link do tagu `vX.Y.Z`; dołączyć źródła programów SDR.
- [ ] `fixes.json` (wgrać jako ostatni): zapis jak `strona/latest.json`, adresy `https://github.com/TomNiedzielsky/sTRXdr/releases/download/fixes/<plik>`, sumy SHA-256.
- [ ] Sprawdzić, że `releases/latest` dalej prowadzi do wersji publicznej.
- [ ] Stronę z linkiem wgrać dopiero, gdy wydanie `fixes` istnieje (inaczej link pokaże 404).
- [ ] **Stałe nazwy plików** (strona i program linkują do nich, strony nie trzeba wgrywać): `sTRXdr-fixes-setup.exe`, `sTRXdr-fixes-x86_64.AppImage`, `sTRXdr-fixes-macOS.zip`, `sTRXdr-fixes-android.apk`, `sTRXdr-fixes-wear.apk`. Numer podać w opisie i w `fixes.json`.
- [ ] Po każdym wydaniu publicznym wgrać do `fixes` te same pliki co w wydaniu publicznym (pod stałymi nazwami, z nowym `fixes.json`), żeby przyciski na stronie zawsze działały i nie podawały starszej wersji; w opisie „teraz to samo co wersja publiczna”. Uzupełnić `docs/POPRAWKI.md`.

## 4. Publikacja (po „OK” Tomka), w tej kolejności
1. GitHub: kod na `main` + tag `vX.Y.Z`.
2. GitHub Release `vX.Y.Z` (nie „draft”, nie „pre-release” – inaczej `releases/latest` go nie widzi):
   instalatory, APK, oba PDF, notka o braku podpisu Windows/Android i instrukcja instalacji APK.
3. Sprawdzić, że każdy link z `strona/index.html` działa (HTTP 302 → 200), zanim wgrasz stronę.
4. Netlify: `netlify deploy --prod` z katalogu głównego (strona + funkcje, `netlify.toml`).
5. Po wgraniu: strona się otwiera, `/download/...` przenosi do „Pobierz”, `/staty/` loguje,
   test `/api/stats` i `/api/hit` (odpowiedź 204).

**Pułapka:** wgranie strony zastępuje wszystkie jej pliki. Pliki do pobrania trzymamy tylko w GitHub Releases.
