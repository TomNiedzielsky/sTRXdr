# Ustalenia z Tomkiem (SQ9TN) – praca z Claude

Plik dla Claude: przeczytaj na początku każdej sesji. Ostatnia aktualizacja: 2026-12-28.
Tomasz (SQ9TN) nie jest programistą: tłumacz prosto, dawaj jedną rekomendację.
Historia sprzed 18.12.2026 (szczegóły etapów A/B, wydanie 3.0.5, przegląd repo): `git log` tego pliku.

## Zasady pracy

- **Nie zepsuć tego, co działa.** Myśl dwa razy; testy przed i po każdej zmianie; gdy coś niejasne – pytaj Tomka.
- **Testuje tylko Tomasz**, program jest u ludzi, Claude się nim opiekuje: zmiany małe i ostrożne, każda poprawka
  z testem, zgłoszenia użytkowników najpierw odtworzyć testem. Błędy mają pierwszeństwo przed nowościami.
- **Poprawki ≠ budowanie.** Poprawka = kod + testy (`cd src && CGO_ENABLED=1 go test ./...`) + commit na gałęzi
  roboczej. Bez instalatorów, bez zmiany wersji, bez publikacji. Na `main` tylko za zgodą Tomka.
  Testów Go z pakietu głównego nie dzielić na części (28.12): wspólne ustawienia i kolejność dają fałszywe błędy (`TestSimSweep303`, `TestTranslatorRetryNetwork`, `TestUpdateBlockedDuringTX`).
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
- **Żadnych zdjęć, zrzutów i grafik do publikacji (strona, wydanie, posty) bez pokazania Tomkowi i jego zgody (decyzja 22.12).**
  Wyjątek: instrukcje – tam obrazki bez pytania, byle dobrze tłumaczyły opis (Tomek 22.12); obecne obrazki 3D zostają.
  Obrazek 3D z danych testowych (`widmo-3d.webp`, sekcja „Co nowego”) usunięty z kodu strony; zniknie z niej przy najbliższej aktualizacji strony.
- **Zrzuty dla Tomka: zawsze całe okno w Full HD (1920×1080).** Zrzuty 3D tylko z danych testowych / z klatek Tomka.
- **Komputer Tomka (decyzja 23.12: „nie musisz w przyszłości pytać, jak komputer mam włączony, używaj go jak swojego”):** gdy jest podłączony, używać go do pracy przy sTRXdr bez pytania,
  także zapisanego logowania do GitHuba (nie wyświetlać i nie zapisywać go). Bez zmian zostaje: budowa, publikacja, wydania i `main` tylko na słowo Tomka; przed kasowaniem jego plików pokazać listę.
  Sekcja About na GitHubie (opis, strona, 20 tematów = limit) uzupełniona 23.12 z PC, bo sesja w chmurze nie może zmieniać ustawień repozytorium.
- **Dokumentacja ma być spójna (Tomek 26.12: „Pilnuj tego”):** przy każdej zmianie funkcji sprawdzić też `README.md`, `README-PL.md` i instrukcje PL/EN. README opisuje ostatnią wersję publiczną; numery pilnuje `src/dokumenty_test.go`. README 3.4.0 wgrane na `main` 26.12 (636ced3, zgoda Tomka; tag v3.4.0 bez zmian).
- Nowa sesja bez wstępów: tylko sTRXdr; kontekst = `CLAUDE.md` + ten plik.

## Wydania

- **Numeracja (18.12.2026):** X.Y.0 = pełne wydania publiczne (strona, GitHub Release, `latest.json`); X.Y.Z (Z>0) =
  testowe tylko dla Tomka (Dysk / `5. Wersje testowe`, bez publikacji). Wyjątek: krytyczna poprawka publicznie jako X.Y.Z.
  Na stronie krótko „3.1” (teksty, `title`/`og:title`/`twitter:title`); w programie i plikach pełny numer `3.1.0`.
- **Przed budową wersji finalnej (publicznej) ZAPYTAĆ Tomka o kawy (jego prośba 24.12):** kto nowy postawił kawę i jak go podpisać; dopisać w programie (`web/supporters.js`) i na stronie, dopiero potem budować. SP9PG i IS0FVE są od 3.4.0; **bozzman33 (wspierający) i tester 161OS222 (płytka ACC; wszędzie sam znak, bez imienia – Tomek 28.12) dopisani 28.12, są od 3.5.0**; pytać tylko o nowych.
- **Po budowie:** GitHub (kod + tag) → GitHub Release: instalatory + **instrukcje PDF osobno** (instalator bez PDF)
  + źródła programów SDR (lista w `docs/WYDANIE.md`) → strona Netlify. Lista kontrolna: `docs/WYDANIE.md`.
- Release tworzy się **z komputera Tomka** (`%TEMP%\strx-wydanie\wydaj.ps1`, Git Credential Manager, za zgodą Tomka) –
  sesja w chmurze nie może tworzyć wydań.
- **Netlify wgrywa Claude, po „OK” Tomka**, przez Netlify CLI, z `NODE_USE_ENV_PROXY=1`, z czystego folderu
  (`netlify.toml`, `strona/`, `netlify/functions`, `netlify/lib`, `package.json`) – **nigdy z całego repo (klucz Androida!)**.
  Linki „Pobierz” i `latest.json` → `github.com/.../releases/latest/download/...`. Statystyki: https://strxdr.netlify.app/staty/
  **Po każdym wgraniu strony na Netlify dać Tomkowi link do odświeżenia podglądu na FB (prośba Tomka 23.12):** https://developers.facebook.com/tools/debug/?q=https%3A%2F%2Fstrxdr.netlify.app%2F → „Pobierz ponownie” (Scrape Again).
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

## Bieżąca praca (aktualizuj po każdym etapie)

- **STAN 28.12 – TU ZACZNIJ: 3.5.0 OPUBLIKOWANA** („budujemy – wszystkie platformy, wrzucaj od razu na stronę”, bez próby Tomka przed wydaniem): `main` = tag v3.5.0 = 27154f4, Release 9 plików (pobrane, sumy zgodne), strona Netlify wgrana i sprawdzona. Nic nie jest w toku.
  Zakres: lista 3.4.2 niżej + wszystko z „W kodzie PO budowie 3.4.2”. Instalator i APK u Tomka: `5. Wersje testowe\3.5.0` i Dysk `sTRXdr/Wersje testowe/3.5.0`. Pełne testy OK; `-race`: jedyne trafienie to kolizja dwóch testów (nie program), poprawiona po wydaniu w `catstart_test.go`.
  **Czekamy na opinie:** okno na Windows (czy nie rośnie/nie przesuwa się przy kolejnych startach), telefon Pawła (161OS222, Android 15+, nowy APK), FM 10 m na Icomie i Hamlib, FTDX101D z płytką ACC, Fabio (Chrome czy Firefox), zgoda 161OS222 na 5 ramek nagrania. Okno z kawą następne samo w 3.7. Następna testowa = 3.5.1.
- **DO 3.6 (w kodzie, po 3.5.0; budowa na słowo Tomka):**
  1. Suwak „Wielkość VFO-A ↔ VFO-B” zmienia też szerokość okienek, nie tylko cyfry (Tomek 28.12; zastępuje jego ustalenie z 19.12 „tylko cyfry”): jedno rośnie kosztem drugiego, najwęższe ma 200 px (260 z MAIN | SUB). Pasma, przyciski i S-metr nie zmieniają szerokości.
     Oba okienka mają teraz tę samą wysokość, więc VFO-A jest o ok. 10 px niższe, a jego pasma stoją równo z pasmami VFO-B. Sprawdzone w Chrome na Linuksie (1920 i 1366), na PC Tomka nie.
- **Stan 28.12 przed wydaniem 3.5:** czekaliśmy na próby 3.4.2. Instalator jest u Tomka (`5. Wersje testowe\3.4.2` i Dysk).
  **161OS222** (FTDX10 + ESP32-S3 DX10 Console, płytka na COM12, CAT na COM18) dostaje instalator od Tomka i sprawdza: (1) widmo rusza po wybraniu płytki i portu, (2) wraca po ponownym uruchomieniu programu, (3) skala idzie za SPAN, (4) CENTER i FIX. Nie wiadomo jeszcze, czy zgadza się na 5 ramek nagrania w publicznym kodzie.
  **28.12: 161OS222 potwierdził 3.4.2 na żywym FTDX10, płytce i Windows:** widmo rusza i wraca po restarcie programu, skala idzie za SPAN, tryby działają (film na YouTube, Claude go nie widział: sieć sesji blokuje). Punkty 1–4 załatwione; została tylko zgoda na 5 ramek nagrania w publicznym kodzie.
  Gdy widmo nie ruszy: zrzut całego okna z komunikatem, potem sprawdzić DTR/RTS (u nas DTR wł., RTS wył.; w jego przeróbce prawdopodobnie oba wł.) i warunek dwóch zgodnych zapisów VFO w ramce (`same` w `accscope.go`).
  **Tomek na FT-710, 28.12: 3.4.2 sprawdzona, wszystko działa** (emisja, WIDTH i moc zaraz po połączeniu CAT; odczepianie AUDIO; widmo, strojenie, PTT) – punkty 2 i 10 listy 3.4.2 potwierdzone. Następne: wydanie publiczne 3.5, tylko na słowo Tomka.
- **W 3.5.0 (po budowie 3.4.2):** bozzman33 na liście wspierających (program, telefon, strona – strona niewgrana), 161OS222 wśród testerów (Ustawienia → Wersja). Następne wydanie publiczne = 3.5 (Tomek 28.12).
  **S-metr sylwestrowy (prośba Tomka 28.12) – W KODZIE:** od 28.12 program raz w sezonie sam włącza styl 24 (nowa instalacja i aktualizacja, także po choince albo własnym stylu), zmiana kliknięciem zostaje, po 15.01 wraca styl sprzed świąt (`xmasStart`, `P.smY`).
  Okno z kawą w 3.5 pokaże się samo po instalacji i aktualizacji, także tym, którzy odpowiedzieli w 3.3 (`thanks.go`, test dopisany). Tomek chce 3.5 przed sylwestrem, jeśli się uda (budowa na jego słowo).
  **Rozmiar głównego okna (zgłoszenie 161OS222 28.12) – W KODZIE:** okno startowało zawsze w 1440×920, a Chrome przesuwał takie duże okno, żeby się zmieściło, więc ginęło też miejsce. Teraz `P.winSz` (`modRemember` w `web/modwin.js`) → `--window-size` (`windowSize` w `window.go`).
  Odtworzone i sprawdzone w Chrome na Linuksie (okno 1000×600 wraca co do piksela), na Windows jeszcze nie: po budowie sprawdzić, czy okno nie rośnie ani nie przesuwa się o kilka pikseli przy kolejnych startach. Po aktualizacji ustawić okno raz.
  **IS0FVE 28.12 (mail): program stabilny, ale S-metr na 2. monitorze nie pamięta miejsca; pisze o Firefoksie.** Zbadane w Firefoksie 162 na Linuksie, 2 udawane monitory: przy starcie blokuje okno (wyskakujące okna), a nawet po zgodzie zawsze trzyma je na monitorze głównego okna (`moveTo` też) – tego program nie obejdzie, potrzebny Chrome + „Zezwól” na zarządzanie oknami.
  Przy okazji W KODZIE: ⧉ przy S-metrze otwiera okno tam, gdzie stało ostatnio (`P.smAt`, `web/smwin.js`; dotąd zawsze miejsce domyślne). Chrome na 2 udawanych monitorach, stara i nowa wersja: start bez zmian (Tomek: „żeby nic się nie zepsuło w Chrome”). Czekamy na odpowiedź Fabia, czy używa Chrome i czy dał zgodę.
  **Telefon (zgłoszenie 161OS222 28.12, zrzut) – W KODZIE:** (1) na Androidzie 15+ paski systemu zasłaniały połowę PTT i nagłówek: `Bars.kt` (`fitBars`, tylko Android 15+; działa dopiero w nowym APK); (2) dotknięcie częstotliwości = wpisanie ręczne (`web/m/freqin.js`, test `testdata/freqin_test.js`);
  (3) STROJENIE w jednym wierszu z TUNER (Tomek); (4) PTT zawsze cały na ekranie, także w poziomie: najpierw kurczy się widmo (`web/m/m.css`). Punkty 2–4 są w programie na PC, bo stronę dla telefonu podaje komputer. Zmierzone w Chrome (6 rozmiarów, 9 języków), APK się kompiluje, na prawdziwym telefonie nie sprawdzone. Przy 3.5 zbudować nowy APK.
- **3.4.2 – WERSJA TESTOWA (28.12, „zbuduj wersję może”), tylko Windows, bez publikacji:** zakres: „LISTA ZMIAN DO 3.4.2” niżej (10 punktów, z płytką DX10 Console). Pełne testy i `-race` OK. Złożona 28.12 na PC Tomka (suma zgodna): `sTRXdr_AI\5. Wersje testowe\3.4.2`, cały instalator też na Dysku `sTRXdr/Wersje testowe/3.4.2`. „Nowości” w instrukcji dopisać przy wydaniu publicznym.
  161OS222 28.12: w jego przeróbce skala zmienia się razem ze SPAN w radiu, więc 2900+62 w jego radiu może też być spanem; nasze 2900+130 pasuje do wszystkich nagrań.
- **STAN 27.12 (przed budową 3.4.2):** nic nie jest w toku. Wszystko do następnej budowy (3.4.2, tylko na słowo Tomka) jest na gałęzi `claude/amazing-gates-uh7sos`: „LISTA ZMIAN DO 3.4.2” niżej, 10 punktów. `main` ma z tego tylko README. Pełne testy 27.12 przeszły (też z `socat`), `-race` całości i Windows jeszcze nie – zrobić przy budowie.
  Do sprawdzenia przez Tomka po budowie: emisja/moc/WIDTH kliknięte zaraz po połączeniu CAT (pkt 10), odczepianie zakładki AUDIO (pkt 2). Potrzebni testerzy: Icom i radio z Hamlib na FM 10 m, płytka ACC (161OS222, kolega z FTDX101D).
- **STAN 26.12: 3.4.0 OPUBLIKOWANA („OK, publikuj 3.4” Tomka):** `main` = tag v3.4.0 = 8999f88, Release 9 plików (pobrane, sumy zgodne), testy GitHub zielone, strona Netlify wgrana i sprawdzona. Nic nie jest w toku.
  Zakres: 3.3.6–3.3.11 + PTT RTS/DTR (Hamlib) + SP9PG, IS0FVE. Przed publikacją bez próby na radiu (Tomek nie potwierdził punktów; 3.3.11 u niego działała). Instalator u Tomka: `5. Wersje testowe\3.4.0` i Dysk `sTRXdr/Wersje testowe/3.4.0`; części w koszu.
  **Czekamy na opinie:** PTT RTS (IC-725), WIDTH 4 kHz (FTDX101D), długi znak w FT8, SSTV na radiu. Panel statystyk: awarie liczone przy właściwej wersji (już na stronie).
  Następna budowa testowa = 3.4.2. Sposób wydania: tar w częściach po 6,5 MB przez Dysk → PC → Release jako szkic → publikacja; strona: `netlify` z `git archive`, `package.json` i `package-lock.json` skopiowane z `netlify/` do głównego folderu. Gradle przy 429: skrypt init z lustrem.
- **STAN 26.12 wieczór (przed `/clear`):** Tomek testuje oficjalną 3.4.0 („dajmy jej chwilę”), nic nie jest w toku. Czekamy na jego uwagi; 3.4.1 leży na Dysku, u niego jeszcze niezłożona (nie potwierdził), nie ponaglać.
- **DECYZJA TOMKA 26.12: zbieramy zmiany i budujemy dopiero, gdy będzie ich więcej** („a nie tak co sekundę nowa budowa”). Nie proponować budowy po każdej poprawce; każdą zmianę dopisywać do listy poniżej. Buduje się na słowo Tomka.
  **LISTA ZMIAN DO 3.4.2 (w kodzie, po 3.4.1):**
  1. Wygląd i język w nowym, pustym oknie wczytują się z pliku i nie są nadpisywane domyślnymi (`freshWin`).
  2. Odczepiona zakładka otwiera się obok panelu i nie wraca sama (`modBeside`, `modMoved`).
  3. Instrukcja PL/EN: pole z kawą w instalatorze jest domyślnie zaznaczone.
  4. FM 10 m przez przemiennik na Icomach (IC-7300, MK2, IC-7610; prośba Tomka 26.12): FM ustawiane także na drugim VFO, na którym radio nadaje (`icomvfob.go`, „MD1” = CI-V 26 01), zmieniony odstęp działa od razu, po wyjściu drugi VFO wraca. Yaesu bez zmian.
     Na prawdziwym Icomie niesprawdzone; przy próbie sprawdzić też ton CTCSS (nie wiadomo, czy radio bierze go z głównego VFO; w IC-7610 ton jest osobny dla SUB, program ustawia tylko MAIN).
  5. FM 10 m w profilu „Inne radio (Hamlib)” (prośba Tomka 26.12): przesunięcie przez SPLIT (VFO-B) i ton CTCSS (`hamlibfm.go`); gdy radio odmówi, program wyłącza SPLIT, wraca na odbiór i mówi, co ustawić ręcznie. VFO-B po wyjściu nie wraca.
     Sprawdzone z prawdziwym `rigctld` i radiem testowym Hamlib, na prawdziwym radiu nie. Przy próbie sprawdzić też, czy ton idzie przy nadawaniu z VFO-B.
  6. README PL/EN i test numerów wersji w dokumentach.
  7. Pierwszy start (zgłoszenie użytkownika IC-7300, prośba Tomka 27.12): nowa instalacja prosi „Wybierz swoje radio” zamiast błędu o bibliotece FT-710 (`pickradio.go`, `Config.RadioAsk`). Znika po „Zapisz i zastosuj”, użyciu profilu albo gdy na CAT odpowie FT-710. Istniejące ustawienia bez zmian.
     **Sprawdzone 27.12 na działającym programie: po wybraniu i zapisaniu IC-7300 program NIE woła LibFT4222** (Tomek pytał o to już drugi raz); w 3.4.1 i starszych woła ją tylko przed wyborem radia, bo domyślny jest FT-710.
  8. Instrukcja PL/EN: instalator nie pyta o radio ani o sterowniki FTDI (rozdz. 3.1, 3.3, 4.2), usunięty opis nieistniejącego trybu DEMO.
  9. Widmo FTDX10 i FTDX101D (MAIN/SUB) z płytki na gnieździe ACC (prośba Tomka 27.12, dla 161OS222; potem: „każde radio, co posiada taką możliwość” – z naszych radiów tylko te dwa, FT-710 nie ma gniazda ACC): Ustawienia → Radio → Widmo → „Płytka na gnieździe ACC”, wybór z czterech: MM5AGM (ESP32-S3), SLTPLAN (ESP32-S3 / STM32), DX10 Console (ESP32-S3), rysiekuk (RP2040) + port (`accscope.go`, instrukcja 12.8).
     Sprawdzone na nagraniach z prawdziwych FTDX10 i FTDX101MP przez wirtualny port na Linuksie (formaty SLTPLAN i RP2040 odtworzone z ich kodu), **na żywym radiu, płytce i Windows nie**. Dopisać do „Nowości” przy budowie.
  10. Polecenia tuż po połączeniu CAT (znalezione 27.12 przy badaniu testów CW): przez pierwsze ok. 4 s program czyta ok. 70 ustawień radia do kopii i zapychał tym kolejkę, więc kliknięcie emisji, WIDTH albo mocy ginęło bez śladu. Teraz kopia czyta w tle, a polecenia użytkownika idą pierwsze (`readBackground`, `catstart_test.go`). Znika też „KOLEJKA pełna (64)” przy starcie. Na prawdziwym radiu niesprawdzone.
  **CW i PC KEYING = DTR (pytanie Tomka 27.12) – ZBADANE, w programie nic do poprawy:** „radio nie ma ustawionego DTR” w testach brało się stąd, że testy puszczone równolegle dzieliły jeden udawany port. Z osobnymi portami (`ptypair_test.go`) 16 na 16 prób dobrze, przed zmianami z 27.12 i po nich. DTR w radiu dalej włącza użytkownik, program tylko odczytuje.
  Testy z `socat` (w chmurze i na GitHubie pomijane, bo go nie ma; `apt-get install socat`): `TestCatSocat` wykrywał błąd z punktu 10; wzorce `TestIdentFT710` i `TestIdentIC7300` nagrane od nowa 27.12, bo były sprzed celowych zmian (suwaki AF/RF/SQL, filtr SSTV, QRG po wyjściu z modułu).
- **3.4.1 – WERSJA TESTOWA (26.12, „Lista powodów pasuje, buduj 3.4.1”), tylko Windows, bez publikacji:** zakres: 3.4.0 + powód odinstalowania. Testy i `-race` OK. Komputer Tomka nie odpowiadał: części + `zloz-3.4.1.ps1` (składa, sprawdza, kopiuje cały instalator też na Dysk) na Dysku `sTRXdr/Wersje testowe/3.4.1`; po złożeniu części do kosza.
  Strona niewgrana, więc powód wybrany przy odinstalowaniu na razie nie zapisze się w panelu.
- **Powód odinstalowania (prośba Tomka 26.12, listę zatwierdził) – ZROBIONE, publicznie od 3.5.0, strona wgrana 28.12:** pierwsze okno deinstalatora Windows (`instalator/powod.nsh`), 10 powodów, domyślnie „Nie chcę podawać powodu” = nic nie wychodzi. Wysyłany tylko powód i wersja, po potwierdzeniu odinstalowania; w panelu 2 nowe karty.
  Sprawdzone w emulatorze Windows (Wine) z podstawionym `curl`, na prawdziwym Windows i prawdziwej stronie nie. **Stronę wgrać PRZED wydaniem programu** (stary serwer odrzuca `bye`). Działa dopiero przy odinstalowaniu wersji 3.4.1+; Linux, macOS i Android nie mają deinstalatora z pytaniem. To nie jest liczba wszystkich odinstalowań.
  Wine w chmurze: uruchamiać przez `env -i PATH=… HOME=… WINEPREFIX=…` (inaczej się wywala), potrzebne `wine32:i386`.
- **DECYZJA TOMKA 26.12: w każdą sobotę podsumowanie tygodnia ze statystyk** (pierwsze: 2.01.2027). Liczyć pełne doby sobota–piątek, bez koloryzowania; pobrania ≠ instalacje, a sumy dni ≠ liczba osób. Odczyt: `/api/panel?dni=all`, gotowy skrypt `python3 -I /root/.config/strxdr/panel.py`, hasło obok w `panel-haslo` (za zgodą Tomka 27.12; poza git, nie wypisywać). Gdy kontener będzie nowy i pliku nie ma: poprosić Tomka, nie szukać.
  Punkt wyjścia 26.12, 16:38 (święta): 245 instalacji od 17.12, 36 krajów, 152 aktywne w 7 dni, 20 dziennie (25.12: 20, w tym 7 nowych; 26.12: 20, w tym 12 nowych), 3.4.0 na 17, awarie na 3 instalacjach, powroty po 7 dniach: 8 ze 128. Szacunek wszystkich: ok. 300–350 (luźny). Licznik pobrań 3.1.0 zaniżony (pliki podmienione 19.12). Zwykły tydzień dopiero 11–17.01.
  Automatyczne sobotnie podsumowanie: zaproponowane, **Tomek jeszcze nie odpowiedział, nic nie jest ustawione** – zapytać raz albo zrobić, gdy napisze „sprawdź statystyki”. Możliwa późniejsza karta „Szacunek użytkowników” w panelu (bez decyzji). Numerów instalacji ani wyłączonych statystyk nie śledzić (obietnica w instrukcji).
- **Post na FB o 3.4 (PL i EN, z kawą i hasztagami): `docs/POST-FB-3.4.md`** – promocyjny, 10 funkcji, nie lista zmian. W postach nie obiecywać za dużo; o liczbie użytkowników: „ponad 240 instalacji w 36 krajach”.
- **Zgłoszenie z FB (Jay McLemore, 26.12): „komputer się wyłączał” po instalacji, po odinstalowaniu dobrze** – w kodzie nic nie wyłącza Windows; przyczyna nieznana, czekamy na odpowiedź (niebieski ekran / zgaśnięcie / tylko okno, wersja, `perfmon /rel`). Drugie podobne zgłoszenie = traktować jako nasz błąd.
  **Odpowiedź Jaya (KI5VIR), maile z 27.12:** FTDX10, laptop z Windows 11; raz wyłączył się cały komputer, raz próbował się zrestartować, za każdym razem **przy instalowaniu sterowników FTDI i kopiowaniu LibFT4222**, nie w czasie pracy programu. FTDX10 tych plików w ogóle nie potrzebuje (nie ma widma po USB).
  Przyczyna wyłączeń nadal niepotwierdzona (podejrzenie: sterownik D2XX albo sam laptop); czekamy na wynik `perfmon /rel` (ze spacją) i na próbę bez FTDI. To ten sam problem co IC-7300: poprawka pierwszego startu (lista 3.4.2, punkt 7) usuwa tę prośbę.
- **Widmo FTDX10 / FTDX101D z płytki ACC – W KODZIE 27.12 (lista 3.4.2, punkt 9), czeka na testera:** 161OS222 ma FTDX10 i ESP32-S3 z programem DX10 Console (dx10console.pl); 28.12 przysłał opis formatu i uruchomił widmo we własnej przeróbce sTRXdr.
  Format dodany 28.12 (`dx10con`, `accNextDX10`: `AA 55 00 10` + 4096 B). **Sprawdzony na prawdziwym nagraniu 161OS222 (143 z 143 ramek; test `TestAccDX10ConsoleRecording`):** częstotliwość, SPAN, emisja i położenie stacji dobre. SPAN czytamy z naszego miejsca (2900+130) – w innych nagraniach FTDX10 miejsce z opisu Gemini (2900+62) jest zerem.
  „Węższy pas w środku” z jego opisu to zwykła stacja SSB (ok. 3 kHz w widoku 100 kHz), nie błąd. Płytka restartuje się od zmian DTR/RTS (jest to w nagraniu), dlatego RTS zostaje niski, DTR wysoki.
  Do sprawdzenia przez 161OS222 na 3.4.2 (Windows, na żywo): czy widmo rusza i wraca po ponownym starcie programu, zmiana SPAN, CENTER i FIX. DX10 Console jest płatny i zamknięty (nie GPL) – kodu nie używać, nie rozbierać; GPL jest tylko DX10 Digital.
  Drugi możliwy tester: kolega Tomka z FTDX101D. Wi-Fi możliwe później (`docs/SCU-LAN10.md`).
- **Stan 25.12 (przed budową 3.4.0):** `main` = 3.3.5 (publiczna). Tomek ma 3.3.11 i 25.12 potwierdził: „wszystko działa” (bez wymieniania punktów; pytał o główne okno na 2. monitorze); kolega (FTDX101D) ma 3.3.9.
  **Bez osobnego potwierdzenia Tomka (dopytać przed wydaniem):** SSTV (14,230 w trakcie obrazu, 40 m LSB, powrót filtra po wyłączeniu), pasek S i płynność (gałka, 3D, wskazówka) z „Oszczędzaj”, wyskakujące okna na dwóch monitorach, CAT kilka godzin, FT-710 (strojenie, emisja, PTT), FTDX101 WIDTH 3,5 i 4 kHz, długi znak w FT8.
  `paczka/` nie jest w gicie, w nowej sesji może jej nie być.
- **PTT przez RTS/DTR w radiach Hamlib („zrób PTT przez RTS”, 25.12; zgłoszenie IC-725, Hamlib 3014) – ZROBIONE na gałęzi roboczej, po 3.3.11, na prawdziwym radiu niesprawdzone:** Ustawienia → Radio → Inne radio (Hamlib) → „PTT (nadawanie)”: przez CAT (domyślnie, bez zmian) / RTS / DTR + port (pusty = ten sam co CAT).
  `hamlibptt.go`, zapis też w profilach, kluczowanie dalej tylko przez `ptt.go`. Sprawdzone z prawdziwym `rigctld` i udawanym IC-725: linia opada po połączeniu, puszczeniu PTT i rozłączeniu. Awaria programu: Windows – obiekt zadania, Linux/macOS – strażnik (`hamlibPTTGuard`). Linux: ok. 50 ms impulsu przy otwarciu portu (system, nie do obejścia).
  3.3.12 nie było – weszło od razu do 3.4.0 (decyzja Tomka 26.12).
  **Przed wydaniem:** próba u zgłaszającego (Windows, COM3, 9600, RTS) na sztucznym obciążeniu; dopisać do „Nowości”.
- **3.3.11 – WERSJA TESTOWA (25.12, „Buduj 3.3.11”), tylko Windows, bez publikacji:** zakres: 3.3.10 + główne okno wraca na swój monitor. Testy i `-race` OK. Zastępuje 3.3.10. Złożona u Tomka: `sTRXdr_AI\5. Wersje testowe\3.3.11`, cały instalator też na Dysku `sTRXdr/Wersje testowe/3.3.11`.
  **Prośba Tomka 25.12: po złożeniu kłaść cały instalator także na Dysk** (kopia z PC do `G:\Mój dysk\sTRXdr\Wersje testowe\X.Y.Z`).
- **Główne okno zawsze startowało na monitorze nr 1 (zgłoszenie Tomka 25.12, 3.3.10) – POPRAWIONE, w 3.3.11:** Chrome sam nie wraca na 2. monitor, a program pamiętał tylko „na cały monitor”, bez miejsca. Teraz `P.winAt` (`web/modwin.js`) → `--window-position` (`windowPos` w `window.go`), działa bez zgody Chrome;
  odłączony monitor: `modRescue` ściąga okno na obecny. Testy OK, próba w Chrome na 2 udawanych monitorach (układ jak u Tomka) OK; u Tomka działa (25.12). Po instalacji okno trzeba raz przenieść. S-metr wraca u Tomka poprawnie na 2. monitor (potwierdził 25.12, 3.3.10).
- **3.3.10 – WERSJA TESTOWA (25.12, „Buduj 3.3.10”), tylko Windows, bez publikacji:** `paczka/sTRXdr-3.3.10-setup.exe`; zakres: 3.3.9 + SSTV, okno S-metra na 2. monitorze, „Oszczędzaj procesor” włączone u wszystkich, statystyki awarii przy właściwej wersji. Testy i `-race` OK, na radiu niesprawdzona. Zastępuje 3.3.9.
  Złożona u Tomka 25.12 (suma zgodna): `sTRXdr_AI\5. Wersje testowe\3.3.10`; części z Dysku już w koszu.
- **SSTV nie wykrywa trybu (zgłoszenie Tomka 25.12) – POPRAWIONE na gałęzi roboczej („Popraw SSTV”), w 3.3.10, na radiu niesprawdzone:** dźwięk do SSTV idzie przed filtrami programu, ale za filtrem radia. Było: start tylko z nagłówka VIS, filtr radia nieustawiany, zawsze DATA-U.
  Jest: (1) filtr 3000 Hz jak w PSK31 (Yaesu; po wyjściu wraca poprzedni); (2) tryb także z rytmu impulsów 1200 Hz (`sstv/rhythm.go`), ekran się czyści, obraz bez nagłówka kończy się 6 s po zaniku synchronizacji; próby: do ok. 5 dB SNR, 1 h szumu bez fałszywego startu;
  (3) ręczny tryb pod obrazem (po włączeniu modułu zawsze Auto), komunikat o nieobsługiwanym trybie; (4) 160/80/40 m = DATA-L, 3,735 i 7,165 MHz (wstęga ustawiana przy włączaniu modułu, nie przy zmianie pasma w trakcie).
  Do sprawdzenia przez Tomka: 14,230 (włączenie w trakcie obrazu), 40 m LSB, powrót filtra i emisji po wyłączeniu modułu. PD160/240/290 i MMSSTV MP/MR/ML nadal bez dekodowania.
- **Zgłoszenie IS0FVE (Fabio, 25.12, zdjęcie + film):** (1) Ustawienia otwierają się przy każdym starcie = puste pole Lokator (`needCall` w `web/v1.js`; działa celowo, wystarczy wpisać lokator); (2) okno S-metra po starcie znów na 1. monitorze: na filmie otwiera się na styku dwóch monitorów i rozciąga na pierwszym.
  **(2) ODTWORZONE I POPRAWIONE 25.12 („Popraw okno S-metra”), w 3.3.10:** nawet ze zgodą Chrome okno zapisane jako „na cały monitor” wypełniało pierwszy ekran i gubiło zapamiętane miejsce. Teraz `modFillAt` (`web/modwin.js`) najpierw przechodzi na zapamiętany monitor, potem go wypełnia (też odczepione moduły).
  Sprawdzone w Chrome z 2 udawanymi monitorami, na prawdziwych nie. Bez zgody Chrome („zarządzanie oknami”) okno nadal zostaje na pierwszym – tego program nie obejdzie. Po aktualizacji okno trzeba raz przenieść. Odpowiedź po angielsku dostał Tomek w czacie.
- **3.3.9 – WERSJA TESTOWA (24.12 wieczór, „Buduj 3.3.9”), tylko Windows, bez publikacji:** `paczka/sTRXdr-3.3.9-setup.exe`; zakres: 3.3.8 + „Oszczędzaj procesor” hamuje też pasek S. Zastępuje 3.3.8 (też przy wydaniu publicznym po świętach).
  U Tomka: `sTRXdr_AI\5. Wersje testowe\3.3.9`; części na Dysku `sTRXdr/Wersje testowe/3.3.9`. Testy i `-race` OK.
  **Zainstalowana i zmierzona u Tomka 24.12 z „Oszczędzaj”: średnio 16,2% i 14,5% (2 × 40 s; 3.3.8: 16,8–19,3%)**, Tomek: „jest mniej, zdecydowanie”, widzi chwilami 12%. Bez opcji w 3.3.9 nie mierzone. **Kolega (FTDX101D + SDRplay, i3-10110U, 2 rdzenie), wynik od Tomka 24.12: z 60 na 22%.** Zgłoszenie o obciążeniu załatwione.
- **Statystyki: awaria podpisana złą wersją (pytanie Tomka 24.12) – POPRAWIONE, w 3.3.10; strona NIEWGRANA (wgrać razem z wydaniem po świętach):** program wysyłał „była awaria” z numerem wersji działającej przy wysyłce. Teraz pamięta wersję, która padła (`Stats.ErrV`, pole `errv`), panel liczy przy niej (`crashV`).
  Stare wpisy zostają: awaria „3.3.5” z 23.12 od Tomka = naprawdę 3.3.1, „3.3.6” z 24.12 = naprawdę 3.3.5. 3.3.6–3.3.9 u Tomka bez awarii; „ZAWIESZENIE” 24.12 11:56 = program zamykany o 10:08:46, dokończył dopiero o 11:56 (najpewniej uśpiony komputer).
- **DECYZJA TOMKA 24.12: „Oszczędzaj procesor” WŁĄCZONE Z AUTOMATU u wszystkich** („kto będzie chciał, to sobie wyłączy”) – w 3.3.10: raz włącza się też obecnym użytkownikom (`P.cpuV2`), ręczne wyłączenie zostaje. Poświata nie zależy już od tej opcji (inaczej jej przycisk by nie działał).
- **3.3.6 – WERSJA TESTOWA (23.12, „Zbuduj poprawki wszystkie, razem z 4k dla 101d”), tylko Windows, bez publikacji:** `paczka/sTRXdr-3.3.6-setup.exe`; zakres: awaria portu COM, WIDTH FTDX101 do 4 kHz, długie znaki FT8/FT4. Testy i `-race` OK, na radiu niesprawdzone.
  Komputer Tomka spał: części + `zloz-3.3.6.ps1` (składa do `5. Wersje testowe\3.3.6` i sprawdza) są na Dysku `sTRXdr/Wersje testowe/3.3.6`; po złożeniu części do kosza. Po potwierdzeniu Tomka zaproponować pilne wydanie publiczne (awaria dotyczy wszystkich na Windows z CAT).
  **DECYZJA TOMKA 24.12: testuje 3.3.6 sam, wydanie publiczne 3.3.6 PO ŚWIĘTACH; jeśli wcześniej ktoś zgłosi awarię – wydajemy od razu.** Nie podmieniać pliku 3.3.5 na GitHubie (suma w `latest.json` by się nie zgadzała, a obecni użytkownicy nie dostaliby poprawki).
  Do wydania: zbudować też Linux i macOS jako 3.3.6 (wspólny numer w `latest.json`), Android/Wear mogą zostać 3.3.5, ale ich pliki, PDF i źródła SDR muszą być w nowym Release (linki `latest/download`).
  Zgłoszenie błędu do autorów biblioteki (github.com/bugst/go-serial, po angielsku) przygotowane w czacie 24.12; **WYSŁANE przez Tomka 24.12** (adresu zgłoszenia nie znamy; odpowiedzi autorów wkleja Tomek). Tomek włączył 2FA na GitHubie, dostęp sesji sprawdzony, działa. Błąd jest też w 1.3.0, 1.5.0, 1.6.4; 1.8.0 = najnowsza.
  Zgłoszenie awarii od użytkownika („sam się zamknął”, widmo i CAT stoją, a dźwięk gra) – poprosić o `sTRXdr-crash.log`.
- **WIDTH w FTDX101 kończył się na 3,2 kHz (zgłoszenie Tomka 23.12; radio ma 4 kHz) – POPRAWIONE 23.12, gałąź robocza, na radiu niesprawdzone:** SSB i CW/RTTY/DATA do 4000 Hz. Przyczyna: tabela z instrukcji CAT 2308-L (yaesu.com nie ma nowszej) jest starsza niż instrukcja obsługi 2406-R (do 4000 Hz).
  Numery 22 = 3500, 23 = 4000 (CW 20, 21) wzięte z Hamlib i takie jak w FT-710. Do potwierdzenia na FTDX101D: 3,5 i 4 kHz z programu oraz gałką WIDTH w radiu.
- **Rozeznanie 23.12: klaster 11 m `cb.crx.cloud:7500` + FT8 na 11 m – DECYZJA TOMKA 23.12: wyjdzie w kolejnych wersjach, NIC PILNEGO (nie zaczynać bez jego słowa; kodu klastra nie ruszano):** serwer żyje, zwykły telnet z „login:” (login = znak, wg forum; po zalogowaniu niesprawdzone).
  Parser `DX de` przyjmuje znaki CB. Brakuje: drugiego węzła telnet (jest tylko jeden naraz), pasma 11 m w `BandOf`, kraju z numeru dywizji (`cty.dat` myli: 1AT = Zakon Maltański), częstotliwości FT8 11 m (27,265; druga 27,045).
  Format znaku (Tomek): cyfry + 2 litery + cyfry (161SD101, 161AT101); 3 litery (WGC) nie działają. Na 11 m używa się WSJT-CB (vash909, od WSJT-X).
  **Długie znaki w FT8/FT4 – POPRAWIONE 23.12 (zgoda Tomka), gałąź robocza, po 3.3.5, w eterze niesprawdzone:** znak typu SN100PZK / 161AT101 leciał zawsze jako skrót (obca stacja: „CQ <...>”). Teraz CQ, wywołanie i RRR/RR73/73 mają pełny znak (wiadomość typu 4, `full_sender` w `ft8/ft8.go`), za to bez lokatora i „DX”;
  raporty dalej ze skrótem (tak ma FT8). Tak samo odpowiedzi PJ4/SQ9TN. Zwykłe znaki co do tonu bez zmian: wzorzec `ft8/testdata/krotkie.txt`, test `ft8/longcall_test.go`. Przed wydaniem: jedna prawdziwa łączność kogoś z długim znakiem. Później, bez pośpiechu: klaster 11 m (osobne źródło obok krótkofalarskiego, własny znak CB – do próby potrzebny znak od Tomka), potem FT8 na 11 m.
- **Pusty profil okna Chrome nie wczytywał wyglądu z `sTRXdr.json` i po chwili nadpisywał go domyślnymi – POPRAWIONE 26.12 (zgoda Tomka), gałąź robocza, po 3.4.1:** `psk.js` zapisywał ustawienia przy starcie. Teraz `freshWin` w `web/app.js`; test `testdata/freshwin_test.js`, odtworzone i sprawdzone w Chrome na Linuksie. Naprawia też język z instalatora przy pierwszym uruchomieniu.
- **Odczepiona zakładka (AUDIO) od razu wracała na miejsce (zgłoszenie Tomka 26.12) – POPRAWIONE, gałąź robocza, po 3.4.1 („niech się odczepia obok”):** magnes brał ustawianie okna przez program za ruch użytkownika. Teraz zakładka otwiera się obok panelu (`modBeside`), a ruch liczy się dopiero 1,5 s po otwarciu (`modMoved`, `web/modwin.js`). Sprawdzone w Chrome na Linuksie (AUDIO, DX, LOG, widmo; magnes nadal działa), na PC Tomka jeszcze nie.
- **Ptaszki AUDIO w dwóch oknach (Tomek 28.12: „trzeba poprawić już”) – W KODZIE, do 3.5:** po zmianie w jednym oknie drugie pokazywało stary stan (ptaszki, suwaki, przyciski, korektor, głośność) i trzeba było kliknąć dwa razy. Teraz `dspShow` w `web/dspshow.js` (wspólne z importem zestawów audio), test `testdata/dspshow_test.js`. Odtworzone i sprawdzone w Chrome na Linuksie, na PC Tomka jeszcze nie.
- **Plan 3.5 (propozycja z 26.12; Tomek zatwierdził tylko poprawkę wyglądu powyżej):** zgłoszenia → próby Tomka na FT-710 (SSTV, przycisk RF/SQL, CAT kilka godzin) → wydanie. Zakres 3.5 zamknięty 28.12 (ptaszki AUDIO ostatnie). Strona z powodami odinstalowania: wgrać dopiero tuż przed następnym wydaniem publicznym (ustalone 26.12).
- **Stałe decyzje i otwarte sprawy z tematów przeniesionych do archiwum (24.12):**
  **Decyzje Tomka:** poprawka błędu ma pierwszeństwo przed wszystkim; program ma być lekki, ale wygląd bez zmian; nowe przyciski NIE na górze paneli; na każde święta przy kolejnej wersji świąteczne S-metry (następne: Wielkanoc 28.03.2027);
  okno z kawą samo w każdej nieparzystej wersji (`thanks.go`), w 3.4 go nie będzie; kawa po polsku buycoffee, reszta buymeacoffee; pole z kawą na końcu instalatora domyślnie zaznaczone (potwierdzone 26.12); miniatura `og-3.0.4.png` zostaje; sum SHA-256 Tomkowi nie podawać; wydania bez pośpiechu; zmiany strony zbierać i wgrywać razem (limit Netlify).
  Pliki zapisane w 3.2 muszą się wczytywać bez zmian (nie zmieniać nazw kluczy ani wartości opcji); każda zmiana dekodera przechodzi bramkę przed i po (FT8, CW); RF/SQL to jeden suwak; odpytywanie radia co 2 s zostaje; zestawy audio = tylko filtry programu.
  **Nie wracać / nie zaczynać bez słowa Tomka:** Asystent fonii (usunięty), DXCC, VU audio w oknie S-metra, konsola użytkowników, nowe radia Flex i IC-705.
  **Czeka na sprawdzenie:** serwer CAT z JTDX/WSJT-X + FT-710, potem M. Klein (IC-7300, JTDX + Log4OM); FT8 moc PO/ALC po zmianie toru (bez potwierdzenia cofnąć ec2861d); MAIN|SUB w IC-7610; autostart na Macu; Firefox na Linuksie; rotor na prawdziwym sprzęcie;
  PTT na SSB a jasność 3D, czarna skrzynka, S-metr ⧉ na 2. monitorze, siatka 3D, 🔔 na telefonie/zegarku/w aucie, okna po 3.3.7 na PC Tomka.
  **Do zbadania przy okazji:** okno miało raz ok. 15 kl./s (23.12, 16:24–16:33). Hasło panelu statystyk nie w repo.
  Dawna awaria portu COM (3.3.1, 3.3.5) = biblioteka `go.bug.st/serial`, naprawiona od 3.3.6 własną kopią; ślady: `sTRXdr_AI\4. BACKUP\awaria-2026-12-23`.
- **Ostatnie wydanie publiczne: 3.5.0 (28.12.2026)**; wcześniej 3.4.0, 3.3.5 (tag = 2b7e4aa), 3.3.0, 3.2.0, 3.1.0. Przy wydaniu źródła SDR trzeba wgrać na Dysk od nowa.
- **Archiwum: `docs/USTALENIA-ARCHIWUM.md`** (pełne wpisy, czytać tylko przy pracy nad danym tematem, najlepiej przez `grep`). 3D stroimy pod SSB, sklejanie wstęg zostaje; nowe pomysły 3D = opcje domyślnie wyłączone; TX i EMISJE nie do odczepienia,
  jeden moduł emisji naraz; dane statystyk w Netlify Blobs (tylko dopisywać); tag Search Console w `strona/index.html` nie usuwać. **Plik ustaleń się nie zeruje** – powyżej ok. 200 linii przenosić zamknięte tematy do archiwum.

## Plan dalej

- **DECYZJE TOMKA 28.12:** Auto RF Gain **tylko po kliknięciu przez użytkownika, za każdym razem, na pustej częstotliwości** – etapu B (samo po zmianie pasma) NIE będzie. Rotor zostaje w obecnej formie, uznajemy, że działa, aż ktoś go przetestuje. **Klaster i FT8 na 11 m oraz SCU-LAN10: odpuszczamy** („może kiedyś”), nie proponować.
- **Plan 23.12.2026 (zaakceptowany; etap A auto RF Gain i rotor w kodzie): auto RF Gain → rotor → SCU-LAN10.** Tomek **nie ma rotora ani SCU-LAN10** („testy w ciemno”).
  (1) **Auto RF Gain – etap A ZROBIONY 23.12 na gałęzi roboczej** (`autorf.go`), poza 3.3.2, na radiu niesprawdzony; Tomek sprawdzi na FT-710. Przyciskiem jest podpis „RF/SQL” (jak AF), układ bez zmian; etapu B nie będzie (28.12). Jednorazowo skręca RF, aż S-metr w spoczynku zacznie rosnąć; drugi klik przywraca;
  PTT/ruch gałki przerywa; nie w emisjach cyfrowych, sweepie i przy SQL. Najpierw potwierdzić, że w FT-710 S-metr rośnie przy skręcaniu RF.
  (2) **Rotor – ZROBIONY 23.12 na gałęzi roboczej** (prośba Tomka „zbuduj od razu w gałęzi ten rotor”; etapy A i B): `rotor.go`, `web/rotor.js`, przez `rotctld`; dolny pasek za „QRZ” + dół Ustawienia → CAT, domyślnie wył.
  Sprawdzony na udawanym rotorze i `rotctld -m 1`, **na prawdziwym rotorze nie** – przed wydaniem publicznym znaleźć testera. Tarcza z mapą zrobiona 23.12 (`web/rotdial.js`, klik w kierunek anteny). Zostało: uruchamianie `rotctld` przez program (dziś użytkownik startuje go sam).
  **Decyzja Tomka 23.12: w telefonie rotora NIE będzie** (nikogo nie ma na obiekcie, niebezpieczne); **przez internet z komputera zostaje** przy zgodzie na zdalne nadawanie – kto się zgadza, wie, że antena musi być nadzorowana (zapisane w instrukcji).
  (3) **SCU-LAN10** po sieci: opis github.com/CarrierWaveApp/sculan10-protocol (MIT) potwierdzony tylko na FTDX10, dźwięk TX nierozpoznany; najpierw tester i program tylko do odczytu widma. Droga przez ACC odradzana (13,8 V na pinie 8).

## Pułapki

- Nie wymyślać komend CAT – tylko instrukcje producenta (backup `strxdr/docs*`). S-metra nie zmieniać bez polecenia.
- Przy edycji JS uważać na sklejone linie.
- Backup pracy z Grokiem na PC Tomka: `sTRXdr_AI\_ 4. BACKUP` (`PRZEKAZANIE.md`, `USTALENIA.md` – prywatne, nie
  publikować). W prywatnym repo Groka `strxdr/src` jest **stash z wycofaną pracą nad S-metrem – nie ruszać**.
- Zgłoszenia i pomysły Tomka: `sTRXdr_AI\___________\` oraz `_ 1. zgłoszenia błędów`, `_ 2. aktualizacje` – prywatne.
- CW DTR (zgł. 5): decyzja Tomka – zostaje odczyt + prośba o DTR (komunikat już uzupełniony).
