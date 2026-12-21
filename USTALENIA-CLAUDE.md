# Ustalenia z Tomkiem (SQ9TN) – praca z Claude

Plik dla Claude: przeczytaj na początku każdej sesji. Ostatnia aktualizacja: 2026-12-21.
Tomasz (SQ9TN) nie jest programistą: tłumacz prosto, dawaj jedną rekomendację.
Historia sprzed 18.12.2026 (szczegóły etapów A/B, wydanie 3.0.5, przegląd repo): `git log` tego pliku.

## Zasady pracy

- **Nie zepsuć tego, co działa.** Myśl dwa razy; testy przed i po każdej zmianie; gdy coś niejasne – pytaj Tomka.
- **Testuje tylko Tomasz**, program jest u ludzi, Claude się nim opiekuje: zmiany małe i ostrożne, każda poprawka
  z testem, zgłoszenia użytkowników najpierw odtworzyć testem. Błędy mają pierwszeństwo przed nowościami.
- **Poprawki ≠ budowanie.** Poprawka = kod + testy (`cd src && CGO_ENABLED=1 go test ./...`) + commit na gałęzi
  roboczej. Bez instalatorów, bez zmiany wersji, bez publikacji. Na `main` tylko za zgodą Tomka.
- **Budowa tylko po zakończonym etapie i na wyraźne „budujemy”** (zapytaj przed budową): pełne testy (także `-race`),
  wszystkie platformy (Windows, Linux, macOS, Android, Wear OS) + instrukcje PDF, lista zmian i krótka lista kontrolna
  dla Tomka z radiem (tylko punkty dotknięte zmianami). **Publikacja dopiero po „OK” Tomka.**
- **Podział dużych plików** tylko przy okazji poprawek w danym pliku: jeden plik na commit, samo przeniesienie kodu,
  testy przed i po, `grep` odwołań (też `build*.sh`, `.nsi`, `web/`, `?v=`), potem mapa w `CLAUDE.md` i `docs/ARCHITEKTURA.md`.
  Zrobione: `cluster.go` → `clusterparse.go`, `catx.go` → `catbackup.go`.
- **Tokeny i sesje:** przed dłuższą pracą oceń, czy starczy; dziel na etapy, po etapie commit + wpis w „Bieżąca praca”.
  Mów, gdy sesja za długa: `/compact` (dokończyć), `/clear` (nowy temat, najpierw zapisz postęp). Nie w środku wydania.
- **Prowadź Tomka krok po kroku:** uczy się Claude Code – przy każdym kroku krótko, co może zrobić i co kliknąć
  (przyciski pod odpowiedzią, panel Zmiany, Stop).
- **Skrypty na PC Tomka: zawsze podawać gotową linię do wklejenia** w PowerShell (Win+X → Terminal), np.
  `powershell -ExecutionPolicy Bypass -File "G:\Mój dysk\sTRXdr\<folder>\<skrypt>.ps1"` (prośba Tomka 19.12).
- **Zrzuty dla Tomka: zawsze całe okno w Full HD (1920×1080).** Zrzuty 3D tylko z danych testowych / z klatek Tomka.
- Nowa sesja bez wstępów: tylko sTRXdr; kontekst = `CLAUDE.md` + ten plik.

## Wydania

- **Numeracja (18.12.2026):** X.Y.0 = pełne wydania publiczne (strona, GitHub Release, `latest.json`); X.Y.Z (Z>0) =
  testowe tylko dla Tomka (Dysk / `5. Wersje testowe`, bez publikacji). Wyjątek: krytyczna poprawka publicznie jako X.Y.Z.
  Na stronie krótko „3.1” (teksty, `title`/`og:title`/`twitter:title`); w programie i plikach pełny numer `3.1.0`.
- **Po budowie:** GitHub (kod + tag) → GitHub Release: instalatory + **instrukcje PDF osobno** (instalator bez PDF)
  + źródła programów SDR (lista w `docs/WYDANIE.md`) → strona Netlify. Lista kontrolna: `docs/WYDANIE.md`.
- Release tworzy się **z komputera Tomka** (`%TEMP%\strx-wydanie\wydaj.ps1`, Git Credential Manager, za zgodą Tomka) –
  sesja w chmurze nie może tworzyć wydań.
- **Netlify wgrywa Claude, po „OK” Tomka**, przez Netlify CLI, z `NODE_USE_ENV_PROXY=1`, z czystego folderu
  (`netlify.toml`, `strona/`, `netlify/functions`, `netlify/lib`, `package.json`) – **nigdy z całego repo (klucz Androida!)**.
  Linki „Pobierz” i `latest.json` → `github.com/.../releases/latest/download/...`. Statystyki: https://strxdr.netlify.app/staty/
- Windows i Android bez podpisu (APK ręcznie; notka w opisie wydania). Klucz Androida: Google Drive `sTRXdr/Backup`
  (android-keys) → `android-keys` (link, poza git); odcisk do porównania w `docs/WYDANIE.md`.
- Aktualizacje: tylko ze strxdr.netlify.app lub GitHub Releases TomNiedzielsky/sTRXdr, wymagana suma SHA-256 w `latest.json`.
- Programy SDR zostają w instalatorze (decyzja Tomka: „nie zepsujmy”); `sdrplay_api.dll` NIE (licencja SDRplay).
- **Przepis budowy:** pliki SDR = oryginały z GitHuba (sumy jak w 3.0.4, `rsp\lite\libpthread.dll` z `src/rspshim`),
  składane w `paczka/sTRXdr-inst`; zig z PyPI `ziglang` (`ZIG=<site-packages>/ziglang/zig`); macOS: `rcodesign`
  (`cargo install apple-codesign --bin rcodesign`) w `build-mac.sh`; Maven Central daje 429 → lustro
  `maven-central.storage-download.googleapis.com` (skrypt init Gradle); mingw/nsis/7z z apt; PDF: `python3 docs/pdf.py`
  (zrzuty w `docs/zrzuty`); instrukcja PDF na końcu; zawsze sprawdzić wersję exe w instalatorze; `-race` z `-timeout 45m` (bramka CW pod -race ok. 11 min).
- Środowisko chmurowe **„sTRXdr”** (otwarte `dl.google.com`, `uploads.github.com`, `api.netlify.com`) – do budowy
  i publikacji zaczynać sesję w nim, nie w „Default”.
- **Wersje testowe Windows** przekazujemy przez Dysk Google `sTRXdr/` w częściach (`.czesc0-2`, limit złącza ~7 MB),
  sklejane na PC (`cat`) do `sTRXdr_AI\5. Wersje testowe\X.Y.Z` + kontrola sumy SHA-256. Gdy komputer Tomka podłączony: sklejam sam z `G:\Mój dysk\sTRXdr` (PowerShell), części potem do kosza.
  **3.1.2 (19.12 wieczór, sam instalator Windows):** SHA-256 9233a46a…305566, Dysk `sTRXdr/3.1.2` (3 części); + skala głębi 3D stała/AUTO/AUTO-HOLD (10 s), kawa wg języka.
  **3.1.1 (19.12, sam instalator Windows):** SHA-256 ef2044e5…f0ba, w `5. Wersje testowe\3.1.1`; zakres = wszystko po 3.1.0 (lista w czacie 19.12).

## Bieżąca praca (aktualizuj po każdym etapie)

- **3.3 „Asystent fonii” – KOD GOTOWY 21.12 (prośba Tomka: „zrób wszystko do 3.3, jutro będziemy budować”); wersja w kodzie nadal 3.2.0, nic nie budowane.**
  Guzik 🗣 włącz/wyłącz + ⚙ ustawienia na dole (decyzja Tomka 21.12), znaki z mowy, napisy w czarnej skrzynce, podpisy stacji na wykresie/3D,
  lista znaków 🔔 (PC, telefon, zegarek, auto). DXCC pominięte. Zasady: pewny znak sam podpisuje stację, do logu tylko po kliknięciu (auto = opcja, domyślnie wył.);
  po starcie zawsze wyłączony; klik w powiadomienie przestraja, więc jest u góry, z dala od PTT. Sprawdzone w Chromium z podstawionym whisperem.
  **Próba prawdziwego whispera 21.12 (mowa syntetyczna espeak, nie radio):** bez podpowiedzi literowania 0 znaków z 72 → dodane `foniaPrompt` (`--prompt`): czysto small 11/24, base 8/24; z szumem small 8/24, base 5/24; fałszywe „pewne” small 2 z 48;
  znak z jedną literą po cyfrze nigdy nie jest „pewny” (ucięty). Skuteczność na żywym SSB NIEZNANA – poprosić Tomka o 2–3 nagrania z czarnej skrzynki.
- **Słowo od autora przy pierwszym uruchomieniu (prośba Tomka 21.12) – ZROBIONE:** `web/thanks.js`, 9 języków (język programu), po instalacji i aktualizacji;
  Tak → kawa (`coffeeURL`: po polsku buycoffee, reszta buymeacoffee), Tak/Nie = nigdy więcej, Później = każde następne uruchomienie. Całe okno bez przewijania.
  Czeka na zamknięcie kreatora/Ustawień i nie wyskakuje przy nadawaniu; tylko na komputerze (nie telefon).
- **S-metry ze szkłem (Tomek 21.12: „biorę wszystkie”) – ZROBIONE:** 10 nowych stylów 11–20 (`web/smglass.js`), stare 1–10 bez zmian. Osobne okno S-metra
  trzyma proporcje miernika („ma być proporcjonalne, bez skalowania”): po zmianie rozmiaru drugi wymiar dopasowuje się sam (`smSnap` w `web/smwin.js`).

- **STAN 21.12.2026 (przed `/clear`) – TU ZACZNIJ:** po wydaniu 3.2.0 na gałęzi `claude/amazing-gates-uh7sos` (wypchnięta, `main` bez zmian) czekają:
  PTT a jasność 3D/linia (75bd466), 3D + zestawy + „Góry” + zgodność plików 3.2 (6ce9eed), czarna skrzynka i okno S-metra (65cdb49), wcześniej
  Winlink/karta, Firefox `sinkout`, IC-7610 SUB, wspierający. Testy JS i Go przechodzą; **na radiu nic z tego niesprawdzone, wersja nadal 3.2.0, nic nie budowane.**
  **Następny krok:** zapytałem o budowę wersji testowej Windows – Tomek jeszcze nie odpowiedział; czekać na „budujemy”
  (testowa = X.Y.Z, np. 3.2.1, tylko dla Tomka, przez Dysk).
  **Tomek ma sprawdzić:** (1) PTT na SSB: 3D nie jaśnieje, brak grubej linii; (2) 3D → Skala głębi **AUTO-HOLD** (u niego może być zapisana „Stała” –
  przełączyć ręcznie), 4 zestawy 3D, „Góry”; (3) 4 zestawy audio (AUDIO → Import); (4) czarna skrzynka gra (stare guziki u niego nie działały,
  u mnie tak – gdy nie zagra, poprosić o komunikat pod przyciskami); (5) ⧉ S-metra na 2. monitorze, PO/SWR/ALC przy nadawaniu.

- **3.2.0 OPUBLIKOWANE 20.12.2026** („budujemy i wydajemy” Tomka): `main` = a58fbd8 = tag v3.2.0 (tag tworzy Release – z chmury nie da się wypchnąć),
  Release 9 plików (sumy sprawdzone po pobraniu z GitHuba), strona Netlify (narzędzie Netlify MCP z czystego folderu), linki 206/200.
  Pliki: `paczka/release-3.2.0`; Dysk **`sTRXdr/wydanie-3.2.0`** (uwaga: wersje testowe są w `sTRXdr/Wersje testowe/X.Y.Z`, nie w `sTRXdr/X.Y.Z`).
  Nowy zrzut ekranu na stronie 20.12 (`strona/assets/hero-3.2.webp`, miniaturka udostępniania zostaje stara plansza `og-3.0.4.png` – decyzja Tomka 20.12: stary zrzut w niej jest wyraźniejszy, nie podmieniać).
  Wspierający dopisani: SQ5MGD (na stronie poprawione 20.12; **w programie `web/supporters.js` poprawione w kodzie – trafi do najbliższej aktualizacji, nie przebudowujemy 3.2.0**, decyzja Tomka), SQ9PQK, Ari Sepänmäki, Mirek Przybylski. Android 3.2.0/3020000 (Maven 429 → init script z lustrem).
- **3.1.0 OPUBLIKOWANE 18.12.2026** (OK Tomka): `main` = 9408617, Release `v3.1.0`, strona Netlify; szczegóły testów 3D i modułów z 18.12: `git log` tego pliku. Zakładka SWEEP usunięta z prawego panelu PC.
- **Czarna skrzynka – rozbudowa (18.12, do następnej wersji testowej; prośba Tomka: „ma być dopracowana”):** odsłuch bez live
  (`bbMute` w worklecie, nagrywanie trwa), ■ LIVE, sam powrót po końcu, PTT/wył. audio kończy; okno ▤: pasek 60 s (klik/zaznaczenie),
  0,75×, pętla; **🔒 Zabezpiecz = lista nagrań z opisem (z automatu data/godz. UTC + częstotliwość/emisja)**, ▶/💾/🗑 (`blackbox.go`,
  `web/blackbox.js`, 9 języków, instrukcje PL/EN). Sprawdzone w Chromium ze sztucznym mikrofonem. **Do oceny Tomka na radiu.**
  Później: skrzynka na telefonie, skrót klawiszowy, napisy z mowy (3.3).
- **Kawa wg języka (decyzja Tomka 19.12):** po polsku `buycoffee.to/sq9tn` (BLIK), inne języki `buymeacoffee.com/strxdr`; jedno źródło `web/supporters.js` (`coffeeURL`), test `testdata/coffee_test.js`.
- **Zgłoszenie IK3CHK (Larry, FTDX101D, 19.12):** „nie widać sterowania SUB” → przełącznik MAIN|SUB wyraźniejszy, przy SUB `body.rxsub` (znaczek w Odbiorniku, ramka IPO/ATT), instrukcje PL/EN; commit 301e59d, test `rxsub_test.js` – do następnej wersji testowej. **20.12 (decyzja Tomka): przełącznik MAIN|SUB też w IC-7610** (`drv_ic7610sub.go`: 29 01 + 25/26 z IC-7610 CI-V Reference Guide, icomjapan.com; nadawanie/widmo MAIN, przemiennik tylko MAIN; test `drv_ic7610sub_test.go`) – do sprawdzenia przez kogoś z IC-7610; inne radia mają jeden odbiornik = bez przełącznika. Filtra roofing (RFIL) w programie brak – ewentualnie później (komenda z instrukcji CAT).
- **Zgłoszenie SP2CHA (Radek, Arch + PipeWire, FT-710, 20.12):** brak Chrome → program otwiera Firefoksa, który nie ma `AudioContext.setSinkId` → odsłuch i modulacja na domyślną kartę (radio nadaje bez dźwięku, sprzężenie). Poprawka: `web/sinkout.js` (Firefox: strumień → `<audio>.setSinkId`; Chrome bez zmian), test `testdata/sinkout_test.js`; instrukcje PL/EN 29.1 + tabela problemów: na Linuksie zainstalować Chrome/Chromium. Do najbliższej aktualizacji; na radiu z Firefoksem niesprawdzone.
- **Zgłoszenie Tomka 21.12: przy PTT widmo 3D bardzo jasne, po PTT gruba linia na wodospadzie** – poziom szumu (AUTO) liczył się przy TX; poprawka `web/txfloor.js` (przy TX i 0,6 s po nim poziomy stoją, wiersze nie dochodzą), test `testdata/txfloor_test.js`. Do najbliższej aktualizacji, do sprawdzenia na radiu.
- **3D i zestawy (prośby Tomka 21.12, do najbliższej aktualizacji):** krótkie nazwy opcji 3D, opisy w dymkach; domyślnie AUTO-HOLD (zapisany wybór użytkownika zostaje), miarka nie kasuje się przy PTT (`s3HoldKeep`); „Góry” (`s3Mtn`) znów w oknie; gotowe zestawy 3D (Spokojna fonia, Tunel DX, Lot nad pasmem, Gęste pasmo) i audio (Czysta fonia, DX w szumie, Naturalny dźwięk, CW wąsko – na górze listy Import). **Zasada: pliki zapisane w 3.2 muszą się wczytać w 3.3 bez zmian** – nie zmieniać nazw kluczy ani wartości opcji (`zgodnosc32_test.js`). Do oceny Tomka na radiu.
- **Czarna skrzynka – odtwarzacz (prośba Tomka 21.12, do najbliższej aktualizacji):** małe guziki z dołu usunięte („nie działają” – na stanowisku testowym działały, przyczyna u Tomka nieustalona), jeden duży „Czarna skrzynka · 60 s”; w środku wykres, przeciąganie kreski z dźwiękiem, ▶/⏸, ±10 s, 0,5/0,75/1×, uchwyty fragmentu, pętla, 🔒, 💾 WAV, lista w tym samym odtwarzaczu (`web/bbplayer.js`). W pauzie słychać radio na żywo. Do sprawdzenia przez Tomka.
- **S-metr w osobnym oknie (prośba Tomka 21.12):** ⧉ obok S-metra, duża tarcza + linijka S + PO/SWR/ALC/COMP, pełny ekran; wskaźniki w programie zostają (podwójnie); okno wraca po starcie (`web/smwin.js`). Do sprawdzenia na 2 monitorach.
- **Winlink, karta dźwiękowa (zgłoszenie Tomka 20.12) – ZROBIONE 20.12, do najbliższej aktualizacji (decyzja Tomka):** pole „Karta dźwiękowa radia” = lista kart (`web/wlcard.js`), karta „Wyjście do radia” z ★ radio, sama się wybiera zamiast domyślnego „USB Audio CODEC”, którego nie ma w systemie; „✎ Inna…” = wpisanie ręczne; wybór zapisywany przed startem ardopcf; test `testdata/wlcard_test.js`, instrukcje PL/EN 17.7 i tabela problemów Winlink (rozdz. 28).
- **3.1.2 zamknięte** – wszystko weszło do 3.2.0. Suwak % punktu zbiegu zostaje jak jest (decyzja Tomka 19.12).
- **Przegląd emisji (19.12, prośba Tomka):** SSTV/PSK/Winlink OK. Poprawione (do następnej wersji testowej): FT8 raport SNR (był stały ok. −08 dla mocnych) commit 508a27e; RTTY ATC przy zaniku tonu 2bc01e1; CW szum/QSB ba21c79 (cw-lab 56→44,5%, W1AW bez zmian; cw-lab: `sTRXdr_AI\4. BACKUP\cw-lab`). Czat CW (19.12, prośba Tomka): okienko = wypowiedź, nadawca z treści/tonu/tempa, klik znaku = wiadomość w polu (`web/cwturns.js`). PSK31 zmierzony: dobry do ok. −8 dB. CW Farnsworth zrobione 19.12 (`cw/gaps.go`: próg spacji wg typowej przerwy nadawcy; ×3 53→4%, cw-lab 44,5→44,3%, W1AW bez zmian). **Zasada Tomka 19.12: „najważniejsze nie zepsuć” – każda zmiana dekodera przechodzi bramkę przed/po** (CW: `cw/cwregr_test.go`, limity na komórkę). 3D (prośba Tomka 19.12, **domyślnie wł.**): linia S-metra chowa się tylko tam, gdzie zasłania ją mocniejsza wstęga (z perspektywą; `s3SmHide`, `s3SmOcc`/`s3SmVis` w `web/spec3dsm.js`). **FT8 druga runda zrobiona 19.12** (`ft8/subtract.go`): 77 nagrań 1048→1184 dekodów (WSJT-X 802→904/1298), nic nie zginęło, okno ≤0,4 s; bramka `ft8/ft8gate_test.go` + zapis `testdata/zloty.txt` (nowy zapis tylko świadomie: `FT8ZLOTY=1`). Uwaga: DT z ft8_lib ok. +0,15 s względem prawdy (wyświetlanego nie zmieniano – ewentualnie później).
- **Statystyki 18.12 (wgrane):** wykresy w czasie, karta „Dla sponsora” (opis PL/EN), okres do „od początku” – `netlify/lib/wzrost.mts`, `strona/staty/wzrost.js`. Dane w Netlify Blobs (magazyn `staty`) – wgranie strony ich nie kasuje; kod tylko dopisuje.
- **Źródła wejść (19.12, wgrane za zgodą Tomka):** `srcGroup` w `netlify/lib/staty.mts` (host z `document.referrer` → facebook/google/…/direct), karta „Skąd przychodzą”; bez znaczników `?z=` (decyzja Tomka). Jedno wejście „facebook” 19.12 = test Claude.
- **Licznik dzienny w statystykach (19.12, wgrane za zgodą Tomka, commit 3c523bf):** karta na górze `strona/staty/dzien.js` (dziś/wczoraj: nowe instalacje, działające, wejścia, „Pobierz” + tabela dni), `dailyRows` w `zestawienie.mts`; bez podwójnego kafelka „7 dni”. **Wykres godzinowy 19.12 (wgrane 19.12 za OK Tomka):** wejścia + „Pobierz” wg godziny polskiej (dziś/wczoraj/okres), godzina UTC w kluczu `hGG-` (`netlify/lib/godziny.mts`, `strona/staty/godziny.js`); starsze dane bez godziny.
- **Strona dla Google (18.12, wgrane za zgodą Tomka, commit 4460e6a):** `sitemap.xml`, `Sitemap:` w robots.txt, opis JSON-LD
  (`softwareVersion` = latest.json, test w `strona.test.mts`), tytuł/opis ze słowami „ham radio control software”, modele radiów,
  karta „Widmo 3D”. **Search Console założone 18.12** (konto Tomka, prefiks URL, tag HTML w index.html – nie usuwać; sitemap przesłana i odczytana); film YouTube z 3D;
  ogłoszenie 3.2.0 na reddit r/amateurradio, eHam/QRZ, grupach FB radiów. Ewentualnie własna domena.
- **Ostatnie wydanie publiczne: 3.2.0 (20.12.2026)**; wcześniej 3.1.0 (18.12.2026). Porządki w `2. aktualizacje` zrobione 18.12 (zrobione → `_zrobione 3.1.0`; otwarte: nowe radia Flex + IC-705, SCU-LAN10, audio).
  Zakres 3.1.0: widmo 3D (C1–C3), przesuwane okienka, „Co nowego”, opis 3D w instrukcjach PL/EN. Instalator do
  `sTRXdr_AI\5. Wersje testowe`, potem porządki w `_ 2. aktualizacje` (pokazać listę przed usunięciem).
- **Widmo 3D** (gałąź `claude/amazing-gates-uh7sos`; `web/spec3d.js`, okno „⚙ 3D” `web/spec3dui.js`, tabela `S3PAR`/`S3OPT`):
  przycisk „3D” obok CENTER/FIX, WebGL2 w miejscu wodospadu, mały wykres u góry, ukryte przy sweepie S-metra.
  Decyzje Tomka: AUTO 3D zawsze (suwak „Próg” tylko koryguje); wstęgi płaskie – jedna wstęga = jedna głębokość, bez
  wchodzenia w głąb (tylko spada); śledzenie stacji; pasek 3D (głębia, próg, VFO kolor/grubość/przezroczystość,
  efekty ogień/lód/iskry); znaki Clustera = spoty na wykresie (klik stroi VFO).
  **W fazie testów nowe pomysły tylko jako opcje w oknie „Regulacje 3D”, domyślnie wyłączone** („Zeruj” = wartości
  testowe Claude, „Kopiuj ustawienia” – Tomek wkleja tekst + zrzuty). Opcje: sklejanie wstęg w czasie (`s3Glue`),
  siatka głębi (`s3Grid`), kołysanie (`s3Sway`), cień (`s3Shadow`), oddal (`s3Far`), góry (`s3Mtn`), położenie VFO
  (`s3VfoP`), znaki przy wstędze (`s3Lbl`), Ctrl+mysz = punkt zbiegu (`s3Drag`).
  Wersje testowe: 3.0.6 (pierwsze 3D), **3.0.7** (SHA-256 931e016b…46de84, sklejone 18.12.2026 w `5. Wersje testowe\3.0.7`).
  Test 3.0.6 (17.12, film 80 m SSB, FT-710, `3. pliki do sTRXdr\Nagrywanie ekranu 2026-12-17 222213.mp4`, klatki
  w `…\klatki\`, skrypt `klatki.ps1`): na SSB głębia prawie niewidoczna (mowa rwie wstęgę na kropki); Tomek chce
  bardzo stabilnej głębokości (zbliżanie/oddalanie na minimum). Test 3.0.7 (18.12): **sklejanie wstęg (`s3Glue`) – Tomkowi
  bardzo się podoba** (kandydat na domyślnie włączone; ustalić wartość). Prośba: siatka z linii poziomych → dodane
  `s3GridR` (co ile wierszy) i `s3GridV` (jasność pionowych, 0 = same poziome).
  **Zestaw Tomka 18.12 („dobry kierunek” – punkt wyjścia dla domyślnych SSB w 3.1.0):** głębia 63, persp. 0,38,
  zbieg 50/−2, wiersz 0,5, punkt 1,26, jasność 1,8, próg 22, AUTO×1,5, wygł. 0, przerwa 3, brzegi 1, **pamięć 60**,
  zbliżanie 0,01, oddalanie 0,005, **sklejanie 30**, siatka 0, wykres 10%, **VFO tafla (cała głębia)** 7 px/31, mysz wł. W 3.0.7 sklejanie działa najwyżej tyle wierszy co „Pamięć stacji”;
  od następnej wersji sklejanie samo trzyma stację G wierszy. **Sklejanie = kierunek do dalszej pracy (Tomek: „sztos”);
  Decyzja Tomka 18.12: 3D liczy się praktycznie tylko na SSB (fonia) – pod SSB stroimy wartości
  domyślne, CW/FT8 drugorzędne. Tomek testuje SSB na innych pasmach po pracy, potem ustalamy domyślne.**
  Prośby 18.12 (zrobione jako opcje): „Głębia – co stoi w miejscu” (`s3Anch`: tył/przód; przód = kotwica A=1−kmax w `s3Proj`),
  siatka: warstwy w głąb (`s3GridZ`, przy 2+ krawędzie = „sześciany”), gęstość pionowych (`s3GridX`).
  Skala S-metra w głębi (`s3SmS`, `web/spec3dsm.js`, decyzja Tomka 18.12): kalibrowana prawdziwym S-metrem –
  regresja poziom widma w paśmie RX ↔ dBm z S-metra (S9=130), linijka w głąb na 20% szer./60% wys.; do oceny Tomka. **Domyślne 3D = zestaw Tomka 18.12 (SSB)** – ustawione, „Zeruj” wraca do nich.
  Prośba 18.12: tafla VFO szerokości pasma odbioru jak szkło (`s3VfoBw`: kreska/pasmo odbioru, `s3VfoR`: ramka delikatna/brak;
  domyślnie kreska), kolor VFO = pełna paleta (`c:1` w S3OPT → `input type=color`). Opis 3D w instrukcjach: rozdz. 12.6.
- **Analiza sweepu S-metrem (18.12):** ~4,3 pkt/s, punkt co ~11 s, na SSB stacje migają (ograniczenie CAT); ryzyko AGC zawyża puste miejsca –
  możliwa poprawka AGC FAST (`GT01;`) na czas porcji. Kodu nie zmieniono (Tomek: „wszystko działa”).
- **Przegląd Hamlib (18.12):** kod OK, test z prawdziwym rigctld (`drv_hamlib_real_test.go`, `apt install libhamlib-utils`); moc maks. z `\power2mW`,
  odrzucone PTT → `hl_ptt_err`. `TestHamlibSwitchFT710` bywa niestabilny pod obciążeniem.
- **Bramka VAD AUTO (18.12, zrobione):** `web/vadauto.js`, przełącznik `rnnVadAuto` (domyślnie wył. = dźwięk bit w bit jak dawniej), test `vad_test.js` pkt 7.
- **Decyzja Tomka 18.12 (po /clear):** punkty „do sprawdzenia na radiu” (VAD AUTO, AGC sweepu, PSK31 FTDX, FM 10 m Icom)
  i otwarte zgłoszenia – **zamknięte, „wszystko działa”**. Nowe zadania: (1) **FT-891** (przeniesiony z 3.1.2) – czeka na
  instrukcję CAT – **zrobione 18.12: `drv_ft891.go` (profil `prof891`, lista allow + deny, `ft891Caps`), test `drv_ft891_test.go`, podpowiedź `catHint891` (9 jęz.), instrukcje PL/EN; do sprawdzenia na radiu (nikt z FT-891 jeszcze nie testował)** („FT-891 CAT Operation Reference Book”, 20 s., rigreference.com; pobrać ponownie do scratchpadu w nowej sesji); (2) **odczepiane moduły** – zakładkę (np. AUDIO) i widmo
  można wyjąć do osobnego okna na inny monitor; widmo z opcją pełnego ekranu.
- **Odczepiane moduły – etap 1 (widmo) zrobiony 18.12:** `web/modwin.js` – przycisk ⧉ (klik / wyciągnięcie poza okno),
  okno `?mod=spec` (bez audio/mikrofonu/PTT, `hello host:false`), ⛶ pełny ekran, ⤓ przypnij; magnes = okno zatrzymane 0,6 s
  nad miejscem widma; zamknięcie okna = powrót; ustawienia synchronizowane przez zdarzenie `storage`. Dalej: etap 2 zakładki,
  **Etap 2 (18.12) zrobiony:** zakładki DX, AUDIO, QMB, LOG, SWEEP (`MOD_TABS`) – ⧉ na pasku zakładek, okno `?mod=audio`…
  (maxFps 1), mierniki audio z głównego okna przez BroadcastChannel, „Start odbioru” wykonuje główne okno; magnes = prawy panel.
  **TX i EMISJE nie do odczepienia** (nadawanie; zasada Tomka: jeden moduł emisji naraz – przy zmianie trzeba wyłączyć poprzedni).
  **Etap 2b (18.12) zrobiony:** `web/modboard.js` – po odczepieniu widma w jego miejscu przyciski „Ułóż tutaj zakładki”
  (DX, AUDIO, QMB, LOG, SWEEP), kolumny równej szerokości, ✕ odkłada; **decyzja Tomka: nic automatycznie, tylko po kliknięciu**
  (układ tablicy nie jest zapamiętywany); powrót widma = zakładki wracają do prawego panelu.
  **Etap 3 (18.12) zrobiony:** `P.mods[m]={x,y,w,h}` (treść okna); po starcie (1,5 s) program sam otwiera zapamiętane okna
  (`--disable-popup-blocking` w `browserArgs`, `window.go`, test `window_args_test.go`); drugi monitor: przy pierwszym odczepieniu
  `getScreenDetails()` (zgoda Chrome „zarządzanie oknami”); zamknięcie modułu X = zapomnij, zamknięcie głównego okna = zapamiętaj.
  Pełnego ekranu nie przywracamy (wymaga kliknięcia). Instrukcje PL/EN: 12.7. **Do sprawdzenia przez Tomka na 2 monitorach.**
- **Zgłoszenie SQ9PG (macOS + IC-7300MK2, 18.12) – ROZWIĄZANE:** port USB A (CI-V); widmo w SCROLL-C podaje krawędzie zamiast środka+spanu →
  poprawka `scopeData` + test `TestIC7300MK2ScrollCEdges` (trafi do następnej wersji); ponawianie tylko 27 11 01 (MENU nie znika); podpowiedzi MK2.
  Instrukcje producenta: rigreference.com / northcom.se (hosty w środowisku „sTRXdr”), poza repo.

## Plan dalej

- **3.2.0 – WERSJA TESTOWA dla Tomka (19/20.12, „zostawiam Cię, zrób rzetelnie wszystko do 3.2”):** FT4 (osobna zakładka
  EMISJE, przestraja radio jak FT8, sloty 7,5 s, log MFSK/FT4), PSKR (PSK Reporter + RBN, zakładka obok DX, do odczepienia),
  tablica po odczepionym widmie: AUDIO zawsze pierwsza + PSKR + FT4; „beta” zdjęta z programu i instrukcji (strona/`latest.json`
  dopiero przy publikacji); instrukcje PL/EN 3.2.0 + opis każdej opcji 3D, PDF z klikalnym spisem i zakładkami (`docs/pdf.py`).
  **Decyzje Tomka:** darczyńcy dopisani na samym końcu przed budową publiczną; **sumy SHA-256 Tomkowi nie podawać** (sprawdzam sam);
  po budowie spisać wnioski i pytania. Flex/IC-705 pominięte (brak sprzętu i instrukcji CAT). Przypisanie zestawu audio do emisji – później.

- **Tempo wydań (decyzja Tomka 18.12):** 3.2.0 bez pośpiechu – ostatnio „codziennie nowa wersja”, ludzie tego nie lubią.
  Pracujemy spokojnie, zbieramy zmiany, publikacja dopiero po całym zakresie i testach Tomka.
  **3.2 (18.12):** instrukcje CAT wszystkich radiów pobrane (FT-710 z yaesu.com; kopia `sTRXdr_AI\4. BACKUP\strxdr\docs`; hosty rigpix.com,
  www.ure.es, www.yaesu.com). Suwaki RF/SQL zrobione 18.12, 19.12 zamienione na jeden „RF/SQL” (niżej). **Zestawy audio = tylko filtry programu (`P.dsp`),
  bez ustawień radia (DNR)** – ludzie wymieniają się zestawami między radiami. DNR zostaje w kopii radia (przywracanie po FT8/CW).
  **Zestawy audio zrobione 18.12 (decyzja Tomka):** przyciski ⤒ Eksport / ⤓ Import / 📁 folder na górze AUDIO; pliki `*.sTRXdr`
  (JSON: typ, wersja, utc, opis, dsp) w `dataDir()/zestawy-audio`; eksport = data/godz. UTC + opis od użytkownika; import = lista
  z folderu (też pliki od kolegów), bierze tylko znane klucze `PD.dsp` o tym samym typie. Zapis/folder tylko z tego komputera.
  Sprawdzone w Chromium. Później: przypisanie zestawu do emisji, galeria na stronie.
  **Zasada Tomka 18.12: nowe przyciski/wiersze NIE na górze paneli** („każdy jest przyzwyczajony”) – zestawy audio na samym dole AUDIO
  (pod „Nagraj odbiór”). **Zestawy widma zrobione 19.12** (prośba Tomka): okno ⚙ 3D, wiersz „Pliki” ⤒ Eksport / ⤓ Import / 📁 (`zestawy-widma`, typ `zestaw-widma`; `zestawy.go` `?r=widmo`) – pliki widma i audio rozpoznawane po typie, nie mieszają się (test `TestZestawRodzaje`).
  **Decyzja Tomka 18.12: VFO w 3D domyślnie „gruba szklana tafla” (grubość kreski, `s3VfoBw=slab`)**, kreska i szkło pasma odbioru do wyboru.
  Pytania z sieci: HRD + FTDX10 – serwer rigctld HRD nie pomoże (wirtualny COM po 3.2, jeśli popyt); SDR jako sam odbiornik (RTL/FUNcube/SDRplay z dźwiękiem) – dziś nie, SDR tylko widmo.
  **Serwer CAT – wymagania obiecane M. Kleinowi 19.12:** wielu klientów naraz (JTDX + Log4OM), split (Fake It i Rig), PTT przez `ptt.go`, bez nadpisywania ustawień radia, widmo bez przerw; przed wydaniem test z JTDX.
  **Serwer CAT zrobiony 19.12 (start na prośbę Tomka):** `catsrv.go` + `catsrvcmd.go`, włącznik na dole Ustawienia → CAT (port 4532),
  instrukcje PL/EN 6.3; testy (też prawdziwy `rigctl` 4.5.5, apt `libhamlib-utils`). **Do sprawdzenia przez Tomka: JTDX/WSJT-X + FT-710
  (Test CAT, Test PTT na sztucznym obciążeniu, split Fake It i Rig), potem M. Klein (IC-7300, JTDX + Log4OM).**
  **Suwak proporcji VFO (prośba Tomka 19.12, zrobione):** Ustawienia → Wygląd „Wielkość VFO-A ↔ VFO-B” – środek = oba 32 px (maksimum), na boki maleje jeden (do 14 px), domyślnie 28 = jak dotąd (32/24 px); `web/vfosize.js`, „Zeruj wygląd” wraca do 28.
  **Mniejsze ekrany (zgoda Tomka 19.12, zrobione):** program układa się jak na dużym ekranie (baza 1600×860) i równo pomniejsza (`web/autoscale.js`); Full HD bez zmian; „Skala interfejsu” = ręczna poprawka; okna modułów bez pomniejszania. Sprawdzone 1920/1440/1366/1280 – bez przewijania w bok.
  **Głośność radia AF (prośba Tomka 19.12, zrobione):** suwak AF w Odbiornik (radio) pod DNF/NAR („Tłumacz” 19.12 obok WIDTH/SHIFT); **układ Odbiornika (decyzja Tomka 19.12):** AGC, NB|DNR, AF (guzik wycisza: AG=0, ponownie przywraca), RF|SQL (nieaktywne podpisy-guziki), DNF|NAR na dole – równe kolumny, wysokość panelu bez zmian („nic się nie poprzesuwa”); wartości przy suwakach (`web/slval.js`; górny pasek bez), FTDX101D: M i S w jednej linii, reszta jeden; synchronizacja radio ↔ program przez odpytywanie (`AG0;`/`AG1;`/`RG0;`/`SQ0;` w `pollMid`, co ~2 s – decyzja Tomka 19.12: zostaje 2 s, szybciej = mniej płynny S-metr; fokus suwaka nie blokuje odczytu), poza kopią radia. Do sprawdzenia na FTDX101D: czy dźwięk USB w programie zależy od pokrętła AF (menu radia).
  **HOLD widma (decyzja Tomka 19.12, zrobione):** CURSOR radia nie wraca (ramka nie podaje początku zakresu); przycisk HOLD obok CENTER/FIX = stały wycinek liczony w programie (radio w CENTER; decyzja Tomka: program sam daje radiu span 2× szerszy – SS05 +1, przy wyłączeniu −1 – i pokazuje wybrany span; przeskok przy brzegu 5%), FIX wyłącza HOLD; `web/hold.js`. Do oceny Tomka w wersji testowej.
  **Profile radiostacji (prośba Tomka 19.12, zrobione):** dół Ustawienia → Radio „Zapisz jako profil” / Przełącz / 🗑, szybka lista na górnym pasku obok „Połącz CAT” (tylko przy 2+ profilach – jedno radio = bez zmian); profil = radio, CI-V, widmo/SDR, Hamlib, CAT (port/prędkość/RTS/auto), port CW, RIG/ANT/PWR; profil w użyciu zapisuje się sam przy przełączeniu; blokada przy TX i włączonym module; sweep wymaga ponownej zgody; `rigprof.go`, `web/rigprof.js`. Do oceny Tomka.
  **Regulacje 3D – uproszczenie (decyzje Tomka 19.12):** Kołysanie i Cień wyrzucone z kodu; zostają w oknie: punkt zbiegu poziomo (suwak % + lista – „fajnie widzieć bokiem”), Pamięć stacji, Sklejanie; ok. 17 rzadkich opcji schowanych (`h:1`, wartość zostaje z P); obrazek punktu zbiegu na górze okna (`web/spec3dvp.js`). **Zrobione też 19.12:** grupy opcji, Zestawy (Zapisz/Wczytaj/🗑, `P.s3Sets`, zapisują też schowane; gotowy „SQ9TN 19.12” = zestaw Tomka) + Zeruj; „Górny wykres w 3D” → ukryj (`s3Graph`, klasa `body.s3ng`); klik znaku Clustera w 3D = częstotliwość i emisja spotu (`spotClick`); **19.12 wieczór:** znaki Clustera znów domyślnie wł. (raz włączone wszystkim, `s3LblV2`), przy wstędze albo na samej górze, bez nachodzenia; ramka częstotliwości nad VFO przy samym 3D (`s3VfoF`); skala S lustrzana + linie poziome, **stała S1…S9+60** (decyzja Tomka 19.12: wcześniej skakała z poziomami widma) + linia S-metra w kolorze `s3SmC` (domyślnie zielony, opadanie jak wskazówka), kalibracja usunięta; „Wysokość wiersza” 0,5–1,0 co 0,05. Do oceny Tomka.
  **Decyzja Tomka 19.12 (ostatecznie): JEDEN suwak „RF/SQL”** na całą szerokość w Odbiorniku (pod AF; w AUDIO brak) – w wielu radiach to jedna gałka; suwak idzie za tym, co ostatnio zmieniło się w radiu (RG0 albo SQ0, odpytywanie co ~2 s), i ustawia to samo; na start RF (`web/rfsql.js`, `rsqPick`).
  Pomysł Tomka: **auto RF Gain** (obcina zbędny szum) – do omówienia po zestawach.
  Pomysł Tomka 18.12: **konsola użytkowników** (znaki, udostępnione zestawy, proste wiadomości) – po 3.2; zacząć od galerii zestawów.
- **3.2.0 – zakres (decyzja Tomka 18.12, „to kolejna wersja”):** (1) czarna skrzynka (zrobione, commit af208ef);
  (2) zestawy audio (`P.dsp`, eksport/import, gotowe na stronie; rekomendacja: zestaw można przypisać do emisji);
  (3) RBN/PSKReporter; (4) FT4; (5) nowe radia Flex, IC-705 = nowe bety; (6) **beta zdjęta ze wszystkiego** (Linux, macOS,
  radia FTDX10/FTDX3000/IC-7300MK2/IC-7610/FT-891/Hamlib; pliki bez `-beta`, `LABEL` w build-linux.sh, strona, `latest.json`,
  instrukcje) – błędy naprawiamy w locie; (7) **serwer CAT** (udawany rigctld TCP 4532, „Hamlib NET rigctl” w JTDX/WSJT-X/Log4OM) – **OBOWIĄZKOWO w 3.2 (decyzja Tomka 18.12;
  obiecane użytkownikowi: IC-7300 + Win11, JTDX i Log4OM v2 przez OmniRig; chce sTRXdr jako widmo/panel obok nich)**.
  OmniRig nieobsługiwany; FT8/log/audio TX w sTRXdr są niezależne (moduł wł. ręcznie, log bierny, TX tylko z PTT programu);
  (8) **porządek w „Regulacjach 3D”** – wyrzucić ok. połowy opcji (prawie bez efektu / trudne w użyciu; listę pokazać Tomkowi).
  **Ustalenie 18.12 (tor audio emisji cyfrowych):** odbiór – dekodery FT8/PSK/RTTY/SSTV/CW biorą dźwięk PRZED filtrami (`raw16`;
  CW opcja `cwRaw`), głośnik/skrzynka po filtrach. Nadawanie – FT8/PSK/RTTY/SSTV (ramka 'T', `ft8Play` → `keyGate`) idą PRZEZ
  filtr TX 120–2900 Hz i kompresor TX (gdy wł.) jak mikrofon. **Poprawione 18.12 (zgoda Tomka):** cyfra przez `digGate` prosto do wyjścia
  (bez filtra/kompresora programu; PROC radia jak dotąd PL001), mikrofon i F1–F4 bez zmian; test `testdata/txdigi_test.js`.
  Pomiar Chrome: stara droga podbijała do +1,3 dB → nowa do 1,7 dB ciszej (moc może lekko spaść przy ustawieniu „na styk”).
  **Decyzja Tomka 18.12: tylko w wersjach testowych, do 3.2.0 nie na siłę** – Tomek porówna PO/ALC FT8; bez potwierdzenia cofnąć (commit ec2861d).
  Poza 3.2 (później): profile radiów, rotor, SCU-LAN10, doradca pasma, płynny S-metr Wear.
- **3.3.0 (decyzja Tomka 18.12):** „Asystent fonii”: napis z mowy (whisper) do fragmentu z czarnej skrzynki (cofanie odbioru JUŻ JEST: `audio.go` bb 60 s, ⏪ 10/30 s), znak z fonii
  → podświetlenie + dane + pole logu, podpisane stacje na wodospadzie/3D, powiadomienia na zegarku/w aucie (nowy DXCC, lista znaków).
  **Decyzja Tomka 21.12: DXCC (lista zaliczonych krajów, „nowy DXCC”) czeka – do przemyślenia, nie zaczynać.** Stan: import ADIF jest,
  liczenia krajów z logu i potwierdzeń (LoTW) w programie brak.


## Pułapki

- Nie wymyślać komend CAT – tylko instrukcje producenta (backup `strxdr/docs*`). S-metra nie zmieniać bez polecenia.
- Przy edycji JS uważać na sklejone linie.
- Backup pracy z Grokiem na PC Tomka: `sTRXdr_AI\_ 4. BACKUP` (`PRZEKAZANIE.md`, `USTALENIA.md` – prywatne, nie
  publikować). W prywatnym repo Groka `strxdr/src` jest **stash z wycofaną pracą nad S-metrem – nie ruszać**.
- Zgłoszenia i pomysły Tomka: `sTRXdr_AI\___________\` oraz `_ 1. zgłoszenia błędów`, `_ 2. aktualizacje` – prywatne.
- CW DTR (zgł. 5): decyzja Tomka – zostaje odczyt + prośba o DTR (komunikat już uzupełniony).
