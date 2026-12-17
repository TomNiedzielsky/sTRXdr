# Lista kontrolna wydania sTRXdr

Dla Claude: kolejne kroki wydania nowej wersji (od 3.0.5). Budowa tylko na „budujemy”, publikacja tylko po „OK” Tomka.

## 1. Przed budową
- [ ] Numer wersji tylko w `const Version` (`src/main.go`).
- [ ] Pełne testy: `cd src && CGO_ENABLED=1 go test ./...` oraz `-race`; `node --test netlify/lib/*.test.mts`.
- [ ] Lista kontrolna dla Tomka z radiem – tylko punkty dotknięte zmianami.

## 2. Budowa
- [ ] Windows (instalator `sTRXdr-X.Y.Z-setup.exe`), Linux AppImage, macOS zip (najpierw test mikrofonu u SQ7OTH), Android, Wear OS.
- [ ] Instrukcje PDF PL/EN na końcu (`sTRXdr-instrukcja-PL.pdf`, `sTRXdr-manual-EN.pdf` – nazwy BEZ numeru wersji).
- [ ] Sprawdzić wersję w exe instalatora.

## 3. Strona (`strona/`) – zanim cokolwiek wgrasz
- [ ] `strona/index.html`: numer wersji w tekstach, `title`/`og:title`/`twitter:title`, nazwy plików w linkach
      `https://github.com/TomNiedzielsky/sTRXdr/releases/latest/download/<plik>`.
- [ ] `strona/latest.json`: `version`, `date`, `notes` i te same nazwy plików.
- [ ] `node --test netlify/lib/strona.test.mts` – sprawdza, że przyciski i `latest.json` się zgadzają.

## 4. Publikacja (po „OK” Tomka), w tej kolejności
1. GitHub: kod na `main` + tag `vX.Y.Z`.
2. GitHub Release `vX.Y.Z` (nie „draft”, nie „pre-release” – inaczej `releases/latest` go nie widzi):
   instalatory, APK, oba PDF, notka o braku podpisu Windows/Android i instrukcja instalacji APK.
3. Sprawdzić, że każdy link z `strona/index.html` działa (HTTP 302 → 200), zanim wgrasz stronę.
4. Netlify: `netlify deploy --prod` z katalogu głównego (strona + funkcje, `netlify.toml`).
5. Po wgraniu: strona się otwiera, `/download/...` przenosi do „Pobierz”, `/staty/` loguje,
   test `/api/stats` i `/api/hit` (odpowiedź 204).

**Pułapka:** wgranie strony zastępuje wszystkie jej pliki. Pliki do pobrania trzymamy tylko w GitHub Releases.
