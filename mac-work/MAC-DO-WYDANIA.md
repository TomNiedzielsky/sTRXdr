# macOS (beta) – co zrobić przy wydaniu 3.0 (stan 14.12.2026, commity src: 2fbe200, ce9ddf7, cd18a7d)

Tomasz: Linux i macOS w 3.0 jako **beta**. NIE ruszono instrukcji, strony ani artefaktów Linuksa – to lista na koniec wydania.

## Budowa / pliki
- `src/build.sh` woła teraz `build-mac.sh` (po Linuksie). Wynik: `paczka/macos/sTRXdr-<LABEL>-macOS-beta.zip` (w środku sTRXdr.app, uniwersalna Intel + Apple M, ~12 MB).
- Przy wydaniu: wersja 3.0.0 w main.go (reszta jak w liście 3.0) → build.sh daje `sTRXdr-3.0.0-macOS-beta.zip`. LABEL nie jest potrzebny.
- Linux (tylko lista, nie zmieniano): nazwa pliku z „beta”: `LABEL=3.0.0-beta ./build-linux.sh` → `sTRXdr-3.0.0-beta-x86_64.AppImage` (updater bierze adres z latest.json, więc dowolna nazwa działa; po zmianie nazwy poprawić linki na stronie i w instrukcji: rozdz. 29, 3.6, 29.x, przykłady chmod +x).
- Zip na Netlify: do `strona/download/` dodać `sTRXdr-3.0.0-macOS-beta.zip` (kopia z paczka/macos/).
- `strona/latest.json`: dopisać obok linux: `"mac": { "url": "https://strxdr.netlify.app/download/sTRXdr-3.0.0-macOS-beta.zip" }` (kod updatera czyta `mac.url`; bez pola Mac aktualizacja z poziomu programu pokaże błąd „trust/dl”, nic się nie psuje). Linux: `linux.url` na nazwę z „beta”, jeśli ją zmieniamy.
- README-NETLIFY.txt: dopisać plik macOS do listy w download/.
- GitHub (Release): dołączyć ten sam zip; w README repo sekcja macOS (beta) + Linux (beta). THIRD-PARTY: zig (tylko narzędzie budowy, MIT – nie jest w programie), brak kodu Apple w paczce.
- Backup na Drive „Backup”: `strxdr/mac-work/` (zig ~300 MB – można pominąć, skrypt pobierze go sam; kikuty .tbd generowane przy budowie).

## Strona (strona/index.html, PL + EN, bez edycji teraz)
1. Hero: przyciski/metadane „Windows 10/11 lub Linux x86_64” → dopisać „macOS” i oznaczyć Linux oraz macOS jako **beta**; linia 280 „Linux, Android, Wear OS” → „Linux (beta), macOS (beta), Android, Wear OS”.
2. Meta description / og:description / twitter:description: „Windows, Linux, …” → „Windows, Linux (beta), macOS (beta), …”.
3. Sekcja wymagań (l. 327): „Windows 10/11 albo Linux x86_64 (glibc 2.34+)” + „macOS 13+ (Intel lub Apple M), wersja beta”.
4. Sekcja pobierania: nowa karta **macOS (beta)** obok Windows i Linux (przycisk „Pobierz dla macOS (beta)”, plik sTRXdr-3.0.0-macOS-beta.zip, ok. 12 MB, Intel + Apple M); karta Linux: nagłówek „Linux (beta)” i przycisk „Pobierz AppImage (beta)”.
5. Nowe pudełko „macOS: wymagania i pierwsze uruchomienie” (jak „Linux: wymagania i uruchomienie”, l. 439): kroki z tekstu niżej + FTDI (biblioteki użytkownika).
6. Krok „Zainstaluj” (l. 383): dopisać macOS (rozpakuj zip, przeciągnij sTRXdr do Programów, pierwsze uruchomienie jak niżej). Zdanie l. 403 „(Windows lub Linux)” → „(Windows, Linux lub macOS)”.
7. Lista funkcji (l. 366): wiersz „macOS (beta) – ta sama aplikacja, uniwersalna Intel + Apple M; port CAT /dev/cu.*”.
8. Stopka bez zmian (powered by SQ9TN).

## Instrukcje PL i ENG (instrukcja/INSTRUKCJA-PL.md, -EN.md; ch-pl.md/ch-en.md to źródło rozdz. 29)
1. Spis treści/wstęp (l. 11 EN): „Wersja Linux (x86_64)” → „Linux (beta)”, nowy punkt „Wersja macOS (beta)”.
2. Wymagania (l. 107): „Windows … albo Linux … (rozdz. 29)” + macOS 13+ (rozdz. 30), oba z dopiskiem beta.
3. 3.6 „Linux i aplikacje na Androida” → dopisać macOS (beta).
4. Rozdz. 29 „Wersja Linux” → „Wersja Linux (beta)” + zdanie, że beta = działa, ale mniej przetestowana, błędy zgłaszać (mail/QRZ).
5. **Nowy rozdz. 30 „Wersja macOS (beta)”**: zakres (jak Windows: ten sam interfejs, CAT, audio, widmo FT-710, FT8…); pobranie i instalacja; pierwsze uruchomienie (tekst niżej); port CAT /dev/cu.SLAB_USBtoUART (sterownik CP210x od Silicon Labs może być potrzebny na starszych macOS; wybór portu w Ustawienia → CAT; Enhanced = pierwszy port); mikrofon/audio: zgoda macOS dla Chrome (Ustawienia systemu → Prywatność → Mikrofon); widmo FT4222: pobrać „LibFT4222 dla macOS” + libftd2xx.dylib ze strony FTDI i wskazać folder w Ustawienia → Radio → „Wskaż folder z bibliotekami FTDI” (jak w Linuksie; bez licencji nie dołączamy); dane i dziennik w ~/Library/Application Support/sTRXdr (sTRXdr-diag.txt); aktualizacja z programu (aplikacja musi leżeć w Programach, nie w Pobranych); Winlink/Whisper z pobierania w programie – na macOS niedostępne w beta; usunięcie = skasować sTRXdr.app i folder danych.
6. Tabela problemów (l. 993/1007/1050): wiersze macOS (brak portu CAT, Gatekeeper, brak mikrofonu, brak widma = brak dylib), ścieżka dziennika macOS, „Linux: program to jeden plik…” → dopisać macOS: sTRXdr.app.
7. Historia zmian (l. 895): „Wersja macOS (beta); Linux oznaczony jako beta”.
8. Nazwa Linux/macOS w tytułach i pliki PDF bez zmian nazw (PDF-y mają stałe nazwy).
9. Etykieta w programie: w macOS Ustawienia → Wersja pokazuje „3.0.0 beta” (web/v1.js, stała BETA_OS={darwin:1}); **dla Linuksa dopisać `linux:1`** w tej stałej przy wydaniu 3.0 (jedna zmiana, bez nowych tekstów).

## Tekst „pierwsze uruchomienie” (do instrukcji i strony, PL)
Aplikacja nie ma płatnego podpisu Apple (Developer ID), dlatego macOS przy pierwszym uruchomieniu ostrzeże, że nie może sprawdzić twórcy.
1. Rozpakuj zip, przeciągnij **sTRXdr** do folderu Programy.
2. macOS 13–14: kliknij aplikację **prawym przyciskiem → Otwórz → Otwórz**.
3. macOS 15 i nowszy (prawy klik już nie wystarcza): spróbuj otworzyć aplikację, zamknij komunikat, potem **Ustawienia systemowe → Prywatność i ochrona → Bezpieczeństwo → „Otwórz mimo to”** przy sTRXdr i potwierdź hasłem.
4. Albo w Terminalu: `xattr -dr com.apple.quarantine /Applications/sTRXdr.app` i otwórz normalnie.
Wystarczy raz; kolejne wersje pobrane przez wbudowaną aktualizację nie pytają ponownie.
EN: The app is not signed with a paid Apple Developer ID, so macOS warns on first launch. Unzip, drag sTRXdr to Applications; macOS 13–14: right-click → Open → Open; macOS 15+: try to open it, dismiss the dialog, then System Settings → Privacy & Security → “Open Anyway” next to sTRXdr; or in Terminal: `xattr -dr com.apple.quarantine /Applications/sTRXdr.app`. Only needed once; updates installed by the built-in updater do not ask again.

## Czego NIE sprawdzono bez Maca (do testu przez betatestera)
Uruchomienie (arm64 i Intel; podpis ad hoc arm64 – hasze stron sprawdzone skryptem, nie systemem), Gatekeeper i tekst powyżej, otwarcie Chrome/Chromium `--app` (ścieżki /Applications/…), lista portów z `ioreg` (parser sprawdzony na przykładzie z dokumentacji formatu, nie na prawdziwym wyniku – w razie błędu lista = same nazwy /dev/cu.* bez VID/PID, wybór ręczny), CAT FT-710 przez CP210x, audio i zgoda na mikrofon, FT8, ładowanie libft4222.dylib + libftd2xx.dylib (kolejność i nazwy w paczce FTDI dla Mac niesprawdzone), wbudowana aktualizacja (zip → podmiana .app), ikona 256 px (bez wersji Retina), zachowanie LSBackgroundOnly (brak ikony w Docku – okno to Chrome).
Uwaga: resolver DNS to domyślny (cgo-less) Go z libresolv; kikuty .tbd służą tylko do linkowania, na Macu działają prawdziwe biblioteki systemu.
