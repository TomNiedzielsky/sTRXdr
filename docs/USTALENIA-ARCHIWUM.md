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
