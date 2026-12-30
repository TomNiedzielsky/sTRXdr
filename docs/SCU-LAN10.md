# SCU-LAN10 i widmo FTDX101D – stan w sTRXdr 1.0.0-beta

**Stan 27.12.2026: widmo FTDX10 i FTDX101D (MAIN/SUB) z gniazda ACC przez płytkę USB jest w programie** (`src/accscope.go`, `src/web/accui.js`,
testy `accscope_test.go` na nagraniach z `src/testdata/acc`); na żywym radiu niesprawdzone. SCU-LAN10 po sieci: nie ma.
Dawny szkielet `scu_acc.go` usunięty. Projekt „mango-remote” znaleziony 30.12.2026 (opis na końcu);
punktem wyjścia były dwa otwarte opisy (oba MIT, zgodne z GPL-3.0):

1. **SCU-LAN10 po sieci** – *CarrierWaveApp/sculan10-protocol* (github.com/CarrierWaveApp/sculan10-protocol, SPEC.md):
   inżynieria wsteczna protokołu UDP (porty 50000–50003) między aplikacją FT-Control a skrzynką SCU-LAN10:
   logowanie, audio, widmo, tunel CAT. Dotyczy tylko posiadaczy SCU-LAN10 (FTDX101MP/D, FTDX10, FT-710).
2. **Widmo z gniazda ACC bez SCU-LAN10** – *SLTPLAN/FTDX10_WF* (sprawdzone na FTDX10, FTDX101 „teoretycznie”):
   - ACC pin 11 (CNT RX) / 12 (CNT TX), UART 115200: radio co 1 s wysyła `alive\0` (61 6C 69 76 65 00);
     trzeba odesłać ten sam pakiet w ciągu 10 ms (działa też zwora pin 11–12). Bez tego dane stają po 2–3 s.
   - Po 2–3 uzgodnieniach radio jako **SPI master** (tryb 1, 2 MHz; pin 4 MOSI, 5 CLK, 6 CS) wysyła ramki 4096 B
     w tym samym układzie co FT-710: MAIN 0–849, SUB 850–1699, audio FFT i przebieg dalej.
   - Komputer musi być **SPI slave** (FT4222H w trybie slave albo ESP32-S3 jako mostek USB – tak robi DX10 Console).
   - **Pin 8 ACC = 13,8 V** (bezpiecznik 3,15 A w radiu) – zwarcie = serwis.

## Jak działa `accscope.go`
- Źródło widma `acc` (Ustawienia → Radio, radia z tabeli `accRadios`: FTDX10, FTDX101D), `radio.acc` = płytka i port. Cztery formaty: `mm5agm`, `hub`, `dx10con`, `rp2040`.
- RTS zawsze niski; DTR niski dla `mm5agm` (inaczej reset płytki), wysoki dla `hub`, `dx10con` i `rp2040` (RP2040 bez DTR nie wysyła).
- Portów radia (CAT, CW, każdy CP210x) nie otwiera nigdy: zmiana RTS/DTR mogłaby włączyć nadawanie.
- Oś jak w FT-710 (0,93): autor zmierzył 790 z 850 punktów w spanie; nośna 864 kHz z nagrania wypada na 864 kHz (`TestAccAxis`).
- FTDX101: MAIN (VFO 3068, span 3062, brzeg 3076), SUB (widmo od 850, VFO 3094, span 3084, brzeg 3098); 1 = CENTER, 0 = CURSOR, 2 = FIX. Nagrania z FTdx101MP; wersja D ma mieć to samo.
  Przy SUB polecenia SPAN i trybu widma idą jako SS15/SS16 (CAT 2308-L s. 23), tylko dla źródła `acc`.
- FT-710 nie ma gniazda ACC (instrukcja s. 12 i 14: SCU-LAN10 idzie przez USB); FTDX3000, FT-891 i Icomy nie podają widma na gnieździe ACC w znanym formacie.
- CURSOR i FIX: lewy brzeg z ramki (3046), więc CURSOR nie jest przełączany na CENTER. CENTER: VFO ± span/2 (3046 bywa nieaktualne).

## Możliwe dalej (tylko na słowo Tomasza)
1. FTDX10_WF_HUB przez Wi-Fi (UDP 51235, TCP 51234; te same ramki).

## Rozeznanie 27.12.2026: gotowy mostek ESP32-S3 (pytanie użytkownika FTDX10 na FB)
- **github.com/mm5agm/Yaesu_ACC_Spectrum** (MM5AGM; program płytki GPL-3.0, biblioteka LGPL-3.0; tylko odbiór): działa wg autorów na FTdx101MP i FTDX10 (YO9VA, SP3L).
  Płytka ESP32-S3 DevKitC-1 N16R8, 6 rezystorów 470 Ω, własne USB płytki (303A:1001). ACC: 2 = masa, 3 DATA1, 4 DATA2, 5 CLOCK, 6 CS, 11 CNT RX, 12 CNT TX; **nie podłączać 1, 7, 8 (13,8 V), 9 i 10 (PTT/SEND), 13**.
- Dane po USB: nagłówek `YA`, typ `F`/`T`, znaczniki, długość LE, numer LE, potem ramka 4096 B, 25/s. Port otwierać z DTR i RTS w stanie niskim (inaczej płytka się resetuje).
- FTDX10: widmo 0–849 (odwrócone: 255 − bajt), span i tryb w bajcie 3030, VFO 3038 (BE), lewy brzeg 3046 (BE). Brak znacznika końca `FF 01 EE 01`, więc `ParseFrame` z FT-710 się nie nada – potrzebny osobny, mały parser. FTDX101 ma inne położenia (VFO 3068, span 3062).
- W repozytorium są nagrania z dwóch prawdziwych FTDX10 (`captures/ftdx10`); odczytane próbnie 27.12: VFO, span i 850 punktów zgodne z opisem. Da się na nich pisać testy bez radia.
- Inne mostki mają inny format USB: SLTPLAN/FTDX10_WF_HUB (`66 CC FF`, długość BE, XOR), rysiekuk/FTDX10_RP2040_SPI_USB (gołe 4096 B). DX10 Console (dx10console.pl): `AA 55`, długość LE (`00 10`), 4096 B bez stopki, między ramkami wiersze dziennika płytki.
  Sprawdzone na nagraniu z płytki (143 ramki, 28.12.2026): układ ramki jak w innych nagraniach FTDX10, span w 2900+130. Bajt 2900+62 miał tu tę samą wartość, ale w nagraniach z innych FTDX10 jest tam 0, więc go nie używamy.
  Strona autora (czytana 28.12, firmware 4.0.0 r26) formatu nie podaje; płytka ESP32-S3-DevKitC-1 N16R8, gniazdo „USB”, nie „UART”; ok. 25 ramek/s.
- Źródła podają różny tryb SPI (SLTPLAN: 1, MM5AGM: 2); to sprawa programu płytki, nie sTRXdr.

## Rozeznanie 30.12.2026: mango-remote (przysłał Edin, użytkownik FT-710)
- Oryginał: git.syslinx.org/phil/mango-remote (z sesji niedostępny); przeczytany fork github.com/szymek07/mango-remote (commit b518701, GPL-3.0-or-later, język C).
- Router GL.iNet Mango (OpenWrt, mipsel, ok. 30 euro) podłączony po USB do FT-710 i udający SCU-LAN10: UDP od portu 50000 (sterowanie, +1 CAT, +2 audio, +3 widmo). Jeden klient naraz. Sprawdzany przez autora z FT-710.
- Widmo z FT4222 bez biblioteki FTDI, ramki 4096 B ze znacznikiem `FF 01 EE 01`, ok. 15/s; w radiu menu SCU-LAN10 = ON. Nadawanie domyślnie wyłączone (`allow_tx`).
- Tylko fork (nie wiadomo, czy oryginał) ma port `rigctld` 4532: częstotliwość, emisja, moc; bez nadawania, audio i widma. Nasz profil Hamlib łączy się z zewnętrznym rigctld, więc może zadziałać; niesprawdzone.
- Znaczenie: otwarty serwer SCU-LAN10 do prób bez skrzynki Yaesu, z symulatorem radia (`c/test`). Obsługi SCU-LAN10 w sTRXdr nadal nie zaczynać bez słowa Tomka (decyzja 28.12).
