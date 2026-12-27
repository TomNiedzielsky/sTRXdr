# SCU-LAN10 i widmo FTDX101D – stan w sTRXdr 1.0.0-beta

**Stan: szkielet + opis** (`src/scu_acc.go`, test `TestAccSkeleton`). W interfejsie nic nie jest włączone.
Projektu „mango-remote” (GPL-3.0+) nie udało się znaleźć jako kodu do SCU-LAN10 (repozytorium o tej nazwie na GitHubie to
niezwiązany szablon Next.js), więc szkielet oparto na dwóch otwartych opisach (oba MIT, zgodne z GPL-3.0):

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

## Co jest w szkielecie
- `accHeartbeat(port, stop)` – podtrzymanie `alive\0` przez port szeregowy podłączony do pinów 11/12.
- `accSubFrame(raw, rx)` – wybór MAIN/SUB z ramki ACC do widoku w układzie FT-710 (dalej działa istniejący `ParseFrame`).
- `accReadFrame()` – miejsce na odczyt SPI slave; w 1.0.0-beta zwraca błąd.

## Następny krok (po decyzji Tomasza)
1. Wybór mostka: ESP32-S3 (USB CDC, prościej) albo FT4222H w trybie slave (`FT4222_SPISlave_InitEx`).
2. Test na FTDX101D testera: uzgodnienie `alive`, ramki 4096 B ze znacznikiem `FF 01 EE 01`, MAIN/SUB.
3. Dopiero potem opcja „ACC (SCU-LAN10)” w Ustawienia → Radio → Widmo.

## Rozeznanie 27.12.2026: gotowy mostek ESP32-S3 (pytanie użytkownika FTDX10 na FB)
- **github.com/mm5agm/Yaesu_ACC_Spectrum** (MM5AGM; program płytki GPL-3.0, biblioteka LGPL-3.0; tylko odbiór): działa wg autorów na FTdx101MP i FTDX10 (YO9VA, SP3L).
  Płytka ESP32-S3 DevKitC-1 N16R8, 6 rezystorów 470 Ω, własne USB płytki (303A:1001). ACC: 2 = masa, 3 DATA1, 4 DATA2, 5 CLOCK, 6 CS, 11 CNT RX, 12 CNT TX; **nie podłączać 1, 7, 8 (13,8 V), 9 i 10 (PTT/SEND), 13**.
- Dane po USB: nagłówek `YA`, typ `F`/`T`, znaczniki, długość LE, numer LE, potem ramka 4096 B, 25/s. Port otwierać z DTR i RTS w stanie niskim (inaczej płytka się resetuje).
- FTDX10: widmo 0–849 (odwrócone: 255 − bajt), span i tryb w bajcie 3030, VFO 3038 (BE), lewy brzeg 3046 (BE). Brak znacznika końca `FF 01 EE 01`, więc `ParseFrame` z FT-710 się nie nada – potrzebny osobny, mały parser. FTDX101 ma inne położenia (VFO 3068, span 3062).
- W repozytorium są nagrania z dwóch prawdziwych FTDX10 (`captures/ftdx10`); odczytane próbnie 27.12: VFO, span i 850 punktów zgodne z opisem. Da się na nich pisać testy bez radia.
- Inne mostki mają inny format USB: SLTPLAN/FTDX10_WF_HUB (`66 CC FF`, długość BE, XOR), rysiekuk/FTDX10_RP2040_SPI_USB (gołe 4096 B). Mostka DX10 Console (dx10console.pl) nie sprawdzono (strona niedostępna z chmury).
- Źródła podają różny tryb SPI (SLTPLAN: 1, MM5AGM: 2); to sprawa programu płytki, nie sTRXdr.
