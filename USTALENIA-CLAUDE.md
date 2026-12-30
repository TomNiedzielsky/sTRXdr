# Ustalenia z Tomkiem (SQ9TN) – praca z Claude

Plik dla Claude: przeczytaj na początku każdej sesji. Ostatnia aktualizacja: 2026-12-30 (po wydaniu 3.6.0).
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
- **Przed budową wersji finalnej (publicznej) ZAPYTAĆ Tomka o kawy (jego prośba 24.12):** kto nowy postawił kawę i jak go podpisać; dopisać w programie (`web/supporters.js`) i na stronie, dopiero potem budować. SP9PG i IS0FVE są od 3.4.0; **bozzman33 (wspierający) i tester 161OS222 (płytka ACC; wszędzie sam znak, bez imienia – Tomek 28.12) dopisani 28.12, są od 3.5.0**; **M0KVC (wspierający) dopisany 28.12 w programie i w kodzie strony (strona niewgrana), wchodzi do 3.6**; **SQ2LG i fultonfarmslc (wspierający) dopisani 29.12**; wszyscy są od 3.6.0; **Andrzej Rusilowicz, OM8GT i Bartłomiej Sztachański (wspierający) dopisani 30.12 po wydaniu 3.6.0** w programie i w kodzie strony (strona niewgrana), wchodzą do następnego wydania (SP9AQF i Andrzej Rusilowicz to może ta sama osoba; Tomek 30.12: brak pewności, zostają oba wpisy); pytać tylko o nowych.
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

- **3.6.0 OPUBLIKOWANA 30.12.2026** (Tomek: „wydajemy 3.6 na wszystkie platformy”, „wrzucaj 3.6 z poprawką”): `main` = tag v3.6.0 = 2837110, Release 9 plików, strona Netlify wgrana i sprawdzona.
  Zakres: 3.5.1–3.5.9 (lista „DO 3.6”, 43 punkty, z tym, co niesprawdzone na radiu: archiwum) + dwie poprawki Polowania z 30.12: (a) kraj zaznaczony ręcznie nie znika przy „tylko brakujące”, zostaje z ✓, drugi klik cofa (`hdMissing`); (b) „Powiadamiaj o wszystkich brakujących krajach” zapala dzwonki 🔔 przy wszystkich brakujących (zablokowane), po odznaczeniu zostają ręczne (`hdLit` w `web/huntdx.js`).
  Zdjęcie Tomka na stronie (`strona/assets/hero-3.6.webp`): w logu zakryte dane 3 obcych stacji. Post na FB PL/EN: `docs/POST-FB-3.6.md`. Instalator i APK u Tomka: `5. Wersje testowe\3.6.0`.
  **QRZ potwierdzone 30.12 na prawdziwym koncie Tomka (kupił XML):** „Pobierz z QRZ” = 469 łączności, 0 nowych, bez duplikatów; wysyłanie też działa. Kraje: program 100, QRZ 102 – różnica to błędne kraje w logu QRZ (LZ0WWA 9.01.2026 = Szetlandy Płd., SV6TAC/P 11.03.2026 = NON-DXCC); Tomek poprawił, licznik QRZ dalej 102, przyczyna nieustalona (potrzebny świeży plik ADIF).
  Testy JS z GitHuba (`src/testdata/*_test.js`) uruchamiać wszystkie także lokalnie przed wydaniem: `updinfo_test.js` od 3.5.5 nie przechodził tylko tam (błąd testu, nie programu).
- **DO NASTĘPNEGO WYDANIA (w kodzie po 3.6.0, gałąź robocza):** (1) okno odinstalowania (Windows) ma na górze „Coś nie działa? Napisz na sq9tn.cq@gmail.com – naprawimy usterkę.” (PL/EN, klik otwiera pocztę; `instalator/powod.nsh`, prośba Tomka 30.12). Obejrzane w Wine, na prawdziwym Windows nie; kliknięcia w adres nie sprawdzano. Przy wydaniu w instrukcjach PL/EN (3.2) zamienić „od następnej wersji po 3.6.0” na numer.
  (2) **Polowanie: kraj z numeru DXCC w logu (zgłoszenie Bogdana 30.12: Bouvet, Navassa i Rotuma „nie zaliczone”)** – odtworzone: `cty.dat` nie zna dawnych wypraw (3Y0J = Antarktyda, K1N = USA, 3D2AG/P = Fidżi). Teraz: numer z ADIF (wszystkie 340 krajów) → nazwa wyspy lub terytorium z COUNTRY (`dxccPlaces`; Tomek 30.12: „może dotyczyć wielu innych QSO”) → znak (`dxccnum.go`). Zostaje luka: log bez numeru i bez nazwy kraju. **Przy wydaniu dopisać do „Nowości” (`web/news.js`): po aktualizacji raz wczytać log ponownie („Pobierz z QRZ” albo Import → Importuj), wtedy uzupełnią się kraje.** Log wczytany wcześniej: wczytać plik jeszcze raz, uzupełnią się tylko numery.
  Możliwa przyczyna „100 w programie, 102 w QRZ” u Tomka (jego podejrzenie, niepotwierdzone): sprawdzić po „Pobierz z QRZ”. Spoty z Clustera dalej rozpoznawane po samym znaku (nowa wyprawa 3Y0… = Antarktyda, dopóki `cty.dat` jej nie zna). Też tu w instrukcjach (13.8) numer wersji.
  (3) **Próba FT8 i FT4 na wszystkich 9 modelach (prośba Tomka 30.12; udawane radia, nie prawdziwe):** od CQ do końca nadawania FT8 ok. 13,5 s, FT4 ok. 6 s, dźwięk się dekoduje, po wyłączeniu wraca 14,074 USB. Urwania po 7 s (SP9AQF) nie odtworzono.
  Przy okazji poprawione dwa błędy: moduł włączony w pierwszych sekundach po połączeniu CAT wyłączał się sam (`modeEntered` w `modes.go`; Tomek: raczej nikt tak nie robi); Hamlib nie zapamiętywał mocy sprzed modułu, a przy szybkiej zmianie FT8 → FT4 także emisji (`hamlibFresh` w `catx.go`).
- **NA PÓŹNIEJ (pomysł Tomka 30.12, „zastanowimy się jak”, nie zaczynać bez jego słowa): SPLIT w telefonie (APK).** Dziś telefon nie ma ani przycisku SPLIT, ani VFO-B, ani znaku, że split jest włączony. Program na PC już to umie (`tuneB`, `ST1;`, `splitInd` w `web/v1.js`), więc chodzi głównie o ekran telefonu (`web/m/`).
  Propozycja Claude do rozmowy: przycisk SPLIT, częstotliwość nadawania pod główną, szybkie „+1 / +2 / +5 kHz” i wyraźny napis „SPLIT TX”. Do ustalenia: wygląd, radia Hamlib i Icom, zegarek i auto (choćby sam napis).
- **Punkt 29 (czeka na słowo Tomka) – 40 i 30 m w zimową noc:** ocena „noc = 40 m bardzo dobra” nie zna pory roku ani godziny. Obserwacja Tomka 29.12 ok. 00:40, SFI 105, Kp 2: 80 m aktywne, 40 m „już dawno nie żyje”. Propozycja: pora roku i godzina, tak samo w programie i na jego stronie; zbierać jego obserwacje.
- **Pomysł Fabia 28.12 „SDR TX MUTE” (bez decyzji Tomka, nie zaczynać):** wyciszać odbiór, gdy S-metr przekroczy próg; tylko jako opcja domyślnie wyłączona, z napisem i przyciskiem przywracania. **Po 3.6 (zgoda Tomka):** podgląd dźwięku („Audio scope”) pod widmem w AUDIO, domyślnie wył.; najpierw pokazać Tomkowi obrazek.
- **Zgłoszenia i życzenia użytkowników (stan 30.12):** czekamy na Pawła 161OS222 (ptaszek autopołączenia CAT; zgoda na 5 ramek nagrania), Fabia IS0FVE (instalacja z IC-7300), Jaya KI5VIR (płytka ESP32 z FTDX10).
  **Życzenia Jeffa (28.12, do decyzji Tomka, nie zaczynać):** szablony logu i log POTA z numerem parku (dziś brak takiego pola); więcej klastrów DX (dziś jeden węzeł Telnet naraz). Propozycja: POTA po 3.6.
  **Jeff (29.12) = możliwy pierwszy tester prawdziwego rotora:** ma antenę Yagi, zapytany o model rotora i sterownika.
  **Życzenia Fabia IS0FVE (29.12, do decyzji Tomka, nie zaczynać):** większe cyfry VFO (małe monitory), numer kanału CB widoczny przy częstotliwości na 27 MHz (dziś tylko po otwarciu „CB ▾”; `cbFind` już liczy kanał), zapisywana lista częstotliwości (dziś 5 pamięci QMB). Propozycja: numer kanału CB jako pierwszy (mały), lista częstotliwości po 3.6.
  **Chromebook (pytanie po francusku, 29.12: IC-7300 + Acer CB514-4H, i3-N305):** nikt nie sprawdzał. Teoretycznie wersja Linux w „środowisku Linux” ChromeOS, bez Chrome w Linuksie (okno otwiera wtedy zwykły Chrome Chromebooka i to on ma widzieć kartę radia). Odpowiedź FR przygotowana w czacie; czekamy na próbę.
  **Edin Gacic (Messenger, 30.12): FT-710 i Mac = możliwy pierwszy tester wersji macOS**; miał kłopot z uprawnieniami, po 3.5 ma spróbować. Używa routera Mango z „mango-remote” (udaje SCU-LAN10) i pyta o obsługę w sTRXdr: opis w `docs/SCU-LAN10.md`, decyzja z 28.12 (odpuszczamy) bez zmian.
  **Zgłoszenie Bogdana (Messenger, 30.12; IC-7300, „od 3.0.5”):** przy wyłączonym sTRXdr, a włączonych Logger32 i JTDX, JTDX pokazuje błąd Hamlib. W kodzie: przy zamykaniu program wyłącza wysyłanie widma i zwalnia port, ustawień CI-V w radiu nie zmienia. Podejrzenia (niepotwierdzone): (1) prędkość CI-V USB w radiu ustawiona pod nas na 115200, a w JTDX/Logger32 stara; (2) JTDX ustawiony na nasz serwer CAT (127.0.0.1:4532), który bez sTRXdr nie działa; (3) Logger32 i JTDX na jednym porcie COM; (4) sTRXdr został w tle. Czekamy na odpowiedzi.
  **Odpowiedzi Bogdana 30.12:** błąd także przy samym JTDX („Błąd protokołu podczas pobierania częstotliwości aktualnego VFO”), JTDX wprost przez COM6, prędkości takie same, Logger32 sam działa, sTRXdr nie ma w procesach; po odinstalowaniu sTRXdr problem znika, a przy instalowaniu kolejnych wersji wraca „powyżej 3.0.5”. Podejrzenia 2, 3 i 4 odpadają.
  Porównanie v3.0.5 z v3.1.0 i v3.2.0: **przyczyny nie znaleziono** (rozmowa z IC-7300 prawie bez zmian). Trop: dane widma zostają włączone w radiu; „wyłącz” szło raz, tuż przed zamknięciem portu. W KODZIE PO 3.5.7: idzie 3 razy z przerwami (`scopeoff.go`, `scopeoff_test.go`). Niepotwierdzone, że to pomaga: `rigctl` 4.5.5 znosi dane widma bez błędu. Do ustalenia: dokładny numer pierwszej złej wersji, czy pomaga wyłączenie radia, czy błąd jest bez uruchamiania sTRXdr.
  **30.12, PRZYCZYNA POTWIERDZONA dziennikiem Bogdana (3.5.7):** przy startach 10:18 i 10:31 radio wysyłało widmo, zanim program je włączył (zostało z poprzedniego zamknięcia; „wyłącz” szło kilka ms po TX0), a przy starcie 10:36 było cicho (najpewniej po wyłączeniu radia). Opis: u Bogdana po wyłączeniu i włączeniu radia sam JTDX działa, więc sTRXdr zostawia coś włączone w radiu. IC-7300 pomija ramkę przychodzącą zaraz po poprzedniej (`civGap`), a „wyłącz widmo” szło raz, tuż po odpytywaniu. Odtworzone testem (`TestScopeOffAfterPoll`, udawane radio). Poprawione: 3 razy z przerwami przy rozłączeniu i przy zmianie źródła widma; autopołączenie nie rusza już przy zamykaniu programu (`shutdown`). **Potwierdzone przez Bogdana na 3.5.8 (30.12).** Obejście: wyłączyć i włączyć radio po zamknięciu sTRXdr.
  **Zgłoszenie Andrzeja SP9AQF (30.12; FTDX101MP, Windows 10, FT8, wersja nieznana):** (1) „nie nadaje CQ po naciśnięciu CQ, rusza po Auto TX” = program działa tak celowo (`rigOK` w `modes.go` wymaga Auto TX; powód widać pod listą dekodów), ale instrukcja 17.2.2 mówi to niejasno; (2) nadawanie kończy się po ok. 7 s: **przyczyna nieznana, nieodtworzone**. Rozstrzygnie dziennik (linia „PTT OFF (powód) po X s”, „OCHRONA SWR”). Podejrzenia: ochrona SWR, zanik trzymania PTT z okna, włączony FT4 zamiast FT8 (tam nadawanie trwa ok. 5 s). Czekamy na wersję i dziennik.
  **Wzmianka 30.12:** blog simonthewizard.com (CB i krótkofalarstwo) sam napisał krótką notkę o sTRXdr: https://simonthewizard.com/2026/12/30/new-strxdr-supporting-some-icom-yaesu-hf-transceivers/ (nasz opis z README + link, bez oceny; tego dnia 33 wejścia stamtąd).
  **Artykuł 30.12:** słowacki portal cq.sk (autor OM0AAO) opisał cały program, wersja 3.5.0, rzeczowo i życzliwie, też po polsku: https://cq.sk/pl/strxdr-autorstwa-sq9tn/ . W artykule nieaktualne od 3.6: numer wersji i „nic nie wysyła do DX Clustera” (jest przycisk Spot).
  **Strona, sekcja „Media” (prośba Tomka 30.12):** linki do artykułów o programie; w kodzie (`strona/index.html`, `#media`), niewgrana, czeka na OK Tomka. Nowy artykuł = nowa karta na początku, link osobno dla PL i EN.
  **Promocja 29.12:** Tomek wysłał zgłoszenie do DXZone (Software → Radio Control), czekamy na wpis. 30.12: Tomek założył wątek o sTRXdr (wersja 3.5) na forum PKI: https://sp7pki.iq24.pl/temat/681035-strxdr-darmowy-program-do-sterowania-radiem-yaesu-icom-hamlib (od 30.12 sesja w środowisku „sTRXdr” może ten wątek czytać, pisze tylko Tomek). Obrazek w wątku to `strona/assets/hero-3.2.webp` z naszej strony: tego pliku nie usuwać ani nie zmieniać mu nazwy.
  **Serwer TCI (pytanie Dave'a: OpsLog + IC-7300MK2; Tomek 29.12: „zbadaj temat”, ma być uniwersalny) – ZBADANE, nie zaczynać bez słowa Tomka:** wyniki w `docs/TCI.md`. Licencja MIT, wersja 2.1. Propozycja: po 3.6, najpierw samo sterowanie, dźwięk później.
  Dave dostał radę: dwa porty COM radia (A = sTRXdr, B = OpsLog); czekamy, czy działa.
  **Znak SQ9TN: DECYZJA TOMKA 28.12 – nie ruszać, nie proponować.** Od 2.1.0 program nie ma wpisanego znaku (nowa instalacja czysta, sprawdzone). Sama aktualizacja go nie usuwa: zostaje tylko u tych, którzy zaczynali od 2.0.5 lub starszej i nigdzie nie wpisali własnego (jak SP9AGB); takim radzić wpisanie znaku w Ustawienia → Stacja i QRZ.
- **DECYZJE TOMKA 28.12 (zakres 3.6):** robimy SSTV PD160/240/290, płynny S-metr na zegarku, kopię ustawień programu, spot do klastra, doradcę pasma + kulę ziemską w JEDNYM osobnym oknie („czym więcej opcji na początek, tym lepiej, później zdecydujemy, co zostaje”).
  NIE: zestawy audio przypisane do emisji. Wielkanocne S-metry mogą poczekać. Na przyszłość: automat QRZ Logbook, nagranie przy QSO, budowa jednym poleceniem. **Księżyc na kuli ma stać tam, gdzie jest naprawdę** (sprawdzone z efemerydami, błąd do 0,3°).
- **DECYZJA TOMKA 26.12: zbieramy zmiany i budujemy dopiero, gdy będzie ich więcej** („a nie tak co sekundę nowa budowa”). Nie proponować budowy po każdej poprawce; każdą zmianę dopisywać do listy poniżej. Buduje się na słowo Tomka.
- **Powód odinstalowania (prośba Tomka 26.12, listę zatwierdził) – ZROBIONE, publicznie od 3.5.0, strona wgrana 28.12:** pierwsze okno deinstalatora Windows (`instalator/powod.nsh`), 10 powodów, domyślnie „Nie chcę podawać powodu” = nic nie wychodzi. Wysyłany tylko powód i wersja, po potwierdzeniu odinstalowania; w panelu 2 nowe karty.
  Sprawdzone w emulatorze Windows (Wine) z podstawionym `curl`, na prawdziwym Windows i prawdziwej stronie nie. **Stronę wgrać PRZED wydaniem programu** (stary serwer odrzuca `bye`). Działa dopiero przy odinstalowaniu wersji 3.4.1+; Linux, macOS i Android nie mają deinstalatora z pytaniem. To nie jest liczba wszystkich odinstalowań.
  Wine w chmurze: uruchamiać przez `env -i PATH=… HOME=… WINEPREFIX=…` (inaczej się wywala), potrzebne `wine32:i386`.
- **Podsumowanie tygodnia ze statystyk – tylko na prośbę Tomka (29.12).** Liczyć pełne doby sobota–piątek, bez koloryzowania; pobrania ≠ instalacje, a sumy dni ≠ liczba osób. Odczyt: `/api/panel?dni=all`, gotowy skrypt `python3 -I /root/.config/strxdr/panel.py`, hasło obok w `panel-haslo` (za zgodą Tomka 27.12; poza git, nie wypisywać). Gdy kontener będzie nowy i pliku nie ma: poprosić Tomka, nie szukać.
  Punkt wyjścia 26.12, 16:38 (święta): 245 instalacji od 17.12, 36 krajów, 152 aktywne w 7 dni, 20 dziennie (25.12: 20, w tym 7 nowych; 26.12: 20, w tym 12 nowych), 3.4.0 na 17, awarie na 3 instalacjach, powroty po 7 dniach: 8 ze 128. Szacunek wszystkich: ok. 300–350 (luźny). Licznik pobrań 3.1.0 zaniżony (pliki podmienione 19.12). Zwykły tydzień dopiero 11–17.01.
  **DECYZJA TOMKA 29.12 (zastępuje sobotnie i automatyczne): podsumowanie statystyk robić TYLKO, gdy poprosi; nie ustawiać harmonogramu i nie proponować.** Możliwa późniejsza karta „Szacunek użytkowników” w panelu (bez decyzji). Numerów instalacji ani wyłączonych statystyk nie śledzić (obietnica w instrukcji).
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
- **WIDTH w FTDX101 kończył się na 3,2 kHz (zgłoszenie Tomka 23.12; radio ma 4 kHz) – POPRAWIONE 23.12, gałąź robocza, na radiu niesprawdzone:** SSB i CW/RTTY/DATA do 4000 Hz. Przyczyna: tabela z instrukcji CAT 2308-L (yaesu.com nie ma nowszej) jest starsza niż instrukcja obsługi 2406-R (do 4000 Hz).
  Numery 22 = 3500, 23 = 4000 (CW 20, 21) wzięte z Hamlib i takie jak w FT-710. Do potwierdzenia na FTDX101D: 3,5 i 4 kHz z programu oraz gałką WIDTH w radiu.
- **Rozeznanie 23.12: klaster 11 m `cb.crx.cloud:7500` + FT8 na 11 m – DECYZJA TOMKA 23.12: wyjdzie w kolejnych wersjach, NIC PILNEGO (nie zaczynać bez jego słowa; kodu klastra nie ruszano):** serwer żyje, zwykły telnet z „login:” (login = znak, wg forum; po zalogowaniu niesprawdzone).
  Parser `DX de` przyjmuje znaki CB. Brakuje: drugiego węzła telnet (jest tylko jeden naraz), pasma 11 m w `BandOf`, kraju z numeru dywizji (`cty.dat` myli: 1AT = Zakon Maltański), częstotliwości FT8 11 m (27,265; druga 27,045).
  Format znaku (Tomek): cyfry + 2 litery + cyfry (161SD101, 161AT101); 3 litery (WGC) nie działają. Na 11 m używa się WSJT-CB (vash909, od WSJT-X).
  **Długie znaki w FT8/FT4 – POPRAWIONE 23.12 (zgoda Tomka), gałąź robocza, po 3.3.5, w eterze niesprawdzone:** znak typu SN100PZK / 161AT101 leciał zawsze jako skrót (obca stacja: „CQ <...>”). Teraz CQ, wywołanie i RRR/RR73/73 mają pełny znak (wiadomość typu 4, `full_sender` w `ft8/ft8.go`), za to bez lokatora i „DX”;
  raporty dalej ze skrótem (tak ma FT8). Tak samo odpowiedzi PJ4/SQ9TN. Zwykłe znaki co do tonu bez zmian: wzorzec `ft8/testdata/krotkie.txt`, test `ft8/longcall_test.go`. Przed wydaniem: jedna prawdziwa łączność kogoś z długim znakiem. Później, bez pośpiechu: klaster 11 m (osobne źródło obok krótkofalarskiego, własny znak CB – do próby potrzebny znak od Tomka), potem FT8 na 11 m.
- **Stałe decyzje i otwarte sprawy z tematów przeniesionych do archiwum (24.12):**
  **Decyzje Tomka:** poprawka błędu ma pierwszeństwo przed wszystkim; program ma być lekki, ale wygląd bez zmian; nowe przyciski NIE na górze paneli; na każde święta przy kolejnej wersji świąteczne S-metry (następne: Wielkanoc 28.03.2027);
  okno powitalne w KAŻDEJ nowej wersji (decyzja 28.12, zamiast „tylko nieparzyste”): na górze krótko nowości w punktach i kontakt sq9tn.cq@gmail.com, niżej prośba o kawę; kawa po polsku buycoffee, reszta buymeacoffee; pole z kawą na końcu instalatora domyślnie zaznaczone (potwierdzone 26.12); miniatura `og-3.0.4.png` zostaje; sum SHA-256 Tomkowi nie podawać; wydania bez pośpiechu; zmiany strony zbierać i wgrywać razem (limit Netlify).
  Pliki zapisane w 3.2 muszą się wczytywać bez zmian (nie zmieniać nazw kluczy ani wartości opcji); każda zmiana dekodera przechodzi bramkę przed i po (FT8, CW); RF/SQL to jeden suwak; odpytywanie radia co 2 s zostaje; zestawy audio = tylko filtry programu.
  **Nie wracać / nie zaczynać bez słowa Tomka:** Asystent fonii (usunięty), VU audio w oknie S-metra, konsola użytkowników, nowe radia Flex i IC-705.
  **Czeka na sprawdzenie:** serwer CAT z JTDX/WSJT-X + FT-710, potem M. Klein (IC-7300, JTDX + Log4OM); FT8 moc PO/ALC po zmianie toru (bez potwierdzenia cofnąć ec2861d); MAIN|SUB w IC-7610; autostart na Macu; Firefox na Linuksie; rotor na prawdziwym sprzęcie;
  PTT na SSB a jasność 3D, czarna skrzynka, S-metr ⧉ na 2. monitorze, siatka 3D, 🔔 na telefonie/zegarku/w aucie, okna po 3.3.7 na PC Tomka.
  **Do zbadania przy okazji:** okno miało raz ok. 15 kl./s (23.12, 16:24–16:33). Hasło panelu statystyk nie w repo.
  Dawna awaria portu COM (3.3.1, 3.3.5) = biblioteka `go.bug.st/serial`, naprawiona od 3.3.6 własną kopią; ślady: `sTRXdr_AI\4. BACKUP\awaria-2026-12-23`.
- **Ostatnie wydanie publiczne: 3.6.0 (30.12.2026)**; wcześniej 3.5.0, 3.4.0, 3.3.5 (tag = 2b7e4aa), 3.3.0, 3.2.0, 3.1.0. Przy wydaniu źródła SDR trzeba wgrać na Dysk od nowa.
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
