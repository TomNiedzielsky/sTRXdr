# Archiwum ustaleń z Tomkiem (SQ9TN)

Zamknięte tematy przeniesione z `USTALENIA-CLAUDE.md` 22.12.2026, bez zmian w treści. Bieżące zasady i decyzje są w tamtym pliku.

- **3.1.0 OPUBLIKOWANE 18.12.2026** (OK Tomka): `main` = 9408617, Release `v3.1.0`, strona Netlify; szczegóły testów 3D i modułów z 18.12: `git log` tego pliku. Zakładka SWEEP usunięta z prawego panelu PC.
- **3.1.2 zamknięte** – wszystko weszło do 3.2.0. Suwak % punktu zbiegu zostaje jak jest (decyzja Tomka 19.12).
- **Statystyki 18.12 (wgrane):** wykresy w czasie, karta „Dla sponsora” (opis PL/EN), okres do „od początku” – `netlify/lib/wzrost.mts`, `strona/staty/wzrost.js`. Dane w Netlify Blobs (magazyn `staty`) – wgranie strony ich nie kasuje; kod tylko dopisuje.
- **Źródła wejść (19.12, wgrane za zgodą Tomka):** `srcGroup` w `netlify/lib/staty.mts` (host z `document.referrer` → facebook/google/…/direct), karta „Skąd przychodzą”; bez znaczników `?z=` (decyzja Tomka). Jedno wejście „facebook” 19.12 = test Claude.
- **Licznik dzienny w statystykach (19.12, wgrane za zgodą Tomka, commit 3c523bf):** karta na górze `strona/staty/dzien.js` (dziś/wczoraj: nowe instalacje, działające, wejścia, „Pobierz” + tabela dni), `dailyRows` w `zestawienie.mts`; bez podwójnego kafelka „7 dni”. **Wykres godzinowy 19.12 (wgrane 19.12 za OK Tomka):** wejścia + „Pobierz” wg godziny polskiej (dziś/wczoraj/okres), godzina UTC w kluczu `hGG-` (`netlify/lib/godziny.mts`, `strona/staty/godziny.js`); starsze dane bez godziny.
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

## Przeniesione 24.12.2026 (bez zmian w treści)

„Bieżące” i „do sprawdzenia” w tych wpisach to stan z ich dnia; aktualny stan jest w `USTALENIA-CLAUDE.md`.

- **Stare wersje testowe (z „Wydania”):**
  **3.1.2 (19.12 wieczór, sam instalator Windows):** SHA-256 9233a46a…305566, Dysk `sTRXdr/3.1.2` (3 części); + skala głębi 3D stała/AUTO/AUTO-HOLD (10 s), kawa wg języka.
  **3.1.1 (19.12, sam instalator Windows):** SHA-256 ef2044e5…f0ba, w `5. Wersje testowe\3.1.1`; zakres = wszystko po 3.1.0 (lista w czacie 19.12).
- **3.3.8 – WERSJA TESTOWA (24.12 wieczór, „zbuduj wersję i wrzuć mi na dysk”), tylko Windows, bez publikacji:** `paczka/sTRXdr-3.3.8-setup.exe`; zakres: 3.3.7 + „Oszczędzaj procesor”, Poświata domyślnie wył. Zastępuje 3.3.7 (też przy wydaniu publicznym po świętach).
  U Tomka złożona i sprawdzona: `sTRXdr_AI\5. Wersje testowe\3.3.8`; części na Dysku `sTRXdr/Wersje testowe/3.3.8`. Najpierw zmierzyć u niego procent bez opcji i z nią (dotąd ok. 20%), potem kolega. Do sprawdzenia też okna z 3.3.7 i lista z 3.3.6.
- **„Oszczędzaj procesor” (prośba Tomka 24.12: „dodaj opcję”, „Ustawienia – wygląd”) – ZROBIONE, jest w 3.3.8, na Windows niesprawdzone:** `web/cpusave.js`, domyślnie wył.; rysowanie ok. 30/s i bez poświaty.
  Zgłoszenie kolegi Tomka (FTDX101D + SDRplay, ThinkPad L13, i3-10110U, 2 rdzenie): sTRXdr z oknem i SDR ok. 55% procesora. U Tomka (i5-1145G7, 3.3.6, 2D, FT-710, 60 Hz): 19% całości = 1,5 rdzenia (proces grafiki Chrome 80% rdzenia, okno 64%, sam program 3%).
  Pomiar w chmurze (bez karty graficznej): poświata to prawie połowa pracy okna (83 → 44%), z „Oszczędzaj” bez poświaty 29%. Osobno: `updInfo` nie wpisuje już tych samych napisów przy każdej ramce (u wszystkich; test `updinfo_test.js`).
  **Decyzja Tomka 24.12: Poświata z automatu wyłączona** (też raz u obecnych użytkowników, `P.glowV2`; kto włączy, temu zostaje), w instrukcjach PL/EN opis, że obciąża procesor.
  **Pomiar u Tomka 24.12 po wyłączeniu Poświaty (3.3.6, 2D): bez poprawy, 20,6–22,2% wobec 19,2%** – z kartą graficzną Poświata nie jest przyczyną. Podejrzenie: rysowanie 60 razy/s, choć FT-710 daje ok. 11 ramek/s; niepotwierdzone, rozstrzygnie pomiar z „Oszczędzaj”.
  Kolejne próby 24.12: 19,6–23,5% bez Poświaty i bez innych okien Chrome; po zmianie stylu S-metra Tomek też widzi ok. 20% – świąteczny S-metr nie jest przyczyną.
  **Zasada Tomka 24.12: program ma być lekki (ludzie mają przy radiu stare komputery), ale „wizualnie nic się nie zmienia, wygląda super”** – odchudzać tylko to, czego nie widać. Obciążenie zgłosił tylko ten jeden kolega.
  **3.3.8 u Tomka z „Oszczędzaj”: 16,8–19,3% wobec ok. 20%. Przyczyna słabego wyniku:** pasek S (`#sbarFill`) miał dodatkową animację CSS i malował okno 60×/s mimo opcji. POPRAWIONE w 3.3.9 (`v1.css`, klasa `body.cpusave`).
  Próba na karcie Tomka (kopia okna, sztuczne widmo, okno + grafika, % jednego rdzenia): bez opcji 128–151, z opcją stare 90–104, z poprawką 79–83. Bez opcji poprawka nic nie daje: tam kosztuje samo odświeżanie okna 60×/s, nie jeden element (słupki, kropki, S-metr, wodospad – każde z osobna bez wyraźnego wpływu).
  Do sprawdzenia po budowie: procent u Tomka i u kolegi z opcją i bez.
- **3.3.7 – WERSJA TESTOWA (24.12, „Buduj” Tomka), tylko Windows, bez publikacji:** `paczka/sTRXdr-3.3.7-setup.exe`; zakres: 3.3.6 + poprawione wyskakujące okna (kod Go bez zmian). Zastępuje 3.3.6 w testach i przy wydaniu publicznym po świętach.
  Części + `zloz-3.3.7.ps1` na Dysku `sTRXdr/Wersje testowe/3.3.7` (komputer Tomka był wyłączony); po złożeniu części do kosza. Do sprawdzenia: okna na dwóch monitorach + lista z 3.3.6 niżej.
- **Wyskakujące okna (zgłoszenie Tomka 24.12, przy teście 3.3.6) – POPRAWIONE na gałęzi roboczej, jest w 3.3.7:** Ustawienia nie znikają po puszczeniu myszy obok okna, narożnik idzie za kursorem,
  okno daje się przesuwać za górny pasek, rozmiar i miejsce są zapamiętane (wcześniej rozmiar przepadał albo malał przy pomniejszonym programie). Okna 3D, czarnej skrzynki, rotora, CB, tłumacza, sweepu i pozostałe z paskiem idą równo z kursorem (`web/windrag.js`); okno 3D pamięta miejsce.
  Sprawdzone w Chromium na 3 wielkościach ekranu; na PC Tomka niesprawdzone.
- **AWARIA 3.3.5 U TOMKA 23.12 o 20:02:33 (ok. 2 min po starcie, przy odbiorze) – PRZYCZYNA ZNALEZIONA I ODTWORZONA, poprawka w 3.3.6:** program padł w `Cluster.Add`, ale klaster jest ofiarą: 4 bajty adresu na stosie wyzerowane z zewnątrz (`0x7ff7'3edc67b8` → `0x7ff7'00000000`).
  Winna biblioteka portu COM `go.bug.st/serial` v1.8.0 (`serial_windows.go`, `Read`/`Write`): struktura `Overlapped` leży na stosie gorutyny (`-m`: „does not escape”), a Windows zapisuje w niej wynik (status 0 = 4 bajty) po czasie; gdy Go przeniesie stos między `ReadFile` a `GetOverlappedResult`, zapis trafia w cudzą pamięć.
  Pasuje też do awarii 3.3.1 z 22.12 (nie biblioteka FTDI, jak podejrzewano). Dotyczy wszystkich wersji na Windows z CAT, rzadkie i losowe. **POPRAWIONE W KODZIE 23.12 (Tomek: „to poprawka krytyczna, priorytet”):** własna kopia biblioteki `src/third_party/serial` (`Overlapped` zawsze na stercie; `replace` w `go.mod`), test `serialheap_test.go`.
  **DOWÓD na PC Tomka (udawane porty, prawdziwy Windows, 20 s, 12 portów):** stara biblioteka 40–45 uszkodzeń pamięci, każde = te same 4 wyzerowane bajty co w awarii; poprawiona 0 (dwa razy). Bufor danych też wymuszony na stercie (`naSterte`; w `scu_acc.go` leżał na stosie).
  **Stała decyzja Tomka 23.12: poprawka krytyczna i każda poprawka błędu ma pierwszeństwo przed wszystkim innym.** Ślad i dziennik: `sTRXdr_AI\4. BACKUP\awaria-2026-12-23`.
- **STAN 23.12 wieczór – WAKACJE:** 3.3.5 OPUBLIKOWANA („publikuj wszystko” Tomka): `main` = tag v3.3.5 = 2b7e4aa, Release 9 plików (pobrane i sprawdzone), testy GitHub zielone, strona Netlify wgrana ze śniegiem,
  poprawionymi statystykami (sumy na żywych danych się zgadzają: „z godziną” + „bez godziny” = razem) i bez obrazka 3D. Nic nie jest w toku. Tomek: do końca świąt „tylko coś dla przyjemności, z nudów” – nie proponować wydań ani dużych prac.
  Najważniejsze na następną wersję: PTT RTS/DTR w Hamlib („WAŻNE” w „Plan dalej”). W prawym dolnym rogu strony Netlify dokłada znaczek „Powered by Netlify” (nie z naszego kodu; zauważone 23.12).
  Posprzątane 23.12: części wydań na Dysku w koszu; na PC stare instalatory testowe i foldery robocze wydań są w `5. Wersje testowe\_stare - mozna usunac` (Tomek może skasować). Zostały 3.2.0, 3.3.0 oficjalna, 3.3.5. Folderów 3.1.1 i 3.1.2 na Dysku złącze nie może usunąć. Przy następnym wydaniu źródła SDR trzeba wgrać na Dysk od nowa.
- **3.3.5 – wydanie na święta (decyzja Tomka 23.12: „dajmy wersję 3.3.5 dla ludzi, niech to będzie poprawka do 3.3”):** wyjątek od zasady X.Y.0. Zbudowane wszystkie systemy + PDF, `paczka/release-3.3.5`;
  zakres: 3.3.4 + „Uruchamiaj razem z systemem”. **Okno z kawą pokazuje się znów wszystkim, w 3.4 go nie będzie** (`thanksKey` w `thanks.go`). Strona: delikatny śnieg na belce 1.12–15.01, sam znika (prośba Tomka). Rotor opisany jako niesprawdzony na prawdziwym sprzęcie.
  Wspierający (Tomek 23.12): dopisany SP2CHA w programie i na stronie; SQ7OTH i poprawny SQ5MGD już były. Po dopisaniu 3.3.5 przebudowana – wcześniejszy plik 3.3.5 na PC Tomka zastąpiony.
  **IC-725 (zgłoszenie 23.12):** Hamlib bez PTT przez CAT, potrzebny RTS na tym samym porcie co CAT – patrz „WAŻNE” na początku „Plan dalej”.
  Pomysł Tomka: świąteczne S-metry = gadżet, ludzie mogą kręcić filmiki w przerwie świątecznej (post na FB).
- **3.3.4 – wersja testowa dla Tomka (23.12, „Budujemy 3.3.4”):** tylko Windows, bez publikacji, `paczka/sTRXdr-3.3.4-setup.exe`. Zakres: 3.3.3 + Auto RF Gain na FT-710 (SQ0), okna wracają na cały monitor, choinka na S-metrze przy pierwszym starcie,
  wybrany styl S-metra widać od razu po starcie. Testy i `-race` OK; instalator na PC Tomka: `sTRXdr_AI\5. Wersje testowe\3.3.4`. **POTWIERDZONE PRZEZ TOMKA 23.12: „wszystko działa”** (Auto RF na FT-710, okna na cały monitor, choinka po starcie). Nic nie jest w toku; wydanie publiczne tylko na jego słowo.
- **„Uruchamiaj razem z systemem” (pomysł Fabia, decyzja Tomka 23.12: „daj koniecznie”, „zobacz czy potrafisz na mac i linux”) – ZROBIONE, jest w 3.3.5:** Ustawienia → Wersja, domyślnie wył.; Windows, Linux, macOS (`autostart*.go`). **Windows potwierdzony przez Tomka 23.12 („autouruchamianie działa”)**; tuż po starcie systemu program przez parę sekund się przycinał – dziennik sprawdzony 23.12: start programu 16:49:13, minutę po starcie Windows; do ok. 16:50:16 okno się zacinało (do 0,45 s), o 16:50:18 i 16:50:25 widmo stanęło i program sam otworzył je od nowa, potem płynnie (46–49 kl./s). Awarii 3.3.5 brak (wpis „stats.err: crash” i ślad w dzienniku = znana awaria 3.3.1 z 22.12). Prawdopodobnie obciążenie po starcie Windows, niepotwierdzone.
  Z tego samego dziennika, do sprawdzenia przy okazji: 16:24–16:33 (przed restartem) okno miało ok. 15 kl./s zamiast 45–50, przyczyna nieznana; przy starcie „KOLEJKA pełna (64)” pomija 3–4 odczyty menu (EX030317–19, EX040108) do kopii ustawień radia. Mac niesprawdzony (Mac: poprosić kogoś z Makiem, np. SQ7OTH).
- **3.3.3 – wersja testowa (23.12, „budujemy testową 3.3.3 dla Windows”):** tylko Windows, bez publikacji, `paczka/sTRXdr-3.3.3-setup.exe` (na PC Tomka sklejona i sprawdzona: `sTRXdr_AI\5. Wersje testowe\3.3.3`).
  Zakres: punkty (1)–(6) z wpisu niżej + świąteczne S-metry. Na radiu i na Windows niesprawdzone – czekamy na wrażenia Tomka. Android, strona, `latest.json`, instrukcje PDF zostają na 3.3.0.
- **Auto RF Gain nie działał na FT-710 (Tomek 23.12, 3.3.3: „za silny sygnał”) – POPRAWIONE w kodzie 23.12, po 3.3.3, jest w 3.3.4, POTWIERDZONE PRZEZ TOMKA 23.12 na FT-710 („rf auto działa”):** nagranie z radia: gałka RF/SQL ustawiona na RF
  jest zgłaszana jako **SQ0 000–100** (100 = pełne RF, 0 = S-metr 255), RG0 stoi i nic nie robi; zapis SQ0 (suwak „RF/SQL”) skręca RF – potwierdził Tomek. S-metr rośnie od ok. 80%. `autorf.go` pyta FT-710 o menu `EX030102` (RF/SQL VR):
  0 lub 2 → kręci SQ0, 1 (gałka = SQL) → RG0 jak dotąd, prawdziwego squelcha nie rusza. Test `TestAutoRFKnobAsSQ`. FTDX10/FTDX101D mogą mieć tak samo (menu 030104 / 030107) – niesprawdzone, bez zmian.
- **Okna dopasowane do monitora po starcie (prośba Tomka 23.12: „nie F11, tylko żeby program był dopasowany do monitora”) – ZROBIONE w 3.3.4, potwierdzone przez Tomka 23.12:** okno główne (`P.winMax`), moduły (`P.mods[m].max`) i S-metr (`P.smWin.max`)
  zmaksymalizowane przy zamknięciu znów wypełniają monitor (`modFill` w `web/modwin.js`; paski tytułu i zadań zostają). Przy okazji: magnes nie zabiera zmaksymalizowanego widma, S-metr wraca w swoim rozmiarze. Sprawdzone w Chrome na Linuksie, na jednym monitorze.
- **3.3.3 u Tomka (23.12):** po minimalizacji i zakryciu oknem widmo bez opóźnień („chyba jest ok”, testuje dalej); okna wracają na swoje miejsca.
- **Świąteczne S-metry (prośba Tomka 23.12) – ZROBIONE:** choinka, bałwan, sanie Mikołaja, sylwester = style 21–24 (`web/smxmas.js`); same pojawiają się 1.12 i znikają po 15.01, po świętach wraca styl sprzed choinki. **Od 3.3.4 program raz w sezonie sam włącza choinkę (prośba Tomka 23.12: „żeby się odpaliło po instalacji z choinką”; `xmasStart`).**
  **Stała decyzja Tomka 23.12: na każde święta, przy kolejnej wersji, robimy jakieś świąteczne S-metry** (np. Wielkanoc 28.03.2027) – przypomnieć przy planowaniu wersji.
- **STAN 23.12 po południu (przed 3.3.3):** nic nie jest w toku. Wszystko na `claude/amazing-gates-uh7sos`, wypchnięte, testy Go i JS przechodzą; `main` = 3.3.0, `Version` nadal 3.3.2,
  **wersji z tymi zmianami nie budowano** (czeka na „budujemy”; numer podnieść, bo 3.3.2 Tomek już ma). Po 3.3.2 doszło (nic niesprawdzone na radiu ani na Windows):
  (1) auto RF Gain (klik w podpis „RF/SQL”); (2) rotor + tarcza z mapą; (3) okno S-metra wraca na 2. monitor (zgoda Chrome → Zezwól, raz przenieść okno);
  (4) kanały CB „CB ▾” pod pasmami VFO-A (zera/piątki, podpisany zakres podstawowy, koniec przed 28,000); (5) zestawy widma: pliki z folderu na liście przy „Wczytaj”; (6) LOG: miasto · kraj pod wpisem, całe znaki, ✕ nie wystaje, numery łączności pod raportem (test `logwiersz_test.js`).
  **Lista dla Tomka po zbudowaniu:** punkty 1 i 3–6 na FT-710 i dwóch monitorach; rotor na próbę z `rotctld -m 1`. Przed budową publiczną: tester z prawdziwym rotorem, PDF instrukcji, „Nowości” w instrukcjach.
  **Fabio (IS0FVE):** dwie odpowiedzi po angielsku dostał Tomek w czacie 23.12 (pomysły; jak wgrać zestaw: 3D → ⚙ 3D → Pliki 📁 → wkleić plik → „⤓ Import” → kliknąć nazwę). Czy wysłane i czy pomogło – nie wiadomo; gdy nie, poprosić o zrzut okna 3D po kliknięciu Import. Postawił kawę – zapytać Tomka, czy dopisać do wspierających.
- **DECYZJA TOMKA 22.12: ASYSTENT FONII USUNIĘTY z programu** (u niego nie działał w ogóle; „nie będziemy nad tym pracować”) – kod, „📝 Napisy” w czarnej skrzynce,
  podpisy stacji z mowy, opisy. Nie wracać, nie prosić o nagrania SSB. Stary kod: `git show d289baa:src/fonia.go`. Tłumacz = kod jak w 3.2. **Zostaje lista znaków 🔔** (`watch.go`, `web/watch.js`; dół zakładki DX).
- **Siatka głębi 3D od nowa (prośba Tomka 22.12: „ma się ustawiać do perspektywy, linie czytelne”) – ZROBIONE:** `web/spec3dgrid.js`: ściana + podłoga (sufit, gdy punkt zbiegu niżej), linie na częstotliwościach
  z wykresu, zbieżne do punktu zbiegu, zasłaniane przez wstęgi. Domyślnie nadal wył. (suwak „Siatka głębi”). Sprawdzone na danych testowych; do oceny Tomka na radiu.
- **Słowo od autora przy pierwszym uruchomieniu (prośba Tomka 21.12) – ZROBIONE:** `web/thanks.js`, 9 języków (język programu), po instalacji i aktualizacji;
  Tak → kawa (`coffeeURL`: po polsku buycoffee, reszta buymeacoffee), Tak/Nie = spokój w tej wersji, Później = każde następne uruchomienie. Całe okno bez przewijania.
  Czeka na zamknięcie kreatora/Ustawień i nie wyskakuje przy nadawaniu; tylko na komputerze (nie telefon).
  **Stała decyzja Tomka 22.12: okno z kawą w KAŻDEJ nieparzystej wersji (3.3, 3.5, 3.7…), z automatu, bez przypominania** – pilnuje tego `thanks.go`
  (w parzystych nigdy; kto odpowiedział w 3.3, zobaczy je znów w 3.5). Przy budowie nic nie trzeba włączać, tylko sprawdzić, że się pokazuje.
- **S-metry ze szkłem (Tomek 21.12: „biorę wszystkie”) – ZROBIONE:** 10 nowych stylów 11–20 (`web/smglass.js`), stare 1–10 bez zmian. Osobne okno S-metra
  trzyma proporcje miernika („ma być proporcjonalne, bez skalowania”): po zmianie rozmiaru drugi wymiar dopasowuje się sam (`smSnap` w `web/smwin.js`).
- **3.3.0 – WYDANIE PUBLICZNE 22.12.2026 („robimy wersje dla ludzi” Tomka):** pliki `paczka/release-3.3.0`, opis `paczka/release-3.3.0-opis.md`; Android/Wear 3.3.0/3030000.
  Ostatnie zmiany: gotowe zestawy 3D nie ruszają koloru VFO, obrazek ⚙ 3D odświeża kreskę też w trybie stałym, dymek „Wzmocnienie wejścia”, rozdział 12.6 od nowa ze zrzutami (dane testowe), sekcja „Co nowego” na stronie.
  **OPUBLIKOWANE:** `main` = 0bb36f7 = tag v3.3.0, Release 9 plików (sumy sprawdzone po pobraniu), strona Netlify z „Inne narzędzia” i licznikiem kawy wgrana i sprawdzona. Jedyne kliknięcie „strona/US” z 22.12 to test Claude – nie liczyć.
  Na PC Tomka oficjalny instalator: `5. Wersje testowe\3.3.0\sTRXdr-3.3.0-setup-OFICJALNA.exe` (obok stary testowy z tym samym numerem – program sam go nie zaktualizuje). Przy wydaniu stronę wgrać zaraz po Release: stare linki przestają wtedy działać.
  Testy z `-race` bez wyścigów. **Na radiu niepotwierdzone przez Tomka** (lista do sprawdzenia niżej). Nowi wspierający od 3.2: brak (Tomek 22.12).
- **STAN 22.12 wieczór:** Tomek testuje 3.3.0 na radiu („na razie testujemy”), nic nie jest w toku. Nie budować i nie wydawać bez jego słowa; poprawki zbierać na gałęzi
  `claude/amazing-gates-uh7sos` do następnej wersji. Po wydaniu 3.3.0 wpadły już 2 kawy (22.12). Za kilka dni: odczyt statystyk i kliknięć w kawę.
- **Widmo spóźnione 1–2 s po minimalizacji (zgłoszenie Tomka 22.12, FT-710, Win 11; też 21.12) – POPRAWIONE w 3.3.1, POTWIERDZONE PRZEZ TOMKA 22.12 (FT-710: po minimalizacji i po całkowitym przykryciu bez opóźnień, płynnie):** cyfry (CAT) dobre, F5 nie pomaga,
  przycisk RADIO pomaga, „niepełne odczyty” 0 → zaległość w odbiorze FT4222/USB; dokładny mechanizm nieustalony (podejrzenie: puste odczyty po przekroczeniu 100 ms, liczone teraz w dzienniku). Trzy zabezpieczenia: Windows nie spowalnia programu
  (`nothrottle_windows.go`); po powrocie po ≥30 s w tle program sam otwiera widmo od nowa (pomysł Tomka, `web/scopeback.js`); spóźnienie ≥0,8 s względem CAT = ponowne otwarcie, najwyżej raz na minutę (`scopelag.go`, wpis „widmo spóźnione o…”).
  Obserwacja Tomka (22.12, jeszcze na 3.3.0, dwa monitory): okno widoczne, ale nieaktywne = bez opóźnień; psuje minimalizacja. Dziennik z próby: okno 3× schowane po ok. 3–5 min, przykryte okno Chrome też zgłasza jako schowane, więc `scopeback.js` działa w obu przypadkach; czujnik `scopelag.go` się nie odezwał. Nie wiadomo, które z zabezpieczeń pomogło.
  Osobno: watchdog nie zapisuje już wolnej pracy tłumacza jako „ZAWIESZENIE” (19:30–20:07 działał, choć Tomek go nie włącza – przyczyna nieustalona).
- **3.3.2 – WERSJA TESTOWA dla Tomka (22.12, „Budujemy 3.3.2 testową”), tylko Windows, bez publikacji:** `paczka/sTRXdr-3.3.2-setup.exe`; zakres: 3.3.1 + poprawka awarii widma + folder 📁 na wierzchu. Testy i `-race` OK,
  na radiu niesprawdzone. Tomek używa kilka dni z częstym minimalizowaniem; potem w dzienniku szukać „AWARIA odbioru widma” i „widmo spóźnione o”. Wydanie publiczne tylko na jego słowo.
- **3.3.1 PADŁA U TOMKA 22.12 o 21:21 (widmo i CAT stoją, dźwięk gra, bo idzie przez okno) – NIE PUBLIKOWAĆ 3.3.1:** panic w `readLoop` (`ft4222.go`), wskaźnik bufora na stosie nadpisany w trakcie odczytu
  przez bibliotekę FTDI, 40 s po automatycznym ponownym otwarciu widma. Przyczyna niepotwierdzona; podejrzenie: spóźniony zapis biblioteki do pamięci sprzed zamknięcia. Poprawka w 3.3.2: `ftIO` = pamięć dla biblioteki
  nigdy niezwalniana, `scopeGuard` = awaria widma nie wyłącza programu (wpis „AWARIA odbioru widma” w dzienniku, widmo od nowa). Gdyby wróciło: odbiór FT4222 w osobnym procesie (jak rtl_tcp).
- **Folder 📁 na wierzchu (prośba Tomka 22.12) – w 3.3.2:** Windows otwierał Eksploratora pod programem; `openfolder_windows.go` podnosi jego okno (wszystkie przyciski folderów). Na Windows niesprawdzone.
- **3.3.1 – WERSJA TESTOWA dla Tomka (22.12, „Budujemy 3.3.1 testową”), tylko Windows, bez publikacji:** `paczka/sTRXdr-3.3.1-setup.exe`; zakres: spóźnione widmo, nazwy plików przy eksporcie, watchdog a tłumacz. Pełne testy i `-race` OK.
  Android, strona, `latest.json` i instrukcje zostają na 3.3.0.
- **Eksport zestawów widma i audio (zgłoszenie Tomka 22.12, po wydaniu 3.3.0) – POPRAWIONE w 3.3.1, potwierdzone przez Tomka 22.12:** plik nazywa się tak, jak wpisze użytkownik (`zestawPlik` w `zestawy.go`), puste pole = data UTC; zmienia wcześniejszą decyzję „data w nazwie”.
- **Wcześniej 22.12: 3.3.0 WERSJA TESTOWA ZBUDOWANA (tylko Windows, „budujemy wersję testową 3.3 dla Windows”).**
  Gałąź `claude/amazing-gates-uh7sos`, `main` bez zmian. Aktualny instalator (z licznikiem kawy): `paczka/sTRXdr-3.3.0-setup.exe`, na PC Tomka sklejony i sprawdzony: `sTRXdr_AI\5. Wersje testowe\3.3.0` (22.12); na Dysku folder `Wersje testowe/3.3.0` = wersja poranna, nieaktualna.
  Zakres: lista znaków, S-metry 11–20, okno z kawą + poprawki po 3.2.0 (PTT a jasność 3D, 3D i zestawy, czarna skrzynka, okno S-metra,
  Winlink/karta, Firefox `sinkout`, IC-7610 SUB, wspierający). „Nowości” i numery w instrukcjach PL/EN oraz `docs/ARCHITEKTURA.md` już na 3.3.0; **PDF nie zrobione** (przy wydaniu).
  Okno z kawą sprawdzone na żywo w Chromium (pokazuje się, po „Nie” nie wraca). **Na radiu nic niesprawdzone.** Linux/macOS/Android/Wear nie budowane.
  **Niestabilne testy naprawione 22.12 (błędy były w testach, nie w programie):** ustawienia FT8 zostawiane przez `TestDigitalModesSetPL000`, ślad po PTT przed
  `TestHamlibSwitchFT710`, folder danych i za krótki czas w `TestFM10*`. `TestCWSendNoTX1` nie udało się już wywołać.
  **Otwarte:** tłumaczenia okna z kawą niesprawdzone przez rodzimych użytkowników.
- **Strona – sekcja „Inne narzędzia” (prośba Tomka 22.12) – WGRANA z 3.3.0 (22.12):** link w menu + 4 strony SQ9TN: `cw-sq9tn`, `sq9tn-cluster`,
  `feeder-trace-sq9tn`, `anteny`; pominięte `formneart` i `formnejuliagenerator` (nie krótkofalarskie). Nowa strona z narzędziem = dopisać kartę i adres w `netlify/lib/strona.test.mts`.
- **Licznik kliknięć w kawę (prośba Tomka 22.12: „na stronie i w programie”) – WGRANY z 3.3.0, działa:** miejsca strona/okno/program/telefon + kraj, bez numeru instalacji,
  wspólny wyłącznik ze statystykami (`coffeehit.go`, karty ☕ w `/staty/`). Ekran PIN nie liczy. Licznik jest w drugiej budowie testowej 3.3.0 (22.12 14:02 UTC); poranna (`…-rano.exe`) go nie ma. Zanim strona zostanie wgrana, serwer odrzuca te zgłoszenia – przy wydaniu wgrać stronę od razu.
- **WGRANE 23.12 razem z 3.3.5 (Tomek oszczędza limit Netlify – zmiany strony zbierać i wgrywać za jednym razem):** (1) statystyki `/staty/` – listy (kraje, modele…) przewijane w okienkach,
  doba polska wszędzie, „bez godziny: N” / „bez źródła: N”, programy i PDF osobno; (2) usunięty obrazek 3D. `netlify/` i `strona/` wgrać razem (panel i strona muszą pasować). Po wgraniu sprawdzić sumy na żywych danych.
- **Kontrola statystyk (prośba Tomka 23.12: „nie zgadza się, jak się doda”): dane kompletne, mylą opisy.** „Pobierz” 732 = suma dni = wg pliku = wg kraju; wykres godzin 394, bo godzina jest zapisywana dopiero od 19.12 (338 starszych kliknięć jej nie ma);
  „dziś” w liczniku = doba UTC, w wykresie godzin = doba polska; źródła wejść 1067 z 1419 (też od 19.12); „Pobierz” zawiera PDF (165). Poprawione w kodzie 23.12 („przygotuj te poprawki”), test sum w `zestawienie.test.mts`. Ilu ludzi wyłączyło statystyki – nie wiadomo i nie zbieramy (Tomek 23.12: bez zmian).
- **Statystyki 17–22.12 (odczyt za zgodą Tomka):** 192 instalacje w 34 krajach (PL 41, US 26, GB 16), FT-710 113, IC-7300 33, 2 awarie; 1328 wejść, 685 „Pobierz”, połowa z Facebooka, Google 8. Hasło panelu: w historii rozmowy z 17.12, nie zapisywać w repo.
- **Post na FB (22.12):** post o 3D (przejazd VFO przez 80 m) był bardzo popularny, też poza krótkofalowcami; propozycja kolejnego: „The Longest Nights of the Year” (80 m w dzień i w nocy w 3D).
  Kawy z zagranicy: zero, ale link Buy Me a Coffee w programie dopiero od 3.2.0 (20.12) – ocenić ok. miesiąc po 3.3; tytuł strony BMC do poprawienia przez Tomka.
  **3.3 do sprawdzenia przez Tomka:** siatka 3D, 🔔 na telefonie/zegarku/w aucie, S-metry 11–20 i proporcje okna ⧉, okno z kawą.
  **Z wcześniejszych poprawek do sprawdzenia:** (1) PTT na SSB: 3D nie jaśnieje, brak grubej linii; (2) 3D → Skala głębi **AUTO-HOLD** (u niego może być zapisana „Stała” –
  przełączyć ręcznie), 4 zestawy 3D, „Góry”; (3) 4 zestawy audio (AUDIO → Import); (4) czarna skrzynka gra (stare guziki u niego nie działały,
  u mnie tak – gdy nie zagra, poprosić o komunikat pod przyciskami); (5) ⧉ S-metra na 2. monitorze, PO/SWR/ALC przy nadawaniu.
- **3.2.0 OPUBLIKOWANE 20.12.2026** („budujemy i wydajemy” Tomka): `main` = a58fbd8 = tag v3.2.0 (tag tworzy Release – z chmury nie da się wypchnąć),
  Release 9 plików (sumy sprawdzone po pobraniu z GitHuba), strona Netlify (narzędzie Netlify MCP z czystego folderu), linki 206/200.
  Pliki: `paczka/release-3.2.0`; Dysk **`sTRXdr/wydanie-3.2.0`** (uwaga: wersje testowe są w `sTRXdr/Wersje testowe/X.Y.Z`, nie w `sTRXdr/X.Y.Z`).
  Nowy zrzut ekranu na stronie 20.12 (`strona/assets/hero-3.2.webp`, miniaturka udostępniania zostaje stara plansza `og-3.0.4.png` – decyzja Tomka 20.12: stary zrzut w niej jest wyraźniejszy, nie podmieniać).
  Wspierający dopisani: SQ5MGD (na stronie poprawione 20.12; **w programie `web/supporters.js` poprawione w kodzie – trafi do najbliższej aktualizacji, nie przebudowujemy 3.2.0**, decyzja Tomka), SQ9PQK, Ari Sepänmäki, Mirek Przybylski. Android 3.2.0/3020000 (Maven 429 → init script z lustrem).
- **Czarna skrzynka – rozbudowa (18.12, do następnej wersji testowej; prośba Tomka: „ma być dopracowana”):** odsłuch bez live
  (`bbMute` w worklecie, nagrywanie trwa), ■ LIVE, sam powrót po końcu, PTT/wył. audio kończy; okno ▤: pasek 60 s (klik/zaznaczenie),
  0,75×, pętla; **🔒 Zabezpiecz = lista nagrań z opisem (z automatu data/godz. UTC + częstotliwość/emisja)**, ▶/💾/🗑 (`blackbox.go`,
  `web/blackbox.js`, 9 języków, instrukcje PL/EN). Sprawdzone w Chromium ze sztucznym mikrofonem. **Do oceny Tomka na radiu.**
  Później: skrzynka na telefonie, skrót klawiszowy.
- **Kawa wg języka (decyzja Tomka 19.12):** po polsku `buycoffee.to/sq9tn` (BLIK), inne języki `buymeacoffee.com/strxdr`; jedno źródło `web/supporters.js` (`coffeeURL`), test `testdata/coffee_test.js`.
- **Zgłoszenie IK3CHK (Larry, FTDX101D, 19.12):** „nie widać sterowania SUB” → przełącznik MAIN|SUB wyraźniejszy, przy SUB `body.rxsub` (znaczek w Odbiorniku, ramka IPO/ATT), instrukcje PL/EN; commit 301e59d, test `rxsub_test.js` – do następnej wersji testowej. **20.12 (decyzja Tomka): przełącznik MAIN|SUB też w IC-7610** (`drv_ic7610sub.go`: 29 01 + 25/26 z IC-7610 CI-V Reference Guide, icomjapan.com; nadawanie/widmo MAIN, przemiennik tylko MAIN; test `drv_ic7610sub_test.go`) – do sprawdzenia przez kogoś z IC-7610; inne radia mają jeden odbiornik = bez przełącznika. Filtra roofing (RFIL) w programie brak – ewentualnie później (komenda z instrukcji CAT).
- **Zgłoszenie SP2CHA (Radek, Arch + PipeWire, FT-710, 20.12):** brak Chrome → program otwiera Firefoksa, który nie ma `AudioContext.setSinkId` → odsłuch i modulacja na domyślną kartę (radio nadaje bez dźwięku, sprzężenie). Poprawka: `web/sinkout.js` (Firefox: strumień → `<audio>.setSinkId`; Chrome bez zmian), test `testdata/sinkout_test.js`; instrukcje PL/EN 29.1 + tabela problemów: na Linuksie zainstalować Chrome/Chromium. Do najbliższej aktualizacji; na radiu z Firefoksem niesprawdzone.
- **Zgłoszenie Tomka 21.12: przy PTT widmo 3D bardzo jasne, po PTT gruba linia na wodospadzie** – poziom szumu (AUTO) liczył się przy TX; poprawka `web/txfloor.js` (przy TX i 0,6 s po nim poziomy stoją, wiersze nie dochodzą), test `testdata/txfloor_test.js`. Do najbliższej aktualizacji, do sprawdzenia na radiu.
- **3D i zestawy (prośby Tomka 21.12, do najbliższej aktualizacji):** krótkie nazwy opcji 3D, opisy w dymkach; domyślnie AUTO-HOLD (zapisany wybór użytkownika zostaje), miarka nie kasuje się przy PTT (`s3HoldKeep`); „Góry” (`s3Mtn`) znów w oknie; gotowe zestawy 3D (Spokojna fonia, Tunel DX, Lot nad pasmem, Gęste pasmo) i audio (Czysta fonia, DX w szumie, Naturalny dźwięk, CW wąsko – na górze listy Import). **Zasada: pliki zapisane w 3.2 muszą się wczytać w 3.3 bez zmian** – nie zmieniać nazw kluczy ani wartości opcji (`zgodnosc32_test.js`). Do oceny Tomka na radiu.
- **Czarna skrzynka – odtwarzacz (prośba Tomka 21.12, do najbliższej aktualizacji):** małe guziki z dołu usunięte („nie działają” – na stanowisku testowym działały, przyczyna u Tomka nieustalona), jeden duży „Czarna skrzynka · 60 s”; w środku wykres, przeciąganie kreski z dźwiękiem, ▶/⏸, ±10 s, 0,5/0,75/1×, uchwyty fragmentu, pętla, 🔒, 💾 WAV, lista w tym samym odtwarzaczu (`web/bbplayer.js`). W pauzie słychać radio na żywo. Do sprawdzenia przez Tomka.
- **Zgłoszenie IS0FVE (Fabio, 23.12): okno S-metra po starcie wraca na główny ekran – POPRAWIONE 23.12 na gałęzi roboczej (poza 3.3.2):** Chrome bez zgody „zarządzanie oknami” nie otwiera okna na 2. monitorze, a program zapisywał złe miejsce;
  teraz S-metr prosi o zgodę jak widmo (`modAskScreens` w `web/modwin.js`; ⧉ albo pierwsze kliknięcie po starcie). Odtworzone i sprawdzone w Chrome z 2 udawanymi monitorami, na prawdziwych (Windows) nie. Po zgodzie okno trzeba raz przenieść.
  **Jego pomysły zrobione 23.12 (prośba Tomka), gałąź robocza:** kanały CB „CB ▾” (`web/cb11.js`, zera Polska / piątki świat, zakres podstawowy podpisany, koniec listy przed 28,000 MHz – nie wchodzi w 10 m; po polsku domyślnie zera), miasto · kraj na liście logu. Bez decyzji (nie zaczynać): VU audio RX w oknie S-metra.
  **„Nie mogę wgrać zestawu widma” (IS0FVE, 23.12) – ODTWORZONE I POPRAWIONE na gałęzi roboczej:** w 3.3.0 „Load” wczytuje tylko zestawy z programu, pliki z folderu są wyłącznie pod „⤓ Import” (działa). Teraz pliki są też na liście przy „Wczytaj”, nowy zaznacza się sam; instrukcja krok po kroku w 12.6 PL/EN.
- **S-metr w osobnym oknie (prośba Tomka 21.12):** ⧉ obok S-metra, duża tarcza + linijka S + PO/SWR/ALC/COMP, pełny ekran; wskaźniki w programie zostają (podwójnie); okno wraca po starcie (`web/smwin.js`). Do sprawdzenia na 2 monitorach.
- **Winlink, karta dźwiękowa (zgłoszenie Tomka 20.12) – ZROBIONE 20.12, do najbliższej aktualizacji (decyzja Tomka):** pole „Karta dźwiękowa radia” = lista kart (`web/wlcard.js`), karta „Wyjście do radia” z ★ radio, sama się wybiera zamiast domyślnego „USB Audio CODEC”, którego nie ma w systemie; „✎ Inna…” = wpisanie ręczne; wybór zapisywany przed startem ardopcf; test `testdata/wlcard_test.js`, instrukcje PL/EN 17.7 i tabela problemów Winlink (rozdz. 28).
- **Przegląd emisji (19.12, prośba Tomka):** SSTV/PSK/Winlink OK. Poprawione (do następnej wersji testowej): FT8 raport SNR (był stały ok. −08 dla mocnych) commit 508a27e; RTTY ATC przy zaniku tonu 2bc01e1; CW szum/QSB ba21c79 (cw-lab 56→44,5%, W1AW bez zmian; cw-lab: `sTRXdr_AI\4. BACKUP\cw-lab`). Czat CW (19.12, prośba Tomka): okienko = wypowiedź, nadawca z treści/tonu/tempa, klik znaku = wiadomość w polu (`web/cwturns.js`). PSK31 zmierzony: dobry do ok. −8 dB. CW Farnsworth zrobione 19.12 (`cw/gaps.go`: próg spacji wg typowej przerwy nadawcy; ×3 53→4%, cw-lab 44,5→44,3%, W1AW bez zmian). **Zasada Tomka 19.12: „najważniejsze nie zepsuć” – każda zmiana dekodera przechodzi bramkę przed/po** (CW: `cw/cwregr_test.go`, limity na komórkę). 3D (prośba Tomka 19.12, **domyślnie wł.**): linia S-metra chowa się tylko tam, gdzie zasłania ją mocniejsza wstęga (z perspektywą; `s3SmHide`, `s3SmOcc`/`s3SmVis` w `web/spec3dsm.js`). **FT8 druga runda zrobiona 19.12** (`ft8/subtract.go`): 77 nagrań 1048→1184 dekodów (WSJT-X 802→904/1298), nic nie zginęło, okno ≤0,4 s; bramka `ft8/ft8gate_test.go` + zapis `testdata/zloty.txt` (nowy zapis tylko świadomie: `FT8ZLOTY=1`). Uwaga: DT z ft8_lib ok. +0,15 s względem prawdy (wyświetlanego nie zmieniano – ewentualnie później).
- **Strona dla Google (18.12, wgrane za zgodą Tomka, commit 4460e6a):** `sitemap.xml`, `Sitemap:` w robots.txt, opis JSON-LD
  (`softwareVersion` = latest.json, test w `strona.test.mts`), tytuł/opis ze słowami „ham radio control software”, modele radiów,
  karta „Widmo 3D”. **Search Console założone 18.12** (konto Tomka, prefiks URL, tag HTML w index.html – nie usuwać; sitemap przesłana i odczytana); film YouTube z 3D;
  ogłoszenie 3.2.0 na reddit r/amateurradio, eHam/QRZ, grupach FB radiów. Ewentualnie własna domena.
- **Ostatnie wydanie publiczne: 3.3.5 (23.12.2026)**; wcześniej 3.3.0 (22.12.2026), 3.2.0 (20.12.2026), 3.1.0 (18.12.2026). Porządki w `2. aktualizacje` zrobione 18.12 (zrobione → `_zrobione 3.1.0`; otwarte: nowe radia Flex + IC-705, SCU-LAN10, audio).
  Zakres 3.1.0: widmo 3D (C1–C3), przesuwane okienka, „Co nowego”, opis 3D w instrukcjach PL/EN. Instalator do
  `sTRXdr_AI\5. Wersje testowe`, potem porządki w `_ 2. aktualizacje` (pokazać listę przed usunięciem).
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
- **3.3.0 (plan z 18.12; asystent USUNIĘTY 22.12):** „Asystent fonii”: napis z mowy (whisper) do fragmentu z czarnej skrzynki (cofanie odbioru JUŻ JEST: `audio.go` bb 60 s, ⏪ 10/30 s), znak z fonii
  → podświetlenie + dane + pole logu, podpisane stacje na wodospadzie/3D, powiadomienia na zegarku/w aucie (nowy DXCC, lista znaków).
  **Decyzja Tomka 21.12: DXCC (lista zaliczonych krajów, „nowy DXCC”) czeka – do przemyślenia, nie zaczynać.** Stan: import ADIF jest,
  liczenia krajów z logu i potwierdzeń (LoTW) w programie brak.
- **Archiwum: `docs/USTALENIA-ARCHIWUM.md`** (przeniesione 22.12 w całości, czytać tylko przy pracy nad danym tematem): widmo 3D, odczepiane moduły,
  statystyki strony, FT-891, VAD AUTO, sweep S-metrem, Hamlib, IC-7300MK2, 3.1.x. Najważniejsze z nich: 3D stroimy pod SSB, sklejanie wstęg zostaje;
  nowe pomysły 3D = opcje domyślnie wyłączone; TX i EMISJE nie do odczepienia, jeden moduł emisji naraz; dane statystyk w Netlify Blobs (tylko dopisywać);
  tag Search Console w `strona/index.html` nie usuwać. **Plik ustaleń się nie zeruje** – gdy przekroczy ok. 200 linii, zamknięte tematy przenosić do archiwum.
- **3.3.6 – dawny stan (z wpisu 3.3.6):**
  **Stan 24.12 (przed `/clear`):** nic nie jest w toku, wszystko wypchnięte na `claude/amazing-gates-uh7sos` (`Version` = 3.3.6), `main` = 3.3.5. Czekamy na wrażenia Tomka z 3.3.6: CAT kilka godzin, FT-710 (strojenie, emisja, PTT), FTDX101 WIDTH 3,5 i 4 kHz, długi znak w FT8.
  **24.12: Tomek sam zainstalował 3.3.6, testy w toku** (składać już nie trzeba).

## Przeniesione 28.12.2026

- **3.4.2 – WERSJA TESTOWA (28.12, „zbuduj wersję może”), tylko Windows, bez publikacji:** zakres: „LISTA ZMIAN DO 3.4.2” niżej (10 punktów, z płytką DX10 Console). Pełne testy i `-race` OK. Złożona 28.12 na PC Tomka (suma zgodna): `sTRXdr_AI\5. Wersje testowe\3.4.2`, cały instalator też na Dysku `sTRXdr/Wersje testowe/3.4.2`. „Nowości” w instrukcji dopisać przy wydaniu publicznym.
  161OS222 28.12: w jego przeróbce skala zmienia się razem ze SPAN w radiu, więc 2900+62 w jego radiu może też być spanem; nasze 2900+130 pasuje do wszystkich nagrań.
- **STAN 27.12 (przed budową 3.4.2):** nic nie jest w toku. Wszystko do następnej budowy (3.4.2, tylko na słowo Tomka) jest na gałęzi `claude/amazing-gates-uh7sos`: „LISTA ZMIAN DO 3.4.2” niżej, 10 punktów. `main` ma z tego tylko README. Pełne testy 27.12 przeszły (też z `socat`), `-race` całości i Windows jeszcze nie – zrobić przy budowie.
  Do sprawdzenia przez Tomka po budowie: emisja/moc/WIDTH kliknięte zaraz po połączeniu CAT (pkt 10), odczepianie zakładki AUDIO (pkt 2). Potrzebni testerzy: Icom i radio z Hamlib na FM 10 m, płytka ACC (161OS222, kolega z FTDX101D).
- **STAN 26.12: 3.4.0 OPUBLIKOWANA („OK, publikuj 3.4” Tomka):** `main` = tag v3.4.0 = 8999f88, Release 9 plików (pobrane, sumy zgodne), testy GitHub zielone, strona Netlify wgrana i sprawdzona. Nic nie jest w toku.
  Zakres: 3.3.6–3.3.11 + PTT RTS/DTR (Hamlib) + SP9PG, IS0FVE. Przed publikacją bez próby na radiu (Tomek nie potwierdził punktów; 3.3.11 u niego działała). Instalator u Tomka: `5. Wersje testowe\3.4.0` i Dysk `sTRXdr/Wersje testowe/3.4.0`; części w koszu.
  **Czekamy na opinie:** PTT RTS (IC-725), WIDTH 4 kHz (FTDX101D), długi znak w FT8, SSTV na radiu. Panel statystyk: awarie liczone przy właściwej wersji (już na stronie).
  Następna budowa testowa = 3.4.2. Sposób wydania: tar w częściach po 6,5 MB przez Dysk → PC → Release jako szkic → publikacja; strona: `netlify` z `git archive`, `package.json` i `package-lock.json` skopiowane z `netlify/` do głównego folderu. Gradle przy 429: skrypt init z lustrem.
- **STAN 26.12 wieczór (przed `/clear`):** Tomek testuje oficjalną 3.4.0 („dajmy jej chwilę”), nic nie jest w toku. Czekamy na jego uwagi; 3.4.1 leży na Dysku, u niego jeszcze niezłożona (nie potwierdził), nie ponaglać.
- **3.4.1 – WERSJA TESTOWA (26.12, „Lista powodów pasuje, buduj 3.4.1”), tylko Windows, bez publikacji:** zakres: 3.4.0 + powód odinstalowania. Testy i `-race` OK. Komputer Tomka nie odpowiadał: części + `zloz-3.4.1.ps1` (składa, sprawdza, kopiuje cały instalator też na Dysk) na Dysku `sTRXdr/Wersje testowe/3.4.1`; po złożeniu części do kosza.
  Strona niewgrana, więc powód wybrany przy odinstalowaniu na razie nie zapisze się w panelu.
- **Stan 25.12 (przed budową 3.4.0):** `main` = 3.3.5 (publiczna). Tomek ma 3.3.11 i 25.12 potwierdził: „wszystko działa” (bez wymieniania punktów; pytał o główne okno na 2. monitorze); kolega (FTDX101D) ma 3.3.9.
  **Bez osobnego potwierdzenia Tomka (dopytać przed wydaniem):** SSTV (14,230 w trakcie obrazu, 40 m LSB, powrót filtra po wyłączeniu), pasek S i płynność (gałka, 3D, wskazówka) z „Oszczędzaj”, wyskakujące okna na dwóch monitorach, CAT kilka godzin, FT-710 (strojenie, emisja, PTT), FTDX101 WIDTH 3,5 i 4 kHz, długi znak w FT8.
  `paczka/` nie jest w gicie, w nowej sesji może jej nie być.
- **3.3.11 – WERSJA TESTOWA (25.12, „Buduj 3.3.11”), tylko Windows, bez publikacji:** zakres: 3.3.10 + główne okno wraca na swój monitor. Testy i `-race` OK. Zastępuje 3.3.10. Złożona u Tomka: `sTRXdr_AI\5. Wersje testowe\3.3.11`, cały instalator też na Dysku `sTRXdr/Wersje testowe/3.3.11`.
  **Prośba Tomka 25.12: po złożeniu kłaść cały instalator także na Dysk** (kopia z PC do `G:\Mój dysk\sTRXdr\Wersje testowe\X.Y.Z`).
- **Główne okno zawsze startowało na monitorze nr 1 (zgłoszenie Tomka 25.12, 3.3.10) – POPRAWIONE, w 3.3.11:** Chrome sam nie wraca na 2. monitor, a program pamiętał tylko „na cały monitor”, bez miejsca. Teraz `P.winAt` (`web/modwin.js`) → `--window-position` (`windowPos` w `window.go`), działa bez zgody Chrome;
  odłączony monitor: `modRescue` ściąga okno na obecny. Testy OK, próba w Chrome na 2 udawanych monitorach (układ jak u Tomka) OK; u Tomka działa (25.12). Po instalacji okno trzeba raz przenieść. S-metr wraca u Tomka poprawnie na 2. monitor (potwierdził 25.12, 3.3.10).
- **3.3.10 – WERSJA TESTOWA (25.12, „Buduj 3.3.10”), tylko Windows, bez publikacji:** `paczka/sTRXdr-3.3.10-setup.exe`; zakres: 3.3.9 + SSTV, okno S-metra na 2. monitorze, „Oszczędzaj procesor” włączone u wszystkich, statystyki awarii przy właściwej wersji. Testy i `-race` OK, na radiu niesprawdzona. Zastępuje 3.3.9.
  Złożona u Tomka 25.12 (suma zgodna): `sTRXdr_AI\5. Wersje testowe\3.3.10`; części z Dysku już w koszu.
- **3.3.9 – WERSJA TESTOWA (24.12 wieczór, „Buduj 3.3.9”), tylko Windows, bez publikacji:** `paczka/sTRXdr-3.3.9-setup.exe`; zakres: 3.3.8 + „Oszczędzaj procesor” hamuje też pasek S. Zastępuje 3.3.8 (też przy wydaniu publicznym po świętach).
  U Tomka: `sTRXdr_AI\5. Wersje testowe\3.3.9`; części na Dysku `sTRXdr/Wersje testowe/3.3.9`. Testy i `-race` OK.
  **Zainstalowana i zmierzona u Tomka 24.12 z „Oszczędzaj”: średnio 16,2% i 14,5% (2 × 40 s; 3.3.8: 16,8–19,3%)**, Tomek: „jest mniej, zdecydowanie”, widzi chwilami 12%. Bez opcji w 3.3.9 nie mierzone. **Kolega (FTDX101D + SDRplay, i3-10110U, 2 rdzenie), wynik od Tomka 24.12: z 60 na 22%.** Zgłoszenie o obciążeniu załatwione.
- **Statystyki: awaria podpisana złą wersją (pytanie Tomka 24.12) – POPRAWIONE, w 3.3.10; strona NIEWGRANA (wgrać razem z wydaniem po świętach):** program wysyłał „była awaria” z numerem wersji działającej przy wysyłce. Teraz pamięta wersję, która padła (`Stats.ErrV`, pole `errv`), panel liczy przy niej (`crashV`).
  Stare wpisy zostają: awaria „3.3.5” z 23.12 od Tomka = naprawdę 3.3.1, „3.3.6” z 24.12 = naprawdę 3.3.5. 3.3.6–3.3.9 u Tomka bez awarii; „ZAWIESZENIE” 24.12 11:56 = program zamykany o 10:08:46, dokończył dopiero o 11:56 (najpewniej uśpiony komputer).
- **DECYZJA TOMKA 24.12: „Oszczędzaj procesor” WŁĄCZONE Z AUTOMATU u wszystkich** („kto będzie chciał, to sobie wyłączy”) – w 3.3.10: raz włącza się też obecnym użytkownikom (`P.cpuV2`), ręczne wyłączenie zostaje. Poświata nie zależy już od tej opcji (inaczej jej przycisk by nie działał).
- **Pusty profil okna Chrome nie wczytywał wyglądu z `sTRXdr.json` i po chwili nadpisywał go domyślnymi – POPRAWIONE 26.12 (zgoda Tomka), gałąź robocza, po 3.4.1:** `psk.js` zapisywał ustawienia przy starcie. Teraz `freshWin` w `web/app.js`; test `testdata/freshwin_test.js`, odtworzone i sprawdzone w Chrome na Linuksie. Naprawia też język z instalatora przy pierwszym uruchomieniu.
- **Odczepiona zakładka (AUDIO) od razu wracała na miejsce (zgłoszenie Tomka 26.12) – POPRAWIONE, gałąź robocza, po 3.4.1 („niech się odczepia obok”):** magnes brał ustawianie okna przez program za ruch użytkownika. Teraz zakładka otwiera się obok panelu (`modBeside`), a ruch liczy się dopiero 1,5 s po otwarciu (`modMoved`, `web/modwin.js`). Sprawdzone w Chrome na Linuksie (AUDIO, DX, LOG, widmo; magnes nadal działa), na PC Tomka jeszcze nie.
- **Ptaszki AUDIO w dwóch oknach (Tomek 28.12: „trzeba poprawić już”) – W KODZIE, do 3.5:** po zmianie w jednym oknie drugie pokazywało stary stan (ptaszki, suwaki, przyciski, korektor, głośność) i trzeba było kliknąć dwa razy. Teraz `dspShow` w `web/dspshow.js` (wspólne z importem zestawów audio), test `testdata/dspshow_test.js`. Odtworzone i sprawdzone w Chrome na Linuksie, na PC Tomka jeszcze nie.
- **Plan 3.5 (propozycja z 26.12; Tomek zatwierdził tylko poprawkę wyglądu powyżej):** zgłoszenia → próby Tomka na FT-710 (SSTV, przycisk RF/SQL, CAT kilka godzin) → wydanie. Zakres 3.5 zamknięty 28.12 (ptaszki AUDIO ostatnie). Strona z powodami odinstalowania: wgrać dopiero tuż przed następnym wydaniem publicznym (ustalone 26.12).
