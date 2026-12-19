# Ustalenia z Tomkiem (SQ9TN) – praca z Claude

Plik dla Claude: przeczytaj na początku każdej sesji. Ostatnia aktualizacja: 2026-12-18.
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
  (zrzuty w `docs/zrzuty`); instrukcja PDF na końcu; zawsze sprawdzić wersję exe w instalatorze.
- Środowisko chmurowe **„sTRXdr”** (otwarte `dl.google.com`, `uploads.github.com`, `api.netlify.com`) – do budowy
  i publikacji zaczynać sesję w nim, nie w „Default”.
- **Wersje testowe Windows** przekazujemy przez Dysk Google `sTRXdr/` w częściach (`.czesc0-2`, limit złącza ~7 MB),
  sklejane na PC (`cat`) do `sTRXdr_AI\5. Wersje testowe\X.Y.Z` + kontrola sumy SHA-256.

## Bieżąca praca (aktualizuj po każdym etapie)

- **3.1.0 OPUBLIKOWANE 18.12.2026** (OK Tomka): `main` = 9408617, GitHub Release `v3.1.0` (9 plików, skrypt `%TEMP%\strx-wydanie-3.1.0\wydaj.ps1` uruchamia Tomek sam – `git credential fill` nie działa z sesji Claude), strona Netlify z czystego folderu (deploy przez narzędzie Netlify MCP + `npx @netlify/mcp`), linki 200, `latest.json` 3.1.0. Pliki: Dysk `sTRXdr/wydanie-3.1.0`, `paczka/release-3.1.0`.
  (+ `paczka/release-3.1.0-opis.md`), instalator SHA-256 d4c1e0cf…059ad2 na Dysku `sTRXdr/` w 3 częściach (.czesc0-2; stare w koszu);
  testy + `-race` OK; APK bez zmian (Gradle up-to-date). Tomek chce wrzucić na stronę od razu.
  APK klucz OK; strona (3.1, FT-891) i `latest.json` gotowe, test strony: numer krótki dla X.Y.0.
  Decyzja Tomka 18.12: w 3.1.0 okno „⚙ Regulacje 3D” ze WSZYSTKIMI opcjami dla wszystkich („niech każdy ustawi po swojemu”),
  domyślne = zestaw Tomka 18.12; szkło VFO (`s3VfoBw`) i skala S (`s3SmS`) domyślnie wył.
  Test Tomka 18.12: **zakładka SWEEP usunięta z prawego panelu PC** (była od 3.0.3; sweep tylko z Ustawień, przyciski nad widmem;
  telefon bez zmian), commit fd86a50 – **wymaga ponownej budowy 3.1.0** (zebrać uwagi z testu, potem jedna budowa).
  Test Tomka 18.12: 3D + FIX – stacja przy brzegu obok kreski VFO (perspektywa) → opcja `s3CxV` „Punkt zbiegu – poziomo”:
  za VFO (domyślnie) / stały, commit ff9ffac. NR AI na FTDX101D „nic nie robi” – podejrzenie: cichy sygnał + AGC; czeka na test kolegi (AGC wył.).
  Dalej 18.12 (do tej samej budowy): VAD AUTO „walczy, wycina” → bez nauki szumu w czasie mowy (3 ramki → 1,5 s) +
  poziomy AUTO 10/15/20/30/40 dB (`rnnVadLv` 1–5, domyślnie 20; maks. 40 dB – decyzja Tomka), commit 0cec65c; 3D: kolor dalszej krawędzi
  szklanej tafli VFO (`s3VfoC2`, domyślnie żółty), tafla już po stronie LSB/USB (passband); tablica zakładek: wszystkie
  (DX, AUDIO, TX, EMISJE, QMB, LOG; bez SWEEP), EMISJE z przełącznikiem modułów, `paneVis()`, commit 0b68fcb.
  **Decyzja Tomka 18.12 wieczór: nowe domyślne 3D = jego zestaw** (głębia 53, persp. 0,23, zbieg 50/0, punkt 1,3, jasność 1,75,
  próg 21, wygł. 2, przerwa 5, brzegi 5, sklejanie 50, VFO szkło `rx` bursztyn #ff9a3c 12 px/35; siatka wył. 52/19/3/×3);
  nowe opcje: `s3CxV`=za VFO, `s3VfoC2`=biały (żółty za podobny do bursztynu).
  Test 18.12: odczepione okno „wylatuje na cały ekran” → okno dostaje rozmiar elementu z programu (`&g=` w adresie,
  `modFixSize` poprawia zmaksymalizowane okno, `modSavedOk` nie przywraca pełnego ekranu, całe okno na ekranie).
- **Czarna skrzynka – rozbudowa (18.12, do następnej wersji testowej; prośba Tomka: „ma być dopracowana”):** odsłuch bez live
  (`bbMute` w worklecie, nagrywanie trwa), ■ LIVE, sam powrót po końcu, PTT/wył. audio kończy; okno ▤: pasek 60 s (klik/zaznaczenie),
  0,75×, pętla; **🔒 Zabezpiecz = lista nagrań z opisem (z automatu data/godz. UTC + częstotliwość/emisja)**, ▶/💾/🗑 (`blackbox.go`,
  `web/blackbox.js`, 9 języków, instrukcje PL/EN). Sprawdzone w Chromium ze sztucznym mikrofonem. **Do oceny Tomka na radiu.**
  Później: skrzynka na telefonie, skrót klawiszowy, napisy z mowy (3.3).
- **Nowy link kawy 19.12 (decyzja Tomka: po cichu, wersja zostaje 3.1.0):** `https://buymeacoffee.com/strxdr` wszędzie (commit 60b2242; dla 3.1.0 gałąź lokalna `claude/kawa-3.1.0` = tag v3.1.0 + link). Przebudowane: exe/instalator, AppImage, macOS, PDF (Android/Wear bez zmian). Pliki na Dysku `sTRXdr/kawa-3.1.0` + `podmien.ps1` (uruchamia Tomek – sesja nie może zmieniać wydań). **ZROBIONE 19.12:** Tomek podmienił 6 plików w wydaniu v3.1.0 (`podmien.ps1`), wszystkie 9 sum OK; strona Netlify wgrana (link + `latest.json`), linki 200.
- **Statystyki 18.12 (wgrane):** wykresy w czasie, karta „Dla sponsora” (opis PL/EN), okres do „od początku” – `netlify/lib/wzrost.mts`, `strona/staty/wzrost.js`. Dane w Netlify Blobs (magazyn `staty`) – wgranie strony ich nie kasuje; kod tylko dopisuje.
- **Źródła wejść (19.12, wgrane za zgodą Tomka):** `srcGroup` w `netlify/lib/staty.mts` (host z `document.referrer` → facebook/google/…/direct), karta „Skąd przychodzą”; bez znaczników `?z=` (decyzja Tomka). Jedno wejście „facebook” 19.12 = test Claude.
- **Licznik dzienny w statystykach (19.12, wgrane za zgodą Tomka, commit 3c523bf):** karta na górze `strona/staty/dzien.js` (dziś/wczoraj: nowe instalacje, działające, wejścia, „Pobierz” + tabela dni), `dailyRows` w `zestawienie.mts`; bez podwójnego kafelka „7 dni”.
- **Strona dla Google (18.12, wgrane za zgodą Tomka, commit 4460e6a):** `sitemap.xml`, `Sitemap:` w robots.txt, opis JSON-LD
  (`softwareVersion` = latest.json, test w `strona.test.mts`), tytuł/opis ze słowami „ham radio control software”, modele radiów,
  karta „Widmo 3D”. **Search Console założone 18.12** (konto Tomka, prefiks URL, tag HTML w index.html – nie usuwać; sitemap przesłana i odczytana); film YouTube z 3D;
  ogłoszenie 3.2.0 na reddit r/amateurradio, eHam/QRZ, grupach FB radiów. Ewentualnie własna domena.
- **Ostatnie wydanie publiczne: 3.1.0 (18.12.2026).** Porządki w `2. aktualizacje` zrobione 18.12 (zrobione → `_zrobione 3.1.0`; otwarte: nowe radia Flex + IC-705, SCU-LAN10, audio).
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
- **Analiza sweepu S-metrem (18.12, symulacja: 80 m, 7 stacji SSB z mową jfk.wav, harmonogram jak `sweep.go`):** ~4,3 pkt/s,
  punkt odświeżany co ~11 s (50 kHz, krok 1 kHz), 85–90% wierszy wodospadu identycznych (pionowe pasy) – ograniczenie CAT.
  Na SSB pojedynczy odczyt 60 ms trafia w przerwy mowy → stacje migają/znikają. **Ryzyko AGC:** jeśli S-metr radia
  opada z AGC po przestrojeniu, puste miejsca zawyżone (FAST ~+1 S, SLOW ~+5 S – pasmo „pełne”). Kodu NIE zmieniono;
  czeka na sprawdzenie przez Tomka na radiu (AGC SLOW vs FAST przy silnej stacji). Możliwa poprawka: AGC FAST (`GT01;`)
  na czas porcji. Skrypt symulacji był w scratchpadzie (nietrwały).
- **Przegląd Hamlib (18.12):** kod poprawny; testy przechodzą, także z prawdziwym rigctld 4.5.5 (`apt install libhamlib-utils`):
  nowy `drv_hamlib_real_test.go` (13 emisji, moc, PTT, S-metr, strojenie sweepu). **Poprawione (decyzja Tomka 18.12):** (1) moc maks. radia z rigctld
  `\power2mW` przy połączeniu (Init; brak odpowiedzi = 100 W; ponad moc radia – odmowa jak dotąd); (2) odrzucone PTT →
  komunikat `hl_ptt_err` we wszystkich oknach (8 języków). Test `drv_hamlib_power_test.go`. Otwarte: rigctld bez `-P`;
  `TestHamlibSwitchFT710` bywa niestabilny pod obciążeniem (także przed zmianą – start FT-710, MD pusty po 3 s). Zgłoszenie FTDX101 „NR AI szumi”: audio bez zmian od 3.0.3, bramka VAD na 0%.
- **Bramka VAD AUTO (decyzja Tomka 18.12, zrobione):** `web/vadauto.js` – próg = VAD szumu (średnia+3σ+0,1, 0,35–0,85),
  głębokość = 40 dB − (mowa − szum) na wejściu bramki (po mikserze), 0–40 dB; przełącznik `rnnVadAuto` (domyślnie wył.),
  przy suwaku „AUTO −x dB”. Wył. = dźwięk bit w bit jak przed zmianą (sprawdzone). Test: `testdata/vad_test.js` pkt 7.
  Instrukcje PL/EN 13.2.1. Do oceny Tomka na prawdziwym szumie pasma (syntetyczny biały szum RNNoise usuwa prawie całkiem).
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
- **Zgłoszenie SQ9PG (Paweł, 18.12): macOS + IC-7300MK2** – brak wodospadu, reszta działa; program zaleca prędkość CI-V,
  której nie ma w menu radia. **Poprawione 18.12** (instrukcja CI-V MK2 z northcom.se: USB-C, prędkość tylko dla [REMOTE],
  brak Unlink): osobne podpowiedzi MK2 (`catHintMK2`, `scMk2`, `icScopeNoData`), test `drv_ic7300mk2_hint_test.go`.
  Format danych widma 27 00 w MK2 = IC-7300 (11 części, 475 pkt) – przyczyna braku wodospadu nieznana, **czeka na
  dziennik CAT od Pawła** (i czy w programie wybrany model „IC-7300MK2”). Zdjęcie od Pawła 18.12: menu MK2 „CI-V Baud Rate”
  = 4800 / 9600 / 19200 / Auto (u niego Auto) – zgodne z instrukcją (prędkość tylko dla [REMOTE]); poprawione podpowiedzi pasują.
  Dziennik Pawła 18.12 (3.0.5, macOS, model MK2, port `/dev/cu.usbmodem1103`, 19200): **radio nie odpowiada** (fa=0, md/id puste,
  lastRx 168 s). Trop: port USB (B) (fabrycznie RTTY Decode) zamiast USB (A) = CI-V. Poproszony o drugi port (`…1101`). **Potwierdził 18.12: port 1101 (USB A, 0C26:0052) – częstotliwość działa, wodospadu nadal brak.** Parser ramek MK2 sprawdzony testem `drv_ic7300_scope_test.go` (475 pkt OK) → radio najpewniej nie wysyła 27 00; prośba do Pawła: CI-V Transceive = ON, widmo widoczne na ekranie radia. Auto-wybór portu: bez zapisanego portu program już wybiera …1101 (sortowanie nazw) – zmiana niepotrzebna. Paweł: Transceive ON – nadal brak widma; **MENU radia znika po ~0,5 s przy połączonym programie** → poprawione: ponowienie co 2 s wysyła tylko 27 11 01 (bez 27 10 01 „Scope ON”). Atrapa MK2: w odpytywaniu same odczyty. Czekamy na `~/Library/Application Support/sTRXdr/sTRXdr-diag.txt` (surowe bajty z 2 min po połączeniu). **Decyzja Tomka 18.12: bez budowy wersji testowej, dopóki nie przyjdzie ten dziennik.** **Dziennik przyszedł 18.12 – PRZYCZYNA ZNALEZIONA:** radio wysyła widmo (11 części), ale w trybie SCROLL-C (02) podaje krawędzie (14,137–14,337 MHz), a program brał je za środek+span → zakres ujemny → odrzucone. Poprawka w `scopeData` (SCROLL-C = krawędzie, chyba że druga liczba < pierwszej), test z prawdziwą ramką `TestIC7300MK2ScrollCEdges`. To samo dotyczyłoby IC-7300 w SCROLL-C. **Paweł potwierdził 18.12: po przełączeniu widma w radiu na CENTER wodospad „działa elegancko” (3.0.5) – przyczyna potwierdzona; poprawka SCROLL-C trafi do następnej wersji.**
  Jeśli potwierdzi – auto-wybór portu A dla MK2 na macOS (z testem). Instrukcje producenta pobieramy z rigreference.com / northcom.se (hosty dodane do środowiska
  „sTRXdr”), trzymamy poza repo (scratchpad).

## Plan dalej

- **Tempo wydań (decyzja Tomka 18.12):** 3.2.0 bez pośpiechu – ostatnio „codziennie nowa wersja”, ludzie tego nie lubią.
  Pracujemy spokojnie, zbieramy zmiany, publikacja dopiero po całym zakresie i testach Tomka.
  **Kolejność 3.2 (18.12):** najpierw suwaki **SQL i RF Gain** radia w zakładce AUDIO (decyzja Tomka), potem zestawy audio
  (zapisują całe `P.dsp`, SQL/RF NIE – to ustawienia radia). Formaty: IC-7300 `14 02`/`14 03` 0000–0255 (Full Manual s. 19);
  FT-891 `RG0` 000–030, `SQ0` 000–100 (CAT 1710-B). **Czeka na instrukcje CAT FT-710, FTDX101, FTDX10, FTDX3000** (brak w sieci –
  Tomek wrzuca na Dysk `sTRXdr/`). Pokrętło w radiu: wygrywa ostatnia zmiana, suwak programu idzie za odczytem z radia.
  **Zrobione 18.12:** suwaki RF/SQL (`web/rfsql.js`, %; wiersz tylko gdy radio poda wartość), wszystkie instrukcje CAT pobrane
  (FT-710 z yaesu.com; hosty rigpix.com, www.ure.es, www.yaesu.com w środowisku). **Decyzje Tomka:** RF/SQL poza kopią
  i przywracaniem (`backupSkip`); **zestawy audio = tylko filtry programu (`P.dsp`), bez ustawień radia (RF, SQL, DNR)** –
  ludzie będą się wymieniać zestawami między różnymi radiami. DNR zostaje w kopii radia (przywracanie po FT8/CW).
  **Zestawy audio zrobione 18.12 (decyzja Tomka):** przyciski ⤒ Eksport / ⤓ Import / 📁 folder na górze AUDIO; pliki `*.sTRXdr`
  (JSON: typ, wersja, utc, opis, dsp) w `dataDir()/zestawy-audio`; eksport = data/godz. UTC + opis od użytkownika; import = lista
  z folderu (też pliki od kolegów), bierze tylko znane klucze `PD.dsp` o tym samym typie. Zapis/folder tylko z tego komputera.
  Sprawdzone w Chromium. Później: przypisanie zestawu do emisji, galeria na stronie.
  **Zasada Tomka 18.12: nowe przyciski/wiersze NIE na górze paneli** („każdy jest przyzwyczajony”) – zestawy audio na samym dole AUDIO
  (pod „Nagraj odbiór”). **Zestawy widma** – ta sama zasada (eksport/import/folder, UTC + opis) – w toku.
  **Decyzja Tomka 18.12: VFO w 3D domyślnie „gruba szklana tafla” (grubość kreski, `s3VfoBw=slab`)**, kreska i szkło pasma odbioru do wyboru.
  Pytania z sieci: HRD + FTDX10 – serwer rigctld HRD nie pomoże (wirtualny COM po 3.2, jeśli popyt); SDR jako sam odbiornik (RTL/FUNcube/SDRplay z dźwiękiem) – dziś nie, SDR tylko widmo.
  **Serwer CAT – wymagania obiecane M. Kleinowi 19.12:** wielu klientów naraz (JTDX + Log4OM), split (Fake It i Rig), PTT przez `ptt.go`, bez nadpisywania ustawień radia, widmo bez przerw; przed wydaniem test z JTDX.
  **Serwer CAT zrobiony 19.12 (start na prośbę Tomka):** `catsrv.go` + `catsrvcmd.go`, włącznik na dole Ustawienia → CAT (port 4532),
  instrukcje PL/EN 6.3; testy (też prawdziwy `rigctl` 4.5.5, apt `libhamlib-utils`). **Do sprawdzenia przez Tomka: JTDX/WSJT-X + FT-710
  (Test CAT, Test PTT na sztucznym obciążeniu, split Fake It i Rig), potem M. Klein (IC-7300, JTDX + Log4OM).**
  **Suwak proporcji VFO (prośba Tomka 19.12, zrobione):** Ustawienia → Wygląd „Wielkość VFO-A ↔ VFO-B” – środek = oba 32 px (maksimum), na boki maleje jeden (do 14 px), domyślnie 28 = jak dotąd (32/24 px); `web/vfosize.js`, „Zeruj wygląd” wraca do 28.
  **Mniejsze ekrany (zgoda Tomka 19.12, zrobione):** program układa się jak na dużym ekranie (baza 1600×860) i równo pomniejsza (`web/autoscale.js`); Full HD bez zmian; „Skala interfejsu” = ręczna poprawka; okna modułów bez pomniejszania. Sprawdzone 1920/1440/1366/1280 – bez przewijania w bok.
  **Głośność radia AF (prośba Tomka 19.12, zrobione):** suwak AF w Odbiornik (radio) obok „Tłumacz”, FTDX101D: M i S w jednej linii, reszta jeden; synchronizacja radio ↔ program przez odpytywanie (`AG0;`/`AG1;`), poza kopią radia. Do sprawdzenia na FTDX101D: czy dźwięk USB w programie zależy od pokrętła AF (menu radia).
  **HOLD widma (decyzja Tomka 19.12, zrobione):** CURSOR radia nie wraca (ramka nie podaje początku zakresu); przycisk HOLD obok CENTER/FIX = stały wycinek liczony w programie (radio w CENTER; decyzja Tomka: program sam daje radiu span 2× szerszy – SS05 +1, przy wyłączeniu −1 – i pokazuje wybrany span; przeskok przy brzegu 5%), FIX wyłącza HOLD; `web/hold.js`. Do oceny Tomka w wersji testowej.
  **Regulacje 3D – uproszczenie (decyzje Tomka 19.12):** Kołysanie i Cień wyrzucone z kodu; zostają w oknie: punkt zbiegu poziomo (suwak % + lista – „fajnie widzieć bokiem”), Pamięć stacji, Sklejanie; ok. 17 rzadkich opcji schowanych (`h:1`, wartość zostaje z P); obrazek punktu zbiegu na górze okna (`web/spec3dvp.js`). **Kolejka:** grupy opcji + Zapisz/Wczytaj/lista zestawów + Zeruj (zestaw zapisuje też schowane; gotowy zestaw Tomka 19.12: głębia 39, persp. 0,31, zbieg 56/55 stały, punkt 1,06, jasność 1,6, próg 27, AUTO 2,3, wygł. 0, przerwa 3, brzegi 2, pamięć 52, sklejanie 50, VFO rx, krawędź #ff4d3d, kotwica przód, znaki Clustera wł.); opcja wyłączenia górnego wykresu (samo 3D); klik w znak Clustera w 3D ma stroić na częstotliwość spotu, nie środek wstęgi.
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


## Pułapki

- Nie wymyślać komend CAT – tylko instrukcje producenta (backup `strxdr/docs*`). S-metra nie zmieniać bez polecenia.
- Przy edycji JS uważać na sklejone linie.
- Backup pracy z Grokiem na PC Tomka: `sTRXdr_AI\_ 4. BACKUP` (`PRZEKAZANIE.md`, `USTALENIA.md` – prywatne, nie
  publikować). W prywatnym repo Groka `strxdr/src` jest **stash z wycofaną pracą nad S-metrem – nie ruszać**.
- Zgłoszenia i pomysły Tomka: `sTRXdr_AI\___________\` oraz `_ 1. zgłoszenia błędów`, `_ 2. aktualizacje` – prywatne.
- CW DTR (zgł. 5): decyzja Tomka – zostaje odczyt + prośba o DTR (komunikat już uzupełniony).
