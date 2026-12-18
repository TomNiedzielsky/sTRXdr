# Ustalenia z Tomkiem (SQ9TN) – praca z Claude

Plik dla Claude: przeczytaj na początku każdej sesji. Ostatnia aktualizacja: 2026-12-17.
Tomasz (SQ9TN) nie jest programistą: tłumacz prosto, dawaj jedną rekomendację.

## Zasady pracy

- **Poprawki ≠ budowanie.** Przy poprawkach: zmiana kodu + testy (`cd src && CGO_ENABLED=1 go test ./...`),
  zapis na gałęzi roboczej. Bez budowania instalatorów, bez zmiany numeru wersji, bez publikacji.
- **Budowanie tylko na wyraźne polecenie Tomka** („budujemy”): ustalony numer wersji, pełne testy
  (także `-race`), budowa wszystkich platform (Windows, Linux, macOS, Android, Wear OS) + instrukcje PDF,
  pokazanie wyników i listy zmian. **Publikacja dopiero po „OK” Tomka.**
- Na `main` tylko za zgodą Tomka.
- Rzadsze, lepiej sprawdzone wydania. **Testerów praktycznie nie ma – testuje tylko Tomasz** (17.12.2026);
  program jest u ludzi, Claude się nim opiekuje. Dlatego: zmiany małe i ostrożne, każda poprawka z testem,
  przed wydaniem pełne testy (także `-race`) + krótka lista kontrolna do sprawdzenia przez Tomka z radiem
  (Claude przygotowuje, tylko punkty dotknięte zmianami). Zgłoszenia użytkowników: najpierw odtworzyć testem.

- Kod: KISS, DRY, pliki ponad 300 linii dzielimy stopniowo na moduły o jednej odpowiedzialności
  (zasady i mapa programu w `CLAUDE.md`). Oszczędnie z tokenami: szukaj po mapie i `grep`, nie czytaj całości.

### Zasady Tomka z 17.12.2026 (najważniejsze)
- **Nie zepsuć tego, co działa.** Myśl dwa razy. Każda zmiana: testy przed i po; gdy coś niejasne – pytaj Tomka.
- **Budowa tylko po etapie, bez nieścisłości, i zawsze po zatwierdzeniu przez Tomka** (pytam przed budową).
  Nowe instalatory i uzupełniona instrukcja dopiero, gdy jest pewność, że nowa wersja działa.
- **Po budowie:** GitHub (kod + tag) → GitHub Release: instalatory + **instrukcje PDF jako osobne pliki**
  (instalator lekki, bez instrukcji) → aktualizacja strony Netlify (linki na GitHub Releases).
- **Podział dużych plików** – tylko przy okazji pracy nad danym plikiem (decyzja 17.12.2026): jeden plik na commit, tylko przeniesienie kodu
  bez zmiany działania, testy przed i po, potem aktualizacja mapy w `CLAUDE.md` i `docs/ARCHITEKTURA.md`;
  sprawdzić (`grep`) wszystkie odwołania do przenoszonych funkcji i plików (też w `build*.sh`, `.nsi`, `web/` i `?v=`).
- **Limit tokenów:** przed dłuższą pracą oceń, czy starczy. Pracę dziel na etapy; po każdym etapie commit + wpis
  w sekcji „Bieżąca praca” niżej, żeby nowa sesja mogła od razu kontynuować.
- **Długość sesji (17.12.2026):** mów Tomkowi, gdy sesja robi się za długa, i podpowiadaj komendę: `/compact` (dokończyć
  pracę), `/clear` (nowy temat; wcześniej zapisz postęp tu). Nie w środku wydania.
- **Prowadź Tomka krok po kroku (17.12.2026):** dopiero uczy się Claude Code – przy każdym kroku napisz krótko,
  co może zrobić i co kliknąć (np. przyciski pod odpowiedzią, panel Zmiany, Stop), żeby niczego nie zepsuł.
- Nowa sesja zaczyna się bez wstępów: tylko sTRXdr; kontekst = `CLAUDE.md` + ten plik. Oszczędnie z tokenami.

## Bieżąca praca (aktualizuj po każdym etapie)

- Stan: **3.0.5 WYDANE 17.12.2026**: GitHub Release v3.0.5 (9 plików, linki sprawdzone) + strona Netlify wgrana z funkcjami
  statystyk (`/staty/` działa). Release tworzy się z komputera Tomka (`%TEMP%\strx-wydanie\wydaj.ps1`, logowanie
  Git Credential Manager, za zgodą Tomka) – sesja w chmurze nie może tworzyć wydań. Netlify: wgrywać czysty folder
  (`netlify.toml`, `strona/`, `netlify/functions`, `netlify/lib`, `package.json` w katalogu głównym), z
  `NODE_USE_ENV_PROXY=1`; nigdy z całego repo (klucz Androida!). Sprawdzanie strony z komputera Tomka.
- Podział dużych plików: zrobione `cluster.go` → + `clusterparse.go`, `catx.go` → + `catbackup.go`.
  **Decyzja Tomka (17.12.2026):** dalej dzielimy duży plik tylko przy okazji poprawek w nim, nie „z listy”.
- **Zgłoszenia błędów 17.12.2026** (`sTRXdr_AI\_ 1. zgłoszenia błędów`, 6 szt.; błędy mają pierwszeństwo przed nowościami):
  macOS mikrofon/awaria Chrome (zgł. 1, 3, 6) – poprawione metodą sprawdzoną przez SQ7OTH na Macu: opis mikrofonu
  w Info.plist + podpis ad hoc całego pakietu (`rcodesign` w `build-mac.sh`; instalacja: `cargo install apple-codesign
  --bin rcodesign`, zig z PyPI `ziglang`). Zmianę `open -n -a` cofnięto (niesprawdzona) – **plan B (propozycja, czeka na zgodę Tomka)**: dołożyć osobno
  (najpierw test SQ7OTH), jeśli macOS po aktualizacji znów pyta o mikrofon lub poprawka nie wystarczy (kod: commit 1648361 „okno Chrome uruchamiane przez system”); zegar radia (4) – błąd 3.0.4, poprawione w 3.0.5 + test
  sklejonych linii JS; FT-710 wyłącza się (2) – czekamy na dziennik użytkownika (jedyne otwarte; stan w `2. User Jakis\ustalenia.txt`, pozostałe foldery usunięte 17.12.2026); CW DTR (5) – decyzja Tomka: zostaje odczyt + prośba o DTR; komunikat uzupełniony (inne programy → wyłączyć po pracy, tylko sTRXdr → może zostać).
- **Etap A zrobiony i zatwierdzony przez Tomka (17.12.2026):** SQ7OTH we wspierających i testerach; kawa w instalatorze
  domyślnie zaznaczona; „Wyświetlanie” jest sekcją zakładki „Wygląd” (stara zapisana zakładka „disp” → „look”,
  instrukcje PL/EN poprawione); ze strony usunięta sekcja „Co nowego” z linkami. Zrzuty pokazane Tomkowi.
  Etap B: **B1 zrobione** – `stats.go`: raz na dobę (3 min po starcie, potem sprawdzanie co godz.) POST na
  `https://strxdr.netlify.app/api/stats`: id, v, os, radio (hamlib:nr), err=„crash” po awarii poprzedniego uruchomienia;
  wyłącznik `Config.Stats.Off` (domyślnie włączone), tryb offline blokuje. **B2 zrobione (kod, jeszcze NIE wgrane)**:
  funkcje `/api/stats` i `/api/hit` (Blobs, magazyn „staty”, każde zgłoszenie = osobny klucz z danymi w nazwie, bez IP;
  **kraj** – decyzja Tomka 17.12.2026 – jako kod np. PL z Netlify `context.geo`, w programie i na stronie;
  na stronie statystyk B3 wyświetlać „PL – Polska” (pełna polska nazwa po kodzie, `Intl.DisplayNames`)),
  licznik wejść i kliknięć „Pobierz” na stronie (sendBeacon, tylko na strxdr.netlify.app). **B3 zrobione (kod)**: `strona/staty/` + `/api/panel` (hasło nadał Claude,
  w repo tylko odcisk SHA-256 w `panel.mts` – Netlify nie pozwolił zapisać zmiennej przez połączenie; pobrania z GitHub Releases pamiętane 30 min). **B4 zrobione**: przełącznik w Wersji (`web/stats.js`,
  polecenie `statsCfg`), jednorazowa informacja z „Wyłącz”, prywatność w instrukcjach 3.2, README, stopce strony.
  **Etap B gotowy w kodzie; NIC nie wgrane na Netlify** – wgranie strony + funkcji po „OK” Tomka; potem budowa 3.0.5
  na „budujemy”. **Pułapka:** pliki 3.0.4 do pobrania są TYLKO na Netlify (`/download/`, nie ma ich w repo ani w
  GitHub Release v3.0.4) – wgranie `strona/` je usunie. Wgrywać dopiero razem z 3.0.5, gdy linki „Pobierz” i `latest.json`
  wskazują na GitHub Releases (plan pkt 4 – **zrobione 17.12.2026**: linki `releases/latest/download/...`, `/download/*` →
  „#pobierz”, test spójności `netlify/lib/strona.test.mts`, lista kontrolna `docs/WYDANIE.md`). Strona nie ma ciasteczek; localStorage tylko język/motyw (opisane w stopce).
  **Zrzuty dla Tomka: zawsze całe okno w Full HD (1920×1080).**
- **Poprawka Icom (17.12.2026, 3.0.5):** przemiennik FM 10 m – spóźniona odpowiedź radia ze starą częstotliwością
  przesuwała nadawanie (13,974 zamiast 29,520 MHz); test `drv_ic7300_rpt_test.go`. Na liście kontrolnej: sprawdzić na Icomie.
- **Bezpieczeństwo (plan pkt 2) zrobione 17.12.2026, przed budową 3.0.5:** CSRF – `crossOrigin` w `authMiddleware`
  (`csrf_test.go`); aktualizacje tylko ze strxdr.netlify.app lub GitHub Releases TomNiedzielsky/sTRXdr + **wymagana suma
  SHA-256** w `latest.json` (`sha256`, `linux.sha256`, `mac.sha256`; test strony pilnuje od 3.0.5); Android Auto – lista
  `MediaClients` w `android/core` (RadioService skompiluje się dopiero przy budowie; Gradle tu: Maven Central 429).
  **Porządki (pkt 6) zrobione 17.12.2026:** instalator `sTRXdr-X.Y.Z-setup.exe` (jak strona), licencje z `../LICENSE`,
  `../licencje` w skryptach, nagłówek `main.go`, `mEsc` w spotach telefonu. **Programy SDR zostają w instalatorze
  (decyzja Tomka: „nie zepsujmy”)** – dopisane tylko `licencje/SDR-programy.txt` + teksty GPL-2.0/LGPL-2.1; przy budowie
  do Release dołączyć źródła SDR (lista w `docs/WYDANIE.md`). `sdrplay_api.dll` jak dotąd NIE w instalatorze (licencja SDRplay).
  **3.0.5 budowane 17.12.2026** („budujemy – wydajemy”, bez osobnego testu u SQ7OTH – decyzja Tomka). Przepis budowy:
  pliki SDR = oryginały z GitHuba (sumy jak w 3.0.4, `rsp\lite\libpthread.dll` z `src/rspshim`), składane w `paczka/sTRXdr-inst`;
  zig: `ZIG=<site-packages>/ziglang/zig` (ziglang.org zablokowany); Maven Central daje 429 → lustro Google
  `maven-central.storage-download.googleapis.com` (skrypt init Gradle); klucz Androida z Drive → `android-keys` (link, poza git);
  PDF: `python3 docs/pdf.py` (zrzuty w `docs/zrzuty`). **3.1.0: pełny zakres planu (C1–C3, okienka, „Co nowego”)**, instalator
  do `sTRXdr_AI\5. Wersje testowe`, potem porządki w `2. aktualizacje` (pokazać listę przed usunięciem).
- **3.1.0 – etap C1 (widmo 3D, wygląd) zrobiony 17.12.2026** (gałąź `claude/amazing-gates-uh7sos`): przycisk „3D” obok CENTER/FIX,
  `web/spec3d.js` (WebGL2 w miejscu wodospadu, wykres u góry mniejszy – `P.s3Fr`), siła = głębia, najnowsze wiersze startują
  z osi wykresu, płaszczyzna VFO; **AUTO 3D zawsze (decyzja Tomka): próg i zakres same nad szumem**, suwak „Próg” tylko koryguje;
  suwak „Głębia”; ukryte przy sweepie S-metra. **Wstęgi płaskie (decyzja Tomka): jedna wstęga = jedna głębokość** (`s3Bands`:
  grupy binów nad progiem, przerwa ≤2 biny, głębokość z pamięci szczytu – nie skacze); **bez wchodzenia w głąb** – wstęga od razu na swojej głębokości, tylko spada. Sprawdzone na zrzucie wodospadu Tomka (podgląd przez sztuczny WebSocket).
  **C2 (część) zrobione:** śledzenie stacji (`s3Bands` + ślady `{a,b,t,ttl}`: dopasowanie po wspólnej szerokości, głębokość
  szybko w górę / wolno w dół, ślad żyje 12 wierszy, przesuwa się przy strojeniu). **Tomek oceni na prawdziwym sygnale.**
  Strona statystyk: https://strxdr.netlify.app/staty/ (nie /stats).
  **C3 zrobione (17.12.2026):** osobny pasek 3D (głębia, próg, VFO: kolor/grubość/przezroczystość, efekt brak/ogień/lód/iskry
  dla wstęg w paśmie odbiornika); znaki Clustera = istniejące spoty na wykresie u góry (klik stroi VFO); test: wstęga na
  częstotliwości VFO leży na płaszczyźnie przy każdej głębi (CENTER/FIX). Zrzuty tylko z danych testowych.
  **Okno „Regulacje 3D” (decyzja Tomka 17.12.2026):** zamiast poprawek na ślepo – wszystkie parametry 3D w jednym oknie
  (przycisk „⚙ 3D”, `web/spec3dui.js`, tabela `S3PAR`/`S3OPT` w `spec3d.js`), wartość przy suwaku, „Zeruj” = wartości testowe
  Claude, „Kopiuj ustawienia” – Tomek wkleja tekst + zrzuty i mówi, co działa; wtedy ustalamy domyślne i co ukryć.
  **Wersja testowa 3.0.6 (17.12.2026, prośba Tomka):** 3.0.5 + widmo 3D, numer 3.0.6 (żeby aktualizacje działały), tylko
  instalator Windows (te same 26 plików co 3.0.5, SHA-256 71eca92b…12bfc), BEZ publikacji (GitHub/Netlify/latest.json bez zmian).
  Przekazanie: Dysk Google `sTRXdr/` w 3 częściach (`.czesc0-2`, limit złącza ~7 MB) → sklejenie na PC (`cat`) do
  `sTRXdr_AI\5. Wersje testowe` + kontrola sumy. Następna publiczna wersja musi mieć numer > 3.0.6 (plan: 3.1.0).
  **Test Tomka na radiu (17.12.2026, film 80 m SSB, FT-710):** instalator 3.0.6 zainstalowany i działa. Film:
  `sTRXdr_AI\3. pliki do sTRXdr\Nagrywanie ekranu 2026-12-17 222213.mp4`, 12 klatek w `…\klatki\` (skrypt `klatki.ps1` –
  wbudowany Windows.Media.Editing, bez ffmpeg). Tomek ruszał 4 pierwszymi suwakami. Jego ustawienia: głębia 51, perspektywa 0,25,
  zbieg poz. 0–51, pion. 0–100, wiersz 0,5, punkt 1,52, jasność 1,45, próg 22, AUTO×1,5, wygładzanie 0, przerwa 3, brzegi 1,
  pamięć 11, zbliżanie 0,01 i oddalanie 0,005 (minimum = chce bardzo stabilnej głębokości), wykres 15%, VFO 11 px / 43.
  **Obserwacje Claude (do omówienia jutro):** na SSB głębia prawie niewidoczna – mowa rwie wstęgę na drobne kawałki, każdy
  dostaje własną głębokość, wygląda jak płaski wodospad z kropek; brak wskazówek głębi (siatki/podłogi, cieni, boków wstęg).
  Klatka przy głębi 0 i przy 51 wygląda prawie tak samo – oko nie ma do czego porównać głębokości.
  Pomysły: (1) śledzenie stacji także w czasie – sklejanie kawałków SSB w jedną ciągłą wstęgę (pionowe łatanie przerw);
  (2) wskazówki głębi: siatka częstotliwości zbiegająca do punktu zbiegu, lekkie cienie/boki wstęg („grubość”), delikatna
  mgła dla dalekich; (3) pochylenie „kamery”, żeby czas uciekał w głąb (silniejsze 3D). Rekomendacja na start: (1) + siatka z (2)
  (razem dają widoczną głębię nawet na SSB; zrzuty na danych z klatek przed pokazaniem Tomkowi).
  **Decyzja Tomka: (1) i (2) tylko jako opcje, nic trwale w fazie testów.** Zrobione w oknie „Regulacje 3D” (domyślnie 0 = wył.,
  zachowanie bez zmian): „Sklejanie wstęg w czasie” (`s3Glue`, wiersze), „Siatka głębi” (`s3Grid`), szkic „Kołysanie – paralaksa”
  (`s3Sway`, punkt zbiegu krąży co 8 s), a na prośbę Tomka także: cień na tle (`s3Shadow`), mniejsze punkty w oddali (`s3Far`),
  „góry” (`s3Mtn`), VFO cała głębia/w głębi/z przodu (`s3VfoP`), znaki Clustera przy wstędze (`s3Lbl`), Ctrl+mysz = punkt zbiegu
  (`s3Drag`); okno przewijane. **Wersja testowa 3.0.7** (Windows, SHA-256 931e016b…46de84) na Dysku `sTRXdr/` w 3 częściach
  (`.czesc0-2`) – skleić na PC do `5. Wersje testowe\3.0.7` (uwaga: na Dysku leży też stara `3.0.6…czesc2`). Bez publikacji.
  Dalsze testy: jutro (decyzja Tomka).
  3.0.7 sklejone 18.12.2026 w `5. Wersje testowe\3.0.7` (suma OK). Do zrobienia: ocena Tomka; opis 3D w instrukcjach PL/EN przed 3.1.0.
- Instalator już nie zawiera PDF (sprawdzone w `sTRXdr.nsi`); instrukcje PDF wgrywać osobno do Release.

## Wydania

- **Numeracja (decyzja Tomka 18.12.2026):** wersje **X.Y.0** = pełne, sprawdzone wydania dla użytkowników (strona, GitHub
  Release, `latest.json`); wersje **X.Y.Z (Z>0)** = testowe dla Tomka i testerów (tylko Dysk / `5. Wersje testowe`, bez
  publikacji). Wyjątek: krytyczna poprawka może wyjść publicznie jako X.Y.Z. **Na stronie pisać krótko „3.1”, „3.2”…**
  (teksty, `title`/`og:title`/`twitter:title`); w programie i nazwach plików zostaje pełny numer (`3.1.0`), żeby działały aktualizacje.
- Instalatory i instrukcje (PDF PL/EN) publikujemy w **GitHub Releases** (oszczędność transferu Netlify).
- Strona strxdr.netlify.app zostaje, ale przyciski „Pobierz” i `latest.json` wskazują na GitHub
  (`/releases/latest/download/...`). Stare pliki z Netlify usuwamy dopiero, gdy nowe linki działają.
- Windows i Android **na razie bez podpisu**; Android instalowany ręcznie (APK spoza Sklepu Play).
  W opisie wydania – notka o braku podpisu i instrukcja instalacji APK.
- **Stronę na Netlify wgrywa Claude (decyzja Tomka 17.12.2026)**, zawsze po „OK” Tomka. Wgrywanie przez Netlify CLI
  (`strona/` + funkcje z `netlify/functions`), bo przeciągnięty folder nie zawiera funkcji (liczniki statystyk).
- Środowisko chmurowe **„sTRXdr”** (17.12.2026): otwarte `dl.google.com` (Android SDK), `uploads.github.com` (Releases),
  `api.netlify.com` (strona, funkcje). Do budowy i publikacji zaczynać sesję w tym środowisku (nie „Default”).

## Plan najbliższej wersji (po wyrównaniu repozytorium przez Groka)

1. Przegląd wyrównanego repozytorium (porównanie z backupem 3.0.4, jeśli trzeba).
2. Bezpieczeństwo:
   - blokada żądań HTTP z obcych stron (CSRF) – wspólna kontrola w `authMiddleware`
     (np. `http.CrossOriginProtection`); dziś np. `/api/ftdilib` przyjmuje POST z dowolnej strony;
   - auto-aktualizator: tylko repozytorium TomNiedzielsky/sTRXdr (nie cały github.com) + suma SHA-256 w `latest.json`;
   - Android: `RadioService.onGetRoot` – przepuszczać tylko Android Auto / system / własną aplikację.
3. Anonimowe statystyki użycia – **domyślnie włączone, z modelem radia** (decyzja Tomka):
   - raz na dobę przy sprawdzaniu aktualizacji: losowy ID instalacji, wersja, system, model radia;
   - bez IP, bez znaku, bez danych osobowych; licznik jako funkcja Netlify + strona statystyk z hasłem;
   - przełącznik w zakładce Wersja + jednorazowa informacja po aktualizacji z przyciskiem „Wyłącz”;
   - opis w instrukcji PL/EN, README i krótka notka o prywatności.
4. Pobieranie z GitHuba zamiast Netlify (strona + `latest.json`).
5. Automatyczne testy na GitHubie (GitHub Actions) + lista kontrolna wydania.
6. (zrobione) Porządki: ścieżki `LICENSE`/`licencje` w `build-linux.sh` i `build-mac.sh`; nazwa instalatora
   (`-setup.exe` vs `-instalator.exe`); pliki SDR w `instalator/sTRXdr.nsi` (mają być pobierane
   przez użytkownika od dostawców); nagłówek `main.go`; escapowanie znaku w spotach w `web/m/m.js`.

## Wyniki przeglądu 2026-12-17 (stan GitHub 3.0.3)

- Go: kompilacja OK, `go vet` OK, testy OK (także `-race`). JS: składnia OK.
- Windows exe, Linux AppImage, macOS zip – budują się (Linux/macOS po skopiowaniu `LICENSE` i `licencje/` do `src/`).
- Android: niesprawdzony (brak dostępu do `dl.google.com`).
- Narzędzia: Go pobiera się samo (`GOTOOLCHAIN=auto`); zig 0.17.1 można wziąć z PyPI (pakiet `ziglang`),
  bo `ziglang.org` jest zablokowany; mingw/nsis/7z z apt.

## Przekazanie od Groka (17.12.2026)

Pełny backup pracy z Grokiem: `C:\Users\AWENA\Desktop\sTRXdr_AI\_ 4. BACKUP` (komputer Tomka DESKTOP-TFU7GT0,
dostęp przez Remote Control; Git for Windows zainstalowany, logowanie do GitHuba przez przeglądarkę działa).
Najpierw czytać tam `PRZEKAZANIE.md`, potem `ZASADY-I-PAMIEC.md`, `USTALENIA.md` (122 KB, prywatne – nie publikować;
na końcu „święta lista” 3.0.5 i PLAN 3.1.x). Prywatne repo git Groka: `strxdr/src` (tagi v2.2.1…v3.0.4,
**stash z wycofaną pracą nad S-metrem – nie ruszać**), `strxdr/android`, `strxdr/strona-git`.
Klucz podpisu Androida NIE jest w backupie – jest na Google Drive (`sTRXdr/Backup`, android-keys). APK 3.0.0 (telefon i Wear)
podpisane jednym kluczem SQ9TN; odcisk do porównania przy budowie w `docs/WYDANIE.md`.

- GitHub zaktualizowany 17.12.2026: 3.0.4 (tag `v3.0.4`) + robocze 3.0.5 na `main`, `docs/` z dokumentacją
  techniczną, `strona/` (bez plików do pobrania), GitHub Actions `testy.yml`. Kod na GitHubie = kod Groka (sprawdzone).
- **Widmo 3D (zmiana decyzji 17.12.2026):** bez osobnej bety – wychodzi od razu dla wszystkich jako nowy typ widma
  (WebGL); ukryte przy widmie ze sweepu S-metra; u góry mały wykres, z którego wstęgi „spadają” w głąb; wykrywanie
  i wyrównywanie wstęg, znaki DX Cluster na górze (klik = VFO). Wymagania: `_ 2. aktualizacje\6. wodmo 3D\treść.txt`.
- **Plan zaakceptowany 17.12.2026** (`_ 2. aktualizacje` na komputerze Tomka, pkt 1, 4–8). Kolejność:
  A (3.0.5): SQ7OTH do wspierających (`web/supporters.js` + `strona/index.html`) i testerów (`web/index.html` „Testerzy:”);
  kawa w instalatorze domyślnie zaznaczona (`sTRXdr.nsi`, BST_UNCHECKED→CHECKED); zrzut paska nad widmem (SZCZYTY
  za ×1×2×3, legenda usunięta – w kodzie OK) do obejrzenia przez Tomka; zaległe 3.0.5: „Wyświetlanie”→„Wygląd”,
  usunąć historię zmian ze strony.
  B (3.0.5): statystyki **domyślnie włączone** (potwierdzone): raz na dobę losowy ID, wersja, system, model radia,
  kod ostatniego błędu; funkcja Netlify + Netlify Blobs; licznik wejść i kliknięć „Pobierz” na stronie (bez ciasteczek)
  + liczby pobrań z GitHub Releases API; prywatna strona z hasłem i wykresami (hasło poda Tomek, nie do repo);
  przełącznik w Wersji, notka o prywatności PL/EN.
  Potem budowa 3.0.5 (na „budujemy”); przed publikacją wersję macOS sprawdza SQ7OTH (mikrofon).
  C (3.1.0): widmo 3D etapami C1 wygląd → C2 wykrywanie wstęg → C3 VFO-płaszczyzna, efekty, znaki Clustera; zrzuty dla Tomka.
- Zrobione w 3.0.5: przycisk „Ustaw zegar radia”, grupa SZCZYTY w pasku widma, kropki Peak Hold w sweep.
  Do zrobienia w 3.0.5: zakładkę „Wyświetlanie” przenieść do „Wygląd”; usunąć ze strony sekcję historii zmian.
- PLAN 3.1.0 (fundament: przesuwane okienka, „Co nowego”), 3.1.1 (profile radiów, CAT dla innych programów, rotor,
  SCU-LAN10), 3.1.2 (RBN/PSKReporter, doradca pasma, FT4, płynny S-metr Wear, nowe modele, FT-891).
- Otwarte: PSK31 TX na FTDX101D/FTDX10 – zbadane 17.12.2026: w kodzie PSK31 = FT8 (te same ustawienia radia, PTT CAT TX1, audio USB),
  test `TestFTDXPSKLikeFT8`; inny temat niż CW (DTR na 2. porcie COM). Do sprawdzenia przez Tomka na radiu: czy FT8 nadaje
  (jeśli tak, PSK31 też powinno), karta TX = „USB Audio CODEC” radia, menu MOD SOURCE/REAR SELECT = USB. Pliki do pobrania na GitHub Releases.
- Pułapki: nie wymyślać komend CAT (tylko instrukcje producenta w backupie `strxdr/docs*`); S-metra nie zmieniać
  bez polecenia; przy edycji JS uważać na sklejone linie; zawsze sprawdzać wersję exe w instalatorze;
  instrukcja PDF na końcu budowy; na stronie zmieniać `title`/`og:title`/`twitter:title`.
- Zgłoszenia od użytkowników i pomysły Tomka: `sTRXdr_AI\___________\` (błędy, aktualizacje) – prywatne.
