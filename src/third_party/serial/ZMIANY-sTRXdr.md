# Zmiany sTRXdr względem go.bug.st/serial v1.8.0 (licencja BSD, plik LICENSE)

Tylko `serial_windows.go`:

- `createOverlappedEvent`: `//go:noinline`, żeby struktura `Overlapped` zawsze była na stercie. W oryginale leżała na
  stosie gorutyny; gdy Go przeniósł stos w trakcie odczytu z portu, Windows zapisywał wynik w cudzej pamięci
  i program losowo padał (awarie 22 i 23.12.2026).
- `naSterte`: to samo dla bufora danych w `Read` i `Write` (u wołającego zawsze na stercie).
- `Read` i `Write`: `runtime.KeepAlive(p)` po zakończeniu operacji.

Usunięte pliki: testy i `.github`. Do oryginału wrócić, gdy autor biblioteki to poprawi. Pilnuje `src/serialheap_test.go`.
