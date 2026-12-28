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
- **Przed budową wersji finalnej (publicznej) ZAPYTAĆ Tomka o kawy (jego prośba 24.12):** kto nowy postawił kawę i jak go podpisać; dopisać w programie (`web/supporters.js`) i na stronie, dopiero potem budować. SP9PG i IS0FVE są od 3.4.0; **bozzman33 (wspierający) i tester 161OS222 (płytka ACC; wszędzie sam znak, bez imienia – Tomek 28.12) dopisani 28.12, są od 3.5.0**; **M0KVC (wspierający) dopisany 28.12 w programie i w kodzie strony (strona niewgrana), wchodzi do 3.6**; pytać tylko o nowych.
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

- **STAN 28.12 wieczór – TU ZACZNIJ:** **Tomek sprawdził 3.5.1: „działa, nie mam zastrzeżeń”** (ogólnie; nie podał, czy próbował też zegarka i prawdziwego spotu). W kodzie na gałęzi roboczej, po budowie 3.5.1: punkty 7–18 listy „DO 3.6” (tych Tomek jeszcze nie miał u siebie). Niczego nie budować bez jego słowa.
  **Przed 3.6:** (1) wyniki prób Tomka i poprawki; (2) jego decyzja, które opcje kuli DX zostają; (3) pytanie o nowe kawy; (4) budowa na wszystkie systemy i publikacja, na jego słowo; (5) post na FB o 3.6 PL/EN (zaproponowany; „Spot” chwalić dopiero po próbie na prawdziwym klastrze).
  **Czekamy na:** Pawła 161OS222 (czy CAT łączy się sam po restarcie Windows, gdy zaznaczy ptaszek i kliknie „Połącz CAT”), Fabia IS0FVE (instalacja 3.5.0 z IC-7300), Jaya KI5VIR (płytka ESP32 z FTDX10). Odpowiedzi do Fabia i Jaya przygotowane w czacie 28.12.
  **Po 3.6:** podgląd dźwięku (najpierw pokazać Tomkowi obrazek); wyciszanie Fabia od siły sygnału (zaproponowane odłożenie, Tomek nie potwierdził; u niego sąsiad daje +60, więc tylko jako opcja domyślnie wyłączona, z napisem i przyciskiem przywracania).
- **3.5.2 – WERSJA TESTOWA (28.12, Tomek: „zrób mi instalator 3.5.2 ze wszystkimi poprawkami”), tylko Windows, bez publikacji:** zakres = punkty 7–18 listy „DO 3.6”. Części na Dysku `sTRXdr/Wersje testowe/3.5.2`; oddać Tomkowi dopiero po pełnych testach i `-race`.
- **DECYZJE TOMKA 28.12 (zakres 3.6):** robimy SSTV PD160/240/290, płynny S-metr na zegarku, kopię ustawień programu, spot do klastra, doradcę pasma + kulę ziemską w JEDNYM osobnym oknie („czym więcej opcji na początek, tym lepiej, później zdecydujemy, co zostaje”).
  NIE: zestawy audio przypisane do emisji. Wielkanocne S-metry mogą poczekać. Na przyszłość: automat QRZ Logbook, nagranie przy QSO, budowa jednym poleceniem. **Księżyc na kuli ma stać tam, gdzie jest naprawdę** (sprawdzone z efemerydami, błąd do 0,3°).
- **3.5.1 – WERSJA TESTOWA (28.12, Tomek z góry: „na końcu instalator dla mnie na win i robię testy”), bez publikacji:** zakres = „DO 3.6” niżej. Lista „co sprawdzić i jak” dla Tomka: PDF.
  **ZBUDOWANA 28.12, pełne testy OK; tu czekamy na próby Tomka.** Instalator, PDF z listą i APK zegarka są na Dysku `sTRXdr/Wersje testowe/3.5.1` i u Tomka w `5. Wersje testowe\\3.5.1`.
  **Fabio (IS0FVE) 28.12:** „audio not permitted” i prośby o pliki DLL, pytał też o Qt6/C++20 (odpowiedź: nie przepisujemy). Odpowiedź po angielsku dana Tomkowi w czacie; czekamy na wersję, model radia, przeglądarkę i zrzut.
  **Pomysł Fabia 28.12 „SDR TX MUTE” (bez decyzji Tomka, nie zaczynać):** nadaje z CB Galaxy Saturn, IC-7300 MK1 tylko odbiera; wyciszać odbiór, gdy S-metr przekroczy próg (np. S9+40), z opóźnieniem powrotu. Tor wyciszania już jest (`txMute` w `web/dsp-worklet.js`), S-metr idzie przez CAT, więc początek nadawania będzie chwilę słychać.
  Ostrzec go: ELAD ASW-2 przełącza antenę i zwiera wejście odbiornika do masy (ochrona), wyciszenie w programie tego nie zastąpi. Fabio 28.12: ELAD zostaje, chce tego tylko jako opcji; sprawdza instalację 3.5.0 i odpisze.
  **PO 3.6 (zgoda Tomka 28.12 na dopisanie do listy; pomysł Fabia, wcześniej „VU audio”):** „Audio scope” jak w IC-7300 (wodospad dźwięku + przebieg) w oknie S-metra. Widmo dźwięku 0–4 kHz już jest w zakładce AUDIO (odczepianej ⧉). Propozycja miejsca (czeka na zdanie Tomka): pod tym widmem w AUDIO, domyślnie wyłączone, włącznik w Ustawienia → Wygląd; okna S-metra nie ruszać.
- **3.5.0 OPUBLIKOWANA 28.12** („budujemy – wszystkie platformy, wrzucaj od razu na stronę”, bez próby Tomka przed wydaniem): `main` = tag v3.5.0 = 27154f4, Release 9 plików (pobrane, sumy zgodne), strona Netlify wgrana i sprawdzona.
  Zakres: lista 3.4.2 niżej + wszystko z „W kodzie PO budowie 3.4.2”. Instalator i APK u Tomka: `5. Wersje testowe\3.5.0` i Dysk `sTRXdr/Wersje testowe/3.5.0`. Pełne testy OK; `-race`: jedyne trafienie to kolizja dwóch testów (nie program), poprawiona po wydaniu w `catstart_test.go`.
  **Czekamy na opinie:** okno na Windows (czy nie rośnie/nie przesuwa się przy kolejnych startach), telefon Pawła (161OS222, Android 15+, nowy APK), FM 10 m na Icomie i Hamlib, FTDX101D z płytką ACC, Fabio (Chrome czy Firefox), zgoda 161OS222 na 5 ramek nagrania. Okno z kawą następne samo w 3.7. Następna testowa = 3.5.1.
- **DO 3.6 (w kodzie, po 3.5.0; budowa na słowo Tomka):**
  1. Suwak „Wielkość VFO-A ↔ VFO-B” zmienia też szerokość okienek, nie tylko cyfry (Tomek 28.12; zastępuje jego ustalenie z 19.12 „tylko cyfry”): jedno rośnie kosztem drugiego, najwęższe ma 200 px (260 z MAIN | SUB). Pasma, przyciski i S-metr nie zmieniają szerokości.
     Oba okienka mają teraz tę samą wysokość, więc VFO-A jest o ok. 10 px niższe, a jego pasma stoją równo z pasmami VFO-B. Sprawdzone w Chrome na Linuksie (1920 i 1366), na PC Tomka nie.
  2. SSTV: PD160, PD240, PD290 (PD240 i PD290 trwają ponad 180 s, więc do nadawania trzeba podnieść limit czasu nadawania w Ustawieniach). Sprawdzone na własnym sygnale, w eterze nie.
  3. Zegarek: S-metr porusza się płynnie (`WearActivity.kt`), na prawdziwym zegarku niesprawdzone.
  4. Kopia ustawień programu (`cfgcopy.go`): Ustawienia → Kopie radia, plik na Pulpit; wczytanie działa po ponownym uruchomieniu; bez haseł, PIN i zgody na nadawanie.
  5. Przycisk „Spot” przy logu (`spotsend.go`): zawsze pyta, tylko Telnet i tylko z komputera przy radiu. Sprawdzone na udawanym węźle, na prawdziwym nie.
  6. Kula DX z doradcą pasm (`globe.go`, `web/globe*.js`). Dane NOAA sprawdzone na żywo; wydajność na karcie graficznej Tomka niezmierzona. Do zdecydowania po testach: które opcje zostają.
  7. **PO budowie 3.5.1** (161OS222, 28.12, praca zdalna po zaniku prądu): ptaszek „Łącz automatycznie przy starcie” (Ustawienia → CAT) zapisuje się od razu (`catAutoSet`); dotąd ginął bez kliknięcia „Połącz CAT”. Domyślnie nadal wyłączony. Sprawdzone z udawanym radiem włączonym po starcie programu; na jego komputerze nie. Obejście w 3.5.0/3.5.1: zaznaczyć i kliknąć „Połącz CAT”.
     **PRZYCZYNA USTALONA z dziennika Pawła (28.12):** przy 5 pełnych startach program ani razu nie próbował połączyć CAT, a przy ręcznym łączeniu nie zapisało się włączenie opcji = ptaszek wyłączony. „Bez restartu działa” = program jeszcze pracował w tle po zamknięciu okna (CAT cały czas połączone) i otworzyło się tylko nowe okno.
     Do zrobienia przez niego: zaznaczyć ptaszek, kliknąć „Połącz CAT” w Ustawieniach, zrestartować Windows. Czekamy na potwierdzenie.
  8. **PO budowie 3.5.1** (decyzja Tomka 28.12, zamiast wcześniejszego dwukliku): na kuli DX podwójne kliknięcie NIE przestraja radia. W karcie stacji znaki przy „słyszą go” i „Słyszy” są klikalne: klik przenosi kulę do tej stacji i otwiera jej kartę z przyciskiem „Przestrój na…” (`card` w `globe.js`). Do komentarza spotu nazwy programu nie dopisywać (Tomek).
  9. **PO budowie 3.5.1** (ze zrzutu 161OS222, zgoda Tomka 28.12): na telefonie ten sam komunikat pokazuje się tylko raz, nie układa się w stos (`toast` w `web/m/m.js`, test `testdata/mtoast_test.js`). Nowy APK niepotrzebny, stronę podaje komputer. Na prawdziwym telefonie niesprawdzone.
  10. **PO budowie 3.5.1** (prośba Tomka 28.12): kolorowe kreski propagacji na przyciskach pasm VFO-A i VFO-B, z naszego lokatora (`web/bandprop.js`); leżą na przycisku, układ bez zmian. Przy kreskach wybrane pasmo nie ma pomarańczowego paska, tylko podświetlenie; wraca po ich wyłączeniu (Ustawienia → Wygląd, `P.bandProp`, domyślnie wł.). Kp i SFI z NOAA pobierane teraz zawsze, gdy program jest otwarty (mapa zorzy tylko przy kuli).
  11. **PO budowie 3.5.1** (zgłoszenie Tomka 28.12, FT-710, VFO-A: klik 40 m dawał USB zamiast LSB): przycisk pasma w Yaesu przywołuje pamięć pasma w radiu (`BS`), a program mógł zostawić tam złą emisję. (a) Klik spotu / stacji na kuli wysyłał emisję przed częstotliwością – teraz odwrotnie (`spotClick`, na telefonie `spotTune`);
     (b) wyjście z modułu na innym paśmie przywracało wstęgę z pasma wejścia – teraz SSB wg pasma (`ssbForBand` w `modes.go`). Testy `bandside_test.go`, `testdata/spotorder_test.js`; na radiu niesprawdzone. Kolejne kliknięcia 40 m w FT-710 przełączają 3 pamięci pasma (Tomek 28.12: 3 różne częstotliwości), a zły zapis zostaje, dopóki w każdej z nich nie ustawi się raz LSB. VFO-B: klik pasma zmienia samą częstotliwość (bez zmian).
  12. **PO budowie 3.5.1:** opis w Ustawienia → Klaster i w instrukcjach mówi teraz, że spot wychodzi tylko po kliknięciu „Spot” i potwierdzeniu (było „nic nie wysyła do klastra”).
  13. **PO budowie 3.5.1** (zgłoszenie SP9AGB przez Tomka 28.12: „zawsze tylko DXSummit na zielono”): kolory źródeł w zakładce DX rysowały się tylko przy zmianie ustawień i stały w miejscu, choć źródło już działało. Teraz idą za stanem z serwera (`renderSrcChips` w `web/panel.js`, test `testdata/srcchips_test.js`); odtworzone i sprawdzone na uruchomionym programie.
      Obejście w 3.5.1 i starszych: otworzyć Ustawienia (⚙), kolory się odświeżą. **SP9AGB 28.12: po zmianie węzła (inny port niż 23) wszystko ruszyło**; najpewniej coś u niego blokuje port 23, którego używa domyślny węzeł dxc.ve7cc.net:23. **Decyzja Tomka 28.12: „zostaw jak jest”** – program NIE przechodzi sam na inny węzeł; przy takim zgłoszeniu radzić zmianę węzła w Ustawienia → Klaster. Miał znak SQ9TN, bo zaczynał od pierwszych wersji.
  14. **PO budowie 3.5.1** (zgłoszenie Tomka 28.12: SP9AGB z JO90LS stał na kuli ok. 55 km od SQ9TN w JO90MT, a to ok. 7 km): punkt własny był dobry, położenie SP9AGB przyszło z zewnętrznego serwisu spotów. Teraz lokator z logu albo z pobranych danych QRZ / HamQTH ma pierwszeństwo (`globeGrids`, `globeKnown` w `globe.go`, test `globegrid_test.go`);
      nie dotyczy miejsca podanego dla tej pracy (park, PSK Reporter z 6-znakowym lokatorem). Bez lokatora w logu i w QRZ zostaje położenie z serwisu.
  15. **PO budowie 3.5.1** (Tomek 28.12: przy SP9AGB w logu imię i QTH są, lokatora brak, choć na qrz.com jest): najpewniej darmowe konto QRZ nie podaje lokatora programom (Tomek potwierdził: nie ma abonamentu XML, tylko 100 darmowych zapytań dziennie). Teraz braki uzupełnia HamQTH, jeśli jest login (`fillGaps` w `lookup.go`, test `lookupgap_test.go`); instrukcje PL/EN uzupełnione.
      Tomek założył 28.12 konto HamQTH. Po budowie następnej wersji sprawdzić u niego: wpisać SP9AGB w pole ZNAK, ma się pojawić JO90LS (o ile Arek ma lokator w HamQTH), a na kuli Arek ma stać tuż obok SQ9TN. Na prawdziwym HamQTH niesprawdzone.
  16. **PO budowie 3.5.1** (zrzuty Tomka 28.12): trzy napisy trafiały w złe miejsce, bo dwa teksty miały w kodzie tę samą nazwę. (a) AUDIO, dźwięk przestrzenny: był tam opis przycisku „Spot” (tylko 3.5.1); nagłówek ma teraz małą czcionkę bez koloru, jak „NR AI” obok (Tomek 28.12, `#d-sp>b` w `web/v1.css`); (b) ptaszek „Łącz automatycznie przy starcie” (Ustawienia → CAT) miał podpis „(auto)” – u wszystkich od 3.0.0, więc Paweł 161OS222 też widzi „(auto)”;
      (c) Ustawienia → Stacja i QRZ: opis kolorów zamiast opisu danych korespondenta (PL/EN, od 3.0.0; w innych językach odwrotnie, w Wyglądzie). Same funkcje działały dobrze. Pilnuje tego test `testdata/i18n_test.js`: nowy tekst = nowa nazwa klucza.
  17. **PO budowie 3.5.1** (pytanie Tomka 28.12, zgoda na napis): bramka VAD AUTO otwiera się przy mowie całkowicie (zmierzone, także przy szumie głośniejszym od głosu), ale napis „AUTO −12 dB” stał też w czasie mowy. Teraz w mowie „mowa 0 dB”, w przerwie „AUTO −12 dB” (`vadAutoTxt` w `web/panel.js`, `gs` z `dsp-worklet.js`, test `vad_test.js` pkt 9). Dźwięk bez zmian.
  18. **W 3.5.2** (prośba Tomka 28.12: „daj regulację czułości wykrywania mowy już teraz”, płynna): suwak „Czułość mowy” w NR AI (`P.dsp.rnnSens` 0–100, 50 = bit w bit jak dotąd), działa w AUTO i przy bramce ręcznej (`vadSens` w `web/vadauto.js`, test `vad_test.js` pkt 10). Nauka szumu w AUTO bez zmian. Zmierzone na sztucznej mowie, na paśmie nie.
  **Znak SQ9TN w nowej instalacji: sprawdzone 28.12 na uruchomionym programie, NIE MA** (pola i pliki czyste). Zostaje tylko u tych, którzy zaczynali od 2.0.5 lub starszej i nie wpisali swojego. Propozycja (czeka na zgodę Tomka): takim raz wyczyścić znak i poprosić o własny; nie dotyczy kont z loginem QRZ SQ9TN.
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
  **28.12: u Jaya program się uruchamia i jest stabilny** (przyczyny wyłączeń nie podał). Zamówił ESP32 jak do DX10 Console, chce widma w FTDX10 = możliwy drugi tester płytki ACC.
- **Widmo FTDX10 / FTDX101D z płytki ACC – W KODZIE 27.12 (lista 3.4.2, punkt 9), czeka na testera:** 161OS222 ma FTDX10 i ESP32-S3 z programem DX10 Console (dx10console.pl); 28.12 przysłał opis formatu i uruchomił widmo we własnej przeróbce sTRXdr.
  Format dodany 28.12 (`dx10con`, `accNextDX10`: `AA 55 00 10` + 4096 B). **Sprawdzony na prawdziwym nagraniu 161OS222 (143 z 143 ramek; test `TestAccDX10ConsoleRecording`):** częstotliwość, SPAN, emisja i położenie stacji dobre. SPAN czytamy z naszego miejsca (2900+130) – w innych nagraniach FTDX10 miejsce z opisu Gemini (2900+62) jest zerem.
  „Węższy pas w środku” z jego opisu to zwykła stacja SSB (ok. 3 kHz w widoku 100 kHz), nie błąd. Płytka restartuje się od zmian DTR/RTS (jest to w nagraniu), dlatego RTS zostaje niski, DTR wysoki.
  Do sprawdzenia przez 161OS222 na 3.4.2 (Windows, na żywo): czy widmo rusza i wraca po ponownym starcie programu, zmiana SPAN, CENTER i FIX. DX10 Console jest płatny i zamknięty (nie GPL) – kodu nie używać, nie rozbierać; GPL jest tylko DX10 Digital.
  Drugi możliwy tester: kolega Tomka z FTDX101D. Wi-Fi możliwe później (`docs/SCU-LAN10.md`).
- **PTT przez RTS/DTR w radiach Hamlib („zrób PTT przez RTS”, 25.12; zgłoszenie IC-725, Hamlib 3014) – ZROBIONE na gałęzi roboczej, po 3.3.11, na prawdziwym radiu niesprawdzone:** Ustawienia → Radio → Inne radio (Hamlib) → „PTT (nadawanie)”: przez CAT (domyślnie, bez zmian) / RTS / DTR + port (pusty = ten sam co CAT).
  `hamlibptt.go`, zapis też w profilach, kluczowanie dalej tylko przez `ptt.go`. Sprawdzone z prawdziwym `rigctld` i udawanym IC-725: linia opada po połączeniu, puszczeniu PTT i rozłączeniu. Awaria programu: Windows – obiekt zadania, Linux/macOS – strażnik (`hamlibPTTGuard`). Linux: ok. 50 ms impulsu przy otwarciu portu (system, nie do obejścia).
  3.3.12 nie było – weszło od razu do 3.4.0 (decyzja Tomka 26.12).
  **Przed wydaniem:** próba u zgłaszającego (Windows, COM3, 9600, RTS) na sztucznym obciążeniu; dopisać do „Nowości”.
- **SSTV nie wykrywa trybu (zgłoszenie Tomka 25.12) – POPRAWIONE na gałęzi roboczej („Popraw SSTV”), w 3.3.10, na radiu niesprawdzone:** dźwięk do SSTV idzie przed filtrami programu, ale za filtrem radia. Było: start tylko z nagłówka VIS, filtr radia nieustawiany, zawsze DATA-U.
  Jest: (1) filtr 3000 Hz jak w PSK31 (Yaesu; po wyjściu wraca poprzedni); (2) tryb także z rytmu impulsów 1200 Hz (`sstv/rhythm.go`), ekran się czyści, obraz bez nagłówka kończy się 6 s po zaniku synchronizacji; próby: do ok. 5 dB SNR, 1 h szumu bez fałszywego startu;
  (3) ręczny tryb pod obrazem (po włączeniu modułu zawsze Auto), komunikat o nieobsługiwanym trybie; (4) 160/80/40 m = DATA-L, 3,735 i 7,165 MHz (wstęga ustawiana przy włączaniu modułu, nie przy zmianie pasma w trakcie).
  Do sprawdzenia przez Tomka: 14,230 (włączenie w trakcie obrazu), 40 m LSB, powrót filtra i emisji po wyłączeniu modułu. PD160/240/290 i MMSSTV MP/MR/ML nadal bez dekodowania.
- **Zgłoszenie IS0FVE (Fabio, 25.12, zdjęcie + film):** (1) Ustawienia otwierają się przy każdym starcie = puste pole Lokator (`needCall` w `web/v1.js`; działa celowo, wystarczy wpisać lokator); (2) okno S-metra po starcie znów na 1. monitorze: na filmie otwiera się na styku dwóch monitorów i rozciąga na pierwszym.
  **(2) ODTWORZONE I POPRAWIONE 25.12 („Popraw okno S-metra”), w 3.3.10:** nawet ze zgodą Chrome okno zapisane jako „na cały monitor” wypełniało pierwszy ekran i gubiło zapamiętane miejsce. Teraz `modFillAt` (`web/modwin.js`) najpierw przechodzi na zapamiętany monitor, potem go wypełnia (też odczepione moduły).
  Sprawdzone w Chrome z 2 udawanymi monitorami, na prawdziwych nie. Bez zgody Chrome („zarządzanie oknami”) okno nadal zostaje na pierwszym – tego program nie obejdzie. Po aktualizacji okno trzeba raz przenieść. Odpowiedź po angielsku dostał Tomek w czacie.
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

- **DECYZJA TOMKA 28.12: po 3.6 własna baza lokatorów na komputerze użytkownika** (nie na Netlify, nic nie wychodzi do internetu). Program sam zapamiętuje znak, lokator i datę **zewsząd, gdzie przy znaku pojawi się lokator (Tomek)**: FT8/FT4, PSK Reporter, QRZ, HamQTH, log (też wpisany ręcznie i import ADIF), spoty i ich komentarze, rozmowy CW/PSK/RTTY; limit ok. 100 tys. znaków (ok. 5 MB), najstarsze wypadają.
  **Lokator z bazy jest brany jako OSTATNI (Tomek), dopiero gdy nie dadzą go źródła z internetu** (QRZ, HamQTH, na kuli też serwis spotów) ani log; przed samym środkiem kraju. Krótki (4 znaki) nie zastępuje dokładnego (6 znaków) z tego samego pola; znak z /P i praca z parku nie zmieniają wpisu domowego (propozycje Claude). Nie zapisywać lokatorów wyliczonych ze środka kraju (`fillRep` w `pskr.go` robi tak dla RBN).
- **DECYZJA TOMKA 28.12: po 3.6 wysyłanie logu do LoTW, eQSL i Club Log** (wynik porównania z innymi programami: największy brak naszego logu). Dziś log wysyła tylko do QRZ Logbook. Nie zaczynać przed wydaniem 3.6.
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
