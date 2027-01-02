# sTRXdr – instrukcje dla Claude

Na początku każdej sesji przeczytaj ustalenia z Tomaszem (SQ9TN): zasady pracy, plan i decyzje.

@USTALENIA-CLAUDE.md

Po każdej ważnej decyzji Tomasza dopisz ją do `USTALENIA-CLAUDE.md`. Ten plik trzymaj poniżej ~200 linii.

## Z kim pracuję

- Tomasz, znak SQ9TN, krótkofalowiec i autor programu. Piszemy po polsku.
- Tomasz nie jest programistą. Tłumacz krótko i zwykłym językiem. Przy decyzjach daj jedną rekomendację z uzasadnieniem
  zamiast listy opcji. Nie zasypuj go szczegółami technicznymi, chyba że zapyta.

## Jakość kodu

- **KISS:** najprostsze rozwiązanie, które działa. Bez zapasowych abstrakcji „na przyszłość”.
- **DRY:** zanim napiszesz funkcję, poszukaj podobnej (`grep`). Jedna rzecz ma jedno źródło
  (np. wersja tylko w `const Version` w `src/main.go`, lista wspierających tylko w `web/supporters.js`).
- **Pliki ponad 300 linii są duże.** Nowy kod dokładaj do małych plików o jednej odpowiedzialności. Duży plik dziel
  tylko przy okazji pracy nad nim, małymi krokami: najpierw testy, potem przeniesienie kodu bez zmiany działania,
  testy znowu. Nie łącz podziału pliku z poprawką błędu w jednym commicie.
- Każda poprawka ma test, który bez niej nie przechodzi (jeśli da się go napisać).
- Komentarze i komunikaty po polsku, jak w reszcie kodu. Na początku pliku: krótki opis, za co plik odpowiada.

## Oszczędne korzystanie z tokenów

- Nie czytaj całego programu. Zacznij od mapy poniżej, potem `grep -n` po nazwie funkcji, potem czytaj tylko
  potrzebny fragment pliku (`offset`/`limit`).
- Duże wyjścia przycinaj: `go test ./... 2>&1 | tail -40`, logi przez `grep`/`tail`.
- Szerokie przeszukiwanie albo długie logi zlecaj subagentowi (Explore), żeby wróciło samo podsumowanie.
- Przy zmianie tematu proponuj Tomaszowi `/clear` (zapisane ustalenia zostaną w plikach).

## Mapa programu (stan 3.7.0)

Backend Go w `src/` (pakiet `main`, moduł `sq9tn/strxdr`), interfejs WWW wbudowany z `src/web/`,
wersja na telefon w `src/web/m/`. Serwer na 127.0.0.1:8712, okno to Chrome w trybie `--app`.

| Temat | Gdzie szukać |
|---|---|
| Start, trasy HTTP `/api/*`, serwer LAN | `main.go` (`buildMux`, `lanServer`) |
| Dostęp zdalny, PIN, sesje, Origin | `auth.go`, `netguard.go` |
| Ustawienia, ścieżki danych, hasła | `config.go`, `paths.go`, `secrets*.go` |
| Wspólna warstwa radia, interfejs `Rig` | `radio.go`, `rig.go` |
| Sterowniki radia | `drv_ft710.go`, `drv_ftdx101.go` (profil FT-891: `drv_ft891.go`), `drv_ic7300.go` (IC-7610 MAIN/SUB: `drv_ic7610sub.go`), `drv_hamlib.go` |
| CAT Yaesu, port, autopołączenie | `cat.go`, `catx.go`, `catbackup.go` (kopia ustawień radia, czytana w tle za poleceniami użytkownika: `readBackground`, test `catstart_test.go`), `catauto.go`, `catprobe.go`, `catmodem*.go`, `portenum*.go`, `ioreg.go` |
| Biblioteka portu COM (własna poprawiona kopia go.bug.st/serial: bez losowych awarii w Windows) | `third_party/serial` (`ZMIANY-sTRXdr.md`), `replace` w `go.mod`; test `serialheap_test.go` |
| PTT (jedyne kluczowanie TX) | `ptt.go`; PTT linią RTS/DTR w profilu Hamlib `hamlibptt.go` (`HamlibConf.PTT`/`PTTPort`, test `hamlibptt_test.go`); ochrona SWR `swrguard.go`; suwaki `setguard.go` |
| Hamlib: odczyty odrzucane przez radio, tempo pytań (`answered`, `Busy`) | `hamlibslow.go`; test `hamlibslow_test.go` |
| Hamlib: przyciski ponad podstawy (NB, DNR, AMP, ATT, AGC, SPLIT, WIDTH, pasma, mierniki TX): co radio umie z `\dump_caps` `hamlibcaps.go`, polecenia i odpowiedzi `hamlibmore.go`, wyszarzanie `hamlibDim` w `web/radio.js` ; mierniki PO/ALC/COMP sprawdzane przy odbiorze pozycją VS (`pollPlanFor` w `cat.go`), surowe ALC w Yaesu `hamlibalc.go` | testy `hamlibcaps_test.go`, `hamlibalc_test.go` (opisy radiów `testdata/hamlib/`), `testdata/hamlibdim_test.js` |
| Wstęga LSB/USB zgodna z pasmem (po 3.7.2: przeskok częstotliwością `tuneUser`, przycisk pasma `bandUser`; zwyczaj `ssbMD` w `modes.go`) | `bandside.go`; test `bandside_test.go` |
| Polecenia z okna/telefonu (WebSocket) | `cmdx.go`, `hub.go` (stan co 0,5 s), `clients.go` |
| FM 10 m (przemienniki): panel `web/v1.js` (`fmApply`), wejście/wyjście `modes.go`; Icom nadaje na drugim VFO (SPLIT) | `icomvfob.go` („MD1” = emisja drugiego VFO, 26 01), `OS0` w `drv_ic7300.go`; Hamlib (SPLIT i ton przez rigctld): `hamlibfm.go`, test `hamlibfm_test.go`; testy `fmrig_test.go`, `icomvfob_test.go`, `testdata/fmicom_test.js` |
| Serwer CAT (3.2.0: udawany rigctld, 127.0.0.1:4532, JTDX/WSJT-X/Log4OM) | `catsrv.go` (start, klienci, PTT), `catsrvcmd.go` (polecenia, `dump_state`); UI `web/catsrv.js` (dół Ustawienia → CAT); testy `catsrv_test.go` (też z prawdziwym `rigctl`), `catsrvweb_test.go` (przeglądarka odrzucana: `fromBrowser`) |
| Port dla HRD Logbook (po 3.7.0: udawany HRD Rig Control, 127.0.0.1:7809; tylko częstotliwość i emisja, bez nadawania; `Config.HRD`, domyślnie wył.) | `hrdsrv.go` (wspólny start i stan z serwerem CAT: `srvSlot` w `catsrv.go`); UI też `web/catsrv.js`; test `hrdsrv_test.go` |
| Rotor (rotctld Hamlib, 127.0.0.1:4533; domyślnie wył., tylko po kliknięciu, granice, nie przy TX) | `rotor.go` (`rotorTurn`/`rotorStop`/`rotorCfg`, `Config.Rotor`, `Status.rotor`), azymut `bearing` w `dxmap.go` (`/api/locate` → `az`); UI `web/rotor.js` (dolny pasek za „QRZ”, ustawienia: dół Ustawienia → CAT), tarcza z mapą `web/rotdial.js` (klik w kierunek anteny; test `testdata/rotdial_test.js`); testy `rotor_test.go` (też prawdziwy `rotctld`), `testdata/rotor_test.js` |
| Widmo i wodospad (poziomy stoją przy TX: `web/txfloor.js`, test `testdata/txfloor_test.js`) | `ft4222*.go` (`ftIO` pamięć dla biblioteki, `scopeGuard` po awarii), `ftdilib.go` (przycisk „📁 Otwórz folder programu”: `web/opendir.js`, polecenie `openExeDir`), `scopesrc.go`, `sources.go`, `frame.go` |
| Widmo FTDX10 i FTDX101D (MAIN/SUB) z płytki na gnieździe ACC (tabela radiów `accRadios`; ESP32/STM32/RP2040; źródło `acc`, `RadioConf.Acc`; portów radia nie otwiera) | `accscope.go`; UI `web/accui.js`; testy `accscope_test.go`, nagrania `testdata/acc`; opis `docs/SCU-LAN10.md` |
| Wyłączenie danych widma Icoma przed zamknięciem portu (3 razy, `Cat.Disconnect`) | `scopeoff.go`; test `scopeoff_test.go` |
| Widmo spóźnione po minimalizacji (FT-710: ponowne otwarcie FT4222) | `scopelag.go` (pomiar CAT ↔ ramka), `nothrottle_windows.go` (Windows 11 nie spowalnia), `web/scopeback.js` (po powrocie „RADIO” samo); testy `scopelag_test.go`, `testdata/scopeback_test.js` |
| SDR (RTL-SDR, SDRplay) | `sdrsrv.go`, `rtlproc*.go`, `rspshim/`; UI `web/sdrwiz.js` |
| Audio i kodeki | `audio.go`, `adpcm.go`; UI `web/audio.js`, `web/dsp-worklet.js`, `web/rnnoise-sync.js`; wyjście na wybraną kartę (też Firefox) `web/sinkout.js`; radio włączone po programie: `rxFollow` w `web/panel.js` (test `testdata/rxfollow_test.js`) |
| Głośność radia AF (3.2.0: `AG0`/`AG1` MAIN/SUB, SUB tylko FTDX101D; panel Odbiornik: kolumny `.rxg` NB|DNR, AF (guzik = wycisz), RF/SQL (jeden suwak, `web/rfsql.js`: idzie za RG0/SQ0 – co ostatnio zmienione w radiu; test `testdata/rfsql_test.js`, `drv_rfsql_test.go`), DNF|NAR; „Tłumacz” w wierszu WIDTH/SHIFT; wartości przy suwakach: `web/slval.js` (`data-slv`), test `testdata/slval_test.js`) | `web/afgain.js`, reguły `catx.go`, sterowniki (AG poza `subP1`); test `drv_afgain_test.go`, `testdata/afgain_test.js` |
| Auto RF Gain (klik w podpis „RF/SQL”: skręca RF do poziomu szumu, ponowny klik przywraca; polecenie `autoRF`, `Status.autoRF`; FT-710 z gałką na RF: SQ0 zamiast RG0) | `autorf.go`, przycisk w `web/rfsql.js`; testy `autorf_test.go`, `testdata/rfsql_test.js` |
| Zakładka AUDIO pokazuje bieżące ustawienia (po zmianie w drugim oknie i po imporcie zestawu) | `web/dspshow.js` (`dspShow`: ptaszki, suwaki, segmenty, korektor, głośność); test `testdata/dspshow_test.js` |
| Zestawy audio *.sTRXdr (3.2.0: eksport/import/folder, tylko `P.dsp`) | `zestawy.go` (`/api/zestawy/…`), UI `web/zestawy.js`; testy `zestawy_test.go`, `testdata/zestawy_test.js` |
| Otwieranie folderów 📁 (na Windows okno na wierzch) | `openfolder.go`, `openfolder_windows.go`; test `openfolder_test.go` |
| Tryby radia (CW/FT8 wejście-wyjście) | `modes.go` |
| FT8 | `ft8engine.go`, `ntp.go`, pakiet `ft8/` (C: ft8_lib; druga runda z odejmowaniem `ft8/subtract.go`; bramka „nie zepsuć” `ft8/ft8gate_test.go`); próba FT8 i FT4 od CQ do końca nadawania na każdym modelu (udawane radia): `FT_RADIA=1`, `ftallradios_test.go` |
| FT4 (3.2.0: osobna zakładka EMISJE, ten sam silnik co FT8, sloty 7,5 s) | `ftproto.go` (protokół FT8/FT4, sloty), `ft8/ft4.go` (dekoder/nadajnik); UI `web/ft4tab.js` (treść panelu FT8 przenoszona do `#pane-ft4`); testy `ft8/ft4_test.go`, `ft4_timeline_test.go`, `testdata/ft4tab_test.js` |
| PSKR – kto mnie słyszy (3.2.0: PSK Reporter + RBN, zakładka obok DX) | `pskr.go` (polecenia `pskrGet`/`pskrCfg`, `Config.Pskr`); UI `web/pskr.js`; testy `pskr_test.go`, `testdata/pskr_test.js` |
| Wodospad FT8/FT4 na miejscu dużego wodospadu (⇤ w nagłówku listy, `P.ftBig`; górny wykres zostaje) | `web/ftbig.js` (przenosi `#ft8Wf` do `#wfWrap`), rysowanie `audioWf` w `web/v1.js`; test `testdata/ftbig_test.js` |
| Suwak „Poziom nadawania” emisji cyfrowych, komunikat o ALC powyżej połowy, AUTO (tylko w dół, granica „max ALC” `P.digAlcMax`, po zamknięciu modułu 100%) | `web/diglevel.js`, dźwięk `digVol` w `web/audio.js`; testy `testdata/diglevel_test.js`, `testdata/txdigi_test.js` |
| Własne skróty klawiszowe (po 3.7.0: Ustawienia → PTT i skróty; `P.keys` = zmiany względem `KM_DEF`; skrót naciska istniejący przycisk, niczego, co nadaje, tu nie dodawać) | `web/keymap.js` (`kmGrab`/`kmRun` wołane z `web/panel.js`), poziom i „max ALC” przez `digKey` w `web/diglevel.js`; test `testdata/keymap_test.js` |
| CW | pakiet `cw/` (wyjście ze zbyt wolnego tempa `tempo.go`, granica liter i spacji wg nadawcy `letter.go`; bramka „nie zepsuć” `cwregr_test.go`), `cwdtr.go`, `cwchat.go`; UI `web/cwqso.js`, `web/cwtip.js`, podpowiedź znaku z klastra `web/cwspot.js` (test `testdata/cwspot_test.js`), podział czatu na wypowiedzi i nadawca (ton/tempo/naprzemienność) `web/cwturns.js` (test `testdata/cwturns_test.js`) |
| Przewijanie czatów i list (CW, PSK, RTTY, FT8/FT4, tłumacz, dziennik Winlink: stoi, gdy użytkownik przewinął w górę; po dopisaniu wołać `chatEnd`, nie `scrollTop`) | `web/chatscroll.js`; test `testdata/chatscroll_test.js` |
| Makra CW (klik = nadaj, Shift+klik = nazwa i tekst; `P.cwMacros`; po 3.7.5) | `web/cwmac.js`; test `testdata/cwmac_test.js` |
| PSK31 / RTTY / SSTV | `pskx.go` + `psk/`, `rttyx.go` + `rtty/`, `sstvx.go` + `sstv/` (tryb z rytmu linii bez VIS: `sstv/rhythm.go`; ręczny tryb odbioru, wstęga: `sstvrx.go`); UI `web/psk.js`, `web/rtty.js`, `web/sstv.js` |
| METEO (po 3.7.2: mapy pogody i dalekopis pogodowy, tylko odbiór; moduł `wx`, mapy w `<dane>/mapy`) | pakiet `wefax/` (obraz, tony startu i końca, fazowanie), `rtty.NewDecoderAs` (50 Bd / 450 Hz), `wxx.go`; stacje i UI `web/meteo.js`, rozkład godzin (przycisk „i”) `web/meteoplan.js`; testy `wefax_test.go`, `wxx_test.go`, `testdata/meteo_test.js`, `testdata/meteoplan_test.js` |
| Winlink | `winlink*.go`; UI `web/winlink.js`, lista kart dla ardopcf `web/wlcard.js` (test `testdata/wlcard_test.js`) |
| DX Cluster, mapa, dane korespondenta | `cluster.go` (spoty, źródła), `clusterparse.go` (parsery), `dxmap.go`, `lookup.go`, `cty.dat`; lista DX w oknie `renderDX` (`web/app.js`: tylko widoczna, po 100 wierszy, test `testdata/dxrows_test.js`) |
| Wysyłanie logu do LoTW, eQSL i Club Log (po 3.7.0; `Config.LogSend`, znacznik `QSO.Out`: 1 LoTW, 2 eQSL, 4 Club Log; ręcznie z okna Eksport i samo) | `logsend.go` (kolejka, eQSL, Club Log), `lotw.go` (program TQSL z wiersza poleceń); UI `web/logsend.js`; testy `logsend_test.go`, `testdata/logsend_test.js` |
| Własna baza lokatorów (po 3.7.0; `sTRXdr-lokatory.txt`, używana na końcu, gdy lokatora nie dał internet ani log) | `gridbase.go` (`grids.learn`/`get`, rozmowy `gridTalk`); test `gridbase_test.go` |
| Log QSO, ADIF, zawody | `logbook.go`, `logbook210.go`, `contest.go` |
| Suwak proporcji VFO-A ↔ VFO-B (3.2.0, Ustawienia → Wygląd, `P.vfoSz`, domyślnie 28) | `web/vfosize.js` (cyfry `--fA/--fB` w `web/v1.css`, od 3.6 też szerokość okienek `vfoShift`; pasma i S-metr stoją w miejscu); test `testdata/vfosize_test.js` |
| „Oszczędzaj procesor” (Ustawienia → Wygląd, `P.cpuSave`, domyślnie wł. (`P.cpuV2` = raz włączone wszystkim): rysowanie ok. 30/s; Poświata osobno; `cpuSkip(t)` w pętlach `loop`, `smAnim`, `smval.js`, `bbplayer.js`; nie w `padLoop` = PTT) | `web/cpusave.js`; test `testdata/cpusave_test.js` |
| „Ukryj widmo i wodospad” (3.6.1, Ustawienia → Wygląd, `P.specHide`, domyślnie wył.; tablica zakładek z pamięcią układu `P.board`) | `web/spechide.js`, `web/modboard.js`; test `testdata/spechide_test.js` |
| Dopasowanie do mniejszych ekranów (3.2.0: zoom = `P.uiScale` × min(1, okno/1600×860); klasy `body.w1600/w1500/w1250/w1100` zamiast `@media`) | `web/autoscale.js` (`applyZoom`, `uiZoom` – woła `applyLayout` w `v1.js`); test `testdata/autoscale_test.js` |
| Znacznik VFO przy kręceniu gałką Icoma w FIX (idzie za `fa` z wiadomości „m”, nie za ramką widma) | `web/vfofresh.js`, `meterNow` w `main.go`; test `testdata/vfofresh_test.js` |
| Profile radiostacji (3.2.0: kilka radiów, Zapisz jako profil / Przełącz; szybki wybór na pasku przy 2+ profilach; auto-zapis profilu w użyciu przy przełączeniu; blokada przy TX i module) | `rigprof.go` (polecenie `rigProf` w `cmdx.go`, `Config.RigProfs`/`RigProf`, typ `CATConf`), UI `web/rigprof.js` (dół Ustawienia → Radio, `#rpQuick` obok „Połącz CAT”); testy `rigprof_test.go`, `testdata/rigprof_test.js` |
| Płynne opadanie wodospadu przy wolnym widmie (Icom przez USB: obraz co 240 ms) i pasmo filtra na wodospadzie (`P.wfPass`, domyślnie wył.); „Ostry wodospad” bez wygładzania (`P.wfSharp`, domyślnie wył.); komunikaty nad widmem nie przesuwają obrazu (`#bannerBox`) | `web/wfsmooth.js`; test `testdata/wfsmooth_test.js` |
| FIX przy nadawaniu: zakres widma i kursor VFO stoją (ramki z innym zakresem pomijane) | `web/txfix.js` (`fixHold`, hak w `onFrame`; własne kliknięcia bez czekania: `fixFree`); test `testdata/txfix_test.js` |
| HOLD widma (3.2.0: „kursor” w programie, radio w CENTER, radio dostaje span 2× szerszy, przeskok przy brzegu; CURSOR radia nie podaje początku zakresu) | `web/hold.js` (hak w `app.js` przy `viewWin`); test `testdata/hold_test.js` |
| Kula DX z doradcą pasm (3.6, osobne okno z zakładki DX; „kto kogo słyszy” 3 h, zorza i Kp/SFI z NOAA) | `globe.go` (`/api/globe`, hak w `cluster.Add`), `spacewx.go` (NOAA); UI `web/globewin.js` (przycisk, miejsce okna `P.glWin`, strojenie), strona `web/globe.html`: `globe-core.js` (Słońce, Księżyc, doradca), `globe-gl.js` (WebGL2), `globe.js` (obsługa, `P.globe`), zawsze na wierzchu (tylko Windows, `S.o.top`, polecenie `winTop`) `wintop*.go`; testy `globe_test.go`, `testdata/globe_test.js` |
| Kula LOG (po 3.7.0: łączności z logu na kuli, odtwarzanie historii, film MP4 klatka po klatce; `P.globeLog`, `P.glLogWin`) | `globelog.go` (`/api/globe/log`, miejsce stacji `glogPlace`); UI `web/globelog.html`, `globelog.js`, obliczenia `globelog-core.js` (plan i długość `lgPlan`/`lgDur`), plik MP4 `vidfile.js`; kamera, mysz, podpisy i panel wspólne z Kulą DX: `globe-view.js`; testy `globelog_test.go`, `testdata/globelog_test.js` |
| Karta QSL z kulą (po 3.7.0: 🌍 przy łączności w LOG i w oknie edycji; PDF 140×90 mm, JPG, schowek; `P.qslMsg`) | `web/qslcard.js` (rysunek, PDF bez bibliotek; kula z `globe-gl.js`), miejsca stacji `/api/globe/qso` w `globelog.go`; test `testdata/qslcard_test.js` |
| Kolorowe kreski propagacji pod pasmami VFO-A/B (3.6; sama prognoza SFI/Kp/pora dnia z lokatora, jak na stronie Super Cluster; zgłoszenia na fonii tylko w dymku) | `web/bandprop.js`, ocena `gLevels` w `web/globe-core.js`, dane `/api/globe?w=30`, styl `web/v1.css`; test `testdata/globe_test.js`, `globe_test.go` |
| Kopia ustawień programu (3.6: plik na Pulpit, wczytanie przy następnym starcie; bez haseł, PIN i zgody na TX) | `cfgcopy.go` (`cfgCopyKeep` = czego kopia nie przenosi; wołane w `loadConfig`), UI `web/cfgcopy.js` (dół Ustawienia → Kopie radia); test `cfgcopy_test.go` |
| Własny spot do klastra (3.6: przycisk „Spot” przy logu, zawsze z pytaniem) | `spotsend.go` (połączenie z `telnetSession`), `web/spotsend.js`; test `spotsend_test.go` |
| Kanały CB na 11 m („CB ▾” pod pasmami VFO-A; zera = Polska, piątki = świat; `P.cbZero`) | `web/cb11.js`; test `testdata/cb11_test.js` (też miasto · kraj na liście logu, `logWhere` w `web/panel.js`) |
| Widmo 3D (3.1.0, WebGL2) | `web/spec3d.js` (okno regulacji `web/spec3dui.js`, obrazek punktu zbiegu `web/spec3dvp.js`, zestawy `web/spec3dsets.js` (pliki z folderu na liście „Wczytaj”: `readFiles` w `spec3dui.js`, test `testdata/s3pliki_test.js`), skala S `web/spec3dsm.js`, siatka głębi `web/spec3dgrid.js`; `h:1` w S3PAR/S3OPT = schowane w oknie) (haki w `app.js`: `wfPush`, `loop`, `buildLUT`); testy `testdata/spec3d_test.js`, `testdata/spec3dgrid_test.js`; zgodność plików z 3.2.0: `testdata/zgodnosc32_test.js` |
| Odczepiane moduły (3.1.0: okno `?mod=spec`, magnes, pełny ekran; okna, także główne, wracają na cały monitor: `modFill`) | `web/modwin.js`, `web/modboard.js` (tablica zakładek w miejscu widma), `web/modwin.css`; strażnicy audio/PTT w `web/panel.js` (`MODV`); test `testdata/modwin_test.js` |
| S-metr w osobnym oknie (⧉ obok S-metra, `?mod=smeter`, `P.smWin`) | `web/smwin.js`, układ w `web/modwin.css`, ostrość `window.smScale` w `drawNeedle`; test `testdata/smwin_test.js` |
| Style S-metra (klik w tarczę, `P.smStyle` 1–20; 3.3.0: 11–20 ze szklaną szybką) | `web/smeter.js` (1–10, przełączanie), `web/smglass.js` (11–20), świąteczne 21–24 tylko 1.12–15.01 `web/smxmas.js`; testy `testdata/smglass_test.js`, `testdata/smxmas_test.js` |
| Czarna skrzynka (60 s odbioru, odsłuch bez live, zabezpieczone nagrania z opisem) | bufor `audio.go` (`BlackBox`), `blackbox.go` (`/api/bb/…`); UI: odtwarzacz `web/bbplayer.js` (guzik `#bbOpen`), obliczenia i teksty `web/blackbox.js`, wyciszenie `bbMute` w `web/dsp-worklet.js`; testy `blackbox_test.go`, `testdata/blackbox_test.js` |
| Lista znaków 🔔 (3.3.0: powiadomienie z Clustera na PC, telefon, zegarek, auto; wiadomość `alert`; okienko stoi do ręcznego zamknięcia, ten sam znak raz na uruchomienie: `watchOnce`) | `watch.go` (`Config.Watch`, `watchCfg`, hak w `cluster.Add`); UI `web/watch.js` (też czerwony podpis na widmie), `web/m/m.js`; Android `core/SpotAlert.kt`, `AlertNotif.kt`, `WearHub.kt`; testy `watch_test.go`, `testdata/watch_test.js` |
| Pola logu na środku do zawodów (po 3.7.2: Ustawienia → Wygląd, `P.logMid`, domyślnie wł.; pola przenoszone w dwa wiersze, lista łączności po lewej, spacja w polu Znak = Nr R) | `web/logmid.js`, styl `body.logmid` w `web/v1.css`, lista `renderMiniLog` w `web/v1.js`; test `testdata/logmid_test.js` |
| Polowanie 🎯 (3.6, dawna „Lista znaków”): znaki z komentarzami i kraje DXCC (zrobione liczone z logu, 🔔, brakujące; `Config.Hunt`, `Config.WatchN`) | znaki: `watch.go`, okno i wklejanie `web/watchwin.js`; kraje: `hunt.go` (`/api/hunt`, `huntCfg`, `dxccOf`, `Spot.X`), `web/huntwin.js`, nazwy i grupy `web/huntdx.js`; kraj łączności z logu: numer DXCC z pliku ADIF, potem COUNTRY, potem lista dawnych wypraw z CQRLOG `dxold.go`/`dxold.txt`, potem znak `dxccnum.go` (`qsoDXCC`, `fillDXCC`, `QSO.DXCC`); testy `hunt_test.go`, `dxccnum_test.go`, `dxold_test.go` (próbny log `testdata/wyprawy.txt`, uzupełniany przed każdym wydaniem), `testdata/lidxcc_test.js`, `testdata/hunt_test.js`, `testdata/watch_test.js` |
| QRZ Logbook z kluczem API (3.6): „Pobierz z QRZ”, wysyłanie nowych łączności samo (`Lookup.QRZAuto`), eksport | `qrzlog.go` (`uploadQRZ`, `FetchQRZLogbook`, `qrzAutoLoop`), UI `web/lognew.js`, okno importu `liOpen` w `web/v210.js`; test `qrzlog_test.go` (udawany serwer QRZ) |
| Litery w logu (po 3.7.2: podwójne kodowanie z QRZ, naprawa przy starcie, ucięte nazwy uzupełniane z QRZ) | `logtext.go` (`adifValue` w `ParseADIF`, `textFix`, `fillText`, `textFromQRZ`); test `logtext_test.go` |
| Pogoda dla asystenta CW sama z lokatora (3.6: Open-Meteo, domyślnie wył., `Station.WXAuto`, `wxNow`, wiadomość `wx`) | `weather.go`, UI `web/wxauto.js`; testy `weather_test.go`, `testdata/wxauto_test.js` |
| Ostrzeżenie o burzy z prognozy (po 3.7.0: Open-Meteo, domyślnie wł., `Station.StormOff`, wiadomość `storm`) | `storm.go`, UI `web/storm.js` (okienko `WATCH.box` z `web/watch.js`), telefon `stormBox` w `web/m/m.js`; testy `storm_test.go`, `testdata/storm_test.js` |
| Strojenie po cyfrze VFO (3.6: klik w cyfrę, miga, kółko i strzałki zmieniają ją; granice radia `VFO_TOP`) | `web/vfodigit.js`; test `testdata/vfodigit_test.js` |
| Strojenie przytrzymaniem na widmie i wodospadzie (3.6: im dalej od miejsca kliknięcia, tym szybciej; `P.drag` ma pierwszeństwo) | `web/specjog.js`; test `testdata/specjog_test.js` |
| Niezapisane pola Ustawień nie znikają po wiadomości „config” (3.6; nowe pole z przyciskiem „Zapisz” dopisać do `KEEP`) | `web/setkeep.js`; test `testdata/setkeep_test.js` |
| Zakładka „Przydatne narzędzia” w Ustawieniach (3.6: strony SQ9TN; adres musi być też w `driverURLs`) | `web/tools.js`, `window.go`; test `tools_test.go` |
| Eksport logu „tylko nowe” / cały, ptaszek „To log z QRZ” przy imporcie (znaczniki `Uploaded`, `Exp` w QSO) | `lognew.go`, `web/lognew.js`, import `web/v210.js`; test `lognew_test.go` |
| Sweep S-metra, SWR sweep | `sweep.go`, `swr.go`; UI `web/sweepui.js` |
| Auto-aktualizacja | `updater*.go`; UI `web/update.js`, `web/updask.js`; wersja z poprawkami na kliknięcie (stałe wydanie `fixes` na GitHubie): `updfix.go`, `web/updfix.js`, testy `updfix_test.go`, `testdata/updfix_test.js` |
| Okno powitalne w każdej nowej wersji (nowości, kontakt, pytanie o kawę; Tak/Nie = do następnej wersji, Później = przy następnym starcie) | `thanks.go` (kiedy pokazać), `web/thanks.js`, treść nowości w 9 językach `web/news.js` (zmieniać przed każdym wydaniem), `Config.Thanks`, polecenie `thanksCfg` w `cmdx.go`; testy `thanks_test.go`, `testdata/thanks_test.js` |
| Licznik kliknięć w kawę (3.3.0: strona, okno, program, telefon; wyłącznik wspólny ze statystykami) | `coffeehit.go` (polecenie `coffeeHit`), `window.coffeeHit` w `web/supporters.js`; strona: `netlify/lib/staty.mts` (`COFFEE`), karty w `strona/staty/`; testy `coffeehit_test.go`, `testdata/coffee_test.js` |
| Licznik wersji z poprawkami (po 3.7.2: `fix:<krok>:<wersja>`, kroki klik/jest/tak/ok, ze strony `fix:strona:<plik>`; `Config.Stats.Fix`) | `fixhit.go` (wysyłka wspólna `sendHit` w `coffeehit.go`), `FIX` w `netlify/lib/staty.mts`, `zestawienie.mts` (`fixSteps`, `fixVer`, `fixSite`), karty w `strona/staty/`; testy `fixhit_test.go`, `netlify/lib/*.test.mts` |
| Dobrowolny powód odinstalowania (tylko Windows; `bye:<powód>:<wersja>` na `/api/hit`; lista powodów w 3 miejscach, pilnuje jej test) | okno `instalator/powod.nsh`, serwer `BYE` w `netlify/lib/staty.mts`, liczenie `zestawienie.mts` (`byeWhy`, `byeVer`), panel `strona/staty/index.html` (`POWOD`); testy `netlify/lib/staty.test.mts`, `zestawienie.test.mts` |
| Anonimowe statystyki (3.0.5) | `stats.go` (raz na dobę, `Config.Stats`, polecenie `statsCfg`); UI `web/stats.js` |
| Pierwszy start: „Wybierz swoje radio” zamiast szukania bibliotek FT-710 (`Config.RadioAsk`) | `pickradio.go`; test `pickradio_test.go` |
| Uruchamiaj razem z systemem (Ustawienia → Wersja; stan tylko w systemie: rejestr Windows albo plik startowy Linux/macOS; polecenie `autostart`) | `autostart*.go`, `web/autostart.js`, odinstalowanie w `instalator/sTRXdr.nsi`; testy `autostart*_test.go` |
| „Spakuj dziennik do wysłania”: folder z zaznaczonym plikiem i mail do autora (3.6; załącznik przeciąga użytkownik) | `openSelected` w `openfolder.go`, `web/logmail.js`; testy `packmail_test.go`, `testdata/logmail_test.js` |
| Dziennik, diagnostyka, awarie, watchdog | `applog.go`, `diag.go`, `logi.go`, `crashlog.go`, `hang.go` |
| Okno programu (Chrome) | `window*.go`, `hidden*.go` |
| Tłumacz mowy (whisper.cpp) | `translator.go`; UI `web/tlumacz.js` |
| Zegar radia, bandplan | `rigclock.go`, `bandplan.go` |
| UI na PC | `web/index.html`, `web/app.js` (teksty, `esc()`), okienka pytań `web/askdlg.js` (zamiast prompt/confirm – te zatrzymują stronę), `web/panel.js`, `web/v1.js`, `web/radio.js`, `web/smeter.js` |
| Wyskakujące okna: przesuwanie za pasek tytułu (z przeliczeniem pomniejszenia) i zamykanie kliknięciem obok; miejsce Ustawień `P.setXY`, rozmiar `P.setWH` (`web/look.js`), okno 3D `P.s3XY` | `web/windrag.js` (`winDrag`, `bgClick`); wyjątek: `web/sweepui.js` (wspólny z telefonem); test `testdata/windrag_test.js` |
| Tłumaczenia | `web/i18n.js` (generowany), teksty PL/EN w `web/app.js` |
| UI na telefon (PWA) | `web/m/m.js`, `web/m/mapp.js`, `web/m/sw.js`; wpisywanie częstotliwości `web/m/freqin.js` (test `testdata/freqin_test.js`) |
| Budowanie | `src/build.sh`, `build-linux.sh`, `build-mac.sh`, `pakuj.sh`; instalator `instalator/sTRXdr.nsi`; `linux/`, `mac/` |
| Android, Android Auto | `android/app` (`RadioService.kt`, `RadioCore.kt`, `PanelActivity.kt`, odsunięcie od pasków systemu `Bars.kt`), logika w `android/core` |
| Wear OS | `android/wear` |
| Instrukcje dla użytkownika | `docs/INSTRUKCJA-PL.md`, `docs/INSTRUKCJA-EN.md` |
| Dokumentacja techniczna | `docs/ARCHITEKTURA.md`, `docs/MAPA-FUNKCJI.md` (CAT/CI-V modeli), `docs/ANALIZA.md` (oś widma), `docs/SCU-LAN10.md` |
| Strona strxdr.netlify.app | `strona/` (statyczna; pliki do pobrania nie w repo; sekcja „Inne narzędzia” = inne strony SQ9TN; sekcja „Media” = artykuły o programie); funkcje statystyk `netlify/functions/` (`stats.mts`, `hit.mts`, `panel.mts`), reguły `netlify/lib/staty.mts`, `zestawienie.mts`; prywatne statystyki `strona/staty/` (w kodzie tylko odcisk SHA-256 hasła); `netlify.toml` |
| Testy automatyczne GitHub | `.github/workflows/testy.yml` |
| Lista kontrolna wydania | `docs/WYDANIE.md`; spis wersji z poprawkami (numer, dla kogo, co) `docs/POPRAWKI.md` |

Testy leżą obok kodu (`*_test.go`). Wszystkie: `cd src && CGO_ENABLED=1 go test ./...`
(go.mod wymaga Go 1.27; przy starszym Go ustaw `GOTOOLCHAIN=auto`).

Duże pliki (ponad 300 linii) do stopniowego podziału: `drv_ic7300.go` (1158), `modes.go` (1072), `main.go` (1046),
`cat.go` (969), `ft8engine.go` (756), `winlink.go` (752), `cmdx.go` (729), `scopesrc.go` (667), `drv_hamlib.go` (638),
`sdrsrv.go` (586), `catx.go` (474); w UI: `web/v1.js` (895), `web/app.js` (718),
`web/index.html` (704), `web/panel.js` (692).

## Kompaktowanie

Przy `/compact` zachowaj: decyzje Tomasza, zmienione pliki i powód zmian, wyniki testów (tylko błędy),
otwarte zadania. Pomiń pełne wyjścia poleceń i treść przeczytanych plików.
