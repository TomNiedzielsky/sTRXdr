# Spis wersji z poprawkami (między wydaniami publicznymi)

Dla Claude: przeczytaj przed budową każdej takiej wersji i dopisz ją **w tym samym commicie**, z którego powstaje.

## Zasady (Tomek 30.12.2026)
- Robimy je pod zgłoszenie konkretnej osoby, ale budujemy **od razu na wszystkie systemy z jednym numerem**.
- Jedna gałąź i jedna numeracja: każda wersja dostaje następny numer i **zawiera wszystkie wcześniejsze poprawki**, także te z innych systemów.
- Do pobrania jest zawsze tylko najnowsza. W opisie wymienić wszystko, co nowe od ostatniej wersji publicznej.
- Wychodzi sprawdzona i działająca; ludziom mówimy „wersja z poprawkami”, nie „beta”.
- Przed wydaniem publicznym przejść tabelę: co niepotwierdzone. Po wydaniu wpisać „weszło do”.

## Teraz do pobrania w wydaniu `fixes`
**3.7.5** (Windows, Linux, macOS; Android i Wear OS bez zmian, 3.7.0). Pierwsza wersja rozdawana przyciskiem w programie.

## Co mamy teraz (stan 31.12.2026, wszystko od 3.6.1) – aktualizować przy każdej poprawce
**A. Jest w 3.6.6 i ktoś potwierdził na swoim sprzęcie**
- Polowanie: dawne wyprawy bez numeru DXCC (Bogdan)
- FT-710: obraz w FIX stoi przy nadawaniu; suwak „Poziom nadawania” ręcznie; wodospad FT8/FT4 na dużym miejscu (Tomek)
- FT-991A przez Hamlib: „wskaźniki reagują” (Leszek; nie napisał które)
- Płynniejszy wodospad na IC-7610: „teraz wodospad tak nie skacze” (Jerzy SP7ISV 31.12, wieczorem); na IC-7300: „jest dobrze, chyba dobrze” (Bogdan 31.12, bez szczegółów)

**B. Jest w 3.6.6, czekamy na potwierdzenie**
- Tablica zakładek nie zasłania Ustawień (Łukasz SP7LK)
- Przyciski Hamlib: NB, DNR, AMP, ATT, AGC, SPLIT itd. (Leszek: „fajnie to działa”, bez listy przycisków)
- Płynny znacznik VFO w FIX i pasmo filtra na wodospadzie (Jerzy IC-7610, Bogdan IC-7300)

**C. Zrobione po 3.6.6, nie ma w żadnym instalatorze – wejdzie do następnej wersji**
- FT8/FT4 przez Hamlib: po odstrojeniu do skrzynki i powrocie gałką program zapamiętuje prawdziwą częstotliwość i nie przesuwa jej o 800 Hz; przy włączaniu zawsze ją wysyła (Leszek; odtworzone na udawanym radiu, u niego niepotwierdzone)
- FT-991A przez Hamlib: AUTO nie ściszało, bo ALC w programie dochodziło tylko do 27% (Leszek)
- Powiększone okno logu (i innych zakładek) nie wskakuje z powrotem do programu przy przesuwaniu (Jeff)
- Opcja „Ostry wodospad (bez wygładzania)”, Ustawienia → Wygląd, domyślnie wył. (pomysł Tomka po uwadze Jerzego)
- Zakładka PSKR: „Włącz” nic nie robił, od 3.2.0 u wszystkich (Tomek)

**D. Bez zmian w kodzie, czekamy na odpowiedź**
- Nic (Jeff 31.12: „All good now” – sprzężenie i godzina w logu)

## Po 3.7.5 (w kodzie, publicznie niewydane)

- Serwer CAT nie przyjmuje połączeń z przeglądarki: strona WWW otwarta na tym samym komputerze mogła przestroić radio, a przy zgodzie na TX nawet włączyć nadawanie (od 3.2.0, tylko przy włączonym serwerze CAT; odtworzone testem, nikt nie zgłaszał). JTDX, WSJT-X, Log4OM, okno programu, telefon i tryb klient/serwer bez zmian
- Makra CW: Shift+klik zmienia także nazwę przycisku, nie tylko tekst (życzenie Jerzego SP7ISV, Tomek 2.01.2027). 12 pól czeka na odpowiedź Jerzego
- Widmo w FIX spóźniało się o sekundę po zmianie SPAN, kliknięciu spotu i przełączeniu CENTER/FIX (Tomek 2.01.2027, FT-710; błąd od 3.7.0, `txfix.js`). Zmierzone na radiu Tomka: dane przychodzą po ok. 0,09 s, czekało okno
- Lista łączności na dole okna: przed godziną także data (02/01/27, w USA 01/02/27), lista szersza, bo „Eksport” przeszedł pod QRZ i Spot (Tomek 2.01.2027)

## Po 3.7.2 (w testowych 3.7.3 i 3.7.4, dla wszystkich od 3.7.5)

- HRD Logbook: gdy Logbook się zgłasza, a radio nie jest połączone, program łączy je sam (nie po „Rozłącz”); pod włącznikiem widać „radio NIE jest połączone”. Scott 2.01.2027 (FTDX10, HRD 6.10.0.677): „Logbook did not connect”; z jego dziennika: HRD łączył się i przysłał klik w spot, ale nie kliknięto „Connect CAT”, więc HRD dostawał częstotliwość 0. Niepotwierdzone u Scotta **Potwierdzone przez Scotta na 3.7.5 (2.01.2027)**
- Zakładka EMISJE → METEO: mapy pogody (radiofaks) i dalekopis pogodowy DWD, stacje z częstotliwościami do wyboru, tylko odbiór, mapy zapisują się same (Tomek 2.01.2027). Dekodery sprawdzone na nagraniu z FT-710 Tomka, zakładka na udawanym radiu; na żywo niesprawdzone
- METEO: przycisk „i” z rozkładem godzin wszystkich stacji, w UTC i w czasie komputera (Tomek 2.01.2027; `web/meteoplan.js`); dalekopis z Hamburga według nowszego planu nadaje całą dobę na wszystkich 6 częstotliwościach. od 3.7.5
- METEO włączone od razu kliknięciem częstotliwości poniżej 10 MHz wpadało w LSB zamiast DATA-U (Tomek 2.01.2027, 7880 kHz; po włączeniu modułu osobno jest dobrze); ciemny pasek przewijania listy logu. od 3.7.5
- SWR sweep: zjechanie kursorem z przycisku już nie przerywa, szybkie ponowne naciśnięcie rusza zamiast być odrzucone, powód końca jest w dzienniku (Tomek 2.01.2027; możliwa też uszkodzona myszka). od testowej 3.7.4
- SWR sweep przerwany i od razu powtórzony zostawiał radio na 5 W (dziennik Tomka 1.01.2027, 23:30:42, wcześniejsze wersje też); METEO nie rusza już mocy. od testowej 3.7.4
- Pola logu: Znak przy lewej krawędzi nad Imieniem, pola zajmują tylko tyle, ile trzeba, reszta szerokości dla listy łączności, dane stacji obok duplikatów (Tomek 2.01.2027); od testowej 3.7.4
- Lista łączności przy polach logu przewija się kółkiem przez cały log (Tomek 2.01.2027); od testowej 3.7.4
- LSB na 20 m i USB na 40 m po kliknięciu pasma (Tomek 2.01.2027, FT-710): wstęga idzie za pasmem przy przeskoku częstotliwością, pamięci QMB i wyjście z modułów nie psują pamięci pasma w radiu, przycisk pasma prostuje stary zły zapis. Sprawdzone na udawanym radiu, na prawdziwym nie
- Polskie i inne litery w logu z QRZ Logbook („Chynów” pokazany jako „ChynÃ�”, zgłoszenie Tomka 1.01.2027): odczyt, naprawa logu przy starcie i uzupełnienie uciętych nazw z QRZ. Na prawdziwym koncie QRZ niesprawdzone
- Statystyki: ile razy sprawdzono i zainstalowano wersję z poprawkami
- Log: po „Wyczyść” kursor wraca do pola Znak (Jerzy SP7ISV 1.01.2027)
- Plik Cabrillo: bierze ostatnią edycję zawodów także później niż 4 dni po nich, a bez łączności daje komunikat zamiast pustego pliku (pytanie Tomka 1.01.2027)
- Ptaszek „także te z zawodów” przy wysyłaniu na QRZ, domyślnie wł. (Tomek 1.01.2027)
- Opcja „Pokaż pola logu na środku” do zawodów, Ustawienia → Wygląd, domyślnie wł. (Jerzy i Tomek 1.01.2027)

## Po 3.7.0 (w wersji z poprawkami 3.7.2)
- Powiadomienia 🔔/🎯 stoją do ręcznego zamknięcia; ten sam znak raz na uruchomienie programu; inna stacja z tego samego kraju najwyżej co 10 min (Tomek 1.01.2027)
- Ostrzeżenie o możliwej burzy w okolicy lokatora z prognozy Open-Meteo, domyślnie włączone (Tomek 1.01.2027); sprawdzone z prawdziwą prognozą
- Pole „max ALC” przy AUTO w „Poziom nadawania” (Tomek 1.01.2027)
- Własne skróty klawiszowe w Ustawienia → PTT i skróty, także do „max ALC” (Tomek 1.01.2027)
- AUTO przy ALC ścisza płynnie, małymi krokami (Tomek 1.01.2027)
- AUTO przy ALC liczy tylko świeże odczyty z radia i nie ścisza poniżej potrzeby (Leszek 1.01.2027, FT-991A: ALC prawie zero, moc 4–5 W z 20; **potwierdzone przez Leszka 1.01.2027: 19–20 W z 20 według programu**)
- Dziennik zapisuje powiadomienia z Polowania (1.01.2027: u Tomka nie pokazało się okienko o HF0PAS; przyczyna nieustalona, 3.7.0 nie zapisuje powiadomień w dzienniku)
- Kula LOG: łączności z logu na kuli ziemskiej, odtwarzanie historii i film MP4 (Tomek 1.01.2027); Kula DX i Kula LOG mają wspólny kod okna, Kula DX bez zmian w działaniu
- Mały film Kuli LOG zawsze poniżej 25 MB (Tomek 1.01.2027)
- Wysyłanie logu do LoTW, eQSL i Club Log, ręcznie i samo (Tomek 1.01.2027; sprawdzi Bogdan na prawdziwych kontach)
- Własna baza lokatorów na komputerze użytkownika (Tomek 1.01.2027; sprawdzi Bogdan)
- Port dla Ham Radio Deluxe Logbook: częstotliwość, emisja, klik w spot; bez nadawania, domyślnie wyłączony (prośba Scotta Zimmermana 1.01.2027, zgoda Tomka). Od 3.7.2; z prawdziwym HRD niesprawdzone
- Karta QSL z kulą ziemską z łączności w logu: PDF, zdjęcie, schowek (Tomek 1.01.2027); na karcie sprawdzone dane próbne, na PC Tomka nie
- Kula DX i Kula LOG: usunięte cztery zbędne poziome kreski na mapie granic (71°, 69° i 65° N, 16° S) i dwie przy biegunie

## Tabela
| Numer | Data | Systemy | Dla kogo | Co nowego | Potwierdzone | Weszło do |
|---|---|---|---|---|---|---|
| 3.6.2 | 30.12.2026 | Windows | Bogdan SP7GRV | dawne wyprawy w Polowaniu bez numeru DXCC | tak, Bogdan 30.12 | – |
| 3.6.3 | 30.12.2026 | Windows | Łukasz SP7LK | tablica zakładek nie zasłania Ustawień | czekamy | – |
| 3.6.4 | 30.12.2026 | Windows | Leszek (FT-991A) | wszystkie przyciski Hamlib, które zna radio | czekamy | – |
| 3.6.5 | 31.12.2026 | Windows, Linux, macOS | Jerzy SP7ISV (IC-7610, Mac), Tomek (FT-710) | płynny znacznik VFO na wodospadzie w FIX i HOLD; większa prośba o kawę w oknie powitalnym; przycisk „Sprawdź wersję z poprawkami” | Tomek 31.12 (FT-710: bez zmian, OK); Jerzy (IC-7610): link dostał 31.12, czekamy (wcześniejsza ocena dotyczyła starej wersji); Bogdan SP7GRV (IC-7300): czekamy | – |
| 3.6.6 | 31.12.2026 | Windows, Linux, macOS | Tomek (FT-710), Jerzy SP7ISV (IC-7610), Bogdan (IC-7300), Leszek (FT-991A), Jeff (IC-7300) | mierniki PO/ALC/COMP przez Hamlib; suwak „Poziom nadawania” z AUTO; wodospad FT8/FT4 na dużym miejscu; płynniejszy wodospad na Icomach; bez komunikatu o nadawaniu, w FIX obraz stoi przy TX; godzina w edycji logu 24 h UTC | Tomek 31.12 (FT-710: FIX przy TX, suwak, wodospad FT8/FT4); Leszek 31.12 (FT-991A: wskaźniki reagują); reszta czeka | – |
| 3.7.1 | 1.01.2027 | Windows | Leszek (FT-991A), Bogdan SP7GRV (IC-7300), Tomek (FT-710) | AUTO przy ALC nie ścisza poniżej potrzeby; wszystko z listy „Po 3.7.0” (Kula LOG, karta QSL, LoTW/eQSL/Club Log, baza lokatorów, burza, skróty) | czekamy | – |
| 3.7.2 | 1.01.2027 | Windows, Linux, macOS | Leszek (FT-991A), Bogdan SP7GRV (IC-7300), Scott Zimmerman (HRD) | wszystko z 3.7.1 + port dla Ham Radio Deluxe Logbook | czekamy | – |
| 3.7.3 | 2.01.2027 | Windows | Tomek (FT-710) | zakładka METEO + wszystko z listy „Po 3.7.2” | czekamy | – |
| 3.7.4 | 2.01.2027 | Windows | Tomek (FT-710) | 3.7.3 + szerszy, przewijany log i Znak nad Imieniem, SWR sweep (przerywanie, 5 W), METEO bez zmiany mocy | czekamy | – |
| 3.7.5 | 2.01.2027 | Windows, Linux, macOS | Scott (FTDX10, HRD), Jerzy SP7ISV (IC-7610, Mac), wszyscy przez „Sprawdź wersję z poprawkami” | wszystko z listy „Po 3.7.2”: METEO, log na środku, HRD sam łączy radio, LSB/USB zgodne z pasmem | czekamy | – |

Wszystko powyżej do 3.6.6 i poprawki zrobione po 3.6.6 weszły do 3.7.0 (wydana publicznie 1.01.2027).
3.6.2–3.6.6 rozdane przez Dysk Google, przed przyciskiem w programie.
