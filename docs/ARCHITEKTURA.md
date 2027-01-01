# Panel sterowania radiem Yaesu — architektura

Dokument z 21 listopada 2026 (Europe/Warsaw). Operator: Tomasz, SQ9TN, Częstochowa, JO90MT. Zakładane użycie: zawody SSB, kategoria LOW 100 W, pasma 80 / 40 / 20 / 15 / 10.

Cel: strona w Chrome, która steruje Yaesu FT-710 (także FTDX10 i FTDX101D) przez USB, z tą samą aplikacją na telefonie przez internet i z zarezerwowanym miejscem na przyszły log zawodowy. Firmware radia nie jest modyfikowany.

## 1. Stan na dziś

> To dokument historyczny: start projektu i stan z 12.12.2026 (2.2.2, ostatni rozdział). Aktualna mapa programu: `CLAUDE.md`, obsługiwane radia: `README-PL.md`.

- Pierwszy test: `/workspace/sprawy-inne/ft710-test/ft710-ptt-test.html` (Web Serial, odczyt `FA;`, PTT `TX1;` / `TX0;`). Nie potwierdzony jeszcze na radiu; Tomasz instaluje sterownik Virtual COM Port (Silicon Labs Dual CP210x) ze strony Yaesu.
- Źródła komend — podręczniki CAT z yaesu.com, pobrane i odczytane 21.11.2026:
  - FT-710 CAT Operation Reference Manual, 2306-C: https://www.yaesu.com/Files/4CB893D7-1018-01AF-FA97E9E9AD48B50C/FT-710_CAT_OM_ENG_2306-C.pdf
  - FTDX10 CAT Operation Reference Manual, 2308-F: https://www.yaesu.com/Files/4CB893D7-1018-01AF-FA97E9E9AD48B50C/FTDX10_CAT_OM_ENG_2308-F.pdf
  - FTDX101MP/FTDX101D CAT Operation Reference Manual, 2308-L: https://www.yaesu.com/Files/4CB893D7-1018-01AF-FA97E9E9AD48B50C/FTDX101MP_D_CAT_OM_ENG_2308-L.pdf
- Wersje testowe: jeden plik HTML, otwierany z `file://`. Stopka: `powered by SQ9TN` z odnośnikiem https://www.qrz.com/db/SQ9TN.

## 2. Zasady, których nie łamiemy

- Architektura od początku przewiduje sterowanie z telefonu. Telefon nigdy nie ma być podłączany kablem USB do radia (zob. rozdział 11).
- Jeden wspólny frontend. Transport (Web Serial albo WebSocket) jest wymienny za interfejsem.
- Profile radia to dane (JSON), nie rozgałęzienia w kodzie UI.
- Log zawodowy w E6: tylko model danych, interfejsy i eksport; bez implementacji teraz.
- Zdalne nadawanie jest niebezpieczne przy zerwanym łączu. Watchdog PTT jest wymaganiem, nie dodatkiem.
- Nie otwieramy portów w routerze. Dostęp z zewnątrz tylko przez Tailscale.
- Nie zgadujemy komend CAT. Braki w podręczniku oznaczamy jako niewiadome.

## 3. Architektura

Dwa tryby, jeden frontend. W trybie lokalnym Chrome na komputerze przy radiu mówi bezpośrednio do portu COM i do karty dźwiękowej USB. W trybie zdalnym mały program-mostek na tym komputerze trzyma CAT i audio, a telefon (albo inny Chrome) łączy się z mostkiem przez Tailscale.

```mermaid
flowchart LR
  subgraph radio [Radio Yaesu USB]
    CAT1[Enhanced COM / CAT]
    CAT2[Standard COM / PTT RTS]
    AUD[Karta dźwiękowa USB]
  end

  subgraph pc [Komputer przy radiu]
    FE[Wspólny frontend Chrome / PWA]
    TR{Transport}
    WS[WebSerialTransport]
    WST[WebSocketTransport]
    BR[Mostek Windows - jeden plik]
    FE --> TR
    TR --> WS
    TR --> WST
    WS -->|CAT| CAT1
    WS -->|Web Audio| AUD
    WST -->|WebSocket + sygnalizacja WebRTC| BR
    BR -->|CAT, tylko Enhanced| CAT1
    BR -->|RX/TX audio| AUD
  end

  subgraph net [Tailscale - bez otwartych portów]
    TS[Sieć prywatna]
  end

  subgraph phone [Telefon]
    PWA[Chrome PWA - ten sam frontend]
  end

  PWA -->|WSS CAT, WebRTC audio| TS
  TS --> BR
```

Standard COM (CAT-2) zostaje wolny dla RTS/DTR, telegrafii i programów cyfrowych. Panel używa Enhanced (CAT-1). Założenie: nie otwieramy obu portów naraz, dopóki nie pojawi się konkretna potrzeba.

## 4. Tryby pracy

### 4.1 Lokalny (E1–E3)

Sama strona w Chrome na Windows, bez mostka.

- CAT: Web Serial do portu Enhanced, prędkość i stop bity zgodne z menu radia.
- Audio: Web Audio — odsłuch z wejścia USB radia, wodospad z FFT tego sygnału, pamięć szczytów (Peak Hold, jak u Icoma), nagrywanie, odtwarzanie zapowiedzi CQ w wyjście USB radia przy wciśniętym PTT.
- Wersja testowa: jeden plik HTML z `file://`.

### 4.2 Zdalny (E4–E5)

Mostek uruchamiany dwuklikiem na komputerze przy radiu, działa w tle. Frontend (telefon albo inny komputer) łączy się z mostkiem po Tailscale.

- CAT: WebSocket (w praktyce WSS).
- Audio w obie strony: WebRTC. Sygnalizacja po tym samym WebSocket.
- Komputer przy radiu nie musi mieć otwartej karty Chrome. Mostek sam trzyma port COM i urządzenie audio USB.
- PWA na telefonie: ten sam frontend, instalowany na ekran główny.

## 5. Moduły i interfejsy

Wspólny frontend jest warstwowy. Implementacje można podmieniać bez zmiany UI.

| Moduł | Odpowiada za | Interfejs (skrót) |
| --- | --- | --- |
| `ui` | Pokrętło VFO (mysz, kółko, strzałki, gest obrotu na telefonie), PTT przytrzymaniem, pasma, tryb, moc, S-metr, SWR/ALC, wodospad, przyciski CQ, status łącza | tylko wywołuje `radio` i `audio` |
| `radio` | Stan VFO, trybu, mocy, TX; kolejka komend CAT; profil radia | `connect()`, `setFrequency()`, `getFrequency()`, `setMode()`, `setBand()`, `setPower()`, `ptt(on)`, `onState()` |
| `transport` | Wysyłanie i zbieranie ramek CAT zakończonych `;` | `open(opts)`, `write(cmd)`, `onFrame(cb)`, `close()`, `isOpen()` |
| `WebSerialTransport` | `navigator.serial` | jak wyżej |
| `WebSocketTransport` | JSON po WSS, plus heartbeat | jak wyżej, plus `auth()` |
| `audio` | Odsłuch, wodospad, Peak Hold, rec, CQ | `startRx(device)`, `startTx(device)`, `playCq(buffer)`, `stop()` |
| `WebAudioBackend` | Lokalnie: `getUserMedia` + `AudioContext` | używany w trybie lokalnym |
| `WebRtcBackend` | Zdalnie: jeden strumień RX z mostka, jeden TX do mostka | używany w trybie zdalnym |
| `profiles` | Dane modelu radia | pliki JSON, wczytywane przy starcie |
| `log` (E6) | QSO, dupe, numer, eksport | interfejs w rozdziale 10; pusta wtyczka do E6 |
| `qsoEntry` | Pole znaku korespondenta, autouzupełnianie freq/pasmo/emisja/UTC/RST, wpis do logu | `setCall()`, `commit()`, `onLookup()` |
| `qrz` (mostek) | Logbook API (INSERT ADIF) i opcjonalny lookup XML | interfejs w rozdziale 11; frontend nigdy nie woła QRZ wprost |
| mostek | Port szeregowy, audio USB, WSS, WebRTC, watchdog PTT, serwowanie frontendu | proces Windows, jeden plik |

Szkic transportu (wspólny dla obu trybów):

```text
open({ baud, stopBits, dataBits, parity }) -> Promise
write("FA;")                               -> Promise
onFrame(frame: "FA014250000;")             -> void
close()                                    -> Promise
```

PTT zawsze idzie przez `radio.ptt()`, nie „gołym” `TX1;` z UI. Dzięki temu watchdog i limit czasu nadawania działają tak samo lokalnie i zdalnie.

## 6. Profile radia (dane, nie kod)

Autodetekcja po `ID;` po połączeniu. Jeśli odpowiedź nie zgadza się z wybranym profilem, ostrzeżenie i możliwość ręcznego wyboru.

Wartości poniżej pochodzą z podręczników z rozdziału 1.

```json
{
  "id": "ft-710",
  "name": "Yaesu FT-710",
  "idCode": "0800",
  "cat": {
    "portRole": "enhanced-CAT-1",
    "baudDefault": 38400,
    "baudAllowed": [4800, 9600, 19200, 38400, 115200],
    "stopBitsDefault": 2,
    "stopBitsAllowed": [1, 2],
    "dataBits": 8,
    "parity": "none",
    "menuRate": "FUNC → OPERATION SETTING → GENERAL → CAT-1 RATE",
    "menuStop": "FUNC → OPERATION SETTING → GENERAL → CAT-1 CAT-3 STOP BIT"
  },
  "powerWatts": [5, 100],
  "bandSelect": { "160": "00", "80": "01", "60": "02", "40": "03", "30": "04", "20": "05", "17": "06", "15": "07", "12": "08", "10": "09", "6": "10", "gen": "11" },
  "smeterP1": "fixed-0",
  "notes": "CAT-2 (Standard) może też nieść CAT, ale przy RTS/DTR trzeba wyłączyć PTT sprzętowe. Panel używa CAT-1. BS 11 w tym modelu to 70 MHz/GEN. SM P1 jest stałe (0)."
}
```

Różnice, które profil musi mieć jako dane:

| Pole | FT-710 | FTDX10 | FTDX101D | FTDX101MP |
| --- | --- | --- | --- | --- |
| Odpowiedź `ID;` | `0800` | `0761` | `0681` | `0682` |
| `FA` dotyczy | VFO-A | VFO-A | MAIN | MAIN |
| `PC` (W) | 005–100 | 005–100 | 005–100 | 005–200 |
| `BS` 11 / dodatkowe | 11 = 70 MHz/GEN | 11 = GEN, 12 = MW | 11 = GEN, 17 = 70 MHz | jak 101D |
| `SM` P1 | stałe 0 | stałe („Fixed”) | 0 = MAIN, 1 = SUB | jak 101D |
| `RM` | P1: 1 S (Main), 4 ALC, 6 SWR; P3 stałe 000 | podobnie, P1=9 nieużywane | P1: 1 S MAIN, 2 S SUB, 4 ALC, 6 SWR, 9 TEMP; P2/P3 = lewy/prawy wskaźnik | jak 101D |
| Prędkości w CAT OM | 4800–115200, domyślnie 38400 na CAT-1 i CAT-3; CAT-2 fabrycznie 4800 | menu CAT RATE: 4800 / 9600 / 19200 / 38400 (brak 115200 w podręczniku CAT) | jak FTDX10 | jak FTDX10 |
| Stop bity | 1 albo 2, fabrycznie 2 (gwiazdka w „Communication Parameters”); CAT-2: zawsze 1 | w podręczniku CAT nie ma pozycji STOP BIT — niewiadoma, sprawdzić w menu radia albo empirycznie | jak FTDX10 | jak FTDX10 |
| `AI` | osobno dla CAT-1/2/3; po wyłączeniu radia wraca na OFF | tylko przy kablu USB; po wyłączeniu radia wraca na OFF | jak FTDX10 | jak FTDX10 |

Domyślnej prędkości CAT dla FTDX10 i FTDX101D podręczniki CAT nie podają wprost (kolumna cyfr przy pozycji menu to długość parametru EX, nie wartość fabryczna). Trzeba ją odczytać w menu radia: OPERATION SETTING → GENERAL → CAT RATE. Nie zakładamy 38400 bez sprawdzenia.

## 7. Komendy CAT (zweryfikowane)

Format we wszystkich trzech podręcznikach: dwa znaki komendy (wielkość liter obojętna), parametry o stałej liczbie cyfr, terminator `;`. Przykład z FT-710 / FTDX10 / FTDX101: ustawienie 14,250 MHz to `FA014250000;`, odczyt `FA;`, odpowiedź `FA014250000;`. Częstotliwość `FA`/`FB`: 9 cyfr, zakres 000030000–075000000 Hz.

Kolumna AI w listach komend: `O` oznacza, że po `AI1;` radio samo wysyła tę ramkę przy zmianie stanu. `SM` ma AI = `X` we wszystkich trzech podręcznikach — S-metr trzeba odpytywać. `RM` i `FA` mają AI = `O`. Po wyłączeniu radia AI wraca na OFF; po każdym połączeniu trzeba wysłać `AI1;` ponownie, jeśli korzystamy z auto-informacji.

| Cel | Zapis (przykład) | Odczyt | Uwagi ze źródła |
| --- | --- | --- | --- |
| Częstotliwość VFO-A / MAIN | `FA014250000;` | `FA;` | 9 cyfr w hercach. `FB` to VFO-B / SUB. AI = O. |
| Tryb | `MD02;` = MAIN USB | `MD0;` | P1: 0 MAIN, 1 SUB. P2: 1 LSB, 2 USB, 3 CW-U, 4 FM, 5 AM, 6 RTTY-L, 7 CW-L, 8 DATA-L, 9 RTTY-U, A DATA-FM, B FM-N, C DATA-U, D AM-N, E PSK, F DATA-FM-N. Na 80/40 typowo LSB, na 20/15/10 USB. |
| Moc | `PC100;` = 100 W | `PC;` | 3 cyfry. Zakres zależny od profilu (005–100 albo 005–200). |
| S-metr | — (brak Set) | `SM0;` | Odpowiedź `SM0xxx;` (000–255). Na FTDX101D: `SM0;` MAIN, `SM1;` SUB. AI = X, tylko polling. |
| SWR / ALC | — | `RM6;` SWR, `RM4;` ALC | `RM1;` to S. Wartość 000–255. AI = O. Znaczenie P2/P3 zależy od profilu. |
| PTT (CAT TX) | `TX1;` włącza, `TX0;` wyłącza | `TX;` | P1=0: RADIO TX off i CAT TX off. P1=1: RADIO TX off, CAT TX on. P1=2: tylko w odpowiedzi — RADIO TX on, CAT TX off (nadawanie z radia, nie z CAT). |
| Stan zbiorczy | — | `IF;` | Częstotliwość, clarifier, tryb, VFO/pamięć, simplex/split. AI = O. Dobre do synchronizacji po połączeniu. |
| Auto-informacja | `AI1;` / `AI0;` | `AI;` | Patrz akapit wyżej. |
| Wybór pasma | `BS03;` = 7 MHz | brak Read | Tylko Set. 01=3,5 / 03=7 / 05=14 / 07=21 / 09=28 MHz. Mapowanie 11+ jest różne w profilach. |
| Identyfikacja modelu | — | `ID;` | 4 cyfry, tabela w rozdziale 6. |
| RX/TX i blokada | — | `RI0;` (FT-710) | P4: 0 RX, 1 TX, 2 TX INHIBIT. Przydatne do potwierdzenia stanu PTT. AI = O. |

Komenda `SS` (SPECTRUM SCOPE) w FT-710 steruje tylko wyświetlaczem radia (szybkość, kolor, zakres, tryb wodospadu). `SS` P2=1 PEAK to LV1–LV5, czyli intensywność kolorów, a nie pamięć szczytów. CAT nie oddaje próbek widma. Wodospad w panelu budujemy z audio USB.

Parametry portu FT-710 (podręcznik, „Communication Parameters”, fabryczne oznaczone gwiazdką): asynchronicznie, CAT-1/CAT-3 fabrycznie 38400 bps, CAT-2 fabrycznie 4800 bps, 1 bit startu, 8 bitów danych, 1 albo 2 bity stopu (fabrycznie 2; CAT-2 zawsze 1), bez parzystości. Timeout CAT (CAT-1 TIME OUT TIMER): 10 / 100 / 1000 / 3000 ms — wartości w menu są potwierdzone, wartości fabrycznej z tekstu PDF nie odczytano (wyróżnienie typograficzne zginęło w ekstrakcji). To timeout radia na ramkę CAT, nie nasz watchdog PTT.

## 8. Protokół WebSocket (mostek)

Jedno połączenie WSS na CAT, sterowanie i sygnalizację WebRTC. Ramki binarne audio idą WebRTC, nie WebSocketem. Wersja protokołu w polu `v`. Każda prośba ma `id`; zdarzenia niesolicytowane (AI, timeout PTT) mają `id: null`.

Autoryzacja zaraz po otwarciu gniazda. Bez udanego `auth` mostek zamyka połączenie. Heartbeat co 1 s, obowiązkowy przez cały czas `tx=true`. Brak dwóch heartbeatów z rzędu albo zanik WSS → mostek sam wysyła `TX0;` i wycisza audio TX.

Przykłady:

```json
{"v":1,"id":"1","type":"auth","token":"<sekret>"}
{"v":1,"id":"1","type":"auth_ok","radio":"FT-710","idCode":"0800","txArmed":false}

{"v":1,"id":"2","type":"cat","cmd":"FA;"}
{"v":1,"id":"2","type":"cat","raw":"FA014250000;"}

{"v":1,"id":null,"type":"cat","raw":"FA014200000;"}

{"v":1,"id":"3","type":"ptt","on":true}
{"v":1,"id":"3","type":"ptt_ok","on":true,"untilMs":180000}

{"v":1,"id":null,"type":"ptt","on":false,"reason":"watchdog"}

{"v":1,"id":"4","type":"ping","t":1732220000000}
{"v":1,"id":"4","type":"pong","t":1732220000000}

{"v":1,"id":"5","type":"webrtc-offer","sdp":"..."}
{"v":1,"id":"5","type":"webrtc-answer","sdp":"..."}
{"v":1,"id":null,"type":"webrtc-ice","candidate":"..."}
```

Zasady:

- `cat` jest przezroczystym tunelem ramek tekstowych. Parser CAT zostaje we frontendzie (i w profilach).
- `ptt` jest wyjątkiem: mostek sam wystawia `TX1;` / `TX0;`, pilnuje limitu czasu i zbrojenia TX. Surowy `TX1;` w `cat` mostek odrzuca.
- Jednocześnie tylko jedna sesja może mieć PTT. Druga dostaje błąd `busy`.
- `txArmed` musi być włączone przy komputerze (przełącznik w oknie albo w zasobniku mostka). Domyślnie wyłączone.

## 9. Mostek — technologia i audio

Rekomendacja: **Go**, jeden plik `.exe` na Windows, bez runtime’u, kompilacja krzyżowa z Linuksa. Port szeregowy: `go.bug.st/serial`. WebSocket: standardowa biblioteka. WebRTC: Pion. Audio USB: WASAPI (np. przez thin wrapper). Ikona w zasobniku, dwuklik uruchamia mostek i serwuje frontend pod adresem Tailscale (HTTPS dzięki Tailscale, albo HTTP tylko w sieci Tailscale — decyzja w rozdziale 13).

Alternatywy, jeśli prototyp miałby powstać szybciej: Node (np. `serialport` + `ws` + `wrtc`) spakowany do jednego exe, albo Python + PyInstaller. Oba dają większy plik i runtime. Na produkt wybieramy Go.

Audio:

- Radio zgłasza się jako karta USB: wejście = odsłuch RX, wyjście = sygnał do nadajnika. Mostek i frontend muszą wybierać to urządzenie z nazwy, nie „domyślny głośnik / mikrofon”.
- Lokalnie: `getUserMedia` z wyborem urządzenia, FFT (`AnalyserNode`) → wodospad + warstwa Peak Hold (ślad maksimum, kasowany ręcznie albo po N sekundach — jak Icom 10 s / nieskończoność).
- Zdalnie: mostek koduje RX do WebRTC (Opus) i odtwarza strumień TX z telefonu w wyjście USB tylko przy wciśniętym PTT. Poza PTT wyjście jest wyciszone.
- Zapowiedzi CQ: plik/blob w przeglądarce; lokalnie odtwarzane do wyjścia USB, zdalnie — albo odtwarzane po stronie mostka (mniej jittera; **założenie do potwierdzenia w E4**), albo przez WebRTC z telefonu.

Latencja audio WebRTC jest niewiadomą do zmierzenia (rzędu dziesiątek–setek milisekund, zależnie od sieci i buforów). Nie zakładamy, że nadaje się do szybkich zawodów, zanim E4 tego nie zmierzy.

## 10. Log zawodowy (tylko miejsce w architekturze, E6)

Moduł `log` w pełnej wersji zawodowej (dupe, numer seryjny, Cabrillo) zostaje na E6. Makieta pokazuje już pasek wpisu QSO: pole znaku korespondenta, pola uzupełniane ze stanu radia (częstotliwość, pasmo, emisja, UTC, RST) oraz dane z lookupu QRZ (imię, QTH, lokator) i przycisk wysyłki do QRZ Logbook. Frontend ma punkt wpięcia `log.hooks` / `qrz`, żeby później nie rozsadzać UI.

Model QSO (pola stałe):

- `tsUtc` (ISO-8601, zawsze UTC)
- `call`
- `freqHz`, `band`, `mode` (z radia w chwili zapisu, nie z ręcznego wpisu, z możliwością poprawki)
- `rstSent`, `rstRcvd`
- `serialSent`, `serialRcvd` (numer seryjny zawodów)
- `exchangeSent`, `exchangeRcvd` (wolne pole na inne wymiany)
- `comment`

Interfejs (do zaimplementowania w E6):

```text
init(contestProfile) -> void
nextSerial() -> number
isDupe(call, band, mode) -> boolean
add(qso) -> qso
update(id, patch) -> qso
list(filter) -> qso[]
exportAdif() -> string
exportCabrillo(header) -> string
```

Przechowywanie: IndexedDB w przeglądarce (działa też w PWA offline do podglądu). Eksport pliku z telefonu i z komputera. Synchronizacja między urządzeniami i reguły konkretnych zawodów — poza zakresem E6, nie projektujemy ich teraz. Nie logujemy tokenu mostka ani surowego audio.

## 11. Moduł QRZ (logbook i lookup)

Dwa osobne interfejsy QRZ, dwa osobne sekrety. Źródła odczytane 21.11.2026: [QRZ Logbook API Developer Guide](https://docs.qrz.com/development/logbook-api/) oraz [QRZ XML Interface Specification 1.34](https://docs.qrz.com/development/xml-spec/).

### 11.1 Logbook API — wpis QSO

- Endpoint: `POST https://logbook.qrz.com/api`, dane jako `application/x-www-form-urlencoded` (`name=value`).
- Obowiązkowe pola żądania: `KEY` (klucz API konkretnego logbooka, dostępny w ustawieniach QRZ Logbook; nie jest to hasło do konta) oraz `ACTION`.
- Wpis jednego QSO: `ACTION=INSERT` oraz `ADIF=…` (jeden rekord ADIF, zakończony `<eor>`). Przykład z dokumentacji:

```
KEY=ABCD-0A0B-1C1D-2E2F&ACTION=INSERT&ADIF=<band:3>80m<mode:3>SSB<call:4>XX1X<qso_date:8>20140121<station_callsign:5>AA7BQ<time_on:4>0346<eor>
```

- Atrybuty wymagane przez model logbooka (dokumentacja): znak stacji nadającej (`station_callsign`), znak korespondenta (`call`), data i czas QSO (`qso_date`, `time_on`), pasmo (`band`), emisja (`mode`). `bookid` wynika z klucza API, nie jest wysyłany.
- Odpowiedź INSERT: `RESULT=OK` albo `FAIL` / `REPLACE` / `AUTH`, plus `LOGID`, `COUNT`, ewentualnie `REASON`. Opcja `OPTION=REPLACE` nadpisuje duplikat (w tym potwierdzone QSO — dokumentacja ostrzega).
- Dostęp do logbooka przez API jest w aktualnej dokumentacji opisany jako funkcja abonamentowa: „Any level of subscription provides access.” Starsza strona (`qrz.com/docs/logbook30/api`) wspominała o poziomie XML lub wyższym — przy implementacji potwierdzić aktualny wymóg na koncie SQ9TN.
- Każde żądanie musi mieć rozpoznawalny nagłówek `User-Agent` (nazwa aplikacji i wersja albo znak + nazwa skryptu, max 128 znaków). Dokumentacja zastrzega limity dla typowych agentów bibliotek (`python-requests`, `node-fetch`).
- Inne akcje (na później, nie do makiety): `STATUS`, `FETCH`, `DELETE`. DELETE jest nieodwracalne.

Konwencja ADIF do potwierdzenia przy pierwszym prawdziwym INSERT: LSB/USB zapisujemy jako `MODE=SSB` i ewentualnie `SUBMODE=USB`/`LSB` (ADIF 3). Dokumentacja QRZ w przykładzie używa `SSB`. Nie zgadujemy, czy sam `MODE=USB` zostanie przyjęty.

### 11.2 Lookup XML — imię, QTH, lokator (opcjonalnie)

- Osobna usługa: [XML Interface 1.34](https://docs.qrz.com/development/xml-spec/), adres `https://xmldata.qrz.com/xml/current/`.
- Logowanie: `username` i `password` konta QRZ (nie klucz logbooka). Serwer zwraca klucz sesji; kolejne zapytania: `s=<session>;callsign=SP5ABC`.
- Pełne pola wymagają płatnej subskrypcji Callbook Data / XML. Bez niej zwracany jest ograniczony zestaw pól, głównie do testów.
- Pola przydatne w pasku QSO (specyfikacja): `fname` (imię), `name` (nazwisko), `addr2` (miasto), `grid` (lokator), opcjonalnie `name_fmt`, `country`.
- Lookup jest opcjonalny: panel działa bez niego (ręczne RST i pusty wiersz „z QRZ”). Subskrypcja XML to osobna decyzja.

### 11.3 Gdzie to wołamy i jak trzymamy sekrety

- **Niewiadoma: CORS.** Dokumentacja QRZ nie opisuje nagłówków CORS. Założenie projektowe, do potwierdzenia przy pierwszej próbie z mostka i z przeglądarki: żądania z `file://` i z frontendu w Chrome zostaną odrzucone. Dlatego zarówno `INSERT`, jak i lookup XML idą wyłącznie przez mostek (E4), nigdy wprost z strony.
- Klucz API logbooka i hasło QRZ siedzą tylko w konfiguracji mostka (lokalny plik poza repozytorium albo schowek systemowy). Frontend wysyła po WSS wyłącznie dane QSO (`call`, ADIF, prośbę o lookup), nigdy sekretu.
- Na makiecie przycisk „Zaloguj na QRZ” jest świadomie **symulacją** (bez sieci, bez klucza).
- Interfejs mostka (szkic):

```text
qrz.lookup(call) -> { fname, name, addr2, grid, country } | { limited: true } | { error }
qrz.insert(adif) -> { ok, logid } | { error, reason }
```

Szkic wiadomości WebSocket:

```json
{"v":1,"id":"20","type":"qrz-lookup","call":"SP5ABC"}
{"v":1,"id":"20","type":"qrz-lookup-ok","fname":"Piotr","addr2":"Warszawa","grid":"KO02md"}
{"v":1,"id":"21","type":"qrz-insert","adif":"<call:6>SP5ABC<band:3>20m<mode:3>SSB<...>"}
{"v":1,"id":"21","type":"qrz-insert-ok","logid":"130877825"}
```

## 12. Bezpieczeństwo

- Dostęp tylko w sieci Tailscale. Brak przekierowania portów i braku publicznego IP mostka.
- Token (albo hasło) w mostku, osobny od Tailscale. Tailscale chroni sieć; token chroni aplikację, gdy ktoś już jest w tailnecie.
- `txArmed` przy komputerze, domyślnie OFF.
- Watchdog: zerwanie WSS, brak heartbeat albo zamknięcie karty → `TX0;` i wyciszenie TX audio. Lokalnie to samo przy `pointerup` / `pointercancel` / `blur` / `beforeunload` (jak w pliku testowym).
- Limit czasu CAT TX (wartość do decyzji, propozycja: 180 s), potem `TX0;`.
- PTT tylko przytrzymaniem, bez zatrzasku w pierwszej wersji.
- Jedna sesja TX naraz.
- Frontend i mostek pokazują wyraźnie, czy radio nadaje.
- Operator odpowiada za identyfikację i za to, że nadajnik nie zostaje bez nadzoru. To nie jest porada prawna; to warunek projektowy.
- Sekretów nie wklejamy do repozytorium ani do logów. Klucz API QRZ Logbook i hasło do lookupu XML trzyma tylko mostek, nigdy strona w przeglądarce.

## 13. Web Serial na telefonie — zweryfikowane

Telefon steruje radiem wyłącznie przez mostek, nie przez USB OTG.

- Dokumentacja Chrome („Use the Web Serial API”) podaje wsparcie Web Serial na pulpicie (ChromeOS, Linux, macOS, Windows) od Chrome 89. Dla Androida opisuje polyfill WebUSB, i to tylko gdy sterownik systemowy nie zajął urządzenia.
- Chrome 138 (czerwiec 2025): Web Serial na Androidzie przez Bluetooth RFCOMM, nie przez USB. Polityka `SerialAllowUsbDevicesForUrls` miała poczekać na systemowe wsparcie portów przewodowych.
- PSA blink-dev, 10 lutego 2026: pełne Web Serial na Androidzie (w tym porty nie-BT) ma iść przez Android Serial API, dostępne w 2026 Q2 na ograniczonej puli urządzeń; pozostałe urządzenia bez zmiany (pusta lista portów). Szacunek: kamień M149.
- Intent to Ship: kamień M148/M149, flaga `WebSerialWiredDevicesAndroid`. Komentarz z 25 marca 2026: API ma być w Androidzie 17, ale tylko urządzenia skonfigurowane do ekspozycji portów przewodowych zwracają niepustą listę; inne zawsze pustą.
- Can I Use, stan na dzień dokumentu: Chrome for Android 157 oznacza Web Serial jako wspierane — to nie jest to samo, co „każdy telefon zobaczy CP210x radia po USB”.
- Zgłoszenie z 19 października 2026 (Chrome 155, tablet Android 16): `Could not find Android Serial Service`; osobno wspomniany brak enumeracji adaptera FTDI w Chrome 149.

Wniosek do projektu: nawet jeśli `navigator.serial` istnieje w Chrome na telefonie, typowy telefon z radiem na USB (CP210x) nie jest niezawodną ścieżką. Ścieżka docelowa to mostek na komputerze + PWA.

`file://` zostaje dla testów E1–E3 (Web Serial w Chrome na pulpicie). PWA, `getUserMedia` i WebRTC w E4–E5 wymagają kontekstu bezpiecznego: localhost albo HTTPS (np. przez Tailscale). Tego nie zgadujemy dalej — sprawdzimy w E3/E4.

## 14. Ryzyka i niewiadome

- Test CAT na FT-710 jeszcze nie przeszedł na żywym radiu. Cały projekt stoi, dopóki E1 nie pokaże częstotliwości.
- Latencja i jakość audio WebRTC (zawody SSB) — do pomiaru w E4.
- Nazwa i częstotliwość próbkowania karty USB radia — do odczytu w systemie po podłączeniu, nie zgadujemy.
- Port COM jest wyłączny. WSJT-X, Flrig i loggery nie mogą trzymać tego samego Enhanced COM naraz. (Założenie typowe dla Windows; potwierdzić w użytkowaniu.)
- Domyślna prędkość CAT FTDX10 / FTDX101D i stop bity tych modeli: nie wynikają wprost z podręczników CAT. Sprawdzić w menu przed próbą.
- Czy odtwarzanie CQ lepiej zostawić w mostku, czy w przeglądarce — decyzja po E4.
- WebRTC w samej sieci Tailscale (czy wystarczą kandydaty host, czy potrzebny STUN, wyjątkowo TURN) — do sprawdzenia w E4.
- Regulaminy zdalnego nadawania w zawodach i w pozwoleniu — operator musi je znać; aplikacja tylko ułatwia szybkie wyłączenie TX.
- CORS i aktualny poziom abonamentu QRZ potrzebny do INSERT oraz do pełnego lookupu XML — potwierdzić przy pierwszej integracji (rozdział 11).


## 15. Plan etapów

Każdy etap ma jedno kryterium odbioru. Dopóki nie jest spełnione, nie zaczynamy następnego.

| Etap | Zakres | Odbiór |
| --- | --- | --- |
| **E1** Test CAT | Istniejący (ew. poprawiony) pojedynczy HTML, Web Serial, `FA;` i PTT. Sterownik CP210x, port Enhanced, prędkość i stop bity jak w radiu. | Chrome na komputerze pokazuje rzeczywistą częstotliwość VFO. PTT na sztucznym obciążeniu albo małej mocy działa tylko przez czas przytrzymania. |
| **E2** Panel lokalny | Ten sam plik HTML: pokrętło VFO (`FA`), pasma (`BS`), tryb (`MD`), moc (`PC`), odczyt `IF` / `AI1`, S-metr (`SM`, polling). Warstwa `transport` już wyodrębniona, profil FT-710 jako JSON. | Kręcenie pokrętłem zmienia częstotliwość na radiu; gałka radia wraca na ekran. |
| **E3** Audio i wodospad | Web Audio z karty USB, wodospad z Peak Hold, nagrywanie, odtwarzanie CQ przy PTT. Nadal jeden HTML, jeśli `file://` wystarczy do audio; w przeciwnym razie lokalny serwer dev (to jeszcze nie mostek zdalny). | Słychać RX w przeglądarce, widać ślad stacji po zejściu z nadawania, CQ wychodzi w eter tylko przy trzymanym PTT. |
| **E4** Mostek i zdalnie | Mostek Windows (Go, jeden exe): WSS, watchdog, `txArmed`, limit PTT, WebRTC, serwowanie frontendu. Próba przez Tailscale z drugiego urządzenia w domu. | Telefon w sieci Tailscale czyta VFO, kręci częstotliwością, słyszy RX, nadaje głosem; po zerwaniu sieci radio wraca na odbiór samo. Zmierzona latencja audio. |
| **E5** PWA na telefon | Manifest, ekran główny, układ dotykowy (duże PTT, pokrętło gestem), ten sam kod co pulpit. | Panel działa z ikony na telefonie, bez sklepu z aplikacjami. |
| **E6** Log | Implementacja interfejsu z rozdziału 10 oraz mostka QRZ z rozdziału 11: wpis QSO, numer seryjny, dupe, ADIF, Cabrillo, INSERT do QRZ Logbook, opcjonalny lookup XML. | Można wyeksportować poprawny plik i (przy kluczu API) zapisać próbne QSO w logbooku QRZ. |

Po E1 wolno ruszać E2. Profile FTDX10 / FTDX101D można dodać, gdy FT-710 działa, bez zmiany UI — tylko nowy JSON i próba `ID;`.

## 16. Źródła

- Podręczniki CAT (linki w rozdziale 1), odczyt przez pobranie PDF i `pdftotext`, 21.11.2026.
- Chrome: https://developer.chrome.com/docs/capabilities/serial oraz https://developer.chrome.com/release-notes/138
- blink-dev: „PSA: Web Serial API on Android” (10.02.2026), „Intent to Ship: Web Serial API on Android” (ok. 24–25.03.2026)
- Can I Use: https://caniuse.com/web-serial
- Chromium issue 575560143 (19.10.2026) i wspomniane 527954008 (FTDI na Android Chrome 149)
- QRZ Logbook API: https://docs.qrz.com/development/logbook-api/ (odczyt 21.11.2026)
- QRZ XML Interface Specification 1.34: https://docs.qrz.com/development/xml-spec/ (odczyt 21.11.2026)

## sTRXdr (od 5.12.2026) – wiele radiów
- Osobny program w `strxdr/` (źródła `strxdr/src`, stan `strxdr/POSTEP.md`), baza s710dr 2.0.1. Porty 8712/8713, dane %APPDATA%\sTRXdr, import ustawień s710dr przy pierwszym starcie.
- Wnętrze mówi dialektem CAT FT-710; warstwa `Driver` (radio.go, drv_ft710/drv_ftdx101/drv_ic7300.go) tłumaczy lub pomija komendy; caps ukrywają brakujące funkcje w UI.
- Widmo: z radia (FT-710 FT4222, IC-7300 CI-V 27), SDR zewnętrzny (rtl_tcp), przemiatanie S-metrem, brak. Mapa funkcji: `strxdr/docs/MAPA-FUNKCJI.md`.
- 2.2.0 Winlink (winlink.go, winlink_windows.go, web/winlink.js; EMISJE → WINLINK): Pat 1.1.0 (MIT) + ardopcf 1.0.4.1.3 (GPL) pobierane na żądanie do %LOCALAPPDATA%\sTRXdr\winlink (nie w instalatorze). Pat i ardopcf nie dotykają portu COM: most zgodny z rigctld na 127.0.0.1 (losowy port) – QSY przez Rig.Tune (kolejka CAT), PTT przez kontroler PTT (owner „winlink”, beat co 150 ms, twardy limit 30 s, TX0 przy rozłączeniu). Moduł „winlink” = ustawienia radia jak FT8 (DATA-U, PL001), ModeEnter/ModeExit; inny moduł, wyłączenie i zamknięcie programu zabijają procesy (Windows: job object kill-on-close). Skrzynka przez /api/winlink/pat/* (pośrednik do API Pat, tylko lokalnie, lista dozwolonych ścieżek). Treść wiadomości ISO-8859-1 – polskie litery zamieniane na łacińskie. Tłumacz (whisper) też w %LOCALAPPDATA%\sTRXdr\whisper; wspólne pobieranie dlState/fetchTo/unzipPick.


### Stan sTRXdr 2.2.2 (12.12.2026, commit c0e1579, tag v2.2.2)
**Radia (warstwa `Driver`, profile jako tabele danych):**
- Natywne stabilne: **FT-710** (widmo FT4222), **FTDX101D**, **IC-7300** (CI-V 27 – widmo). Zachowanie bez zmian w 2.2.2 (test regresji ramek).
- Natywne **beta** (tabele `yaesuProf`/`icProf`, `drv_beta_test.go`): **FTDX10** (ID 0761, bez widma po USB CAT → zewnętrzny SDR np. przy sprzętowym wyjściu IF, sweep albo brak; radio testowe), **FTDX3000** (ID 0462, FA/FB 8 cyfr, bez BS02/SS/EX; widmo SDR/sweep), **IC-7300MK2** (B6h), **IC-7610** (98h, ATT 0/6/12/18 dB).
- **Inne radio (Hamlib)** – izolowany `drv_hamlib.go`: rigctld po TCP (własny z `-m/-r/-s` albo zewnętrzny host:port), PTT przez CAT albo linią RTS/DTR (`hamlibptt.go`: `-P/-p`), Hamlib 4.7.2 pobierany na żądanie; bez widma radia; wejście tylko przy `Radio.Model=hamlib`.
- **Rotor** – `rotor.go`: klient rotctld (TCP 4533; `p`, `P az el`, `S`), jedno połączenie, STOP przed innymi poleceniami, granice i zakładka > 360°, blokada i zatrzymanie przy TX; `web/rotor.js`, tarcza z mapą azymutalną `web/rotdial.js`.
- **Serwer CAT (3.2.0)** – `catsrv.go`, `catsrvcmd.go`: sTRXdr udaje rigctld (Hamlib NET rigctl, protokół 1, tryb VFO `\chk_vfo`=1) na 127.0.0.1:4532 (`Config.CatSrv`, polecenie `catSrvCfg`, stan `Status.CatSrv`). Odczyty z `Rig.State()` (bez ruchu CAT), zmiany tylko przy innej wartości: `Tune`, `SetMode` (bez szerokości), split `ST0/ST1`, VFO B `FB…` przez `Rig.Set`. PTT: owner „catsrv” w `ptt.go`, beat co 150 ms, jedno połączenie naraz, TX0 przy rozłączeniu/wyłączeniu, twardy limit 3 min. Hamlib „zewnętrzny rigctld” na porcie serwera = błąd (`catSrvIsSelf`).
- **Port dla HRD Logbook (po 3.7.0)** – `hrdsrv.go`: udaje HRD Rig Control (format v5/v6) na 127.0.0.1:7809 (`Config.HRD`, polecenie `hrdCfg`, stan `Status.HRD`). Start i stan wspólne z serwerem CAT (`srvSlot` w `catsrv.go`). Tylko częstotliwość i emisja, bez PTT i przycisków. Spot: częstotliwość, emisja, po 0,3 s jeszcze raz częstotliwość.

**Emisje (okno EMISJE):** CW (pre-roll PTT), FT8 (wodospad WSJT-X, mapa stacji), PSK31, SSTV, RTTY 45,45 Bd/170 Hz (pakiet `rtty`), Winlink (Pat + ardopcf na żądanie, most rigctld; nazwa karty audio w Windows np. `USB Audio Device`/`USB Audio CODEC`, konto zakładane przez Winlink Express/Telnet). Wspólne: `digiTxCheck`/`digiSendPCM`, watchdog PTT, limit TX.

**Audio DSP:** Spatial Audio (mono→stereo, Haas + crossover), bramka VAD, tłumacz mowy whisper.cpp (na żądanie, 12 języków docelowych + tylko transkrypcja).

**UI:** 9 języków interfejsu (PL, EN, DE, AR z RTL, RU, IT, FR, ES, PT; `web/i18n.js`, `web/m/i18n.js`, test zgodności kluczy `testdata/i18n_test.js`); Wygląd: palety widma + paleta koloru czcionki (`--txt`, zapis, „Zeruj wygląd”); telefon `/m/`: pasek SPAN pod widmem + `−`/`+` (poniżej najwęższego SPAN/SDR – powiększenie ×2/×4/×8); auto-aktualizacja w zakładce Wersja (`updater.go`, `https://strxdr.netlify.app/latest.json`, `_headers` no-cache, blokada przy TX); szybki SWR sweep (FM 5 W, 41 punktów, limit 30 s); Ustawienia → Problemy i rozwiązania (`web/prob.js`).
- Ikona: nowe logo `strxdr/logo/sTRXdr-logo-1024.png` w exe (`winres/sTRXdr.ico`), instalatorze (wizard/header), `web/favicon.ico`, `web/m/icon-*.png`; od 2.2.2 linki ikon z `?v=2.2.2` (Chrome trzymał w pamięci favicon s710dr pod tym samym adresem → stara ikona na pasku).

**Wydanie:** `build.sh` (wersja tylko w `main.go` → rc/manifest/syso/NSIS, `go test`, exe) → `pakuj.sh` (makensis + kontrola 7z exe w instalatorze, bez PDF i bez plików sum). Instrukcje PDF PL/EN tylko w `strona/download/`; strona Netlify z `strxdr/strona/` (paczka `strxdr-strona-netlify.zip`).

- 2.2.2 (YAE-28): launchInstaller w updater_windows.go (ShellExecuteW „open”, sukces gdy wynik > 32) i updater_other.go. Winlink: WinlinkConf.Gateways *[]WinlinkGateway (json gateways, wskaźnik: brak pola = lista bez zmian), normalizacja wlGatewaysNorm, wlFreqNorm (przecinek → kropka); UI w web/winlink.js (wlGwSel, wlGwName, wlGwAdd, wlGwDel).


## Android (od 2.3.0, 14.12.2026)
- strxdr/android/ (Gradle: core = Kotlin JVM, protokół/kodeki/PTT z testami; app = telefon; wear = Wear OS). Narzędzia: /workspace/tools/android/env.sh. Klucz: strxdr/android-keys/.
- Telefon: WebView z /m/ + mostek JS STRXApp (web/m/mapp.js, w przeglądarce nic nie zmienia) – DRY z wersją www. Natywna usługa RadioService (drugie połączenie /ws, maxFps 0.2) trzyma odsłuch, PTT (beat 150 ms), mikrofon, MediaSession (Android Auto, zegarki) i WearHub.
- Wear OS ↔ telefon: Data Layer MessageClient, ścieżki /strxdr/cmd i /strxdr/state, capability strxdr_phone / strxdr_watch.
- Aplikacja rozmawia wyłącznie z backendem sTRXdr (port LAN 8713 / Tailscale), żadnych komend CAT po stronie Androida.

## Linux (od 2.3.0, 14.12.2026)
- Jeden plik AppImage x86_64 (`src/build-linux.sh`, wołany z `build.sh` – każda budowa = Windows + Linux), cgo, glibc ≥ 2.34; w środku AppRun, .desktop, ikona, licencje, `99-strxdr.rules`.
- Kod wspólny z Windows, różnice w plikach `*_linux.go` / `*_windows.go`: `ft4222.go` (wspólny) + `ft4222_dl.go (Linux + macOS)` (dlopen libft4222.so – użytkownik dostarcza, licencja FTDI) / `ft4222_windows.go`; `sys_linux.go` (sysfs USB 0403:601c, uprawnienia, dialout, ALSA dla ardopcf); `window_linux.go` (Chrome/Chromium --app, xdg-open, sprzątanie procesów profilu przez /proc); `updater_linux.go` (podmiana $APPIMAGE).
- Dane: ~/.config/sTRXdr (dziennik sTRXdr-diag.txt, ustawienia), narzędzia: ~/.local/share/sTRXdr/<narzędzie>. Whisper/rigctld/rtl_tcp z PATH.
- Lista „Wspierający projekt”: jedno źródło `src/web/supporters.js` (okno PC i telefon m/).

## macOS (beta, od 2.3.0-dev, 14.12.2026)
- sTRXdr.app uniwersalna (Intel x86_64 + Apple M arm64) w zip: `src/build-mac.sh` (wołany z build.sh), budowa krzyżowa na Linuksie: zig cc jako CC/konsolidator (strxdr/mac-work/tools), frameworki Go (CoreFoundation, Security, libresolv) tylko jako kikuty .tbd generowane z `cgo_import_dynamic` w GOROOT – bez SDK Apple. `src/mac/mactool.py`: lipo, icns, zip, kontrola Mach-O i podpisu ad hoc arm64. Wynik: strxdr/paczka/macos/.
- Kod: `portenum_darwin.go` + `ioreg.go` (porty /dev/cu.* z VID/PID z `ioreg`, bez IOKit), `portenum_other.go` (enumerator Windows/Linux) – jedno `detailedPorts()`; `window_darwin.go` (Chrome/Chromium/Edge/Brave --app, `open`, pkill po profilu); `updater_darwin.go` (zip → podmiana sTRXdr.app; latest.json `mac.url`); `ft4222_dl.go` (dlopen libft4222.dylib, najpierw libftd2xx.dylib). Dane: ~/Library/Application Support/sTRXdr.
- Bez podpisu Apple (Gatekeeper: Otwórz mimo to / xattr), bez testu na Maca – lista w strxdr/mac-work/MAC-DO-WYDANIA.md.

## Strona i instrukcje 2.3.0 (14.12.2026)
- Strona: strxdr/strona/ (zawartość = zip Netlify), git poza nią: strxdr/strona-git. Język startowy: /geo.js podmieniany w _redirects (Country=pl → geo-pl.js, inaczej geo-xx.js), fallback język przeglądarki, zapamiętany wybór PL/ENG ma pierwszeństwo. OG: assets/og.png 1200×630 (źródło strxdr/strona-og/).
- Link kawy: jedna stała COFFEE_URL w src/web/supporters.js (lista „Wspierający projekt” + ikonka „buy coffee”, PC/Linux i m/).
- Instrukcje: strxdr/instrukcja/INSTRUKCJA-PL.md / -EN.md → pdf.py pl|en (wersja z src/main.go); skrypt zloz-2.3.0.py + ch-pl.md/ch-en.md złożył rozdziały 2.3.0.

## sTRXdr 3.0.3 (15.12.2026) – nowe elementy
- **Sweep S-metrem** – src/sweep.go: sweeper (stan, bufor punktów okna, zamrożenie), SweepSource.Run → frames() co 1/30 s z bufora (prepFrameN, bez interpolacji, rodzina FIX) + loop(): częstotliwość użytkownika z cat.userTune() (licznik strojeń z programu albo FA z odpytywania), bramka przez cat.sweepSM, porcje po 4 punkty (cat.sweepTune = pending bez zmiany st.FA, waitTuned, sweepSM), powrót na QRG, przerwa ≥ połowa porcji. sweepBusy() (TX, PTT, CW, SWR, moduły) = brak strojenia. Ustawienia Radio.Sweep (JSON sweepUI). WS: sweepPause, sweepCfg, sweepView, sweepRun; Status.sweep; broadcast sweepMute → worklet swMute (łagodnie, przed wysyłką do telefonu).
- **Front sweepu** – web/sweepui.js (wspólny PC i m/): przyciski nad widmem, przesuwane okienko (localStorage strxSweepWin), zakładka SWEEP (Start/Stop, zakres), specTap() przy kliknięciu/dotknięciu widma, view() wysyła widoczny wycinek.
- **S-metr** – main.go: co 100 ms {type:"m",sm,po,tx} tylko przy zmianie (meterNow z rigState, bez nowych odczytów CAT); web/smval.js (SMV.feed/SMV.meter, rAF, szybki wzrost, wolny opad, peak 2 s) w PC (v1.js) i m/ (m.js).
- **FT8** – ft8engine.go: FT8State.Next, alive/Alive(), ft8PresenceMin (Config.FT8.Presence), returnCQLocked bez auto-CQ; cmd ft8Next, ft8Alive.
- **Aktualizacja przy starcie** – web/updask.js (okno, pominięta wersja strxUpdSkip), update.js (P.updAuto), cmd updInfo (Android: updManifest.Android z latest.json) → m/mapp.js.
- **Kopia ustawień radia** – src/catbackup.go (backupReads, BackupRadio, listBackups, loadBackup; katalog kopie-ustawien-radia); odtworzenie Cat.Restore w src/catx.go.
- **DX Cluster** – src/cluster.go (magazyn spotów, łączenie źródeł, telnet i odpytywanie HTTPS), src/clusterparse.go (pasmo/emisja spotu, sprawdzanie znaku, parsery DX de / DXSummit / HamQTH / Spothole).
- **Zegar radia** – src/rigclock.go (rigClockModels, DT0/DT1 UTC), capsOf dodaje has.clock; cmd rigClock → toast clock_ok/clock_err.
- **Instalator** – NSIS strona DigiPage; Linux/macOS: src/PRZECZYTAJ-READ-ME.txt w paczkach.
- **Lista znaków 🔔 (3.3.0)** – src/watch.go (`Config.Watch`, `watchCfg`, hak w `cluster.Add`, wiadomość `alert`); UI web/watch.js, web/m/m.js; Android core/SpotAlert.kt, AlertNotif.kt, WearHub.kt.
- **Polowanie 🎯 (3.6)** – znaki z komentarzami (`Config.WatchN`, okno web/watchwin.js) i kraje DXCC: src/hunt.go (`Config.Hunt`, `GET /api/hunt`, polecenie `huntCfg`, w wiadomości `alert` pola `x`, `k`, `nw`), web/huntwin.js, web/huntdx.js. Zrobione kraje są zawsze liczone z logu, log nie jest zmieniany.
- **QRZ Logbook przez klucz API (3.6)** – src/qrzlog.go: `uploadQRZ` (INSERT), `FetchQRZLogbook` (FETCH stronami → okno importu, `/api/logimport/fetch`), `qrzAutoLoop` (`Lookup.QRZAuto` = chwila włączenia).
- **Pogoda dla asystenta CW (3.6)** – src/weather.go (Open-Meteo.com, co godzinę, położenie zaokrąglone do 0,1°, po 3 h znika), web/wxauto.js.
- **Strojenie po cyfrze VFO (3.6)** – web/vfodigit.js: wybrana cyfra, granice radia (`VFO_TOP`), `vfoText` dla obu wyświetlaczy, `vfoDigKey` wołane z panel.js.
- **Strojenie przytrzymaniem na widmie (3.6)** – web/specjog.js: szybkość od wychylenia myszy (`jogRate`), przy włączonym `P.drag` nieczynne; `dragS.moved` blokuje zwykły klik po puszczeniu.
- **Niezapisane pola Ustawień (3.6)** – web/setkeep.js: wpisane wartości zostają, gdy program przyśle konfigurację.
- **Przydatne narzędzia (3.6)** – web/tools.js: zakładka Ustawień z linkami do stron SQ9TN (dozwolone adresy: `driverURLs` w src/window.go).
- **Eksport „tylko nowe” (3.6)** – src/lognew.go (`/api/logimport/qrz`, znaczniki `Uploaded` i `Exp`), web/lognew.js.
- **Okno powitalne wersji: nowości, kontakt, kawa** – src/thanks.go (każda nowa wersja), web/thanks.js, treść nowości web/news.js, `Config.Thanks`, polecenie `thanksCfg`.
- **S-metry ze szkłem (3.3.0)** – web/smglass.js (style 11–20), wybór w web/smeter.js, osobne okno web/smwin.js.
