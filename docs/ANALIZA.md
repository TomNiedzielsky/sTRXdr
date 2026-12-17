# Analiza osi widma s710dr v0.3

Stan na 23.11.2026. Źródła kodu: `/tmp/src3/s710dr-src/` (v0.3). Paczek v0.3 nie ruszano.

## 1. Werdykt

Najmocniejszy trop **nie** jest taki, że radio psuje biny albo że oś, wykres i wodospad są liczone różnymi wzorami. Tomasz słusznie zauważa, że **widmo i wodospad w programie się pokrywają**, a mimo to obraz **rozjeżdża się z radiem**. To znaczy: wspólny tor *bin → piksel* jest spójny, a błąd siedzi w tym, **jaki zakres częstotliwości program podstawia pod ten tor i jak przesuwa widok przy strojeniu**.

Główna przyczyna (pewna w kodzie, zgadza się z obserwacjami):

- W trybie **CURSOR** radio trzyma nieruchomy zakres i skacze nim dopiero, gdy kursor (VFO) wychodzi za krawędź. Po zmianie pasma zakres jest zwykle wycentrowany na VFO, więc przez chwilę jest „dobrze”.
- Program **w ogóle nie obsługuje CURSOR**: liczy krawędzie jak w CENTER (`VFO ± span/2`) i przy każdym kroku VFO **płynnie przesuwa całe widmo, uśrednianie, peak i historię wodospadu**. Dlatego VFO w programie zawsze stoi na środku, a po strojeniu (szczególnie po wyjściu kursorem „za ekran”) obraz rozjeżdża się z radiem. Komunikat na pasku „…CENTER).” to dokładnie: *„Tryb CURSOR: oś częstotliwości przybliżona (ustaw w radiu tryb CENTER).”*

To jest błąd **rysowania/mapowania** (oś i historia idą za VFO zamiast za prawdziwym startem zakresu), a nie zepsute próbki z FT4222.

Osobno, w **FIX**, krawędzie z ramki (bajt 144) u Tomasza **zgodziły się** z radiem (7,000–7,200 MHz). Jeśli FIX nadal wygląda krzywo *przy zgodnych krawędziach*, wtedy dopiero wchodzi hipoteza skali binów. Część wcześniejszych „przesunięć w FIX” mogła być w praktyce trybem CURSOR (Tomasz mylił tryby).

Przy **spanie 1 kHz** nawet offset 200–400 Hz (niewidoczny przy 200 kHz) zajmuje znaczną część ekranu — stąd wrażenie, że „na 1 kHz jest źle od razu”.

**Dopisek (ten sam wieczór, §9):** pytanie Tomasza, *czemu im dalej od środka ekranu, tym większy rozjazd z radiem*, to kształt błędu **skali**, nie stałego przesunięcia. Przesuwanie danych z VFO w FIX tego nie powoduje (nagranie `porownanie-1907.mp4` to obala). B1/B2 (CURSOR liczony jak CENTER) dają inny objaw: stały offset całego okna. Szczegóły i pomiar — sekcja 9.


---

## 2. Pewne błędy w kodzie

### B1. CURSOR liczony jak CENTER — krawędzie z VFO, nie z zakresu radia

- **Gdzie:** `frame.go:131–141`
- **Co jest:**  
  `Family == FamFixed` → `StartHz = ScopeStart` (bajt 144), `EndHz = ScopeStart + SpanHz`.  
  **W przeciwnym razie (CENTER i CURSOR):** `StartHz = VFOA - span/2`, `EndHz = VFOA + (span - span/2)`, a dla CURSOR tylko flaga `EdgesApprox = true` (bit 2 w `Wire`, komunikat w UI). Bajtu 144 w CURSOR program **nie używa** do krawędzi (i według źródeł publicznych w CURSOR i tak jest tam kopia VFO, nie start zakresu — patrz §5).
- **Skutek:** w programie tryb CURSOR wygląda jak CENTER (czerwona linia zawsze na środku). Radio w CURSOR ma zakres przesunięty; przykład Tomasza: VFO 7.117.000, oś radia 7.094.100–7.144.100 (span 50 kHz). Program pokazałby 7.092.000–7.142.000, czyli od razu ~2,1 kHz obok, a po dalszym strojeniu jeszcze gorzej.
- **Poprawka:** krawędzie **zawsze** z prawdziwego startu/końca zakresu (jak w FIX). `view.cv` (linia VFO) osobno z VFO. `EdgesApprox` tylko dopóki start CURSOR nie jest znany. **Problem:** w dotychczasowych ramkach i w dokumentacji n1mm/wfview **nie ma potwierdzonego pola z początkiem zakresu CURSOR** (bajt 144 w CURSOR = VFO; w złotej ramce CURSOR wartości 7.064.000 / 7.084.000 nie ma nigdzie w 4096 B). Żeby dokończyć poprawkę, potrzebny jest zrzut ramek przy VFO wyraźnie poza środkiem — lista w §7.

### B2. Widok i historia przy strojeniu idą za zmianą „startu”, a start CURSOR jest przywiązany do VFO

- **Gdzie:** `web/app.js:156–160` (`shiftArr`), `263–274` (reset / przesunięcie historii), `168–189` (`wfPush` / `drawWF`), `273–274` i `321–325` (animacja `view.cs` / `view.cv`).
- **Co jest:** przy nowej ramce, jeśli `f.start !== F.start` i skok jest mniejszy niż cały span:

  ```js
  const k = Math.round((f.start - F.start) / binHz);
  shiftArr(avg, k, …); shiftArr(dispA, k, …); shiftArr(peak, …); // także peakInf i buckets
  view = { s0: cs, s1: f.start, v0: cv, v1: f.vfoA, span, … };
  ```

  Wodospad zapisuje `rowMeta.s = f.start` i w `drawWF` rysuje wiersz na `x0 = padL + (m.s - view.cs) / view.span * pwW`.

  Ta logika jest **poprawna**, *o ile* `f.start` to rzeczywisty lewy brzeg zakresu. W CURSOR `f.start` zmienia się z każdym krokiem VFO, więc program:

  1. animuje oś (`view.cs`) płynnie za VFO,
  2. przesuwa bufor uśredniania i peak o „rzekomą” zmianę startu,
  3. przesuwa historię wodospadu tak, jakby cały zakres pojechał za VFO.

  Radio w tym czasie **stoi**, a skacze dopiero przy krawędzi. Stąd: „program przesuwa widmo płynnie, radio skokowo — i się rozjeżdża”. Po zmianie pasma radio zwykle centruje zakres na VFO → chwilowo `start ≈ VFO - span/2` → „jest dobrze”. Potem przy strojeniu rozjeżdża się coraz bardziej. „Raz dobrze, raz źle” = zależy, czy VFO akurat jest blisko środka okna CURSOR.
- **Poprawka (gdy będzie prawdziwy start z ramki):** **nie zmieniać** wzoru `shiftArr` / `view.cs` na „różnicę VFO”. Zostawić: *przesuwaj historię i `view.cs` tylko gdy zmienił się start zakresu; `view.cv` zawsze za VFO*. Po B1, przy strojeniu wewnątrz okna CURSOR `f.start` będzie stałe → widmo i wodospad stoją, linia VFO jedzie po nich. Przy skoku okna na krawędzi `f.start` skoczy i historia przesunie się raz, tak jak radio. Ewentualnie przy skoku okna nie animować `view.cs` (twardy skok, jak w radiu) — to już kosmetyka.

### B3. `fixCorr` zapisane jako `0` blokuje auto-kalibrację FIX

- **Gdzie:** `web/app.js:216`  
  `if (fc[f.spanIdx] != null && fixCal.span !== f.spanIdx) return;`  
  Wartość `0` jest `!= null`, więc program traktuje span jako „już skalibrowany” i nic nie liczy. U Tomasza było `fixCorr: {"7": 0}` (span 200 kHz).
- **Skutek:** przycisk Reset pomaga (usuwa klucz). Samo wpisanie 0 albo nieudana kalibracja zapisująca 0 blokuje automatykę.
- **Poprawka:** uznać za „jest kalibracja” tylko skończoną próbę z wynikiem, albo nie zapisywać 0 jako blokady; Reset już kasuje klucz (`panel.js:473`). Auto-kalibracja i tak szuka tylko **stałego przesunięcia**, nie skali — przy błędzie skali nie wystarczy (B1/H1). Dodatkowo kalibracja wymaga najpierw CENTER na tym samym spanie (≥8 ramek, <60 s).

### B4. (drobne, nie oś na PC) Ramki „lite” (425 binów) są odrzucane przez ten sam `onFrame`

- **Gdzie:** `web/app.js:246` wymaga `byteLength >= 36+850`, choć `Wire(..., lite=true)` wysyła 425 punktów (`frame.go:162–180`, telefony w `clients.go` / `main.go`).
- **Poprawka:** czytać liczbę punktów z bajtów 34–35 nagłówka. Nie tłumaczy przesunięcia na komputerze Tomasza (tam idzie pełne 850).

Nie jest błędem osi (świadoma kosmetyka): `app.js:254` — pierwszy bin, jeśli jest wyraźnie wyższy od sąsiada, jest kopiowany z binu 1 (artefakt z prawdziwego FT-710). Surowy zrzut zostaje bez zmian.

---

## 3. Tor rysowania (priorytet: app.js) — co jest spójne, a co psuje obraz

Wspólne stałe: `N = 850`, `SPEC_PADL = 36` (px CSS).

### 3.1. Oś, wykres i kursor (`drawSpec`, `app.js:311–366`)

- HiDPI: `setTransform(dpr, 0, 0, dpr, 0, 0)`, liczenie w pikselach CSS. `padL = 36`, `pw = W - padL` (szerokość obszaru wykresu).
- Animacja: `view.cs` interpoluje start, `view.cv` interpoluje VFO; `view.span` **nie** jest interpolowany (po zmianie spanu jest `reset` i skok).
- Mapowanie:

  ```js
  xOf = hz => padL + (hz - view.cs) / view.span * pw
  binHz = view.span / N
  gx(i) = xOf(F.start + (i + 0.5) * binHz)   // środek binu
  ```

- Siłka, plan pasma, filtr SSB, linia VFO i dymka kursora korzystają z tego samego `xOf`.
- Hover: `hz = view.cs + (hx - padL) / pw * span` — odwrotność `xOf`. Indeks binu: `floor((hz - F.start) / binHz)`.
- Klik / kółko: `xToHz` (`app.js:434`) ten sam wzór.

Po zakończeniu animacji `view.cs === F.start`, więc bin `i` ląduje w `(i+0.5)/850` szerokości wykresu. To jest spójne wewnętrznie. **Sam wzór xOf/gx/padL/pw nie rozjeżdża wykresu względem osi ani wodospadu** — i tak właśnie Tomasz to opisuje („widmo z wykresem się pokrywa”).

Różnica `F.start` vs `view.cs` istnieje tylko w trakcie krótkiej animacji po zmianie startu. Przy `reset` (zmiana spanu albo skok ≥ span, typowo zmiana pasma) `s0 = s1 = f.start`, animacji startu nie ma. **To nie tłumaczy „od razu źle” po wejściu na 40 m / 1 kHz**, chyba że krawędzie `f.start/f.end` już wtedy nie zgadzają się z radiem (CURSOR niescentrowany albo stały offset — §4).

### 3.2. Wodospad (`drawWF`, `app.js:168–189`)

- Własna przestrzeń urządzeń (`padL = SPEC_PADL * dpr`, `pwW = round(W*dpr) - padL`), bez `setTransform`.
- Wiersz 850 px jest rozciągany na `w = m.sp / view.span * pwW` od `x0 = padL + (m.s - view.cs) / view.span * pwW`.
- Lewa krawędź piksela 0 = `m.s`, prawa krawędź piksela 849 = `m.s + m.sp`; środek binu 0 = `m.s + 0,5 * binHz` — **zgodnie z `gx`**.
- Różnica HiDPI `round(W*dpr)` vs `dpr*W` to najwyżej ~0,5 piksela urządzenia, nie kilohertz.

Wniosek: wodospad i wykres muszą się zgadzać. **Błędu typu „padL tylko na jednym płótnie” nie ma.** Jeśli obraz jest przesunięty względem radia, przesunięte są **oba**, bo dostają ten sam `start/span`.

### 3.3. Co więc „rysuje źle” z punktu widzenia Tomasza

Nie rozjechane dwa płótna, tylko **źródło krawędzi + polityka przesuwania**:

| Zdarzenie | Radio (CURSOR) | Program v0.3 |
|---|---|---|
| Po zmianie pasma (zakres wycentrowany) | VFO na środku | VFO na środku — wygląda OK |
| Strojenie wewnątrz okna | zakres stoi, jedzie znacznik | zakres **jedzie z VFO** (animacja `view.cs` + `shiftArr`) |
| Kursor „za ekran” | zakres **skacze** | program dalej **płynie za VFO**, nie skacze z radiem |
| FIX (krawędzie z b144) | zakres stoi przy strojeniu VFO | tak samo — tu logika app.js jest dobra, *jeśli* b144 jest poprawny |

To jest dokładnie opis Tomasza.

### 3.4. Czego w torze rysowania *nie* widać jako przyczyny kilku kHz

- Mapowanie włącznie `span/(N-1)` zamiast `span/N`: przy 200 kHz różnica ~118 Hz na krawędzi, nie „kilka kHz”.
- Środek binu `(i+0.5)` vs lewa krawędź `i`: stałe 0,5 binu (przy 200 kHz ~118 Hz, przy 1 kHz ~0,6 Hz).
- Zaokrąglenie `k` w `shiftArr` przy 1 kHz: ułamek herca na krok, może rozmyć historię po wielu krokach, ale nie da od razu dużego offsetu po zmianie pasma.

---

## 4. Hipotezy (nie fakty) i jak je rozstrzygnąć

### H1. Błąd skali binów (850 punktów na pełny start–end, radio wypełnia inną szerokość)

- **Skąd:** wcześniej: błąd mniejszy na początku zakresu, większy na końcu; przesunięcie „w milimetrach” podobne na każdym spanie. Krawędzie FIX 7,000–7,200 były zgodne z radiem, więc podejrzewano rozciąganie binów wewnątrz.
- **Reinterpretacja:** ten sam objaw daje CURSOR-jako-CENTER: tuż po wycentrowaniu błąd ~0, w miarę strojenia ku końcowi okna rośnie (aż do ~span/2). „Stałe milimetry” = stały ułamek spanu = typowe, gdy okno CURSOR jest przesunięte o część szerokości.
- **Rozstrzygnięcie:** pomiar dwupunktowy **w potwierdzonym FIX** (Diagnostyka: `tryb/mode: FIX`, b52=2), **bez strojenia między punktami**, po Reset korekty. Dwa sygnały: przy lewym i przy prawym brzegu. Jeśli `VFO_radia − dymka` jest ~0 na obu końcach → brak skali, zostaje B1/H3. Jeśli błąd rośnie ku końcowi przy zgodnych krawędziach osi → skala; współczynnik z tych dwóch par.

### H2. Stały offset w hercach (nie ułamek spanu), bardzo widoczny przy 1 kHz

- Przy 200 kHz offset 300 Hz to 0,15% szerokości (prawie niewidoczny). Przy 1 kHz to 30% ekranu — „od razu rozjechane”.
- Źródła do sprawdzenia: ręczna **Korekta osi** (`axisOff`, działa we wszystkich trybach, `app.js:252`), stary `fixCorr` (tylko FIX), ewentualnie stałe przesunięcie mapowania.
- **Rozstrzygnięcie:** w Diagnostyce odczytać `korekta / correction: … Hz`. Ma być 0. Potem w CENTER (b52=0) span 1 kHz: porównać krawędzie radia z programem i z `VFO ± 500 Hz`. Jeśli krawędzie się zgadzają, a sygnał i tak nie stoi na linii VFO → offset/skala rysowania. Jeśli krawędzie już się nie zgadzają → złe StartHz (tryb / pole w ramce), nie piksele.

### H3. W CURSOR start zakresu **nie jest w ramce** jako częstotliwość (albo jest w nieznanym polu)

- n1mm-scope-bridge (weryfikacja na FT-710, 2026-10-02, #111): bajt 144 = start FIX, **w pozostałych trybach = VFO-A**. „Exact Cursor-mode edges” — **UNVERIFIED**, krawędzie zostawione jako VFO-centred.  
  Złota ramka `testdata/cursor-mode.raw` (7,074 MHz, span 20 kHz, najpewniej wycentrowana): VFO i b144 = 7.074.000; **7.064.000 ani 7.084.000 nie występują nigdzie w ramce** (ani u32 BE/LE, ani BCD). Za blokiem 150 B są zera, nie ma drugiego startu.
- **Rozstrzygnięcie:** zrzut 300 ramek + Diagnostyka, gdy VFO jest **wyraźnie poza środkiem** i znamy krawędzie z ekranu radia (np. 7.094.100 i 7.144.100). Skrypt `szukaj-krawedzi.py` szuka startu, końca, środka, offsetu w Hz i indeksu binu. Jeśli ich nie ma — trzeba innego kodowania albo (ostatecznie) śledzenia skoków okna po stronie programu; tego nie zakładamy, dopóki nie przeszukamy prawdziwego zrzutu.

### H4. Bajty 112–131 (0x80, 0x14, 0x5D/0x38, 0x05DC=1500) to liczba punktów albo offset

- Występują w FIX 200 kHz Tomasza i w złotych ramkach (b128 bywa 0x38 przy 20/50 kHz, 0x5D przy 200 kHz Tomasza; 0x05DC stałe). **Nie ma na to potwierdzenia w wfview ani n1mm.** Traktować jako hipotezę; po zrzutach z różnymi spanami można sprawdzić, czy wartość skaluje się ze spanem / liczbą binów. Nie używać do poprawki bez potwierdzenia.

### H5. Bajt 17 = 0x0B (`'B'`) poza tabelą trybów 0…A

- U Tomasza w FIX 200 kHz: `b17=0x0B`, rodzina b52=2 (FIX) — rodzina jest pewna. Tabela wfview/`frame.go` kończy się na `'A'` = Fixed (Normal). `'B'` jest nieudokumentowane (nowszy firmware / wariant). Nie zmienia liczenia krawędzi FIX. Odnotować, nie zgadywać.

### H6. VFO z ramki ≠ CAT, albo interpolacja po skoku pasma

- W odczycie FIX 200 kHz: VFO BCD, VFO bin i CAT FA = 7.058.000 — zgodne.
- Reset historii przy zmianie spanu albo skoku startu ≥ span (`app.js:263`) wyłącza interpolację startu. Przy przejściu na inne pasmo powinien zadziałać.
- **Rozstrzygnięcie:** w Diagnostyce linia `CAT FA − VFO(widmo)`. Jeśli ≠ 0 przy 1 kHz, sprawdzić, która wartość jest na osi. To nie jest główny trop przy zgodnym FA.

### H7. Margines / nieużywane biny na krawędziach 850

- Gdyby pierwsze/ostatnie biny były marginesem, typowy błąd byłby symetryczny (w środku ~0). „Rośnie ku końcowi” lepiej pasuje do skali albo do H1/CURSOR. Rozstrzyga ten sam pomiar dwupunktowy w FIX oraz zrzut (kształt szumu na brzegach binów).

---

## 5. Źródła publiczne (niczego nie zmyślano)

| Źródło | URL | Co mówi o krawędziach |
|---|---|---|
| n1mm-scope-bridge, `docs/protocol-yaesu-ft4222.md` (branch `master`) | https://raw.githubusercontent.com/Reid-n0rc/n1mm-scope-bridge/master/docs/protocol-yaesu-ft4222.md | Ramka 4096 B, 850 binów, blok parametrów od 2900, 150 B. Bajt 32: nibble dolny = indeks spanu, górny `0x4` CURSOR / `0x8` FIX / `0x0` CENTER (verified #111). Bajt 52: 0/1/2. Bajt 144: start FIX, **inaczej VFO-A** (verified #111). **Krawędzie CURSOR niepotwierdzone**; mostek też używa VFO±span/2 i każe operatorowi zostawić CENTER. |
| README n1mm-scope-bridge | https://github.com/Reid-n0rc/n1mm-scope-bridge | W roadmap: „Verify Cursor-mode frequency edges (currently unverified)”. |
| wfview `yaesucommander.cpp` `haveScopeData()` | https://github.com/wf-group/wfview (plik `src/radio/yaesucommander.cpp`) | Komentarz: bajt 144 = „Fixed scope start freq in Hex”. **Oś i tak liczy `VFO ± span/2` we wszystkich trybach** (ok. linii 340–341). Ten sam błąd co nasz CURSOR, plus FIX. |
| wfview `include/packettypes.h` | https://raw.githubusercontent.com/wf-group/wfview/master/include/packettypes.h | Układ ramki identyczny (850+850+200+400+200+400+150+unused+sync). |
| Instrukcja FT-710 (Yaesu) | https://www.yaesu.com/ (OM, rozdział Scope: CENTER/CURSOR/FIX) | CENTER: VFO zawsze na środku. CURSOR: zakres ustalony przez SPAN; gdy znacznik wyjdzie za górną/dolną granicę, **ekran sam się przewija**. FIX: wprowadza się częstotliwość startu. |
| WIDMO-FT710.md (nasze notatki) | `radio-panel/WIDMO-FT710.md` | 850 punktów, `~b`, odsyłacze do MRRC, ratmandu, sculan10-protocol (sieć, nie USB). Żadne z nich nie podaje potwierdzonego startu CURSOR. |

Złote ramki w `testdata/` pochodzą z n1mm-scope-bridge (7,074 MHz, 23 ramki): CENTER 50 kHz, CURSOR 20 kHz, FIX 20 kHz (start b144=7.000.000). W FIX jedyne pole z 7.000.000 to b144 (i powtórzenia VFO na b132/136/140). Do testu 1 kHz i „VFO poza środkiem w CURSOR” tych plików nie wystarcza.

---

## 6. Co już wynika z odczytów Tomasza

- FIX, span 200 kHz, diagnostyka: b52=2, b17=0x0B, b32=0x87 → span 200 kHz (nibble górny 8 = FIX, zgodnie z n1mm). Start b144=7.000.000, koniec 7.200.000 — **zgodne z ekranem radia**. VFO ramki = CAT = 7.058.000. Przesunięte były więc (jeśli w ogóle w tym trybie) biny wewnątrz, albo część zdjęć była z CURSOR.
- `fixCorr {"7":0}` — B3, automatyka ślepa.
- Komunikat paska kończący się na „…CENTER).” = tryb CURSOR, oś przybliżona (`app.js:8`, `517`).
- Zrzut prosto z ekranu (opis): VFO ~7.117 MHz, filtr LSB, sygnał SSB koło 7.115. Sam odstęp ~2 kHz *może* być normalnym LSB pod nośną; „jest źle”, gdy blob nie wpada w narysowany filtr (filtr stoi na VFO, a biny są przesunięte przez złe krawędzie). Tego PNG podagent nie odczytał (plik prywatny) — oparto się na opisie.
- Przykład radia: VFO 7.117.000, oś 7.094.100–7.144.100. Środek okna 7.119.100, VFO 2,1 kHz od środka — typowe okno CURSOR po strojeniu, nie CENTER.
- „Po zmianie pasma OK, potem przy strojeniu źle” oraz „kursor za ekran: radio skacze, program płynie” — model B1+B2.
- „40 m, span 1 kHz, źle od razu” — nie przeczy B1: mały span wyolbrzymia mały residualny offset; albo po zmianie spanu/pasma radio nie wycentrowało okna CURSOR. Rozstrzyga pomiar P2 poniżej (krawędzie radia vs `VFO ± 500 Hz`).

---

## 7. Pomiary i zdjęcia dla Tomasza

Najcenniejszy jest **zrzut surowych ramek** — z niego da się znaleźć bajt startu CURSOR bez zgadywania.

**Jak nagrać ramki:** na dole panelu przycisk **„Zapisz surowe ramki (300)”**. Program zapisuje obok pliku `s710dr.exe` plik `zrzut-widma-radio-RRRRMMDD-GGMMSS.raw` (format `N1MMSB1-RAW`, te same narzędzia co n1mm, odtwarzanie: `s710dr.exe -replay ten-plik.raw`). Nagrywać wtedy, gdy na ekranie **już jest źle** (VFO nie na środku zakresu w radiu).

**Zdjęcia:** prosto na ekran, bez kąta. Na jednym kadrze (albo dwóch zrobionych od razu) ma być widać: **lewy i prawy koniec osi na radiu**, **VFO na radiu**, oraz okno programu (oś + linia VFO + dymka).

Przed serią: **Ustawienia → Diagnostyka osi → Reset** korekty FIX, **Korekta osi (Hz) = 0**. Zapisać, czy auto-kalibracja FIX jest włączona (może zostać włączona, byle korekta była 0).

Na każdym kroku: otworzyć **Ustawienia → Diagnostyka osi** i przepisać (albo zrobić zrzut) przynajmniej linie: `tryb/mode`, `krawędzie z ramki`, `CAT FA`, `korekta`, plus blok `b112…b144`.

### P1 — potwierdź tryb (10 s, zanim cokolwiek zmierzysz)

W Diagnostyce musi być `tryb/mode: CURSOR` (b52=1) albo `FIX` (b52=2) albo `CENTER` (b52=0). Nie zgadujemy z wyglądu. Dalsze punkty robimy świadomie w jednym trybie.

### P2 — span 1 kHz na 40 m, „źle od razu” (rozstrzyga H2 vs B1)

1. ZResetować korekty (§ powyżej).
2. Wejść na 40 m, ustawić **span 1 kHz**, tryb widma **CURSOR** (tak jak wtedy, gdy było źle).
3. **Nie kręcić VFO.** Odczytać z radia: lewy brzeg, prawy brzeg, VFO (do 1 Hz, jeśli radio pokazuje).
4. W programie: te same trzy liczby (lewy/prawy z osi albo Diagnostyki: `krawędzie … → start – end`, VFO z dymka albo z ramki) + zrzut Diagnostyki.
5. Porównanie:
   - Radio ≈ `VFO ± 500 Hz`, program też, a sygnał i tak obok linii VFO → błąd mapowania binów / korekta (H1/H2).
   - Radio **inne** niż `VFO ± 500 Hz`, a program pokazuje `VFO ± 500 Hz` (VFO na środku ekranu) → to B1, nawet „od razu”.
6. Jeśli jest źle: **Zapisz surowe ramki (300)** i nie zmieniać już w tym momencie VFO/trybu.

To samo, jeśli starczy sił, powtórzyć w **CENTER** 1 kHz (kontrolnie) i w **FIX** 1 kHz (w FIX radio może pokazywać wąskie okno przy zapisanym starcie, np. 7.000, podczas gdy VFO jest przy 7.117 — wtedy linia VFO w programie też powinna być poza ekranem; jeśli program pokazuje VFO na środku, znów liczy jak CENTER).

### P3 — CURSOR, ten sam span, VFO w kilku miejscach (główna seria; szukamy bajtu startu)

Najwygodniej **40 m, span 50 kHz** (jak w przykładzie 7.094.100–7.144.100). Zostać w **CURSOR** cały czas.

Dla każdej pozycji: liczby z radia (lewy, prawy, VFO) + zrzut Diagnostyki + krótka notatka „wygląda OK / źle”. Przy pozycji „źle, VFO wyraźnie nie na środku” — **obowiązkowo zrzut 300 ramek**.

Kolejność:

1. **Tuż po zmianie pasma** (albo po przełączeniu CENTER→CURSOR i powrocie na środek) — gdy „jest dobrze”. Nie stroić.
2. **Strojenie w lewo**, ale **nie** wychodzić znacznikiem za lewą krawędź. Zakres na radiu powinien zostać ten sam, VFO bliżej lewej. W programie dziś VFO zostaje na środku — to już jest pomiar B2.
3. **Blisko lewej krawędzi** radia (jeszcze bez skoku).
4. **Jeszcze jeden krok w lewo**, tak żeby radio **przesunęło zakres skokiem**. Zapisać krawędzie *przed* i *po* skoku. W programie obserwować, czy oś płynie, czy skacze razem z radiem.
5. Analogicznie **prawa krawędź** i skok w prawo.

Do każdej pozycji wystarczą trzy liczby z radia i zrzut Diagnostyki; zdjęcie prosto na ekran przy punktach 1, 3 i 4. Jeden dobry plik `.raw` z punktu 3 albo 4 (VFO poza środkiem) jest wart więcej niż wiele zdjęć.

### P4 — FIX, pomiar dwupunktowy (H1, tylko jeśli po P1 jesteśmy w FIX)

1. Reset korekty. FIX, span **200 kHz** (albo 50 kHz), np. 7.000–7.200, tak jak pokazuje radio.
2. **Nie zmieniać** startu FIX ani spanu w trakcie.
3. Znaleźć wąski, stały sygnał blisko lewej krawędzi (nośna AM, beacon, stała stacja). Nastroić VFO w radiu tak, żeby znacznik stał na sygnale. Zapisać **VFO z radia** i **częstotliwość z dymka** w programie (kursor na tym samym sygnale, niekoniecznie na linii VFO — obie liczby).
4. To samo z sygnałem blisko prawej krawędzi.
5. Zrzut Diagnostyki (raz, ten sam zakres) + ewentualnie zrzut 300 ramek.

Opcjonalnie powtórzyć przy innym spanie (50 kHz), nadal w FIX. Jeśli obie pary dają ~0 Hz — skala w FIX odpada.

### P5 — CENTER, kontrola na krawędziach (czy CENTER naprawdę jest dobre nie tylko przy VFO)

CENTER, span 50 kHz albo 200 kHz. Sygnał blisko lewej i prawej krawędzi: VFO radia (znacznik na sygnale) vs dymka. Jeśli tu jest dobrze, a w CURSOR źle — potwierdzenie B1 bez skali w CENTER.

---

## 8. Proponowana poprawka (kolejność, bez ruszania v0.3 teraz)

1. **B3** — drobna i pewna: `fixCorr == 0` nie blokuje auto.
2. **B1+B2** — oś z krawędzi zakresu, historia tylko przy zmianie startu, linia VFO z VFO. Wymaga znalezienia startu CURSOR w ramce (P3 + `szukaj-krawedzi.py` na `zrzut-widma-….raw`). Jeśli startu nie będzie w ramce, nie wymyślać go; wrócić z wynikiem wyszukiwania i dopiero wtedy rozważyć inną strategię.
3. **H1** — współczynnik skali tylko po pomiarze P4, który wykaże błąd przy zgodnych krawędziach FIX.
4. Nie używać auto-kalibracji CENTER→FIX jako właściwej osi CURSOR (liczy tylko offset, wymaga CENTER, psuje się przez B3).

Skrypt do zrzutów: `radio-panel/analiza-osi/szukaj-krawedzi.py`  
Przykład: `python3 szukaj-krawedzi.py zrzut-widma-radio-….raw 7094100 7144100 7117000`

---

## 9. Błąd skali

Stan na 23.11.2026 wieczór. Źródła jak wyżej, plus: zdjęcia FIX 200 kHz (pary program/radio przy VFO 7.058.000 i 7.077.400), zrzut schodków przy strojeniu (`b062511e…png`, oś 26.360–26.375), nagranie `analiza-osi/wideo/porownanie-1907.mp4` (16,6 s, radio FIX 200 kHz, widoczne tylko VFO radia u góry). Paczek v0.3 nie ruszano.

### 9.1. Czemu im dalej od środka ekranu, tym większy rozjazd? (odpowiedź wprost)

To jest kształt błędu **skali**: program rozkłada 850 binów równomiernie na nominalny span (`start + (i+0,5)/850 × span`), a radio najwyraźniej rysuje te same biny na **nieco inną szerokość** niż swoje podziałki. W środku zakresu błąd jest ~0, a na odległości *d* od środka wynosi `d × (1 − span_programu / span_radia)` — w obie strony, na każdym spanie i w każdym trybie, przy czym widmo i wodospad programu zostają ze sobą zgodne (ten sam wzór).

Tego **nie** daje przesuwanie danych z VFO:

- W **FIX** program **nie** przesuwa binów ani historii wraz z VFO. Start jest z bajtu 144 (`frame.go:131–133`), `shiftArr` odpala się tylko przy zmianie `f.start` (`app.js:263–266`), wykres jest rysowany od `F.start` (`app.js:324–325`). Nagranie to potwierdza: oś stoi (7.00, 7.02, …), linia VFO jedzie poprawnie (w tym wychodzi w lewo za 7.00, gdy VFO < 7.000 000), a zmierzony szczyt przy **7.031 MHz zostaje w miejscu**, podczas gdy VFO przeszło 7.003.600 → 6.993.800 → 7.002.900 (Δ do −9,8 kHz). Hipoteza „w FIX dane jeżdżą 1:1 z VFO na stałej osi” jest **obalona**.
- W **CURSOR** program naprawdę przesuwa całe okno z VFO (B1+B2: krawędzie = `VFO ± span/2`). To daje **stałe przesunięcie całego obrazu**, które rośnie, gdy VFO odjeżdża od środka *okna radia* — stąd „raz dobrze, raz źle” i „po zmianie pasma OK”. To **nie** jest klin, który w jednym kadrze jest zerowy na środku ekranu i duży przy *obu* brzegach naraz.
- Oba efekty mogą się składać, gdy ktoś jest w CURSOR i jednocześnie patrzy na brzegi, ale samego objawu „w środku ekranu prawie idealnie, ku brzegom proporcjonalnie gorzej, w obie strony, na każdym spanie” przesuwanie z VFO nie tłumaczy.

Widmo, wodospad i oś w programie **nie są skalowane niezależnie**. Wspólny wzór: `xOf(hz) = padL + (hz − view.cs) / view.span × pw`, `gx(i) = xOf(F.start + (i+0,5)×span/850)` (`app.js:324–325`). Wodospad kładzie wiersz 850 px na ten sam start–end, środek piksela *i* wypada w tym samym miejscu co `gx(i)` (`app.js:188`). Dlatego Tomasz widzi, że wykres i wodospad się pokrywają, a rozjeżdżają się z *radiem*.

Jedyne miejsce, gdzie chwilowo się rozjeżdżają *wewnątrz* programu: w trakcie animacji strojenia oś używa interpolowanego `view.cs`, a linia widma jest liczona od `F.start` (`app.js:322–325`). Po ustaniu strojenia znów się schodzą. Schodkowe czarne pasy w historii wodospadu (`rowMeta.s` różne w kolejnych wierszach, `drawWF` `app.js:188`) pojawiają się, gdy `F.start` się zmienia — czyli w CENTER oraz w CURSOR liczonym jak CENTER (B2), nie jako osobna skala wodospadu.

### 9.2. Pomiar współczynnika ze zdjęć i nagrania

**Metoda zdjęć FIX 200 kHz.** Krawędzie osi programu i radia zgodne: 7.000–7.200 MHz (diagnostyka: `start (b144) = 7000000`, korekta 0 Hz, CAT FA = VFO z ramki). Podziałki radia co 40 kHz, programu co 20 kHz. Te same szczyty odczytane z podziałek (linia łamana między kreskami, żeby uwzględnić perspektywę zdjęcia).

| Punkt | Radio | Program | Uwaga |
|-------|-------|---------|--------|
| VFO / szczyt strojony | 7.077.400 | dymka 7.0776 MHz | zgoda ~200 Hz (dymka, niekoniecznie środek szczytu) |
| Szczyt z lewej (u nas znacznik EA3CAA) | ~7.056–7.059 | ~7.057–7.058 | zgoda w granicach błędu zdjęcia |
| Szczyt koło 7.160 na radiu | przy siatce 7.160 | **poza kadrem** zdjęcia programu (kadr kończy się ~7.13) | nie do porównania |

Niepewność zdjęć telefonem pod kątem, przy przyciętym kadrze programu: **±2–3 kHz**. Tomasz mówi o błędzie rzędu **1 kHz**, który na 40–50 kHz od środka odpowiadałby skali ~2–2,5%. Tego ze zdjęć **nie da się wiarygodnie zmierzyć** — wynik jest zgodny zarówno z brakiem skali, jak i ze skalą kilku procent. Współczynnika liczbowego z tych kadrów nie podaję.

**Nagranie FIX** mierzy tylko, czy *dane programu* jeżdżą z VFO przy stałej osi (nie: czy zgadzają się z widmem radia — widma radia nie było w kadrze). Szczyt 7.031 MHz: przy dobrych kotwicach podziałek (stosunek 7.00–7.02–7.04 ≈ ½) zostaje w miejscu z rozrzutem **±0,3 kHz**, podczas gdy VFO zmieniło się o prawie 10 kHz.

**Złote ramki** (`testdata/*.raw`, format N1MMSB1-RAW, 23 ramki): VFO w każdym zrzucie stałe, więc przesuwania binów względem VFO nie da się sprawdzić. Martwego marginesu na brzegach **nie ma** — wariancja żywa na binach 1–849; tylko **bin 0** jest stale zawyżony (91–96% ramek, już obchodzone w `app.js:254`). To wyklucza skalę z „wielu martwych binów na krawędziach”. Różnica 850 vs 849 (środek binu na krawędzi vs pierwsze/ostatnie na start/end) to 0,12% ≈ **118 Hz** na brzegu spanu 200 kHz — za mało, żeby tłumaczyć „1 kHz”.

**Źródła zewnętrzne.** Tabela spanów 1k…1 MHz jest taka sama jak w wfview `rigs/FT-710.rig` (`Spans\Freq`, indeks 0–9) i w n1mm-scope-bridge `docs/protocol-yaesu-ft4222.md`. Oba biorą 850 bajtów `wf1`. wfview i tak liczy krawędzie jako `VFO ± span/2` (dla FIX błędnie). Publiczna dokumentacja nie podaje innej szerokości niż nominał ani „niewidocznego marginesu” binów. Instrukcja CAT Yaesu nie opisuje mapowania binów FT4222.

### 9.3. Pewne błędy w kodzie związane z osią (bez zmiany werdyktu B1–B3)

Bez zmian względem §2:

- **B1** `frame.go:131–141` — CURSOR liczony jak CENTER.
- **B2** `app.js:156–160`, `263–274`, `168–189` — historia i `view.cs` idą za startem przywiązanym do VFO w CURSOR; schodki w wodospadzie przy strojeniu.
- **B3** `app.js:216` — zapisane `fixCorr=0` blokuje auto-kalibrację.

Żaden z nich **sam z siebie nie rysuje klina od środka ekranu**. W torze skali (`span / 850`, `gx`, `drawImage`, `devicePixelRatio` + `setTransform`, brak zooma, lite 425 tylko na telefonie, `view.span` nieinterpolowane) **nie znalazłem pewnego błędu w kodzie**, który zaniżałby albo zawyżał szerokość. Program robi dokładnie to, co jest napisane: 850 binów na pełny nominalny `StartHz…EndHz`.

### 9.4. Poprawka

Kolejność jak w §8, z doprecyzowaniem skali:

1. **B3** — `fixCorr == 0` nie blokuje auto (drobna, pewna).
2. **B1+B2** — oś z prawdziwego startu zakresu, historia tylko przy zmianie startu, linia VFO z VFO. Startu CURSOR nie wymyślać; najpierw zrzut 300 ramek przy VFO poza środkiem okna.
3. **Skala (H1)** — **nie wstawiać współczynnika „na oko”**. Po pomiarze z §9.5, jeśli błąd przy zgodnych krawędziach FIX/CENTER rośnie liniowo od środka: liczyć częstotliwość binu jako `start + (i+0,5) / N × span_skuteczny` (albo równoważnie `span_skuteczny = span × k`), osobny stały offset tylko gdy pomiar go pokaże. Auto-kalibracja v0.3 (samo przesunięcie) do skali nie wystarczy.
4. Nie ruszać paczka v0.3, aż Tomasz poprosi o wersję finalną.

### 9.5. Jeden pomiar (wystarczy, bo ze zdjęć współczynnika nie widać)

Najprostszy, w **CENTER** (żeby wyłączyć B1/B2) i kontrolnie w **FIX**, po **Reset korekty**, „Korekta osi” = 0.

1. Span **200 kHz**, nie zmieniać spanu ani startu FIX w trakcie.
2. Wąski, stały sygnał **przy lewym brzegu** ekranu. Na radiu nastroić VFO na ten sygnał, zapisać **VFO z radia**. W programie dymka na **tym samym szczycie** (nie musi to być linia VFO). Obie liczby.
3. To samo z sygnałem **przy prawym brzegu**, bez zmiany spanu.
4. Z tych dwóch par liczymy *k* i offset: w środku powinno wyjść ~0, na brzegach dwa błędy przeciwnego znaku i zbliżonej wartości bezwzględnej, jeśli to naprawdę skala.

Nic więcej nie jest potrzebne. Dymka programu ma rozdzielczość 100 Hz — o rząd lepiej niż zdjęcie.

## §10. Pomiar Tomasza 23.11 ~19:46 (FIX) – współczynnik skali ZMIERZONY
Pary (częstotliwość radia → miejsce na wodospadzie programu, gdzie słychać sygnał):
80 m 3.995.500→3.977.500, 3.582.000→3.593.000; 40 m 7.010.200→7.016.400, 7.170.000→7.165.000, 7.035.000→7.039.500; 20 m 14.336.500→14.330.400, 14.077.000→14.089.000.
Dopasowanie f_prog = c + k·(f_radio − c), wspólne k, osobny środek c na pasmo: **k = 0,9300**, reszty < 40 Hz (7 punktów, 3 pasma).
Środki: 80 m 3,7388; 40 m 7,0989 (okno 7,0–7,2); 20 m 14,2489 MHz.
Wniosek: program kładzie 850 binów na nominalny span, a radio rysuje je na span/0,93 (≈1,075 × span, ≈790 z 850 binów odpowiada nominalnemu spanowi). Stałe dla pasm i spanów.
Poprawka: hz(i) = c + (i + 0,5 − N/2) · span / (0,93 · N), c = środek okna; biny poza [start, end] obcinać. Bez korekty w ustawieniach (decyzja Tomasza).
