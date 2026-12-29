# Serwer TCI – rozeznanie (29.12.2026)

Pomysł po pytaniu Dave'a (OpsLog + IC-7300MK2). **Nic nie jest zaczęte, praca tylko na słowo Tomka.**
Założenie Tomka: serwer ma być uniwersalny, nie pod jeden program.

## Źródła i licencja

- Oficjalny opis: github.com/ExpertSDR3/TCI, „TCI Protocol 2.1” (wrzesień 2026), licencja **MIT**. Własny serwer można napisać bez opłat.
- QLog (GPL-3) ma klienta TCI (`rig/drivers/TCIRigDrv.cpp`) i symulator (`devtools/TCISimulator`). ftl/tci (MIT) = klient w Go. Nadają się do prób.
- OpsLog: na GitHubie jest tylko opis i wydania, bez kodu.

## Jak to działa

- WebSocket, port zwykle 50001 (z opisów innych programów; dokument portu nie podaje). Polecenia tekstowe `nazwa:arg1,arg2;`, wielkość liter bez znaczenia, nieznane się pomija.
- Po połączeniu serwer wysyła dane startowe (`PROTOCOL`, `DEVICE`, `RECEIVE_ONLY`, `TRX_COUNT`, `CHANNELS_COUNT`, `VFO_LIMITS`, `IF_LIMITS`, `MODULATIONS_LIST`), potem `READY;`, a dalej każdą zmianę sam, do wszystkich.
- Wersje: dokument obiecuje, że programy z obsługą 1.8 działają z 2.1 (chodzi o układ ramki dźwięku). Uwaga: `CHANNEL_COUNT` w 2.1 nazywa się `CHANNELS_COUNT`; do sprawdzenia, czego szukają starsze programy.
- Dźwięk (osobny etap): ramki binarne, nagłówek 64 bajty; przy nadawaniu serwer wyznacza rytm (`TX_CHRONO`).

## Zakres etapu 1 (samo sterowanie)

`VFO`, `DDS`/`IF`, `MODULATION`, `TRX`, `TX_ENABLE`, `SPLIT_ENABLE`, S-metr, `START`/`STOP`. Pozostałe odczyty z QLog (`DRIVE`, RIT/XIT, `CW_MACROS_SPEED`): odpowiedzieć stałą wartością albo pominąć.
Zasady jak w `catsrv.go`: tylko 127.0.0.1, odczyty z pamięci stanu, PTT wyłącznie przez `ptt.go`. Dodatkowo sprawdzać nagłówek Origin, bo do WebSocketu na tym komputerze może się odezwać każda strona otwarta w przeglądarce.

## Znane różnice między programami (z opisów innych serwerów, u nas niesprawdzone)

- MSHV nie nada, jeśli `TX_ENABLE` nie jest `true`; WSJT-X i JTDX na to nie patrzą.
- WSJT-X przy odmowie nadawania (`trx:0,false;`) pokazuje błąd.
- JTDX potrafi się zawiesić z niektórymi serwerami TCI.
- WSJT-X i JTDX mają już u nas drogę przez Hamlib NET rigctl; TCI jest potrzebne głównie tam, gdzie go nie ma (OpsLog).

## Próby przed wydaniem

QLog i klient ftl/tci w chmurze; na Windows OpsLog (Dave), Log4OM, WSJT-X, MSHV.
