# Film 2: „Secret signals” – scenariusz (zatwierdzony)

Pomysł Tomka 2.01.2027: ciekawe stacje spoza pasm amatorskich. 2–3 minuty, kwadrat 1080×1080, napisy po angielsku,
prawdziwy odbiór z FT-710 Tomka. Tylko odbiór. Publikacja po zgodzie Tomka.

**Zmiana Tomka 2.01.2027: jeden film zamiast dwóch.** Zaczyna się od METEO w programie (mapa 7880 rysuje się w przyspieszeniu,
potem dalekopis 10100,8), dalej reszta stacji. Nagrania po instalacji 3.7.4, na znak Tomka. Plan (czas polski):
sobota 2.01 do ok. 17:00: mapy (do 12:55 i 13:36–16:51), dalekopis, VOLMET, RWM, latarnie; ok. 17:30–20:00: Buzzer 4625;
niedziela 3.01, 20:00–20:30: E11 o 20:10 na 10487. Czego nie słychać, wypada.

Próba 2.01.2027, 09:54–09:56 UTC, po 7 s na częstotliwość, NR AI wyłączone (ocena z wykresu dźwięku, nie ze słuchu):

| Stacja | kHz (USB) | Wynik |
|---|---|---|
| RAF VOLMET | 11253 | wyraźny głos |
| Shannon VOLMET | 13264 | wyraźny głos, najlepszy |
| Shannon / RAF VOLMET | 8957, 5450 | bardzo słabo |
| RWM Moskwa | 9996, 14996 (strojenie 1 kHz niżej) | mocne impulsy |
| DWD Hamburg, mapa pogody (fax) | 7880, 13882,5 (strojenie 1,9 kHz niżej) | mocno |
| DWD Hamburg, dalekopis | 10100,8 (strojenie 10099) | bardzo mocno |
| Latarnie jednoliterowe | 13528 (strojenie 13527) | mocno; odczytana litera C (Moskwa), słabiej S (Siewieromorsk) |
| Latarnie jednoliterowe | 10872, 8495 | słabiej |
| The Buzzer | 4625 | w dzień nic pewnego, spróbować wieczorem |
| Wzorce czasu | 10000 | silna nośna, stacja nierozpoznana |

Niesprawdzone: fale długie, E11 (stacja liczbowa), The Pip 5448/3756.
Opis właścicieli stacji rosyjskich: „believed to be” (ustalenia hobbystów, nie oficjalne).
Pominięte celowo: rozmowy prywatne, lotnicze i wojskowe (np. 8992/11175).

## Materiał nagrany 2.01.2027 (PC Tomka, `sTRXdr_AI\film`; ujęcia w podkatalogu `u`: obraz `.mkv`, dźwięk `.wav`)

| Co | Częstotliwość | Plik |
|---|---|---|
| Mapa DWD od pierwszej linii (timelapse) | 7880 kHz | `m/mapa.mkv`, `m/dzwiek-mapa-1213.wav` |
| Dalekopis DWD, na razie tylko wywołanie „CQ DE DDK2” | 10100,8 kHz | `u/dalekopis` |
| Prognoza DWD głosem po niemiecku (5905 kHz nie było słychać) | 6180 kHz AM, 13:00 | `u/dwd6180`, `u/dwd6180zbl` |
| Shannon VOLMET, pogoda lotnisk głosem | 13264 kHz USB | `u/volmet` |
| Zegar RWM (Moskwa), tyknięcia co sekundę | 14996 i 9996 kHz | `u/rwm15`, `u/buczek15` (to 9996) |
| Rosyjskie latarnie literowe | ok. 13528, 16332, 10872 kHz | `u/latarnie13`, `u/latarnie16`, `u/latarnia10S` |
| Obrazek SSTV od EA3DKP, cały | 14230 kHz | `u/sstv.mkv`, `u/sstv1.wav` |
| Buzzer z telefonu Tomka (1108×718, na zapas) | 4625 kHz | załącznik Tomka `1000019105.mp4` |

Zostało: 15:13 prognoza dalekopisem po angielsku (10100,8), po zmroku Buzzer 4625 i The Pip 3756 kHz, niedziela 3.01 o 20:10 E11 na 10487 kHz.
Do wyjaśnienia: 2714 kHz USB z filmiku Tomka – lektor czyta po angielsku prognozę dla żeglugi, stacja nieustalona (w dzień cisza).

## Dograne i złożone 2.01.2027 po południu

| Co | Częstotliwość i emisja | Plik |
|---|---|---|
| Prognoza dalekopisem dla Morza Śródziemnego | 10100,8 kHz RTTY 50 Bd | `u/prognoza.mkv`, `u/prognoza-01…27.wav` |
| Buzzer, po zmroku | 4625 kHz USB | `u/buzzer1545` |
| The Pip, po zmroku | 3756 kHz USB | `u/pip` |
| M01, Morse; odczytane 85467 ×2, 89321 ×2, 46783 ×2, 89432 ×2 | 5810 kHz CW | `u/m01cw` |
| Polskie Radio Program 1 | 225 kHz AM | `u/jedynka` |
| Stacja po chińsku (nadawca nieustalony) | 7300 kHz AM, też 7230 | `u/chiny7300`, `u/chiny7230` |

Pominięte: 6255 kHz (możliwy pirat) – za słaby; 8851 kHz (radar) – sam szum. E11 dziś o 17:10 na 4505 kHz, XPA2 o 17:00 na 9317 kHz.
Montaż na PC Tomka: `sceny.sh` (pojedyncze sceny, napisy), `zloz.sh` (sklejanie). **W napisach zawsze częstotliwość i emisja,
po angielsku; Morse z M01 odczytany w napisach (Tomek).** Post na FB dopiero po zatwierdzeniu filmu, na początku: w eterze
coś się dzieje cały czas i można słuchać nie tylko pasm amatorskich.
