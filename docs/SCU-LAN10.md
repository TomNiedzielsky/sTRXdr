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
