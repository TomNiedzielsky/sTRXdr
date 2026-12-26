# sTRXdr 1.0.0-beta – mapa funkcji × radio

Program w środku mówi dialektem CAT FT-710 (kolumna „FT-710 / kanon”). Sterownik radia tłumaczy komendę albo ją pomija
(„—” = radio nie ma tej funkcji: komenda nie jest wysyłana, a przycisk/suwak jest ukryty).

Źródła (strony = numer strony w PDF instrukcji):
- FT-710: *FT-710 CAT Operation Reference Manual* 2306-C (`docs/FT-710_CAT_OM_ENG.pdf`)
- FTDX101D: *FTDX101MP/FTDX101D CAT Operation Reference Manual* 2308-L (`docs/FTDX101MP_D_CAT.pdf`), *FTDX101D Operation Manual* (`docs/FTDX101D_OM_rigpix.pdf`)
- IC-7300: *IC-7300 Full Manual*, rozdz. 19 „Control command” (`docs/IC-7300_ENG_FM_12b.pdf`): tabela komend s. 19-2…19-10, formaty danych s. 19-11…19-15

Oznaczenie **(SPR)** = do sprawdzenia na radiu (instrukcja niejednoznaczna albo zachowanie zależy od firmware).

## Połączenie

| Funkcja | FT-710 / kanon | FTDX101D | IC-7300 | Uwagi |
|---|---|---|---|---|
| Port USB | CP210x „Enhanced COM”, 38400 bd, 2 bity stopu, RTS opcja | CP210x „Enhanced COM”, 38400 bd (menu CAT RATE), 2 bity stopu | CP210x, 115200 bd (menu CI-V USB Baud Rate), 1 bit stopu | IC-7300: menu SET → Connectors → CI-V |
| Identyfikacja | `ID;` → `ID0800` (s.14) | `ID;` (s.15) | `19 00` → adres 94h (s.19-4) | |
| Adres CI-V | — | — | 94h (domyślny), do zmiany w Ustawienia → Radio | „CI-V Transceive” ON zalecane, „CI-V USB Echo Back” – program ignoruje echo |
| Widmo z radia | FT4222H po USB (menu SCU-LAN10 = ON) | — (dane widma tylko gniazdem ACC/SCU-LAN10, zob. SCU-LAN10.md) | `27 00` dane, `27 10` ON, `27 11` wyjście danych (s.19-7, format s.19-14) | IC: „CI-V USB Port” = Unlink from [REMOTE] **(SPR)** – inaczej radio nie wysyła danych widma po USB |
| Widmo zewnętrzne | rtl_tcp / SDRplay (RSPTCPServer); RF albo IF | IF OUT MAIN 9,005 MHz / SUB 8,900 MHz, RX OUT (RCA) – OM s.13 | rtl_tcp na antenie (RF) | korekta przesunięcia i ppm w Ustawienia → Radio |
| Widmo z przemiatania S-metrem | FA + SM0 | FA + SM0 | 05 + 15 02 | zatrzymuje słuchanie na czas przebiegu |

## Częstotliwość, VFO, emisja

| Funkcja | FT-710 / kanon | FTDX101D | IC-7300 | Uwagi |
|---|---|---|---|---|
| VFO-A | `FA` (s.14) | `FA` (s.14) | `05`/`03`/`25 00` (s.19-3, 19-7) BCD 5 B, najmłodszy bajt pierwszy | |
| VFO-B | `FB` (s.14) | `FB` (s.14) | `25 01` (s.19-7) | |
| A=B / A⇄B | `AB`, `BA`, `SV` (s.7, 8, 22) | `AB`, `BA`, `SV` | `07 A0` (A=B), `07 B0` (A⇄B) (s.19-3) | IC: BA = `07 B0`+`07 A0` |
| SPLIT | `ST` (s.22) | `ST` (s.23) | `0F 00/01` (s.19-3) | |
| TX VFO | `FT0/1` (s.14) | `FT2/3` (s.14) | — (SPLIT) | FTDX: FT2 = MAIN TX, FT3 = SUB TX |
| Emisja | `MD0x` (s.16) | `MD0x` (s.16) | `06 mod fil` + `1A 06 data fil`; odczyt `04` + `1A 06` (s.19-3, 19-7) | IC: zmiana emisji ustawia FIL1 **(SPR)** |
| DATA-U / DATA-L | `MD0C` / `MD08` | jak FT-710 | USB/LSB + `1A 06 01` | |
| RTTY | `MD06`/`MD09` | jak FT-710 | `06 04`/`06 08` | |
| FM / FM-N / DATA-FM | `MD04`/`MD0B`/`MD0A`/`MD0F` | jak FT-710 | `06 05` FIL1/FIL2, DATA = FM + `1A 06` | |
| AM / AM-N | `MD05`/`MD0D` | jak FT-710 | `06 02` FIL1 / FIL3 | |
| C4FM (DATA-FM-N „E”) | `MD0E` | jak FT-710 | — | |
| Pasmo | `BS` (s.8) | `BS` (s.8) | `05` na zapamiętaną QRG pasma | IC nie ma „band stack” w CI-V – program pamięta ostatnią QRG |
| Pamięci | `MC` (s.16) | `MC` (s.16) | `08 00 nn` (s.19-3) | |
| Krok / UP/DN | `UP`/`DN` przez program | jak FT-710 | `05` | strojenie liczone w programie |
| IF / stan | `IF;` (s.15) | `IF;` (s.15) | składane z `03`, `04`, `21 00/01/02` | |

## Odbiornik

| Funkcja | FT-710 / kanon | FTDX101D | IC-7300 | Uwagi |
|---|---|---|---|---|
| AF (głośność) | `AG` 000–255 (s.7) | `AG`, P1 MAIN/SUB (s.7) | `14 01` (s.19-3), 0–255 | 3.2.0: głośność AF MAIN/SUB w panelu Odbiornik (`web/afgain.js`; AG1 tylko FTDX101D, Icom tylko MAIN, Hamlib `l/L AF`). RF GAIN / SQL (`RG0` 000–255, `SQ0` 000–100; Icom `14 02`/`14 03`; Hamlib `l/L RF`, `SQL`; FTDX3000 SQ 000–255, FT-891 RG 000–030 – `lvlScale`): od 19.12 JEDEN suwak „RF/SQL” (`web/rfsql.js`) – idzie za tym, co ostatnio zmieniło się w radiu |
| ATT | `RA0x` OFF/6/12/18 dB (s.19) | `RA0x` OFF/6/12/18 dB (s.20) | `11 00/20` OFF/20 dB (s.19-3) | IC: tylko 20 dB |
| IPO / AMP | `PA0x` IPO/AMP1/AMP2 (s.18) | `PA0x` (s.19) | `16 02 00/01/02` OFF/P.AMP1/P.AMP2 (s.19-3) | |
| AGC | `GT0x` 0–6 (s.14) | `GT0x` | `16 12 01/02/03` FAST/MID/SLOW (s.19-3) | IC: brak OFF i AUTO |
| NB / poziom | `NB0`, `NL0` (s.18) | `NB0`, `NL0` | `16 22`, `14 12` (s.19-3) | |
| DNR / poziom | `NR0`, `RL0` 1–15 (s.18, 20) | `NR0`, `RL0` | `16 40`, `14 06` (s.19-3) | IC: skala 0–15 → 0–255 |
| DNF | `BC0` (s.8) | `BC0` | `16 41` (s.19-3) | |
| NAR | `NA0` (s.18) | `NA0` | — | IC: szerokość filtra FIL1–3 |
| SHIFT | `IS0` (s.15) | `IS0` | — | IC ma TWIN PBT (`14 07/08`, s.19-3) zamiast IF SHIFT – w 1.0.0-beta nie tłumaczone (inna zasada działania) |
| WIDTH | `SH0` tabela 00–23 (s.21) | `SH0` SSB 00–23, CW 00–21 (CAT 2308-L s.22 do 3200/3000 Hz; 3500 i 4000 Hz: instrukcja obsługi 2406-R i Hamlib) | `1A 03` 00–40 (50–500 Hz co 50, 600–3600 co 100) (s.19-5) | |
| CONTOUR / APF | `CO` (s.9) | — | — | FTDX: inne parametry CO – pominięte |
| RIT / XIT | `CF` (s.9) | `RT`, `XT`, `RC`, `RU`, `RD` (s.20–21, 25) | `21 00/01/02` (s.19-7, format s.19-13) | FTDX: maks. ±9990 Hz |
| VC TUNE | — | `VT` MAIN/SUB (s.24) – pole „VC Tune na SUB” | — | format ustawienia **(SPR)** |
| MAIN / SUB | — | VFO-A = MAIN, VFO-B = SUB (FA/FB) | — | |
| S-metr | `SM0` 0–255 (s.21) | `SM0` (s.22) | `15 02` (s.19-3) | skale przeliczane na skalę FT-710; FTDX skala **(SPR)** |

## Nadajnik i bezpieczeństwo

| Funkcja | FT-710 / kanon | FTDX101D | IC-7300 | Uwagi |
|---|---|---|---|---|
| PTT | `TX1`/`TX0` (s.22) | `TX1`/`TX0` (s.23) | `1C 00 01/00` (s.19-7) | tylko przytrzymanie, watchdog, limit czasu TX, TX0 przy utracie połączenia |
| Moc | `PC` 5–100 W (s.19) | `PC` 5–100 W (s.19) | `14 0A` 0–255 = 0–100 % (s.19-3) | maks. 100 W; FT8: 40 W przy wejściu |
| MIC GAIN | `MG` (s.16) | `MG` | `14 0B` (s.19-3) | |
| PROC / poziom | `PR0` + `PL` 001–100 (s.19) | `PR0` + `PL` 000–100 (s.19) | `16 44` COMP + `14 0E` poziom 0–10 (s.19-3) | moduły cyfrowe: FT-710 PR01, FTDX PL000, IC COMP OFF + 0 |
| AMC | `AO` (s.7) | `AO` | — | |
| ATU | `AC00x` (s.7) | `AC00x`, TUNE = `AC002` (s.7) | `1C 01 00/01/02` (s.19-7) | |
| Mierniki PO/SWR/ALC/COMP | `RM` (s.20) | `RM` (s.21) | `15 11/12/13/14` (s.19-3) | IC: PO w W i SWR > 3 **(SPR)** |
| Wysokie SWR / TX stan | `RI` (s.20) | `RI` (s.21) – inne pola | `1C 00` + `1C 01` | |
| Przemiennik 10 m (FM) | `OS`, `CN`, `CT`, EX010318 | `OS`, `CN`, `CT`, EX010315 (RPT SHIFT 28 MHz) | `16 42/43`, `1B 00/01`, przesunięcie przez SPLIT (`25 01` + `26 01` FM + `0F 01`) | IC: przemiennik przez SPLIT **(SPR)** |
| TX na 11 m | dozwolone przez program | dozwolone przez program | dozwolone przez program | IC-7300 (wersja EU) najpewniej odmówi TX **(SPR)** |

## CW

| Funkcja | FT-710 / kanon | FTDX101D | IC-7300 | Uwagi |
|---|---|---|---|---|
| Prędkość / pitch | `KS` 4–60, `KP` (s.15) | `KS`, `KP` | `14 0C` 6–48 WPM, `14 09` 300–900 Hz (s.19-3) | |
| Keyer / BK-IN | `KR`, `BI`, `SD` (s.8, 15, 20) | `KR`, `BI`, `SD` | `1A 05 0164`, `16 47` (SEMI/FULL), `14 0F` | |
| Tekst z czatu | `KM5` + `KY05` (do 50 znaków) | `KM` + `KY` pamięć (s.15–16) | `17` tekst (do 30 znaków) (s.19-4) | |
| STOP nadawania tekstu | `KY00` | — (brak STOP w CAT): BI0 → BI1 **(SPR)** | `17 FF` (s.19-4) | |
| Keyer radia | EX020201 | EX020201 + EX020203 (F i R KEYER) **(SPR)** | `1A 05 0164` | |

## Moduły (FT8 / PSK31 / SSTV / CW / FM)

| Funkcja | FT-710 | FTDX101D | IC-7300 |
|---|---|---|---|
| Emisja przy wejściu | DATA-U (`MD0C`) | DATA-U | USB-D (USB + `1A 06 01`) |
| Źródło modulacji | EX010414 = USB | EX010413 = REAR + EX010414 = USB **(SPR)** | `1A 05 0066` DATA MOD = USB (s.19-4) |
| PROC | PR01 (OFF) | PL000 | COMP OFF, poziom 0 |
| NB/DNR/DNF/NAR | wyłączone | wyłączone | NB/NR/DNF wyłączone |
| Moc | 40 W (górny suwak MOC; wyjście = poprzednia) | 40 W | 40 W |
| Przywracanie | wszystko zapisane przy wejściu, PR0 przed PL | jak FT-710 | jak FT-710 |

## Funkcji brak (ukryte w programie)

- **FTDX101D**: widmo z radia po USB (tylko SDR/przemiatanie; tor ACC – SCU-LAN10.md), CONTOUR/APF (inny format CO), STOP tekstu CW (`KY00`), SS (ustawienia ekranu radia), AMC AUTO dla MOD SOURCE (wartość 3).
- **IC-7300**: IF SHIFT (`IS`), CONTOUR (`CO`), NAR (`NA`), AMC (`AO`), FN, TX VFO (`FT`), KY01–04 (pamięci 1–4 – zamiast nich tekst `17`), AGC OFF/AUTO, ATT 6/12/18 dB, VC TUNE, PR1 (EQ), C4FM, EX010418, EX020210.
- **FT-710**: VC TUNE, SUB.

## Do sprawdzenia na radiu

**FT-710**
- PR01 w modułach cyfrowych: czy PROC LEVEL po PR02 + PL wraca do zapisanego poziomu (s710dr 2.0.1: PR01 zniżał 65 → 50).
- EX010318 RPT SHIFT (28 MHz) – jednostka.

**FTDX101D**
- `VT` – format ustawienia VC TUNE (MAIN/SUB).
- STOP tekstu CW przez BI0/BI1 (brak `KY00`).
- TX1 w CW przy przemiataniu SWR (czy nośna).
- Skala S-metra `SM0`.
- EX010315 RPT SHIFT (28 MHz) – jednostka.
- MOD SOURCE + REAR SELECT (EX010111/112, EX010413/414) – czy USB = REAR + USB.
- Kopiowanie keyera F → R (EX020201/020203).
- Widmo z ACC (SCU-LAN10.md) – tylko po decyzji Tomasza, uwaga na pin 8 = 13,8 V.

**IC-7300**
- CW „normal side” (CW/CW-R) po `06 03`.
- Przemiatanie S-metrem w FM.
- Skala mocy PO (W) i SWR powyżej 3,0.
- COMP: `14 0E` poziom 0–10.
- Przemiennik 10 m przez SPLIT.
- Widmo CI-V: CI-V USB Port = Unlink from [REMOTE], 115200 bd.
- CI-V USB Echo Back (`1A 05 0075`; wg instrukcji s.19-4 00 = ON, 01 = OFF – odwrotnie niż przy innych pozycjach): program ignoruje echo przy obu ustawieniach; sprawdzić, czy przy ON ramki się nie mieszają.
- Nadpisanie filtra FIL1 przy zmianie emisji.
- TX na 11 m (radio najpewniej odmówi).
