# sTRXdr 3.7.0 — instrukcja obsługi

**Konsola do transceiverów Yaesu FT-710, FTDX101D, FTDX10, FTDX3000, FT-891 i Icom IC-7300, IC-7300MK2, IC-7610 (oraz innych przez Hamlib) · program SQ9TN**

Widmo i wodospad (z radia, SDR albo przemiatanie S-metrem) z Peak Hold i paletami kolorów, widmo 3D, pełne sterowanie CAT / CI-V, odbiór z filtrami DSP, nadawanie z mikrofonu komputera, moduły CW, FT8, FT4, PSK31, RTTY, SSTV, Winlink i FM 10 m, raporty „kto mnie słyszy” (PSK Reporter, RBN), opcjonalny tłumacz mowy, log z zawodami, praca przez internet (serwer przy radiu, klient: drugi komputer lub telefon).

Pozycje oznaczone **„do potwierdzenia”** wymagają sprawdzenia na Twoim radiu — patrz ankiety dla testerów (rozdział 26). Kontakt z autorem: **sq9tn.cq@gmail.com** (także z programu: ⚙ Ustawienia → Kontakt).

**Nowe w wersji 3.7.5** (wersja z poprawkami; pobierzesz ją w ⚙ Ustawienia → Wersja → **Sprawdź wersję z poprawkami**):

- **METEO** — mapy pogody i dalekopis pogodowy z krótkich fal, z rozkładem godzin pod przyciskiem „i” (17.8).
- **Pola logu na środku** — wygodniejszy dolny pasek, dobry do zawodów; stary układ przywrócisz w Ustawienia → Wygląd (14.3).
- **Ham Radio Deluxe Logbook** — gdy Logbook się zgłosi, program sam łączy radio (6.3).
- **Poprawki** — LSB i USB zgodne z pasmem po kliknięciu pasma, polskie litery w logu z QRZ, SWR sweep nie zostawia radia na 5 W.

**Nowe w wersji 3.7.2** (wersja z poprawkami; pobierzesz ją w ⚙ Ustawienia → Wersja → **Sprawdź wersję z poprawkami**; w 3.7.0 tego jeszcze nie ma):

- **Wysyłanie logu do LoTW, eQSL i Club Log** — krok po kroku od założenia konta (14.1).
- **Karta QSL z kulą ziemską** — do druku, maila albo na Messengera (13.11).
- **Kula LOG** — Twoje łączności na Ziemi, odtwarzanie historii i film (13.10).
- **Ham Radio Deluxe Logbook** — może brać częstotliwość i emisję z sTRXdr (6.3).
- **AUTO i max ALC** — łagodniejsze ściszanie i własna granica ALC (17.2).
- **Własne skróty klawiszowe** (22), **ostrzeżenie o burzy** (20.4), **własna baza lokatorów** (14.2); powiadomienia Polowania czekają, aż je zamkniesz (13.8).

**Nowości w wersji 3.7.0** (szczegóły w rozdziałach w nawiasach):

- **Inne radio (Hamlib)** — działają przyciski, które Twoje radio zna: NB, DNR, DNF, AMP, ATT, AGC, WIDTH, SPLIT, VFO-B i pasma; pozostałe są wyszarzone. Doszły mierniki PO, ALC i COMP, a SWR widać także przy nadawaniu z mikrofonu radia (4.6).
- **Poziom nadawania** — suwak dla FT8, FT4, PSK31, RTTY i SSTV. Z włączonym **AUTO** program sam ścisza dźwięk, gdy ALC jest za wysokie (17.2).
- **Wodospad FT8/FT4 na dużym miejscu** — przycisk ⇤ w nagłówku listy (17.2).
- **Wodospad** — na Icomach opada płynniej, a znacznik VFO w FIX idzie płynnie za gałką. W FIX obraz stoi przy nadawaniu. Nowe opcje: pasmo filtra na wodospadzie i „Ostry wodospad” (12.5).
- **Polowanie 🎯** — dawne wyprawy zaliczają się także wtedy, gdy log nie ma numerów DXCC. Po aktualizacji wczytaj log jeszcze raz (13.8).
- **Wersja z poprawkami** — przycisk w Ustawienia → Wersja, gdy chcesz dostać poprawkę przed wydaniem publicznym (20).
- **Poprawki** — działa guzik „Włącz” w PSKR; powiększone osobne okno logu nie wraca samo do programu; zakładki w miejscu ukrytego widma nie zasłaniają Ustawień; godzina w edycji łączności jest zawsze w UTC i w zapisie 24 h.

**Nowości w wersji 3.6.1:**

- **FT8 i FT4** — długa lista spotów DX potrafiła zatrzymać okno na kilka sekund i program przerywał wtedy nadawanie. Lista jest teraz dużo lżejsza (24).
- **Inne radio (Hamlib)** — połączenie CAT nie znika już co kilka sekund, gdy radio nie zna któregoś odczytu (głośność, RF, squelch) (4.6).
- **Ukryj widmo i wodospad** — nowa opcja dla radia bez widma: w tym miejscu ułożysz zakładki, a program zapamięta układ (12.5).
- **Polowanie 🎯** — kraje z logu są liczone także z numeru DXCC, więc zaliczają się dawne wyprawy, np. Bouvet. Po aktualizacji wczytaj log jeszcze raz: „Pobierz z QRZ” albo Import (13.8).
- **Poprawki** — moduł włączony zaraz po połączeniu CAT nie wyłącza się sam; w profilu Hamlib po wyłączeniu modułu wraca poprzednia moc i emisja; przy odinstalowaniu widać adres do autora (3.2).

**Nowości w wersji 3.6.0:**

- **Kula DX** — trójwymiarowa kula ziemska w osobnym oknie pokazuje, kto kogo teraz słyszy, zorzę oraz dzień i noc, a doradca podpowiada najlepsze pasmo. Karta stacji ma przycisk „Przestrój na…” (13.9).
- **Polowanie 🎯** — wpisz znaki, których szukasz, albo włącz dzwonek przy brakujących krajach DXCC (zrobione program liczy z Twojego logu). Powiadomienie przyjdzie, gdy stacja pojawi się w Clusterze; możesz wybrać fonię, CW albo emisje cyfrowe (13.8).
- **Propagacja na przyciskach pasm** — kolorowa kreska pod każdym pasmem pokazuje przewidywane warunki w Twojej okolicy (SFI, Kp, pora dnia) (9).
- **CW** — dekoder uczy się tempa i odstępów nadawcy, więc na mocnych stacjach jest dużo mniej „_”. Gdy znak wyszedł niepewny, program podpowiada go z klastra, a kliknięty znak korespondenta jest zawsze czytelnie oddzielony od reszty tekstu (17.1.2).
- **Szybsze strojenie** — kliknij cyfrę VFO i kręć kółkiem albo przytrzymaj mysz na widmie i odsuń ją w bok. Doszedł krok 5 kHz (9).
- **Log na QRZ** — nowe łączności mogą wysyłać się na QRZ Logbook same, a cały log pobierzesz do programu przyciskiem (potrzebny klucz API i abonament XML na QRZ.com). Eksport pyta, czy zapisać tylko nowe łączności (14).
- **Własny spot** — przycisk „Spot” przy logu wysyła znak i częstotliwość do klastra DX; program zawsze najpierw pyta (14).
- **Pogoda i narzędzia** — asystent CW może sam pobierać pogodę dla Twojego lokatora, a w Ustawieniach jest zakładka „Przydatne narzędzia” (20).
- **Bramka VAD** — suwak **Czułość mowy** (13.2.1).
- **Kierunek anteny** — przy polu ZNAK widać odległość i stopnie, także gdy stacja nie podała lokatora (wtedy w przybliżeniu, do środka kraju) (14).
- **SSTV** — nowe tryby PD160, PD240 i PD290 (17.4).
- **Kopia ustawień programu** — wszystkie ustawienia w jednym pliku, na przykład przed zmianą komputera (bez haseł i PIN-u) (21).
- **Dziennik mailem** — „Spakuj dziennik do wysłania” otwiera od razu folder z plikiem i nową wiadomość do autora (24.3).
- **Okna** — suwak Wielkość VFO-A ↔ VFO-B zmienia też szerokość okienek (12.5), a w każdej nowej wersji po starcie widać krótką listę nowości (4.2).
- **Zegarek** — S-metr porusza się płynnie; zainstaluj nową aplikację (30.5).
- **Poprawki** — JTDX i inne programy działają z IC-7300 po zamknięciu sTRXdr; po włączeniu radia odbiór sam przechodzi na jego kartę dźwiękową; czat nie ucieka, gdy czytasz starsze wiadomości; lista DX działa także bez widma; wpisane ustawienia nie znikają przed zapisem (24).

**Nowości w wersji 3.5.0:**

- **Widmo FTDX10 i FTDX101D z radia** — przez małą płytkę (ESP32-S3, STM32 lub RP2040) w gnieździe ACC, do wyboru cztery gotowe projekty. Sprawdzone na żywym FTDX10 z płytką DX10 Console; FTDX101D i pozostałe płytki czekają na próby na żywym radiu (12.8).
- **Okna wracają tak, jak je zostawiłeś** — główne okno pamięta rozmiar i miejsce, S-metr otwiera się tam, gdzie stał ostatnio, a odczepiona zakładka staje obok panelu i nie wraca sama (12.7).
- **Telefon** — dotknij częstotliwości, żeby ją wpisać; przycisk PTT jest zawsze cały na ekranie, także w poziomie, a na nowszych Androidach nie zasłaniają go paski systemu. Zainstaluj też nową aplikację (APK) (19.4).
- **FM 10 m przez przemienniki** — także na Icomach (IC-7300, IC-7300MK2, IC-7610) i w profilu „Inne radio (Hamlib)”. Nowa funkcja, jeszcze niesprawdzona na prawdziwym radiu (17.5).
- **Pierwszy start** — nowa instalacja prosi o wybór radia i nie wymaga już sterowników FTDI ani biblioteki FT4222 od osób, które nie mają FT-710 (4.2).
- **Połączenie CAT** — emisja, WIDTH i moc zmienione zaraz po połączeniu działają od razu (6.2).
- **Zakładka AUDIO** — otwarta w dwóch oknach pokazuje w obu te same ustawienia (13.2).
- **Sylwestrowy S-metr** — do 15 stycznia włącza się sam, zmienisz go kliknięciem (10).

**Nowości w wersji 3.4.0:**

- **Stabilność w Windows** — usunięta przyczyna losowego zamykania się programu przy połączonym porcie COM. Aktualizacja zalecana wszystkim.
- **Oszczędzaj procesor** — widmo, wodospad, 3D i S-metr rysują się ok. 30 razy na sekundę, więc program znacznie mniej obciąża komputer. Włączone od razu, można wyłączyć; **Poświata** jest teraz domyślnie wyłączona (12.5).
- **SSTV** — rozpoznaje tryb także bez nagłówka (włączenie w trakcie obrazu), ma ręczny wybór trybu, a filtr i wstęgę w radiu ustawia sam (17.4).
- **PTT linią RTS lub DTR** — dla radii z profilu Hamlib, które nie mają PTT przez CAT, np. IC-725. Nowa funkcja, jeszcze niesprawdzona na prawdziwym radiu — pierwszą próbę zrób na sztucznym obciążeniu (4.6).
- **FT8 / FT4** — długie i okolicznościowe znaki (np. SN100PZK) są nadawane w całości w CQ, wywołaniu i zakończeniu łączności (17.2).
- **FTDX101** — szerokość filtra WIDTH do 4 kHz.
- **Okna** — główne okno, S-metr i odczepione moduły wracają na swój monitor; Ustawienia można przesuwać, pamiętają miejsce i rozmiar (12.7).

**Nowości w wersji 3.3.5:**

- **Świąteczne S-metry** — choinka, bałwan, sanie Mikołaja i sylwester; pojawiają się same od 1 grudnia do 15 stycznia, potem wraca Twój styl (10).
- **Auto RF Gain** — kliknięcie w podpis **RF/SQL** ustawia wzmocnienie RF do poziomu szumu, ponowne kliknięcie przywraca poprzednie (11).
- **Rotor antenowy** — obracanie anteny przez rotctld z pakietu Hamlib, z tarczą i mapą; domyślnie wyłączony. Nowa funkcja, jeszcze niesprawdzona na prawdziwym rotorze — przy pierwszych próbach pilnuj anteny (6.4).
- **Kanały CB** — lista **CB ▾** pod pasmami VFO-A (9).
- **Okna** — po starcie wracają na swój monitor i w tym samym rozmiarze, także na cały monitor (12.7).
- **Widmo FT-710** — bez opóźnień po zminimalizowaniu lub zakryciu okna.
- **Uruchamiaj razem z systemem** — przełącznik w ⚙ Ustawienia → Wersja (3.2).
- **Zestawy widma i audio** — plik nazywa się tak, jak go opiszesz; pliki z folderu widać też na liście przy **Wczytaj** (12.6, 13.2).
- **Log** — miasto i kraj pod wpisem (13.5).

**Nowości w wersji 3.3.0:**

- **🎯 Polowanie** — powiadomienie na komputerze, w telefonie, na zegarku i w Android Auto, gdy w Clusterze pojawi się znak z listy albo brakujący kraj DXCC (13.8).
- **Czarna skrzynka** — nowy odtwarzacz pod jednym dużym guzikiem: wykres, przewijanie, wolniejsze odtwarzanie, pętla, zapis WAV (15).
- **S-metr** — 10 nowych stylów ze szklaną szybką oraz osobne okno S-metra (⧉) z PO / SWR / ALC / COMP (11, 12.7).
- **Widmo 3D** — nowa siatka głębi zgodna z perspektywą, obraz nie jaśnieje przy nadawaniu, AUTO-HOLD domyślnie, gotowe zestawy 3D i audio; rozdział 12.6 napisany od nowa, z podpisanymi obrazkami i pomysłami do wypróbowania (12.6, 13.2).
- **Winlink** — karta dźwiękowa radia wybierana z listy (17.7).
- **Firefox** — wybór karty odsłuchu i modulacji działa także w tej przeglądarce (29.1).

**Nowości w wersji 3.2.0:**

- **FT4** — nowa zakładka w EMISJE obok FT8: szybsza emisja (okresy 7,5 s), ten sam automat co FT8 (CQ, Auto TX, sekwencja, log). Włączenie modułu przestraja radio na częstotliwość FT4 pasma i ustawia je jak do FT8 (17.8).
- **PSKR — kto mnie słyszy** — zakładka obok DX: stacje na świecie, które odbierają Twój sygnał (PSK Reporter dla FT8/FT4/PSK/RTTY, RBN dla CW), z odległością, raportem i mapą (13.7).
- **Serwer CAT** — sTRXdr razem z JTDX, WSJT-X i Log4OM na jednym radiu (6.3).
- **Czarna skrzynka** — ostatnie 60 s odbioru zawsze pod ręką, odsłuch, zabezpieczone nagrania z opisem (15).
- **Zestawy audio i zestawy widma 3D w plikach** — eksport, import i folder do wymiany z kolegami; pliki audio i widma program rozpoznaje sam (13.2, 12.6).
- **Widmo 3D**: linia S-metra chowa się za mocniejszymi wstęgami, stała skala S1…S9+60, skala głębi stała / AUTO / AUTO-HOLD, uporządkowane okno Regulacje 3D z obrazkiem i zestawami, krótki opis każdej opcji (12.6).
- **FT8**: druga runda dekodowania (odejmowanie odebranych stacji) — o ok. 13% więcej dekodów, słabe stacje obok mocnych; poprawny raport SNR także dla mocnych sygnałów (17.2).
- **CW**: dekoder odporniejszy na szum i zaniki (QSB), poprawne odstępy między wyrazami przy nadawaniu Farnsworth (wydłużone przerwy); czat dzieli tekst na wypowiedzi i rozpoznaje, kto nadaje (17.1).
- **RTTY**: lepszy odbiór przy zanikach jednego z tonów (ATC) (17.6).
- **Odbiornik**: suwaki **AF** (głośność radia) i **RF/SQL**, idą za gałkami radia; na FTDX101D wyraźny przełącznik **MAIN | SUB** (11).
- **HOLD widma**, **profile radiostacji** (kilka radiów), suwak **wielkości VFO-A ↔ VFO-B**, dopasowanie okna do mniejszych ekranów (12.4, 4.3, 12.5, 4.5).
- **Tablica zakładek** (po odczepieniu widma): także PSKR i FT4; AUDIO zawsze w pierwszej kolumnie (12.7).
- **Koniec „beta”**: radia FTDX10, FTDX3000, FT-891, IC-7300MK2, IC-7610, profil Hamlib oraz wersje na Linuksa i macOS są pełnoprawną częścią programu (4.6, 29, 31).
- **Spis treści w PDF jest klikalny** — kliknięcie rozdziału przenosi na jego stronę; po lewej w czytniku PDF są też zakładki rozdziałów.

**Nowości w wersji 3.1.0:**

- **Widmo 3D** — przycisk **3D** obok CENTER/FIX: wodospad jako krajobraz w głąb, sklejanie wstęg stacji SSB, tafla VFO, skala S-metra w głębi, okno **⚙ Regulacje 3D** (12.6).
- **Odczepiane okna** — widmo i zakładki DX, AUDIO, QMB, LOG można przenieść do osobnego okna (np. na drugi monitor), widmo także na pełny ekran; program pamięta ich położenie (12.7).
- **Yaesu FT-891** — nowy model, sterowanie CAT; widmo z zewnętrznego SDR (4.6).
- **Bramka VAD AUTO** — próg i głębokość bramki dobierane samoczynnie do szumu pasma, poziomy 10 / 15 / 20 / 30 / 40 dB (13.2.1).
- **Tablica zakładek** — gdy widmo jest w osobnym oknie, w jego miejscu można ułożyć obok siebie dowolne zakładki: DX, AUDIO, TX, EMISJE, QMB, LOG (12.7).
- Zakładka **SWEEP** zniknęła z prawego panelu na komputerze — sweep S-metrem włącza się w ⚙ Ustawienia → Radio (12.3).
- **Icom**: wodospad działa także w trybie widma SCROLL-C/SCROLL-F radia (np. IC-7300MK2); wejście do MENU radia przy połączonym programie nie jest już przerywane; podpowiedzi połączenia dla IC-7300MK2.
- **Hamlib**: moc maksymalna odczytana z radia; komunikat, gdy radio odrzuci PTT.

**Nowości w wersji 3.0.5:**

- **Anonimowe statystyki użycia** (raz na dobę: losowy numer instalacji, wersja, system, model radia; bez znaku i danych osobowych; można wyłączyć) (3.2).
- Zakładka **Wyświetlanie** jest teraz częścią zakładki **Wygląd**.
- Przycisk **Ustaw zegar radia**, grupa **szczyty** (kolor i styl Peak Hold) w pasku nad widmem, kropki Peak Hold w widmie ze sweepu.
- **Icom, FM 10 m przez przemiennik**: poprawione przesunięcie częstotliwości nadawania.
- **macOS**: poprawione uprawnienie do mikrofonu (Chrome nie zamyka się przy nadawaniu).
- **Bezpieczeństwo**: aktualizacje tylko z oficjalnych źródeł i ze sprawdzeniem sumy pliku; ochrona przed poleceniami z obcych stron w przeglądarce; Android Auto przyjmuje polecenia tylko od zaufanych aplikacji.
- Pliki do pobrania i instrukcje są teraz w **GitHub Releases** (przyciski na stronie programu działają jak dotąd).

**Nowości w wersji 3.0.2** (szczegóły w rozdziałach w nawiasach):

- **CW na FTDX101D i FTDX10** — nadawanie z modułu CW przez kluczowanie DTR drugiego portu USB radia (Standard COM, pole **Port CW**) (17.1.3).
- **Wersja na macOS (beta)**: jedna aplikacja dla komputerów Mac z procesorem Intel i Apple M (31).
- **Wersja na Linuksa (beta)** (x86_64): jeden plik AppImage z tymi samymi funkcjami co Windows (29).
- **Telefon — zakładka POZIOM**: duże suwaki „poziom widma” i „zakres” na całą szerokość ekranu, widmo i wodospad po połowie wysokości (19.4).
- **Telefon — wyciszenie odsłuchu przy nadawaniu**: w czasie własnego nadawania głośnik telefonu milknie, bez opóźnień PTT (19.4, 30.3).
- **Aplikacja na Androida** (telefon): odsłuch w tle przy wygaszonym ekranie, PTT przytrzymaniem przycisku głośności, profile połączeń, 8 kroków strojenia (30.1–30.3).
- **Android Auto**: odsłuch i strojenie z samochodu, bez nadawania (30.4).
- **Wear OS**: koronka lub bezel jako pokrętło VFO, S-metr, PTT przytrzymaniem na zegarku (30.5).
- **Podbicie głośności** 0…+12 dB w panelu AUDIO (13.2) oraz **Wyprzedzenie VAD** obok bramki i podtrzymania (13.2.1).
- **Jeden dziennik diagnostyczny** `sTRXdr-diag.txt` — to jedyny plik do wysłania autorowi; przy zawieszeniu program sam zapisuje, co się stało (24.3).
- **FM 10 m**: poprawione ustawianie częstotliwości przemiennika i powrót transceivera do poprzednich ustawień po wyjściu z modułu (17.5).
- **Wspierający projekt** — przewijana lista znaków w ⚙ Ustawienia → Wersja (20.2).
- **Reset zasilania transceivera Yaesu** po długiej pracy komputera bez włączonego transceivera — nowy wpis w rozwiązywaniu problemów (28.20).
- **Poprawki stabilności**: zawieszenia przy rozłączaniu CAT, przy PTT i zapisie plików oraz wyścigi danych.

**Nowości w wersjach 2.2.1 i 2.2.2** (szczegóły w rozdziałach w nawiasach):

- **Cztery nowe radia w fazie beta:** Yaesu **FTDX10**, Yaesu **FTDX3000**, Icom **IC-7300MK2**, Icom **IC-7610** oraz profil **„Inne radio (Hamlib)”** dla setek innych transceiverów (4.6, 23).
- **RTTY** 45,45 Bd / 170 Hz w zakładce EMISJE (17.6) i **Winlink** — poczta przez Pat + ardopcf albo Telnet (17.7).
- **9 języków interfejsu:** polski, angielski, niemiecki, arabski (pisany od prawej), rosyjski, włoski, francuski, hiszpański, portugalski (20.1).
- **Kolor czcionki** do wyboru z palety w ⚙ Ustawienia → Wygląd (20.1).
- **Telefon:** przyciski **SPAN** pod widmem oraz **−** / **+** (19.4).
- **Auto-aktualizacja** w zakładce **Wersja** — przycisk „Sprawdź aktualizacje” (20.1).
- **Szybki pomiar SWR w paśmie** — jedno nadawanie, 41 punktów, ok. 7–10 s (20.1).
- **Tłumacz mowy** — 12 języków docelowych (13.6); nowe pozycje w rozdziale 28 (Winlink, Hamlib, aktualizacja).
- Nowa ikona programu (okno, pasek zadań, instalator).

**Nowości w wersji 2.2.0** (szczegóły w rozdziałach w nawiasach):

- **Ostrzeżenie o złym „Wyjściu do radia”** — pole jest teraz widoczne także w zakładce Audio, a program nie pozwoli nadawać FT8 / PSK31 na kartę inną niż karta radia (rozdziały 3.5 i 28.2).
- **Wygląd i palety kolorów** — tło wodospadu, kolor akcentu, suwak ciemny ↔ jasny, przycisk „Zeruj wygląd”, kolorowe szczyty Peak Hold i szczyty-kropki nad widmem (12.5).
- **CW** — zmiana częstotliwości wg planu pasma jest domyślnie wyłączona; ulepszony dekoder z pre-rollem i trybem słabych sygnałów (17.1.6).
- **Radio po wyjściu z trybu cyfrowego** wraca do swoich ustawień (PROC itd.), także po wyjściu w trakcie nadawania (28.9).
- **Filtry DSP i bramka VAD** — krótkie wyjaśnienie, do czego służą (13.2.1).
- **Tłumacz mowy** (opcjonalny, lokalny, wyłączony domyślnie) — rozdział 13.6.
- **Telefon przez Tailscale** — przyciski **Kopiuj** przy adresie Tailscale i folderze programu (19.3).
- **Rozwiązywanie problemów** — nowy, rozbudowany rozdział 28 na końcu instrukcji: objaw → przyczyna → jak naprawić, krok po kroku.

<div class="toc" markdown="1">

**Spis treści**

1. Co to jest sTRXdr 3.7.0
2. Wymagania
3. Instalacja
4. Kolejność uruchamiania, wybór radia i pierwsze uruchomienie
5. Ustawienia w menu radia
6. Sterowniki i połączenie CAT
7. Dźwięk (audio z radia i do radia)
8. Okno główne — przegląd
9. VFO-A, VFO-B, pasma i strojenie
10. S-metr i mierniki
11. Emisja, filtr, odbiornik i nadajnik radia
12. Widmo i wodospad
13. Panel boczny
14. Log na dole okna, dane korespondenta, eksport
15. Dolny pasek
16. Nadawanie z mikrofonu komputera — krok po kroku
17. Moduły — zakładka EMISJE
18. Zawody i Cabrillo
19. Praca przez internet: serwer i klient
20. Ustawienia — wszystkie karty
21. Kopie ustawień radia i przywracanie
22. Skróty klawiszowe
23. Ograniczenia poszczególnych transceiverów
24. Tabela objawów i zgłaszanie problemów
25. Gdy Windows Defender blokuje sTRXdr
26. Ankiety dla testerów
27. Pliki programu, licencje
28. Rozwiązywanie problemów
29. Wersja na Linuksa
30. Aplikacje na Androida: telefon, Android Auto i Wear OS
31. Wersja na macOS

</div>

---


## 1. Co to jest sTRXdr 3.7.0

**sTRXdr** to konsola do transceiverów krótkofalowych w przeglądarce Chrome (okno programu). Obsługuje wprost **osiem radiów**, a inne modele przez Hamlib:

| Radio | Sterowanie | Widmo i wodospad |
|---|---|---|
| **Yaesu FT-710** | CAT po USB (38400, 2 bity stopu) | z radia (układ FT4222H, sterownik FTDI) albo SDR / przemiatanie |
| **Yaesu FTDX101D** | CAT po USB (38400, 1 bit stopu) | **brak widma po USB** — płytka na gnieździe ACC (12.8), zewnętrzny SDR (IF OUT / RX OUT) albo przemiatanie S-metrem |
| **Icom IC-7300** | CI-V po USB (115200, adres 94h) | z radia przez CI-V (komenda 27) albo SDR / przemiatanie |
| **Icom IC-7300MK2, IC-7610** | CI-V po USB (4.6) | z radia przez CI-V (komenda 27) albo SDR / przemiatanie |
| **Yaesu FTDX10** | CAT po USB (38400, 1 bit stopu) | brak widma po USB — płytka na gnieździe ACC (12.8), zewnętrzny SDR albo przemiatanie S-metrem |
| **Yaesu FTDX3000, FT-891** | CAT po USB (4.6) | zewnętrzny SDR albo przemiatanie S-metrem |
| **Inne radio (Hamlib)** | przez `rigctld` (4.6) | zewnętrzny SDR albo przemiatanie S-metrem |

Wspólne funkcje: duże widmo i wodospad z Peak Hold, wirtualne pokrętło VFO, odbiór z filtrami DSP programu, nadawanie z mikrofonu komputera (PTT tylko przez przytrzymanie), moduły **CW (czat), FT8, FT4, PSK31, RTTY, SSTV, Winlink i FM 10 m**, log z eksportem ADIF/Cabrillo i QRZ, klaster DX z kulą DX i Polowaniem, raporty „kto mnie słyszy” (PSKR), oraz **praca przez internet** (serwer przy radiu, klient: drugi komputer albo telefon).

Autor ma do dyspozycji tylko FT-710. Pozostałe radia zostały oprogramowane na podstawie oficjalnych instrukcji Yaesu i Icom i zgłoszeń użytkowników, więc **pewne rzeczy trzeba potwierdzić na Twoim radiu**. Są one w tej instrukcji oznaczone **„do potwierdzenia”**, a w pliku z pytaniami dla testera (rozdział 26) mają osobne pozycje. Program działa na Windows 10 / 11 (64-bit), a także na Linuksie x86_64 (rozdział 29) i na macOS (rozdział 31); do pracy zdalnej są aplikacje na Androida, Android Auto i Wear OS (rozdział 30).

**Czego program nie robi:** nie ma JS8, nie ma sterowania przez kabel ACC / SCU-LAN10 (z ACC tylko odbiór widma w FTDX10 i FTDX101D: 12.8), nie wysyła niczego do klastra DX sam (spot wychodzi tylko po kliknięciu **Spot** i potwierdzeniu: 14), nie nadaje nic bez Twojej zgody w ustawieniach.

**Różnice względem s710dr:** s710dr to wcześniejszy program tylko dla FT-710. sTRXdr ma wybór radia, FT8 z nową obsługą Auto TX i watchdoga, nowe moduły (FT4, PSK31, RTTY, SSTV, Winlink, FM 10 m), źródła widma SDR i przemiatanie oraz tryb **klient / serwer**. Szczegóły importu ustawień z s710dr: rozdział 4.4.

---

## 2. Wymagania

- **Komputer:** Windows 10 lub 11, 64-bit, **albo Linux x86_64** (rozdział 29), **albo macOS 13 lub nowszy** na komputerze Mac z procesorem Intel lub Apple M (rozdział 31). Przeglądarka **Chrome** (zalecana), Chromium albo Edge — program otwiera się w osobnym oknie bez pasków przeglądarki.
- **Radio** z kablem USB (zwykły kabel USB A–B) połączone z komputerem. Sterownik USB radia: **Silicon Labs CP210x** (z witryny Yaesu / Icom; rozdział 6).
- **Dla widma FT-710:** sterownik FTDI D2XX i biblioteka LibFT4222-64.dll (rozdział 3.3). Inne radia nic dodatkowego nie potrzebują do CAT i audio.
- **Internet** (nieobowiązkowy): czas NTP dla FT8, klaster DX, PSK Reporter, kula DX, QRZ / HamQTH, przekład w tłumaczu mowy (13.6), a przede wszystkim praca zdalna (Tailscale — rozdział 19). Przełącznik „Bez połączeń z internetem” (⚙ Ustawienia → Telefon / Internet) wyłącza wszystkie połączenia wychodzące programu.
- **Telefon / tablet** (nieobowiązkowo): przeglądarka Chrome (Android) lub Safari (iPhone) albo **aplikacja na Androida** 8.0 lub nowszego (rozdział 30); zegarek z Wear OS 3 lub nowszym; aplikacja Tailscale.
- Pełna instrukcja radia (Operation Manual / CAT Manual / instrukcja użytkownika) — przy ustawianiu menu radia.

---

## 3. Instalacja

Program instaluje się **wyłącznie instalatorem** `sTRXdr-3.7.0-setup.exe`. Plik pobierz ze strony programu **https://strxdr.netlify.app** (przycisk pobierania). Kolejne wersje możesz instalować przyciskiem **Sprawdź aktualizacje** w zakładce **Wersja** (20.1).

### 3.1 Krok po kroku

1. Uruchom instalator dwukrotnym kliknięciem. Windows może pokazać **SmartScreen** („Windows ochronił Twój komputer”) — program nie ma płatnego podpisu cyfrowego. Kliknij **Więcej informacji → Uruchom mimo to**. Zgódź się na pytanie kontroli konta (UAC) — instalacja w `C:\Program Files` wymaga uprawnień administratora. Gdyby Defender usunął plik: rozdział 25.
2. **Język instalatora:** Polski albo English (to samo okno ustawia język programu przy pierwszym uruchomieniu).
3. **Ekran powitalny** i **licencja** (GPL-3.0) → Dalej.
4. **Składniki:** *sTRXdr (program)* (obowiązkowo), *Skrót na pulpicie*, *Skróty w menu Start* (obowiązkowo).
5. **Folder docelowy:** domyślnie `C:\Program Files\sTRXdr`.
6. **Bezpieczeństwo nadawania:** instalator wymaga zaznaczenia **dwóch pól**: że ustawisz w radiu **TOT** (Time-Out Timer, rozdział 5) oraz że przed nadawaniem z programu sprawdzisz antenę i SWR. Bez tego przycisk Dalej jest nieaktywny. Przy aktualizacji pytanie pojawia się tylko raz.
7. **Emisje cyfrowe:** krótka informacja o ustawieniach karty dźwiękowej radia → Dalej.
8. **Instalacja** → na końcu możesz od razu uruchomić program (kreator pierwszego uruchomienia). Pole „Kup kawę autorowi” jest domyślnie zaznaczone: po „Zakończ” otworzy się strona z kawą. Możesz je odznaczyć.

Instalator nie pyta o radio ani o sterowniki FTDI. Radio wybierasz w programie (4.2 i 4.3), a sterowniki FTDI są potrzebne tylko do widma z FT-710 (3.3).

### 3.2 Aktualizacja i odinstalowanie

- **Sprawdzanie przy starcie:** kilka sekund po uruchomieniu program po cichu sprawdza, czy jest nowsza wersja (bez internetu nic się nie dzieje). Gdy jest, pyta „Jest wersja X.Y.Z – zainstalować?”: **Tak** = pobranie i instalacja jak przyciskiem „Sprawdź aktualizacje”, **Później** = zapytam przy następnym uruchomieniu, **Pomiń tę wersję** = nie pytaj o nią więcej. Przełącznik **Sprawdzaj przy starcie** jest w ⚙ Ustawienia → **Wersja** (domyślnie włączony). Podczas nadawania aktualizacja jest zablokowana. Aplikacja na Androida pyta tak samo; **Tak** otwiera pobieranie nowego APK.
- **Uruchamiaj razem z systemem:** przełącznik w ⚙ Ustawienia → **Wersja** (Windows, Linux i macOS; domyślnie wyłączony). Po włączeniu sTRXdr otwiera się sam po zalogowaniu do komputera. Na Windows odinstalowanie programu usuwa to ustawienie. Na Macu najpierw przenieś sTRXdr do folderu Programy, a przed usunięciem programu wyłącz przełącznik. Po przeniesieniu programu w inne miejsce włącz go ponownie.
- **Radio zdalne po zaniku prądu:** żeby stacja wróciła sama, potrzebne są: start komputera po powrocie zasilania (BIOS), automatyczne logowanie do systemu, *Uruchamiaj razem z systemem*, **łącz automatycznie przy starcie** (⚙ Ustawienia → CAT) oraz włączone radio. Program próbuje połączyć CAT aż do skutku. Sprawdź to w domu, zanim wyjedziesz.
- **Anonimowe statystyki (od 3.0.5):** raz na dobę program wysyła na stronę strxdr.netlify.app: losowy numer instalacji (nie wynika z niczego na komputerze), wersję programu, system, model radia i informację, czy poprzednie uruchomienie skończyło się awarią (i której wersji). Kraj (np. PL) ustala strona z połączenia; **adres IP nie jest zapisywany**. Program **nie wysyła** znaku, lokatora, logu, haseł ani innych danych osobowych. Dzięki temu wiadomo, na jakich radiach i systemach program działa i czy nowa wersja się nie wysypuje. Statystyki są włączone domyślnie; po aktualizacji program raz o nich informuje (przycisk **Wyłącz**). Wyłączysz je też w ⚙ Ustawienia → **Wersja** → *Anonimowe statystyki użycia*. Od 3.3.0 program zgłasza też kliknięcie w link z kawą: samo kliknięcie i miejsce (okno, przycisk, telefon), bez numeru instalacji; ten sam wyłącznik. Od wersji 3.7.5 zgłasza też użycie przycisku **Sprawdź wersję z poprawkami**: kliknięcie, zgodę na instalację, udaną instalację i numer tej wersji, także bez numeru instalacji. W trybie „bez internetu” nic nie jest wysyłane.
- **Aktualizacja:** uruchom nowy instalator. Instalator wykrywa starszą wersję, **zachowuje ustawienia** i zapisuje ich kopię w `%APPDATA%\sTRXdr\backup`.
- **Odinstalowanie:** Ustawienia Windows → Aplikacje → sTRXdr, albo skrót „Odinstaluj sTRXdr” w menu Start (`odinstaluj.exe`). Na końcu program pyta, czy usunąć też ustawienia, log łączności i nagrania (`%APPDATA%\sTRXdr`). **Nie** = zostaw (zalecane). Od 3.5.0 na początku jest dobrowolne pytanie o powód. Nad nim jest adres sq9tn.cq@gmail.com (od wersji 3.6.1): gdy coś nie działa, wystarczy napisać, a usterkę naprawimy. Domyślnie zaznaczone jest „Nie chcę podawać powodu” i wtedy nic nie jest wysyłane. Po wybraniu powodu na stronę strxdr.netlify.app trafia tylko powód i wersja programu, a strona dopisuje datę i kraj; bez numeru instalacji, znaku i zapisywania adresu IP. Ten wybór działa niezależnie od przełącznika statystyk.
- Dane programu leżą poza folderem instalacji, więc odinstalowanie bez usuwania danych niczego nie gubi.

### 3.3 Sterowniki FTDI dla widma FT-710

Widmo wbudowane w FT-710 (układ FT4222H) wymaga dwóch bibliotek, których **instalator nie zawiera** (licencja FTDI):

1. **ftd2xx.dll** — zainstaluj sterownik D2XX ze strony https://ftdichip.com/drivers/d2xx-drivers/ (plik „CDM… setup executable”). Instaluje bibliotekę w Windows.

2. **LibFT4222-64.dll** — pobierz zip biblioteki LibFT4222 dla Windows (wersja 1.4.8), bezpośrednio:
   https://ftdichip.com/wp-content/uploads/2025/06/LibFT4222-v1.4.8.zip
   Lista na stronie FTDI (zakładka **Downloads** → „LibFT4222 Windows Library”):
   https://ftdichip.com/products/ft4222h/#tab-downloads_tab
   Rozpakuj archiwum. Z folderu `LibFT4222-v1.4.8\imports\LibFT4222\dll\amd64` skopiuj plik `LibFT4222-64.dll` do folderu programu **`C:\Program Files\sTRXdr`** (tam, gdzie leży `sTRXdr.exe`). Albo w programie: ⚙ Ustawienia → Radio → **Wskaż folder z bibliotekami FTDI** — program sam znajdzie i sprawdzi pliki.

Biblioteki możesz dołożyć w dowolnej chwili. Bez nich nie działa tylko widmo wbudowane FT-710; CAT, audio i pozostałe źródła widma działają. **Do innych radiów (np. IC-7300, FTDX101D) te biblioteki nie są potrzebne** — jeśli program o nie prosi, wybierz swoje radio w ⚙ Ustawienia → Radio i kliknij **Zapisz i zastosuj**.

Folderu programu nie musisz szukać: w oknie, które prosi o bibliotekę, i w ⚙ Ustawienia → Radio (obok „Wskaż folder z bibliotekami FTDI”) jest przycisk **📁 Otwórz folder programu** (3.2) — otwiera folder z `sTRXdr.exe`, do którego wklejasz plik.

### 3.4 Gdzie co leży

- Program: `C:\Program Files\sTRXdr` (`sTRXdr.exe`, `odinstaluj.exe`, licencje).
- Dane: `%APPDATA%\sTRXdr` (rozdział 27), także własna baza lokatorów `sTRXdr-lokatory.txt` (14.2).
- Profil okna programu (Chrome): `%LOCALAPPDATA%\sTRXdr`; model tłumacza mowy (opcjonalnie): `%LOCALAPPDATA%\sTRXdr\whisper` (13.6).

### 3.5 Szybki start (kilka minut)

1. **Zainstaluj** program instalatorem (rozdział 3.1). Przy instalacji potwierdź, że ustawisz w radiu TOT i sprawdzisz antenę.
2. **Ustaw menu radia** (rozdział 5) i **włącz radio**, a dopiero potem program (4.1).
3. Uruchom **sTRXdr** skrótem. Program otwiera się w **osobnym oknie Chrome** (tryb „--app”, bez pasków przeglądarki) z **własnym, odizolowanym profilem** w folderze `%LOCALAPPDATA%\sTRXdr` — nie miesza się z Twoimi zakładkami i hasłami. Przy pierwszym uruchomieniu poprowadzi Cię kreator (4.2).
4. ⚙ **Ustawienia → CAT**: wybierz **port COM** (Yaesu: *Enhanced COM Port*; IC-7300: CP210x) → **Połącz CAT** (6.2).
5. ⚙ **Ustawienia → Audio**: **wejście** = *Mikrofon (USB Audio CODEC)*, a **Wyjście do radia** = *Głośniki (USB Audio CODEC)*. Pole „Wyjście do radia” jest widoczne **zarówno w karcie Audio, jak i w karcie Nadawanie** — to jedno i to samo ustawienie. Kliknij **Start** w panelu AUDIO (rozdział 7).
6. **Nadawanie** (domyślnie wyłączone): ⚙ Ustawienia → Nadawanie → zgoda. Bezpieczeństwo: **PTT działa tylko przy przytrzymaniu** (puszczasz = odbiór), **watchdog** przerywa nadawanie, gdy okno przestanie potwierdzać „trzymam”, a **limit czasu jednego nadawania** (domyślnie 180 s) wyłącza nadajnik sam (16.4).
7. Coś nie działa? Przejdź do rozdziału **28 — Rozwiązywanie problemów**.

### 3.6 Linux, macOS i aplikacje na Androida

Na Linuksie program uruchamiasz z pliku AppImage — rozdział 29. Na Macu rozpakowujesz zip i przeciągasz aplikację sTRXdr do folderu Programy — rozdział 31. Aplikacje na telefon, Android Auto i zegarek Wear OS pobierasz jako pliki APK ze strony programu i instalujesz spoza sklepu — rozdział 30.

---

## 4. Kolejność uruchamiania, wybór radia i pierwsze uruchomienie

### 4.1 Najpierw radio, potem program

1. Podłącz radio kablem USB do komputera.
2. **Włącz radio** i poczekaj, aż się uruchomi. Windows tworzy wtedy porty COM i kartę dźwiękową „USB Audio CODEC” (rozdział 6 i 7).
3. **Dopiero potem uruchom sTRXdr.** Program wybiera port COM automatycznie (jeśli w ustawieniach CAT jest „łącz automatycznie przy starcie”).
4. Kończąc pracę: zamknij program (przycisk **Zakończ**), potem wyłącz radio.

Jeśli program był uruchomiony przed włączeniem radia — kliknij ⚙ Ustawienia → CAT → **Połącz CAT** (albo zrestartuj program). Zmiana kolejności nie psuje niczego, ale CAT i audio muszą zobaczyć porty, które powstają dopiero po włączeniu radia.

Od wersji 3.6 dźwięk przechodzi sam: gdy włączysz radio przy działającym programie, odbiór przełączy się na jego kartę dźwiękową (także po wyłączeniu i ponownym włączeniu radia).

### 4.2 Pierwsze uruchomienie (kreator)

![Kreator pierwszego uruchomienia](zrzuty/pl-kreator.png)

Przy pierwszym uruchomieniu otwiera się **kreator** (możesz zamknąć ✕ i wrócić do ustawień później):
1. **Język** — Polski / English. Inne języki (razem jest ich dziewięć) wybierzesz później z listy w nagłówku okna.
2. **Twoja stacja** — znak, lokator (np. JO90MT), imię. Używane w CW, FT8, logu i eksporcie.
3. **Dźwięk z radia** — wejście: *Mikrofon (USB Audio CODEC)* (to odbiór z radia), wyjście: Twoje głośniki lub słuchawki. Karta dźwiękowa USB nazywa się tak samo w radiach Yaesu i Icom (FT-891 nie ma jej wcale: 4.6).
4. **Mikrofon komputera** — mikrofon do nadawania i wyjście do radia *Głośniki (USB Audio CODEC)*. Samo nadawanie włączasz osobno (rozdział 16) — domyślnie jest wyłączone.
5. **Telefon i dostęp zdalny** — krótka informacja (rozdział 19).
6. **Gotowe** — dymki z opisem pojawiają się po najechaniu myszą na element i odczekaniu 2 s.

Kreator **nie wybiera radia**. Po jego zamknięciu otwierają się ⚙ Ustawienia → **Radio**: wybierz swoje radio i kliknij **Zapisz i zastosuj** (4.3). Do tego czasu nad widmem widać prośbę „Wybierz swoje radio”, a program nie szuka bibliotek do widma FT-710. Gdy połączysz CAT z FT-710, program sam uzna to radio za wybrane.

**Nie działa? Sprawdź:** kreator się nie pojawił — otwiera się tylko przy pierwszym uruchomieniu; to samo ustawisz w ⚙ Ustawienia → **Stacja i QRZ**, **Audio** i **Radio**.

**Okno programu:** sTRXdr otwiera się w osobnym oknie Chrome (lub Edge) bez pasków przeglądarki. **Zamknięcie okna albo przycisk „Zakończ” kończy program**, także procesy przeglądarki i dźwięk. Drugie uruchomienie skrótu tylko pokazuje istniejące okno.

**Okno powitalne** (od 3.6 w każdej nowej wersji): krótka lista nowości, adres do autora i prośba o wsparcie. **Tak** i **Nie** zamykają je do następnej wersji, **Później** pokaże je przy następnym uruchomieniu.

### 4.3 Wybór radia (Ustawienia → Radio)

![Ustawienia — Radio (FT-710)](zrzuty/pl-ust-radio.png)

⚙ Ustawienia → **Radio**:

1. **Radio:** Yaesu FT-710 / FTDX101D / FTDX10 / FTDX3000 / FT-891, Icom IC-7300 / IC-7300MK2 / IC-7610 albo **Inne radio (Hamlib)** (4.6).
2. *(radia Icom)* **Adres CI-V (hex):** IC-7300 = 94h, IC-7300MK2 = B6h, IC-7610 = 98h; program wpisuje go sam przy zmianie radia (w IC-7300: MENU → SET → Connectors → CI-V → CI-V Address). Musi być taki sam w radiu i w programie.
3. *(tylko FTDX101D)* **VC TUNE:** pole „Ustaw VC TUNE przy połączeniu” (komenda VT — eksperymentalne, **do potwierdzenia na radiu**) oraz osobno MAIN / SUB. Działa tylko, jeśli masz zainstalowany VC-Tune.
4. **Widmo i wodospad:** źródło widma (rozdział 12).
5. **Zapisz i zastosuj.** Zmiana radia nie wymaga ponownej instalacji; program się przełącza. Ustawienia modułów (FT8, PSK31, SSTV, CW) są zapamiętywane **osobno dla każdego radia**.

Funkcje, których wybrane radio nie ma, są **ukryte w interfejsie** (np. CONTOUR/APF na IC-7300, suwak szerokości widma tam, gdzie span ustawia się w radiu). Różnice zbiera rozdział 23. Zmiana radia ustawia domyślną prędkość portu (tabela w 6.2), przywraca **automatyczny wybór portu COM** (inny kabel USB) i dobiera widmo: dla radia, które wysyła je po USB, włącza źródło wbudowane, a dla pozostałych wybiera „brak widma” — wtedy wskaż SDR, płytkę ACC albo przemiatanie (rozdział 12).

![Ustawienia — Radio (IC-7300)](zrzuty/pl-ust-radio-ic7300.png)

**Kilka radiostacji — profile (3.2).** Na dole ⚙ Ustawienia → Radio jest sekcja **Profile radiostacji**. Ustaw pierwsze radio (radio, widmo, port i prędkość w zakładce CAT), kliknij **Zapisz jako profil** i nadaj nazwę, np. „FT-710 dom”. Potem ustaw drugie radio i zapisz je jako kolejny profil. Przełączasz przyciskiem **Przełącz** albo z listy na **górnym pasku obok „Połącz CAT”** (lista pojawia się, gdy masz co najmniej dwa profile). Program pyta o potwierdzenie, rozłącza CAT i łączy się z wybranym radiem.

- Profil pamięta: model radia, adres CI-V, źródło widma i ustawienia SDR, ustawienia Hamlib, port, prędkość i RTS CAT, autopołączenie, port CW oraz RIG/ANT/PWR ze Stacji. Ustawienia modułów (FT8, CW…) program i tak pamięta osobno dla każdego modelu.
- Zmiany zrobione w profilu, który jest w użyciu (np. inny port), zapisują się w nim same przy przełączeniu na inny profil.
- Przełączenie jest zablokowane w trakcie nadawania i przy włączonym module (FT8, CW…) — najpierw wyłącz moduł.
- Sweep S-metrem po przełączeniu trzeba włączyć ponownie (przestraja VFO, więc zawsze wymaga zgody).
- 🗑 usuwa profil; bieżące ustawienia radia zostają bez zmian. Najwyżej 20 profili.

**Nie działa? Sprawdź:** lista „Przełącz” jest zablokowana — puść PTT i wyłącz moduł (FT8, CW…); po przełączeniu nie ma połączenia — drugie radio musi być włączone i podłączone kablem, a w profilu musi być jego port (⚙ → CAT, popraw port, **Połącz CAT**).

### 4.4 Import ustawień z s710dr i praca obu programów

- **Import:** przy **pierwszym** uruchomieniu sTRXdr (gdy nie ma jeszcze własnych ustawień) program sam kopiuje z `%APPDATA%\s710dr` ustawienia (`s710dr.json` → `sTRXdr.json`), log łączności (`s710dr-log.json` → `sTRXdr-log.json`) i nagrania keyera. Pliki s710dr zostają nietknięte. Import robi się **raz**; jeśli sTRXdr ma już swój plik ustawień, nic nie nadpisuje.
- **Oba programy możesz mieć zainstalowane jednocześnie** (inne foldery, inne dane), ale **nie mogą pracować w tym samym czasie na tym samym porcie COM radia** — drugi program nie otworzy zajętego portu (CAT nie połączy). Zamknij jeden, zanim uruchomisz drugi. To samo dotyczy WSJT-X, loggerów, HRD, OmniRig, wfview i innych programów z CAT.
- Widmo FT-710 przez FT4222 też może czytać naraz tylko jeden program.

### 4.5 Okno programu i skalowanie

Rozmiar elementów: ⚙ Ustawienia → Wygląd → **Skala interfejsu** i **Szerokość panelu bocznego** (przeciągnij też pionową linię między widmem a panelem; poziomą linią zmienisz proporcję widmo/wodospad). Wszystko zapisuje się na stałe.

### 4.6 Radia FTDX10, FTDX3000, FT-891, IC-7300MK2, IC-7610 i profil „Inne radio (Hamlib)”

Modele **FTDX10, FTDX3000, FT-891, IC-7300MK2 i IC-7610** są od wersji 3.2.0 pełnoprawnie obsługiwane (wcześniej jako beta): komendy pochodzą z oficjalnych instrukcji CAT / CI-V producenta. Gdyby coś działało inaczej niż w radiu — zgłoś to (24.2), poprawki trafiają do kolejnych wersji.

- **FTDX10** — radio testowe. Nie wysyła widma przez USB; widmo i wodospad uzyskasz przez **płytkę na gnieździe ACC** (12.8), z **zewnętrznego SDR** (np. po dołożeniu sprzętowego wyjścia IF), z **przemiatania S-metrem** albo bez widma. CAT: 38400, Enhanced COM.
- **FTDX3000** — CAT przez USB (Enhanced COM); widmo z zewnętrznego SDR (radio ma wyjście IF / RX OUT) albo przemiatanie S-metrem.
- **FT-891** — CAT przez USB (Enhanced COM; w radiu menu 05-06 CAT RATE = 38400, 05-08 CAT RTS = ENABLE): częstotliwość, emisja, moc, PTT, mierniki, NB/DNR/DNF/NAR, AGC, IPO/AMP, ATT. USB w FT-891 nie ma karty dźwiękowej — do FT8/PSK/SSTV dźwięk przez gniazdo DATA i osobny interfejs audio. Bez widma z radia (zewnętrzny SDR albo przemiatanie S-metrem). Komendy, które w FT-891 działają inaczej niż w FT-710 (np. WIDTH, SHIFT, CLAR), program blokuje.
- **IC-7300MK2** — CI-V, domyślny adres **B6h**; widmo z radia (CI-V 27). Połączenie przez USB-C: w radiu nie ustawia się prędkości (menu CI-V Baud Rate dotyczy tylko gniazda REMOTE), w programie zostaw 115200; port = CI-V radia (USB A).
- **IC-7610** — CI-V, domyślny adres **98h**; widmo z radia (CI-V 27), ATT 6/12/18 dB.

**Inne radio (Hamlib)** — dla transceiverów spoza listy. ⚙ Ustawienia → Radio → **Inne radio (Hamlib)**:

1. **Pobierz Hamlib** (jednym kliknięciem, do `%LOCALAPPDATA%\sTRXdr\hamlib`) albo wskaż folder z własnym `rigctld`.
2. Wybierz **model radia** z listy (wyszukiwanie) albo wpisz numer modelu Hamlib, ustaw **port COM** i **prędkość**.
3. **PTT (nadawanie)**: zostaw **przez CAT**, a gdy radio nie ma PTT przez CAT (np. IC-725) — wybierz **RTS** albo **DTR**, tak jak w WSJT-X. Puste pole portu = ten sam port co CAT; wpisz inny, jeśli PTT idzie osobnym portem. Pierwszą próbę zrób na sztucznym obciążeniu i małej mocy. Na Linuksie system na ułamek sekundy podnosi te linie przy otwieraniu portu, więc radio może krótko „mrugnąć” nadawaniem przy łączeniu.
4. Albo tryb **zewnętrzny rigctld**: podaj `host:port` (domyślnie 4532) już działającego `rigctld` (PTT przez RTS/DTR ustawia się wtedy w nim: `-P RTS`).

Przez Hamlib zawsze działa: częstotliwość VFO-A, emisja, PTT (z watchdogiem i limitem czasu TX), moc i S-metr, a w module FM 10 m także przesunięcie i ton (17.5), jeśli radio je zna.

**Od wersji 3.7** program po połączeniu sprawdza w Hamlib, co umie wybrane radio, i włącza dla niego: **NB**, **DNR** i **DNF** (z poziomami), **przedwzmacniacz (AMP)**, **ATT**, **AGC**, **WIDTH**, **SHIFT**, **MIC GAIN**, **PROC LEVEL**, **ATU** i **TUNE**, **SPLIT**, **VFO-B**, **A⇄B**, **A→B**, przyciski pasm i mierniki PO / ALC / COMP przy nadawaniu. Czego radio nie ma, jest wyszarzone albo ukryte — np. FT-991A ma prawie wszystko, a IC-725 nic z tej listy. Hamlib nie zna przycisku NAR i korektora radia. Tekstu CW przez Hamlib program nie nadaje, bo w wielu radiach nie da się go przerwać. Można też stroić na **2 m i 70 cm** (np. FT-991A): kliknij cyfrę częstotliwości albo zmień pasmo w radiu; osobnych przycisków tych pasm nie ma. Działanie z FT-991A i FT-450D potwierdzili użytkownicy; na innych modelach przyciski mogą działać inaczej — zgłoś to (24.2).

 Hamlib **nie daje widma radia** — wybierz zewnętrzny SDR, przemiatanie S-metrem albo brak widma. `rigctld` działa tylko przy tym profilu i jest zamykany razem z połączeniem; FT-710, FTDX101D i IC-7300 działają bez zmian.

---

## 5. Ustawienia w menu radia

Przed pierwszym połączeniem ustaw w radiu poniższe pozycje. **Wszystkie ścieżki i wartości pochodzą z oficjalnych instrukcji** (FT-710: Operation Manual i CAT Manual 2306-C; FTDX101D: Operation Manual i CAT Manual; IC-7300: Full Manual). Pozycja oznaczona **„do potwierdzenia”** nie wynika z instrukcji jednoznacznie albo nie była sprawdzona na radiu.

### 5.1 Yaesu FT-710

Wejście do menu: przycisk **FUNC** → ekran ustawień.

| Gdzie (FUNC → …) | Pozycja | Ustaw | Po co |
|---|---|---|---|
| OPERATION SETTING → GENERAL | **SCU-LAN10** | **ON** | Widmo po USB. Po zmianie wyłącz i włącz radio, wypnij i wepnij USB. |
| OPERATION SETTING → GENERAL | **CAT-1 RATE** | 38400 | Musi się zgadzać z programem. |
| OPERATION SETTING → GENERAL | **CAT-1 CAT-3 STOP BIT** | 2 bit | Musi się zgadzać z programem. |
| OPERATION SETTING → GENERAL | **TX TIME OUT TIMER** | zalecane np. 3 min | Sprzętowy limit nadawania, niezależny od programu. |
| RADIO SETTING → MODE SSB | **MOD SOURCE** | **AUTO** | Przy AUTO nadawanie przez CAT bierze dźwięk z USB (z komputera), a PTT gruszki — z mikrofonu radia. Nie ustawiaj USB (wtedy mikrofon radia milknie). |
| RADIO SETTING → MODE SSB | **USB MOD GAIN** | 50, potem dobierz | Poziom modulacji z komputera (patrz ALC). |
| RADIO SETTING → MODE SSB | **USB OUT LEVEL** | 50, potem dobierz | Poziom odbioru na USB; wskaźnik IN w programie ok. −30…−10 dBFS. |
| RADIO SETTING → MODE SSB | **RPTT SELECT** | OFF | Linie RTS/DTR nie kluczują nadajnika. |
| RADIO SETTING → MODE PSK/DATA | MOD SOURCE | ustawia program (Ustawienia FT8/PSK31/SSTV: USB) | Przywracane po wyłączeniu modułu. |

- **Port COM:** FT-710 daje dwa porty: **Enhanced COM Port** (CAT-1) i Standard COM Port. W programie wybierz **Enhanced**.
- **Firmware dla widma:** co najmniej MAIN 01-11, DISPLAY 01-08, DSP 01-01, SDR 01-04.
- Zamknij inne programy, które czytają widmo lub trzymają port CAT-1 (wfview, 710 Console, N1MM na CAT-1).

### 5.2 Yaesu FTDX101D

Wejście do menu: **FUNC** → wybierz pozycję. Ścieżki wg Operation Manual FTDX101D (tabela menu).

| Gdzie | Pozycja | Ustaw | Po co |
|---|---|---|---|
| FUNC → OPERATION SETTING → GENERAL | **CAT RATE** | **38400** bps | Musi się zgadzać z programem (do wyboru 4800 / 9600 / 19200 / 38400). |
| FUNC → OPERATION SETTING → GENERAL | **CAT TIME OUT TIMER** | zostaw fabryczne (do potwierdzenia) | Limit czasu, po którym radio uznaje, że komputer nie odpowiada. Wartości: 10 / 100 / 1000 / 3000 ms. |
| FUNC → OPERATION SETTING → GENERAL | **CAT RTS** | **ON** (fabrycznie) | Przy ON radio odpowiada tylko wtedy, gdy program trzyma linię RTS — dla FTDX101D program robi to sam (ptaszek **RTS włączone** w Ustawienia → CAT). Gdyby radio milczało, ustaw tu OFF. |
| FUNC → OPERATION SETTING → GENERAL | **TX TIME OUT TIMER** | zalecane np. 3 min | Sprzętowy limit nadawania (OFF / 1–30 min), niezależny od programu. W instrukcji: FUNC → OPERATION SETTING → GENERAL → TX TIME OUT TIMER. |
| RADIO SETTING → MODE SSB | **SSB MOD SOURCE** | **REAR** (do potwierdzenia) | Dźwięk do nadawania SSB z gniazda tylnego (USB), z komputera. Przy REAR **mikrofon na przednim panelu jest wyłączony**. FTDX101D nie ma ustawienia AUTO jak FT-710. |
| RADIO SETTING → MODE SSB | **REAR SELECT** | **USB** | Wybór gniazda USB zamiast RTTY/DATA (wartości: DATA / USB). |
| RADIO SETTING → MODE SSB | **RPTT SELECT** | **DAKY** (nie RTS ani DTR) | Wartości z instrukcji: DAKY / RTS / DTR. Program kluczuje nadajnik komendą CAT, więc linie RTS/DTR portu USB nie powinny wywoływać nadawania. |
| RADIO SETTING → MODE PSK/DATA | **DATA MOD SOURCE** / **REAR SELECT** | REAR / USB — ustawia program przy FT8, PSK31, SSTV | Przywracane po wyłączeniu modułu. Wartości z instrukcji: MIC/REAR i DATA/USB. |

- **Porty COM:** FTDX101D, podobnie jak FT-710, pokazuje w Windows **dwa** porty (Enhanced i Standard). W programie wybierz **Enhanced** (do potwierdzenia, które z dwóch ma numer niższy — zależy od komputera; sprawdź w Menedżerze urządzeń).
- **Bity stopu:** program używa **1**. Pozycji bitów stopu w menu FTDX101D nie ma.
- **Widmo:** FTDX101D **nie** wysyła danych widma przez USB — rozdział 12.3.
- **VC-Tune:** jeśli masz zainstalowany moduł VC-Tune, w programie ⚙ Ustawienia → Radio ustawisz VC TUNE MAIN / SUB (komenda VT — eksperymentalne, do potwierdzenia).

### 5.3 Icom IC-7300

Menu: **MENU → SET → Connectors**. Wszystkie pozycje i wartości z Full Manual IC-7300 (rozdział „Connectors”).

| Gdzie | Pozycja | Ustaw | Po co |
|---|---|---|---|
| MENU → SET → Connectors → **CI-V** | **CI-V Address** | **94h** (domyślnie) | Zgodny z polem „Adres CI-V” w programie (Ustawienia → Radio). |
| MENU → SET → Connectors → CI-V | **CI-V Transceive** | **ON** (domyślnie) (do potwierdzenia, czy program działa też przy OFF) | Radio samo wysyła zmiany (pokrętło) — program widzi je od razu. |
| MENU → SET → Connectors → CI-V | **CI-V USB Port** | **Unlink from [REMOTE]** (domyślnie) | Porty [USB] i [REMOTE] pracują niezależnie. **Wymagane dla widma w programie**; przy „Link to [REMOTE]” program pokaże ostrzeżenie. |
| MENU → SET → Connectors → CI-V | **CI-V USB Baud Rate** | **115200** | Ma być taka sama prędkość jak w programie. Pozycja działa tylko przy „Unlink from [REMOTE]”. (Z instrukcji dostępne: 4800 / 9600 / 19200 / 38400 / 57600 / 115200 / Auto.) |
| MENU → SET → Connectors → CI-V | **CI-V USB Echo Back** | **OFF** (domyślnie) (do potwierdzenia, czy program działa przy ON) | Odbicie poleceń z powrotem do komputera. Program ma w każdym przypadku działać normalnie — sprawdź i napisz w ankiecie. |
| MENU → SET → Connectors | **USB SEND** | **OFF** (domyślnie) | Program kluczuje nadajnik komendą CI-V, nie liniami DTR/RTS. |
| MENU → SET → Connectors | **USB Keying (CW)** i **USB Keying (RTTY)** | **OFF** (domyślnie) | Jak wyżej — nie kluczuj z linii RTS/DTR. |
| MENU → SET → Connectors | **USB Serial Function** | **CI-V** (domyślnie) | Port [USB] ma wysyłać CI-V, nie zdekodowane RTTY. |
| MENU → SET → Connectors | **USB MOD Level** | 50% (domyślnie), potem dobierz | Poziom modulacji z komputera przez USB (patrz ALC). |
| MENU → SET → Connectors | **DATA MOD** | **USB** albo MIC,USB (do potwierdzenia — moduły FT8/PSK31/SSTV ustawiają to same przy włączeniu) | Źródło modulacji, gdy tryb DATA (USB-D) jest włączony. |
| MENU → SET → Connectors | **DATA OFF MOD** | **MIC,USB** (do potwierdzenia dla mikrofonu komputera w SSB) | Źródło modulacji w SSB zwykłej. USB = komputer; MIC,USB = mikrofon radia i komputer razem. |
| MENU → SET → Function | **Time-Out Timer (CI-V)** | zalecane np. 3 / 5 min | Sprzętowy limit nadawania (OFF / 3 / 5 / 10 / 20 / 30 min) dla nadawania wywołanego komendą CI-V (czyli z programu); niezależny od programu. |

- **Port COM:** IC-7300 pokazuje w Windows **jeden** port „Silicon Labs CP210x USB to UART Bridge” (COMx). Prędkość w programie **115200**, 1 bit stopu.
- **CI-V Baud Rate** (pozycja bez „USB”) dotyczy gniazda [REMOTE], nie USB — dla pracy po USB istotne jest „CI-V USB Baud Rate”.
- Komenda 27 (widmo) działa tylko po USB przy „Unlink from [REMOTE]” i 115200.

---

## 6. Sterowniki i połączenie CAT

### 6.1 Sterownik USB radia (CP210x)

Radia Yaesu i IC-7300 / IC-7610 mają w środku mostek **Silicon Labs CP210x** (USB ↔ UART), a wszystkie oprócz FT-891 także kartę dźwiękową „USB Audio CODEC”. Dźwięk (UAC) działa bez sterownika, ale **porty COM wymagają sterownika CP210x**:

- Radia Yaesu: z witryny Yaesu (sekcja pobierania danego radia) — „Virtual COM Port Driver”.
- Radia Icom: z witryny Icom (Downloads → Twoje radio → sterownik USB).
- Zainstaluj sterownik **przy odłączonym USB** (instrukcja producenta), potem podłącz radio i włącz je.
- Sprawdzenie: Menedżer urządzeń Windows → **Porty (COM i LPT)**. Yaesu: „Silicon Labs Dual CP210x USB to UART Bridge: **Enhanced** COM Port” i „…: **Standard** COM Port”. IC-7300: „Silicon Labs CP210x USB to UART Bridge”. Żółty wykrzyknik = brak / zły sterownik.
- Nie zmieniaj ręcznie prędkości w Menedżerze urządzeń — program ustawia ją sam przy łączeniu.

### 6.2 Połączenie CAT w programie

⚙ Ustawienia → **CAT**: wybierz port (*Enhanced COM Port* dla Yaesu, port CI-V dla Icoma) albo zostaw automatyczny, prędkość i bity stopu z tabeli poniżej, zaznacz **łącz automatycznie przy starcie** → **Połącz CAT**. Strzałka **↻** odświeża listę portów, a **Rozłącz** zwalnia port dla innego programu. Ten sam przycisk **Połącz CAT** jest też w nagłówku okna, gdy radio nie jest połączone.

| Radio | Prędkość | Bity stopu | Port |
|---|---|---|---|
| FT-710 | 38400 | 2 | Enhanced COM Port |
| FTDX101D | 38400 | 1 | Enhanced COM Port, RTS włączone |
| FTDX10, FTDX3000 | 38400 | 1 | Enhanced COM Port; w radiu CAT RTS = ENABLE |
| FT-891 | 38400 (menu 05-06) | 1 | Enhanced COM Port; w radiu 05-08 CAT RTS = ENABLE |
| IC-7300, IC-7610 | 115200 | 1 | CP210x |
| IC-7300MK2 | 115200 (w radiu nie ustawia się) | 1 | port CI-V radia (USB A) |
| Inne radio (Hamlib) | wg modelu | — | port i prędkość wpisujesz w Ustawienia → Radio (4.6) |

Po połączeniu program **zapisuje kopię ustawień radia** (z datą) — przy każdym uruchomieniu (rozdział 21). Program wysyła do radia wyłącznie polecenia z oficjalnych instrukcji danego radia (biała lista). Linia DTR jest zawsze wyłączona.

**Ustaw zegar radia** — przycisk w tej samej karcie (widoczny, gdy radio na to pozwala) przepisuje do radia dokładną godzinę z komputera.

**Nie działa? Sprawdź:** (1) radio jest włączone, kabel USB wpięty; (2) ↻ i właściwy port: Yaesu = **Enhanced**, nie Standard; (3) prędkość w radiu taka sama jak w programie; (4) port nie jest zajęty przez WSJT-X, logger, OmniRig albo wfview — zamknij je; (5) wybrane jest właściwe radio (⚙ → Radio); (6) Yaesu inne niż FT-710: CAT RTS według tabeli. Dalej: rozdział 28.

![Ustawienia — CAT](zrzuty/pl-ust-cat.png)

### 6.3 Serwer CAT – sTRXdr razem z JTDX, WSJT-X, Log4OM (3.2)

Port COM radia może mieć otwarty tylko jeden program. Serwer CAT pozwala pracować w JTDX, WSJT-X, Log4OM i innych programach **razem z sTRXdr**: one sterują radiem przez sTRXdr, a sTRXdr dalej pokazuje widmo i wodospad.

1. sTRXdr: ⚙ Ustawienia → **CAT** → na dole **Włącz serwer CAT** (port 4532). Pod spodem pojawi się „Działa: 127.0.0.1:4532”.
2. Nadawanie z innego programu: ⚙ Ustawienia → **Nadawanie** → nadawanie włączone (te same zabezpieczenia co w sTRXdr: limit czasu, ochrona SWR).
3. W drugim programie (np. JTDX / WSJT-X → Settings → Radio): **Rig: Hamlib NET rigctl**, **Network Server: 127.0.0.1:4532**, **PTT Method: CAT**, Split: *Fake It* albo *Rig*. Kliknij **Test CAT**, potem **Test PTT**.
4. Log4OM v2: Ustawienia CAT → **Hamlib**, radio *Hamlib NET rigctl*, adres 127.0.0.1, port 4532.

Kilka programów może być połączonych naraz (np. JTDX i Log4OM). Serwer przekazuje tylko częstotliwość, emisję, split i PTT – innych ustawień radia nie zmienia. Dźwięk do FT8 drugi program bierze z karty dźwiękowej radia jak dotąd (USB Audio CODEC). Serwer działa tylko na tym komputerze (127.0.0.1). Jeśli pojawi się „Nie mogę otworzyć portu”, port zajmuje inny program (np. rigctld) – zamknij go albo wpisz inny port w obu programach.

**Nie działa? Sprawdź:** pod włącznikiem ma być napis „Działa”; sTRXdr musi być uruchomiony i połączony z radiem; w drugim programie wybierz **Hamlib NET rigctl**, a nie swoje radio, i nie podawaj tam portu COM; Test PTT nie nadaje — włącz zgodę w ⚙ → Nadawanie.

**IC-7300 i inne programy po zamknięciu sTRXdr (3.6):** przy zamykaniu sTRXdr wyłącza wysyłanie widma w radiu, więc JTDX i podobne programy mogą od razu połączyć się z portem radia. W starszych wersjach JTDX potrafił wtedy zgłosić błąd Hamlib; pomagało wyłączenie i włączenie radia.

#### Ham Radio Deluxe (HRD) Logbook (od wersji 3.7.2)

HRD Logbook nie łączy się z radiem sam — pyta o nie program HRD Rig Control. sTRXdr może odpowiadać zamiast Rig Control, więc logujesz w HRD, a widmo i wodospad masz dalej w sTRXdr. Nie potrzebujesz wirtualnych portów COM. Domyślnie wyłączone.

1. Zamknij **HRD Rig Control** (sTRXdr go zastępuje; dwa programy nie mogą używać jednego portu).
2. sTRXdr: połącz radio, potem ⚙ Ustawienia → **CAT** → na dole **Ham Radio Deluxe Logbook** → zaznacz **Włącz port dla HRD Logbook**. Pod spodem pojawi się „Działa: 127.0.0.1:7809”.
3. Uruchom **HRD Logbook**. Powinien połączyć się sam. Jeśli nie: w ustawieniach okienka radia (Radio pane), zakładka **Connection**, wpisz Address `localhost`, Port `7809` i zaznacz **Automatically connect**.

**Co działa:** HRD Logbook pokazuje częstotliwość obu VFO i emisję radia, a klik w spot w jego oknie DX Cluster przestraja radio i ustawia emisję. **Czego nie ma:** nadawania, strojenia anteny ani innych przycisków — HRD przez ten port nie włączy nadawania. Działa z HRD w wersji 5 i 6, tylko na tym samym komputerze.

**Nie działa? Sprawdź:** (1) „Nie mogę otworzyć portu 7809” — HRD Rig Control jest wciąż włączony, zamknij go i zaznacz włącznik jeszcze raz; (2) „połączone programy: 0” — sprawdź w HRD Logbook adres i port z punktu 3; (3) częstotliwość 0 albo HRD wygląda na niepołączony — sTRXdr nie jest połączony z radiem. Od wersji 3.7.5 łączy je sam, gdy Logbook się zgłosi; jeśli to się nie uda, kliknij **Połącz CAT** u góry i przeczytaj komunikat; żeby łączył się sam, zaznacz **Łącz automatycznie przy starcie** w ⚙ → CAT; (4) brakuje czegoś innego — wyślij dziennik (⚙ → Diagnostyka), są w nim pytania HRD, których sTRXdr jeszcze nie zna.

### 6.4 Rotor antenowy (rotctld)

sTRXdr steruje rotorem przez **rotctld**, program z pakietu Hamlib, który zna większość sterowników rotorów. Domyślnie wyłączone.

1. Uruchom rotctld dla swojego sterownika, np. dla zgodnego z Yaesu GS-232B na porcie COM5: `rotctld -m 603 -r COM5 -s 9600`. Listę modeli pokazuje `rotctl -l`. Na próbę bez rotora: `rotctld -m 1` (udawany rotor).
2. sTRXdr: ⚙ Ustawienia → **CAT** → na dole **Rotor antenowy**: wpisz adres (domyślnie 127.0.0.1:4533) i **granice obrotu** swojego rotora (np. 0–360, 0–450 albo -180–180), potem zaznacz włącznik. Pod spodem pojawi się „Połączony” i kierunek anteny.
3. W dolnym pasku, za „QRZ”, pojawi się rotor: obecny kierunek, pole na stopnie z przyciskiem **Obróć** i **STOP**.
4. Wpisz znak do logu albo kliknij stację w Clusterze: pojawią się przyciski **SP** (krótka droga) i **LP** (długa droga). Znak „~” oznacza, że kierunek jest do środka kraju, bo lokator stacji nie jest znany. Potrzebny jest Twój lokator w Ustawienia → Stacja.
5. **Tarcza z mapą:** kliknij podkreślony kierunek anteny w dolnym pasku. Otworzy się mapa świata ze środkiem u Ciebie, więc kierunek na mapie to kierunek anteny, a brzeg koła to 20 000 km. Pomarańczowa strzałka = antena, pomarańczowa przerywana = cel obrotu, niebieska linia i punkt = korespondent (kropkowana = długa droga), czerwone pole = poza granicami rotora. **Klik w mapę od razu obraca antenę w tym kierunku.** Okno przesuniesz za nagłówek.

**Zabezpieczenia:** antena rusza tylko po kliknięciu i tylko w ustawionych granicach. Przy nadawaniu program nie obraca, a PTT w trakcie obrotu zatrzymuje rotor. Rotor, który przez 30 s stoi przed celem, jest zatrzymywany. Gdy zerwie się połączenie, program ostrzega – wtedy zatrzymaj antenę sterownikiem. Przez internet, z drugiego komputera, obrót działa tylko przy zgodzie na zdalne nadawanie. **Włączając ją, pamiętaj, że antena musi być nadzorowana:** upewnij się, że nikogo nie ma przy maszcie i że w razie awarii ktoś może zatrzymać rotor na miejscu. Wersja na telefon nie ma obsługi rotora. Pierwszą próbę rób, widząc antenę.

**Nie działa? Sprawdź:** nie ma połączenia — najpierw musi działać `rotctld`, a adres i port muszą być takie same w obu miejscach; przycisk nie obraca — kierunek jest poza granicami, trwa nadawanie albo zerwało się połączenie; brak **SP / LP** — wpisz swój lokator.

---

## 7. Dźwięk (audio z radia i do radia)

![Ustawienia — Audio](zrzuty/pl-ust-aud.png)

- **Odbiór:** ⚙ Ustawienia → **Audio** → wejście **Mikrofon (USB Audio CODEC)** — to dźwięk z radia. Wyjście: głośniki lub słuchawki. W panelu AUDIO → **Start**. Poziom odbioru na USB ustawia radio: FT-710 — **USB OUT LEVEL** (RADIO SETTING → MODE SSB); FTDX101D i IC-7300: menu dla poziomu wyjścia danych/audio USB (FTDX101D: SSB OUT LEVEL / DATA OUT LEVEL w menu radia; IC-7300: „ACC/USB IF Output Level” w MENU → SET → Connectors) — do potwierdzenia, który poziom zmienia dźwięk słyszany w programie. Wskaźnik IN w programie powinien pokazywać ok. −30…−10 dBFS.
- **Nadawanie:** *Mikrofon PC* i **Wyjście do radia** = **Głośniki (USB Audio CODEC)** (rozdział 16). Pole „Wyjście do radia” jest widoczne **w obu kartach: Audio i Nadawanie** (to to samo ustawienie). Gdy wskażesz tam monitor, głośniki komputera albo słuchawki, radio **nadaje bez mocy (0 W)** — program ostrzeże i nie pozwoli nadawać FT8 / PSK31 na złą kartę (28.2).
- Nie wybieraj jako mikrofonu PC pozycji *Mikrofon (USB Audio CODEC)* — to odbiór z radia, nie Twój głos.
- Windows: *Ustawienia → System → Dźwięk* — wyłącz „ulepszenia” i udostępnianie wyłączne, jeśli dźwięk się zacina; nie ustawiaj radia jako urządzenia domyślnego (dźwięk systemu poszedłby w eter przy nadawaniu).
- **Emisje cyfrowe (FT8, PSK31, SSTV) — karta dźwiękowa radia (USB Audio CODEC):** Windows: *Panel sterowania → Dźwięk*, dla wejścia i wyjścia karty radia: *Właściwości → Ulepszenia* — **wyłącz wszystkie ulepszenia dźwięku**; *Zaawansowane* — **16 bitów, 48000 Hz**; zakładka **Komunikacja** — **„Nic nie rób”**. W programie jako wyjście nadawania wybierz **wprost urządzenie karty radia**, nie pozycję „Komunikacja – …”. Linux: wyłącz efekty PulseAudio/PipeWire dla karty radia (np. EasyEffects, redukcja szumów, echo-cancel) i ustaw 48000 Hz bez przepróbkowania (PipeWire: `default.clock.rate = 48000`). macOS: *Audio MIDI Setup* → USB Audio CODEC (wejście i wyjście) **48000 Hz**, 16 bit. Ulepszenia i przepróbkowanie zniekształcają sygnał cyfrowy (np. PSK31 odbierany jako „śmieci”). Ta sama informacja jest w instalatorze.
- **Wycisz przy nadawaniu** i start odbioru przy uruchomieniu — w tej samej karcie.

**Nie działa? Sprawdź:** cisza w odbiorze — kliknij **Włącz audio** w nagłówku albo **▶ Start odbioru** w zakładce AUDIO; sprawdź, czy nie jest wciśnięte **Wycisz**, czy wejście to karta radia, a wyjście Twoje głośniki; pasek **WE** się nie rusza — podnieś w radiu poziom wyjścia USB i sprawdź zgodę na mikrofon w Windows (16.1); **WE** się rusza, a nic nie słychać — zmień wyjście i głośność.

---

## 8. Okno główne — przegląd

![Okno główne](zrzuty/pl-glowne.png)

Od góry:
1. **Nagłówek** — nazwa i model radia, stan widma, **CAT**, **DX**, **AUDIO**, 📱 liczba połączonych telefonów, włączony moduł (np. FT8), zegar UTC i lokalny, **Włącz audio**, RADIO, **lista języków** (dziewięć), Ciemny/Jasny, Twój znak, ⚙ Ustawienia, **?** pomoc ze skrótami, Zakończ. Gdy CAT nie jest połączony, obok jest przycisk **Połącz CAT**, a przy dwóch i więcej profilach także lista radiostacji (4.3).
2. **Górny pas radia** — VFO-A, VFO-B, S-metr z miernikami, emisja/filtr/krok i FINE/STD/FAST, odbiornik radia, nadajnik.
3. **Widmo i wodospad** z paskiem sterowania widmem.
4. **Panel boczny** (z prawej) — zakładki DX, PSKR, AUDIO, TX, EMISJE (CW, FT8, FT4, PSK31, RTTY, SSTV, Winlink, FM 10 m), QMB, LOG.
5. **Log** (na dole, zawsze widoczny) i **dolny pasek** z głośnością, czarną skrzynką, keyerem, ATU, TUNE i PTT.

![Górny pas radia](zrzuty/pl-gora.png)

**Rozmiar elementów:** ⚙ Ustawienia → Wygląd → **Skala interfejsu** (powiększa/zmniejsza wszystko — czcionki, przyciski) i **Szerokość panelu bocznego**. Szerokość panelu zmienisz też, przeciągając pionową linię między widmem a panelem; proporcję widmo/wodospad — przeciągając poziomą linię między nimi. Wszystko zapisuje się na stałe. Na ekranach mniejszych niż Full HD (np. laptop 1366×768) program sam równo się pomniejsza, tak żeby wszystko zmieściło się w oknie w takim samym układzie jak na dużym ekranie; **Skala interfejsu** działa dalej jako ręczna poprawka (100% = samo dopasowanie). Okna wyskakujące (Ustawienia, regulacje 3D, czarna skrzynka i inne) przesuniesz, łapiąc za górny pasek; okno Ustawień powiększysz, ciągnąc prawy dolny róg — program pamięta jego rozmiar i miejsce.

---

## 9. VFO-A, VFO-B, pasma i strojenie

- **VFO-A** (pomarańczowy) i **VFO-B** (niebieski) — pod każdym osobne **przyciski pasm** 160…6 m i **11 m**. Podświetlone jest pasmo, na którym jest dane VFO. Kliknięcie pasma pod VFO-B stroi VFO-B. **Kolorowe kreski na przyciskach pasm** (3.6) pokazują propagację z Twojego lokatora: **zielona** – bardzo dobra, **jasnozielona** – dobra, **żółta** – umiarkowana, **czerwona** – słaba. To ocena jak na stronie Super Cluster SQ9TN: SFI i Kp z NOAA oraz dzień albo noc u Ciebie. Zgłoszenia stacji jej nie zmieniają; w podpowiedzi jest liczba zgłoszeń na fonii z okolicy 1500 km z ostatnich 30 minut. 6 m nie ma oceny, bo tam SFI i Kp nie wystarczą. 11 m ma ocenę pasma 10 m. Najedź na pasmo i chwilę poczekaj, a zobaczysz szczegóły. Bez lokatora (Ustawienia → Stacja) albo bez danych kreski nie ma. To podpowiedź, nie gwarancja. Wybrane pasmo ma wtedy samo podświetlenie. Kreski wyłączysz w ⚙ Ustawienia → Wygląd → **Propagacja na przyciskach pasm**; wtedy pod wybranym pasmem wraca pomarańczowy pasek.
- **11 m** — przełącza VFO-A na 27,555 MHz (pasmo nie jest w radiu fabrycznie, więc program ustawia częstotliwość bezpośrednio). Program **nie blokuje nadawania** na 11 m. Jeśli radio odmówi nadawania (TX poza jego pasmami), pojawi się komunikat „Radio nie nadaje na tej częstotliwości (TX odmówiony przez radio)”. Przestrzegaj przepisów swojego kraju.
- **CB ▾** (pod pasmami VFO-A) — lista **40 kanałów CB** i sąsiednich zakresów; **★ zakres podstawowy CB** jest podpisany i w ramce. Lista kończy się przed 28,000 MHz, żeby nie wchodzić w pasmo 10 m. Wybierz **Zera – Polska** (kanał 19 = 27,180 MHz) albo **Piątki – świat** (kanał 19 = 27,185 MHz); program zapamięta wybór. Kliknięcie kanału stroi VFO-A, emisji (AM/FM/SSB) nie zmienia. Zakresy są opisane częstotliwością, bo litery A, B, C… oznaczają co innego w różnych radiach CB. Przestrzegaj przepisów swojego kraju.
- Pod VFO-A: **IPO / AMP1 / AMP2** (przedwzmacniacz) i **ATT** (WYŁ / 6 / 12 / 18 dB; IC-7300: WYŁ / 20 dB; FT-891: WYŁ / WŁ).
- Pod VFO-B: **A⇄B** (zamiana), **A→B** (kopiowanie), **SPLIT** (nadawanie na VFO-B).
- **Strojenie myszą:** kółko nad widmem, wodospadem lub cyfrą VFO; przeciągnięcie cyfr VFO w poziomie stroi z **bezwładnością** (szybki ruch = dalej, potem płynne hamowanie). Nad VFO-A z klawiszem **Shift** kółko zmienia 10 kroków naraz, z **Ctrl** 100 kroków.
- **Strojenie po cyfrze** (od 3.6): kliknij cyfrę częstotliwości VFO-A albo VFO-B. Cyfra miga, a kółko myszy i strzałki ↑ ↓ zmieniają właśnie ją (np. setki kHz); ← → przechodzą na sąsiednią cyfrę. Program nie wyjdzie poza zakres radia. Koniec: Esc, klik obok, drugi klik w tę cyfrę albo 15 sekund bez ruchu.
- **Klik w widmo/wodospad** stroi na klikniętą stację (w SSB na środek filtra).
- **Pomocnik Split / pile-up:** **Ctrl+klik** (lub Alt+klik) w widmo/wodospad tam, gdzie DX słucha / odpowiada stacja → program ustawia **VFO-B** na tę częstotliwość i włącza **SPLIT**, VFO-A zostaje na częstotliwości DX-a. Niebieska linia **„B”** pokazuje na widmie, gdzie nadajesz.
- **Nie działa? Sprawdź:** częstotliwość się nie zmienia — **CAT** w nagłówku musi być zielony; radio ma włączoną blokadę pokrętła (LOCK) albo właśnie nadaje; przycisk pasma jest wyszarzony — radio nie zna tego pasma (Hamlib); dziwnie duże skoki — sprawdź **Krok**.

---

## 10. S-metr i mierniki

- **Wskazówka** — czytelna, porusza się płynnie (szybko w górę, wolniej w dół, jak w klasycznym mierniku), tak samo w oknie programu, w panelu zdalnym i w telefonie; odczyt S-metra przychodzi co 100 ms. Skala: 1, 3, 5, 7, 9, +10, +20, +60 dB. Odczyt (np. S7 albo S9+20 dB) w lewym górnym rogu.
- **Pasek** pod wskazówką z **kropką**, która zostaje na najwyższym wychyleniu przez ok. 2 s i powoli opada.
- **PO / SWR / ALC / COMP** pod spodem — paski z opisem minimum i maksimum (PO 0–100 W, SWR 1–3+, ALC 0–MAX, COMP 0–30 dB). Działają przy nadawaniu.

**Wygląd S-metra:** kliknij prawą połowę tarczy — następny styl, lewą — poprzedni; nazwa i numer pokazują się na chwilę. Do wyboru jest 20 stylów. Od wersji 3.3 doszło 10 ze szklaną szybką: Fortepian, Żarówka, Błękit hi-fi, Magiczne oko, Nixie, Lotniczy, Bulaj, Karbon, Szklana rurka i Porcelana (numery 11–20). Od 1 grudnia do 15 stycznia same dochodzą cztery świąteczne: Choinka, Bałwan, Sanie Mikołaja i Sylwester (21–24); potem znikają. Przy pierwszym uruchomieniu w tym czasie program sam włącza Choinkę, a od 28 grudnia Sylwestra; zmienisz je kliknięciem, a po świętach wraca poprzedni styl. Styl działa też w osobnym oknie S-metra (12.7).

Skala S-metra jest przybliżona (odczyt RM z radia: S9 ≈ 130, S9+60 ≈ 255). Porównaj z radiem — szczegóły w rozdziale 24.

**Nie działa? Sprawdź:** wskazówka stoi — brak połączenia CAT; mierniki PO / SWR / ALC stoją — działają tylko przy nadawaniu, a w profilu Hamlib tylko w radiach, które je podają; pusty pasek SWR z liczbą „1.0” jest prawidłowy (dobra antena).

---

## 11. Emisja, filtr, odbiornik i nadajnik radia

- **Emisja:** LSB, USB, CW, AM, FM, DATA, RTTY. **Filtr:** szerokość pasma odbiornika radia. **Krok:** 10, 50, 100, 500 Hz, 1 kHz, 5 kHz (krok kółka myszy i strzałek; 5 kHz pasuje do kanałów CB na 11 m; kliknięcie w widmo też zaokrągla do tego kroku). Bezpośrednio pod krokiem: **FINE / STD / FAST** (szybkość pokrętła radia).
- **Odbiornik (radio)** — tylko funkcje radia przez CAT: **AGC** (AUTO / FAST / MID / SLOW / WYŁ), **NB** z poziomem, **DNR** (redukcja szumu radia) z poziomem, **DNF** (automatyczny notch radia), **NAR** (wąski filtr). Od 3.2.0 kolejność wierszy: AGC, NB | DNR, **AF**, **RF/SQL**, na dole DNF | NAR — przyciski, suwaki i wartości w równych kolumnach. **AF** to głośność radia (AF GAIN): przycisk **AF** wycisza odbiornik (głośność 0, świeci jak włączony NB), ponowne kliknięcie przywraca poprzednią głośność; w FTDX101D dwa suwaki obok siebie: **AF M** (MAIN) i **AF S** (SUB), niezależne od przycisku MAIN/SUB. **RF/SQL** to jeden suwak dla gałki RF/SQL radia: idzie za tym, czym kręcisz w radiu (RF Gain albo SQL — zależnie od ustawienia gałki w menu radia), i ustawia to samo. **Auto RF Gain:** kliknięcie przycisku **RF/SQL** na wolnej częstotliwości (słychać sam szum) skręca RF Gain, aż S-metr w spoczynku zacznie rosnąć — trwa to do ok. 20 s, przycisk pokazuje **AUTO…**, potem świeci **AUTO**. Ponowne kliknięcie przywraca poprzednie ustawienie. Ruszenie gałki RF w radiu wyłącza AUTO i zostawia Twoją wartość; zmiana pasma, emisja cyfrowa, moduł emisji i sweep wyłączają je i przywracają poprzednią. Działa w SSB, CW i AM, na odbiorniku MAIN, z SQL ustawionym na 0. S-metr nie pokazuje wtedy sygnałów słabszych niż ustawiony próg. Przy każdym suwaku widać wartość (%, poziom lub dB). Kręcenie pokrętłem w radiu przesuwa suwak (z opóźnieniem do ok. 2 s), suwak ustawia radio. Głośność nie trafia do kopii ustawień radia ani przywracania po FT8/CW. Suwak pojawia się, gdy radio poda głośność przez CAT (Yaesu, Icom, Hamlib). Obok szerokości filtra są jeszcze **SHIFT** (przesunięcie środka filtra, −1200…+1200 Hz; nie ma go w Icomach) i przycisk **Tłumacz** (tłumacz mowy, 13.6).
- **Odbiornik SUB (FTDX101D, IC-7610)** — obok napisu **VFO-A** jest przełącznik **MAIN | SUB**. Po kliknięciu **SUB** te same przyciski (IPO/AMP, ATT, AGC, NB, DNR, emisja, szerokość, SHIFT, RF/SQL, S-metr) sterują odbiornikiem SUB — jak przycisk MAIN/SUB w radiu. Wtedy przycisk SUB świeci na niebiesko, nad panelem jest napis **„Odbiornik (radio) · SUB”**, a IPO i ATT mają niebieską ramkę. W FTDX101D głośność AF ma osobne suwaki MAIN i SUB; w IC-7610 jeden suwak AF steruje wybranym odbiornikiem. VFO nadawania się nie zmienia, widmo jest zawsze z MAIN. W IC-7610 przy SUB przesunięcie przemiennika FM jest niedostępne (tylko MAIN).
- **Nadajnik:** **Moc** (W) oraz suwaki **MIC GAIN**, **PROC LEVEL** i **AMC LEVEL** (0–100, jak w radiu). ATU i TUNE są na dolnym pasku.

Filtry programu (NR AI, BPF, ANF…) są w zakładce **AUDIO** — nie dublują się z funkcjami radia. **Dostępność pozycji zależy od radia** (np. brak SHIFT, CONTOUR, APF, NAR i FAST/FINE w radiach Icom) — tabela w rozdziale 23.

**Nie działa? Sprawdź:** przycisku nie ma albo jest szary — Twoje radio nie ma tej funkcji albo nie steruje się nią przez CAT (rozdział 23); zmiana wraca sama — włączony jest moduł emisji cyfrowej, który ustawia radio po swojemu; w FTDX101D i IC-7610 sprawdź, czy sterujesz właściwym odbiornikiem (MAIN / SUB).

---

## 12. Widmo i wodospad

Źródło widma wybierasz w ⚙ Ustawienia → **Radio → Widmo i wodospad**:

| Źródło | Co to jest | Dla kogo |
|---|---|---|
| **Wbudowane w radiu** | widmo z samego radia | FT-710 (układ FT4222, USB) oraz IC-7300, IC-7300MK2 i IC-7610 (CI-V, komenda 27) |
| **Płytka na gnieździe ACC** | widmo z samego radia przez małą płytkę ESP32 / STM32 / RP2040 na USB (12.8) | FTDX10, FTDX101D |
| **Zewnętrzny SDR (rtl_tcp)** | odbiornik SDR podłączony do komputera; potrzebny serwer uruchamia sam program (12.3) | każde radio |
| **Sweep S-metrem** | program przestraja radio po kolei i czyta S-metr | każde radio; działa zawsze, ale **przerywa odsłuch na czas przebiegu** |
| **Bez widma** | wyłączone | każde radio |

### 12.1 FT-710

W radiu: SCU-LAN10 = ON, restart radia, USB (rozdział 5.1). W komputerze: biblioteki FTDI (rozdział 3.3). Widmo po USB wymaga firmware co najmniej MAIN 01-11, DISPLAY 01-08, DSP 01-01, SDR 01-04. Jeśli program pisze „nie widzę FT4222”: SCU-LAN10 = ON, restart radia, przepięcie USB, zamknij wfview / 710 Console; żółty wykrzyknik przy FT4222 w Menedżerze urządzeń → sterownik D2XX.

### 12.2 IC-7300, IC-7300MK2 i IC-7610 (CI-V)

W radiu IC-7300 i IC-7610: **CI-V USB Port = Unlink from [REMOTE]** i **CI-V USB Baud Rate = 115200** (rozdział 5.3); w IC-7300MK2 prędkości się nie ustawia. W programie: CAT 115200, wybrane Twoje radio, źródło widma „Wbudowane w radiu”. **SPAN i CENTER / FIX** ustawisz na radiu albo przyciskami nad widmem. Radio wysyła obraz przez USB ok. 4 razy na sekundę, więc widmo zmienia się wolniej niż na ekranie radia — to normalne.

**Nie działa? Sprawdź:** widma nie ma — (1) prędkość 115200 w radiu **i** w programie; (2) „Unlink from [REMOTE]”; (3) właściwy model w ⚙ → Radio; (4) nie działa jednocześnie wfview; (5) wyłącz i włącz radio, potem **Połącz CAT**.

### 12.3 FTDX101D — brak widma po USB

FTDX101D **nie wysyła danych widma przez USB ani CAT**. Podaje je tylko na gnieździe ACC — do odebrania potrzebna jest mała płytka (rozdział 12.8). Bez niej masz dwie drogi:

**A. Zewnętrzny SDR** — prawdziwe widmo i wodospad, **krok po kroku:**

1. **Sprzęt.** Odbiornik SDR z USB: najprościej **RTL-SDR Blog V4** (odbiera KF bez przystawki) albo V3 (poniżej 24 MHz wymaga trybu *direct sampling Q*), albo **SDRplay RSP1B** (z serwerem rsp_tcp). Potrzebny kabel USB, kabel antenowy do gniazda SDR i przejściówki (RCA ↔ SMA / BNC).
2. **Skąd bierzesz sygnał z FTDX101D** (gniazda RCA z tyłu radia, Operation Manual s. 13):
   - **RX OUT (MAIN)** / **RX OUT (SUB)** — sygnał w.cz. z anteny dla zewnętrznego odbiornika („RF”);
   - **IF OUT (MAIN)** **9,005 MHz** / **IF OUT (SUB)** **8,900 MHz** — pierwsza p.cz., wg instrukcji **bez filtra roofing** (szerokie pasmo).
   **Poziomy i impedancje tych wyjść nie są podane w instrukcji — do potwierdzenia.** Zacznij od najmniejszego wzmocnienia SDR, sprawdź, czy nie przesterowuje, w razie potrzeby dołóż tłumik. Nie podłączaj niczego do SDR z gniazda anteny radia bez ochrony przed nadawaniem. SDR podłączony do RX OUT nie może dostać mocy z nadajnika.
3. **Sterownik SDR** (Windows) — najprościej: w ⚙ Ustawienia → Radio wybierz **Model SDR** z listy, a program pokaże instrukcję dokładnie dla niego. W skrócie:
   - RTL-SDR: zainstaluj sterownik **WinUSB** programem **Zadig** (jest dołączony; przy złym sterowniku program sam pokaże kreator): Options → List All Devices → „Bulk-In, Interface (Interface 0)” → WinUSB → Replace Driver. Nie wybieraj innych urządzeń.
   - SDRplay RSP: zainstaluj **SDRplay API 3.15** ze strony producenta; Zadig nie jest potrzebny.
4. **Serwera nie uruchamiasz sam.** sTRXdr ma go w zestawie i włącza go po wybraniu źródła SDR; gdy coś pójdzie źle, pisze co i ponawia próbę co 10 s. Zamknij tylko inne programy, które używają odbiornika (SDR#, SDR++, HDSDR, SDRuno).
5. **W programie:** ⚙ Ustawienia → Radio → Widmo → **Zewnętrzny SDR (rtl_tcp)** i ustaw:
   - **Zewnętrzny serwer rtl_tcp** i **Serwer rtl_tcp** (`127.0.0.1`, port `1234`) — zostaw bez zmian; zaznacz i wpisz adres tylko wtedy, gdy chcesz użyć własnego serwera, np. na innym komputerze;
   - **Sygnał do SDR:** *w.cz. (antena / RX OUT) – SDR stroi się za VFO* (wtedy SDR sam podąża za częstotliwością radia) **albo** *wyjście IF radia* (wtedy SDR stoi na stałej p.cz., domyślnie **9 005 000 Hz** dla MAIN; dla SUB wpisz 8 900 000) — pole **Częstotliwość IF**;
   - **widmo odwrócone** — zaznacz, jeśli widmo jest odbite lustrzanie (przy p.cz. zależy od sprzętu; **do potwierdzenia na radiu**);
   - **Korekta (Hz) / ppm** — kalibracja częstotliwości SDR;
   - **Wzmocnienie (dB, 0 = auto)** — zacznij od automatu, potem ręcznie, jeśli widmo jest przesterowane;
   - **Direct sampling:** WYŁ dla V4; **Q** dla RTL-SDR V3 poniżej 24 MHz (np. przy p.cz. 9 MHz);
   - **Próbkowanie / szerokość widma:** np. 2 048 000 i 100 kHz (dostępne 20 / 50 / 100 / 200 / 500 kHz).
   → **Zapisz i zastosuj.**
6. Sprawdź: częstotliwość na widmie ma się zgadzać z częstotliwością radia, a sygnał stacji — leżeć dokładnie pod czerwonym kursorem. Jeśli jest przesunięty o stałą wartość — **Korekta (Hz)**; jeśli lustrzany — **widmo odwrócone**.

**Nie działa? Sprawdź:** **Sprawdź serwery** i **Uruchom ponownie** są pod listą modeli. „Zły sterownik” → Zadig; „nie widzę odbiornika” → wepnij go wprost w komputer, bez huba; „zajęty” → zamknij inne programy SDR; równy szum bez stacji → kabel i pole **Sygnał do SDR**; „Brak SDRplay API” → zainstaluj je i poczekaj 10 s.

![Ustawienia — Radio (FTDX101D, zewnętrzny SDR)](zrzuty/pl-ust-radio-sdr.png)

**B. Sweep S-metrem** (bez dodatkowego sprzętu):

- Wybierz w ⚙ Ustawienia → Radio → Widmo **Sweep S-metrem** i zapisz (wybór działa do końca sesji programu). Program przestraja radio w kolejnych punktach, czyta S-metr i rysuje widmo; wodospad przesuwa się płynnie (jak z SDR), rysowany z zebranych pomiarów, bez interpolacji.
- **Zakres = widoczny fragment widma** (tryb **FIX**; CENTER jest wtedy niedostępny). Powiększenie widma zawęża zakres sweepu.
- **Mierzy w krótkich przerwach:** porcja kilku punktów, potem powrót na Twoją częstotliwość i przerwa (CAT zajęty najwyżej w ok. 2/3, Twoje polecenia mają pierwszeństwo). Na czas pomiaru odsłuch jest wyciszany (także w telefonie), a radio zawsze wraca na Twoją częstotliwość.
- **Przyciski nad widmem** (tylko przy sweepie): **Stop / Start** — zatrzymanie z zamrożonym obrazem, radio zostaje na Twojej częstotliwości; **Bramka** — jak VAD: gdy na Twojej częstotliwości jest sygnał powyżej progu, sweep stoi i słuchasz; rusza po ok. 3 s ciszy; **⚙** — przesuwane okienko ustawień (pamięta położenie, także w telefonie): **Krok** (Auto = ok. 75 punktów w widoku, albo 50 Hz … 10 kHz), **Tempo** (czas pomiaru punktu 40–200 ms), **Próg bramki** (w jednostkach S), **Uśrednianie** (0 = brak … 9), **Filtr = krok** (zawężenie filtra radia do kroku na czas pomiaru; domyślnie wyłączone).
- **Kliknięcie lub dotknięcie widma** zatrzymuje sweep, zostawia zamrożony obraz i ustawia radio na wskazaną częstotliwość — od razu słuchasz stacji. Wznowienie: **Start**.
- **Zakładka SWEEP** — tylko w telefonie (strona m/ i aplikacja Android): przycisk **Start / Stop** i zakres sweepu. Sweep wykonuje program przy radiu; telefon tylko go włącza i pokazuje widmo z komputera. **Start** w zakładce włącza sweep także wtedy, gdy wybrane było inne źródło widma, i zostaje on wybrany w ustawieniach (powrót: ⚙ Ustawienia → Radio → *Widmo i wodospad*). W oknie programu na komputerze (od 3.1) zakładki SWEEP nie ma: sweep włącza się w ustawieniach, a sterują nim przyciski nad widmem.
- **Bezpieczeństwo:** sweep nigdy nie stroi podczas nadawania, CW, SWR-sweepu i modułów FT8 / PSK31 / SSTV / FM. To nie jest widmo w czasie rzeczywistym. Działa z każdym radiem.

### 12.4 Pasek sterowania widmem

Pasek nad widmem (od lewej):
- **CENTER / FIX** — tryb widma radia. CENTER: VFO na środku, obraz jedzie razem ze strojeniem; FIX: stały kawałek pasma, a kreska VFO po nim jeździ. Trybu CURSOR program nie obsługuje i przełącza radio na CENTER.
- **HOLD** (obok CENTER/FIX) — wycinek pasma stoi w miejscu, a kreska VFO jeździ po nim jak w trybie CURSOR radia; gdy dojdzie do brzegu, wycinek przeskakuje (VFO znowu na środku). Program sam ustawia w radiu span 2× szerszy (np. wybierasz 50k → radio 100k), a na ekranie programu widać wybrany span; po wyłączeniu HOLD radio wraca do poprzedniego spanu. Radio cały czas jest w CENTER (jego ekran pokazuje szerszy obraz z VFO na środku); kliknięcie FIX wyłącza HOLD. Działa z każdym źródłem widma.
- **Span** — szerokość kawałka pasma na ekranie, od 10 kHz do 1 MHz (mniej = większe stacje, więcej = większy przegląd). Działa dla FT-710 i Icomów; w FTDX101D i FTDX10 z SDR albo płytką ACC ustawia span radia. Napis **SPAN** pokazuje, ile naprawdę widać. **wycinek** (FT-710) — dowolna szerokość 50–500 kHz wpisana w pole obok.
- **− ×1 ×2 ×4 ×8 +** — powiększenie obrazu w programie; spanu w radiu nie zmienia. **×1** wraca do całości.
- **Peak** (WYŁ / 2 s / 5 s / 10 s / ∞) — ślad najwyższych sygnałów; czas mówi, jak długo stoją, zanim zaczną opadać (∞ = nie opadają). **Zeruj** zaczyna od nowa. Kolor i kształt śladu (linia / kropki): **szczyty** po prawej; prędkość opadania: ⚙ Ustawienia → Wygląd → **Opada**.
- **Uśrednianie** (WYŁ, 2, 4, 8, 16, 32) — wygładzenie wykresu.
- **Poziomy** — **AUTO**: program sam dobiera jasność. Suwaki **Poziom** (dolna granica, szum) i **Zakres** (górna granica, wysokość wykresu) przełączają na **Ręcznie**. Za dużo „śniegu” na wodospadzie → **Poziom** w prawo; słabych stacji nie widać → w lewo.
- **Wykres: linia / słupki** i **kolor** wykresu, **Paleta** wodospadu, **Wodospad** ×1 / ×2 / ×3 (prędkość). **Od wersji 3.7:** gdy radio wysyła obraz rzadko (Icom przez USB: ok. 4 razy na sekundę), wodospad opada płynnie zamiast skokami, a w ⚙ Ustawienia → Wygląd możesz włączyć **Pasmo filtra także na wodospadzie** oraz **Ostry wodospad (bez wygładzania)**: szum jest ostrzejszy i bardziej ziarnisty, najlepiej przy prędkości ×1.

Na widmie:

- **Czerwony kursor** = częstotliwość VFO; **jaśniejsze pole przy kursorze** = pasmo, którego słuchasz (USB w prawo, LSB w lewo, CW po obu stronach). Kolorowy pasek z opisem = plan pasma IARU (włącznik w ⚙ → Wygląd).
- **Kliknięcie** stroi radio. **Najechanie myszą** pokazuje częstotliwość i poziom.
- **Przytrzymanie lewego przycisku i odsunięcie myszy w bok** (3.6) = szybkie strojenie: im dalej, tym szybciej; puszczenie przycisku zatrzymuje.
- **Przesuwanie widma myszą** = strojenie razem z obrazem (włącz w ⚙ → Wygląd; zastępuje wtedy strojenie przytrzymaniem).

**Kolory znaków stacji na wykresie** (spoty z klastra; kliknięcie znaku stroi radio i wpisuje go do logu):

| Kolor znaku | Co znaczy |
|---|---|
| **bursztynowy** | zwykły spot |
| **zielony** | stacja z **kraju**, na który polujesz: z dzwonkiem 🔔 albo brakującego w logu (13.8) |
| **czerwony** | stacja ze **Twojej listy znaków** w Polowaniu (13.8); gdy pasuje i znak, i kraj, wygrywa czerwony |
| **przygaszony** | starszy spot — im starszy, tym bledszy; potem znika (wiek: zakładka DX) |
| **podświetlony** | spot, który wskazujesz myszą na liście DX |

**Nie działa? Sprawdź:** widma nie ma wcale — ⚙ → Radio → **Widmo i wodospad** (właściwe źródło) i podrozdział swojego radia (12.1–12.3, 12.8); obraz stoi — **RADIO** w nagłówku i połączenie CAT; wszystko czarne albo białe — **Poziomy → AUTO**; nie ma znaków stacji — włącz źródło w zakładce DX i sprawdź „Wiek”; kolorów jest za dużo albo za mało — zakładka DX → 🎯 Polowanie.

### 12.5 Wygląd i palety kolorów

⚙ Ustawienia → **Wygląd** pozwala dopasować kolory bez żadnych plików i bez ryzyka — wszystko można cofnąć jednym przyciskiem.

- **Tło widma i wodospadu** — wybierz paletę tła (ciemniejsze, neutralne, w stylu starego transceivera). Ciemne tło jest zalecane do pracy wieczorem, jasne — w dobrze oświetlonym pokoju.
- **Kolor akcentu** — kolor przycisków, wskaźników i podświetleń.
- **Suwak ciemny ↔ jasny + kolor bazowy** — jeden suwak ustawia jasność całego interfejsu od ciemnego do jasnego; kolor bazowy nadaje mu odcień. Zakres suwaka jest ograniczony tak, że tekst **pozostaje czytelny**. Dotyczy też tarczy S-metra.
- **Kolor czcionki** — kolor napisów w całym oknie. Kolor i kształt szczytów (Peak) ustawiasz na pasku nad widmem (12.4).
- **Wielkość VFO-A ↔ VFO-B** (3.2) — suwak proporcji wyświetlaczy częstotliwości: na środku oba mają pełną wielkość (największą), w lewo maleje VFO-B, w prawo maleje VFO-A. Domyślnie lekko w lewo — jak dotąd. Od wersji 3.6 razem z cyframi zmienia się szerokość okienek: jedno rośnie kosztem drugiego, a na środku są równe. Podwójne kliknięcie suwaka wraca do domyślnego.
- **Poświata** (na dole zakładki Wygląd, **domyślnie wyłączona**) — miękki blask wokół linii widma. **Uwaga: może obciążać procesor**, zwłaszcza na komputerze bez sprawnej karty graficznej (tam rysowanie wymaga nawet dwa razy więcej pracy). Na słabszym komputerze lepiej jej nie włączać. Gdy była włączona w starszej wersji, program raz ją wyłączy; możesz ją włączyć z powrotem.
- **Oszczędzaj procesor** (na dole zakładki Wygląd, **domyślnie włączone**) — widmo, wodospad, 3D i S-metr rysują się ok. 30 razy na sekundę, więc program mniej obciąża komputer i zużywa mniej prądu. Dźwięk, sterowanie radiem i nadawanie działają bez zmian. Wyłącz, jeśli masz mocny komputer i chcesz rysowania tak szybkiego, jak odświeża się monitor (60 razy na sekundę i więcej). Po aktualizacji ze starszej wersji opcja włącza się raz sama; potem program pamięta Twój wybór.
- **Pokaż pola logu na środku** (od wersji 3.7.5, domyślnie włączone) — wygodniejszy dolny pasek, także do zawodów, opis w 14.3.
- **Ukryj widmo i wodospad** (od wersji 3.6.1, domyślnie wyłączone) — dla radia bez widma: w miejscu widma i wodospadu układasz zakładki (np. LOG i DX obok siebie), a program pamięta układ. Widmo wraca przyciskiem **Przywróć widmo** albo po wyłączeniu tej opcji.
- **Zeruj wygląd** — przycisk przywracający **wszystkie** kolory i ustawienia wyglądu do fabrycznych (ciemny motyw, domyślne tło, akcent i Peak Hold). Nie rusza ustawień radia, audio ani logu. Gdy „popsujesz kolory” — to jest pierwszy krok (28.11).
- Język i **motyw ciemny / jasny** przełączasz w nagłówku okna; wygląd zapamiętuje się na stałe razem z ustawieniami.

**Pozostałe przełączniki karty Wygląd:**

| Opcja | Co robi |
|---|---|
| **Skala interfejsu** | powiększa albo zmniejsza wszystko (70–160%) |
| **Szerokość panelu bocznego** | miejsce dla zakładek; widmo zajmuje resztę |
| **Dymki z opisem po 2 s** | opis elementu po zatrzymaniu na nim myszy |
| **Przesuwanie widma myszą** | przeciąganie obrazu stroi radio (12.4) |
| **Opada** | jak szybko opadają szczyty Peak |
| **Pokaż pasmo filtra** / **także na wodospadzie** | jaśniejsze pole, którego słuchasz |
| **Ostry wodospad** | bez wygładzania obrazu |
| **Pokaż pola logu na środku** | pola logu razem na środku, ostatnie łączności po lewej |
| **Pokaż plan pasma IARU R1** | pasek CW / cyfrowe / fonia nad widmem |
| **Kliknięcie ustawia środek filtra (SSB)** | klik w środek stacji trafia od razu w jej głos |
| **Kliknięcie spotu ustawia też emisję** | wyłącz, gdy chcesz zmieniać samą częstotliwość; przy przejściu na inne pasmo LSB/USB i tak dopasuje się do pasma (od wersji 3.7.5) |
| **Format godziny** | 24 h albo AM/PM na ekranie; log zawsze w UTC i 24 h |
| **Propagacja na przyciskach pasm** | kolorowe kreski pod pasmami (9) |

**Nie działa? Sprawdź:** obraz się zacina — wyłącz **Poświatę**, włącz **Oszczędzaj procesor**, wyłącz 3D; okno za duże albo za małe — **Skala interfejsu** 100%; kolory nieczytelne — **Zeruj wygląd**; zniknęło widmo — wyłącz **Ukryj widmo i wodospad**.

### 12.6 Widmo 3D

Przycisk **3D** na pasku nad widmem (obok CENTER/FIX) zamienia wodospad na przestrzenny obraz pasma. **Siła sygnału = głębia**: mocne stacje stoją blisko, słabe w tle. Najlepiej wygląda na **SSB (fonia)**. Niczego nie da się tu zepsuć: ustawienia 3D zmieniają tylko obraz, a **Zeruj** przywraca wygląd domyślny.

![Widmo 3D — co jest czym](zrzuty/pl-3d.png)

| Nr | Co to jest |
|---|---|
| **1** | Przycisk **3D** — włącza i wyłącza widok. |
| **2** | **⚙ 3D** — okno Regulacje widma 3D (pojawia się po włączeniu 3D). |
| **3** | Mały wykres widma z częstotliwościami. Klik w wykres albo w obraz 3D stroi radio jak zwykle. |
| **4** | **Mocna stacja** — szeroka wstęga blisko Ciebie, zasłania to, co za nią. |
| **5** | **Słaba stacja** — węższa wstęga daleko w tle. |
| **6** | **Tafla VFO** — tu słuchasz: na **LSB** na lewo od częstotliwości, na **USB** na prawo. |
| **7** | **Siatka głębi** — ściana z tyłu i podłoga; linie idą w głąb tak samo jak wstęgi (domyślnie wyłączona). |
| **8** | **Skala S-metra** S1…S9+60 w głębi; kolorowa linia = to, co S-metr radia pokazuje teraz (domyślnie wyłączona). |
| **9** | **Znak z DX Clustera** przy swojej wstędze; klik stroi radio na częstotliwość i emisję tej stacji. Gdy wstęgi nie widać, znak stoi na samej górze. |

Najnowszy sygnał jest na górze, starszy zjeżdża w dół. Cała wstęga stacji leży na jednej głębokości, więc od razu widać, kto jest mocniejszy.

**Szybki start**

1. Ustaw pasmo z kilkoma stacjami SSB, np. 40 albo 80 m wieczorem, i kliknij **3D**.
2. Poczekaj ok. 10 s — program mierzy w tym czasie najsilniejszą stację (AUTO-HOLD), potem wstęgi stoją spokojnie na swoich miejscach.
3. Kliknij **⚙ 3D**, wybierz zestaw z listy i naciśnij **Wczytaj**.
4. Ustaw **Siatka głębi** na ok. 40 i **Skala S-metra** na „wł.” — głębię widać wtedy najlepiej.

**Gotowe zestawy — od nich zacznij zabawę**

![Widmo 3D — gotowe zestawy](zrzuty/pl-3d-zestawy.png)

| Zestaw | Do czego |
|---|---|
| **Spokojna fonia** | Codzienne słuchanie SSB: wstęgi stoją w miejscu, przerwy w mowie są sklejone. |
| **Tunel DX** | Mocna perspektywa, siatka i skala S: słabe DX-y daleko w tunelu, lokalne stacje tuż przed Tobą. |
| **Lot nad pasmem** | Samo 3D na całą wysokość; siła stacji to także wysokość „gór”. Efektowne przy powolnym strojeniu przez całe pasmo. |
| **Gęste pasmo** | Zawody, CW, FT8: szybka reakcja, każda stacja osobno. |
| **SQ9TN 19.12** | Ustawienia autora programu. |

Gotowy zestaw nie zmienia wybranego przez Ciebie koloru VFO.

**Wypróbuj też:**

- **Ctrl + przeciągnięcie myszą** po widmie — oglądasz pasmo z boku, z góry albo z dołu.
- **Górny wykres w 3D → ukryj** — 3D na całą wysokość, z częstotliwością nad VFO.
- **WODOSPAD ×2 / ×3** na pasku nad widmem — dłuższe, wyraźniejsze wstęgi.
- **VFO – kształt → pasmo odbioru** — tafla szkła dokładnie tak szeroka jak filtr odbiornika.
- **Efekt w paśmie RX** — ogień, lód albo iskry w miejscu, którego słuchasz.
- **Góry** ok. 20–30 — wstęgi dostają fakturę i wysokość.
- **⧉** na końcu paska — widmo w osobnym oknie albo na pełnym ekranie drugiego monitora (12.7).
- Przejedź VFO przez całe pasmo i nagraj ekran — taki film dobrze pokazuje pasmo znajomym.

**Okno Regulacje widma 3D (⚙ 3D)**

![Regulacje widma 3D](zrzuty/pl-3d-okno.png)

- **Obrazek na górze** to schemat sceny. Przeciągnij **kropkę** (punkt zbiegu perspektywy; w bok = tryb „stały”, podwójne kliknięcie = znowu „za VFO”), a **kwadracikiem** na rogu albo **kółkiem myszy** ustaw głębię. Pionowa kreska pokazuje, gdzie stoi **VFO**, a nie środek widma — w trybie FIX i HOLD może więc być z boku.
- **Zapisz** zapamiętuje ustawienia pod nazwą **w programie** (lista Zestawy). Pliku w folderze wtedy nie ma. **⤒ Eksport** tworzy **plik .sTRXdr** o wpisanej przez Ciebie nazwie (puste pole = data i godzina UTC), który możesz wysłać koledze; **📁** otwiera folder `zestawy-widma` z tymi plikami, a **⤓ Import** wczytuje plik z tego folderu. Pliki widma i audio program rozpoznaje sam. Pliki z folderu są też na liście **Zestawy** (ze znaczkiem 📁).
- **Zeruj** wraca do ustawień domyślnych, **Kopiuj ustawienia** daje tekst do wysłania autorowi. 🗑 usuwa własny zestaw z listy.

**Jak wgrać zestaw widma od kolegi, krok po kroku**

1. Zapisz na komputerze plik **.sTRXdr** z wiadomości (np. do folderu Pobrane). Nie otwieraj go dwuklikiem i nie zmieniaj końcówki nazwy.
2. W programie włącz przycisk **3D** nad widmem. Obok pojawi się **⚙ 3D** — kliknij go, otworzy się okno „Regulacje widma 3D”.
3. W wierszu **Pliki** kliknij **📁**. Otworzy się folder `zestawy-widma`. Jeśli go nie widać, może być pod oknem programu — sprawdź pasek zadań.
4. Skopiuj plik do tego folderu (Ctrl+C w Pobranych, Ctrl+V tutaj). Ma leżeć wprost w folderze, nie w podfolderze i nie w archiwum ZIP.
5. Wróć do programu i kliknij **⤓ Import** w wierszu **Pliki**. Pod przyciskami rozwinie się lista plików.
6. **Kliknij nazwę zestawu na tej liście.** Pojawi się napis „Zestaw wczytany”, a obraz od razu się zmieni.

Krócej: po wrzuceniu pliku wróć do programu — nowy plik zaznaczy się sam na liście **Zestawy**, wystarczy kliknąć **Wczytaj**. W wersji 3.3.0 i starszych **Wczytaj** nie widzi plików z folderu, działa tylko **⤓ Import**.

**Gdy pliku nie ma na liście:** sprawdź, czy nazwa kończy się na `.sTRXdr` (Windows potrafi dopisać `.txt`; włącz w Eksploratorze Widok → Pokaż → Rozszerzenia nazw plików) i czy to zestaw **widma**. Zestaw **audio** wgrywa się w zakładce AUDIO, w wierszu „Zestaw audio”, i ma osobny folder.

**Częste pytania**

- **Dlaczego mocna stacja stoi z tyłu?** Bliżej jest zawsze mocniejsza. W trybie AUTO-HOLD miarka pochodzi jednak z pierwszych 10 s, a wstęga zmienia głębokość powoli, żeby obraz nie pływał. Jeśli warunki się zmieniły, przełącz **Skala głębi** na kilka sekund na **AUTO** i z powrotem na **AUTO-HOLD** — program zmierzy pasmo od nowa. Nowy pomiar rusza też po zmianie pasma i dużym przestrojeniu; nadawanie go nie kasuje.
- **Czym różnią się skale głębi?** **AUTO-HOLD** (domyślnie): pomiar przez 10 s, potem stała miarka. **AUTO**: przód = najsilniejsza stacja w tej chwili, wstęgi mogą się przesuwać, gdy odezwie się ktoś mocniejszy. **Stała**: liczy się tylko siła danej stacji; suwak **Zakres głębi** mówi, jak mocna stacja stoi na samym przodzie.
- **Widać za dużo szumu albo za mało stacji.** Przesuń **Próg – korekta**: wyżej = czyściej, niżej = więcej słabych stacji.
- **Wstęgi są poszarpane.** Zwiększ **Sklejanie wstęg** i **Pamięć stacji**. Na CW i FT8 odwrotnie — zmniejsz je albo wczytaj „Gęste pasmo”.
- **Przycisk 3D nie działa.** 3D wymaga karty graficznej z **WebGL2** (ma ją każdy współczesny komputer). Przy widmie ze **sweepu S-metrem** 3D jest niedostępne.

**Każda opcja okna — w jednym zdaniu:**

| Opcja | Co robi |
|---|---|
| **Głębia** | Jak daleko w głąb sięga obraz — więcej = mocniejsze wrażenie przestrzeni. |
| **Punkt zbiegu – tryb** (za VFO / stały) i **poziomo (%)** | Gdzie w poziomie zbiegają się linie perspektywy: za kreską VFO albo w stałym miejscu z suwaka. |
| **Punkt zbiegu – pionowo (%)** | Na jakiej wysokości zbiega się perspektywa; 0 = na samej górze. |
| **Punkt zbiegu myszą** | Ctrl + przeciągnięcie po widmie przesuwa punkt zbiegu. |
| **Wysokość wiersza** | Jak szybko obraz spada w dół — mniej = wolniej i dłuższa historia na ekranie. |
| **Wielkość punktu** | Grubość kropek, z których zbudowane są wstęgi. |
| **Jasność** | Jasność całego obrazu 3D. |
| **Góry** | Wyciąga wstęgi w górę według siły sygnału i robi na nich fakturę; 0 = wyłączone. |
| **Próg – korekta** | Granica szumu: wyżej = mniej „śmieci”, niżej = widać słabsze stacje (szum program i tak mierzy sam). |
| **Skala głębi** (AUTO-HOLD / Stała / AUTO) | Od czego zależy głębokość wstęgi: AUTO przez 10 s i potem stała miarka (AUTO-HOLD, domyślnie), siła samej stacji (Stała) albo najsilniejsza stacja w widmie (AUTO). |
| **Zakres głębi** | Przy skali stałej: jak mocna stacja (ponad szum) stoi już na samym przodzie. |
| **Pamięć stacji** | Ile wierszy stacja trzyma swoją głębokość, gdy na chwilę ucichnie. |
| **Sklejanie wstęg** | Łączy porwaną mowę SSB w jedną ciągłą wstęgę; 0 = wyłączone. |
| **Siatka głębi** | Ściana w tle i podłoga z linii na częstotliwościach podpisanych na wykresie; linie podłogi biegną w głąb do punktu zbiegu, tak jak wstęgi. Bliższe stacje zasłaniają siatkę; 0 = brak. |
| **Wysokość wykresu (%)** | Wysokość małego wykresu widma nad obrazem 3D. |
| **Górny wykres w 3D** | Pokaż albo ukryj mały wykres — po ukryciu 3D zajmuje całą wysokość. |
| **Częstotliwość nad VFO** | Ramka z częstotliwością nad kreską VFO, gdy górny wykres jest ukryty. |
| **VFO – kolor / grubość / przezroczystość** | Wygląd płaszczyzny VFO w głębi. |
| **VFO – kształt** | Cienka kreska, gruba szklana tafla albo szkło szerokości pasma odbioru (filtra). |
| **Skala S-metra** | Linijka S1…S9+60 po obu stronach obrazu — od razu widać, jak mocna jest wstęga. |
| **Skala S – kolor linii** | Kolor linii, która pokazuje bieżące wskazanie S-metra radia. |
| **Skala S – chowanie linii** (domyślnie wł.) | Linia S-metra znika tylko tam, gdzie zasłania ją bliższa (mocniejsza) wstęga — reszta linii zostaje widoczna. |
| **Znaki Clustera** | Znaki stacji z DX Clustera przy ich wstęgach; kliknięcie stroi radio. |
| **Efekt w paśmie RX** | Ozdobny efekt (ogień, lód, iskry) w paśmie, którego słuchasz. |
| **Zestawy / Pliki / Zeruj / Kopiuj ustawienia** | Zapis i wczytanie własnych ustawień, wymiana plików z kolegami, powrót do domyślnych, tekst ustawień dla autora. |


---

### 12.7 Odczepiane okna: widmo i zakładki na innym monitorze (3.1)

- **Widmo:** przycisk **⧉** na pasku widma. Kliknij go albo chwyć i wyciągnij poza okno programu: widmo otworzy się w osobnym oknie, które przeniesiesz na inny monitor. W oknie widma: **⛶** pełny ekran (Esc wychodzi), **⤓** przypięcie z powrotem.
- **Zakładki prawego panelu:** DX, AUDIO, QMB i LOG mają ten sam przycisk **⧉** na pasku zakładek. Po kliknięciu okno otwiera się obok panelu. Zakładki **TX i EMISJE** zostają w głównym oknie: są w nich przyciski nadawania, a moduły emisji działają zawsze pojedynczo (żeby włączyć inny, trzeba wyłączyć poprzedni).
- **Magnes:** przeciągnij okno nad jego miejsce w programie (widmo nad pole widma, zakładkę nad prawy panel). Miejsce podświetli się na zielono. Zatrzymaj okno na pół sekundy, a moduł wróci na swoje miejsce. Zamknięcie okna krzyżykiem też go przywraca. **Od wersji 3.7** mocno powiększone okno zakładki (na przykład log) nie wskakuje już samo do panelu — wraca przyciskiem **⤓** albo krzyżykiem.
- **Tablica zakładek:** gdy widmo jest w osobnym oknie, w jego miejscu pojawiają się przyciski „Ułóż tutaj zakładki”. Kliknięte zakładki układają się obok siebie w równych kolumnach, **✕** odkłada zakładkę do prawego panelu. Nic nie układa się samo. Do wyboru są wszystkie zakładki: AUDIO, DX, **PSKR**, **TX**, **EMISJE**, QMB, LOG. Kolumny stoją w kolejności klikania, ale **AUDIO jest zawsze pierwsza** (3.2). Tablica jest w głównym oknie, więc nadawanie działa jak w panelu; w kolumnie EMISJE u góry wybierasz moduł (CW, FT8, FT4, PSK31…) — nadal działa tylko jeden moduł naraz.
- **Drugi monitor:** gdy Chrome zapyta o zgodę na zarządzanie oknami na wszystkich ekranach, wybierz **Zezwól**. Bez tej zgody okna po ponownym uruchomieniu wracają na główny ekran. Po jej udzieleniu przenieś okno na drugi monitor jeszcze raz. **Firefox** nie pozwala programowi otworzyć okna na drugim monitorze ani otwierać okien przy starcie bez zgody na wyskakujące okna — do pracy na kilku monitorach używaj Chrome.
- **S-metr:** przycisk **⧉** obok S-metra otwiera duży S-metr z linijką S i wskaźnikami PO, SWR, ALC i COMP w osobnym oknie — na przykład na drugim monitorze, **⛶** = pełny ekran. Okno zawsze trzyma proporcje miernika: gdy zmienisz jego szerokość albo wysokość, drugi wymiar dopasuje się sam. S-metr w programie zostaje na swoim miejscu. Kliknięcie w tarczę zmienia jej styl, ponowne kliknięcie ⧉ zamyka okno.
- **Okna modułów nie grają, nie słuchają mikrofonu i nie nadają.** Dźwięk zostaje w głównym oknie, także gdy AUDIO jest w osobnym oknie (suwaki i mierniki działają normalnie). Ustawienia zmienione w jednym oknie od razu widać w drugim.
- **Zapamiętanie:** program pamięta, które okna były odczepione i gdzie stały. Po ponownym uruchomieniu otwiera je w tych samych miejscach (okno, które wypełniało cały monitor, znów go wypełni, także główne okno programu, które wraca na to samo miejsce i w tym samym rozmiarze; pełnego ekranu nie przywraca, włącz go przyciskiem ⛶). Przy pierwszym odczepieniu na komputerze z kilkoma monitorami Chrome może zapytać o **zarządzanie oknami**: kliknij „Zezwól”, wtedy okna wracają też na drugi monitor. Zamknięcie głównego okna zamyka wszystkie okna modułów.

### 12.8 FTDX10 i FTDX101D — widmo z radia przez płytkę w gnieździe ACC

Te radia nie wysyłają widma przez USB, ale podają je na gnieździe **ACC** (13-pin DIN z tyłu radia). Mała płytka za kilkadziesiąt złotych odbiera te dane i przekazuje je do komputera przez drugi kabel USB. Program tylko **czyta** z płytki; CAT, dźwięk i nadawanie działają dalej przez zwykły kabel USB radia.

**Dla jakich radiów:** FTDX10 i FTDX101D (w FTDX101D także odbiornik SUB). FT-710 płytki nie potrzebuje: nie ma gniazda ACC, a widmo wysyła przez USB. Radia Icom wysyłają widmo przez USB (CI-V), a FTDX3000 i FT-891 nie podają go wcale.

**Nowa funkcja:** sprawdzona na żywym FTDX10 z płytką DX10 Console; FTDX101D i pozostałe płytki sprawdzone dotąd tylko na nagraniach z prawdziwych radiów. Uwagi mile widziane.

| W programie wybierz | Płytka | Program płytki (autor) |
|---|---|---|
| **ESP32-S3 – MM5AGM** | ESP32-S3 DevKitC-1 | github.com/mm5agm/Yaesu_ACC_Spectrum |
| **ESP32-S3 / STM32 – SLTPLAN** | ESP32-S3 albo STM32F103 | github.com/SLTPLAN/FTDX10_WF_HUB |
| **ESP32-S3 – DX10 Console** | ESP32-S3-DevKitC-1 N16R8 (autor sprawdzał na FTDX10) | dx10console.pl/wodospad.html |
| **RP2040 – rysiekuk** | RP2040-Zero | github.com/rysiekuk/FTDX10_RP2040_SPI_USB |

1. **Płytka i kabel.** Schemat połączeń i program do wgrania są na stronie autora płytki. Sam wybór płytki w sTRXdr niczego do niej nie wgrywa.
2. **Uwaga na gniazdo ACC:** na pinie **8** jest **13,8 V**, a piny **9 i 10** włączają nadawanie — nie podłączaj ich. Kabel łącz przy wyłączonym radiu. Robisz to na własną odpowiedzialność.
3. **USB.** Podłącz płytkę do komputera. Gdy ma dwa gniazda USB, użyj tego z danymi (w ESP32-S3 opisane „USB”, nie „COM”).
4. **W programie:** ⚙ Ustawienia → Radio → Radio = **FTDX10** albo **FTDX101D**, Widmo i wodospad = **Płytka na gnieździe ACC**, potem **Płytka i jej program** oraz **Port USB płytki** (↻ odświeża listę) → **Zapisz i zastosuj**. Portów radia (CP210x) na liście nie ma i program ich nie otworzy.
5. **Zakres** ustawisz przyciskami SPAN i CENTER / FIX w programie (przez CAT) albo w radiu. W FTDX101D przełącznik **MAIN | SUB** pokazuje widmo wybranego odbiornika, a SPAN i CENTER / FIX ustawiają wtedy właśnie ten odbiornik.

Gdy nie ma widma, program pisze, co sprawdzić: „płytka nic nie wysyła” — radio włączone, kabel, gniazdo USB; „dane w innym formacie” — wybrana jest inna płytka albo inne radio niż podłączone.

## 13. Panel boczny

### 13.1 DX (klaster)
![Panel DX](zrzuty/pl-bok-dx.png)

1. **Źródła** — Telnet, DX Summit, HamQTH, Spothole (POTA/SOTA). Kliknięcie nazwy włącza albo wyłącza źródło; zielone = działa, liczba = ile dało spotów.
2. **Emisja** i **Pasmo** — co pokazywać; **w widoku** = tylko to, co widać na widmie, **pasmo** = całe bieżące pasmo, **wszystko** = wszystkie pasma.
3. **tylko nowe (nie w logu)** — chowa stacje, z którymi masz już łączność. **Wiek** — spoty starsze niż wybrany czas znikają.
4. **Lista:** częstotliwość, znak, godzina UTC, niżej emisja, komentarz i kto zgłosił. **Zielony znak** = kraj, na który polujesz; **✓** = stacja jest już w logu; blady wiersz = starszy spot.
5. **Kliknięcie spotu** stroi radio, ustawia emisję i **wpisuje znak do logu** z pobraniem danych korespondenta.
6. **Mapa** — mapa świata z dniem i nocą oraz linią i odległością do wybranej stacji. **🌍 Kula DX** — 13.9. **🎯 Polowanie** — 13.8.

Kolor źródła pokazuje jego bieżący stan: zielony = działa. Gdy Telnet się nie łączy, wybierz inny węzeł w ⚙ Ustawienia → **Klaster** (niektóre sieci blokują port 23). Od 3.6 lista działa także bez widma: „w widoku” oznacza wtedy całe pasmo, na którym jest radio. Kliknięcie spotu ustawia najpierw częstotliwość, a potem emisję, więc przycisk pasma nie przywołuje już złej wstęgi.

**Nie działa? Sprawdź:** lista pusta — włącz choć jedno źródło, ustaw **Wszystkie** i **wszystko**, odznacz „tylko nowe”, zwiększ **Wiek**; sprawdź internet i czy nie jest włączone „Bez połączeń z internetem” (⚙ → Telefon / Internet); Telnet nie działa — wpisz swój znak w ⚙ → Stacja i QRZ.

### 13.2 AUDIO (odbiór + DSP programu)
![Panel AUDIO](zrzuty/pl-bok-audio.png)

- **Start / Stop** odbioru, **Wycisz**, **Głośność**.
- **Podbicie głośności** (0…+12 dB, domyślnie 0) — dodatkowe wzmocnienie dźwięku w programie, gdy po ustawieniu głośności w komputerze i w programie nadal jest za cicho. Podbicie ma miękki ogranicznik, więc szczyty nie przesterowują się twardo; przy 0 dB dźwięk jest identyczny jak bez podbicia. Zbyt duże podbicie podnosi też szum, więc zwiększaj po trochu.
- Mierniki **IN, OUT, NR, AGC, VAD**.
- **Analizator** widma audio 0–4 kHz w mikro-słupkach (rozdzielczość 23 Hz) z nałożonym kształtem filtra. **Przeciągnij krawędź** filtra myszą (płynnie), **kliknij** w szpilkę (gwizd) — ustawisz notch.
- **NR AI** (sieć neuronowa RNNoise): *Siła / mieszanie*, *Przejścia* 1× / 2×, *Bramka VAD*, *Czułość mowy*, *Podtrzymanie VAD*, *Wyprzedzenie VAD*.
- **Mikser — filtry / bez filtrów**: ile sygnału po filtrach, a ile oryginału (np. 50/50). 100% = tylko po filtrach.
- **DNR radia** z regulacją poziomu (funkcja radia, dostępna też tutaj).
- **Zestaw audio** (od 3.2.0) — przyciski na dole zakładki AUDIO (wiersz „Zestaw audio”): **⤒ Eksport** zapisuje bieżące ustawienia filtrów programu do pliku **.sTRXdr** (plik nazywa się tak, jak wpiszesz, np. „SSB 80 m wieczorem”; puste pole = data i godzina UTC); **⤓ Import** pokazuje listę zestawów i wczytuje wybrany; na górze listy są 4 gotowe (★) z opisem działania: **Czysta fonia**, **DX w szumie**, **Naturalny dźwięk**, **CW wąsko** (gotowy zestaw nie zmienia wzmocnienia wejścia, podbicia ani miksu); **📁** otwiera folder zestawów (`zestawy-audio` w folderze danych programu). Plik .sTRXdr od kolegi wystarczy wrzucić do tego folderu. Zestaw zawiera tylko filtry programu — bez ustawień radia (RF, SQL, DNR), więc pasuje do każdego radia.
- **NR spektralny**, **BPF** (z presetami SSB, SSB-N, CW, AM, DATA i suwakami Dół/Góra), **NB**, **ANF**, **NOTCH** ręczny, **Korektor**, **AGC**.
- **Dźwięk przestrzenny (mono → stereo)** — do słuchawek, domyślnie wyłączony: **Efekt Haasa** opóźnia prawy kanał (1–50 ms), **Crossover** kieruje niskie tony do lewego ucha, a wysokie do prawego (podział 300–1200 Hz), **Odwrócenie fazy P** daje wrażenie szerszego dźwięku. Dotyczy tylko tego, co słyszysz.
- **Nagraj odbiór** — nagrywa odbiór do pliku WAV w folderze `nagrania`, dopóki nie klikniesz ponownie. Ostatnie 60 s wstecz ma zawsze **Czarna skrzynka** (15).
- **Wzmocnienie wejścia** (w ramce AGC) — głośność sygnału przed filtrami. Działa zawsze, także przy wyłączonym AGC; gdy AGC jest włączone, samo wyrównuje głośność, więc zmianę słabo słychać.

#### 13.2.1 Filtry DSP i bramka VAD — w skrócie

- **DSP** (cyfrowa obróbka dźwięku) w programie działa na dźwięku, który **słyszysz** (odbiór z radia) — nie zmienia sygnału w eterze ani tego, co nadajesz. Wyłączenie filtra zawsze wraca do dźwięku „jak z radia”, więc możesz swobodnie eksperymentować.
- Walka z szumem: **NR AI** (sieć neuronowa; najlepsza przy mowie), **NR spektralny**, **BPF** (filtr pasmowy — wybierz preset zgodny z emisją), **ANF / NOTCH** (usuwają gwizd), **NB** (impulsy).
- **VAD** (*Voice Activity Detection* — wykrywanie mowy): program sprawdza, czy w dźwięku jest głos. Wskaźnik **VAD** w panelu AUDIO zapala się, gdy go wykryje. Przy włączonej **bramce VAD** (w ustawieniach NR AI) program **mocniej tłumi dźwięk w przerwach bez mowy** — szum między słowami cichnie, głos pozostaje czysty.
- **Suwaki bramki** (w sekcji NR AI): **Bramka VAD** (0–100 %) — im wyżej, tym wyższy próg rozpoznania mowy i tym głębsze wyciszenie przerw; 0 = bramka wyłączona, dźwięk bez zmian. **Czułość mowy** (0–100 %, domyślnie 50 %) — jak łatwo bramka uznaje dźwięk za mowę, także w AUTO: w prawo łapie słabsze i zanikające głosy, ale częściej przepuszcza szum; w lewo otwiera się tylko na wyraźną mowę. **Podtrzymanie VAD** (0–1000 ms) — jak długo bramka zostaje otwarta po ostatniej sylabie: za krótkie ucina końcówki słów, za długie przepuszcza szum. **Wyprzedzenie VAD** (0–30 ms, domyślnie 30 ms) — o ile program opóźnia dźwięk przy włączonej bramce, żeby bramka zdążyła się otworzyć przed pierwszą sylabą i jej nie ucięła; przy bramce 0 dźwięk nie jest opóźniany. Przy zamkniętej bramce AGC nie podbija szumu w przerwach.
- **Bramka VAD – AUTO** (3.1): program sam dobiera najmniejsze wyciszenie przerw, które jeszcze usuwa szum (próg tuż nad oceną samego szumu, wyciszenie tylko tyle, ile brakuje do ciszy). Suwak *Bramka VAD* jest wtedy nieaktywny, a obok widać, co bramka robi w tej chwili: „mowa 0 dB” — wykryty głos, bramka otwarta, nic nie jest wyciszane; „AUTO −12 dB” — przerwa, wyciszenie dobrane przez program. Działa tylko z włączonym NR AI. *Czułość mowy*, *Podtrzymanie* i *Wyprzedzenie* ustawia się dalej ręcznie. **AUTO – najgłębiej (dB): 10 / 15 / 20 / 30 / 40** — granica wyciszenia, od łagodnej do najmocniejszej (domyślnie 20; od około 30 dB głos korespondenta może się już psuć, 40 dB = maksimum); dobierz do warunków na paśmie. Gdy bramka rozpozna głos, AUTO przestaje się uczyć szumu (uczy się tylko w przerwach).

- **CW i emisje cyfrowe** (FT8, FT4, PSK31, RTTY, SSTV): przy włączonym module **niczego nie musisz wyłączać** — dekoder dostaje dźwięk z radia sprzed filtrów programu, więc NR AI i bramka VAD mu nie szkodzą. Wyjątek: gdy w module CW wyłączysz przycisk **przed filtrami**, dekoder CW słucha dźwięku po filtrach. Filtry zmieniają za to to, co **słyszysz**: gdy odbierasz CW na słuch, wyłącz NR AI i bramkę VAD — są stworzone dla mowy i mogą „przycinać” tony.
- **Na SSB** zacznij od mieszania 50/50 (suwak **Mikser**), potem zwiększaj siłę.

**Nie działa? Sprawdź:** dźwięk ucina początki albo końce słów — **Bramka VAD** na 0 albo dłuższe **Podtrzymanie**; głos brzmi metalicznie — zmniejsz siłę **NR AI** i **Mikser**; filtr nic nie zmienia — **Mikser** na 100% i sprawdź, czy słuchasz programu, a nie głośnika radia; brak dźwięku — rozdział 7.

### 13.3 TX (nadawanie)
![Panel TX](zrzuty/pl-bok-tx.png)

- Na górze **stan nadawania**: czy jest włączone i czego brakuje. **Mikrofon** — który jest używany, **Poziom** — pasek ma się ruszać, gdy mówisz, **Wzmocnienie** (−20…+20 dB) — głośność Twojego głosu do radia.
- **Kompresor TX (programowy)** — wyrównuje głośność głosu, więc brzmi mocniej. Nie łącz go z mocnym PROC w radiu.
- **PTT — przytrzymaj** — nadaje tylko, gdy trzymasz. Pod spodem mierniki PO / SWR / ALC / COMP.
- **Komunikaty głosowe (voice keyer) F1–F4** — cztery nagrania, np. „CQ CQ”, które program nadaje za Ciebie:
  1. Kliknij **⏺** przy wybranym numerze i mów do mikrofonu komputera; **■** kończy nagranie. Nagrywanie niczego nie nadaje.
  2. **F1 ▶** (albo klawisz **F1** na klawiaturze, albo przycisk na dolnym pasku) **nadaje** komunikat. 🗑 usuwa nagranie.
  3. **Powtarzaj F1 co … s** — wołanie CQ w kółko, z przerwą na słuchanie (domyślnie 6 s, najmniej 2 s).
  4. Przerwanie: **STOP ■**, **Esc** albo ponowne kliknięcie F1–F4.
  Nie działa? Sprawdź: nagranie istnieje, nadawanie jest dozwolone (16.2), wybrany jest mikrofon komputera i kursor nie stoi w polu tekstowym.
- **Modulacja TX (zależnie od radia)** — funkcje radia (P-EQ tylko FT-710 i FTDX101D; na IC-7300 korektora nie ma i jest ukryty): **MIC** (wzmocnienie mikrofonu radia), **PROC** + poziom, **P-EQ** (parametryczny korektor radia) z dwoma zestawami: *bez PROC* i *z PROC*. Wykres pokazuje krzywą 3 pasm (EQ1 100–700 Hz, EQ2 700–1500 Hz, EQ3 1500–3200 Hz); **przeciągaj punkty** myszą (częstotliwość i poziom −20…+10 dB) albo wybierz z list; **Q** = szerokość pasma. **Odczytaj z radia** wczytuje bieżące ustawienia, **Zapisz w radiu** wysyła je do radia (menu EX03 03 02–19).
- **Pomiar SWR w paśmie** — wykres SWR całego bieżącego pasma. Pierwsze kliknięcie prosi o potwierdzenie; potem **przytrzymaj** przycisk, aż wykres dojdzie do końca pasma: program ustawia moc **5 W** i emisję FM (nośna bez modulacji), nadaje raz i przestraja radio przez 41 punktów, odczytując SWR w każdym (razem ok. 7–10 s, najwyżej 30 s). Punkt bez mocy jest oznaczony „brak RF” (bez fałszywego 1,00), punkt z SWR powyżej limitu jest od razu przerywany i oznaczony na czerwono, pomiar idzie dalej. Pod wykresem: postęp (np. 7/41) i najmniejsze SWR z częstotliwością; **Zapisz PNG** zapisuje wykres. Puszczenie przycisku natychmiast kończy nadawanie i przywraca moc, emisję i częstotliwość. Wymaga włączonego nadawania (rozdział 16). Używaj na antenie/obciążeniu.

**Nie działa? Sprawdź:** „brak RF” w całym paśmie — radio nie nadaje: zgoda na nadawanie, antena, pasmo dozwolone w radiu; cały wykres czerwony — antena nie jest na to pasmo albo kabel jest odłączony.

### 13.4 QMB (szybkie pamięci)
![Panel QMB](zrzuty/pl-bok-qmb.png)

**QMB** to pięć szybkich miejsc na częstotliwości (Q1–Q5) w programie:

1. Ustaw radio i kliknij **STO** w wolnym wierszu — zapisze się częstotliwość i emisja.
2. Kliknij wiersz, aby tam wrócić.
3. W polu opisu wpisz nazwę (np. „SP DX net”); zostaje na stałe.

**Pamięć radia** (M01–M99): wybierz numer i kliknij **MR** — radio przywoła swój zapisany kanał. **Nie działa? Sprawdź:** połączenie CAT; pusty numer w radiu niczego nie zmieni; w profilu Hamlib i w FTDX3000 / FT-891 pamięci radia nie ma.

### 13.5 LOG
![Panel LOG](zrzuty/pl-bok-log.png)

Wszystkie łączności, najnowsze na górze (na liście do 500; w pliku są wszystkie). Kliknięcie znaku otwiera QRZ.com.

- **Szukaj…** — znak, imię, QTH, kraj, lokator albo komentarz; obok lista **pasm** i **emisji**.
- **✎** przy łączności — poprawianie: znak, data i godzina **UTC (zawsze 24 h, np. 18:30)**, częstotliwość, emisja, raporty, numery, imię, QTH, lokator, komentarz. Potem **Zapisz**. W tym samym oknie usuniesz łączność (program zapyta).
- **ADIF** — pobiera cały log jako plik. **Cabrillo** — plik dla organizatora zawodów (18).
- **Import** — dopisuje łączności z pliku ADIF albo Cabrillo. Najpierw widzisz podgląd; powtórki są pomijane, chyba że je zaznaczysz.
- **Pobierz z QRZ** — łączności z Twojego logu na QRZ.com (14, punkt 6).
- **Kopia** — kopia logu w folderze danych, `sTRXdr-log-kopie`. Program robi kopie także sam.
- **Wyczyść log** — usuwa wszystko, po pytaniu; wcześniej zapisuje kopię ADIF na Pulpicie.

**Nie działa? Sprawdź:** nie widać łączności — wyczyść pole **Szukaj** i ustaw „wszystkie pasma / emisje”; po imporcie „0” — te łączności już są w logu; zła godzina — log jest w UTC, nie w czasie lokalnym; przypadkowo usunięte — wczytaj kopię przyciskiem **Import**.

### 13.6 Tłumacz mowy (opcjonalny)

Tłumacz mowy rozpoznaje mowę z odbieranego dźwięku (np. rozmowę SSB w obcym języku) i pokazuje ją jako tekst wraz z tłumaczeniem. **Rozpoznawanie mowy działa na Twoim komputerze** — dźwięk nie jest nigdzie wysyłany. **Do przekładu potrzebny jest internet:** sam rozpoznany tekst idzie do tłumacza Google (translate.googleapis.com). Bez internetu zobaczysz tekst w oryginale. Program używa otwartego **whisper.cpp** (licencja MIT).

- **Domyślnie jest wyłączony** — nic nie pobiera i nie obciąża komputera.
- **Pierwsze włączenie, krok po kroku (potrzebny internet):**
  1. Kliknij **Tłumacz** obok WIDTH / SHIFT w górnym pasie. Otworzy się okno, które możesz przesuwać.
  2. Kliknij ⚙ w tym oknie i **Pobierz** program whisper.cpp (ok. 4 MB).
  3. Wybierz **model** i pobierz go: **tiny** (ok. 75 MB) — najszybszy, najmniej dokładny; **base** (ok. 140 MB) — dokładniejszy; **small** (ok. 190 MB) — najlepszy do SSB, potrzebuje szybszego komputera.
  4. **Język mowy**: „wykryj sam” albo konkretny (pewniej). **Tłumacz na**: jeden z 12 języków albo **Tylko transkrypcja** (bez przekładu i bez internetu).
  5. **Włącz tłumacza**. Tekst pojawia się z opóźnieniem kilku sekund. **Wyczyść** kasuje dymki.
- Programy i modele pobierają się tylko raz (Hugging Face i GitHub) do folderu `%LOCALAPPDATA%\sTRXdr\whisper\`.
- Źródłem dźwięku jest **wejście audio radia** wybrane w ⚙ Ustawienia → Audio — bez niego tłumacz nie ma czego słuchać.
- Usunięcie tłumacza: zamknij program i skasuj folder `%LOCALAPPDATA%\sTRXdr\whisper`.
- Rozpoznawanie mowy obciąża procesor — na słabszym komputerze wybierz model mniejszy. Najlepiej działa na czystej, głośnej mowie; w szumie i QSB myli się częściej.

**Nie działa? Sprawdź:** nic się nie pojawia — odbiór audio musi działać (pasek **WE** się rusza), a model musi mieć napis „gotowy”; jest tekst, ale bez przekładu — internet i „Bez połączeń z internetem”; tekst bez sensu — wskaż język mowy, wybierz **small**, poszerz filtr radia; komputer zwalnia — model **tiny**.

### 13.7 PSKR — kto mnie słyszy (3.2)

Zakładka **PSKR** (obok DX) pokazuje, **które stacje na świecie odbierają Twój sygnał**. Dane pochodzą z dwóch darmowych serwisów:

- **PSK Reporter** — raporty z programów cyfrowych (WSJT-X, JTDX, sTRXdr…) dla **FT8, FT4, PSK, RTTY**. Program pyta o nowe raporty **co 5 minut** (o tyle prosi serwis), z ostatniej godziny.
- **RBN (Reverse Beacon Network)** — automatyczne odbiorniki CW („skimmery”) na całym świecie; raporty **CW** przychodzą **na żywo**.

Jak używać:

1. Wpisz swój znak w ⚙ Ustawienia → Stacja i QRZ (i lokator — wtedy program liczy odległość).
2. W zakładce **PSKR** kliknij **Włącz**. Program wysyła do tych serwisów **tylko Twój znak**. Wyłączenie zatrzymuje pobieranie. Domyślnie zakładka jest wyłączona.
3. Zawołaj CQ (FT8, FT4, CW…). Po chwili w tabeli pojawiają się odbiorcy: **UTC** (kiedy Cię słyszał), **Odbiorca** (znak; zielony = skimmer RBN), **dB** (jak mocno Cię słyszy), **km** (odległość od Twojego lokatora), **Pasmo** i emisja, **Kraj**.
4. **bieżące pasmo / wszystkie** — filtr pasma. Nad tabelą: liczba stacji i najdalsza z nich. Pod przyciskami stan obu serwisów (✓ i godzina ostatnich danych albo błąd).
5. **🗺 Mapa** — okno mapy świata ze stacjami, które Cię słyszą (dla skimmerów RBN bez lokatora — środek kraju).

Raporty starsze niż 60 minut znikają. Zakładkę PSKR można też odczepić do osobnego okna albo ułożyć na tablicy zakładek (12.7).

**Nie działa? Sprawdź:** tabela pusta — nadaj coś i poczekaj 5 minut (RBN tylko dla CW z „CQ” albo „TEST”); wpisany znak i włączony przełącznik; ✓ przy nazwie serwisu; ustaw **wszystkie** pasma. W wersjach starszych niż 3.7 przycisk **Włącz** nie działał — zaktualizuj program.

### 13.8 Polowanie 🎯 – znaki i kraje DXCC (3.6; wcześniej „Lista znaków”)

Przycisk **🎯 Polowanie** (dół zakładki DX) otwiera okno z dwiema zakładkami. Program sprawdza spoty z Clustera na wszystkich pasmach, niezależnie od tego, gdzie masz ustawione radio. Musi być włączone choć jedno źródło Clustera.

**Znaki** — każdy znak ma swój wiersz i komentarz, który pokaże się w powiadomieniu. Gwiazdka = początek znaku, np. `3Y*`. W pole **Wklej całą listę** możesz wkleić wiele znaków naraz: po przecinku, po spacji albo każdy w osobnym wierszu; komentarz wpisz za znakiem (`SP9AGB Arek`). **Rozłóż na wiersze** dopisuje je do listy i układa alfabetycznie; powtórzony znak zostaje raz. Lista mieści do 200 znaków. Ta sama stacja na tym samym paśmie i emisji — najwyżej raz na 30 minut. Gdy dodasz znak (albo włączysz 🔔 przy kraju), który już jest w Clusterze, powiadomienie pokaże się od razu.

**Kraje DXCC** — 340 pozycji z listy DXCC. **✓** oznacza kraj zrobiony; program zaznacza go sam z Twojego logu (liczy się sama łączność, bez potwierdzenia QSL) i pokazuje liczbę łączności oraz pasma. Kliknięciem w ✓ możesz to poprawić, np. gdy program źle odgadł kraj z nietypowego znaku; log się od tego nie zmienia, a drugie kliknięcie cofa zaznaczenie. Od wersji 3.6.1 program bierze kraj z numeru DXCC zapisanego w pliku ADIF (mają go pliki z QRZ i większości programów), a gdy go nie ma — z nazwy wyspy lub terytorium w logu, na końcu ze znaku; dzięki temu wyprawy takie jak 3Y0J (Bouvet) czy K1N (Navassa) trafiają do właściwego kraju. Gdy log był wczytany wcześniej, wczytaj ten sam plik jeszcze raz (albo kliknij „Pobierz z QRZ”) i kliknij **Importuj** bez zaznaczania duplikatów: łączności się nie podwoją, program tylko uzupełni numery krajów. Od wersji 3.7 program zna też ponad 3000 dawnych wypraw i stacji okolicznościowych z datami, więc wiele z nich zaliczy się bez ponownego wczytywania logu, a po imporcie napisze, ile łączności dostało numer kraju i ile go nie ma. Przy włączonym **tylko brakujące** chowają się kraje zrobione w logu; kraj zaznaczony ręcznie zostaje na liście z ✓. Kraj złożony z kilku pozycji jest grupą: wpisz „Hiszpania”, a zobaczysz Hiszpanię, Baleary, Wyspy Kanaryjskie oraz Ceutę i Melillę.

- **🔔** przy kraju albo przy całej grupie — powiadom, gdy pojawi się w Clusterze. Wyłącza się samo, gdy zrobisz łączność z tym krajem.
- **Powiadamiaj o wszystkich brakujących krajach** — działa, gdy w logu są łączności albo ręcznie zaznaczone kraje. Najpierw wczytaj swój log (zakładka LOG → Import). Przy wszystkich brakujących krajach zapalają się wtedy dzwonki 🔔; po odznaczeniu zostają tylko te, które włączysz sam.
- **Powiadamiaj o emisjach** — **Fonia**, **CW**, **Cyfrowe**; dotyczy wszystkich krajów, także tych z 🔔. Odznaczona emisja nie daje powiadomienia ani zielonego podpisu. Domyślnie włączone są wszystkie, a jedna zawsze musi zostać. Listy **Znaki** ten wybór nie dotyczy.
- O tym samym kraju program przypomina najwyżej raz na godzinę. Spotów starszych niż 10 minut nie zgłasza.
- **Powiadom o całej grupie** — dzwonek przy nazwie grupy włącza wszystkie jej kraje naraz.

Powiadomienie jest na komputerze (kliknięcie przestraja radio), w telefonie, na zegarku i w Android Auto; nazwa kraju i komentarz są na razie tylko na komputerze i na otwartej stronie w telefonie. Na wykresie i w widmie 3D znaki z listy mają czerwony podpis, a stacje z krajów, na które polujesz — zielony (także na liście spotów). Zielony podpis bez powiadomienia jest prawidłowy: kolor świeci tak długo, jak spot jest na liście, a powiadomienie pokazuje się tylko raz.

**Wygląd powiadomienia:** okienko u góry ekranu ze znakiem, częstotliwością, emisją i nazwą kraju. W wersji 3.7.0 znika samo po 20 sekundach.

**Od wersji 3.7.2** powiadomienie czeka, aż je zamkniesz: **✕** zamyka jedno, **Zamknij wszystkie** — wszystkie, a kliknięcie w treść przestraja radio i też zamyka. Kliknięcie obok niczego nie zamyka. W telefonie powiadomienie na stronie zamyka się dotknięciem. O tym samym znaku program powiadamia raz od uruchomienia, także na innym paśmie; po ponownym uruchomieniu programu — znowu raz. Inna stacja z tego samego kraju też da powiadomienie, ale nie częściej niż co 10 minut.

**Nie działa? Sprawdź:** nie ma powiadomień — włączone źródło w zakładce DX, 🔔 przy kraju albo „wszystkie brakujące”, właściwa emisja (Fonia / CW / Cyfrowe); w Windows wystarczy, że okno programu jest otwarte; kraj zrobiony, a program go nie zalicza — wczytaj log jeszcze raz; w telefonie cisza — zezwól aplikacji na powiadomienia.

### 13.9 Kula DX z doradcą pasm (3.6)

Przycisk **🌍 Kula DX** (góra zakładki DX) otwiera osobne okno z kulą ziemską. Możesz je przenieść na inny monitor; program pamięta miejsce i rozmiar okna, a gdy zostanie otwarte przy zamykaniu programu, wróci samo przy następnym uruchomieniu. W Windows okno kuli stoi **zawsze na wierzchu**, więc nie chowa się pod programem; wyłącza to przycisk **Zawsze na wierzchu** w panelu po prawej (część „Widok”).

![Kula DX](zrzuty/pl-kula.jpg)

- **Co pokazują łuki:** kto kogo słyszy na świecie. Światełko biegnie od stacji nadającej do tej, która ją zgłosiła. Dane pochodzą ze źródeł włączonych w zakładce DX, a gdy masz włączoną zakładkę PSKR, także ze zgłoszeń Twojego sygnału. To zgłoszenia „słyszę”, a nie potwierdzone łączności.
- **Obsługa:** przeciągnij, żeby obrócić; kółko myszy przybliża i oddala. Kliknij stację, a zobaczysz jej kraj, odległość, azymut i kto ją słyszy; przycisk **Przestrój na…** ustawia radio i wpisuje znak do logu. Znaki w tym okienku też można kliknąć: gdy stacja tylko odbiera, zobaczysz, kogo słyszy, a klik w znak przenosi do tamtej stacji, gdzie jest już przycisk przestrojenia.
- **Doradca (góra i dół okna):** nagłówek mówi, które pasmo jest teraz najlepsze i w jakich kierunkach. Słupki pokazują liczbę zgłoszeń z Twojej okolicy, strzałka ↗ ↘ zmianę względem poprzedniego okna czasu, a trzy kropki prognozę ze Słońca (na podstawie SFI i Kp; dla 6 m i wyżej jej nie ma). Potrzebny jest Twój lokator (Ustawienia → Stacja i QRZ). Cisza nie znaczy, że pasmo jest zamknięte: może po prostu nikt go nie używa.
- **Pasma:** kliknięcie dodaje albo zdejmuje pasmo, więc możesz oglądać kilka naraz. Podwójne kliknięcie zostawia tylko jedno, **Wszystkie** pokazuje całość.
- **Panel po prawej:** skąd (cały świat, moja okolica, tylko mój znak), emisja, okno czasu, liczba, kolor, wysokość i grubość łuków; włączniki obracania, zorzy, Księżyca, Słońca, świateł miast, granic, znaków, zasięgu, szarówki i pól lokatora. **Jakość obrazu → oszczędna** odciąża słabszą kartę graficzną.
- **Słońce, Księżyc, dzień i noc** są prawdziwe na tę chwilę. Księżyc jest w naturalnej wielkości i odległości, dlatego zwykle go nie widać; **Pokaż Księżyc** ustawia tak widok, żeby był obok Ziemi, a **Pokaż Słońce** robi to samo ze Słońcem. Włącznik **Słońce** ukrywa tylko jego tarczę i blask; dzień, noc i ocena pasm zostają. **Zorza** to bieżąca mapa amerykańskiej służby NOAA; bez Internetu się nie pokazuje.
- **▶** odtwarza ostatnie 3 godziny (od chwili, gdy program zaczął zbierać zgłoszenia). Klawisz **H** chowa i przywraca wszystkie panele.
- Położenie stacji oznaczone **≈** jest przybliżone (środek kraju albo okręgu wywoławczego), gdy serwis nie podał dokładnego. Lokator z Twojego logu albo z QRZ / HamQTH ma pierwszeństwo przed domowym QTH z serwisu spotów.
- **Nie działa? Sprawdź:** okno się nie otwiera — Chrome mógł zablokować wyskakujące okno (zezwól przy pasku adresu); kula pusta — włącz źródła w zakładce DX i poczekaj kilka minut; brak doradcy — wpisz lokator; obraz się zacina — **Jakość obrazu → oszczędna**; czarny ekran — karta graficzna nie obsługuje WebGL2.

### 13.10 Kula LOG – Twoje łączności na kuli ziemskiej (od wersji 3.7.2)

Przycisk **🌍 Kula LOG** (zakładka LOG, obok wyboru pasma i emisji) otwiera osobne okno z Ziemią i wszystkimi łącznościami z Twojego logu.

- **Co widać:** każda stacja to punkt w kolorze pasma, a od Twojego domu biegną do stacji animowane łuki. Kliknij stację: zobaczysz kraj, odległość, azymut i listę łączności z datą i godziną UTC.
- **Skąd program zna miejsce:** najpierw bierze lokator zapisany przy łączności. Gdy go nie ma, bierze lokator tej stacji z innych łączności albo z QRZ / HamQTH, a na końcu miejsce przybliżone po znaku albo kraju (na karcie stacji oznaczone **≈**).
- **Pasma na dole:** **Wszystkie** albo wybrane. Kliknięcie dodaje i zdejmuje pasmo, podwójne zostawia tylko jedno. Liczby pod słupkami to łączności na paśmie.
- **Panel po prawej:** okres (cały log, ostatnie dni, wybrany rok albo własny **zakres od – do** z datą i godziną UTC, np. `2026-12-30 18:30`; bez godziny liczy się cały dzień), emisja, liczba, kolor, wysokość i grubość łuków. Niżej włączniki: **Znaki stacji**, **Łuki**, obracanie, Słońce, Księżyc, światła miast, granice. Przy dużym logu łuki rysują się dla wybranej liczby stacji, a punkty dla wszystkich.
- **▶ Odtwórz historię:** łączności wskakują na kulę po kolei, od najstarszej, razem ze znakiem i łukiem. W rogu są data i godzina UTC, a Ziemia jest oświetlona przez Słońce tak jak w chwili tej łączności. Pierwsza łączność z logu jest na obrazie dłużej niż inne. Długość dobiera się sama: krótki log pokazuje każdą łączność osobno, w dużym kamera zatrzymuje się przy nowych krajach i najdalszych stacjach, a im więcej łączności, tym dłuższy film: 50 to około minuty, 2000 około 2,5 minuty, najwyżej 4 minuty. Inną długość wybierzesz w części **Historia i film**. **Esc** przerywa.
- **⏺ Zapisz film:** to samo odtwarzanie zapisane do pliku MP4 w pobranych plikach, na przykład na swoją stronę albo do mediów społecznościowych. Możesz wybrać format poziomy, kwadratowy albo pionowy. Program liczy film klatka po klatce, więc jest płynny także wtedy, gdy komputer jest wolny; wtedy po prostu trwa to dłużej. **Zapis mocno obciąża komputer, czasem przez kilkanaście minut:** widmo i dźwięk mogą się wtedy przycinać, więc nie zapisuj filmu w trakcie pracy na radiu. Dwie minuty filmu to około 150 MB. Chcesz wysłać film Messengerem albo innym komunikatorem? Ustaw **Wielkość filmu → do 25 MB**: obraz jest wtedy trochę mniejszy i słabszy, ale plik lekki. Film pokazuje tylko te łączności, które wybrałeś (pasma, okres, emisja).
- **Nie działa? Sprawdź:** nie ma łuków, a przyciski na dole są szare — wpisz swój lokator (Ustawienia → Stacja i QRZ); brak nowej łączności — pojawia się do 15 sekund po zapisaniu; film się nie zapisuje — użyj Chrome albo Edge na komputerze przy radiu; obraz się zacina — **Jakość obrazu → oszczędna**.

### 13.11 Karta QSL z kulą ziemską (od wersji 3.7.2)

Z każdej łączności w logu zrobisz gotową kartę QSL: Ziemia z narysowaną drogą między Tobą a korespondentem i wszystkie dane łączności. Możesz ją wydrukować albo wysłać.

![Karta QSL](zrzuty/pl-qsl.png)

1. Otwórz zakładkę **LOG** i przy wybranej łączności kliknij **🌍** (obok ✎). Ten sam przycisk, **🌍 Karta QSL**, jest w oknie edycji łączności.
2. Karta rysuje się sama, po kilku sekundach. Jeśli chcesz, zmień **Tekst na karcie**; program go zapamięta.
3. Wybierz:
   - **Zapisz PDF** – plik do druku, w wymiarze karty QSL (14 × 9 cm);
   - **Zapisz zdjęcie** – plik JPG, na przykład do maila;
   - **Kopiuj obraz** – potem w Messengerze, mailu albo na Facebooku naciśnij **Ctrl+V** i karta jest wklejona;
   - **✉ Wyślij mailem** – otwiera się gotowa wiadomość do korespondenta, z adresem z QRZ. Karta jest już skopiowana: kliknij w treść wiadomości, naciśnij **Ctrl+V** i wyślij.

Pliki trafiają do folderu **Pobrane**, nazwa to na przykład `QSL-DL1ABC-2026-12-30-2140.pdf`.

**Co jest na karcie:** oba znaki, imiona, miejscowości i lokatory, data i godzina UTC, pasmo, częstotliwość, emisja, wysłany raport, odległość i kierunek anteny. Na dole Twoje radio, antena i moc z **Ustawienia → Stacja i QRZ** (puste pola są pomijane). Dzień i noc na kuli są takie jak w chwili łączności. Podpisy są po angielsku, jak na zwykłych kartach QSL.

**Coś nie tak? Sprawdź:**

- **Nie ma drogi na kuli** – program nie zna jednego z miejsc. Swój lokator wpisz w **Ustawienia → Stacja i QRZ**, lokator korespondenta w edycji łączności (**✎**).
- **Przy odległości stoi „~”** – korespondent nie ma lokatora, więc miejsce jest przybliżone, według kraju. Wpisz lokator i otwórz kartę jeszcze raz.
- **Błąd w imieniu, raporcie albo godzinie** – popraw łączność (**✎**, **Zapisz**) i otwórz kartę jeszcze raz.
- **Drukarka zmienia rozmiar** – w oknie drukowania wybierz „Rozmiar rzeczywisty” albo „100%”.
- **„Nie udało się narysować karty: WebGL2”** – karta graficzna albo przeglądarka nie obsługuje grafiki 3D; to samo dotyczy Kuli DX.
- **Nie ma przycisku „Wyślij mailem”** – QRZ nie podaje adresu tej stacji (wielu operatorów go ukrywa) albo nie masz wpisanego konta QRZ w **Ustawienia → Stacja i QRZ**. Darmowe konto QRZ może nie dostawać adresów.
- **Po „Wyślij mailem” nic się nie otwiera** – w systemie nie ma ustawionego programu pocztowego. Użyj **Kopiuj obraz** i wklej kartę w swojej poczcie w przeglądarce. Jeśli poczta nie przyjmuje Ctrl+V, zapisz PDF albo zdjęcie i przeciągnij plik do wiadomości.

Karta powstaje na Twoim komputerze. Program sam nikomu jej nie wysyła; adresu e-mail nie zapisuje w logu.

---

## 14. Log na dole okna, dane korespondenta, eksport

![Log na dole](zrzuty/pl-logbar.png)

1. **ZNAK** — wpisz albo kliknij spot / stację na widmie / dekod FT8 / znak w czacie CW (klawisz **L** przenosi kursor do pola znaku).
2. Program pobiera **dane korespondenta**: kraj, strefy CQ/ITU, kontynent (cty.dat — zawsze, bez Internetu), imię i QTH z **Twojej historii**, **HamQTH** i **QRZ XML** (gdy podasz login w Ustawieniach → Stacja i QRZ), odległość i azymut (kierunek anteny) z lokatora. Gdy lokatora stacji brak, a jest spoza Twojego kraju, program podaje kierunek przybliżony, na środek jej kraju, ze znakiem **~**; po najechaniu myszą widać też długą drogę (LP). Potrzebny jest Twój lokator w Ustawieniach → Stacja i QRZ. **Darmowe konto QRZ.com nie podaje programom lokatora** (tylko imię i QTH, reszta wymaga płatnego abonamentu XML), dlatego warto wpisać też login darmowego HamQTH: program weźmie stamtąd to, czego nie dał QRZ. Lokator można też wpisać ręcznie w edycji QSO. Obok widać, ile razy już robiłeś tę stację i na jakich pasmach.
3. **RST S / RST R**, **NR S / NR R** (numer kolejny w zawodach wpisuje się sam).
4. **ZAWODY** — „Zwykły log (bez zawodów)” albo nazwa zawodów (rozdział 18).
5. **Zapisz QSO (Enter)**. Ostrzeżenie **DUPE**, jeśli stacja była już na tym paśmie (w zawodach — według zasad zawodów).
6. **Eksport** — zawsze zapisuje plik **ADIF na Pulpicie** (`sTRXdr-log-RRRR-MM-DD_GGMM.adi`), a gdy w Ustawieniach podasz **klucz API QRZ Logbook**, dodatkowo wysyła nowe QSO do QRZ Logbook (komunikat pokazuje, ile wysłano). Od 3.6 program pyta: **Tylko nowe** (łączności, których nie ma jeszcze na QRZ ani w poprzednim takim pliku; plik `…-log-nowe-…adi` wgraj na QRZ) albo **Cały log** (np. jako kopia). Przy imporcie pliku pobranego z QRZ zostaw ptaszek **To log z QRZ** — program zapamięta, że te łączności już tam są.
   **Log na QRZ bez wpisywania na ich stronie (3.6)** — potrzebny jest abonament XML na QRZ.com i klucz API z ustawień Twojego logu na QRZ:
   - Wpisz klucz w ⚙ Ustawienia → Stacja i QRZ i kliknij **Zapisz**. Klucz działa jak hasło: nikomu go nie podawaj.
   - W zakładce LOG kliknij **Pobierz z QRZ**. Zobaczysz podgląd; powtórki są pomijane, a w logu na QRZ nic się nie zmienia.
   - Ptaszek **Wysyłaj nowe łączności na QRZ same** wysyła każdą nową łączność ok. minutę po czasie łączności, więc masz chwilę na poprawienie pomyłki. Bez internetu łączność czeka i wyjdzie później. Łączności sprzed włączenia ptaszka wysyła przycisk **Eksport**. Obok jest ptaszek **także te z zawodów** (od wersji 3.7.5, 18.2).
   - Program tylko dopisuje: niczego na QRZ nie kasuje ani nie nadpisuje. Gdy poprawisz albo usuniesz w programie łączność już wysłaną, popraw ją też na stronie QRZ.
7. **Wyczyść (Esc)** — czyści pola; od wersji 3.7.5 kursor wraca do pola **Znak**, więc od razu wpisujesz następną stację. **QRZ** — otwiera stronę stacji na qrz.com.
8. **Spot** (3.6) — wysyła do klastra DX znak z pola ZNAK i bieżącą częstotliwość. Program zawsze najpierw pyta i pozwala dopisać krótki komentarz (do 30 znaków, bez polskich liter), bo spot widzą stacje na całym świecie. Potrzebne: połączone radio, Twój znak w ustawieniach klastra i włączone źródło **Telnet**. Niektóre węzły przyjmują spoty dopiero po rejestracji — wtedy zobaczysz ich odpowiedź. Tej samej stacji na tym samym paśmie nie wyślesz ponownie przez 5 minut. Z telefonu i zdalnie spotów się nie wysyła.

**Nie działa? Sprawdź:** QSO się nie zapisuje — pole **ZNAK** nie może być puste; zła częstotliwość w logu — połącz CAT, bo log bierze ją z radia; brak imienia i QTH — login QRZ albo HamQTH w ⚙ → Stacja i QRZ i internet; QRZ odrzuca — klucz API i ważny abonament; **Spot** nie wychodzi — CAT, źródło **Telnet** i Twój znak.

---

### 14.1 Wysyłanie logu do LoTW, eQSL i Club Log (od wersji 3.7.2)

**Co to jest?** To trzy strony, na których krótkofalowcy potwierdzają łączności i liczą kraje. Gdy Ty i Twój korespondent wyślecie tę samą łączność, serwis ją potwierdzi. Nie musisz używać żadnego z nich. Możesz włączyć jeden, dwa albo wszystkie — działają obok siebie i obok QRZ.

| Serwis | Do czego służy | Co trzeba mieć |
|---|---|---|
| **LoTW** | potwierdzenia uznawane do dyplomów ARRL, np. DXCC | bezpłatny program **TQSL** i certyfikat ze swoim znakiem (czeka się na niego zwykle kilka dni) |
| **eQSL** | elektroniczne karty QSL | konto na eqsl.cc |
| **Club Log** | zestawienie krajów i pasm | konto na clublog.org i klucz |

**Najłatwiej zacząć od Club Log albo eQSL**, bo LoTW wymaga wysłania kopii licencji.

![Pola serwisów w ustawieniach](zrzuty/pl-logsend.png)

#### Zanim zaczniesz

1. Kliknij **⚙ Ustawienia** na górze okna.
2. Kliknij kartę **Stacja i QRZ**.
3. Sprawdź, czy w polu **Mój znak** jest Twój znak. Jeśli nie, wpisz go i kliknij **Zapisz**.

#### Club Log, krok po kroku

„Klucz” to długi ciąg liter i cyfr, który wpuszcza program na Twoje konto zamiast hasła.

1. Otwórz w przeglądarce stronę **clublog.org** i zaloguj się. Jeśli nie masz konta, załóż je i dodaj tam swój znak.
2. Na tej stronie kliknij **Settings** (Ustawienia).
3. Kliknij **API**.
4. Kliknij **Create token** (Utwórz klucz).
5. Klucz pokaże się **tylko jeden raz**. Zaznacz go i skopiuj (Ctrl+C).
6. Wróć do sTRXdr: **⚙ Ustawienia → Stacja i QRZ**.
7. Kliknij w pole **Club Log – klucz API** i wklej klucz (Ctrl+V).
8. Jeśli nowe łączności mają wychodzić same, zaznacz obok **wysyłaj nowe same**.
9. Kliknij **Zapisz**. Obok pola pojawi się ✓, a samo pole będzie puste — to normalne, program nie pokazuje zapisanego klucza.

Klucz działa jak hasło: nikomu go nie podawaj. Gdy go zgubisz, utwórz nowy w ten sam sposób. Klucz nieużywany przez 6 miesięcy Club Log kasuje.

#### eQSL, krok po kroku

1. Załóż konto na stronie **www.eqsl.cc**. Jeśli już je masz, przejdź dalej.
2. W sTRXdr otwórz **⚙ Ustawienia → Stacja i QRZ**.
3. W wierszu **eQSL.cc – login** wpisz w pierwsze pole nazwę użytkownika (zwykle Twój znak), a w drugie hasło do eQSL.
4. Jeśli nowe łączności mają wychodzić same, zaznacz obok **wysyłaj nowe same**.
5. Kliknij **Zapisz**.

Konto w eQSL ma **datę początku**. Łączności starszych niż ta data eQSL nie przyjmie. Jeśli masz stary log, popraw tę datę na stronie eQSL, w swoim profilu.

#### LoTW, krok po kroku

LoTW przyjmuje tylko łączności „podpisane” elektronicznie. Podpisuje je bezpłatny program **TQSL**, a potrzebny do tego **certyfikat** to plik od ARRL, który poświadcza, że znak jest Twój. Robi się to raz. **Masz już TQSL z certyfikatem i lokalizacją? Przejdź do kroku D.**

**A. Zainstaluj TQSL i poproś o certyfikat**

1. Wejdź na **lotw.arrl.org/lotw-help/installation**, pobierz TQSL i zainstaluj go.
2. Uruchom TQSL. Zapyta, czy poprosić o certyfikat — kliknij **Yes** (Tak). Jeśli nie zapyta, wybierz z menu **Callsign Certificate → Request New Callsign Certificate**.
3. Wpisz swój znak, wybierz kraj (Poland) i podaj datę swojej **pierwszej łączności** z tym znakiem. Datę końcową zostaw pustą.
4. Podaj imię i nazwisko, adres i e-mail. Gdy pojawi się pytanie o hasło certyfikatu, **zostaw je puste**: z hasłem wysyłanie z sTRXdr może się zatrzymać.
5. Dokończ i wyślij prośbę. Nie wysyłaj jej drugi raz, bo unieważnisz pierwszą.

**B. Wyślij dokumenty** (gdy Twoja licencja nie jest z USA)

1. Przygotuj skan albo zdjęcie **licencji** oraz **drugiego urzędowego dokumentu z nazwiskiem i adresem** (np. prawa jazdy albo rachunku). Numery dokumentów możesz zakryć.
2. Wyślij je na adres **LoTW-help@arrl.org**. Ten adres podaje ARRL na swojej stronie.
3. Poczekaj na e-mail z plikiem **TwójZnak.tq6** oraz loginem i hasłem na stronę LoTW. Zajrzyj też do spamu.

**C. Wczytaj certyfikat i utwórz lokalizację** — na tym samym komputerze, z którego wyszła prośba

1. Zapisz na dysku plik **.tq6** z e-maila.
2. W TQSL kliknij kartę **Callsign Certificates**, potem **Load a Callsign Certificate** i wskaż ten plik.
3. Kliknij kartę **Station Locations** i utwórz nową lokalizację. „Lokalizacja” to miejsce, z którego nadajesz: wybierz swój znak i wpisz lokator.
4. Na końcu nadaj jej nazwę, np. `Dom`.

**D. Włącz LoTW w sTRXdr**

1. Otwórz **⚙ Ustawienia → Stacja i QRZ**. Jeśli TQSL dopiero zainstalowałeś, najpierw zamknij i uruchom sTRXdr ponownie.
2. W wierszu **LoTW – lokalizacja stacji z TQSL** wybierz z listy swoją lokalizację, np. `Dom · SQ9TN`.
3. Jeśli nowe łączności mają wychodzić same, zaznacz obok **wysyłaj nowe same**.
4. Kliknij **Zapisz**.

#### Wysyłanie

**Same:** z zaznaczonym **wysyłaj nowe same** łączność wychodzi mniej więcej minutę po czasie łączności, więc masz chwilę na poprawienie pomyłki. Do LoTW łączności idą paczkami, najwyżej co 10 minut. Gdy nie ma internetu, łączność czeka i wychodzi później.

**Starsze łączności** (sprzed zaznaczenia ptaszka) wysyłasz ręcznie:

1. Kliknij **Eksport** na dole okna, przy logu.
2. Przy wybranym serwisie kliknij **Wyślij**. Liczba w nawiasie mówi, ile łączności czeka.
3. Poczekaj na komunikat, np. „Club Log: wysłano 25”. Duży log może iść kilka minut.

![Okno Eksport z serwisami](zrzuty/pl-logexp.png)

**Cały log już tam jest?** Kliknij **Uznaj za wysłane**. Nic wtedy nie wychodzi, program tylko zapamiętuje, że te łączności są już w serwisie. Rób to tylko, gdy masz pewność.

**Dobrze wiedzieć:**

- Serwis dostaje tylko dane łączności: znaki, datę, pasmo i częstotliwość, emisję, raporty. Imiona i notatki zostają u Ciebie.
- Program tylko dopisuje. Łączność usuniętą w programie usuń też na stronie serwisu. Poprawiona łączność zostanie wysłana jeszcze raz, a starą wersję w serwisie usuń sam.
- Łączności z pasma CB (11 m) nie są wysyłane.
- Hasło i klucz są na dysku zaszyfrowane i nie trafiają do kopii ustawień. Na nowym komputerze wpisz je ponownie.

**Nie działa? Sprawdź:**

| Komunikat | Co zrobić |
|---|---|
| „włącz w Ustawienia → Stacja i QRZ” | Ten serwis nie jest jeszcze ustawiony. Uzupełnij jego pola i kliknij **Zapisz**. |
| „złe hasło albo klucz” | Wpisz hasło jeszcze raz. W Club Log utwórz nowy klucz. |
| „złe hasło do eQSL albo łączności sprzed daty początku konta” | Sprawdź hasło, logując się na eqsl.cc. Jeśli jest dobre, popraw datę początku w profilu eQSL. |
| „to konto nie ma Twojego znaku” | Dodaj swój znak w ustawieniach Club Log i sprawdź pole **Mój znak**. |
| „brak programu TQSL” | Zainstaluj TQSL i uruchom sTRXdr ponownie. |
| „brak lokalizacji w TQSL” | Utwórz lokalizację w TQSL (część C). |
| „TQSL nic nie wysłał” | W nawiasie jest powód po angielsku. *No valid callsign certificates* = brak certyfikatu dla tego znaku. Jeśli łączności są już w LoTW, kliknij **Uznaj za wysłane**. |
| „TQSL nie odpowiada” | Certyfikat ma pewnie hasło. Usuń je w TQSL. |
| „nie przyjęto …” | Serwis odrzucił pojedyncze łączności, powód jest w nawiasie. Popraw je w logu i wyślij ponownie. |
| „brak połączenia” | Sprawdź internet i czy nie jest włączone „Bez połączeń z internetem” (⚙ → Telefon / Internet). |

Gdy hasło, klucz albo certyfikat są złe, program przestaje wysyłać sam. Popraw dane i kliknij **Zapisz**, a zacznie od nowa.

### 14.2 Własna baza lokatorów (od wersji 3.7.2)

**Lokator** to krótki zapis miejsca na Ziemi, np. `JO90MT`. Dzięki niemu program zna odległość, kierunek anteny i miejsce stacji na kuli.

**Niczego nie musisz włączać ani klikać.** Gdy program gdzieś zobaczy znak razem z lokatorem, zapamiętuje go: z FT8 i FT4, PSK Reportera, QRZ, HamQTH, Twojego logu, z niektórych spotów i z rozmów CW, PSK31 i RTTY, gdy stacja poda lokator.

- **Kiedy pomaga?** Gdy lokatora nie ma ani w QRZ i HamQTH, ani w Twoim logu. Zamiast środka kraju zobaczysz wtedy prawdziwe miejsce.
- **Ile już jest?** ⚙ Ustawienia → Stacja i QRZ, zdanie „Własna baza lokatorów: … znaków”. Na początku liczba jest mała i rośnie, gdy używasz programu.
- **Gdzie to jest?** Tylko na Twoim komputerze, w pliku `sTRXdr-lokatory.txt` (3.4). Nic nie jest nigdzie wysyłane. Żeby zacząć od zera, zamknij program i usuń ten plik; lokatory z logu wrócą same.
- **Ile się zmieści?** 100 tysięcy znaków. Potem najstarsze znikają.

**Nie działa? Sprawdź:** liczba stoi na zerze — log bez lokatorów i nowy program, włącz na chwilę FT8 (17.2); lokator jest zły — stacja się przeprowadziła albo podała zły, wpisz właściwy w edycji QSO, bo log jest ważniejszy niż baza; stacja z `/P` — jej miejsca program celowo nie zapamiętuje, bo to nie dom.

---

### 14.3 Pola logu na środku ekranu, wygodniej w zawodach (od wersji 3.7.5)

Tak wygląda dolny pasek od razu po instalacji i po aktualizacji. Wolisz dawny układ? Odznacz ⚙ Ustawienia → **Wygląd** → **Pokaż pola logu na środku**.

- **Po lewej:** ostatnie łączności na całą wysokość paska. Godzina jest w UTC; po najechaniu na nią myszą widać też datę. Kółkiem myszy przewiniesz listę przez cały log.
- **Na środku, pierwszy wiersz:** Znak, RST S, RST R, Nr S, Nr R, **Zapisz QSO** i **Wyczyść** — wszystko, czego używasz przy każdej łączności.
- **Drugi wiersz:** imię, QTH, komentarz, zawody, **QRZ**, **Spot** i **Eksport**.
- Głośność RX, czarna skrzynka i PTT zostają po prawej.

**Zawody bez myszy:** wpisz znak → **spacja** (kursor przechodzi do **Nr R**) → wpisz odebrany numer → **Enter** zapisuje łączność, a kursor wraca do pola Znak. Klawisz **Esc** czyści pola. **Tab** przechodzi po polach w tej samej kolejności, co na ekranie.

**Nie działa? Sprawdź:** spacja nie przenosi kursora — opcja musi być włączona, a kursor stać w polu Znak; lista łączności jest ucięta — na małym ekranie mieści się mniej, przewiń ją kółkiem; całość jest też w zakładce **LOG**.

---

## 15. Dolny pasek

- **RX** — głośność, 🔊 wycisz, **NR AI**, **ANF**, **NB** (szybkie włączniki filtrów programu).
- **Czarna skrzynka · 60 s** — duży przycisk otwiera odtwarzacz. Program cały czas pamięta **ostatnie 60 s odbioru** (z Twoimi filtrami AUDIO).
  - **Wykres dźwięku:** kliknij w dowolnym miejscu albo przeciągnij kreskę — od razu gra od tego miejsca. **⏪ 10 s / 10 s ⏩** przeskakuje, **▶ / ⏸** odtwarza i zatrzymuje, **0,5× / 0,75× / 1×** zwalnia bez zmiany wysokości głosu.
  - **Fragment:** dwa uchwyty pod wykresem wybierają kawałek. **🔁** powtarza go w pętli, **🔒 Zabezpiecz** zachowuje na stałej liście, **💾 WAV** zapisuje do pliku.
  - **Zabezpieczone nagrania** (lista pod wykresem): opis ma z automatu datę i godzinę **UTC**, częstotliwość i emisję — dopisz resztę (np. znak) i naciśnij Enter. ▶ otwiera nagranie na tym samym wykresie, 💾 pobiera plik WAV, 🗑 usuwa. Pliki: folder `nagrania/skrzynka`.
  - Na czas odtwarzania **odbiór na żywo jest wyciszony**, a skrzynka nagrywa dalej. W pauzie i po końcu dźwięk radia wraca sam; **■ LIVE** wraca też do bieżącego wykresu. Nadawanie (PTT) albo wyłączenie audio natychmiast zatrzymuje odtwarzanie. Odtwarzanie idzie tylko do głośników komputera, nigdy do radia.
- **CQ / F1–F4** — voice keyer: nadaje komunikaty nagrane w zakładce TX (13.3). Podświetlony przycisk = jest nagranie.
- **ATU** (skrzynka wł./wył.), **TUNE** (strojenie skrzynki, z potwierdzeniem), **PTT** (przytrzymaj; Spacja).

**Nie działa? Sprawdź:** czarna skrzynka pusta — odbiór audio musi być włączony; **ATU / TUNE** szare — radio nie ma tej funkcji przez CAT; **PTT** nie nadaje — 16.4 i 28.

---

## 16. Nadawanie z mikrofonu komputera — krok po kroku

**Jak to działa:** program kluczuje radio poleceniem CAT (nadawanie / odbiór) i wysyła do radia dźwięk z mikrofonu komputera przez USB — **tylko gdy trzymasz PTT**. Tego, jak radio bierze dźwięk, dotyczy menu radia (rozdział 5): FT-710 — MOD SOURCE = AUTO; FTDX101D — SSB MOD SOURCE = REAR + REAR SELECT = USB (mikrofon radia wyłączony; **do potwierdzenia**); IC-7300 — DATA OFF MOD (**do potwierdzenia**).

### 16.1 Mikrofon w Windows
1. Podłącz mikrofon (zestaw słuchawkowy USB albo mikrofon na jack). Windows: *Ustawienia → System → Dźwięk → Wejście* — wybierz mikrofon, powiedz coś i sprawdź, czy pasek się rusza. Głośność wejścia ok. 70–90%.
2. *Ustawienia → Prywatność i zabezpieczenia → Mikrofon* — włącz **Dostęp do mikrofonu** i **Zezwalaj aplikacjom klasycznym**.
3. Nie wybieraj jako mikrofonu *Mikrofon (USB Audio CODEC)* — to odbiór z radia.
4. Zalecany zestaw słuchawkowy — głośnik nie wraca wtedy do mikrofonu.

### 16.2 W programie
1. ⚙ **Ustawienia → Nadawanie**: **Mikrofon PC**, **Wyjście do radia** = *Głośniki (USB Audio CODEC)*, **🎙 Test mikrofonu** (poziom bez nadawania).
2. **Limit jednego nadawania** (domyślnie 180 s).
3. Zaznacz **Zezwól na nadawanie z programu** i potwierdź. Ustawienie zostaje na stałe; tym samym polem wyłączasz.
4. ⚙ **PTT i skróty**: klawisz PTT (domyślnie **Spacja**) — możesz przypisać boczny przycisk myszy albo pedał USB.
5. **Pasmo audio TX (Hz)** — od–do, jakie tony Twojego głosu idą do radia. **Pozwól nadawać FT8/PSK przez inne wyjście** — zostaw odznaczone; to tylko dla osób z osobnym interfejsem audio (np. FT-891). Zmiany zatwierdza **Zastosuj**.

### 16.3 Test na sztucznym obciążeniu (przed pierwszym nadawaniem na antenę)
1. Sztuczne obciążenie albo dopasowana antena, mała moc (5–10 W).
2. SSB, wolna częstotliwość, w radiu ustawione źródło modulacji (rozdział 5).
3. Trzymaj PTT i mów normalnie. Patrz na **ALC** — nie powinno wchodzić w czerwone pole. Za mocno → zmniejsz *Wzmocnienie* w zakładce TX albo poziom modulacji z USB w radiu (FT-710 USB MOD GAIN, IC-7300 USB MOD Level; FTDX101D: SSB OUT LEVEL / poziom w menu — do potwierdzenia).
4. Sprawdź zabezpieczenia: puść PTT (natychmiast odbiór), przytrzymaj i kliknij poza okno (odbiór), ustaw limit 10 s i trzymaj dłużej (odbiór po 10 s).
5. Gruszka z PTT radia ma nadawać z mikrofonu radia, nie z komputera (FTDX101D: przy SSB MOD SOURCE = REAR mikrofon radia jest wyłączony).

### 16.4 Zabezpieczenia nadawania
- PTT tylko **przy trzymaniu** (bez zatrzasku). Okno co ok. 150 ms potwierdza „trzymam”; **brak potwierdzenia przez 0,7 s = odbiór** (watchdog). Przy pracy zdalnej tolerancja jest większa (1,5 s), bo łącze bywa wolniejsze.
- **Limit czasu** jednego nadawania (domyślnie 180 s, zakres 10–900 s) i **jedno źródło** nadawania naraz (komputer, telefon, keyer, CW, FT8, PSK31, SSTV).
- **Zgoda na nadawanie** w ustawieniach (domyślnie wyłączona) oraz **osobna zgoda dla telefonu / klienta zdalnego**.
- **Ochrona SWR:** program przerywa nadawanie, gdy radio zgłosi wysokie SWR albo gdy miernik dwa razy pod rząd pokaże więcej niż ustawiony próg (⚙ → Nadawanie, domyślnie **4,0**, zakres 1,5–9,9). Modułów cyfrowych nie włączy wtedy do nadawania.
- Odłączenie CAT, zamknięcie programu lub okna zawsze najpierw wyłącza nadawanie.
- Czerwony pasek **ON AIR** z czasem i źródłem, czerwona ramka okna. **Stop TX** przerywa każde nadawanie.
- **Radio też się zabezpiecza samo** — ustaw TOT (rozdział 5): FT-710 / FTDX101D: TX TIME OUT TIMER; IC-7300: Time-Out Timer (CI-V). Instalator wymaga od Ciebie potwierdzenia, że to zrobisz.
- Program wysyła do radia wyłącznie polecenia z oficjalnych instrukcji danego radia (biała lista).

**Nie działa? Sprawdź:** PTT nic nie robi — (1) zgoda na nadawanie w ⚙ → Nadawanie; (2) CAT połączony; (3) włączone audio; (4) kursor nie stoi w polu tekstowym (Spacja wpisuje wtedy odstęp); (5) kliknij okno programu. **Radio nadaje, ale moc 0 W** — „Wyjście do radia” to nie karta radia albo w radiu jest złe źródło modulacji (rozdział 5). **Nadawanie samo się przerywa** — limit czasu, SWR, zacinające się okno (rozdział 24) albo słabe łącze przy pracy zdalnej. **Głos zniekształcony** — zmniejsz Wzmocnienie, patrz na ALC.

---

## 17. Moduły — zakładka EMISJE

Zakładka **EMISJE** w panelu bocznym zawiera moduły: **CW**, **FT8**, **FT4**, **PSK31**, **RTTY**, **SSTV**, **FM 10 m**, **METEO**, **WINLINK**. Aktywny jest **jeden moduł naraz** — włączenie innego najpierw wyłącza poprzedni (radio wraca do swoich ustawień).

![EMISJE — FT8](zrzuty/pl-bok-ft8.png)

Wspólne zasady modułów:
- **Włącz moduł** — program **zapamiętuje obecne ustawienia radia** i ustawia „Ustawienia modułu” (lista edytowalna: ⚙ Ustawienia → *Ustawienia CW / FT8 / SSTV*, albo przycisk **Ustawienia FT8 / PSK31 / SSTV** w module — **Zapisz** na stałe, **Domyślne**). Lista dotyczy bieżącego radia; dla każdego radia jest osobna.
- **Wyłącz moduł** — radio wraca do zapamiętanych ustawień (fonia, częstotliwość, moc, PROC / COMP). Gdyby program został przerwany w trakcie (np. brak prądu), przywróci je przy następnym połączeniu.
- Cyfrowe moduły (FT8, FT4, PSK31, RTTY, SSTV) nadają przez ten sam mechanizm PTT co mikrofon: zgoda na nadawanie, limit czasu, ochrona SWR, **Stop TX**. Nadają tylko, gdy radio jest w trybie **DATA** i źródłem modulacji DATA jest **USB** — jeśli nie, pod panelem pojawia się powód.
- **PROC / COMP** radia jest na czas pracy modułu cyfrowego ustawiony na **0** (wył.) i przywracany dopiero przy wyłączeniu modułu — także po Auto TX, „Nadaj”, Stop TX, zmianie mocy i QSY.
- **Moc:** wyłącznie górnym suwakiem **MOC** programu (nie ma osobnego suwaka mocy w module). Wejście w FT8 ustawia **40 W**, PSK31 — 30 W, SSTV — 25 W (to wartości z „Ustawień modułu”; po wyłączeniu modułu wraca poprzednia moc).
- **Ustawienia radia dla modułów** zmienisz w ⚙ Ustawienia → **CW / FT8 / PSK31 / SSTV conf**.

**Nie działa? Sprawdź:** żaden moduł nie nadaje — zgoda na nadawanie (16.2), CAT (6.2), audio i **Wyjście do radia** (7); radio nadaje, ale ma 0 W — rozdział 28.2; moduł się nie włącza — puść PTT i wyłącz poprzedni moduł.

### 17.1 CW — czat telegraficzny

![CW](zrzuty/pl-cw.png)

Moduł CW działa jak komunikator: **to, co odbierasz, pojawia się jako dymki po lewej**, to, co wysyłasz — po prawej. Dekodowanie trwa cały czas; podczas Twojego nadawania jest wstrzymane i wraca samo po nadaniu.

#### 17.1.1 Przygotowanie (raz)
1. Włącz nadawanie z programu (16.2). CW jest nadawane **keyerem radia** (tekst trafia do pamięci keyera i radio go nadaje), więc nie potrzebujesz klucza ani interfejsu.
2. Podłącz antenę / obciążenie, ustaw moc.

#### 17.1.2 Praca krok po kroku — konsola CW
1. Zakładka **CW** w panelu bocznym → **Włącz moduł**. Program zapamiętuje bieżące ustawienia radia i ustawia **Ustawienia CW**: emisja CW-U, break-in, keyer, pamięć keyera 5 = tekst, DNR wyłączone. Panel boczny się poszerza, widmo się zwęża.
2. Dostrój stację CW (klik w widmo). Odbierany tekst pojawia się w dymku na żywo, w kolorach: **znak** (niebieski), **imię** (bursztynowy), **RST** (zielony), **prosigny** K / KN / SK / BK / AR (czerwony), **kody Q** (fioletowy). Najechanie na skrót pokazuje jego znaczenie.
3. **Kliknij znak** korespondenta w tekście — staje się **partnerem QSO** (pole **Znak** na pasku podświetlone; obok **Imię**, przycisk **QRZ** wyszukuje dane i uzupełnia imię). Od 3.6 znak partnera stoi w odebranym tekście zawsze osobno: „RK3QDE” → „RK3Q DE”, a gdy przyjdzie bez jednej litery lub cyfry (np. „RK3”), program go uzupełnia. Uzupełniony znak jest pochylony i podkreślony na bursztynowo; po najechaniu widać, co naprawdę odebrano.
4. Pod rozmową: **wyjaśnienie** po polsku, co nadała stacja (kto woła, do kogo, raport, imię, QTH, zakończenie), dosłowne tłumaczenie skrótów i **propozycja odpowiedzi** w poprawnej kolejności QSO z Twoim znakiem, imieniem i QTH z ⚙ Ustawienia → Stacja (gdy ich brak, program podpowiada, żeby je uzupełnić). Przykład: na „CQ … I8DFP K” → „I8DFP DE SQ9TN SQ9TN K”; na raport → „… UR RST 5NN 5NN NAME … QTH … HW? … KN”; na 73 → „… TNX FER QSO 73 GL SK”.
5. Tryby: **AUTO** — propozycja wpisuje się do pola nadawania (nie nadpisuje tekstu wpisanego ręcznie); **RĘCZNIE** — propozycja jest tylko pokazana, przycisk **do pola** ją wstawia; **MAKRA** — bez propozycji, same makra. **Nic nie jest nadawane samo** — nadaje dopiero **NADAJ** albo **Enter** (z limitem nadawania, watchdogiem i ochroną SWR). **STOP TX** przerywa nadawanie, **WZNÓW** wstawia przerwany tekst z powrotem do pola.
6. **Dopasuj** (włączone) — Twoja prędkość nadawania dopasowuje się do prędkości korespondenta (8–40 WPM). Suwak **WPM** — ręcznie.
7. **Szybki log** pod polem nadawania: **Znak**, **Imię**, **Otrz.** (RST otrzymany), **Nad.** (RST nadany), częstotliwość i czas UTC — pola są wypełniane podpowiedziami z rozmowy (można je poprawić); **ZAPISZ** zapisuje QSO, **NOWE** czyści pola. Te same dane są w pasku logu na dole okna.
8. **Wypowiedzi** (3.2): odbierany tekst dzieli się na osobne dymki — nowy dymek zaczyna się po dłuższej przerwie, po zakończeniu typu K / KN / BK / SK albo gdy zmieni się nadawca. Program rozpoznaje nadawcę z treści („DE SP5ABC”), z wysokości tonu i z tempa — każda osoba nadaje trochę inaczej, więc rozmowa dwóch stacji nie zlewa się w jeden tekst. Kliknięcie znaku w dymku wpisuje go jako korespondenta.
9. **Podpowiedź znaku** (3.6): gdy znak wyszedł niepewny (np. „RTUM7NY”), a w klastrze albo wcześniej w rozmowie jest na tej częstotliwości podobna stacja, pod tekstem pojawia się linia „może: RT27NY?”. Gdy QRZ albo HamQTH zna ten znak, przy podpowiedzi stoi ✓. Odebrany tekst się nie zmienia, a znak trafia do pola dopiero po kliknięciu. Podpowiedź wyłącza przycisk **podpowiedzi**.
10. **Koniec QSO** — w rozmowie pojawia się linia z czasem UTC, znakiem i częstotliwością, program pyta o zapis QSO do logu i zaczyna nową łączność. **⤓ TXT** zapisuje całą rozmowę (wszystkie QSO, odebrane i nadane, separatory, czasy UTC, częstotliwość) do pliku .txt (UTF-8, domyślnie na Pulpicie, nazwa sTRXdr-CW-RRRRMMDD-GGMM.txt). **✕** czyści rozmowę (z potwierdzeniem). Rozmowa jest pamiętana po restarcie programu.
11. **Makra**: CQ, QRZ?, 5NN, TU, AGN, ?, QTH, 73 — klik wysyła. **Shift+klik** otwiera okienko, w którym zmienisz tekst, a od następnej wersji po 3.7.5 także nazwę przycisku (do 12 znaków). Zmienne: `{MY}` Twój znak, `{CALL}` znak korespondenta, `{RST}`, `{GRID}`.
12. **Wyłącz moduł** (albo zamknij program) — radio **wraca do ustawień sprzed CW** (fonia).

**Nie działa? Sprawdź:** radio nie nadaje po **NADAJ** — zgoda na nadawanie (16.2), **BK-IN** w radiu, a w FTDX101D i FTDX10 także Port CW (17.1.3); tekst jest bez sensu — kliknij dokładnie w środek sygnału, zwęź filtr, włącz **słabe** tylko przy słabej stacji; nie dekoduje nic — odbiór audio musi działać (7); więcej w rozdziale 28.8. **FTDX3000, FT-891 i profil Hamlib** nie nadają tekstu CW z programu — odbiór i dekoder działają.

#### 17.1.3 CW na FTDX101D i FTDX10 — drugi port USB (Port CW)

Na FTDX101D i FTDX10 moduł CW nadaje inaczej niż na FT-710: program sam kluczuje linią **DTR** drugiego portu USB radia. Radio pokazuje w komputerze dwa porty COM: **Enhanced COM Port** (przez niego idzie CAT) i **Standard COM Port** (służy do kluczowania). Prędkość nadawania to ustawione **WPM**.

**Co trzeba zrobić (raz):**

1. Podłącz radio kablem USB i sprawdź, czy w systemie są oba porty radia (Windows: Menedżer urządzeń → Porty (COM i LPT); Linux: `/dev/ttyUSB0`, `/dev/ttyUSB1`; macOS: dwa porty `/dev/cu.…`).
2. W sTRXdr połącz CAT z portem **Enhanced COM Port**, tak jak dotychczas.
3. Otwórz ⚙ **Ustawienia** → karta **CW / FT8 / PSK31 / SSTV conf**. Tylko przy wybranym FTDX101D lub FTDX10 jest tam pole **Port CW**.
4. W polu **Port CW** wybierz **drugi** port radia — **Standard COM Port** (nie ten, przez który działa CAT). Wybór jest zapamiętywany.
5. W radiu włącz **BK-IN** (break-in), żeby radio przełączało się na nadawanie przy kluczowaniu.
6. W radiu ustaw **PC KEYING = DTR**: naciśnij **[FUNC]**, wybierz **CW SETTING → MODE CW → PC KEYING → DTR** i zapisz klawiszem **[FUNC]**. Program sam nie zmienia tego ustawienia.
7. Włącz moduł **CW**. Program sprawdza, czy wszystko jest w porządku.

**Co program robi sam:**

- Przy **włączeniu modułu CW** sprawdza w radiu ustawienie **PC KEYING**. Jeśli jest **DTR**, otwiera Port CW z wyłączonym DTR. Jeśli nie jest DTR (albo radio nie odpowiada), pokazuje komunikat z prośbą o ustawienie DTR, a nadawanie CW jest niedostępne do czasu ustawienia i ponownego włączenia modułu.
- Przy **wyłączeniu modułu CW** i przy zamknięciu programu puszcza DTR i zamyka Port CW. Ustawienia **PC KEYING** program nie zmienia ani przy włączaniu, ani przy wyłączaniu modułu.
- Gdy używasz innych programów niż sTRXdr, zaleca się wyłączenie **PC KEYING** (ustawienie **OFF**).
- **STOP TX**, limit czasu nadawania, ochrona SWR, wyłączenie modułu i zamknięcie programu zawsze puszczają DTR, więc radio nie zostaje na nadawaniu.

**Komunikaty przy włączaniu modułu CW:**

| Komunikat | Co zrobić |
|---|---|
| **Port CW: — Wybierz w ustawieniach Port CW – drugi port radia (Standard COM)** | Port CW nie jest wybrany. Wykonaj kroki 3–4 powyżej i włącz moduł CW ponownie. |
| **Nie można otworzyć portu … – zamknij inne programy używające tego portu** | Port jest zajęty przez inny program (np. logger albo program do CW) albo go nie ma. Zamknij tamten program, sprawdź kabel USB i wybór portu, potem włącz moduł CW ponownie. Ten sam komunikat pojawia się, gdy jako Port CW wybrano port CAT. |
| **PC KEYING: DTR Włącz w menu radia PC KEYING = DTR: [FUNC] → CW SETTING → MODE CW → PC KEYING → DTR. Jeśli radio pracuje też z innymi programami, po skończonej pracy w sTRXdr wyłącz PC KEYING (OFF). Jeśli używasz tylko sTRXdr, może zostać włączone.** | PC KEYING w radiu nie jest ustawione na DTR albo radio nie odpowiedziało na odczyt. Ustaw PC KEYING = DTR w menu radia, sprawdź połączenie CAT i włącz moduł CW ponownie. |

#### 17.1.4 Ustawienia CW
Przycisk **Ustawienia CW** (albo ⚙ Ustawienia → **CW / FT8 / PSK31 / SSTV conf**) pokazuje listę ustawień radia, które moduł zmienia. Możesz dodać/zmienić pozycję, **Zapisz** (na stałe) albo **Domyślne**.

#### 17.1.5 Rozmowa z kolegą
Moduł nadaje się do swobodnej rozmowy: piszesz zdania i Enter — tekst jest dzielony na części do 50 znaków i nadawany po kolei. Polskie litery są zamieniane na łacińskie (Ą→A, Ł→L itd.).

**Uwaga:** dekoder działa dobrze na czystych i średnich sygnałach; przy bardzo słabych (w szumie) myli się częściej — wtedy pomóż sobie filtrem (BPF CW w AUDIO) i węższym filtrem radia.

#### 17.1.6 Plan pasma, dekoder i słabe sygnały

- **Zmiana częstotliwości wg planu pasma jest domyślnie wyłączona.** Wejście do modułu CW i wyjście z niego **nie przestawia** Twojej częstotliwości — stroisz sam i po wyłączeniu modułu zostajesz tam, gdzie jesteś. Chcesz, by moduł ustawiał początek podpasma CW? Włącz tę opcję w **Ustawieniach CW**.
- **Pre-roll:** dekoder trzyma w pamięci ostatnie **ok. 1,5 s** dźwięku. Gdy złapie ton, **dekoduje wstecz** — nie gubi pierwszych znaków wywołania.
- **Szybka zmiana tonu:** po przestrojeniu (klik w widmo, zmiana QRG) dekoder od razu szuka nowego tonu.
- **Tryb słabych sygnałów:** progi wykrywania liczone względem szumu (SNR) i szerszy zakres tonu. Włącz, gdy stacja ledwo słychać; przy mocnych sygnałach zostaw wyłączony.
- **Przed / Za filtrem** — skąd dekoder bierze dźwięk: **przed** filtrami programu (BPF, NR z zakładki AUDIO) czy **za** nimi. Dotyczy **filtrów programu**, nie filtrów radia. Domyślnie „przed” (pełny sygnał); „za” wybierz, gdy węższy filtr programu pomaga odciąć sąsiednią stację.
- Przy bardzo słabych sygnałach pomaga węższy filtr w radiu i zgodność tonu (ton boczny radia = ton w dekoderze).
- **Szum i zaniki (3.2):** dekoder lepiej odróżnia znaki od szumu i nie gubi liter, gdy sygnał faluje (QSB). W samym szumie, bez stacji, nie wypisuje przypadkowych liter.
- **Farnsworth (3.2):** wiele stacji nadaje litery szybko, ale z wydłużonymi przerwami między nimi (np. 25 WPM z przerwami jak przy 15 WPM). Dekoder uczy się, jakie przerwy robi dana stacja, i dzięki temu dobrze stawia odstępy między wyrazami (dawniej taki tekst dzielił się na pojedyncze litery).
- **Tempo i odstępy nadawcy (3.6):** dekoder uczy się od nadawcy także przerw między literami i między wyrazami, a gdy szum ściągnie tempo za nisko, sam wraca do właściwego. Na mocnych stacjach jest dzięki temu dużo mniej znaków „_” i sklejonych liter. Przy głębokich zanikach sygnału błędy nadal się zdarzają.
- **Czytanie starszego tekstu (3.6):** gdy przewiniesz rozmowę w górę, widok stoi w miejscu, a nowy tekst dopisuje się na dole. Przewiń na sam dół, żeby znowu szedł za odbiorem. Tak samo działają PSK31, RTTY, FT8, FT4, tłumacz i dziennik Winlink.

---

### 17.2 FT8

![FT8](zrzuty/pl-ft8.png)

FT8 to emisja cyfrowa: stacje nadają na zmianę w 15-sekundowych okresach, a łączność to wymiana krótkich komunikatów (znak, lokator, raport, RR73). Program robi większość automatycznie.

#### 17.2.1 Przygotowanie (raz)
1. **Twoja stacja**: ⚙ Ustawienia → Stacja i QRZ → znak i lokator → Zapisz.
2. **Nadawanie z programu** włączone (rozdział 16.2) i **Wyjście do radia** = *Głośniki (USB Audio CODEC)*.
3. Komputer z Internetem — program sam sprawdza czas z serwerów **NTP** (w nagłówku FT8 widać „NTP ±0,0 s”) i liczy okresy według NTP, nie według zegara Windows. **Bez synchronizacji NTP program nie nadaje.**
4. W radiu: menu zgodnie z rozdziałem 5 (DATA MOD SOURCE ustawia moduł sam).

#### 17.2.2 Pierwsza łączność krok po kroku
1. Zakładka **EMISJE → FT8 → Włącz moduł**. Program zapamiętuje ustawienia radia i ustawia **Ustawienia FT8**: DATA-U, źródło modulacji DATA = USB, bez NB / DNR / DNF / NAR, PROC / COMP = 0, moc **40 W** (górny suwak MOC).
2. Ustaw pasmo i częstotliwość FT8 (dial USB): **1,840 · 3,573 · 7,074 · 10,136 · 14,074 · 18,100 · 21,074 · 24,915 · 28,074 · 50,313 MHz**.
3. Po 15–30 s pojawi się **lista dekodów**: czas UTC, dB (SNR), DT, Hz, komunikat i kraj. **Zielone** = CQ, **czerwone tło** = ktoś woła Ciebie, przygaszone = stacja jest już w logu.
4. **Odpowiedź na CQ:** włącz **Auto TX** i kliknij wiersz z CQ. Program ustawia korespondenta, wybiera właściwy okres i rozpoczyna sekwencję: Twój znak + lokator → raport → RR73 / 73. Znak trafia do logu z danymi korespondenta.
5. **Własne CQ:** włącz **Auto TX** i kliknij **CQ**. Samo CQ bez Auto TX niczego nie nada. Gdy ktoś odpowie, program prowadzi łączność.
6. **Auto TX** — gdy włączone, program nadaje sam w swoich okresach (tylko gdy spełnione są warunki z 17.2.3). **Stop TX** natychmiast przerywa.
7. **Wróć do CQ** — wraca do ostatniego wywołania CQ.
8. **Auto-log** — po RR73 / 73 QSO zapisuje się samo (emisja FT8, raporty, lokator).
9. Mały **wodospad 0–3 kHz** u góry pokazuje kanały; **kliknięcie** ustawia Twoją częstotliwość nadawania (**TX Hz**, najlepiej wolne miejsce). **parz. / nieparz.** — okres nadawania. **Od wersji 3.7:** przycisk **⇤** w nagłówku listy przenosi go na miejsce dużego wodospadu (FT8 i FT4): widać dłuższy czas i wolne miejsca, górny wykres zostaje, a lista łączności jest dłuższa. Widmo 3D jest na ten czas wyłączone i wraca razem z dużym wodospadem. Wysokość zmieniasz, przeciągając pasek między wykresem a wodospadem. Duży wodospad wraca po ponownym kliknięciu albo po wyłączeniu modułu; program pamięta wybór do następnego włączenia FT8/FT4.
10. **Makra**: CQ DX, CQ POTA, 73, RR73. Klik wstawia komunikat, **Shift+klik** go zmienia. **Mapa** pokazuje odebrane stacje na mapie świata.
11. **Wyłącz moduł** — radio wraca do ustawień fonii.

#### 17.2.3 Kiedy program nadaje automatycznie
Tylko gdy jednocześnie: nadawanie z programu jest włączone, **Auto TX** włączone, okno programu otwarte (audio), czas NTP zsynchronizowany, radio połączone, radio w trybie DATA, źródło modulacji DATA = USB, radio nie zgłasza wysokiego SWR. Jeśli któryś warunek nie jest spełniony, **pod listą dekodów widać powód**.

| Co widzisz | Co zrobić |
|---|---|
| nie nadaje po kliknięciu **CQ** | włącz **Auto TX** |
| nadał kilka razy i przestał | to koniec łączności albo 5 prób bez odpowiedzi — kliknij **Dalej** |
| „nadawanie wyłączone” | zgoda w ⚙ Ustawienia → **Nadawanie** |
| brak czasu NTP | internet; odznacz „Bez połączeń z internetem” w ⚙ Ustawienia → **Telefon / Internet** |
| radio nie w DATA / złe źródło modulacji | wyłącz moduł i włącz ponownie; sprawdź menu radia (rozdział 5) |
| TX świeci, ale moc wynosi 0 W | złe **Wyjście do radia** — 28.2 |
| pusta lista, choć na wodospadzie widać sygnały | 28.7 |
| nadawanie urywa się w połowie | okno programu się zacina — zamknij zbędne programy, użyj Chrome, zaktualizuj program (rozdział 24) |

#### 17.2.4 Watchdog i Auto TX — jak to działa
- **Przycisk „Dalej”.** Po każdej zakończonej łączności (RR73 / 73) automat **staje**, a przycisk **Dalej** obok Auto TX się podświetla. Kolejne CQ albo odpowiedź program nadaje **dopiero po naciśnięciu Dalej** (podświetlenie znika). Tak samo po **5 emisjach bez odpowiedzi** — sekwencja się zatrzymuje (pod listą: „brak odpowiedzi po 5 emisjach – sekwencja zatrzymana”) i czeka na Dalej. To wymóg przepisów: łączności nie mogą być w pełni bezobsługowe.
- **Watchdog obecności operatora.** Gdy przez ustawiony czas nie ma żadnej Twojej akcji w module FT8 (kliknięcie, klawisz, kółko myszy), nadawanie się wyłącza (pod listą: „brak akcji operatora przez N min – nadawanie wyłączone”). Czas: ⚙ Ustawienia → **CW / FT8 / PSK31 / SSTV conf** → **Watchdog operatora FT8 (min)**, 1–30, domyślnie 6.
- **Nie zostawiaj stacji na automatycznym nadawaniu (FT8 i inne emisje cyfrowe) bez nadzoru operatora.**
- **Każda Twoja akcja** (kliknięcie dekodu, CQ, Wróć do CQ, zmiana korespondenta) **zeruje licznik watchdoga**.
- Bezpieczniki pojedynczego nadawania nie zmieniają się: limit czasu, SWR, zgoda, **Stop TX**. Wyłączenie Auto TX albo modułu kończy nadawanie.

#### 17.2.5 Wskazówki
- Poziom **ALC** przy FT8 nie powinien przekraczać połowy — za mocny sygnał z komputera może się zniekształcać. **Od wersji 3.7** zmniejszasz go suwakiem **Poziom nadawania** pod przyciskiem **Stop TX** (wspólny dla FT8, FT4, PSK31, RTTY i SSTV; mikrofonu nie zmienia). Gdy ALC przekracza połowę, program pokazuje komunikat, a z włączonym **AUTO** sam ścisza sygnał przy nadawaniu; sam nigdy nie podgłaśnia. Ściszony poziom zostaje, także w przerwach między nadawaniami, aż do wyłączenia modułu. Od wersji 3.7.2 obok **AUTO** jest pole **max ALC** (10–95%, domyślnie 50): wpisz, do ilu procent ALC może dojść (gdy moc spada za bardzo, wpisz więcej, np. 80, i podnieś suwak); AUTO i komunikat działają dopiero powyżej tej wartości. W profilu Hamlib działa to tylko z radiem, które podaje ALC przez Hamlib: przy nadawaniu miernik **ALC** w programie musi się ruszać. **PROC LEVEL** trzymaj nisko (program ustawia go sam na najniższy poziom na czas pracy modułu). Po zamknięciu lub zmianie modułu poziom wraca do 100%. W starszych wersjach zmniejsz poziom modulacji USB w radiu (FT-710 USB MOD GAIN, IC-7300 USB MOD Level) albo moc.
- Wywołuj stacje z dobrym SNR. Nadawaj na wolnej częstotliwości.
- **Dwie rundy dekodowania (3.2):** po pierwszym przejściu program „odejmuje” odebrane stacje z nagrania okresu i szuka jeszcze raz — wtedy wychodzą słabe stacje schowane obok mocnych. W testach na 77 nagraniach: o ok. 13% więcej dekodów (ok. 70% tego, co dekoduje WSJT-X), żadna wcześniej odbierana stacja nie zginęła, a dekodowanie mieści się w czasie przed Twoim nadawaniem.
- **Raport SNR** (3.2) liczony jak w WSJT-X — także mocne stacje dostają prawdziwy raport (dawniej wszystkie silne miały ok. −08).

### 17.3 PSK31

![EMISJE — PSK31](zrzuty/pl-bok-psk31.png)

- **Tryb:** BPSK31 (domyślnie) albo **BPSK63**. **Włącz moduł** — jak w pozostałych modułach (DATA-U, źródło DATA = USB, bez NB/DNR/DNF/NAR, PROC/COMP = 0, moc 30 W).
- **Odbiór:** dekoder z automatycznym dostrajaniem (AFC). **Częstotliwość audio** (domyślnie 1000 Hz) ustawiasz w polu / klikając wodospad; wskaźnik **Sygnał** pokazuje SNR. **Squelch SNR** (domyślnie 6 dB) ukrywa tekst słabszy od progu; **pokaż wszystko** wyłącza ukrywanie.
- **Nadawanie:** wpisz tekst (1–500 znaków) i **NADAJ ⏎** (Enter); pole **Znak** i makra **CQ, ANS, RST, 73** wstawiają gotowe teksty; **Stop TX** przerywa. Program liczy czas tekstu — jeśli przekracza limit nadawania (domyślnie 180 s), odmawia. Odmawia też przy mocy powyżej **50 W** (PSK31 to emisja ciągła) i przy wysokim SWR. Makra tylko wstawiają tekst do pola — wysyła go dopiero **NADAJ**. **UR IMD** wstawia ocenę jakości sygnału korespondenta.
- Warunki jak w FT8: zgoda na nadawanie, tryb DATA, źródło DATA = USB, okno audio otwarte.
- Icomy nie mają osobnej emisji PSK31; program używa trybu USB-D i sygnału z komputera, więc obsługa jest taka sama.
- **Nie działa? Sprawdź:** nie ma tekstu — kliknij dokładnie w sygnał na wodospadzie, zmniejsz **Squelch SNR** albo włącz **pokaż wszystko**, sprawdź tempo (BPSK31 / BPSK63); nie nadaje — powód jest pod panelem, a moc musi być do 50 W; 0 W — 28.2.

### 17.4 SSTV

![EMISJE — SSTV](zrzuty/pl-bok-sstv.png)

- **Tryby:** Martin M1/M2, Scottie S1/S2/DX, Robot 36/72, PD50/90/120/160/180/240/290. Odbiór sam rozpoznaje tryb z nagłówka obrazu (VIS), a gdy nagłówka nie było (włączenie w trakcie obrazu, zanik) — z rytmu linii, po kilku sekundach. Ekran się wtedy czyści i obraz rysuje się od tego miejsca. Nieobsługiwany tryb program pokaże z nazwą i kodem.
- **Tryb** pod obrazem: zwykle **Auto**. Gdy rozpoznanie zawodzi, wybierz tryb ręcznie; po ponownym włączeniu modułu wraca Auto.
- **Radio:** moduł ustawia filtr 3000 Hz (Yaesu), a na 160, 80 i 40 m dolną wstęgę (DATA-L), bo tak nadaje się tam SSTV; wyżej DATA-U. Częstotliwości: 3,735; 7,165; 14,230 MHz. Po ręcznej zmianie pasma wyłącz i włącz moduł, żeby wstęga się zgadzała.
- **Odbiór:** *Włącz moduł* → obraz pojawia się na bieżąco. **Przerwij odbiór**, **Wyczyść ekran**. Gotowe obrazy trafiają do **Galerii** (zapis w `%APPDATA%\sTRXdr\sstv`); **Zaznacz wszystkie**, **Eksportuj PNG**, **Usuń zaznaczone**.
- **Nadawanie:** **Wybierz obraz…** → wybierz **tryb** → opcja **znak na obrazie** (wstawia Twój znak) → **Nadaj**; **Stop TX** przerywa. Obraz jest skalowany do rozmiaru trybu. Czas nadawania musi mieścić się w **limicie jednego nadawania** (Ustawienia → Nadawanie) — domyślnie 180 s. Gdy obraz trwa dłużej, program odmówi i poda czas. Dłuższe od 180 s są **Scottie DX (270 s), PD180 (188 s), PD240 (248 s) i PD290 (289 s)** — do nich zwiększ limit. Inne czasy: Martin M1 115 s, M2 59 s, Scottie S1 110 s, S2 72 s, Robot 36 i 72 — 37 i 73 s, PD50 51 s, PD90 91 s, PD120 127 s, PD160 161 s.
- Warunki nadawania jak w FT8 (DATA, źródło USB, SWR, zgoda). Moc domyślnie 25 W (SSTV nadaje ciągle ok. 2 minut).
- **Nie działa? Sprawdź:** nie ma obrazu — częstotliwość i wstęga (14,230 USB, 3,735 i 7,165 LSB), odbiór audio (7), ręczny **Tryb**; obraz jest skośny — dźwięk się zacina, zamknij inne programy; nie nadaje — wybierz obraz i sprawdź limit w ⚙ Ustawienia → **Nadawanie**.

### 17.5 FM 10 m

![EMISJE — FM 10 m](zrzuty/pl-bok-fm.png)

Moduł strojenia przemienników 10 m (IARU R1): **Kanał** (lista przemienników) albo ręcznie **Częstotliwość (MHz)**, **Przesunięcie** (kierunek) i **Odstęp (kHz)**, **Ton CTCSS (nadawanie)** (ENC). **Ustaw radio** zapisuje parametry w radiu, **Odczytaj** czyta je z radia. Moduł nie nadaje sam — nadajesz mikrofonem (rozdział 16).

- FT-710 i FTDX101D: przesunięcie przez ustawienia FM radia (FTDX101D: RPT SHIFT(28 MHz) — **do potwierdzenia**, jaką wartość zapisuje radio — ankieta F5).
- IC-7300, IC-7300MK2, IC-7610: przesunięcie przez **SPLIT** — radio nadaje na drugim VFO, program ustawia tam częstotliwość i FM, a po wyjściu przywraca — **do potwierdzenia** (ankieta F6).
- **Inne radio (Hamlib)**: przesunięcie przez **SPLIT** (odbiór na VFO-A, nadawanie na VFO-B) i ton CTCSS, jeśli radio i Hamlib to umieją (np. IC-725 nie ma tonu przez CAT). Gdy radio odmówi, program pokaże, co ustawić ręcznie. Przed włączeniem wybierz w radiu VFO-A. Po wyjściu program wyłącza SPLIT i przywraca VFO-A, ale VFO-B zostaje na częstotliwości nadawania. Nowa funkcja, jeszcze nie sprawdzona na prawdziwym radiu.

**Jak to działa po stronie transceivera:** po włączeniu modułu program zapamiętuje bieżącą częstotliwość i ustawienia. **Ustaw radio** zapisuje w transceiverze częstotliwość kanału (VFO-A), przesunięcie i ton; gdy kolejka poleceń CAT jest pełna, program pokazuje błąd, a nie pomija polecenia po cichu. Po wyjściu z modułu transceiver **wraca do częstotliwości i ustawień sprzed modułu**. Jeśli częstotliwość nie ustawia się na Twoim transceiverze, wyślij autorowi plik `sTRXdr-diag.txt` (24.3) — linie „UI cat FA…” pokazują, co program wysłał.

**Nie działa? Sprawdź:** przemiennik się nie otwiera — **Ton CTCSS**, kierunek i odstęp takie jak w opisie przemiennika; radio nadaje na częstotliwości odbioru — kliknij **Ustaw radio** jeszcze raz w odbiorze; nic nie słychać — pasmo 10 m może być zamknięte (9).

### 17.6 RTTY

EMISJE → **RTTY** (45,45 Bd, przesuw 170 Hz, kod ITA2). RTTY używa tych samych ustawień radia co PSK31 (DATA-U, modulacja z USB, pasmo 3000 Hz) — moduł przełącza radio sam i przywraca je po wyjściu.

1. **Włącz moduł**, kliknij środek sygnału na wodospadzie (dwa ślady Mark / Space).
2. Odebrany tekst pojawia się w oknie; **Jakość** pokazuje udział energii tonów. **Squelch** odrzuca śmieci przy słabym sygnale (0 = wyłączony).
3. **REV** — odwrócona polaryzacja (Mark ↔ Space), gdy tekst jest nieczytelny. **USOS** — po spacji powrót na litery (standard).
4. Nadawanie: wpisz tekst albo kliknij **makro** (prawy klik = edycja; `{MY}` = mój znak, `{DX}` = korespondent). Obowiązują watchdog PTT i limit czasu TX.
5. **Do logu** — zapis QSO z emisją RTTY (RST 599).
6. **Zaniki tonu (3.2):** gdy jeden z tonów (Mark albo Space) na chwilę słabnie albo znika (zaniki na długich trasach), dekoder sam się do tego dostosowuje (ATC) — mniej błędnych liter.
7. **Autotest** sprawdza sam dekoder, bez radia i bez nadawania. **Wyczyść** kasuje tekst. **Ustawienia radia** — co moduł zmienia w radiu.

**Nie działa? Sprawdź:** przypadkowe litery — kliknij dokładnie między dwa ślady, spróbuj **REV**, podnieś **Squelch**; stacja ma inne tempo lub przesuw niż 45,45 Bd / 170 Hz — program jej nie odbierze; nie nadaje — jak w FT8 (17.2.3), ale bez NTP i Auto TX.

### 17.7 Winlink

**Tylko Windows i Linux.** EMISJE → **WINLINK** — poczta radiowa przez **Pat** (klient) i **ardopcf** (modem ARDOP), pobierane na żądanie przyciskiem **Pobierz** do `%LOCALAPPDATA%\sTRXdr\winlink` (nie ma ich w instalatorze). Programy nie dotykają portu COM — strojenie i PTT idą przez sTRXdr (watchdog, limit TX 30 s na serię).

1. **Konto Winlink** zakłada się przy pierwszym połączeniu — najpewniej raz przez darmowy **Winlink Express** (znak, hasło, e-mail do odzyskiwania hasła, lokator) i jedną sesję **Telnet**. Potem to samo hasło wpisz w sTRXdr (**Hasło Winlink**).
2. **Ustawienia Winlink:** znak, lokator, bramka RMS, **Częstotliwość bramki (kHz)** — wpisz częstotliwość „dial” (DATA-U), czyli środek kanału minus 1,5 kHz. Bramkę możesz nazwać i zapisać (**Dodaj / Zapisz bramkę**), a potem wybierać z listy **Zapisane bramki**. **Pasmo ARDOP** — szerokość sygnału; węższe jest pewniejsze przy słabym sygnale. Na końcu **Zapisz**.
3. **Karta dźwiękowa radia** — wybierz z listy kart w komputerze. Karta ustawiona w AUDIO jako „Wyjście do radia” jest na początku listy ze znakiem **★ radio** i wybiera się sama, gdy nie zmieniałeś tego pola. Zależnie od radia i Windows jest to np. **USB Audio CODEC** albo **USB Audio Device**. Gdy karty nie ma na liście, wybierz **✎ Inna…** i wpisz fragment nazwy (Linux: także np. `plughw:1,0`; dziennik sesji pokazuje listę urządzeń, którą wypisuje ardopcf).
4. **Połącz:** *Telnet* (internet, bez radia — dobry pierwszy test) albo *ARDOP* (przez radio). Nową wiadomość piszesz przyciskiem **Napisz**; czeka w „Do wysłania” i wychodzi przy najbliższym połączeniu. Wiadomości: **Do wysłania**, **Wysłane**, skrzynka odbiorcza; **Pełny Pat ↗** otwiera pełny interfejs Pat.

Polskie litery w treści są zamieniane na łacińskie (Winlink używa ISO-8859-1). Inny moduł, wyłączenie modułu albo zamknięcie programu kończą Pat i ardopcf.

**Nie działa? Sprawdź:** najpierw połącz się przez **Telnet** — jeśli działa, konto i hasło są dobre; ARDOP nie odpowiada — inna bramka i pora dnia, częstotliwość „dial” (minus 1,5 kHz), karta radia, zgoda na nadawanie; błędy karty i konta — 28.17; szczegóły są w **Dzienniku sesji**.

---

### 17.8 FT4 (3.2)

**FT4** to szybsza siostra FT8: te same komunikaty (znak, lokator, raport, RR73), ale okresy trwają **7,5 s** zamiast 15 s, więc łączność jest dwa razy szybsza. Używana w zawodach i przy dobrych warunkach; sygnał jest szerszy (ok. 90 Hz) i potrzebuje trochę silniejszego odbioru niż FT8.

1. Zakładka **EMISJE → FT4 → Włącz moduł**. Program zapamiętuje ustawienia radia, ustawia je jak do FT8 (te same **Ustawienia FT8**: DATA-U, modulacja z USB, PROC wył., moc z ustawień modułu) i **przestraja radio na częstotliwość FT4 bieżącego pasma**: **3,575 · 7,0475 · 10,140 · 14,080 · 18,104 · 21,140 · 24,919 · 28,180 · 50,318 MHz** (na 160 i 60 m radio zostaje na swojej częstotliwości).
2. Panel FT4 wygląda i działa jak FT8 (17.2): lista dekodów, mały wodospad, **CQ**, **Auto TX**, **Dalej**, **Wróć do CQ**, **Stop TX**, TX Hz, okres parz. / nieparz., makra. Te same zabezpieczenia: zgoda na nadawanie, NTP, tryb DATA, watchdog emisji i obecności operatora.
3. Łączność zapisuje się w logu z emisją **FT4** (w pliku ADIF jako MFSK / FT4, jak wymaga standard).
4. **Wyłącz moduł** — radio wraca do ustawień i częstotliwości sprzed FT4. Włączenie FT8 (albo innego modułu) przy włączonym FT4 najpierw wyłącza FT4.

FT8 i FT4 korzystają z jednego panelu — zakładka, którą wybierzesz, decyduje, który moduł włącza przycisk **Włącz moduł**.

**Nie działa? Sprawdź:** tak samo jak w FT8 (17.2.3). Pusta lista mimo sygnałów: radio musi stać na częstotliwości FT4, a nie FT8.

### 17.8 METEO — mapy pogody i dalekopis pogodowy (od wersji 3.7.5)

Na falach krótkich służby pogodowe nadają **mapy pogody zamienione na dźwięk** (radiofaks) i **prognozy dalekopisem**. Program sam zamienia je z powrotem na obraz i tekst. Moduł **tylko odbiera**, niczego nie nadaje. Potrzebny jest CAT (6.2) i włączone audio (7).

1. EMISJE → **METEO** → kliknij częstotliwość przy stacji. Moduł się włączy, radio przestroi się samo (stoi 1,9 kHz niżej niż podana częstotliwość mapy, a 1,5 kHz niżej przy dalekopisie, tak ma być).
2. **Mapy pogody:** obraz rysuje się linia po linii, 2 linie na sekundę, cała mapa trwa zwykle kilka–kilkanaście minut. Między mapami są przerwy. Mapa odbierana od początku ustawia się sama i **zapisuje się sama** jako PNG; 📁 otwiera folder z mapami.
3. **⛶** pokazuje mapę na całym oknie, Esc wraca.
4. Włączyłeś w środku mapy i jest przesunięta? Kliknij **Lewy brzeg**, a potem miejsce na mapie, gdzie powinna się zaczynać. Pionowe linie są skośne? Popraw suwakiem **Pochylenie** (ustawienie jest pamiętane).
5. **Zapisz teraz** zapisuje także fragment mapy.
6. **Dalekopis pogodowy:** tekst pojawia się na bieżąco, na przykład prognoza wiatru i fal dla żeglugi. **Wyczyść** kasuje tekst.
7. Przyciemniona częstotliwość = według rozkładu stacja teraz na niej nie nadaje (godziny UTC w dymku). Przycisk **i** obok napisu „Mapy pogody” otwiera **rozkład godzin**: co i kiedy nadaje każda stacja, w UTC i w Twoim czasie, z zaznaczeniem, co leci teraz i co będzie następne.
8. **Wyłącz moduł** — radio wraca na poprzednią częstotliwość i emisję.

Niektóre mapy są nadawane bokiem, a czasem stacja wysyła pustą, białą mapę — to nie błąd.

**Nie działa? Sprawdź:** nic się nie rysuje albo sam szum — stacja ma przerwę albo nie dociera, wybierz inną częstotliwość (rano i wieczorem niższą, w dzień wyższą); na małym wodospadzie mapa leży między kreskami 1500 a 2300 Hz; w tekście przypadkowe litery — sygnał za słaby.

## 18. Zawody i Cabrillo

1. W logu na dole wybierz **ZAWODY** z listy (27 zawodów, m.in. CQ WW SSB/CW/RTTY, CQ WPX, ARRL DX, IARU HF, WAE, SP DX Contest, SP DX RTTY, EU HF Championship, Russian DX, RSGB IOTA, ARRL 10 m, CQ 160 m) albo „Zwykły log”.
2. Program podpowiada wymianę (raport + numer albo strefa / prowincja), sam numeruje QSO i sprawdza DUPE według zasad zawodów.
3. Po zawodach: zakładka **LOG** → **Cabrillo** — wpisz kategorię (operator, pasmo, moc, np. `SINGLE-OP ALL LOW`) i zapisz plik **Cabrillo 3.0** na Pulpit (18.1).

**Nie działa? Sprawdź:** numer się nie zwiększa — łączność musi być zapisana (**ZAPISZ**), a zawody wybrane z listy; „DUPE” — masz już tę stację na tym paśmie; organizator odrzuca plik — wpisz swój znak (⚙ Ustawienia → **Stacja i QRZ**) i właściwą kategorię.

### 18.1 Plik dla organizatora, gdy w logu są też zwykłe łączności

Nie musisz niczego usuwać ani zakładać osobnego logu. Przy każdej łączności program zapisuje nazwę zawodów wybraną w polu **ZAWODY** i po niej ją potem rozpoznaje.

1. **Przed pierwszą łącznością** wybierz zawody w polu **ZAWODY** na dole okna. Bez tego łączność zapisze się jako zwykła i nie trafi do pliku.
2. **Po zawodach** sprawdź, że w polu **ZAWODY** dalej są te same zawody.
3. Otwórz zakładkę **LOG**, kliknij **Cabrillo** i wpisz kategorię.
4. Na Pulpicie pojawi się plik `ZNAK-ZAWODY-DATA.cbr`. Program nigdzie go nie wysyła: sam wgrywasz go na stronie organizatora albo wysyłasz mailem, zależnie od regulaminu.
5. Ustaw **ZAWODY** z powrotem na „Zwykły log”, żeby następne łączności nie dostały nazwy zawodów.

**Do pliku wchodzą** łączności z wybranych zawodów z ostatniej edycji: 4 dni wstecz od ostatniej łączności w tych zawodach. Od wersji 3.7.5 plik możesz zrobić, kiedy chcesz; **w starszych wersjach zrób go najpóźniej 4 dni po zawodach**, bo liczy się tam od dziś.
**Nie wchodzą:** zwykłe łączności, łączności pobrane z QRZ, inne zawody i zeszłoroczna edycja.

Uwaga na pozycję „Zawody krajowe — numer + powiat (ogólne)”: dwa różne konkursy w ciągu 4 dni mają tę samą nazwę, więc trafią do jednego pliku. Przycisk **Cabrillo** nic nie wysyła na QRZ i niczego nie zmienia w logu.

### 18.2 Zawody a QRZ

To dwie osobne rzeczy: plik Cabrillo idzie do organizatora, a na QRZ idą zwykłe łączności z logu, także te z zawodów.

| Ustawienia → Stacja i QRZ | Co się dzieje z łącznością z zawodów |
|---|---|
| **Wysyłaj nowe łączności na QRZ same** wyłączone | nic nie wychodzi samo; wysyłasz przyciskiem **Eksport** |
| włączone, **także te z zawodów** zaznaczone (domyślnie) | wychodzi sama ok. minutę po zapisaniu |
| włączone, **także te z zawodów** odznaczone | zwykłe wychodzą same, te z zawodów czekają |

Ptaszek **także te z zawodów** jest od wersji 3.7.5; wcześniej łączności z zawodów wychodziły razem z innymi. Czekające łączności wyślesz po zawodach przyciskiem **Eksport** (przy wpisanym kluczu API wysyła na QRZ wszystko, czego tam jeszcze nie ma) albo zaznaczając ptaszek z powrotem. Po każdej zmianie kliknij **Zapisz**. LoTW, eQSL i Club Log mają własne ptaszki (14.1) i wysyłają też łączności z zawodów.

---

## 19. Praca przez internet: serwer i klient

### 19.1 Jak to jest zbudowane

Do radia jest podłączony **jeden komputer — serwer**. Tylko on rozmawia z radiem (CAT, dźwięk, widmo). Inne urządzenia łączą się z nim jako **klienci** i widzą to samo, co serwer:

| Rola | Co to jest | Co robi |
|---|---|---|
| **Serwer (przy radiu)** | komputer z kablem USB do radia, program w trybie *„przy radiu (serwer)”* (domyślny) | steruje radiem, nadaje audio, udostępnia okno klientom po zezwoleniu i PIN-ie |
| **Klient — drugi komputer** | drugi komputer z sTRXdr w trybie *„zdalny (klient)”* **albo** zwykła przeglądarka Chrome | pełne okno programu (te same funkcje), bez własnego połączenia z radiem |
| **Klient — telefon / tablet** | przeglądarka Chrome (Android) / Safari (iPhone), aplikacja uproszczona `…/m/` | częstotliwość, widmo, S-metr, PTT, DX, log |

Połączenie idzie przez **Tailscale** (prywatna sieć, bez otwierania portów w routerze) albo w domu przez Wi-Fi (LAN). **Dźwięk idzie przez komputer-serwer — okno programu na serwerze musi być otwarte.**

**Porty programu** (w kodzie): **8712** — okno programu na serwerze (tylko ten komputer; przez ten port działa `tailscale serve`), **8713** — dostęp z sieci lokalnej / adresu Tailscale (włączany tylko po zaznaczeniu „Zezwól na dostęp”, „Także w sieci lokalnej” i ustawieniu PIN). Uwaga: jeżeli ktoś podaje „port 8711” — w tej wersji takiego portu nie ma, obowiązują **8712 i 8713**. Gdyby port 8712 był zajęty, program użyje innego wolnego portu i napisze o tym w konsoli — wtedy `tailscale serve` musi wskazywać ten inny port.

### 19.2 Serwer — komputer przy radiu

1. Zainstaluj sTRXdr, podłącz radio, skonfiguruj CAT i audio (rozdziały 3–7). Sprawdź, że wszystko działa lokalnie.
2. ⚙ Ustawienia → **Telefon / Internet**:
   - zaznacz **Zezwól na dostęp z telefonu / Internetu**;
   - ustaw **PIN** (4–64 znaki) → *Ustaw PIN*;
   - *(opcjonalnie)* **Zezwól na nadawanie z telefonu** — **osobna zgoda**; wymaga też włączonego nadawania z programu (rozdział 16.2). Bez niej klient zdalny **nie nadaje**;
   - *(opcjonalnie)* **Oszczędny dźwięk dla telefonu** — mniejsze zużycie łącza;
   - *(opcjonalnie)* **Także w sieci lokalnej (Wi-Fi)** i port (domyślnie 8713) — dostęp w domu po adresie IP komputera;
   - **Zastosuj**. **Wyloguj wszystkie telefony** unieważnia wszystkie sesje.
3. Pole **Ten komputer: przy radiu (serwer)** (sekcja „Bezpieczeństwo i sieć”) zostaw bez zmian.
4. **Ważność sesji telefonu (dni)** — domyślnie 30. Po tym czasie klient poda PIN ponownie.

![Ustawienia — Telefon / Internet (serwer)](zrzuty/pl-ust-rem.png)

Każde połączenie spoza tego komputera wymaga **PIN-u** (sesja w ciasteczku). Połączenia pośrednie (np. `tailscale serve`) program rozpoznaje jako zdalne, więc też pytają o PIN.

### 19.3 Tailscale — krok po kroku

1. **Konto:** wejdź na https://login.tailscale.com i załóż darmowe konto (logowanie przez Google, Microsoft, Apple lub GitHub). Darmowy plan wystarcza.
2. **Komputer przy radiu:** pobierz Tailscale ze strony https://tailscale.com/download (Windows), zainstaluj i zaloguj się (ikona w zasobniku przy zegarze → *Log in*).
3. **Telefon / drugi komputer:** zainstaluj Tailscale (Google Play / App Store / Windows) i zaloguj się **tym samym kontem**. Na liście urządzeń (https://login.tailscale.com/admin/machines) zobaczysz oba z adresami **100.x.y.z** i nazwami.
4. **HTTPS (potrzebne dla mikrofonu telefonu):** w panelu https://login.tailscale.com/admin/dns włącz **MagicDNS** i **HTTPS Certificates**.
5. **Na komputerze przy radiu** otwórz Wiersz polecenia (cmd) i wpisz:

   `tailscale serve --bg 8712`

   Tailscale wypisze adres, np. `https://moj-pc.tail1234.ts.net/`. Sprawdzenie: `tailscale serve status`. Wyłączenie: `tailscale serve reset`. Adres Tailscale i ścieżkę folderu programu skopiujesz przyciskami **Kopiuj** w ⚙ Ustawienia → Telefon / Internet — wklej je w telefonie lub w Eksploratorze zamiast przepisywać.
6. **Adresy do użycia:**
   - **telefon:** `https://moj-pc.tail1234.ts.net/` (otwiera aplikację telefonu `/m/`; **tylko ten adres daje mikrofon telefonu**, bo wymaga HTTPS);
   - **drugi komputer w przeglądarce:** `https://moj-pc.tail1234.ts.net/?full=1` (pełne okno);
   - **adres IP Tailscale** komputera przy radiu (`tailscale ip -4` albo panel admin) z portem LAN: `http://100.x.y.z:8713/m/` — działa bez `tailscale serve`, ale **bez mikrofonu telefonu** (brak HTTPS); to także adres dla trybu klienta (19.5).
7. **Bezpieczeństwo:** używaj `tailscale serve`, **nie** `tailscale funnel` (funnel wystawia usługę publicznie do całego internetu). Dostęp zawsze chroni PIN, a nadawanie wymaga osobnej zgody. Zalecany krótki czas sesji i silny PIN.

### 19.4 Telefon

![Telefon — pion](zrzuty/pl-tel-pion.png)

1. Otwórz adres Tailscale (`…ts.net/` — przekierowuje na `/m/`) → PIN.
2. Android (Chrome): ⋮ → **Dodaj do ekranu głównego**. iPhone (Safari): Udostępnij → **Do ekranu początkowego**.
3. Ekran: częstotliwość (**dotknij jej, żeby wpisać nową** — `14.250` to MHz, `14250` to kHz — i **OK**), S-metr, widmo i wodospad (przeciągnij lub dotknij = strojenie; dotknięcie spotu = strojenie + emisja), pokrętło, krok, emisje, pasma, karty DX / AUDIO / METRY / LOG / POZIOM, **PTT** (trzymaj). Widmo zajmuje górną, a wodospad dolną połowę wykresu.
   - Karta **POZIOM**: dwa duże suwaki na całą szerokość ekranu — **poziom widma** (przesuwa obraz w górę i w dół) i **zakres** (kontrast: im mniejszy, tym słabsze sygnały są wyraźniejsze). Widmo i wodospad zostają widoczne nad suwakami, więc zmianę widać od razu. Ustawienia są zapamiętywane.
4. **Menu ☰**: język interfejsu (9 języków), jasny/ciemny, lista wspierających, wygładzanie widma, „widmo domyślnie”, nie wygaszaj ekranu, zgoda na mikrofon, wyloguj.
5. **PTT** działa od pierwszego naciśnięcia: przy pierwszym dotknięciu telefon zapyta o mikrofon — zezwól. **Nadawanie z telefonu wymaga zgód z 19.2.** Przy zwolnieniu przycisku (albo utracie łącza) nadawanie kończy się samo (watchdog, 16.4). Na czas własnego nadawania odsłuch w telefonie jest wyciszany (bez opóźniania PTT) i wraca ok. 0,1 s po puszczeniu przycisku.
6. **Słabe łącze** (LTE): AUDIO → zaznacz **oszczędny dźwięk**. Widmo samo zmniejsza liczbę klatek przy wolnym łączu.
7. **SPAN pod widmem:** pasek `− [10k 20k 50k 100k 200k … 1M] +` — przyciski SPAN jak na komputerze (widoczne wg tych samych zasad co na PC, np. „wycinek” na FT-710). **−** zawęża, **+** poszerza o jeden krok; poniżej najwęższego SPAN (albo przy widmie z SDR) **−** / **+** zmieniają powiększenie programu ×2 / ×4 / ×8 (napis ×N przy kHz).

Zamiast przeglądarki możesz użyć **aplikacji na Androida** (rozdział 30).

![Telefon — poziom](zrzuty/pl-tel-poziom.png)
![Telefon — menu](zrzuty/pl-tel-menu.png)

### 19.5 Klient — drugi komputer

Są dwa sposoby; oba pokazują **pełne okno serwera** (widmo, sterowanie, log, moduły):

**A. Samą przeglądarką** (bez instalacji): na drugim komputerze z Tailscale otwórz w Chrome `https://moj-pc.tail1234.ts.net/?full=1` i podaj PIN. Dźwięk i mikrofon działają przez przeglądarkę (HTTPS).

**B. Programem sTRXdr w trybie klienta** (wygodny skrót, własna ikona):
1. Zainstaluj sTRXdr na drugim komputerze (instalator, rozdział 3). Wybór radia na tym komputerze nie ma znaczenia — klient nie łączy się z radiem.
2. Uruchom program → ⚙ Ustawienia → **Telefon / Internet** → sekcja **Bezpieczeństwo i sieć**.
3. **Ten komputer:** wybierz **zdalny (klient)**.
4. **Adres serwera:** wpisz adres komputera przy radiu, zaczynający się od `http://` albo `https://`, np. `http://100.101.102.103:8713` (adres IP Tailscale i port LAN z 19.2) **albo** `https://moj-pc.tail1234.ts.net` (adres z `tailscale serve`).
5. **Zastosuj** i **uruchom program ponownie** (zmiana trybu działa dopiero po restarcie).
6. Po starcie klient **nie łączy się z radiem** (autołączenie CAT jest wyłączone) i otwiera w przeglądarce pełne okno serwera (`adres/?full=1`). Podaj PIN. Nadawanie zgodnie z ustawieniami serwera (osobna zgoda dla zdalnych klientów).
7. **Powrót do pracy przy radiu:** w tym samym miejscu wybierz *przy radiu (serwer)*, Zastosuj i zrestartuj program.

![Ustawienia — tryb klienta](zrzuty/pl-ust-rem-klient.png)

**Zaufane proxy (X-Forwarded-For)** — tylko dla zaawansowanych (własny reverse proxy); domyślnie wyłączone, nie włączaj bez potrzeby. **Bez połączeń z internetem** — wyłącza klaster, PSKR, kulę DX, QRZ, HamQTH, pogodę, przekład w tłumaczu, aktualizacje i NTP (FT8 przestanie nadawać bez NTP).

### 19.6 Najczęstsze kłopoty z pracą zdalną

| Objaw | Co zrobić |
|---|---|
| Telefon: „Mikrofon wymaga HTTPS” | Użyj adresu `https://…ts.net/` z `tailscale serve` (nie adresu IP z portem 8713). |
| Telefon: brak dźwięku / przerywa | Okno programu na serwerze musi być otwarte; włącz „oszczędny dźwięk”. |
| Nie ma strony | Tailscale działa na obu urządzeniach (to samo konto)? `tailscale serve status` na serwerze. Zaznaczone „Zezwól na dostęp” i ustawiony PIN? |
| Prosi o PIN w kółko | Sesja wygasła lub „Wyloguj wszystkie telefony” — wpisz PIN ponownie. |
| Klient nadal pokazuje wersję telefonu | Dodaj `?full=1` do adresu w przeglądarce. |
| Klient nie nadaje | Brak zgody na nadawanie z telefonu / zdalnie, albo nadawanie z programu wyłączone na serwerze (Ustawienia → Nadawanie). |
| Klient nie widzi swojego radia | Tryb klienta nie łączy się z radiem — to normalne; widok jest z serwera. |

---

## 20. Ustawienia — wszystkie karty

Wpisane, ale jeszcze niezapisane pola zostają na miejscu, dopóki nie klikniesz **Zapisz** albo nie zamkniesz okna Ustawień (3.6).

| Karta | Co zawiera |
|---|---|
| **Radio** | Wybór radia i **Zapisz i zastosuj** (4.3), profil Hamlib z modelem, portem i PTT (4.6), **profile radiostacji** (4.3), adres CI-V (Icom), źródło widma i jego ustawienia (12), folder z bibliotekami FTDI (FT-710: 3.3). |
| **CAT** | Port i **↻**, prędkość, bity stopu, RTS, łącz automatycznie przy starcie, **Połącz CAT / Rozłącz** (6.2), **Ustaw zegar radia** (20.3); niżej **Serwer CAT** dla JTDX i innych programów (6.3) oraz **Rotor** (6.4). |
| **Audio** | Wejście odbioru (karta radia), wyjście (Twoje głośniki), **Wyjście do radia** (to samo pole co w karcie Nadawanie), start odbioru przy uruchomieniu, wyciszanie przy nadawaniu (7). |
| **Nadawanie** | Zgoda na nadawanie, limit czasu (10–900 s), ochrona SWR i jej próg, mikrofon komputera, wyjście do radia, test mikrofonu, pasmo audio TX (16.2). |
| **PTT i skróty** | klawisz PTT (klawiatura, mysz, pedał), tabela skrótów, praca PTT podczas pisania w polach (16.2, 22). |
| **Klaster** | Źródła spotów: Telnet (węzeł z listy albo **Dodaj węzeł (host:port)**), DX Summit, HamQTH, Spothole; z ilu ostatnich minut pokazać spoty; **Zapisz i połącz** (13.1). Spot wysyła tylko przycisk **Spot** przy logu, po potwierdzeniu (14). |
| **Telefon / Internet** | dostęp, PIN, nadawanie z telefonu, oszczędny dźwięk, sieć lokalna + port, wylogowanie; **Ten komputer: serwer / klient**, adres serwera, zaufane proxy, ważność sesji, „bez połączeń z internetem”, lista serwerów, z którymi program się łączy. |
| **Wygląd** | Kolory, jasność, kolor czcionki, wielkość VFO, tło wodospadu, skala okna, dymki, opcje widma, format godziny, **Oszczędzaj procesor**, **Ukryj widmo i wodospad**, **Zeruj wygląd** — każda opcja opisana w 12.5. |
| **Stacja i QRZ** | znak, lokator, imię; QRZ.com XML (login, hasło, Test), HamQTH, klucz API QRZ Logbook, wysyłanie nowych łączności na QRZ, wysyłanie logu do LoTW, eQSL i Club Log (14.1), liczba znaków we własnej bazie lokatorów (14.2), pogoda dla asystenta CW (wpisana ręcznie albo „automatycznie z mojego lokatora” z serwisu Open-Meteo.com: co godzinę, bez podawania znaku; bez świeżej pogody asystent ją pomija). |
| **CW / FT8 / PSK31 / SSTV conf** | Co moduły zmieniają w radiu (emisja, filtr, moc…), **Port CW** (FTDX101D i FTDX10: 17.1.3), **Watchdog operatora FT8 (min)** (17.2.4). **Domyślne** przywraca ustawienia programu. |
| **Kopie radia** | Kopie ustawień radia z datami: **Zrób kopię teraz**, **Przywróć**; niżej kopia ustawień programu w jednym pliku (21). |
| **Diagnostyka** | stan widma, wersja, zrzut ramek, „Kopiuj diagnostykę”, **Otwórz log (txt)** (jedyny dziennik programu `sTRXdr-diag.txt`), **Spakuj dziennik do wysłania** (ZIP, rozdział 24.3). |
| **Przydatne narzędzia** (3.6) | cztery darmowe strony SQ9TN z krótkim opisem i przyciskiem **Otwórz**: Droga do QSO (nauka telegrafii), Super Cluster (spoty DX), Feeder Trace (straty w torze antenowym), Widoczność anten (profil terenu). |
| **Kontakt / zgłoś błąd** | Adres autora sq9tn.cq@gmail.com, **Kopiuj diagnostykę** i **Napisz** (24.2). |
| **Problemy i rozwiązania** | Najczęstsze kłopoty; pełny opis w rozdziale 28. |
| **Kup kawę** | Podziękowanie dla autora (strona otwiera się w przeglądarce). |
| **Wersja** | Numer wersji, **Sprawdź aktualizacje**, **Sprawdź wersję z poprawkami**, sprawdzanie przy starcie, uruchamianie z systemem, anonimowe statystyki (rozdział 3.2, 20.1), lista **Wspierający projekt** i testerzy (20.2). |

![Ustawienia — Stacja i QRZ](zrzuty/pl-ust-st.png)

Wszystkie zmiany zapisują się **na stałe** (plik `sTRXdr.json` w `%APPDATA%\sTRXdr`).

**Nie działa? Sprawdź:** ustawienie się nie zapamiętuje — kliknij **Zapisz** albo **Zastosuj** w tej karcie; okna Ustawień nie widać całego — zmniejsz **Skalę interfejsu** (12.5) albo przeciągnij okno za górny pasek; brakuje pola — pokazuje się tylko dla radia, które ma tę funkcję.

### 20.1 Język, aktualizacja, wersja z poprawkami, pomiar SWR

- **Język interfejsu** — lista w nagłówku okna: polski, English, Deutsch, العربية (układ od prawej do lewej), русский, italiano, français, español, português. Telefon ma ten sam wybór w menu ☰.
- **Kolor czcionki** — ⚙ Ustawienia → **Wygląd** → *Kolor czcionki*: paleta kolorów (biały, kremowy, bursztynowy, zielony, niebieski, różowy, fioletowy, szary; pierwsze pole = domyślny). W jasnym motywie kolor jest automatycznie przyciemniany dla czytelności. **Zeruj wygląd** przywraca domyślny.
- **Aktualizacja** — zakładka **Wersja** → **Sprawdź aktualizacje**: program sprawdza stronę strxdr.netlify.app; gdy jest nowsza wersja, pobiera instalator, uruchamia go i zamyka się. Nie działa w trakcie nadawania i tylko na komputerze z programem (nie z telefonu).
- **Wersja z poprawkami** (od wersji 3.7) — zakładka **Wersja** → **Sprawdź wersję z poprawkami**: najnowsze poprawki, zanim trafią do wersji publicznej. Program sam jej nie proponuje; po kliknięciu pokazuje numer i zmiany i pyta o zgodę. Przycisk **Wersja publiczna** otwiera stronę programu ze zwykłą wersją; możesz ją zainstalować w każdej chwili (ustawienia zostają). Na telefonie i zegarku plik APK instaluje się ręcznie.
- **Pomiar SWR w paśmie** — panel nadajnika, ramka *Pomiar SWR w paśmie*: **przytrzymaj** przycisk, aż wykres dojdzie do końca pasma (nośna FM 5 W, jedno nadawanie, 41 punktów, ok. 7–10 s, twardy limit 30 s). Puszczenie przycisku przerywa pomiar; emisja, częstotliwość i moc wracają do poprzednich. **Zapisz PNG** zapisuje wykres.
- **Problemy i rozwiązania** — zakładka z najczęstszymi kłopotami (rozwijane pozycje); pełny opis w rozdziale 28.

---

### 20.2 Głośność, wspierający, dziennik

- **Podbicie głośności** — panel AUDIO, suwak pod głośnością (13.2). Zapis w ustawieniach panelu; domyślnie 0 dB.
- **Wspierający projekt** — ⚙ Ustawienia → **Wersja**: przewijana lista znaków osób, które postawiły autorowi kawę (znak albo imię, jak kto woli). Pod listą jest linia „Chcesz być na tej liście? Kliknij” z ikoną kubka — prowadzi do strony kawy (po polsku buycoffee.to – BLIK i przelew; w innych językach buymeacoffee.com). Ta sama lista jest w menu ☰ aplikacji na telefon.

![Ustawienia — Wersja](zrzuty/pl-ust-ver.png)

- **Dziennik diagnostyczny** — ⚙ Ustawienia → **Diagnostyka**: jeden plik `sTRXdr-diag.txt` (24.3).
- **Problemy i rozwiązania** — nowe wpisy: reset zasilania transceivera Yaesu (28.20) i uprawnienia w Linuksie (29.4).

---

### 20.3 Zegar radia, sprawdzanie przy starcie, watchdog, sweep

- **Ustaw zegar radia** — ⚙ Ustawienia → **CAT**, przycisk widoczny tylko dla radiów, które mają komendę DT w oficjalnej instrukcji CAT (FT-710, FTDX101D, FTDX10). Kliknięcie ustawia w radiu **datę i godzinę UTC z komputera** (komendy `DT0` i `DT1`). Działa tylko przy połączonym CAT i gdy radio nie nadaje; wynik pokazuje komunikat. Program **nie** ustawia zegara sam. Zadbaj, by zegar komputera był zsynchronizowany (NTP).
- **Sprawdzaj przy starcie** — ⚙ Ustawienia → **Wersja** (rozdział 3.2).
- **Watchdog operatora FT8 (min)** — ⚙ Ustawienia → **CW / FT8 / PSK31 / SSTV conf** (17.2.4).
- **Sweep S-metrem** — przyciski nad widmem, okienko ustawień, w telefonie zakładka SWEEP (12.3).

### 20.4 Ostrzeżenie o burzy (od wersji 3.7.2)

Gdy prognoza mówi, że w ciągu 2 godzin w Twojej okolicy może być burza, u góry okna (i na stronie w telefonie) pojawia się „⚡ Możliwa burza w okolicy ok. 16:30”. Godzina jest lokalna, z zegara komputera. Okienko stoi, aż zamkniesz je przyciskiem **✕**. Jedna burza to jedno powiadomienie.

1. Wpisz lokator: ⚙ Ustawienia → **Stacja i QRZ** → **Lokator**.
2. Tam też jest ptaszek **ostrzegaj, gdy zbliża się burza**. Jest włączony od początku; żeby wyłączyć, odznacz go.
3. Kliknij **Zapisz**.

**Ważne:** to tylko prognoza, nie wykrywanie piorunów. Burza może przyjść bez ostrzeżenia, a zapowiedziana może nie przyjść. Program nie chroni sprzętu: gdy słyszysz grzmoty albo wyjeżdżasz, odłącz antenę sam.

Prognozę daje serwis Open-Meteo.com, pytany co 15 minut. Dostaje położenie z lokatora zaokrąglone do ok. 10 km i cztery punkty wokół, bez znaku.

**Nie działa? Sprawdź:** lokator jest wpisany i zapisany; ptaszek jest zaznaczony; **Bez połączeń z internetem** jest wyłączone (19.5); program jest uruchomiony — zamknięty nie ostrzega. W aplikacji na Androida ostrzeżenie widać tylko przy otwartym ekranie programu, a na zegarku i w Android Auto go nie ma.

---

## 21. Kopie ustawień radia i przywracanie

- Przy każdym połączeniu z radiem (każde uruchomienie) program zapisuje **kopię ustawień radia z datą** (pozycje menu, które program może zmieniać). **Pierwsza kopia** = stan radia sprzed pierwszego użycia programu.
- ⚙ Ustawienia → **Kopie radia**: lista kopii, **Zrób kopię teraz**, **Przywróć** (z potwierdzeniem) — radio wraca do stanu z wybranej kopii.
- Moduły CW, FT8, PSK31, SSTV i FM 10 m zawsze przywracają ustawienia fonii po wyłączeniu. Jeśli program zostanie przerwany w trakcie (np. brak prądu), przywróci je przy następnym połączeniu.

![Kopie radia](zrzuty/pl-ust-bk.png)

**Kopia ustawień programu (3.6)** — na dole tej samej karty:

- **Zapisz na Pulpit** tworzy jeden plik `sTRXdr-ustawienia-….json`: radio, profile, wygląd, audio, pamięci i dane stacji. Przydaje się przy nowym komputerze albo przed większymi zmianami.
- **Wczytaj z pliku** przyjmuje taką kopię; nowe ustawienia działają **po zamknięciu i ponownym uruchomieniu programu**. Poprzednie zostają w pliku `sTRXdr-przed-wczytaniem.json` w folderze danych (rozdział 27).
- W kopii **nie ma** haseł, klucza QRZ, kodu PIN ani zgody na nadawanie — zostają takie, jakie są na danym komputerze. Log łączności kopiujesz osobno (Eksport ADIF).

**Nie działa? Sprawdź:** lista kopii jest pusta — połącz CAT i poczekaj chwilę, kopia robi się w tle; **Przywróć** nic nie zmienia — radio musi być w odbiorze; wczytane ustawienia nie działają — zamknij program i uruchom go ponownie. Kopii ustawień radia nie ma w profilu Hamlib.

---

## 22. Skróty klawiszowe

| Klawisz | Działanie |
|---|---|
| **Spacja** (lub przypisany) | PTT — trzymaj |
| F1–F4 | voice keyer |
| Esc | stop keyera / wyczyść log |
| ← → | strojenie o krok (Shift ×10) |
| ↑ ↓ | zmiana kroku (przy wybranej cyfrze VFO: zmiana tej cyfry) |
| kółko myszy | strojenie (widmo, wodospad, VFO) |
| Ctrl/Alt + klik w widmo | Split: VFO-B na tę częstotliwość |
| L | pole znaku w logu; Enter = zapisz |
| M | wycisz |
| N / A / B | NR AI / ANF / NB |
| R | nagrywanie odbioru |
| P | Peak Hold |
| ? | pomoc |

Skróty nie działają, gdy kursor stoi w polu tekstowym — kliknij puste miejsce w oknie. Klawisz PTT możesz zmienić, a działanie PTT podczas pisania włączyć w ⚙ Ustawienia → **PTT i skróty**.

**Własne skróty (od wersji 3.7.2).** W ⚙ Ustawienia → **PTT i skróty** jest tabela **Skróty do zmiany**: pasma, emisje, SPLIT, A⇄B, NB, DNR, AMP, ATT, AGC, WIDTH, głośność radia, widmo, moduły, zakładki oraz poziom nadawania emisji cyfrowych, AUTO i **max ALC**.

1. Kliknij pole obok funkcji. Pojawi się napis „Naciśnij klawisz…”.
2. Naciśnij klawisz, sam albo z **Shift** lub **Alt**. **Esc** = rezygnacja.
3. Gotowe, skrót działa od razu. **✕** usuwa klawisz, **Przywróć domyślne** wraca do tabeli powyżej.

Gdy klawisz jest zajęty, program powie, przez którą funkcję. Strzałek, Esc, Enter, Spacji, F1–F4, **?** i skrótów z Ctrl nie można przypisać. Nadawania nie da się tu przypisać do żadnego klawisza: włącza je tylko klawisz PTT i F1–F4. Skrót modułu otwiera jego zakładkę i włącza moduł, a drugie naciśnięcie go wyłącza.

*Nie działa?* Sprawdź, czy okno sTRXdr jest na wierzchu i czy kursor nie stoi w polu. Napis „teraz niedostępne” oznacza, że radio nie jest połączone albo nie ma tej funkcji; poziom nadawania zmienia się tylko przy włączonym module.

---

## 23. Ograniczenia poszczególnych transceiverów

Program ukrywa w interfejsie funkcje, których dane radio nie ma lub których nie da się bezpiecznie sterować z dokumentacji.

| Obszar | FT-710 | FTDX101D | IC-7300 |
|---|---|---|---|
| Połączenie | CAT, 38400, 2 bity stopu, Enhanced COM | CAT, 38400, 1 bit stopu, Enhanced COM | CI-V, 115200, 1 bit stopu, adres 94h |
| Widmo wbudowane | tak (FT4222, D2XX) | **nie** (brak widma po USB; płytka na gnieździe ACC: 12.8) | tak (CI-V, komenda 27), SPAN i CENTER / FIX z programu |
| Zewnętrzny SDR | tak (osobna antena lub rozgałęźnik z ochroną TX) | tak — **IF OUT 9,005 / 8,900 MHz** albo **RX OUT** | tak, ale radio **nie ma wyjścia IF ani RX OUT** — SDR wymaga osobnej anteny albo rozgałęźnika z ochroną przed nadawaniem |
| Sweep S-metrem | tak | tak | tak |
| Źródło modulacji z komputera (SSB) | MOD SOURCE = AUTO | SSB MOD SOURCE = REAR + REAR SELECT = USB (mikrofon radia wyłączony; do potwierdzenia) | DATA OFF MOD (do potwierdzenia) |
| Filtry / odbiornik | SHIFT, WIDTH, CONTOUR, APF, NAR, DNF, NB, DNR | SHIFT, WIDTH, CONTOUR, APF, NAR, DNF, NB, DNR, AGC z OFF/AUTO | **brak** SHIFT / Twin PBT, CONTOUR, APF, NAR; jest DNF (auto-notch), NB, NR; AGC tylko FAST/MID/SLOW |
| ATT / przedwzmacniacz | wg radia | ATT 6/12/18 dB, IPO / AMP1 / AMP2 | ATT 20 dB, P.AMP1 / P.AMP2 |
| FINE / FAST (krok) | tak | FINE tak, FAST nie | nie |
| PROC | PROC + P-EQ | PROC, AMC, EQ, TX BPF | PROC = COMP (poziom 0–10) |
| Moc | 5–100 W | 5–100 W | 2–100 W |
| CW tekst z klawiatury | do 50 znaków na komendę, STOP jest | do 50 znaków; **brak komendy STOP** (program przerywa przez chwilowe BK-IN OFF — do potwierdzenia) | do 30 znaków na komendę, STOP jest |
| Dwa odbiorniki | – | MAIN / SUB (VFO-A = MAIN, VFO-B = SUB), VC-Tune (eksperymentalne) | – |
| Zakres 11 m (27 MHz) | wg radia | wg radia | radio może nie nadawać poza pasmami amatorskimi — to ograniczenie radia |
| Meter VDD / IDD | tak | tak | tak |

**Radia FTDX10, FTDX3000, IC-7300MK2, IC-7610 i Hamlib (skrót):**

| Obszar | FTDX10 | FTDX3000 | IC-7300MK2 | IC-7610 | Hamlib |
|---|---|---|---|---|---|
| Połączenie | CAT, 38400, 1 bit stopu, Enhanced COM | CAT, 38400, 1 bit stopu | CI-V, adres B6h | CI-V, 115200, adres 98h | rigctld (własny lub host:port) |
| Widmo | **brak po USB** — płytka na gnieździe ACC (12.8) / zewnętrzny SDR (np. sprzętowe wyjście IF) / sweep | zewnętrzny SDR (IF / RX OUT) / sweep | z radia (CI-V 27) | z radia (CI-V 27) | brak — SDR / sweep |
| Uwagi | CW z klawiatury przez drugi port USB (17.1.3) | bez WIDTH, SHIFT, NAR, DNF, SPLIT i tekstu CW z programu | ATT 20 dB | ATT 6/12/18 dB; MAIN / SUB | podstawy zawsze; reszta przycisków zależnie od radia (4.6) |

**Yaesu FT-891:** CAT 38400, 1 bit stopu; widmo tylko z SDR albo sweep; bez WIDTH, SHIFT i tekstu CW z programu; ATT tylko OFF / ON; do emisji cyfrowych potrzebny osobny interfejs audio (4.6).

Wspólne ograniczenia:
- Program wysyła wyłącznie polecenia z oficjalnych instrukcji (biała lista) — to, czego nie ma w tabeli komend, nie jest dostępne.
- Dla FTDX101D i IC-7300 część wartości (skala S-metra, mierniki PO / SWR / ALC / COMP, zachowanie przy zmianie emisji) wymaga **potwierdzenia na radiu** — patrz ankiety (rozdział 26).
- Dwa programy z CAT tego samego radia naraz — nie (rozdział 4.4).

---

## 24. Tabela objawów i zgłaszanie problemów

Obszerny opis typowych kłopotów krok po kroku (objaw → przyczyna → naprawa) jest w rozdziale 28 na końcu instrukcji.

### 24.1 Tabela objawów

| Objaw | Co zrobić |
|---|---|
| CAT nie łączy | Włączyłeś radio **przed** programem? Port *Enhanced* (Yaesu) / CP210x (IC-7300); prędkość i bity stopu z rozdziału 6.2; w radiu CAT RATE / CI-V USB Baud Rate zgodne z programem; inny program (WSJT-X, HRD, wfview…) nie trzyma portu; sterownik CP210x bez żółtego wykrzyknika. |
| IC-7300: CAT łączy, ale widmo nie działa | CI-V USB Port = **Unlink from [REMOTE]**, CI-V USB Baud Rate = 115200 (rozdział 5.3). Program ostrzega przy „Link”. |
| FT-710: brak widma, „nie widzę FT4222” | SCU-LAN10 = ON, restart radia, przepięcie USB, zamknij wfview / 710 Console. Brak ftd2xx.dll / LibFT4222-64.dll: pobierz zip LibFT4222-v1.4.8, rozpakuj, skopiuj `LibFT4222-64.dll` z `imports\LibFT4222\dll\amd64` do `C:\Program Files\sTRXdr` (rozdział 3.3). |
| FTDX101D: brak widma | To oczekiwane — FTDX101D nie ma widma po USB. Użyj płytki na gnieździe ACC (rozdział 12.8), SDR (rozdział 12.3) albo sweepu. |
| SDR: „połączenie odrzucone” | Program sam uruchamia serwer i ponawia co 10 s. Zamknij inne programy SDR, wepnij odbiornik ponownie i kliknij **Uruchom ponownie** (12.3, 28.13). |
| SDR: widmo przesunięte / lustrzane | Zmień **Korektę (Hz)** albo zaznacz **widmo odwrócone**; sprawdź, czy tryb RF/IF zgadza się z kablem (RX OUT = RF, IF OUT = IF 9,005 / 8,900 MHz). |
| SDR: przesterowanie | Zmniejsz wzmocnienie, dodaj tłumik. |
| Brak dźwięku | Ustawienia → Audio: wejście USB Audio CODEC; AUDIO → Start; poziom wyjścia USB w radiu; nie wyciszone (M). |
| Słychać dźwięk podwójnie | Zamknij program przyciskiem „Zakończ” i uruchom ponownie. Jeśli używasz Edge, zainstaluj Chrome. |
| PTT nie nadaje | Panel TX pokazuje powód (nadawanie wyłączone, brak CAT, brak wyjścia do radia). Okno musi być aktywne. |
| Nadaje bez modulacji | Źródło modulacji w radiu (rozdział 5), wyjście do radia = Głośniki (USB Audio CODEC), poziom modulacji z USB. FTDX101D: SSB MOD SOURCE = REAR + REAR SELECT = USB. |
| FT8 / PSK31 / SSTV nie nadaje | Pod listą dekodów / panelem jest powód (NTP, tryb DATA, źródło modulacji ≠ USB, SWR, nadawanie wyłączone, Auto TX wyłączone). |
| Radio po wyłączeniu modułu nie wraca do poprzednich ustawień | ⚙ Ustawienia → Kopie radia → Przywróć (rozdział 21) i zgłoś (ZIP, 24.3). |
| 11 m: „Radio nie nadaje na tej częstotliwości” | Ograniczenie radia (poza pasmami amatorskimi), nie programu. |
| Oś widma przesunięta | Zrzut ekranu z ⚙ → Diagnostyka (oś) w CENTER i FIX i wyślij. |
| S-metr inny niż w radiu | Skala jest przybliżona — napisz, jakie wartości widzisz (S-metr radia vs program). |
| Windows Defender kasuje `sTRXdr.exe` | Fałszywy alarm — rozdział 25. |
| Transceiver Yaesu nie reaguje po długiej pracy komputera | Reset zasilania transceivera — rozdział 28.20. |
| Linux: brak dostępu do portu CAT lub widma | Grupa dialout, reguła udev — rozdział 29.4. |
| Linux: radio nadaje, ale bez modulacji; odsłuch i modulacja idą na głośniki komputera | Program otworzył się w Firefoksie. Zainstaluj Chrome albo Chromium i uruchom program ponownie — rozdział 29.1. |
| macOS: „nie można sprawdzić twórcy” przy pierwszym uruchomieniu | Pierwsze uruchomienie — rozdział 31.3. |
| macOS: brak portu CAT | Port `/dev/cu.SLAB_USBtoUART`, sterownik CP210x — rozdział 31.5. |
| macOS: brak mikrofonu / dźwięku | Zgoda macOS na mikrofon dla przeglądarki — rozdział 31.5. |
| macOS: brak widma FT-710 | Biblioteki FTDI (.dylib) — rozdział 31.5. |
| Aplikacja na Androida nie łączy się | Rozdział 30.6. |
| Zielony znak na widmie, a nie było powiadomienia | To normalne: kolor trwa tak długo jak spot, powiadomienie jest jedno — 12.4 i 13.8. |
| PSKR nic nie pokazuje | 13.7 — do wersji 3.6.1 przycisk **Włącz** nie działał. |
| JTDX / WSJT-X nie łączy się z sTRXdr | 6.3. |
| Zniknęło widmo, a są tam zakładki | Wyłącz **Ukryj widmo i wodospad** — 12.5. |
| Dziwne znaki zamiast polskich liter w logu lub na karcie QSL (np. „ChynÃ” zamiast „Chynów”) | Od wersji 3.7.5 program sam to naprawia przy starcie, a ucięte nazwy uzupełnia z QRZ (potrzebny klucz API, 14). Bez klucza wczytaj log z QRZ jeszcze raz przez Import. Kopia logu sprzed naprawy zostaje w folderze kopii. |
| Liczba krajów inna niż w QRZ albo Club Log | Wczytaj log jeszcze raz (Import albo **Pobierz z QRZ**) — 13.8. |
| Log nie wysyła się do LoTW, eQSL albo Club Log | 14.1, tabela komunikatów. |
| Coś innego | Zgłoś (24.2). |

### 24.2 Zgłaszanie problemów

⚙ Ustawienia → **Kontakt / zgłoś błąd** → **Kopiuj diagnostykę** → **Napisz** (otwiera program pocztowy z gotową wiadomością; wklej diagnostykę) do **sq9tn.cq@gmail.com**. Opisz krok po kroku, co kliknąłeś i co się stało.

### 24.3 Dziennik do wysłania

Program zapisuje **jeden dziennik diagnostyczny: `sTRXdr-diag.txt`**. To jedyny plik, który trzeba wysłać autorowi. Zawiera start programu (wersja, transceiver, port, katalog danych), ramki CAT (przez pierwsze 2 minuty po połączeniu oraz wszystkie błędy i zmiany częstotliwości), połączenia klientów, stan audio, zmiany ustawień (bez PIN-u, haseł i kluczy), co 5 minut stan programu (czas pracy, pamięć, liczba wątków) i błędy modułów.

**Gdy program się zawiesi**, sam dopisuje blok `=== ZAWIESZENIE ===`: co przestało odpowiadać (odczyt CAT, widmo, żądanie HTTP albo okno programu) i zrzut stosów wszystkich wątków. Ślad awarii programu jest dopisywany do tego samego pliku przy następnym uruchomieniu.

**Gdzie jest plik:** Windows — `%APPDATA%\sTRXdr\sTRXdr-diag.txt`; Linux — `~/.config/sTRXdr/sTRXdr-diag.txt`; macOS — `~/Library/Application Support/sTRXdr/sTRXdr-diag.txt`. Plik ma ok. 2 MB; starsza część jest w `sTRXdr-diag-1.txt` — jeśli istnieje, dołącz oba pliki.

**Jak wysłać:** ⚙ Ustawienia → **Diagnostyka**. **Otwórz log (txt)** otwiera plik, **Kopiuj folder** kopiuje ścieżkę folderu, **Spakuj dziennik do wysłania** zbiera dziennik w jeden plik **`sTRXdr-logi-RRRRMMDD-GGMMSS.zip`** w folderze `logi`, otwiera ten folder z zaznaczonym plikiem (w Linuksie sam folder) i nową wiadomość e-mail do autora. Przeciągnij plik do wiadomości, opisz problem i kliknij *Wyślij* (program sam niczego nie wysyła). Jeśli wiadomość się nie otworzy, okienko pokazuje adres z przyciskiem **Kopiuj adres**. **Otwórz folder dziennika** otwiera ten folder. **Hasła i klucze są w dzienniku zasłonięte** (`***`). Dołącz plik do maila i napisz, co kliknąłeś i o której godzinie wystąpił problem.

---

## 25. Gdy Windows Defender blokuje sTRXdr

sTRXdr jest programem otwartym (GPL-3.0), bez płatnego podpisu cyfrowego. Windows Defender czasem bierze niepodpisany plik `.exe` napisany w Go za zagrożenie i **kasuje `sTRXdr.exe` oraz skrót na pulpicie**. To **fałszywy alarm**, nie wirus w programie.

**Żeby znów uruchomić program:**

1. Otwórz **Zabezpieczenia Windows** → **Ochrona przed wirusami i zagrożeniami** → **Historia ochrony**.
2. Znajdź wpis o `sTRXdr.exe` (albo o skrócie) i wybierz **Zezwól** (przywrócenie pliku).
3. Dodatkowo możesz dodać wyjątek: w tej samej stronie **Zarządzaj ustawieniami** → **Wykluczenia** → **Dodaj wykluczenie** → folder `C:\Program Files\sTRXdr`.

**Zgłoś fałszywy alarm do Microsoftu** (pomaga też innym użytkownikom):

1. Wejdź na [https://www.microsoft.com/en-us/wdsi/filesubmission](https://www.microsoft.com/en-us/wdsi/filesubmission).
2. Zaloguj się kontem Microsoft.
3. Wybierz, że plik został **błędnie wykryty** (false positive / incorrect detection).
4. Wyślij plik `sTRXdr.exe` z tej wersji (z `C:\Program Files\sTRXdr`). W opisie napisz, że to konsola do transceiverów Yaesu FT-710, FTDX101D i Icom IC-7300, program SQ9TN, i że Defender usuwa go jako wirusa mimo że to fałszywy alarm.

---

## 26. Ankiety dla testerów

Dla testerów FTDX101D i IC-7300 przygotowano **cztery pliki z pytaniami** (po jednym dla radia i po jednym na język) — do otrzymania od autora:

- `sTRXdr-pytania-FTDX101D.txt` / `sTRXdr-questions-FTDX101D.txt` (PL / ENG),
- `sTRXdr-pytania-IC-7300.txt` / `sTRXdr-questions-IC-7300.txt` (PL / ENG).

Otwórz plik w **Notatniku**, wpisz odpowiedzi po strzałce `->` (jeśli czegoś nie wiesz — „nie wiem”), zapisz i odeślij do SQ9TN (mail / komunikator). Do odpowiedzi dołącz **ZIP z dziennikiem** (24.3). Ankieta ma sekcje: A — radio i komputer, B — ustawienia w menu radia, C — połączenie, D — funkcje (OK / ŹLE / BRAK), E — moduły, F — rzeczy **do sprawdzenia na radiu** (to są pozycje „do potwierdzenia” z tej instrukcji), Z — na koniec. Testuj nadawanie na małej mocy (5–10 W) i na sztucznym obciążeniu.

---

## 27. Pliki programu, licencje

- Program: `C:\Program Files\sTRXdr` (`sTRXdr.exe`, `odinstaluj.exe`, folder `licencje`, ewentualnie `ftd2xx.dll` i `LibFT4222-64.dll` dla widma FT-710).
- Dane: `%APPDATA%\sTRXdr` — `sTRXdr.json` (ustawienia), `sTRXdr-log.json` (log łączności), `nagrania\`, `sstv\` (galeria SSTV), `kopie-ustawien-radia\`, `backup\` (kopie ustawień z aktualizacji), `logi\` (paczki ZIP do wysłania), `sTRXdr-diag.txt` (jedyny dziennik programu, 24.3).
- Profil okna Chrome: `%LOCALAPPDATA%\sTRXdr` (przycisk **Kopiuj** pokazuje ścieżkę); tłumacz mowy: `%LOCALAPPDATA%\sTRXdr\whisper` (model + whisper.cpp, licencja MIT; pobierane na życzenie).
- Eksport ADIF z logu: plik na Pulpicie (nazwa zaczyna się od `sTRXdr-log-…`) oraz kopie `sTRXdr-log-kopia-….adi`.
- sTRXdr: GPL-3.0. Składniki: RNNoise (BSD), ft8_lib (MIT), gorilla/websocket, go-serial, Go (BSD), cty.dat (AD1C); lista dawnych wypraw: CQRLOG (OK1RR, OK2CQR; GPL-2.0-or-later); mapa Ziemi w Kuli DX: NASA Blue Marble i Black Marble, granice Natural Earth (domena publiczna); zorza i dane o Słońcu: NOAA SWPC. Biblioteki FTDI (D2XX, LibFT4222): licencja FTDI, pobierane osobno. Szczegóły: folder `licencje`.
- Linux: program to jeden plik `sTRXdr-<wersja>-x86_64.AppImage` (w dowolnym folderze); dane w `~/.config/sTRXdr`, pobierane narzędzia w `~/.local/share/sTRXdr` (29.3). macOS: aplikacja `sTRXdr.app` w folderze Programy; dane w `~/Library/Application Support/sTRXdr` (31.4). Aplikacja na Androida przechowuje na telefonie tylko profile połączeń (adres i PIN).
- Kod źródłowy (GPL-3.0): https://github.com/TomNiedzielsky/sTRXdr
- Autor: SQ9TN, sq9tn.cq@gmail.com.

---

## 28. Rozwiązywanie problemów

Te same najczęstsze kłopoty są w programie: ⚙ Ustawienia → **Problemy i rozwiązania**.

Każdy problem opisano tak samo: **Objaw** (co widzisz) → **Przyczyna** (dlaczego) → **Jak naprawić** (krok po kroku). Zacznij od krótkiej kontroli z 28.1 — rozwiązuje większość kłopotów. Krótką tabelę objawów (SDR, widmo FT-710, S-metr…) i zgłaszanie problemów znajdziesz w rozdziale 24.

### 28.1 Pięć szybkich kontroli

1. **Kolejność:** najpierw włącz **radio**, potem uruchom program (4.1).
2. **Port COM:** ⚙ Ustawienia → CAT → właściwy port (Yaesu: *Enhanced*), żaden inny program go nie trzyma (28.4).
3. **Dźwięk:** wejście i **Wyjście do radia** = *USB Audio CODEC* (28.2, 28.6).
4. **Radio:** tryb DATA, źródło modulacji DATA = USB (rozdział 5).
5. **Zegar Windows** zsynchronizowany z internetem (28.7) i zgoda na nadawanie w ustawieniach (16.2).

### 28.2 Radio nadaje (świeci TX), ale moc wynosi 0 W w FT8 / PSK31

To **najczęstszy błąd** początkujących.

**Objaw:** w FT8 lub PSK31 program i radio pokazują nadawanie (TX świeci), ale wskaźnik mocy PO pokazuje 0 W, a ALC jest zerowe. Nikt Cię nie słyszy.
{: .sym }

**Przyczyna:** do radia **nie dociera dźwięk**. Najczęściej:
{: .cause }

- **Złe „Wyjście do radia”** — wskazuje monitor (np. „Audio dla wyświetlaczy”), głośniki komputera albo słuchawki zamiast **Głośniki (USB Audio CODEC)**. Błąd jest zdradliwy: wybór zapamiętuje się na stałe.
- W radiu **nie ma ustawionego źródła modulacji DATA = USB** (FT-710: *MODE PSK/DATA → MOD SOURCE*; FTDX101D: *DATA MOD SOURCE = REAR*, *REAR SELECT = USB*; IC-7300: *DATA MOD = USB*).
- **Wyciszony mikser Windows** albo suwak głośności urządzenia „USB Audio CODEC” na zero; **wzmocnienie TX** w programie na zero.

**Jak naprawić:**
{: .fix }

1. ⚙ Ustawienia → **Audio** (albo **Nadawanie**) → **Wyjście do radia** → wybierz **Głośniki (USB Audio CODEC)**. Nazwa bywa inna (np. „USB Audio Device”) — wybierz kartę o tej samej nazwie co wejście radia. Program ostrzeże, jeśli wybierzesz inną, i nie pozwoli nadawać FT8 / PSK31 na złą kartę.
2. Windows → **Ustawienia → System → Dźwięk → Mikser głośności**: sprawdź, czy Chrome (okno sTRXdr) nie jest wyciszony, a suwak urządzenia „Głośniki (USB Audio CODEC)” (*Właściwości*) nie stoi na 0 (zalecane 50–100%).
3. W radiu sprawdź źródło modulacji DATA (rozdział 5). Przy włączonym module program ustawia je sam — jeśli pod listą dekodów widać powód braku nadawania, usuń go.
4. W panelu TX sprawdź **Wzmocnienie** (nie 0). Test na sztucznym obciążeniu: nadaj w FT8 / PSK31 i patrz na **PO** i **ALC** — ALC powinno lekko drgać.

### 28.3 Puste listy kart dźwiękowych w sTRXdr

**Objaw:** listy wejścia i wyjścia audio są puste albo zawierają tylko „(auto)” / „(brak)”; brak „USB Audio CODEC”.
{: .sym }

**Przyczyna:** Chrome nie dostał zgody na mikrofon — **Windows blokuje dostęp aplikacjom klasycznym** (Chrome to aplikacja klasyczna) albo odizolowany profil programu **zapamiętał odmowę**. Bez zgody przeglądarka nie pokazuje nazw urządzeń audio.
{: .cause }

**Jak naprawić:**
{: .fix }

1. Windows → **Ustawienia → Prywatność i zabezpieczenia → Mikrofon**: włącz **Dostęp do mikrofonu**, **Zezwalaj aplikacjom na dostęp do mikrofonu** i **Zezwalaj aplikacjom klasycznym na dostęp do mikrofonu**.
2. W oknie programu kliknij ikonę **ustawień witryny / kłódki** (jeśli jest widoczna) i ustaw Mikrofon = **Zezwalaj**. Gdy wcześniej kliknąłeś „Blokuj”, odblokuj tutaj.
3. Odłącz i podłącz kabel USB radia (albo włącz radio ponownie), poczekaj, aż „USB Audio CODEC” pojawi się w Windows (Ustawienia → System → Dźwięk) i **odśwież** okno programu (**F5**).
4. Nadal pusto? Zamknij program przyciskiem **Zakończ** i uruchom ponownie przy włączonym radiu. Ostatecznie zamknij program i usuń folder `%LOCALAPPDATA%\sTRXdr\sTRXdr-browser` (profil okna; ustawienia programu zostają w `%APPDATA%\sTRXdr`), uruchom ponownie i zezwól na mikrofon.

### 28.4 Brak połączenia z radiem / błąd otwarcia portu COM

**Objaw:** „Połącz CAT” kończy się błędem, komunikat o zajętym lub niedostępnym porcie, częstotliwość nie reaguje.
{: .sym }

**Przyczyna:** (a) **inny program trzyma port** — s710dr, WSJT-X, FLDigi, HRD, wfview, N1MM; (b) wybrano port **Standard** zamiast **Enhanced** (Yaesu); (c) brak sterownika **Silicon Labs CP210x** (żółty wykrzyknik w Menedżerze urządzeń); (d) **zła prędkość**, bity stopu lub CAT RTS, albo (IC-7300) zły **adres CI-V** (domyślnie **0x94**).
{: .cause }

**Jak naprawić:**
{: .fix }

1. Zamknij **wszystkie** inne programy korzystające z radia (także w zasobniku przy zegarze i w Menedżerze zadań). Port trzyma naraz tylko jeden program.
2. Menedżer urządzeń → **Porty (COM i LPT)**: powinny być pozycje „Silicon Labs … CP210x”. Brak lub wykrzyknik → zainstaluj sterownik (6.1) przy odłączonym USB.
3. ⚙ Ustawienia → CAT: **Enhanced COM Port** (FT-710, FTDX101D) albo jedyny CP210x (IC-7300). Prędkość i bity stopu wg tabeli w 6.2: FT-710 38400 / 2 bity, pozostałe Yaesu 38400 / 1 bit, Icom 115200 / 1 bit — zgodnie z menu radia (5.1–5.3).
4. **IC-7300:** ⚙ Ustawienia → Radio → **adres CI-V = 94h** (jak w radiu: MENU → SET → Connectors → CI-V Address); CI-V USB Port = *Unlink from [REMOTE]*.
5. Wyłącz i włącz radio, wypnij i wepnij USB, kliknij **Połącz CAT**. Program sam ponawia próbę kilka razy — daj mu chwilę.

### 28.5 Połączenie CAT zrywa się w trakcie pracy (Serial port not found)

**Objaw:** po jakimś czasie, zwłaszcza **przy nadawaniu**, komunikat *Serial port not found* / utrata połączenia; program pokazuje „brak CAT”, choć radio działa.
{: .sym }

**Przyczyna:** (a) Windows **wyłącza port USB dla oszczędzania energii** („Selektywne wstrzymywanie USB” w planie zasilania); (b) **zakłócenia w.cz.**: przy nadawaniu moc wraca do komputera kablem USB bez rdzeni ferrytowych i na chwilę „zawiesza” mostek USB.
{: .cause }

**Jak naprawić:**
{: .fix }

1. Panel sterowania → **Opcje zasilania** → *Zmień ustawienia planu* → *Zmień zaawansowane ustawienia zasilania* → **Ustawienia USB → Ustawienie selektywnego zawieszania USB = Wyłączone**.
2. Menedżer urządzeń → *Kontrolery uniwersalnej magistrali szeregowej* → koncentratory USB → Właściwości → *Zarządzanie energią* → odznacz **Zezwalaj komputerowi na wyłączanie tego urządzenia…**.
3. Załóż na kabel USB **rdzenie ferrytowe** (najlepiej po obu końcach), użyj krótkiego, dobrego kabla; nie prowadź go równolegle do kabla antenowego. Sprawdź uziemienie stacji.
4. Test: obniż moc (np. 20 W). Jeśli rozłączanie ustępuje, przyczyną jest w.cz.
5. Po zerwaniu kliknij **Połącz CAT** (włączone „łącz automatycznie” zrobi to samo).

### 28.6 Brak dźwięku z radia, przesterowanie, pisk lub sprzężenie

**Objaw:** w AUDIO cisza mimo sygnałów; albo dźwięk trzeszczy / jest przesterowany; albo słychać **pisk** (sprzężenie, echo własnego dźwięku).
{: .sym }

**Przyczyna:** (a) jako wejście wybrano **„(auto)”** zamiast *USB Audio CODEC*; (b) w Windows włączone **„Nasłuchuj tego urządzenia”** dla mikrofonu USB Audio CODEC — dźwięk z radia wraca do głośników i do radia; (c) **za wysoki poziom wejścia** Audio w Windows lub **USB OUT LEVEL** w radiu.
{: .cause }

**Jak naprawić:**
{: .fix }

1. ⚙ Ustawienia → Audio → **wejście = Mikrofon (USB Audio CODEC)** (nie „(auto)”), potem AUDIO → **Start**; sprawdź, czy nie jest wciśnięte **Wycisz**.
2. Windows → *Ustawienia → System → Dźwięk → Więcej ustawień dźwięku → Nagrywanie* → *Mikrofon USB Audio CODEC* → Właściwości → karta **Nasłuchiwanie** → **odznacz „Nasłuchuj tego urządzenia”**.
3. Karta **Poziomy**: ustaw ok. **30–60%**; w **Zaawansowane** wyłącz „ulepszenia” i tryb wyłączny, jeśli dźwięk się zacina. Wskaźnik **WE** w programie ma pokazywać ok. −30…−10 dBFS; jeśli jest w czerwieni, obniż poziom w Windows albo USB OUT LEVEL w radiu (rozdział 7).
4. Nie ustawiaj radia jako **urządzenia domyślnego** Windows (dźwięki systemu poszłyby w eter) i nie wybieraj *Mikrofon (USB Audio CODEC)* jako „Mikrofon PC”.
5. Pisk przy nadawaniu: używaj słuchawek, żeby głośnik nie wracał do mikrofonu.

### 28.7 FT8 / PSK31 nie dekoduje, choć sygnały są na wodospadzie

**Objaw:** na wodospadzie widać prążki, lista dekodów jest pusta lub dekoduje bardzo mało.
{: .sym }

**Przyczyna:** (a) **zegar Windows rozjechany** — FT8 wymaga czasu z dokładnością **poniżej 1 s** (synchronizacja NTP); bez niej program nie nadaje, a dekodowanie jest słabsze; (b) **zła wstęga** — ma być **USB / DATA-U** (nie LSB, nie AM); (c) **zbyt wąski filtr w radiu** (np. 500 Hz) obcina pasmo FT8 (do 3 kHz); (d) zbyt cichy lub przesterowany dźwięk (28.6).
{: .cause }

**Jak naprawić:**
{: .fix }

1. Windows → *Ustawienia → Czas i język → Data i godzina* → włącz **Ustaw czas automatycznie** i kliknij **Synchronizuj teraz**. W nagłówku FT8 „NTP ±0,x s” ma być poniżej 1 s.
2. Ustaw w radiu emisję **USB / DATA-U** (po włączeniu modułu program robi to sam — sprawdź, czy ktoś jej nie zmienił ręcznie).
3. Poszerz filtr w radiu do co najmniej 2,4–3 kHz.
4. Wejście audio = *USB Audio CODEC*, poziom **WE** ok. −30…−10 dBFS. Filtry programu (NR AI, BPF, bramka VAD) nie mają wpływu na dekodowanie (13.2.1).
5. Dial na standardowej częstotliwości FT8 (17.2.2, krok 2).

### 28.8 CW: radio nie kluczuje / dekoder gubi początek / nie łapie słabych stacji

**Objaw:** (a) po „NADAJ” radio nie nadaje CW; (b) dekoder gubi pierwsze litery; (c) słabe stacje nie są dekodowane.
{: .sym }

**Przyczyna:** (a) w radiu wyłączony **BK-IN** (break-in); (b) dekoder potrzebuje chwili, by „złapać” ton, a ton w dekoderze nie zgadza się z odbieranym; (c) tryb słabych sygnałów jest wyłączony.
{: .cause }

**Jak naprawić:**
{: .fix }

1. Włącz w radiu **BK-IN** (po włączeniu modułu CW program ustawia go sam — sprawdź, czy nie został wyłączony).
2. Dostrój stację tak, by jej ton zgadzał się z tonem bocznym radia (CW PITCH) — klikaj w środek prążka na widmie.
3. Włącz **tryb słabych sygnałów** (17.1.6). Dekoder ma **pre-roll ok. 1,5 s**, więc po złapaniu tonu odzyskuje początek wywołania.
4. **Przed / Za filtrem** dotyczy **filtrów programu** (BPF / NR w AUDIO), nie filtrów radia. „Przed” = dekoder widzi pełny sygnał (domyślnie); „Za” = to, co słyszysz po filtrach.
5. Zawęź filtr w radiu (np. 250–500 Hz) i włącz BPF CW w AUDIO.
6. CW nadawane jest keyerem radia — sprawdź prędkość (WPM) i tekst w pamięci keyera.

### 28.9 PROC lub inne ustawienia radia po wyjściu z trybu cyfrowego są inne niż przed

**Objaw:** po wyłączeniu modułu FT8 / PSK31 / SSTV procesor mowy PROC, moc, emisja lub filtr nie wróciły do poprzednich wartości.
{: .sym }

**Przyczyna:** moduł cyfrowy na czas pracy zeruje PROC / COMP (celowo, dla czystego sygnału) i przywraca je **po zakończeniu nadawania**. Jeśli wyłączysz moduł **w trakcie nadawania (TX)**, radio odrzuca polecenie, a ustawienia wracają dopiero po chwili.
{: .cause }

**Jak naprawić:**
{: .fix }

1. **Poczekaj na odbiór (RX)** albo naciśnij **Stop TX**, i dopiero wyłącz moduł.
2. Jeśli ustawienia nie wróciły: włącz moduł i wyłącz go jeszcze raz, już w odbiorze.
3. Ratunek: ⚙ Ustawienia → **Kopie radia** → wybierz kopię sprzed pracy cyfrowej (program robi kopię przy każdym połączeniu) → **Przywróć** (rozdział 21).
4. PROC możesz też ustawić ręcznie w panelu TX.

### 28.10 Zdalny dostęp z telefonu przez Tailscale nie działa

**Objaw:** telefon nie otwiera strony programu, „nie można połączyć”, brak okna PIN.
{: .sym }

**Przyczyna:** (a) **Tailscale nie jest uruchomiony na obu urządzeniach** (komputer przy radiu i telefon) albo są na różnych kontach; (b) **zapora Windows** blokuje port **8713** (sieć domowa i adres 100.x.y.z); adres `…ts.net` tego portu nie używa; (c) wpisano **127.0.0.1** (adres „ten sam komputer” — na telefonie nie zadziała) zamiast adresu **100.x.y.z** lub nazwy `…ts.net` z Tailscale.
{: .cause }

**Jak naprawić:**
{: .fix }

1. Na obu urządzeniach otwórz Tailscale i sprawdź, czy są **zalogowane tym samym kontem** i połączone (https://login.tailscale.com/admin/machines).
2. W ⚙ Ustawienia → **Telefon / Internet** kliknij **Kopiuj** przy adresie Tailscale i wklej go w telefonie (nie przepisuj ręcznie). Używaj `https://…ts.net/` (z mikrofonem) albo `http://100.x.y.z:8713/m/`.
3. Na komputerze przy radiu w cmd: `tailscale serve --bg 8712`, potem `tailscale serve status` (19.3).
4. Zapora: gdy Windows pyta o dostęp, zezwól programowi **sTRXdr** w sieci prywatnej; albo *Zabezpieczenia Windows → Zapora → Zezwalaj aplikacji* → dodaj sTRXdr.exe; ewentualnie reguła dla portu 8713.
5. Komputer przy radiu **musi być włączony** z otwartym oknem programu; w ustawieniach zaznacz „Zezwól na dostęp” i ustaw PIN (19.2).
6. Telefon prosi o PIN w kółko → sesja wygasła; wpisz PIN ponownie.

### 28.11 „Popsułem kolory” albo interfejs zwolnił po wielu godzinach pracy

**Objaw:** napisy nieczytelne, dziwne kolory; albo po wielu godzinach pracy widmo i przyciski reagują wolno, dźwięk się zacina.
{: .sym }

**Przyczyna:** (a) eksperymenty z paletami i suwakiem jasności; (b) długa praca przeglądarki (pamięć, wiele otwartych okien, szybki wodospad ×3, duże uśrednianie).
{: .cause }

**Jak naprawić:**
{: .fix }

1. ⚙ Ustawienia → Wygląd → **Zeruj wygląd** — przywraca kolory i motyw. Ustawienia radia i log nie są ruszane.
2. **Odśwież okno** (**F5**) — zwalnia pamięć bez zamykania programu.
3. Sprawdź, czy ⚙ Ustawienia → Wygląd → **Oszczędzaj procesor** jest włączone, i wyłącz tam **Poświatę**. Zamknij zbędne okna Chrome i programy mocno obciążające procesor. Używaj wodospadu ×1; wyłącz NR AI, jeśli niepotrzebny.
4. Raz na dobę zamknij program przyciskiem **Zakończ** i uruchom ponownie.
5. Gdy problem wraca, wyślij autorowi dziennik diagnostyczny: plik `sTRXdr-diag.txt` leży w folderze danych programu (`%APPDATA%\sTRXdr`). Najprościej: ⚙ Ustawienia → **Diagnostyka → Spakuj dziennik do wysłania** (24.3). Hasła w dzienniku są zasłonięte.

### 28.12 Tłumacz mowy nie działa lub nie pobiera modelu

**Objaw:** po kliknięciu pobierania nic się nie dzieje, pojawia się błąd albo tłumacz nie pokazuje tekstu.
{: .sym }

**Przyczyna:** (a) **brak internetu** przy pierwszym pobraniu z Hugging Face / GitHub (albo włączone „Bez połączeń z internetem”); (b) **antywirus lub zapora** blokują pobranie albo kasują pobrany program (nieznany .exe); (c) **nie wybrano wejścia audio radia**; (d) za słaby komputer dla dużego modelu.
{: .cause }

**Jak naprawić:**
{: .fix }

1. Sprawdź internet (otwórz w przeglądarce https://huggingface.co). W ⚙ Ustawienia → Telefon / Internet **wyłącz** „Bez połączeń z internetem” na czas pobierania (bez internetu zobaczysz potem tylko tekst w oryginale, bez przekładu).
2. Zabezpieczenia Windows → Historia ochrony: jeśli skasowano plik z `%LOCALAPPDATA%\sTRXdr\whisper\`, wybierz **Zezwól** i dodaj ten folder do wykluczeń (jak w rozdziale 25), po czym pobierz ponownie.
3. Ustawienia → Audio → **wejście = USB Audio CODEC** i **Start** w AUDIO — tłumacz słucha tego dźwięku.
4. Uszkodzone pobranie: zamknij program, skasuj folder `%LOCALAPPDATA%\sTRXdr\whisper` i pobierz od nowa.
5. Za wolno: wybierz model mniejszy (ok. 75 MB), zamknij inne programy.

### 28.13 Zewnętrzny odbiornik SDR (RTL-SDR / SDRplay) nie uruchamia się

**Objaw:** widmo SDR się nie pokazuje; komunikat „połączenie odrzucone” (*actively refused*) albo serwer SDR się nie startuje.
{: .sym }

**Przyczyna:** (a) dla **RTL-SDR** brak sterownika **WinUSB** (instaluje go program **Zadig**); (b) **inny program SDR** (SDR#, SDRuno, HDSDR…) zajmuje urządzenie albo port 1234; (c) serwer SDR (*rtl_tcp* / *rsp_tcp*) nie działa; (d) SDRplay: brak SDRplay API.
{: .cause }

**Jak naprawić:**
{: .fix }

1. Zamknij **wszystkie inne programy SDR** — urządzenie obsługuje jeden program naraz.
2. **RTL-SDR:** uruchom **Zadig** → *Options → List All Devices* → „Bulk-In, Interface (Interface 0)” → sterownik **WinUSB** → *Replace Driver* (12.3). Odłącz i podłącz SDR.
3. ⚙ Ustawienia → Radio → źródło widma **Zewnętrzny SDR (rtl_tcp)** i **Model SDR** z listy. Program sam startuje dołączony serwer; gdy port jest zajęty, wybiera inny. Przycisk **Uruchom ponownie** zaczyna od nowa.
4. **SDRplay:** zainstaluj **SDRplay API** (ze strony producenta) i spróbuj ponownie.
5. Bias-T (zasilanie anteny przez kabel) program **zawsze wyłącza**, bo mogłoby uszkodzić wyjście radia. Antenę aktywną zasil osobno.
6. Widmo odwrócone lub przesunięte → *widmo odwrócone* / korekta (12.3, 24.1).

### 28.14 Okno się nie otwiera lub ustawienia audio „wróciły do domyślnych”

**Objaw:** po uruchomieniu nie ma okna; albo okno jest, ale audio i ustawienia wyglądają na domyślne.
{: .sym }

**Przyczyna:** (a) port **8712** jest zajęty (druga kopia programu lub inny program) — okno dostaje inny adres i przeglądarka traktuje go jak „nową stronę”; (b) brak Chrome / Edge; (c) wyczyszczono dane przeglądarki.
{: .cause }

**Jak naprawić:**
{: .fix }

1. Zamknij program przyciskiem **Zakończ** (także w zasobniku), poczekaj kilka sekund i uruchom **jedną** kopię.
2. Zainstaluj Chrome (zalecany); program używa go w osobnym profilu i **nie** czyści Twoich danych.
3. Wybierz ponownie audio (⚙ Ustawienia → Audio) — wybór zapisuje się od razu, a program odnajduje urządzenie po nazwie, także gdy Windows zmieni jego numer.

### 28.15 PTT nie nadaje albo radio nadaje bez modulacji

**Objaw:** przycisk PTT nic nie robi; albo radio nadaje, ale bez głosu.
{: .sym }

**Przyczyna:** nadawanie wyłączone w ustawieniach, brak CAT, brak wyjścia do radia, okno nieaktywne; w radiu złe źródło modulacji.
{: .cause }

**Jak naprawić:**
{: .fix }

1. Panel TX pokazuje **powód** — usuń go (zgoda na nadawanie: 16.2).
2. **Przytrzymaj** PTT (nie klikaj) — puszczenie lub utrata fokusu okna kończy nadawanie (to zabezpieczenie).
3. Brak głosu: wyjście do radia = *Głośniki (USB Audio CODEC)*, źródło modulacji w radiu (rozdział 5), „Mikrofon PC” to Twój mikrofon (nie USB Audio CODEC).
4. Nadawanie kończy się samo po limicie czasu (domyślnie 180 s) — to normalne; zwiększ limit w ustawieniach, jeśli trzeba.

### 28.16 Windows Defender kasuje program

Fałszywy alarm — jak przywrócić plik i dodać wyjątek: rozdział 25.

### 28.17 Winlink: „playbackdevice … not found” albo „AccountDoesNotExist”

<div class="sym" markdown="1">**Objaw:** w dzienniku sesji `ERROR: playbackdevice = 'USB AUDIO CODEC' not found` i ardopcf się zatrzymuje; albo `400 AccountDoesNotExist`.</div>
<div class="cause" markdown="1">**Przyczyna:** nazwa karty w „Karta dźwiękowa radia” nie pasuje do nazw w Windows (np. karta nazywa się *USB Audio Device*); konto Winlink jeszcze nie istnieje.</div>
<div class="fix" markdown="1">**Naprawa:** wybierz z listy kartę radia (**★ radio**) albo przez **✎ Inna…** wpisz z dziennika fragment nazwy wspólny dla wejścia i wyjścia radia (np. **USB Audio Device**), zapisz i włącz moduł ponownie. Konto załóż raz przez Winlink Express (Telnet) — 17.7. Telnet działa także bez karty dźwiękowej.</div>

### 28.18 Hamlib: brak połączenia z radiem

<div class="sym" markdown="1">**Objaw:** profil „Inne radio (Hamlib)” nie łączy się albo nie zmienia częstotliwości.</div>
<div class="cause" markdown="1">**Przyczyna:** nie pobrano Hamlib, zły numer modelu, port COM lub prędkość; port trzyma inny program; zewnętrzny rigctld nie działa pod podanym host:port.</div>
<div class="fix" markdown="1">**Naprawa:** kliknij **Pobierz Hamlib**, wybierz model z listy, sprawdź port i prędkość (jak w menu radia), zamknij inne programy CAT. Jeśli CAT działa, a radio odrzuca nadawanie — ustaw **PTT** na RTS albo DTR (4.6). Funkcje, których model nie obsługuje w Hamlib, program wyłącza i zapisuje jeden wpis w dzienniku.</div>

### 28.19 „Sprawdź aktualizacje” zgłasza błąd

<div class="fix" markdown="1">**Naprawa:** „Radio nadaje” — zakończ nadawanie. „Brak połączenia ze stroną programu” — sprawdź internet i spróbuj później. Gdy instalator się nie uruchomi, pobierz go ręcznie ze strony **strxdr.netlify.app** — ustawienia zostają.</div>

### 28.20 Transceiver Yaesu przestaje reagować po długiej pracy komputera

<div class="sym" markdown="1">**Objaw:** transceiver Yaesu jest wpięty kablem USB, komputer pracował długo bez włączania transceivera, a po jego włączeniu program nie łączy się z CAT albo nie ma dźwięku z karty USB.</div>
<div class="cause" markdown="1">**Przyczyna:** to problem sprzętowy Yaesu, nie programu. Gdy transceiver jest wpięty przez USB, a komputer pracuje dłuższy czas bez włączania transceivera, transceiver może wymagać resetu zasilania.</div>
<div class="fix" markdown="1">**Naprawa:** wyłącz zasilanie transceivera (wyłącznik albo odłączenie zasilacza) na chwilę i włącz je ponownie. Potem odśwież okno programu i połącz CAT (6.2). Jeśli to nie pomoże, odłącz i podłącz kabel USB. Ten sam wpis jest w ⚙ Ustawienia → Problemy i rozwiązania.</div>

### 28.21 Nie znalazłeś swojego problemu?

Zajrzyj do tabeli objawów (24.1). Jeśli to nie pomoże, zgłoś problem (24.2) i dołącz dziennik w ZIP (24.3) — napisz krok po kroku, co kliknąłeś i co się stało.

## 29. Wersja na Linuksa

Wersja na Linuksa działa tak samo jak na Windows: ten sam interfejs, CAT / CI-V, dźwięk z karty USB, widmo i wodospad, moduły, log, praca zdalna i aktualizacja. Różnią się tylko instalacja i uprawnienia do USB.

Wersja na Linuksa ma te same funkcje co wersja na Windows (od 3.2.0 bez oznaczenia beta). Błędy zgłaszaj autorowi (24.2) z dziennikiem `sTRXdr-diag.txt`.

### 29.1 Wymagania

- Komputer **x86_64** (bez Raspberry Pi) z systemem z biblioteką **glibc 2.34 lub nowszą**: Ubuntu 22.04+, Debian 12+, Fedora 35+ albo nowsze.
- Przeglądarka **Chrome, Chromium, Edge lub Brave** — program otwiera okno w trybie „--app”; gdy nie znajdzie żadnej z nich, otwiera domyślną przeglądarkę.
- **Zainstaluj Chrome albo Chromium** (np. Arch: `sudo pacman -S chromium`, Ubuntu/Debian: `sudo apt install chromium` albo Google Chrome ze strony Google). Bez nich program otworzy się w Firefoksie, a w sTRXdr 3.2.0 i starszych Firefox wysyła cały dźwięk tylko na **domyślną kartę** systemu: modulacja nie dochodzi do radia (nadaje bez dźwięku), a w głośnikach komputera może powstać sprzężenie. Od wersji 3.3.0 wybór kart działa także w Firefoksie, ale zalecany zostaje Chrome/Chromium.
- Transceiver z kablem USB. CAT to port `/dev/ttyUSB*` lub `/dev/ttyACM*` (program wykrywa go po VID/PID), dźwięk to karta USB transceivera widoczna w systemie.

### 29.2 Uruchomienie

1. Pobierz `sTRXdr-3.7.0-x86_64.AppImage` ze strony programu (strxdr.netlify.app).
2. Nadaj plikowi prawo uruchamiania: `chmod +x sTRXdr-3.7.0-x86_64.AppImage` (albo w menedżerze plików: Właściwości → Zezwól na wykonywanie pliku).
3. Uruchom: `./sTRXdr-3.7.0-x86_64.AppImage`. FUSE nie jest potrzebny.
4. Dalej tak samo jak w rozdziale 4: wybór transceivera, ⚙ Ustawienia → CAT (port, np. `/dev/ttyUSB0`) i Audio.

Program kończy pracę razem z zamknięciem swojego okna.

### 29.3 Gdzie są pliki

- Ustawienia, log QSO i dziennik (`sTRXdr.json`, `sTRXdr-log.json`, `sTRXdr-diag.txt`): `~/.config/sTRXdr`.
- Narzędzia pobierane przez program (np. Pat i ardopcf dla Winlink): `~/.local/share/sTRXdr`.
- Tłumacz mowy (whisper), `rigctld` (Hamlib) i `rtl_tcp` (RTL-SDR) program znajduje w systemowej ścieżce `PATH` — zainstaluj je z menedżera pakietów systemu.
- Dziennik do wysłania autorowi: `~/.config/sTRXdr/sTRXdr-diag.txt` (24.3).

### 29.4 Uprawnienia do USB

1. **Port CAT:** dodaj użytkownika do grupy `dialout`: `sudo usermod -aG dialout $USER`, potem wyloguj się i zaloguj ponownie (Arch i Manjaro: grupa `uucp`). Gdy brakuje uprawnień, program wpisuje tę podpowiedź w dzienniku i w oknie.
2. **Widmo FT-710** (układ FT4222, USB 0403:601C): utwórz plik `/etc/udev/rules.d/99-strxdr.rules` z linią:

   `SUBSYSTEM=="usb", ATTRS{idVendor}=="0403", ATTRS{idProduct}=="601c", MODE="0660", GROUP="plugdev", TAG+="uaccess"`

   Potem `sudo udevadm control --reload-rules && sudo udevadm trigger` i przepnij kabel USB transceivera.
3. **Biblioteka `libft4222.so`:** nie wolno jej rozpowszechniać razem z programem (licencja FTDI). Pobierz „LibFT4222 Linux” ze strony FTDI, rozpakuj i wskaż folder w ⚙ Ustawienia → Radio.
4. **Port zajęty mimo zamkniętych programów:** ModemManager bywa, że przejmuje `/dev/ttyACM*` — wyłącz go: `sudo systemctl disable --now ModemManager`.

Te same wskazówki są w ⚙ Ustawienia → Problemy i rozwiązania.

### 29.5 Aktualizacja i różnice względem Windows

- **Sprawdź aktualizacje** (⚙ Ustawienia → Wersja) pobiera nowy plik AppImage i podmienia bieżący.
- Sterowniki CP210x są częścią jądra Linuksa; instalator i sterowniki z rozdziału 6 nie są potrzebne. Do widma FT-710 potrzebna jest tylko biblioteka z 29.4.
- Port wirtualny (pty, socat, mostki) łączy się także bez linii modemu RTS/DTR.
- Winlink: Pat i ardopcf pobierane są w wersjach dla Linuksa jednym kliknięciem.

**Nie działa? Sprawdź:** program się nie uruchamia — prawo do wykonywania (29.2, krok 2) i glibc 2.34; CAT nie łączy — grupa `dialout` i ponowne zalogowanie (29.4); dźwięk nie idzie do radia — Chrome albo Chromium (29.1).

---

## 30. Aplikacje na Androida: telefon, Android Auto i Wear OS

Aplikacje **nie sterują transceiverem bezpośrednio**. Łączą się z programem sTRXdr na komputerze przy transceiverze (serwer, rozdział 19) przez Tailscale albo sieć domową i korzystają z tych samych zabezpieczeń: PIN-u i zgód na nadawanie. **Okno programu na komputerze musi być otwarte**, bo to ono dostarcza dźwięk.

### 30.1 Przygotowanie i instalacja

1. Na komputerze: ⚙ Ustawienia → **Telefon / Internet** — włącz dostęp z telefonu i ustaw PIN; Tailscale skonfiguruj według 19.3. Nadawanie z telefonu wymaga zgód z 19.2.
2. Pobierz `sTRXdr-android-3.7.0.apk` ze strony programu (Android 8.0 lub nowszy).
3. Zezwól na instalację spoza sklepu: Ustawienia → Aplikacje → Specjalny dostęp → **Instalowanie nieznanych aplikacji** → wybierz przeglądarkę albo aplikację Pliki → **Zezwól** (nazwy menu zależą od producenta telefonu).
4. Otwórz pobrany plik i zainstaluj aplikację.

### 30.2 Połączenie z programem

Przy pierwszym uruchomieniu wybierz **Profile → + Nowy** i wpisz: **Nazwa profilu**, **Adres (Tailscale / LAN)** — np. `100.x.y.z`, `komputer.tailnet.ts.net` albo `192.168.1.10` — oraz **PIN**; potem **POŁĄCZ**. Możesz mieć kilka profili (np. dom i wyjazd); **Usuń** kasuje profil. Po połączeniu otwiera się panel jak w 19.4, uzupełniony o funkcje z 30.3.

Gdy połączenie się nie uda, aplikacja pokazuje przyczynę, m.in.: „Tailscale na tym telefonie jest wyłączony” (przycisk **Otwórz Tailscale**), „Pod tym adresem nie odpowiada sTRXdr”, „Błędny PIN”, „Dostęp z telefonu jest wyłączony na komputerze”.

### 30.3 Funkcje aplikacji na telefonie

- **Odsłuch w tle** — dźwięk gra także przy wygaszonym ekranie i po przejściu do innej aplikacji. W powiadomieniu są przyciski **krok −**, **odbiór audio** (włącz / wyłącz), **krok +** i **Rozłącz**.
- **PTT pod przyciskiem głośności** — przytrzymaj przycisk głośności (góra lub dół); w menu ☰ jest przełącznik „PTT pod przyciskiem głośności” (domyślnie włączony). Nadajesz **tylko, dopóki trzymasz**; puszczenie przycisku, utrata łącza albo limit czasu TX przerywa nadawanie (watchdog programu na komputerze, 16.4). Telefon wibruje przy nadawaniu, a odsłuch w głośniku telefonu jest na ten czas wyciszony. Potrzebna jest zgoda na mikrofon (aplikacja zapyta przy pierwszym użyciu).
- **8 kroków strojenia:** 10 Hz, 50 Hz, 100 Hz, 500 Hz, 1 kHz, 5 kHz, 10 kHz, 100 kHz. Wybrany krok jest wspólny dla panelu, powiadomienia, Android Auto i zegarka.
- **Zwykłe zegarki** sterują przez przyciski multimedialne: następny / poprzedni = częstotliwość ± krok.
- Motyw ciemny lub jasny, 9 języków interfejsu (menu ☰), lista **Wspierający projekt** i stopka „powered by SQ9TN”.

Gdy nadawanie nie jest możliwe, aplikacja pokazuje powód: nadawanie wyłączone na komputerze lub z telefonu, brak CAT, zamknięte okno programu albo brak wyjścia do radia (⚙ Ustawienia → Nadawanie).

### 30.4 Android Auto

Aplikacja jest **aplikacją multimedialną**: w samochodzie pojawia się wśród aplikacji multimedialnych.

- **Odsłuch** transceivera; w opisie utworu są częstotliwość, emisja i S-metr.
- **Następny / poprzedni** zmienia częstotliwość o ± krok; akcje **Krok −/+** i **Pasmo −/+**; listy wyboru **kroku, pasma i emisji**.
- **Wyszukiwanie głosowe:** np. „20” (pasmo 20 m), „14.250” (częstotliwość), „USB” (emisja).
- **Nadawania nie ma** — ze względów bezpieczeństwa w czasie jazdy.

Ponieważ aplikacja nie pochodzi ze sklepu Google Play, trzeba włączyć nieznane źródła w Android Auto:

1. Na telefonie otwórz ustawienia Android Auto.
2. Przewiń do **Wersja** i dotknij jej **10 razy** (tryb programisty).
3. Menu (trzy kropki) → **Ustawienia programisty** → zaznacz **Nieznane źródła**.
4. Odłącz i ponownie podłącz telefon do samochodu.

### 30.5 Wear OS

1. Najpierw zainstaluj aplikację na telefonie (30.1) i połącz ją z programem.
2. Plik `sTRXdr-wear-3.7.0.apk` zainstaluj na zegarku przez **ADB** (na zegarku włącz Opcje programisty i debugowanie ADB, potem na komputerze `adb connect adres-zegarka:port` i `adb install sTRXdr-wear-3.7.0.apk`) albo aplikacją **Wear Installer**. Wymagany jest Wear OS 3 lub nowszy.
3. Zegarek łączy się z transceiverem **przez telefon** — nie potrzebuje własnego internetu, ale telefon musi mieć uruchomioną aplikację z aktywnym połączeniem. Bez telefonu zegarek pokazuje „Brak telefonu z sTRXdr”.
4. Ekran: częstotliwość, emisja i S-metr (od 3.6 porusza się płynnie). **Koronka lub bezel** zmienia częstotliwość o wybrany krok (z wibracją). **MENU:** krok, pasmo, emisja, odbiór audio. **PTT:** przytrzymaj przycisk — nadajesz tylko, dopóki trzymasz.

Aplikacja na Wear OS jest nowa. Jeśli coś nie działa na Twoim zegarku, zgłoś to autorowi (24.2) z nazwą modelu zegarka.

### 30.6 Najczęstsze kłopoty

- **„Tailscale na tym telefonie jest wyłączony”** — włącz Tailscale na telefonie (przycisk **Otwórz Tailscale**).
- **„Brak połączenia z komputerem”** — sprawdź, czy sTRXdr działa na komputerze, a telefon jest w tej samej sieci Wi-Fi albo w Tailscale (19.6, 28.10).
- **Nie ma dźwięku** — okno sTRXdr na komputerze musi być otwarte i z włączonym odbiorem.
- **„Błędny PIN” / „Za dużo błędnych PIN-ów”** — popraw PIN w profilu albo odczekaj chwilę.
- **PTT nie nadaje** — sprawdź komunikat i zgody z 19.2 oraz wyjście do radia (16.2).
- **Android Auto nie pokazuje aplikacji** — włącz „Nieznane źródła” (30.4).

---

## 31. Wersja na macOS

Wersja na macOS działa tak samo jak na Windows: ten sam interfejs, CAT / CI-V, dźwięk z karty USB, widmo i wodospad (także FT-710), moduły CW, FT8, FT4, PSK31, RTTY, SSTV i FM 10 m (bez Winlinka), log, praca zdalna i aktualizacja. To jedna aplikacja dla komputerów Mac z procesorem **Intel** i **Apple M**.

Wersja na macOS (od 3.2.0 bez oznaczenia beta) jest budowana tak samo jak pozostałe; autor nie ma Maca, więc szczególnie prosi o informacje, jak działa u Ciebie. Błędy zgłaszaj autorowi (24.2) z dziennikiem `sTRXdr-diag.txt` (31.4) i opisem modelu Maca oraz wersji macOS.

### 31.1 Wymagania

- **macOS 13 (Ventura) lub nowszy**, procesor Intel albo Apple M (M1, M2, M3, M4…).
- Przeglądarka **Chrome, Chromium, Edge lub Brave** — program otwiera okno w trybie „--app”.
- Transceiver z kablem USB.

### 31.2 Instalacja

1. Pobierz `sTRXdr-3.7.0-macOS.zip` ze strony programu (strxdr.netlify.app).
2. Rozpakuj zip i przeciągnij **sTRXdr** do folderu **Programy** (Applications). Aplikacja musi leżeć w Programach, a nie w Pobranych — inaczej nie zadziała wbudowana aktualizacja.

### 31.3 Pierwsze uruchomienie

Aplikacja nie ma płatnego podpisu Apple (Developer ID), dlatego macOS przy pierwszym uruchomieniu ostrzeże, że nie może sprawdzić twórcy.

1. **macOS 13–14:** kliknij aplikację **prawym przyciskiem → Otwórz → Otwórz**.
2. **macOS 15 i nowszy** (prawy klik już nie wystarcza): spróbuj otworzyć aplikację, zamknij komunikat przyciskiem **Gotowe** (nie „Przenieś do Kosza”), potem **Ustawienia systemowe → Prywatność i ochrona → Bezpieczeństwo → „Otwórz mimo to”** przy sTRXdr i potwierdź hasłem.
3. Albo w Terminalu: `xattr -dr com.apple.quarantine /Applications/sTRXdr.app` i otwórz normalnie.

Wystarczy raz; kolejne wersje pobrane przez wbudowaną aktualizację nie pytają ponownie. Dalej tak samo jak w rozdziale 4: wybór transceivera, ⚙ Ustawienia → CAT i Audio.

### 31.4 Gdzie są pliki

- Program: `/Applications/sTRXdr.app`.
- Ustawienia, log i dziennik diagnostyczny: `~/Library/Application Support/sTRXdr` (plik do wysłania autorowi: `sTRXdr-diag.txt`).
- Odinstalowanie: usuń `sTRXdr.app` z Programów i folder danych.

### 31.5 CAT, dźwięk i widmo

- **Port CAT:** transceivery z układem CP210x widać jako `/dev/cu.SLAB_USBtoUART` (FT-710 ma dwa porty — do CAT wybierz pierwszy, Enhanced). Port wybierasz w ⚙ Ustawienia → CAT. Na starszych wersjach macOS może być potrzebny sterownik CP210x ze strony Silicon Labs.
- **Mikrofon i dźwięk:** przy pierwszym starcie odbioru macOS zapyta o zgodę na mikrofon dla przeglądarki. Gdy jej nie dałeś: **Ustawienia systemowe → Prywatność i ochrona → Mikrofon** → włącz Chrome (albo inną używaną przeglądarkę).
- **Widmo FT-710 (FT4222):** biblioteki FTDI nie wolno dołączać do programu (licencja FTDI). Pobierz ze strony FTDI **LibFT4222 dla macOS** oraz bibliotekę D2XX (`libftd2xx.dylib`), rozpakuj do jednego folderu i wskaż go w ⚙ Ustawienia → Radio.

### 31.6 Aktualizacja i różnice względem Windows

- **Sprawdź aktualizacje** (⚙ Ustawienia → Wersja) pobiera nową wersję i podmienia aplikację w Programach.
- Instalator i sterowniki Windows z rozdziałów 3 i 6 nie są potrzebne.
- Winlink nie jest dostępny w wersji na macOS. Tłumacz mowy działa tylko wtedy, gdy sam zainstalujesz program `whisper-cli` (whisper.cpp) — sTRXdr pobierze wtedy model; nikt tego jeszcze nie potwierdził.
- Okno programu to okno przeglądarki; sTRXdr nie pokazuje własnej ikony w Docku.

**Nie działa? Sprawdź:** aplikacja się nie otwiera — 31.3; nie ma portu albo dźwięku — 31.5; aktualizacja nie działa — program musi leżeć w folderze Programy (31.2).

---

<div class="badge"><a href="https://www.qrz.com/db/SQ9TN">powered by <b>SQ9TN</b></a></div>
