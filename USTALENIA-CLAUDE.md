# Ustalenia z Tomkiem (SQ9TN) – praca z Claude

Plik dla Claude: przeczytaj na początku każdej sesji. Ostatnia aktualizacja: 2026-12-17.
Tomasz (SQ9TN) nie jest programistą: tłumacz prosto, dawaj jedną rekomendację.

## Zasady pracy

- **Poprawki ≠ budowanie.** Przy poprawkach: zmiana kodu + testy (`cd src && CGO_ENABLED=1 go test ./...`),
  zapis na gałęzi roboczej. Bez budowania instalatorów, bez zmiany numeru wersji, bez publikacji.
- **Budowanie tylko na wyraźne polecenie Tomka** („budujemy”): ustalony numer wersji, pełne testy
  (także `-race`), budowa wszystkich platform (Windows, Linux, macOS, Android, Wear OS) + instrukcje PDF,
  pokazanie wyników i listy zmian. **Publikacja dopiero po „OK” Tomka.**
- Na `main` tylko za zgodą Tomka.
- Rzadsze, lepiej sprawdzone wydania; przed wydaniem – wersja testowa dla kilku testerów ze sprzętem.

- Kod: KISS, DRY, pliki ponad 300 linii dzielimy stopniowo na moduły o jednej odpowiedzialności
  (zasady i mapa programu w `CLAUDE.md`). Oszczędnie z tokenami: szukaj po mapie i `grep`, nie czytaj całości.

## Wydania

- Instalatory i instrukcje (PDF PL/EN) publikujemy w **GitHub Releases** (oszczędność transferu Netlify).
- Strona strxdr.netlify.app zostaje, ale przyciski „Pobierz” i `latest.json` wskazują na GitHub
  (`/releases/latest/download/...`). Stare pliki z Netlify usuwamy dopiero, gdy nowe linki działają.
- Windows i Android **na razie bez podpisu**; Android instalowany ręcznie (APK spoza Sklepu Play).
  W opisie wydania – notka o braku podpisu i instrukcja instalacji APK.
- Środowisko potrzebuje dostępu do `uploads.github.com` (wgrywanie do Releases) i `dl.google.com` (Android SDK).

## Plan najbliższej wersji (po wyrównaniu repozytorium przez Groka)

1. Przegląd wyrównanego repozytorium (porównanie z backupem 3.0.4, jeśli trzeba).
2. Bezpieczeństwo:
   - blokada żądań HTTP z obcych stron (CSRF) – wspólna kontrola w `authMiddleware`
     (np. `http.CrossOriginProtection`); dziś np. `/api/ftdilib` przyjmuje POST z dowolnej strony;
   - auto-aktualizator: tylko repozytorium TomNiedzielsky/sTRXdr (nie cały github.com) + suma SHA-256 w `latest.json`;
   - Android: `RadioService.onGetRoot` – przepuszczać tylko Android Auto / system / własną aplikację.
3. Anonimowe statystyki użycia – **domyślnie włączone, z modelem radia** (decyzja Tomka):
   - raz na dobę przy sprawdzaniu aktualizacji: losowy ID instalacji, wersja, system, model radia;
   - bez IP, bez znaku, bez danych osobowych; licznik jako funkcja Netlify + strona statystyk z hasłem;
   - przełącznik w zakładce Wersja + jednorazowa informacja po aktualizacji z przyciskiem „Wyłącz”;
   - opis w instrukcji PL/EN, README i krótka notka o prywatności.
4. Pobieranie z GitHuba zamiast Netlify (strona + `latest.json`).
5. Automatyczne testy na GitHubie (GitHub Actions) + lista kontrolna wydania.
6. Porządki: ścieżki `LICENSE`/`licencje` w `build-linux.sh` i `build-mac.sh`; nazwa instalatora
   (`-setup.exe` vs `-instalator.exe`); pliki SDR w `instalator/sTRXdr.nsi` (mają być pobierane
   przez użytkownika od dostawców); nagłówek `main.go`; escapowanie znaku w spotach w `web/m/m.js`.

## Wyniki przeglądu 2026-12-17 (stan GitHub 3.0.3)

- Go: kompilacja OK, `go vet` OK, testy OK (także `-race`). JS: składnia OK.
- Windows exe, Linux AppImage, macOS zip – budują się (Linux/macOS po skopiowaniu `LICENSE` i `licencje/` do `src/`).
- Android: niesprawdzony (brak dostępu do `dl.google.com`).
- Narzędzia: Go pobiera się samo (`GOTOOLCHAIN=auto`); zig 0.17.1 można wziąć z PyPI (pakiet `ziglang`),
  bo `ziglang.org` jest zablokowany; mingw/nsis/7z z apt.

## Czekamy na Groka

Lista próśb przekazana Tomkowi: kompletne źródła (w tym strona Netlify), aktualny `.nsi`, brakujące
dokumenty (`ARCHITEKTURA.md`, `MAPA-FUNKCJI.md`, `USTALENIA.md`, `ANALIZA.md`, `docs/SCU-LAN10.md`),
notatka `PRZEKAZANIE.md` (otwarte zadania, znane błędy, testerzy, proces wydania, wersje narzędzi).

Grok wrzuci całą swoją wiedzę do folderu `C:\Users\AWENA\Desktop\sTRXdr_AI` na komputerze Tomka
(DESKTOP-TFU7GT0, dostęp przez Remote Control). Claude ma to przejrzeć i uporządkować po swojemu
(do repozytorium i tych plików z ustaleniami).

Grok stracił dostęp do GitHuba; przygotowuje pakiet `github-przygotowane/sTRXdr-github-3.0.4-3.0.5.bundle`
(v3.0.4 + robocze 3.0.5, polecenie w rozdz. 7 `PRZEKAZANIE.md`). Decyzja Tomka: Claude sprawdza pakiet,
wypycha go na GitHuba (po „OK” Tomka) i przy okazji uzupełnia repozytorium o wszystko, czego brakuje.
Do publicznego repo NIE trafiają dane prywatne (zgłoszenia z nazwiskami, logi diagnostyczne użytkowników).
