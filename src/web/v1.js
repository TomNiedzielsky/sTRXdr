"use strict";
// SPDX-License-Identifier: GPL-3.0-only
// sTRXdr v1.0 — nowe funkcje okna: VFO-B i pasma pod każdym VFO, IPO/AMP/ATT, przełączniki odbiornika radia,
// S-metr ze wskazówką, CENTER/FIX (CURSOR usunięty w 1.0.4) i span, FINE/FAST, strojenie z bezwładnością, Split & Pile-up, QMB,
// moduły CW i FT8, dane korespondenta, zawody, czarna skrzynka, modulacja TX (EQ radia), SWR sweep, kopie ustawień radia,
// dymki po 2 s, skalowanie, kreator pierwszego uruchomienia, kontakt.
// Polecenia radia wyłącznie z białej listy serwera (catx.go, FT-710 CAT Operation Reference Manual 2306-C).

Object.assign(T.pl,{openDiag:"Otwórz log (txt)",diagH:"Dziennik diagnostyczny CAT (ramki wysłane do radia i odpowiedzi, stan RTS/DTR). W razie kłopotów z radiem wyślij ten plik autorowi.",span300:"300k (z 500k)",spanCrop:"wycinek",audEnable:"Włącz audio",vadHang:"Podtrzymanie VAD",vadLA:"Wyprzedzenie VAD",boost:"Podbicie głośności",coD:"radio (CAT CO)",emTab:"EMISJE",splitLTip:"Przeciągnij, aby zmienić wysokość pola logu (dwuklik – domyślna).",cdn_MD0:"Emisja",cdd_MD0:"Tryb pracy radia dla modułu.",cdn_EX010414:"Źródło modulacji DATA",cdd_EX010414:"Dźwięk do nadawania idzie z USB komputera.",cdn_SH0:"Szerokość filtra",cdd_SH0:"DATA-U 3000 Hz – cały wodospad PSK trafia do dekodera.",cdn_EX010420:"DATA SHIFT",cdd_EX010420:"Środek pasma DATA 1500 Hz (pasmo ok. 0–3000 Hz).",cdn_NB0:"NB",cdd_NB0:"Wygaszacz impulsów radia – wyłączony, żeby nie zniekształcał sygnałów cyfrowych.",cdn_NR0:"DNR",cdd_NR0:"Cyfrowa redukcja szumu radia – wyłączona dla dekodera.",cdn_BC0:"DNF",cdd_BC0:"Automatyczny notch radia – wyłączony, bo wycina tony.",cdn_NA0:"NAR",cdd_NA0:"Wąski filtr radia – wyłączony.",cdn_ST:"SPLIT",cdd_ST:"Praca na jednym VFO.",cdn_PC:"Moc",cdd_PC:"Moc nadawania w module (emisje ciągłe – niższa).",cdn_BI:"BREAK-IN",cdd_BI:"Radio samo nadaje z keyera.",cdn_KR:"Keyer",cdd_KR:"Wbudowany keyer radia włączony.",cdn_EX020210:"Pamięć CW 5",cdd_EX020210:"Pamięć tekstowa do wysyłania z czatu.",cdn_SD:"BK-IN DELAY",cdd_SD:"Opóźnienie powrotu na odbiór między kawałkami tekstu.",myRig:"Radio / antena / moc (CW QSO)",myWx:"Pogoda (CW QSO)",fmCh:"Kanał",fmTone:"Ton CTCSS (nadawanie)",fmSet:"Ustaw radio",fmRead:"Odczytaj",fmShift:"Przesunięcie przemiennika 28 MHz (menu radia)",fmHint:"Przemienniki 10 m (IARU R1): wyjście 29,620–29,680 MHz, wejście 100 kHz niżej. Program ustawia FM, częstotliwość, kierunek przesunięcia (OS) i ton (CN/CT). Nic nie jest nadawane – nadajesz sam z radia.",fmShiftQ:"Zapisać w menu radia RPT SHIFT (28MHz) = 100 kHz (EX010318)? Sprawdź potem wartość w menu radia.",cdhSet:"Ustawienie",cdhYours:"Twoje ustawienia radia (wrócą po wyłączeniu)",cdhMod:"Co zmienia moduł",cdnPlan:"bandplan IARU R1",cddPlan:"Po włączeniu radio idzie na częstotliwość emisji na bieżącym paśmie; po wyłączeniu wraca poprzednia.",cdnKeep:"bez zmian",cddKeep:"Zapamiętane i przywrócone po wyłączeniu modułu.",leaveMod:"Wyłączyć moduł i opuścić zakładkę?",secH:"Bezpieczeństwo i sieć",secMode:"Ten komputer",secSrv:"przy radiu (serwer)",secCli:"zdalny (klient)",secUrlPh:"adres serwera, np. http://100.x.y.z:8713",secProxy:"Zaufane proxy (X-Forwarded-For)",secProxyPh:"puste = ignoruj nagłówek",secDays:"Ważność sesji telefonu (dni)",secOff:"Bez połączeń z internetem",secOffD:"(klaster, QRZ, HamQTH, NTP)",secHint:"Tryb klienta: ten sTRXdr nie łączy się z radiem, tylko otwiera pełne okno programu na komputerze przy radiu (Tailscale/LAN, z PIN-em). Nadawanie zgodnie z ustawieniami serwera. Zmiana trybu działa po ponownym uruchomieniu.",secSrvL:"Serwery, z którymi program się łączy:",drvL:"Sterowniki widma (FTDI)",ifShiftTip:"IF-SHIFT (Hz)",cropKhzTip:"kHz z 500 kHz",packLogs:"Spakuj dziennik do wysłania",openLogs:"Otwórz folder dziennika",lvLo:"Poziom",lvHi:"Zakres",rxRadio:"Odbiornik (radio)",txRadio:"Nadajnik",inten:"Natężenie",graph:"Wykres",gLine:"linia",gBars:"słupki",gAuto:"auto",
 modOn:"Włącz moduł",modOff:"Wyłącz moduł",cwMatch:"dopasuj",cwRaw:"przed filtrami",cwAbbr:"skróty",cwHints:"podpowiedzi",tVer:"Wersja",verL:"Wersja",verBuild:"Data zbudowania",supL:"Wspierający projekt",supJoin:"Chcesz być na tej liście? Kliknij",cw_err:"Radio odrzuciło nadawanie CW (KY)",supBuy:"kup kawę",cwManual:"RĘCZNIE",cwMacro:"MAKRA",cwEnd:"Koniec QSO",cwExp:"Eksportuj rozmowę",cwClrChat:"Wyczyść rozmowę",cwSendL:"NADAJ ⏎",cwStopL:"STOP TX ■",cwContL:"WZNÓW",cqSave:"ZAPISZ",cqNew:"NOWE",cwPickDx:"Kliknij znak w tekście, żeby wybrać partnera QSO.",cwSaveT:"Zapisać QSO do logu?",cwSaveD:"QSO z {c} – pola logu są wypełnione (możesz je poprawić w pasku logu).",cwExpOk:"Zapisano:",cwClrT:"Wyczyścić rozmowę CW?",cwClrD:"Cała historia rozmowy w zakładce CW zostanie usunięta (wcześniej możesz ją wyeksportować).",cwSug:"Propozycja",cwUse:"do pola ⤵",myQth:"QTH (miejscowość)",lgNameL:"Imię",cwNeed:"Uzupełnij {x} w ⚙ Ustawienia → Stacja, żeby trafiło do odpowiedzi.",cwNeedName:"imię",cwNeedQth:"QTH",cwGl:"Dosłownie:",ft8Auto:"Auto TX",halt:"Stop TX",even:"parz.",odd:"nieparz.",msg:"Komunikat",
 contest:"Zawody",export:"Eksport",tSt:"Stacja i QRZ",tModes:"CW / FT8 / PSK31 / SSTV conf",tBk:"Kopie radia",tAbout:"Kontakt / zgłoś błąd",mgL:"MIC GAIN",plL:"PROC LEVEL",amcL:"AMC LEVEL",mgT:"Wzmocnienie mikrofonu radia (0–100, CAT MG).",plT:"Poziom procesora mowy radia (0–100, CAT PL). 0 = wyłączony, powyżej 0 = włączony.",amcT:"Poziom AMC radia (0–100, CAT AO).",tCoffee:"Kup kawę",coffeeD:"sTRXdr jest darmowy. Jeśli program jest Ci pomocny, możesz postawić autorowi kawę – to nic obowiązkowego, a bardzo miłe.",coffeeBtn:"Kup kawę autorowi",tDiag:"Diagnostyka",myCall:"Mój znak",myGrid:"Lokator",myName:"Imię",
 save:"Zapisz",defaults:"Przywróć domyślne",bkNow:"Zrób kopię teraz",contactD:"Uwagi, błędy, pomysły – napisz do autora:",cSubj:"Temat",cMsg:"Wiadomość",cMail:"Otwórz w programie pocztowym",cDiag:"Kopiuj diagnostykę",
 wizT:"Pierwsze uruchomienie",dnrD:"w radiu",level:"Poziom",mixT:"Mikser",mixD:"bez filtrów ↔ z filtrami",wet:"Udział filtrów",modT:"Modulacja TX",eqNorm:"bez PROC",eqProc:"z PROC",
 readRadio:"Odczytaj z radia",sendRadio:"Zapisz w radiu",swrHold:"Trzymaj – pomiar SWR pasma",
 tune_confirm:"Strojenie skrzynki wymaga potwierdzenia",qmb_empty:"Pusty bank QMB",saved:"Zapisano.",login_ok:"Logowanie OK:",login_err:"Logowanie nieudane:",
 export_ok:"Zapisano plik:",export_err:"Eksport:",qrz_upload:"QRZ Logbook – wysłano:",qrz_err:"QRZ Logbook, nie wysłano:",bb_saved:"Czarna skrzynka zapisana:",backup_ok:"Kopia ustawień radia:",restore_ok:"Przywrócono ustawienia radia:",
 restore_confirm:"Wymagane potwierdzenie",swr_confirm:"Wymagane potwierdzenie",tx_refused:"Radio nie nadaje na tej częstotliwości (TX odmówiony przez radio):",
 cfTuneT:"Strojenie skrzynki antenowej (TUNE)?",cfTuneD:"Radio nada krótko nośną, żeby dostroić skrzynkę. Upewnij się, że antena jest podłączona i częstotliwość wolna.",
 cfSwrT:"Pomiar SWR pasma?",cfSwrD:"Program ustawi moc 5 W i emisję FM, włączy nadawanie RAZ i przestroi radio przez 41 punktów całego pasma (ok. 10–15 s), mierząc SWR (punkt z SWR powyżej limitu jest od razu przerywany). Pomiar trwa tylko gdy trzymasz przycisk; potem wraca moc, emisja i częstotliwość. Antena podłączona, częstotliwości wolne.",
 cfRestT:"Przywrócić ustawienia radia z kopii?",cfRestD:"Ustawienia radia z wybranej kopii zostaną wysłane do radia (tylko polecenia z białej listy).",
 splitOn:"Split: VFO-B (nadawanie) =",modeOnCw:"Moduł CW włączony – radio ustawione wg „CW conf”.",modeOnFt8:"Moduł FT8 włączony – radio ustawione wg „FT8 conf”.",modeOff:"Moduł wyłączony – przywrócono ustawienia radia.",
 cwSendHint:"tekst → Enter = nadaj",lkNone:"brak danych",qsoN:"QSO w logu",km:"km",tipsOpt:"Dymki z opisem po 2 s",dragOpt:"Przesuwanie widma myszą (przeciąganie)",scaleOpt:"Skala interfejsu",
 shareOpt:"Szerokość panelu bocznego (widmo zajmuje resztę)",cabCat:"Kategoria Cabrillo (np. SINGLE-OP ALL HIGH):",wzSkip:"Pomiń",wzDone:"Gotowe",noTx:"Nadawanie wyłączone (Ustawienia → Nadawanie)",
 ft8NoTx:"nie nadaje:",ft8Wait:"czekam na slot",ft8Sending:"NADAJE",bbPlay:"Odtwarzam ostatnie",copied:"Skopiowano diagnostykę do schowka.",ntpOk:"czas NTP OK",ntpBad:"brak synchronizacji czasu NTP",cwLead:"Spacje na początku CW (0–3)",cwLeadH:"Spacja na początku wiadomości to przerwa bez nośnej – chroni początek (SP1ABC, nie 1ABC). Przerwy między kawałkami długiego tekstu zamyka CW BK-IN DELAY (SD) z „CW conf”."});
Object.assign(T.en,{openDiag:"Open log (txt)",diagH:"CAT diagnostic log (frames sent to the radio and the replies, RTS/DTR state). If the radio misbehaves, send this file to the author.",span300:"300k (from 500k)",spanCrop:"crop",audEnable:"Enable audio",vadHang:"VAD hangover",vadLA:"VAD lookahead",boost:"Volume boost",coD:"radio (CAT CO)",emTab:"MODES",splitLTip:"Drag to change the log field height (double-click – default).",cdn_MD0:"Mode",cdd_MD0:"Radio operating mode for the module.",cdn_EX010414:"DATA mod source",cdd_EX010414:"TX audio comes from the computer over USB.",cdn_SH0:"Filter width",cdd_SH0:"DATA-U 3000 Hz – the whole PSK waterfall reaches the decoder.",cdn_EX010420:"DATA SHIFT",cdd_EX010420:"DATA passband centre 1500 Hz (about 0–3000 Hz).",cdn_NB0:"NB",cdd_NB0:"Radio noise blanker – off so it does not distort digital signals.",cdn_NR0:"DNR",cdd_NR0:"Radio digital noise reduction – off for the decoder.",cdn_BC0:"DNF",cdd_BC0:"Radio auto notch – off, it removes tones.",cdn_NA0:"NAR",cdd_NA0:"Radio narrow filter – off.",cdn_ST:"SPLIT",cdd_ST:"Single-VFO operation.",cdn_PC:"Power",cdd_PC:"TX power in the module (continuous modes – lower).",cdn_BI:"BREAK-IN",cdd_BI:"The radio transmits from the keyer itself.",cdn_KR:"Keyer",cdd_KR:"Radio built-in keyer on.",cdn_EX020210:"CW memory 5",cdd_EX020210:"Text memory used to send from the chat.",cdn_SD:"BK-IN DELAY",cdd_SD:"Return-to-RX delay between text chunks.",myRig:"Rig / antenna / power (CW QSO)",myWx:"Weather (CW QSO)",fmCh:"Channel",fmTone:"CTCSS tone (TX)",fmSet:"Set radio",fmRead:"Read",fmShift:"28 MHz repeater shift (radio menu)",fmHint:"10 m repeaters (IARU R1): output 29.620–29.680 MHz, input 100 kHz lower. The program sets FM, frequency, shift direction (OS) and tone (CN/CT). Nothing is transmitted – you transmit from the radio yourself.",fmShiftQ:"Write RPT SHIFT (28MHz) = 100 kHz to the radio menu (EX010318)? Check the value in the radio menu afterwards.",cdhSet:"Setting",cdhYours:"Your radio settings (restored when off)",cdhMod:"What the module changes",cdnPlan:"IARU R1 bandplan",cddPlan:"On enable the radio goes to the mode frequency on the current band; the previous one returns when off.",cdnKeep:"unchanged",cddKeep:"Saved and restored when the module is turned off.",leaveMod:"Turn the module off and leave the tab?",secH:"Security & network",secMode:"This computer",secSrv:"at the radio (server)",secCli:"remote (client)",secUrlPh:"server address, e.g. http://100.x.y.z:8713",secProxy:"Trusted proxies (X-Forwarded-For)",secProxyPh:"empty = ignore the header",secDays:"Phone session lifetime (days)",secOff:"No internet connections",secOffD:"(cluster, QRZ, HamQTH, NTP)",secHint:"Client mode: this sTRXdr does not connect to the radio; it opens the full program window of the computer at the radio (Tailscale/LAN, with PIN). TX follows the server settings. Mode change applies after restart.",secSrvL:"Servers the program talks to:",drvL:"Scope drivers (FTDI)",ifShiftTip:"IF-SHIFT (Hz)",cropKhzTip:"kHz of 500 kHz",packLogs:"Zip logs to send",openLogs:"Open log folder",lvLo:"Floor",lvHi:"Range",rxRadio:"Receiver (radio)",txRadio:"Transmitter",inten:"Intensity",graph:"Graph",gLine:"line",gBars:"bars",gAuto:"auto",
 modOn:"Enable module",modOff:"Disable module",cwMatch:"match",cwRaw:"pre-filter",cwAbbr:"abbrev.",cwHints:"hints",tVer:"Version",verL:"Version",verBuild:"Build date",supL:"Project supporters",supJoin:"Want to be on this list? Click",cw_err:"The transceiver rejected CW sending (KY)",supBuy:"buy coffee",cwManual:"MANUAL",cwMacro:"MACRO",cwEnd:"End QSO",cwExp:"Export chat",cwClrChat:"Clear chat",cwSendL:"SEND ⏎",cwStopL:"STOP TX ■",cwContL:"CONTINUE",cqSave:"SAVE",cqNew:"NEW",cwPickDx:"Click a callsign in the text to pick the QSO partner.",cwSaveT:"Save the QSO to the log?",cwSaveD:"QSO with {c} – log fields are filled (you can edit them in the log bar).",cwExpOk:"Saved:",cwClrT:"Clear the CW chat?",cwClrD:"The whole CW chat history will be deleted (you can export it first).",cwSug:"Suggestion",cwUse:"to box ⤵",myQth:"QTH (town)",lgNameL:"Name",cwNeed:"Fill in {x} in ⚙ Settings → Station to include it in replies.",cwNeedName:"name",cwNeedQth:"QTH",cwGl:"Literally:",ft8Auto:"Auto TX",halt:"Stop TX",even:"even",odd:"odd",msg:"Message",
 contest:"Contest",export:"Export",tSt:"Station & QRZ",tModes:"CW / FT8 / PSK31 / SSTV conf",tBk:"Radio backups",tAbout:"Contact / report a bug",mgL:"MIC GAIN",plL:"PROC LEVEL",amcL:"AMC LEVEL",mgT:"Radio microphone gain (0–100, CAT MG).",plT:"Radio speech processor level (0–100, CAT PL). 0 = off, above 0 = on.",amcT:"Radio AMC level (0–100, CAT AO).",tCoffee:"Buy me a coffee",coffeeD:"sTRXdr is free. If the program is useful to you, you can buy the author a coffee — it is entirely optional, and very much appreciated.",coffeeBtn:"Buy the author a coffee",tDiag:"Diagnostics",myCall:"My call",myGrid:"Locator",myName:"Name",
 save:"Save",defaults:"Restore defaults",bkNow:"Back up now",contactD:"Comments, bugs, ideas – write to the author:",cSubj:"Subject",cMsg:"Message",cMail:"Open in mail program",cDiag:"Copy diagnostics",
 wizT:"First run",dnrD:"in the radio",level:"Level",mixT:"Mixer",mixD:"unfiltered ↔ filtered",wet:"Filter share",modT:"TX modulation",eqNorm:"no PROC",eqProc:"with PROC",
 readRadio:"Read from radio",sendRadio:"Write to radio",swrHold:"Hold – band SWR sweep",
 tune_confirm:"Tuner tuning needs confirmation",qmb_empty:"Empty QMB bank",saved:"Saved.",login_ok:"Login OK:",login_err:"Login failed:",
 export_ok:"File saved:",export_err:"Export:",qrz_upload:"QRZ Logbook – uploaded:",qrz_err:"QRZ Logbook, not sent:",bb_saved:"Black box saved:",backup_ok:"Radio settings backup:",restore_ok:"Radio settings restored:",
 restore_confirm:"Confirmation required",swr_confirm:"Confirmation required",tx_refused:"The radio does not transmit on this frequency (TX refused by the radio):",
 cfTuneT:"Tune the antenna tuner (TUNE)?",cfTuneD:"The radio will briefly transmit a carrier to tune. Make sure the antenna is connected and the frequency is clear.",
 cfSwrT:"Band SWR sweep?",cfSwrD:"The program sets 5 W and FM mode, keys the transmitter ONCE and retunes the radio through 41 points across the whole band (about 10–15 s), measuring SWR (a point above the SWR limit is cut off at once). It runs only while you hold the button; then power, mode and frequency are restored. Antenna connected, frequencies clear.",
 cfRestT:"Restore radio settings from backup?",cfRestD:"Settings from the selected backup will be sent to the radio (whitelisted commands only).",
 splitOn:"Split: VFO-B (transmit) =",modeOnCw:"CW module on – radio set by “CW conf”.",modeOnFt8:"FT8 module on – radio set by “FT8 conf”.",modeOff:"Module off – radio settings restored.",
 cwSendHint:"text → Enter = send",lkNone:"no data",qsoN:"QSOs in log",km:"km",tipsOpt:"Tooltips after 2 s",dragOpt:"Drag the spectrum with the mouse",scaleOpt:"Interface scale",
 shareOpt:"Side panel width (the spectrum takes the rest)",cabCat:"Cabrillo category (e.g. SINGLE-OP ALL HIGH):",wzSkip:"Skip",wzDone:"Done",noTx:"Transmit disabled (Settings → Transmit)",
 ft8NoTx:"not transmitting:",ft8Wait:"waiting for slot",ft8Sending:"TRANSMITTING",bbPlay:"Playing last",copied:"Diagnostics copied to clipboard.",ntpOk:"NTP time OK",ntpBad:"no NTP time sync",cwLead:"CW leading spaces (0–3)",cwLeadH:"A leading space is a gap with no carrier – it protects the start (SP1ABC, not 1ABC). Gaps between chunks of a long text are bridged by CW BK-IN DELAY (SD) from “CW conf”."});

// 1.1.0: pełne tłumaczenie – teksty wcześniej wpisane na stałe w HTML/JS
Object.assign(T.pl,{open_url_err:"Nie udało się otworzyć strony.",swrMin:"min.",swrNoRf:"brak RF",swrHint:"Przytrzymaj, aż wykres dojdzie do końca pasma.",swrPngL:"Zapisz PNG",save_err:"Błąd zapisu:",onAir:"NADAJESZ",cCream:"krem",cCyan:"cyjan",cGreen:"zielony",cWhite:"biały",cAmber:"bursztyn",cMagenta:"magenta",lgPk:"szczyty",ioIn:"WE",ioOut:"WY",eqFlat:"zeruj",
 swrSweep:"Pomiar SWR w paśmie",vKeyer:"Komunikaty głosowe",cwConfL:"Ustawienia CW",ft8ConfL:"Ustawienia FT8",sstvConfL:"Ustawienia SSTV",tModes:"Ustawienia CW / FT8 / SSTV",bbL:"Czarna skrzynka",
 refresh:"odśwież",txMaxH:"10–900, domyślnie 180",nodePh:"np. sp9kat.pl:7300",spotholeD:"HTTPS JSON (POTA/SOTA/WWFF i in.)",pinPh:"4–64 znaki",lkTest:"Sprawdź",lkKeyL:"Klucz API QRZ Logbook",
 dxCallPh:"Znak",dxCallT:"Znak korespondenta (kliknij znak w tekście)",dxNamePh:"Imię",dxNameT:"Imię korespondenta",lgCallPh:"Znak",lgNamePh:"Imię",rrPh:"Otrz.",rrT:"RST otrzymany",rsPh:"Nad.",rsT:"RST nadany",
 wDef:"(domyślny)",aStop:"■ Zatrzymaj",hostAud:"dźwięk na tym komputerze",ascTip:"Kliknij: ręczny notch. Przeciągnij niebieskie krawędzie: filtr pasmowy (BPF).",pinSetOk:"PIN ustawiony ✓",pinNone:"brak PIN-u",
 spaceK:"Spacja",noCodec:"Nie znaleziono kodeka USB radia – wybierz wejście w Ustawienia → Audio",diagEdges:"krawędzie z ramki",diagCorr:"korekta",macroEd:"Shift+klik = edytuj",
 needCw:"Włącz moduł CW",needFt8:"Włącz moduł FT8",offW:"WYŁ",restore:"Przywróć",keyerNoTx:"Komunikat: brak wyjścia TX (Ustawienia → Nadawanie)",ft8NoOut:"FT8: brak wyjścia TX (Ustawienia → Nadawanie)",
 lkHint:"Dane korespondenta: cty.dat (kraj, strefy) zawsze; QRZ XML / HamQTH (imię, QTH, lokator), gdy podasz login; historia z Twojego logu. Eksport: plik ADIF na Pulpit zawsze, a z kluczem API także wysyłka do QRZ Logbook.",
 confHint:"Te ustawienia radio dostaje po włączeniu modułu CW, FT8, PSK31 lub SSTV. Przed zmianą program zapisuje bieżący stan radia i przywraca go po wyłączeniu modułu.",
 bkHint:"Kopia ustawień radia powstaje przy każdym uruchomieniu (folder kopie-ustawien-radia). Pierwsza kopia to stan z pierwszego uruchomienia programu.",
 contactH:"Przycisk otwiera Twój program pocztowy z gotową wiadomością (adres i temat wpisane). Diagnostykę możesz wkleić do treści (Ctrl+V).",
 reset:"Zeruj",anfD:"automatyczny notch (LMS)",peakcol:"Kolor wskazania szczytów",
 modeOnCw:"Moduł CW włączony – radio ustawione wg „Ustawienia CW”.",modeOnFt8:"Moduł FT8 włączony – radio ustawione wg „Ustawienia FT8”.",modeOnSstv:"Moduł SSTV włączony – radio ustawione wg „Ustawienia SSTV”."});
Object.assign(T.en,{open_url_err:"Could not open the page.",swrMin:"min",swrNoRf:"no RF",swrHint:"Hold until the chart reaches the end of the band.",swrPngL:"Save PNG",save_err:"Save error:",onAir:"ON AIR",cCream:"cream",cCyan:"cyan",cGreen:"green",cWhite:"white",cAmber:"amber",cMagenta:"magenta",lgPk:"peak",ioIn:"IN",ioOut:"OUT",eqFlat:"flat",
 swrSweep:"SWR sweep",vKeyer:"Voice keyer",cwConfL:"CW conf",ft8ConfL:"FT8 conf",sstvConfL:"SSTV conf",tModes:"CW / FT8 / PSK31 / SSTV conf",bbL:"Black box",
 refresh:"refresh",txMaxH:"10–900, default 180",nodePh:"e.g. sp9kat.pl:7300",spotholeD:"HTTPS JSON (POTA/SOTA/WWFF and more)",pinPh:"4–64 characters",lkTest:"Test",lkKeyL:"QRZ Logbook API key",
 dxCallPh:"DX call",dxCallT:"DX callsign (click a callsign in the text)",dxNamePh:"DX name",dxNameT:"DX operator's name",lgCallPh:"Call",lgNamePh:"Name",rrPh:"Rcvd",rrT:"RST received",rsPh:"Sent",rsT:"RST sent",
 wDef:"(default)",aStop:"■ Stop",hostAud:"audio on this PC",ascTip:"Click: manual notch. Drag the blue edges: band-pass filter (BPF).",pinSetOk:"PIN set ✓",pinNone:"no PIN",
 spaceK:"Space",noCodec:"Radio USB codec not found – pick the input in Settings → Audio",diagEdges:"frame edges",diagCorr:"correction",macroEd:"Shift+click = edit",
 needCw:"Enable the CW module",needFt8:"Enable the FT8 module",offW:"OFF",restore:"Restore",keyerNoTx:"Voice keyer: no TX output (Settings → Transmit)",ft8NoOut:"FT8: no TX output (Settings → Transmit)",
 lkHint:"Station data: cty.dat (country, zones) always; QRZ XML / HamQTH (name, QTH, locator) when you enter a login; history from your log. Export: ADIF file to the Desktop always, and with an API key also upload to QRZ Logbook.",
 confHint:"The radio gets these settings when the CW, FT8, PSK31 or SSTV module is enabled. Before the change the program saves the radio's current state and restores it when the module is disabled.",
 bkHint:"A backup of the radio settings is made at every start (folder kopie-ustawien-radia). The first backup is the state at the program's first start.",
 contactH:"The button opens your e-mail program with a ready message (address and subject filled in). You can paste the diagnostics into the body (Ctrl+V).",
 reset:"Reset",anfD:"auto-notch (LMS)",peakcol:"Peak hold colour",
 modeOnCw:"CW module on – radio set by “CW conf”.",modeOnFt8:"FT8 module on – radio set by “FT8 conf”.",modeOnSstv:"SSTV module on – radio set by “SSTV conf”."});
const V1D={specFr:45,sideW:340,uiScale:100,tips:true,drag:false,gStyle:"line",gCol:"auto",inten:100,bandMemB:{},cwMacros:null,ft8Macros:null,cabCat:"SINGLE-OP ALL LOW"};
for(const k in V1D)if(P[k]===undefined)P[k]=JSON.parse(JSON.stringify(V1D[k]));
const X=()=>(rig&&rig.x)||{};
const digitalPL0=()=>/^(ft8|ft4|psk31|rtty|sstv|winlink)$/.test((window.v1&&v1.active)||(serverCfg&&serverCfg.modes&&serverCfg.modes.active)||"");
const catSet=v=>{if(!canTune()){showToast(L().cat_needed,true);return false}
  if(digitalPL0()&&/^PL/i.test(String(v))&&!/^PL;/.test(String(v))&&!/^PL001;/i.test(String(v)))v="PL001;";
  send({cmd:"cat",value:v});return true};
const tgl=(id,on)=>{const e=$(id);if(e)e.classList.toggle("on",!!on)};
const segOn=(id,v)=>{const e=$(id);if(e)e.querySelectorAll("button").forEach(b=>b.classList.toggle("on",b.dataset.v===String(v)))};
let v1={active:"",cfg:null};
const myCall=()=>((serverCfg&&serverCfg.station&&serverCfg.station.call)||"").toUpperCase();
const myGrid=()=>((serverCfg&&serverCfg.station&&serverCfg.station.grid)||"").toUpperCase();

// ---------------- Pasma pod VFO-A i VFO-B ----------------
{const bs=$("bandSegB");for(const b of BANDS){const bt=document.createElement("button");bt.dataset.v=b[0];bt.textContent=b[0];bs.appendChild(bt)}
 bs.addEventListener("click",e=>{const b=e.target.closest("button");if(!b||!canTune())return;const band=BANDS.find(x=>x[0]===b.dataset.v);
   const f=P.bandMemB[band[0]]||band[3];send({cmd:"tuneB",hz:f})});}
// 11 m: radio nie ma 11 m w pamięci pasm (BS) – strojenie FA bezpośrednio; TX zależy od radia (komunikat, gdy odmówi)
$("bandSeg").addEventListener("click",e=>{const b=e.target.closest("button");if(b&&b.dataset.v==="11"&&canTune()){e.stopImmediatePropagation();tuneTo(27555000,true)}},true);
function bandHL(id,hz){const b=hz?bandOf(hz):null;$(id).querySelectorAll("button").forEach(x=>x.classList.toggle("on",!!b&&x.dataset.v===b[0]))}

// ---------------- Przełączniki radia (CAT z białej listy) ----------------
$("paSeg").addEventListener("click",e=>{const b=e.target.closest("button");if(b)catSet("PA0"+b.dataset.v+";")});
$("raSeg").addEventListener("click",e=>{const b=e.target.closest("button");if(b)catSet("RA0"+b.dataset.v+";")});
$("gtSeg").addEventListener("click",e=>{const b=e.target.closest("button");if(b)catSet("GT0"+b.dataset.v+";")});
$("fnSeg").addEventListener("click",e=>{const b=e.target.closest("button");if(b)catSet("FN"+b.dataset.v+";")});
$("scopeSeg").addEventListener("click",e=>{const b=e.target.closest("button");if(b&&!isSweep())catSet("SS06"+b.dataset.v+"0000;")});
// 1.0.3: „300k (z 500k)” – radio dostaje oficjalny span 500k (SS05 8), program przycina widok do 300 kHz (viewwin.js)
$("spanSeg").addEventListener("click",e=>{const b=e.target.closest("button");if(!b)return;const v=b.dataset.v,c=v==="8c";if(c&&window.holdSet)holdSet(false,false);P.crop300=c;cropSt.abs=null;save();catSet("SS05"+(c?"8":P.hold&&P.holdDbl?holdSpanUp(v):v)+"0000;");segOn("spanSeg",v)}); // 3.2.0: HOLD – radio 2× szerzej (hold.js)
function applyCropKhz(){const el=$("cropKhz");if(!el)return;let k=Math.max(50,Math.min(500,+el.value||300));el.value=k;P.cropKhz=k;if(typeof setCropHz==="function")setCropHz(k*1000);save()}
if($("cropKhz")){if(P.cropKhz)$("cropKhz").value=P.cropKhz;$("cropKhz").addEventListener("change",()=>{applyCropKhz();if(!P.crop300){$("spanSeg").querySelector('[data-v="8c"]')&&$("spanSeg").querySelector('[data-v="8c"]').click()}})}

const onOff=(k,cmd)=>catSet(cmd+((X()[k]||"").slice(-1)==="1"?"0":"1")+";");
$("xNB").onclick=()=>onOff("NB0","NB0");$("xNR").onclick=()=>onOff("NR0","NR0");$("xBC").onclick=()=>onOff("BC0","BC0");$("xNA").onclick=()=>onOff("NA0","NA0");
$("xDnr").onchange=e=>catSet("NR0"+(e.target.checked?"1":"0")+";");
$("xST").onclick=()=>onOff("ST","ST");$("xSV").onclick=()=>catSet("SV;");$("xAB").onclick=()=>catSet("AB;");
// 1.0.10: wartość obok suwaka zmienia się od razu przy przesuwaniu (input), komenda do radia po 200 ms; osobny licznik na suwak
// 1.1.0: po zmianie suwaka odczyty z radia przez 3 s nie cofają go (radio potwierdza z opóźnieniem)
// 3.1.1 (zgłoszenie Tomka): suwak po kliknięciu zostaje „aktywny” (fokus) – dawniej przez to przestawał iść za pokrętłem
// radia, aż ktoś kliknął gdzie indziej. Teraz odczyt z radia blokuje tylko trzymany przycisk myszy (i 3 s po ruchu).
let ptrDown=false;document.addEventListener("pointerdown",()=>{ptrDown=true},true);
for(const e of["pointerup","pointercancel"])document.addEventListener(e,()=>{ptrDown=false},true);
const uiHold={};const held=id=>Date.now()<(uiHold[id]||0)||(ptrDown&&document.activeElement===$(id));
const sliT={};const slider=(id,fmt,vid,twin)=>{
  const paint=v=>{uiHold[id]=Date.now()+3000;if(twin)uiHold[twin]=uiHold[id];if(vid)$(vid).textContent=v;if(twin&&$(twin))$(twin).value=v;if(twin){const tv=$(twin+"V");if(tv)tv.textContent=v}};
  const later=v=>{clearTimeout(sliT[id]);sliT[id]=setTimeout(()=>catSet(fmt(v)),200)};
  const flush=e=>{const v=+e.target.value;paint(v);clearTimeout(sliT[id]);catSet(fmt(v))};
  $(id).addEventListener("input",e=>{const v=+e.target.value;paint(v);later(v)});
  $(id).addEventListener("pointerup",flush);$(id).addEventListener("change",flush)};
slider("xNL",v=>"NL0"+String(v).padStart(3,"0")+";");slider("xRL",v=>"RL0"+String(v).padStart(2,"0")+";",null,"xDnrL");slider("xDnrL",v=>"RL0"+String(v).padStart(2,"0")+";","xDnrV","xRL");
// 1.1.3: MIC GAIN (MG), PROC LEVEL (PL), AMC LEVEL (AO) – 0–100, para suwaków (panel Nadajnik + zakładka TX);
// wartość tylko gdy użytkownik ruszy suwakiem (bez PR i bez domyślnego poziomu).
slider("xPl",v=>"PL"+String(v).padStart(3,"0")+";","xPlV","xPl2");slider("xPl2",v=>"PL"+String(v).padStart(3,"0")+";","xPl2V","xPl");
slider("xMg",v=>"MG"+String(v).padStart(3,"0")+";","xMgV","xMg2");slider("xMg2",v=>"MG"+String(v).padStart(3,"0")+";","xMg2V","xMg");
slider("xAo",v=>"AO"+String(v).padStart(3,"0")+";","xAoV","xAo2");slider("xAo2",v=>"AO"+String(v).padStart(3,"0")+";","xAo2V","xAo");
$("xEqOn").onclick=()=>catSet("PR1"+((X()["PR1"]||"").slice(-1)==="2"?"1":"2")+";");
const atuOn=()=>(X()["AC"]||"").slice(-1)==="1"||(X()["AC"]||"").slice(-1)==="2";
$("atuBtn").onclick=()=>catSet("AC00"+(atuOn()?"0":"1")+";");
async function doTune(){if(!(serverCfg&&serverCfg.tx&&serverCfg.tx.enabled)){showToast(lx("noTx"),true);return}
  if(await confirmBox(lx("cfTuneT"),lx("cfTuneD")))send({cmd:"atuTune",confirm:true})}
$("tuneBtn").onclick=doTune;

// ---------------- S-metr: wskazówka z uśrednianiem + pasek z kropką szczytu ----------------
// Surowe RM1 0–255: S9 ≈ 130, +60 dB = 255 (skala przybliżona, do potwierdzenia na radiu – TESTY.md)
const smPos=raw=>Math.max(0,Math.min(1,raw/255));
{const lab=document.querySelectorAll(".sscale span"),pos=[1,3,5,7,9].map(s=>130*s/9/255).concat([10,20,60].map(d=>(130+125*d/60)/255));lab.forEach((e,i)=>e.style.left=(pos[i]*100)+"%")}
let smAvg=0,smPk=0;
// 1.0.4: S-metr w stylu szerokiego wskaźnika z klasycznego wzmacniacza hi-fi (własna interpretacja):
// kremowo-żółta podświetlana tarcza z delikatną fakturą kropek i poświatą, gruby czarny łuk główny z czerwonym
// odcinkiem powyżej S9, czarne kreski z kropkami, cieńszy drugi łuk, napis w środku, oś pod ciemną półkopułą,
// odblask szkła, złota/mosiężna ramka. Wskazówka czerwona, długa, z miękkim cieniem; balistyka sprężyna+tłumienie.
let smDial=null;
function smDialDraw(W,H,dpr){
  const cv=document.createElement("canvas");cv.width=Math.round(W*dpr);cv.height=Math.round(H*dpr);const c=cv.getContext("2d");c.scale(dpr,dpr);
  const rr=(x,y,w,h,r)=>{c.beginPath();c.moveTo(x+r,y);c.arcTo(x+w,y,x+w,y+h,r);c.arcTo(x+w,y+h,x,y+h,r);c.arcTo(x,y+h,x,y,r);c.arcTo(x,y,x+w,y,r);c.closePath()};
  // ramka: szczotkowany mosiądz / złoto
  let g=c.createLinearGradient(0,0,0,H);g.addColorStop(0,"#f3dfa2");g.addColorStop(.2,"#b8913f");g.addColorStop(.5,"#f6e3a8");g.addColorStop(.8,"#8a6a2a");g.addColorStop(1,"#d7b866");
  rr(.5,.5,W-1,H-1,8);c.fillStyle=g;c.fill();
  c.save();rr(.5,.5,W-1,H-1,8);c.clip();c.globalAlpha=.09;for(let x=-H;x<W;x+=1.5){c.strokeStyle=(Math.sin(x*12.9898)*43758.5453%1+1)%1>.5?"#fff":"#3a2a00";c.beginPath();c.moveTo(x,0);c.lineTo(x+H*.12,H);c.stroke()}c.restore();
  c.strokeStyle="rgba(60,40,0,.7)";c.lineWidth=1;rr(.5,.5,W-1,H-1,8);c.stroke();
  c.strokeStyle="rgba(255,248,220,.6)";rr(2,2,W-4,H-4,7);c.stroke();
  // okno tarczy (wpuszczone)
  const bx=6,by=6,bw=W-12,bh=H-12;rr(bx-1.5,by-1.5,bw+3,bh+3,5);c.fillStyle="#2a2010";c.fill();
  g=c.createRadialGradient(W/2,by+bh*.62,bh*.1,W/2,by+bh*.62,bw*.62);{const tm=window.themeMix||0,mx=(a,b)=>typeof thMix==="function"?thMix(a,b,tm):a; // 2.0.0: w jasnym motywie biała tarcza (płynnie z suwakiem motywu)
   g.addColorStop(0,mx("#fffbe6","#ffffff"));g.addColorStop(.35,mx("#fff0b8","#ffffff"));g.addColorStop(.72,mx("#f2d27a","#f7f7f7"));g.addColorStop(1,mx("#c99a3e","#e2e2e2"))}
  rr(bx,by,bw,bh,4);c.fillStyle=g;c.fill();
  c.save();rr(bx,by,bw,bh,4);c.clip();
  // faktura kropek
  c.fillStyle=`rgba(120,80,10,${(.10*(1-.6*(window.themeMix||0))).toFixed(3)})`;for(let y=by+1.5;y<by+bh;y+=3)for(let x=bx+((y/3|0)%2?1.5:0);x<bx+bw;x+=3)c.fillRect(x,y,.8,.8);
  // geometria skali: oś pod dolną krawędzią, szeroki łuk ±48°
  const th=50*Math.PI/180,cx=W/2,cy=by+bh*1.36,R=Math.min((bw/2-12)/Math.sin(th),(cy-by-8)/1.08),
        a0=-Math.PI/2-th,a1=-Math.PI/2+th,ang=p=>a0+(a1-a0)*p,S9=130/255,P=(r,a)=>[cx+Math.cos(a)*r,cy+Math.sin(a)*r];
  const rA=R*.80,lwA=Math.max(2.2,R*.035);
  c.lineCap="butt";c.lineWidth=lwA;c.strokeStyle="#111";c.beginPath();c.arc(cx,cy,rA,ang(0),ang(S9));c.stroke();
  c.strokeStyle="#c8161a";c.beginPath();c.arc(cx,cy,rA,ang(S9),ang(1));c.stroke();
  // kreski drobne
  for(let i=0;i<=54;i++){const p=i/54,a=ang(p),r1=rA+lwA/2,r2=r1+R*.045;c.strokeStyle=p>S9+1e-6?"#b0151a":"#151515";c.lineWidth=.8;
    const [x1,y1]=P(r1,a),[x2,y2]=P(r2,a);c.beginPath();c.moveTo(x1,y1);c.lineTo(x2,y2);c.stroke()}
  const fs=Math.max(9,Math.round(R*.115));
  const marks=[[1,130/9],[3,130/3],[5,130*5/9],[7,130*7/9],[9,130],["+20",130+125/3],["+40",130+250/3],["+60",255]];
  c.textAlign="center";c.textBaseline="middle";
  for(const [t,r] of marks){const a=ang(r/255),red=r>130.5,col=red?"#b0151a":"#111";
    c.strokeStyle=col;c.lineWidth=Math.max(1.4,R*.016);const [x1,y1]=P(rA-lwA/2,a),[x2,y2]=P(rA+lwA/2+R*.085,a);c.beginPath();c.moveTo(x1,y1);c.lineTo(x2,y2);c.stroke();
    const [dx,dy]=P(rA+lwA/2+R*.115,a);c.fillStyle=col;c.beginPath();c.arc(dx,dy,Math.max(1.3,R*.014),0,2*Math.PI);c.fill();
    c.font=`700 ${t==9?Math.round(fs*1.12):fs}px "DejaVu Serif",Georgia,serif`;const [tx,ty]=P(rA+lwA/2+R*.21,a);c.fillText(String(t),tx,ty)}
  // drugi, cieńszy łuk (podziałka pomocnicza)
  const rB=R*.66;c.lineWidth=1;c.strokeStyle="rgba(20,20,20,.85)";c.beginPath();c.arc(cx,cy,rB,ang(0),ang(1));c.stroke();
  for(let i=0;i<=18;i++){const a=ang(i/18),[x1,y1]=P(rB,a),[x2,y2]=P(rB-(i%2?R*.025:R*.05),a);c.lineWidth=i%2?.7:1.1;c.strokeStyle=i/18>S9?"#b0151a":"#151515";c.beginPath();c.moveTo(x1,y1);c.lineTo(x2,y2);c.stroke()}
  // 1.0.5: bez napisów w środku tarczy (SIGNAL / S-UNITS…) – na życzenie
  // poświata podświetlenia (od dołu)
  g=c.createRadialGradient(cx,by+bh,2,cx,by+bh,bh*.9);g.addColorStop(0,"rgba(255,250,215,.45)");g.addColorStop(1,"rgba(255,250,215,0)");c.fillStyle=g;c.fillRect(bx,by,bw,bh);
  c.restore();
  return {cv,cx,cy,R,ang,bx,by,bw,bh,rr};
}
let nP=0,nV=0,nT=0,nDrawn=-1;
function drawNeedle(){
  const cv=$("smNeedle"),c=cv.getContext("2d"),dpr=(devicePixelRatio||1)*(window.smScale||1),W=cv.clientWidth,H=cv.clientHeight;if(!W)return;
  if(cv.width!==Math.round(W*dpr)||cv.height!==Math.round(H*dpr)){cv.width=Math.round(W*dpr);cv.height=Math.round(H*dpr)}
  if(!smDial||smDial.W!==W||smDial.H!==H||smDial.dpr!==dpr){smDial=smDialDraw(W,H,dpr);smDial.W=W;smDial.H=H;smDial.dpr=dpr}
  const d=smDial;c.setTransform(1,0,0,1,0,0);c.clearRect(0,0,cv.width,cv.height);c.drawImage(d.cv,0,0);c.setTransform(dpr,0,0,dpr,0,0);
  // rr musi rysować na TYM kontekście (d.rr rysuje na płótnie tarczy – wtedy clip brał przypadkową ścieżkę)
  const rr=(x,y,w,h,r)=>{c.beginPath();c.moveTo(x+r,y);c.arcTo(x+w,y,x+w,y+h,r);c.arcTo(x+w,y+h,x,y+h,r);c.arcTo(x,y+h,x,y,r);c.arcTo(x,y,x+w,y,r);c.closePath()};
  const {cx,cy,R,ang,bx,by,bw,bh}=d,a=ang(Math.max(-.02,Math.min(1.02,nP)));
  c.save();rr(bx,by,bw,bh,4);c.clip();
  // czerwona wskazówka: długa (za łuk główny), zwężana, z miękkim cieniem
  const ux=Math.cos(a),uy=Math.sin(a),nx=-uy,ny=ux,r0=R*.12,rt=R*1.0,wb=Math.max(4.6,R*.04),wt=Math.max(1.7,R*.013);
  const poly=(ra,rb,w0,w1,dx,dy)=>{c.beginPath();c.moveTo(cx+ux*ra+nx*w0/2+dx,cy+uy*ra+ny*w0/2+dy);c.lineTo(cx+ux*rb+nx*w1/2+dx,cy+uy*rb+ny*w1/2+dy);
    c.lineTo(cx+ux*rb-nx*w1/2+dx,cy+uy*rb-ny*w1/2+dy);c.lineTo(cx+ux*ra-nx*w0/2+dx,cy+uy*ra-ny*w0/2+dy);c.closePath()};
  c.save();c.filter="blur(2.5px)";c.fillStyle="rgba(70,35,0,.38)";poly(r0,rt,wb,wt,3,5);c.fill();c.restore();
  const ng=c.createLinearGradient(cx+nx*wb,cy+ny*wb,cx-nx*wb,cy-ny*wb);ng.addColorStop(0,"#ff4a3a");ng.addColorStop(.5,"#d4141a");ng.addColorStop(1,"#8c0a0e");
  c.fillStyle=ng;poly(r0,rt,wb,wt,0,0);c.fill();c.lineWidth=.6;c.strokeStyle="rgba(70,0,0,.75)";c.stroke();
  // ciemna półkopuła osi przy dolnej krawędzi
  const pcy=by+bh,prx=R*.25,pry=R*.135;
  let g=c.createRadialGradient(cx-prx*.25,pcy-pry*.8,1,cx,pcy,prx*1.1);g.addColorStop(0,"#6b6358");g.addColorStop(.35,"#2c2722");g.addColorStop(1,"#0a0908");
  c.fillStyle=g;c.beginPath();c.ellipse(cx,pcy,prx,pry,0,Math.PI,2*Math.PI);c.fill();
  c.lineWidth=1;c.strokeStyle="rgba(255,240,205,.35)";c.beginPath();c.ellipse(cx,pcy,prx-1,pry-1,0,Math.PI*1.12,Math.PI*1.6);c.stroke();
  // szkło: odblask + winieta
  g=c.createLinearGradient(bx,by,bx,by+bh*.55);g.addColorStop(0,"rgba(255,255,255,.26)");g.addColorStop(1,"rgba(255,255,255,0)");
  c.fillStyle=g;c.beginPath();c.moveTo(bx,by);c.lineTo(bx+bw,by);c.lineTo(bx+bw,by+bh*.18);c.quadraticCurveTo(cx,by+bh*.42,bx,by+bh*.30);c.closePath();c.fill();
  g=c.createRadialGradient(cx,by+bh*.6,bh*.4,cx,by+bh*.6,bw*.62);g.addColorStop(.72,"rgba(0,0,0,0)");g.addColorStop(1,"rgba(60,35,0,.30)");c.fillStyle=g;c.fillRect(bx,by,bw,bh);
  c.restore();
  c.font="700 10px Consolas,monospace";c.textAlign="right";c.textBaseline="alphabetic";c.fillStyle="rgba(30,20,8,.8)";c.fillText(sLabel(smAvg),bx+bw-5,by+bh-5);
}
// balistyka: sprężyna z tłumieniem (lekko podkrytyczna – miękki dojazd jak w mierniku magnetoelektrycznym)
function smAnim(t){if(window.cpuSkip&&cpuSkip(t)){requestAnimationFrame(smAnim);return}const dt=Math.min(.05,nT?(t-nT)/1000:.016);nT=t;const tg=smPos(smAvg),k=160,dmp=2*Math.sqrt(k)*.8;
  nV+=(k*(tg-nP)-dmp*nV)*dt;nP+=nV*dt;if(Math.abs(nP-nDrawn)>2e-4||!smDial){nDrawn=nP;drawNeedle()}requestAnimationFrame(smAnim)}
requestAnimationFrame(smAnim);
function sLabel(raw){if(raw==null)return "";if(raw<=130){const s=Math.round(raw/130*9);return "S"+s}return "S9+"+Math.round((raw-130)/125*60)+" dB"}
// 3.0.3 (t1039u–t1042u): wspólna balistyka S-metru (smval.js) – płynnie w requestAnimationFrame, odczyty co 100 ms
SMV.meter(r=>r.tx?0:r.sm,(a,pk)=>{smAvg=a;smPk=pk;$("sbarFill").style.width=(smPos(a)*100)+"%";$("sbarPeak").style.left=(smPos(pk)*100)+"%"});

// ---------------- Stan z serwera ----------------
// 3.0.3 (t985u): przy źródle sweep tylko FIX (CENTER wyszarzony, nic nie idzie do radia)
function isSweep(){return !!(window.RADIO&&RADIO.conf&&RADIO.conf.scope==="sweep")}
// 3.0.3: sweep S-metrem – przyciski nad widmem i okienko ustawień (sweepui.js)
window.swUI=SweepUI({host:$("specWrap"),tab:$("swTab"),send,lang:()=>P.lang});
const onStatus0=window.onStatus;
window.onStatus=s=>{onStatus0(s);swUI.update(s.sweep);const r=s.rig||{},x=r.x||{};
  setHtml($("vfob"),r.fb?vfoText("vfob",r.fb):"—.———.———");bandHL("bandSegB",r.fb);bandHL("bandSeg",r.fa||(F&&F.vfoA));

  const split=(x.ST||"").slice(-1)==="1";tgl("xST",split);$("splitInd").textContent=split?"SPLIT TX":"";window.splitMark.on=split;
  segOn("paSeg",(x.PA0||"").slice(3,4));segOn("raSeg",(x.RA0||"").slice(3,4));
  let gt=(x.GT0||"").slice(3,4);if("456".includes(gt)&&gt)gt="4";segOn("gtSeg",gt);
  segOn("fnSeg",(x.FN||"").slice(2,3));
  const on=k=>(x[k]||"").slice(-1)==="1";tgl("xNB",on("NB0"));tgl("xNR",on("NR0"));tgl("xBC",on("BC0"));tgl("xNA",on("NA0"));$("xDnr").checked=on("NR0");
  const setR=(id,v,vid)=>{if(v!=null&&!isNaN(v)&&!held(id)){$(id).value=v;if(vid)$(vid).textContent=v}};
  setR("xNL",parseInt((x.NL0||"").slice(3),10));setR("xRL",parseInt((x.RL0||"").slice(3),10));setR("xDnrL",parseInt((x.RL0||"").slice(3),10),"xDnrV");
  if(window.rfsqlUpd)rfsqlUpd(x,setR,s.autoRF); // RF GAIN / SQL radia: web/rfsql.js
  if(window.afUpd)afUpd(x,setR); // głośność radia MAIN/SUB: web/afgain.js
  {let pl=parseInt((x.PL||"").slice(2),10);if(digitalPL0())pl=1;setR("xPl",pl,"xPlV");setR("xPl2",pl,"xPl2V")}
  setR("xMg",parseInt((x.MG||"").slice(2),10),"xMgV");setR("xMg2",parseInt((x.MG||"").slice(2),10),"xMg2V");
  setR("xAo",parseInt((x.AO||"").slice(2),10),"xAoV");setR("xAo2",parseInt((x.AO||"").slice(2),10),"xAo2V");
  tgl("xEqOn",(x.PR1||"").slice(-1)==="2");tgl("atuBtn",atuOn());
  const ssm=(x.SS06||"").slice(4,5)||(F?["4","7","A"][F.fam]:"");segOn("scopeSeg",ssm==="3"?"4":ssm==="6"?"7":ssm==="9"?"A":ssm);
  coFromX(x);fmFromX(x);
  {const si=(x.SS05||"").slice(4,5)||(F?String(F.spanIdx):"");segOn("spanSeg",si==="8"&&P.crop300?"8c":P.hold&&P.holdDbl&&si!==""?holdSpanShown(si):si)}
  $("rxInfo").textContent=r.tuning?"ATU…":"";
  if(r.fb&&bandOf(r.fb))P.bandMemB[bandOf(r.fb)[0]]=r.fb;
  {const vl=s.version||"";$("ver2").textContent=vl;$("verV").textContent=vl||"—"}$("verB").textContent=s.build||"—";
  renderEqFromX(x);
};
window.splitMark={on:false};

// ---------------- Strojenie VFO z bezwładnością (przeciąganie cyfr) ----------------
{const el=$("vfo");let d=null,vel=0,raf=0,acc=0;
 const stepHz=()=>+P.step||100;
 const apply=px=>{acc+=px;const n=Math.trunc(acc/6);if(!n)return;acc-=n*6;const st=stepHz();tuneTo(stepFrom(st,n))};
 // 1.0.3: gałka nie może „zostać wciśnięta” – bez pointerup (utrata przechwytu, Alt-Tab, wyjście poza okno) sam ruch myszy nad wyświetlaczem
 // przestrajał VFO A (dryf częstotliwości bez klikania). Teraz: ruch liczy się tylko przy wciśniętym lewym przycisku, a pointercancel/blur/utrata przechwytu kończy gest.
 const halt=()=>{cancelAnimationFrame(raf);raf=0;d=null;vel=0;acc=0};
 el.addEventListener("pointerdown",e=>{if(!canTune()||(e.button||0)!==0)return;halt();d={x:e.clientX,x0:e.clientX,far:false,t:performance.now()};el.setPointerCapture(e.pointerId)});
 el.addEventListener("pointermove",e=>{if(!d)return;if(!(e.buttons&1)){halt();return}const now=performance.now(),dx=e.clientX-d.x,dt=Math.max(1,now-d.t);vel=vel*0.6+(dx/dt)*0.4;d={x:e.clientX,x0:d.x0,far:d.far||Math.abs(e.clientX-d.x0)>=5,t:now};if(d.far)apply(dx)});
 el.addEventListener("pointerup",()=>{if(!d)return;if(!d.far){halt();return} /* klik w cyfrę (vfodigit.js), nie przeciąganie */ const idle=performance.now()-d.t;d=null;let v=idle>60?0:vel*16;if(Math.abs(v)<0.4)return;const glide=()=>{v*=0.93;if(Math.abs(v)<0.4||!canTune()){raf=0;return}apply(v);raf=requestAnimationFrame(glide)};raf=requestAnimationFrame(glide)});
 el.addEventListener("pointercancel",halt);el.addEventListener("lostpointercapture",()=>{if(d)halt()});window.addEventListener("blur",halt);
 $("vfob").addEventListener("wheel",e=>{if(!canTune()||!rig||!rig.fb)return;e.preventDefault();const st=stepHz();send({cmd:"tuneB",hz:Math.round(rig.fb/st)*st+(e.deltaY<0?st:-st)})},{passive:false});}

// ---------------- Split & Pile-up helper ----------------
window.splitClick=hz=>{send({cmd:"tuneB",hz});if((X().ST||"").slice(-1)!=="1")catSet("ST1;");showToast(lx("splitOn")+" "+(hz/1e6).toFixed(4)+" MHz")};

// ---------------- Linie podziału: widmo/wodospad i panel boczny; skala interfejsu ----------------
function applyLayout(){const r=document.documentElement.style;r.setProperty("--logh",P.logH?P.logH+"px":"auto");r.setProperty("--specfr",P.specFr);r.setProperty("--sidew",P.sideW+"px");applyZoom()}
applyLayout();
{let drag=null;
 $("splitH").addEventListener("pointerdown",e=>{drag={k:"spec",y:e.clientY,v:P.specFr,h:$("specWrap").parentElement.clientHeight};e.target.setPointerCapture(e.pointerId)});
 $("sideH").addEventListener("pointerdown",e=>{drag={k:"side",x:e.clientX,v:P.sideW};e.target.setPointerCapture(e.pointerId)});
 $("splitL").addEventListener("pointerdown",e=>{drag={k:"log",y:e.clientY,v:P.logH||$("logbar").offsetHeight};e.target.setPointerCapture(e.pointerId)});
 $("splitL").addEventListener("dblclick",()=>{P.logH=0;applyLayout();save()});
 window.addEventListener("pointermove",e=>{if(!drag)return;const z=uiZoom();
   if(drag.k==="log"){P.logH=Math.round(Math.max(60,Math.min(520,drag.v-(e.clientY-drag.y)/z)));applyLayout();return}
   if(drag.k==="spec")P.specFr=Math.max(15,Math.min(85,drag.v+(e.clientY-drag.y)/z/drag.h*100));else P.sideW=Math.max(260,Math.min(900,drag.v-(e.clientX-drag.x)/z));applyLayout()});
 window.addEventListener("pointerup",()=>{if(drag){drag=null;save()}});}

// ---------------- Wykres: linia / mikro-słupki, kolor, natężenie ----------------
seg("gStyleSeg","gStyle");$("gColSel").value=P.gCol;$("gColSel").onchange=e=>{P.gCol=e.target.value;save()};
// 1.0.3: suwak „Natężenie” usunięty (bez widocznego efektu na radiu; w trybie ręcznym dublował „Zakres”)

// ---------------- Wygląd → Wyświetlanie: skala, panel boczny, dymki, przeciąganie ----------------
{const f=$("dispForm");const add=h=>{const d=document.createElement("div");d.innerHTML=h;while(d.firstChild)f.insertBefore(d.firstChild,f.firstChild)};
 add(`<label class="chk"><input type="checkbox" id="optDrag"> <span data-i="dragOpt">${lx("dragOpt")}</span></label>`);
 add(`<label class="chk"><input type="checkbox" id="optTips"> <span data-i="tipsOpt">${lx("tipsOpt")}</span></label>`);
 add(`<label><span data-i="shareOpt">${lx("shareOpt")}</span><span class="ctl"><input type="range" id="optSide" min="260" max="900" step="10" class="wide"><b class="mono" id="optSideV"></b></span></label>`);
 add(`<label><span data-i="scaleOpt">${lx("scaleOpt")}</span><span class="ctl"><input type="range" id="optScale" min="70" max="160" step="5" class="wide"><b class="mono" id="optScaleV"></b></span></label>`);
 const sync=()=>{$("optScale").value=P.uiScale;$("optScaleV").textContent=P.uiScale+"%";$("optSide").value=P.sideW;$("optSideV").textContent=P.sideW+" px";$("optTips").checked=P.tips!==false;$("optDrag").checked=!!P.drag};sync();
 $("optScale").oninput=e=>{P.uiScale=+e.target.value;applyLayout();sync();save()};$("optSide").oninput=e=>{P.sideW=+e.target.value;applyLayout();sync();save()};
 $("optTips").onchange=e=>{P.tips=e.target.checked;save()};$("optDrag").onchange=e=>{P.drag=e.target.checked;save()};
 $("setBtn").addEventListener("click",sync);}

// ---------------- Dymki z opisem (po 2 s, do wyłączenia) ----------------
const TIPS={pl:{
 vfo:"VFO-A. Kółko myszy lub przeciąganie w poziomie stroi (z bezwładnością). Krok – obok. Kliknij cyfrę: miga, a kółko i strzałki ↑ ↓ zmieniają właśnie ją (Esc = koniec).",vfob:"VFO-B. Kółko myszy stroi VFO-B. Ctrl+klik na widmie ustawia tu częstotliwość nadawania (split). Kliknij cyfrę: miga, a kółko i strzałki ↑ ↓ zmieniają właśnie ją (Esc = koniec).",
 bandSeg:"Pasma VFO-A (pamięć pasm radia). 11 m – strojenie bezpośrednie.",bandSegB:"Pasma VFO-B.",paSeg:"Przedwzmacniacz: IPO (wył.), AMP1, AMP2.",raSeg:"Tłumik wejściowy radia.",
 xSV:"Zamień VFO-A i VFO-B.",xAB:"Kopiuj VFO-A do VFO-B.",xST:"SPLIT – nadawanie na VFO-B.",fnSeg:"Strojenie pokrętłem radia: FINE (dokładne), STD, FAST (szybkie).",
 smNeedle:"S-metr (uśredniony). Pod spodem pasek z kropką najsilniejszego wychylenia. Kliknij lewą/prawą stronę tarczy, aby zmienić styl S-metra (10 stylów).",meters:"Mierniki nadawania: moc, SWR, ALC, kompresja. Liczba za paskiem i biała kreska = maksimum z ostatniej sekundy (wartości przybliżone, przeliczone ze skali miernika radia).",
 modeSeg:"Emisja. Drugie kliknięcie CW/DATA/RTTY przełącza wstęgę.",widthSel:"Szerokość filtra radia.",stepSeg:"Krok strojenia (strzałki ↑↓).",
 gtSeg:"AGC radia.",xNB:"Wygaszacz zakłóceń radia (suwak – poziom).",xNR:"DNR – redukcja szumu w radiu (suwak – poziom 1–15).",xBC:"DNF – automatyczny notch w radiu.",xNA:"NAR – wąski filtr.",
 pwr:"Moc nadajnika (W).",xMg2:"Wzmocnienie mikrofonu radia (0–100, CAT MG).",xPl2:"Poziom procesora mowy radia (0–100, CAT PL). 0 = wyłączony, powyżej 0 = włączony.",xAo2:"Poziom AMC radia (0–100, CAT AO).",xMg:"Wzmocnienie mikrofonu radia (0–100, CAT MG).",xPl:"Poziom procesora mowy radia (0–100, CAT PL). 0 = wyłączony, powyżej 0 = włączony.",xAo:"Poziom AMC radia (0–100, CAT AO).",
 scopeSeg:"Tryb widma radia: CENTER albo FIX.",spanSeg:"Szerokość widma (span).",peakSeg:"Peak Hold – utrzymanie szczytów.",avgSeg:"Uśrednianie widma.",autoSeg:"Poziomy widma: auto lub ręcznie (suwaki obok).",
 lo:"Poziom: dolna granica widma i wodospadu (szum). Przesunięcie przełącza na Ręcznie.",hi:"Zakres: górna granica widma i wodospadu (wysokość wykresu). Przesunięcie przełącza na Ręcznie.",gStyleSeg:"Wykres widma: linia albo mikro-słupki.",gColSel:"Kolor wykresu widma.",palSel:"Paleta wodospadu.",wfSeg:"Prędkość wodospadu.",
 spec:"Klik – strojenie. Ctrl+klik – split (VFO-B). Klik w znak spotu – znak do logu. Kółko – strojenie. Przytrzymaj lewy przycisk i odsuń mysz w bok – strojenie tym szybsze, im dalej.",wf:"Klik – strojenie. Ctrl+klik – split (VFO-B). Przytrzymaj lewy przycisk i odsuń mysz w bok – strojenie tym szybsze, im dalej.",splitH:"Przeciągnij, aby zmienić proporcje widma i wodospadu.",sideH:"Przeciągnij, aby zmienić szerokość panelu bocznego.",
 lgCall:"Znak korespondenta – dane (kraj, strefy, imię, QTH) pobierają się same.",ctSel:"Zawody (zwykły log albo wybrane zawody – numeracja, duplikaty, Cabrillo).",lgExp:"Eksport: plik ADIF na Pulpit; z kluczem API także do QRZ Logbook.",
 bbSave:"Zapisz ostatnie 60 s do pliku WAV (folder nagrania).",kDock:"Komunikaty głosowe (F1–F4).",
 pttDock:"PTT – nadawanie tylko przy trzymaniu (przycisk, klawisz lub pedał).",tuneBtn:"Strojenie skrzynki antenowej.",atuBtn:"Skrzynka antenowa: włącz / wyłącz.",dVol:"Głośność odbioru.",
 cwIn:"Wpisz tekst i naciśnij Enter – radio nada go swoim kluczem CW.",cwMatch:"Dopasuj moją prędkość do prędkości korespondenta.",cwAbbr:"Tłumacz skróty CW w rozmowie.",cwRaw:"WŁ (domyślnie): dekoder CW słucha dźwięku z radia przed filtrami zakładki AUDIO. WYŁ: dekoduje to, co słyszysz po filtrach (NR, NOTCH, pasmo).",cwHints:"Podpowiedzi, co nadać.",
 ft8Wf:"Wodospad audio 0–3 kHz (jak w WSJT-X). Zielony znacznik = RX (korespondent), czerwony = TX (50 Hz). Najedź, by zobaczyć dokładną częstotliwość; kliknij wolne miejsce, aby ustawić TX.",ft8CQ:"Wywołaj CQ.",ft8Auto:"Automatyczne nadawanie. Dopóki włączone, program nadaje; po 5 emisjach bez odpowiedzi wraca do CQ (ostatni wariant). Wyłączenie albo Stop TX kończy nadawanie.",ft8Halt:"Zatrzymaj nadawanie FT8.",
 cwConfBtn:"Ustawienia radia dla CW (edytowalne).",ft8ConfBtn:"Ustawienia radia dla FT8 (edytowalne).",xDnrL:"Poziom DNR radia.",swrBtn:"Trzymaj: pomiar SWR w całym paśmie (5 W, nośna FM, jedno nadawanie, 41 punktów)."},
 en:{vfo:"VFO-A. Mouse wheel or horizontal drag tunes (with inertia). Click a digit: it blinks, and the wheel and ↑ ↓ keys change just that digit (Esc = done).",vfob:"VFO-B. Wheel tunes VFO-B. Ctrl+click on the spectrum sets the TX frequency here (split). Click a digit: it blinks, and the wheel and ↑ ↓ keys change just that digit (Esc = done).",
 bandSeg:"VFO-A bands (radio band stack). 11 m tunes directly.",bandSegB:"VFO-B bands.",paSeg:"Preamp: IPO (off), AMP1, AMP2.",raSeg:"Radio attenuator.",
 xSV:"Swap VFO-A and VFO-B.",xAB:"Copy VFO-A to VFO-B.",xST:"SPLIT – transmit on VFO-B.",fnSeg:"Radio dial tuning: FINE, STD, FAST.",
 smNeedle:"S-meter (averaged). Below: bar with a peak dot. Click the left/right side of the dial to change the S-meter style (10 styles).",meters:"TX meters: power, SWR, ALC, compression. The number after the bar and the white mark = maximum of the last second (approximate, converted from the radio meter scale).",
 modeSeg:"Mode. Click CW/DATA/RTTY again to switch sideband.",widthSel:"Radio filter width.",stepSeg:"Tuning step (↑↓ keys).",
 gtSeg:"Radio AGC.",xNB:"Radio noise blanker (slider – level).",xNR:"DNR – radio noise reduction (slider – level 1–15).",xBC:"DNF – radio auto notch.",xNA:"NAR – narrow filter.",
 pwr:"TX power (W).",xMg2:"Radio microphone gain (0–100, CAT MG).",xPl2:"Radio speech processor level (0–100, CAT PL). 0 = off, above 0 = on.",xAo2:"Radio AMC level (0–100, CAT AO).",xMg:"Radio microphone gain (0–100, CAT MG).",xPl:"Radio speech processor level (0–100, CAT PL). 0 = off, above 0 = on.",xAo:"Radio AMC level (0–100, CAT AO).",
 scopeSeg:"Radio scope mode: CENTER or FIX.",spanSeg:"Scope span.",peakSeg:"Peak hold.",avgSeg:"Spectrum averaging.",autoSeg:"Scope levels: auto or manual (sliders).",
 lo:"Floor: bottom level of spectrum and waterfall (noise). Moving it switches to Manual.",hi:"Range: top level of spectrum and waterfall (graph height). Moving it switches to Manual.",gStyleSeg:"Spectrum graph: line or micro bars.",gColSel:"Spectrum graph colour.",palSel:"Waterfall palette.",wfSeg:"Waterfall speed.",
 spec:"Click – tune. Ctrl+click – split (VFO-B). Click a spot call – to the log. Wheel – tune. Hold the left button and move the mouse sideways – the farther, the faster it tunes.",wf:"Click – tune. Ctrl+click – split (VFO-B). Hold the left button and move the mouse sideways – the farther, the faster it tunes.",splitH:"Drag to change the spectrum / waterfall ratio.",sideH:"Drag to change the side panel width.",
 lgCall:"Callsign – country, zones, name, QTH are looked up automatically.",ctSel:"Contest (plain log or a contest – serials, dupes, Cabrillo).",lgExp:"Export: ADIF file on the Desktop; with an API key also to QRZ Logbook.",
 bbSave:"Save the last 60 s to a WAV file.",kDock:"Voice messages (F1–F4).",
 pttDock:"PTT – transmit only while held (button, key or pedal).",tuneBtn:"Tune the antenna tuner.",atuBtn:"Antenna tuner on/off.",dVol:"Receive volume.",
 cwIn:"Type and press Enter – the radio sends it with its CW keyer.",cwMatch:"Match my speed to the other station.",cwAbbr:"Translate CW abbreviations.",cwRaw:"ON (default): the CW decoder listens to radio audio before the AUDIO tab filters. OFF: it decodes what you hear after the filters (NR, NOTCH, band-pass).",cwHints:"Suggestions what to send.",
 ft8Wf:"Audio waterfall 0–3 kHz (WSJT-X style). Green marker = RX (the other station), red = TX (50 Hz). Hover to see the exact frequency; click a free spot to set TX.",ft8CQ:"Call CQ.",ft8Auto:"Automatic transmit. While on, the program keeps transmitting; after 5 unanswered emissions it returns to CQ (last variant). Turning it off or Stop TX ends transmitting.",ft8Halt:"Stop FT8 transmit.",
 cwConfBtn:"Radio settings for CW (editable).",ft8ConfBtn:"Radio settings for FT8 (editable).",xDnrL:"Radio DNR level.",swrBtn:"Hold: SWR across the whole band (5 W, FM carrier, one transmission, 41 points)."}};Object.assign(TIPS,window.TIPSX||{}); // 2.2.2: dymki w 7 nowych językach (i18n.js)
document.querySelectorAll("[title]").forEach(e=>{e.dataset.tip=e.title;e.removeAttribute("title")});
{let tT=0,tEl=null;const tip=$("tip");
 document.addEventListener("mouseover",e=>{if(e.target.closest&&e.target.closest("#cwChat abbr")){clearTimeout(tT);tEl=null;return} // skróty CW: osobna, szybka podpowiedź niżej
  const el=e.target.closest("[id],[data-tip]");if(el===tEl)return;tEl=el;clearTimeout(tT);tip.style.display="none";if(!el||P.tips===false)return;
   tT=setTimeout(()=>{const t=el.dataset.tip||((TIPS[P.lang]||{})[el.id]||TIPS.en[el.id]||TIPS.pl[el.id]);if(!t)return;tip.textContent=t;tip.style.display="block";const r=el.getBoundingClientRect(),z=uiZoom();
     let x=r.left*z,y=r.bottom*z+6;if(y+60>innerHeight)y=r.top*z-tip.offsetHeight-6;tip.style.left=Math.max(4,Math.min(innerWidth-tip.offsetWidth-4,x))+"px";tip.style.top=Math.max(4,y)+"px"},2000)});
 document.addEventListener("mousedown",()=>{clearTimeout(tT);tip.style.display="none"});}

// 1.0.8: podpowiedzi skrótów CW w rozmowie. Wcześniej szły przez ogólne podpowiedzi: 2 s opóźnienia,
// a dymek odbioru jest przerysowywany przy każdym zdekodowanym znaku – wskazany skrót znikał z dokumentu,
// zanim minęły 2 s (podpowiedź nie pokazywała się albo trafiała w róg ekranu); wyłączone „Podpowiedzi”
// wyłączały też słownik. Teraz: 250 ms, pozycja od kursora myszy, odporne na przerysowanie, klik/dotyk też.
{const tip=$("tip"),chat=$("cwChat");let cur=null,tm=0,mx=0,my=0;
 const txt=a=>{const w=a.textContent.trim(),x=abbr[w.toUpperCase()];return x?cwTipText(w,x,P.lang==="pl"?"pl":"en"):(a.dataset.tip||"")};
 const place=()=>{const z=uiZoom();let x=mx+12,y=my+18;const w=tip.offsetWidth*z,h=tip.offsetHeight*z;
   if(y+h+6>innerHeight)y=my-h-10;x=Math.min(innerWidth-w-4,x);tip.style.left=Math.max(4,x)/z+"px";tip.style.top=Math.max(4,y)/z+"px"};
 const show=a=>{const t=txt(a);if(!t)return;tip.textContent=t;tip.style.display="block";place()};
 const hide=()=>{cur=null;clearTimeout(tm);tip.style.display="none"};
 chat.addEventListener("mousemove",e=>{mx=e.clientX;my=e.clientY;const a=e.target.closest("abbr");if(!a){if(cur)hide();return}
   const w=a.textContent;if(cur===w){if(tip.style.display==="block")place();return}cur=w;clearTimeout(tm);tip.style.display="none";
   tm=setTimeout(()=>{const el=document.elementFromPoint(mx,my),b=el&&el.closest&&el.closest("#cwChat abbr");if(b)show(b)},250)});
 chat.addEventListener("mouseleave",hide);chat.addEventListener("scroll",()=>{if(cur)hide()});
 chat.addEventListener("click",e=>{const a=e.target.closest("abbr");if(!a)return;mx=e.clientX;my=e.clientY;cur=a.textContent;clearTimeout(tm);show(a)});}

// ---------------- Panel boczny: CW/FT8 szerszy ----------------
function sideWide(){document.body.classList.toggle("wide-side",["cw","ft8","ft4","sstv","psk31","rtty","js8","wx"].includes(P.side))}
const EMS=["cw","ft8","ft4","psk31","rtty","js8","sstv","fm","wx","winlink"];
function emUI(){const em=EMS.includes(P.side);$("sideTabs").classList.toggle("em",em);if(em){P.emLast=P.side;$("emTab").dataset.v=P.side}else if(P.emLast)$("emTab").dataset.v=P.emLast;
  $("emTab").classList.toggle("on",em)}
emUI();
$("sideTabs").addEventListener("click",()=>setTimeout(emUI,0));
$("sideTabs").addEventListener("click",()=>setTimeout(()=>{sideWide();if(P.side==="ft8"||P.side==="ft4")send({cmd:"ft8State"});if(P.side==="qmb")renderQMB();if(P.side==="fm"&&canTune())$("fmRead").click()},0));sideWide();

// ---------------- QMB: 5 banków z opisem ----------------
function renderQMB(){const q=(serverCfg&&serverCfg.qmb)||[];
  $("qmbList").innerHTML=[0,1,2,3,4].map(i=>{const s=q[i]||{};return `<div class="qmb"><b>Q${i+1}</b><input data-q="${i}" class="qd" maxlength="24" value="${esc(s.desc||"")}" placeholder="${s.f?(s.f/1e6).toFixed(3)+" MHz":"—"}"><span class="f" data-r="${i}">${s.f?(s.f/1e6).toFixed(3)+" "+(CATMD[s.md]||""):"—"}</span><button class="btn sm" data-s="${i}">STO</button></div>`}).join("")}
$("qmbList").addEventListener("click",e=>{const t=e.target;if(t.dataset.s!=null){send({cmd:"qmbStore",n:+t.dataset.s+1,desc:$("qmbList").querySelector(`[data-q="${t.dataset.s}"]`).value});setTimeout(()=>send({cmd:"getConfig"}),300)}
  else if(t.dataset.r!=null)send({cmd:"qmbRecall",n:+t.dataset.r+1})});
$("qmbList").addEventListener("change",e=>{const t=e.target;if(t.dataset.q!=null)send({cmd:"qmbDesc",n:+t.dataset.q+1,desc:t.value})});

// ---------------- Dane korespondenta (cty.dat / QRZ / HamQTH / log) ----------------
function grid2ll(g){g=(g||"").toUpperCase();if(!/^[A-R]{2}\d{2}([A-X]{2})?/.test(g))return null;let lon=(g.charCodeAt(0)-65)*20-180+(+g[2])*2,lat=(g.charCodeAt(1)-65)*10-90+(+g[3]);
  if(g.length>=6){lon+=(g.charCodeAt(4)-65)/12+1/24;lat+=(g.charCodeAt(5)-65)/24+1/48}else{lon+=1;lat+=0.5}return [lat,lon]}
function distBrg(g1,g2){const a=grid2ll(g1),b=grid2ll(g2);if(!a||!b)return null;const r=Math.PI/180,[l1,o1]=a,[l2,o2]=b;
  const d=Math.acos(Math.min(1,Math.sin(l1*r)*Math.sin(l2*r)+Math.cos(l1*r)*Math.cos(l2*r)*Math.cos((o2-o1)*r)))*6371;
  const y=Math.sin((o2-o1)*r)*Math.cos(l2*r),x=Math.cos(l1*r)*Math.sin(l2*r)-Math.sin(l1*r)*Math.cos(l2*r)*Math.cos((o2-o1)*r);return [Math.round(d),Math.round((Math.atan2(y,x)/r+360)%360)]}
let lkCur=null,lkT=0;
window.v1Lookup=c=>{c=(c||"").trim().toUpperCase();clearTimeout(lkT);if(!lkCur||lkCur.call!==c)lkPut(lkReset(lkSt()));if(c.length<3){lkCur=null;$("lkInfo").innerHTML="";return}lkT=setTimeout(()=>{send({cmd:"lookup",value:c});send({cmd:"dupe",value:c})},350)};
const lkSt=()=>({name:$("lgName").value,qth:$("lgQth").value,nameAuto:$("lgName").dataset.auto==="1",qthAuto:$("lgQth").dataset.auto==="1"});
const lkPut=s=>{$("lgName").value=s.name;$("lgQth").value=s.qth;$("lgName").dataset.auto=s.nameAuto?"1":"";$("lgQth").dataset.auto=s.qthAuto?"1":""};
$("lgName").addEventListener("input",()=>{$("lgName").dataset.auto=""});$("lgQth").addEventListener("input",()=>{$("lgQth").dataset.auto=""});
$("lgCall").addEventListener("input",e=>{lkPut(lkReset(lkSt()));v1Lookup(e.target.value)});
function renderLk(i){if(!i||!i.call||i.call!==($("lgCall").value||"").trim().toUpperCase())return;lkCur=i;lkPut(lkAutofill(i,i.call,lkSt()));
  const dir=lkDir(i.grid&&myGrid()?distBrg(myGrid(),i.grid):null,i.near,lx("km"),i.country);
  const parts=[i.country?`<b>${esc(i.country)}</b>`:"",i.cq?"CQ "+i.cq:"",i.itu?"ITU "+i.itu:"",i.name?esc(i.name):"",i.qth?esc(i.qth):"",i.grid?esc(i.grid):"",dir?`<span title="${esc(dir.tip)}">${esc(dir.t)}</span>`:"",
    i.qsos?`<span class="d">${i.qsos} ${lx("qsoN")}${i.bands?" ("+esc(i.bands)+")":""}</span>`:"",i.source&&i.source!=="cty"?`<span class="d">${esc(i.source)}</span>`:""].filter(Boolean);
  $("lkInfo").innerHTML=parts.join(" · ")||`<span class="d">${lx("lkNone")}</span>`}
window.v1LkFields=call=>{const i=lkCur&&lkCur.call===call?lkCur:{};const nm=($("lgName").value||"").trim();return {name:nm||i.name||"",qth:($("lgQth").value||"").trim()||i.qth||"",grid:i.grid||"",country:i.country||"",cqz:i.cq||0,ituz:i.itu||0}};


// ---------------- Zawody ----------------
let contests=[],ctCur={};
window.v1Contest=()=>(ctCur&&ctCur.id)||"";
// 1.1.0: nazwy i wymiany zawodów po angielsku w wersji ENG (serwer podaje po polsku)
const CT_EN={"":"Plain log (no contest)",PGA:"PGA Test (PZK) – Polish national contest",SPK:"Polish Club Stations Championship SP/K",SP9TEST:"National contest – serial + county (generic)"};
const CT_W=[[/strefa CQ/g,"CQ zone"],[/strefa ITU/g,"ITU zone"],[/stan\/prowincja\/kraj/g,"state/province/country"],[/stan\/prowincja/g,"state/province"],[/moc \(np\. 100\)/g,"power (e.g. 100)"],
  [/województwo \(1 litera, np\. K\)/g,"voivodeship (1 letter, e.g. K)"],[/województwo SP/g,"SP voivodeship"],[/województwo/g,"voivodeship"],[/rok licencji \(2 cyfry\)/g,"licence year (2 digits)"],[/rok licencji/g,"licence year"],
  [/obwód/g,"oblast"],[/kraj/g,"country"],[/okręg/g,"district"],[/kod powiatu \(3 litery\)/g,"county code (3 letters)"],[/kod powiatu/g,"county code"],[/powiat/g,"county"],[/numer/g,"serial"],[/megye HA/g,"HA county"],[/stan /g,"state "]];
const ctName=c=>P.lang==="pl"?c.name:(CT_EN[c.id]||c.name),ctTr=t=>{if(P.lang==="pl"||!t)return t;for(const [a,b] of CT_W)t=t.replace(a,b);return t};
function renderContests(){const s=$("ctSel");s.innerHTML=contests.map(c=>`<option value="${esc(c.id)}">${esc(ctName(c))}</option>`).join("");s.value=ctCur.id||(contests[0]&&contests[0].id)||"";
  const c=contests.find(x=>x.id===s.value);s.dataset.tip=c?`${ctName(c)} — ${P.lang==="pl"?"wysyłam":"send"}: ${ctTr(c.exch)||"RST"} · ${P.lang==="pl"?"odbieram":"receive"}: ${ctTr(c.recv)||"RST"}`:""}
$("ctSel").onchange=e=>{send({cmd:"contestSet",value:e.target.value,exch:""});ctCur={id:e.target.value};renderContests()};
$("cabBtn").onclick=()=>askText(lx("cabCat"),P.cabCat||"",c=>{if(c==null)return;P.cabCat=c;save();send({cmd:"contestSet",value:$("ctSel").value,exch:"",cat:c});setTimeout(()=>send({cmd:"cabrillo",cab:""}),200)});

// ---------------- Mini-log pod polem znaku (ostatnie QSO) ----------------
let lmN=40,lmHtml="";
function renderMiniLog(){const el=$("logMini"),l=(typeof logList!=="undefined"?logList:[]).slice(0,P.logMid?lmN:3); // „pola logu na środku” (logmid.js): lista na całą wysokość paska, przewijana, sama godzina
  const h=l.map(q=>{const d=new Date(q.t);return `<span title="${P.logMid?fmtDHM(d)+" ":""}UTC">${P.logMid?fmtDHM(d).split(" ").slice(1).join(" "):fmtDHM(d)}</span><b>${esc(q.call)}</b><span>${(q.f/1e6).toFixed(3)}</span><span>${esc(q.mode)}</span><span>${esc(q.rsts)}/${esc(q.rstr)}</span><span>${esc(q.exs||"")}/${esc(q.exr||"")}</span><span>${esc([q.name,q.qth,q.country].filter(Boolean).join(" · "))}</span>`}).join("");if(h!==lmHtml)el.innerHTML=lmHtml=h}
// przewijanie kółkiem: kolejne łączności dochodzą przy dole listy, od góry lista znów krótka (log bywa na kilkanaście tysięcy wpisów)
$("logMini").addEventListener("scroll",e=>{const el=e.target;if(el.scrollTop===0)lmN=40;else if(el.scrollTop+el.clientHeight>el.scrollHeight-100&&lmN<logList.length){lmN+=100;renderMiniLog()}});
setInterval(renderMiniLog,1500);

// Czarna skrzynka: web/blackbox.js

// ---------------- Moduły CW / FT8: włączanie (ustawienia radia wg „conf”, powrót po wyłączeniu) ----------------
function setActive(a){v1.active=a||"";if(serverCfg){serverCfg.modes=serverCfg.modes||{};serverCfg.modes.active=v1.active}
  tgl("cwOn",v1.active==="cw");window.ftTitle&&ftTitle();if($("fmOn")){tgl("fmOn",v1.active==="fm");$("fmOn").textContent=lx(v1.active==="fm"?"modOff":"modOn")}$("cwOn").textContent=lx(v1.active==="cw"?"modOff":"modOn");
  const mc=$("modeChip");mc.style.display=v1.active?"":"none";mc.textContent=v1.active.toUpperCase();mc.className="chip ok";
  const dig=digitalPL0();
  for(const id of ["xPl","xPl2"]){const el=$(id);if(el){el.disabled=dig;if(dig)el.value=1}}
  if(dig){if($("xPlV"))$("xPlV").textContent="1";if($("xPl2V"))$("xPl2V").textContent="1"}}
$("cwOn").onclick=()=>{if(!canTune()){showToast(L().cat_needed,true);return}send({cmd:v1.active==="cw"?"modeExit":"modeEnter",value:"cw"})};
$("ft8On").onclick=()=>{if(!canTune()){showToast(L().cat_needed,true);return}send({cmd:v1.active===ftMode?"modeExit":"modeEnter",value:ftMode})}; // 3.2.0: FT8 albo FT4 (ft4tab.js)
if($("packLogs"))$("packLogs").onclick=()=>send({cmd:"packLogs"});
function coSend(){const f=Math.max(10,Math.min(3200,Math.round((+$("coF").value||1000)/10)*10));$("coFV").textContent=f+" Hz";catSet("CO01"+String(f).padStart(4,"0")+";")}
if($("coOn")){$("coOn").onchange=e=>{catSet("CO0000"+(e.target.checked?"01":"00")+";");if(e.target.checked)coSend()};$("coF").addEventListener("input",()=>$("coFV").textContent=$("coF").value+" Hz");$("coF").addEventListener("change",coSend)}
function coFromX(x){if(!$("coOn")||!x)return;if(x.CO00&&document.activeElement!==$("coOn"))$("coOn").checked=x.CO00.slice(-1)==="1";
  if(x.CO01&&document.activeElement!==$("coF")){const f=+x.CO01.slice(4);if(f>=10){$("coF").value=f;$("coFV").textContent=f+" Hz"}}}
document.querySelectorAll("[data-url]").forEach(b=>b.onclick=()=>send({cmd:"openUrl",value:b.dataset.url}));
function fillSec(c){if(c&&c.diagPath&&$("diagPathInfo"))$("diagPathInfo").textContent=c.diagPath;if(!c||!c.remote)return;const r=c.remote,n=c.net||{};
  if(document.activeElement!==$("secProxy"))$("secProxy").value=(r.trustedProxies||[]).join(", ");
  if(document.activeElement!==$("secDays"))$("secDays").value=r.sessionDays||30;
  $("secMode").value=r.mode||"";if(document.activeElement!==$("secUrl"))$("secUrl").value=r.serverUrl||"";$("secOff").checked=!!n.offline;
  $("secServers").innerHTML=esc(lx("secSrvL"))+"<br>"+(n.servers||[]).map(s=>esc(s.host)+" — "+esc(s.what)).join("<br>")}
$("secApply").onclick=()=>send({cmd:"secCfg",sec:{trustedProxies:$("secProxy").value,sessionDays:+$("secDays").value||30,offline:$("secOff").checked,mode:$("secMode").value,serverUrl:$("secUrl").value.trim()}});
if($("openLogs"))$("openLogs").onclick=()=>send({cmd:"openLogs"});
if($("openDiag"))$("openDiag").onclick=()=>send({cmd:"openDiag"});
$("cwConfBtn").onclick=()=>openConf("cw");$("ft8ConfBtn").onclick=()=>openConf("ft8");

// ---------------- CW: czat ----------------
let abbr={},cwLive=null,cwLastRx=0,cwTxUntil=0,cwDx="",cwRxWpm=0,cwProf={},cwLastTurn=null,cwFocus=null,cwFill=false;
fetch("/api/cw-abbr").then(r=>r.json()).then(a=>{for(const x of a||[])abbr[String(x.abbr).toUpperCase()]=x}).catch(()=>{});
const CALLRE=/\b([A-Z0-9]{1,3}[0-9][A-Z0-9]{0,3}[A-Z](?:\/[A-Z0-9]+)?)\b/g;
function cwFmt(t){return cwMark(t,abbr,P.lang==="pl"?"pl":"en",myCall(),P.cwAbbrOn)} // 1.0.8: cwtip.js
function cwBubble(cls,text,meta){const d=document.createElement("div");d.className="cwmsg "+cls;d.innerHTML=cwFmt(text)+(meta?`<small>${esc(meta)}</small>`:"");d._t=text;$("cwChat").appendChild(d);
  d._e=cwEntry(/\btx\b/.test(cls)?"tx":"rx",text,{wpm:+$("cwWpm").value||0});
  const ch=$("cwChat");while(ch.children.length>200)ch.firstChild.remove();chatEnd(ch);return d}
function cwRx(m){
  if(m.wpm>0)cwRxWpm=Math.round(m.wpm);$("cwInfo").textContent=(cwRxWpm?cwRxWpm+" WPM":"")+(m.tone?" · "+m.tone+" Hz":"");
  if(!m.text||Date.now()<cwTxUntil||(!cwLive&&!/\S/.test(m.text)))return;
  // 3.2.0: jedna wypowiedź = jedno okienko (cwturns.js): przerwa wg tempa, K/KN/BK na końcu, inny ton/tempo, „X DE Y” innej stacji
  const now=Date.now(),tone=m.tone||0,ev={now,wpm:cwRxWpm,tone,text:m.text};
  if(!cwLive||cwNewTurn({t:cwLive._t,wpm:cwLive._wpm,tone:cwLive._tone,last:cwLive._last},ev))cwTurnNew(tone);
  cwLastRx=now;if(/\S/.test(m.text))cwLive._last=now;cwLive._t+=m.text;
  if(cwRxWpm)cwLive._wpm=cwRxWpm;if(tone&&(!cwLive._tone||Math.abs(tone-cwLive._tone)<50))cwLive._tone=tone;
  const at=cwSplitAt(cwLive._t,myCall());
  if(at>0){const tail=cwLive._t.slice(at);cwLive._t=cwLive._t.slice(0,at);cwTurnUpd(cwLive);cwTurnNew(tone);cwLive._t=tail;cwLive._last=now}
  cwTurnUpd(cwLive);chatEnd($("cwChat"));
  // tempo nadawania: jak korespondent (jego zapamiętane tempo), nie jak dowolna stacja na częstotliwości
  const pw=cwPartner(),fw=cwLive._w&&cwLive._w.from,tw=pw&&cwProf[pw]&&cwProf[pw].wpm?Math.round(cwProf[pw].wpm):(!pw||fw===pw?cwRxWpm:0);
  if(P.cwMatchOn!==false&&tw>=8&&tw<=40&&Math.abs(tw-+$("cwWpm").value)>=2){$("cwWpm").value=tw;$("cwWpmV").textContent=tw}
  if(fw&&fw!==myCall()&&(!pw||fw===pw))cwDx=fw;
  cwHintsRender(cwLive._t);cwQsoSoon()}
// nowe okienko odbioru; poprzednie kończy się (profil nadawcy: ton i tempo)
function cwTurnNew(tone){cwTurnEnd();cwLive=cwBubble("rx live","",fmtHM(new Date())+" UTC");cwLive._prev=cwLastTurn;cwLive._wpm=cwRxWpm;cwLive._tone=tone||0;cwLive._last=Date.now()}
function cwTurnEnd(){if(!cwLive)return;cwLive.classList.remove("live");const w=cwLive._w;
  if(w&&w.from){if(!w.guess)cwProfAdd(cwProf,w.from,cwLive._tone,cwLive._wpm);cwLastTurn={k:"rx",from:w.from,to:w.to}}cwLive=null}
// kto nadaje w okienku: z treści („X DE Y”, CQ), a bez tego – zgadywany (naprzemienność + profil tonu/tempa)
function cwTurnUpd(b){const my=myCall()||"";b._t=cwApart(b._t,cwPartner(),my);const txt=cwFixUpd(b,my);let w=cwWho(b._f,my);const pv=b._prev;
  if(!w.from){const g=cwGuess(cwProf,pv,cwPartner(),{tone:b._tone,wpm:b._wpm},my);if(g)w={from:g,to:"",guess:true}}
  if(w.from&&!w.to&&pv)w.to=pv.k==="tx"?my:(pv.from&&pv.from!==w.from?pv.from:"");
  b._w=w;if(b._e){b._e.t=b._t;b._e.fr=w.from||"";b._e.to=w.to||"";b._e.g=!!w.guess;cwChatSave()}
  if(w.from)b.style.setProperty("--h",cwHue(w.from));
  b.classList.toggle("dx",!!w.from&&w.from===cwPartner());b.classList.toggle("tome",!!my&&w.to===my);
  b.innerHTML=cwWhoHtml(w)+txt+cwSpotHtml(b)+`<small>${fmtHM(new Date())} UTC${b._wpm?" · "+b._wpm+" WPM":""}${b._tone?" · "+b._tone+" Hz":""}</small>`}
function cwWhoHtml(w){const l=cwWhoLabel(w);return l?`<div class="cwwho" style="--h:${cwHue(w.from)}">${esc(l)}</div>`:""}
function cwHintsRender(t){if(P.cwHintsOn===false){$("cwHint").innerHTML="";return}const me=myCall()||"",dx=cwDx||"";const h=[];
  t=t||"";if(/CQ/.test(t)&&dx)h.push(`${dx} DE ${me} K`);
  if(dx&&t.includes(me))h.push(`${dx} DE ${me} TNX 5NN 5NN BK`,`R TNX 5NN ${serverCfg&&serverCfg.station&&serverCfg.station.name?"OP "+serverCfg.station.name.toUpperCase()+" ":""}QTH ${myGrid()||"?"} BK`);
  if(/73|TU|SK/.test(t)&&dx)h.push(`TU 73 ${dx} DE ${me} SK`);
  $("cwHint").innerHTML=h.slice(0,3).map(x=>`<button class="btn sm" data-h="${esc(x)}">${esc(x)}</button>`).join("")+(dx?`<button class="btn sm warn" data-log="${esc(dx)}">LOG ${esc(dx)}</button>`:"")}
// 1.0.9: konsola CW wzorowana na przepływie pracy konsoli CW (własna implementacja):
// partner QSO (DX CALL – kliknięcie znaku), wyjaśnienie + propozycja odpowiedzi, tryby AUTO/RĘCZNIE/MAKRA,
// szybki log, Koniec QSO (separator), eksport rozmowy do .txt, historia w %APPDATA%\sTRXdr.
// Propozycja NIGDY nie jest nadawana sama – tylko NADAJ / Enter (ta sama ścieżka TX z limitami i ochroną SWR).
let cwQsT=0,cwQAuto="",cwQLog={call:"",rr:"",name:""},cwEs=[],cwSaveT=0,cwChatLoaded=false;
const cwMode=()=>P.cwMode||"auto";
function cwPartner(){return ($("cwDxCall").value||"").trim().toUpperCase()}
function cwChatSave(){clearTimeout(cwSaveT);cwSaveT=setTimeout(()=>send({cmd:"cwChatSave",chat:cwEs.map(e=>({k:e.k,t:e.t||"",ts:e.ts,f:e.f||0,dx:e.dx||"",wpm:e.wpm||0,fr:e.fr||"",to:e.to||"",g:!!e.g}))}),1500)}
function cwEntry(k,t,extra){const e=Object.assign({k,t:t||"",ts:Date.now(),f:Math.round(curVfo()||0)},extra||{});cwEs.push(e);if(cwEs.length>3000)cwEs.shift();cwChatSave();return e}
function cwSepEl(e){const d=document.createElement("div");d.className="cwsep";d._e=e;d.textContent=cwSepText(e,P.lang==="pl"?"pl":"en");$("cwChat").appendChild(d);return d}
function cwQsoTexts(){const ms=[...document.querySelectorAll("#cwChat .cwmsg,#cwChat .cwsep")];let rx=[],tx=[],last="",seenTx=false;
  const pt=cwPartner(),fi=cwFocus?ms.indexOf(cwFocus):-1;
  // 3.2.0: okienka innych stacji (nie do partnera i nie od niego) nie mieszają się z rozmową z partnerem
  const other=m=>{const w=m._w||(m._e&&m._e.fr?{from:m._e.fr,to:m._e.to,guess:m._e.g}:null);return !!(pt&&w&&w.from&&!w.guess&&w.from!==pt&&w.to!==pt)};
  if(fi>=0){for(let i=fi;i<ms.length;i++){const m=ms[i];if(m.classList.contains("tx")){tx.push(m._t||"");last=m._t||"";rx=[]}else if(m.classList.contains("rx")&&(i===fi||!other(m)))rx.push(m._t||"")}
    return {rx:rx.slice(-3).join(" "),tx:tx.join("  "),last}}
  for(let i=ms.length-1;i>=0;i--){const m=ms[i];if(m.classList.contains("cwsep"))break;
    if(m.classList.contains("tx")){seenTx=true;tx.unshift(m._t||"");if(!last)last=m._t||"";continue}
    if(!seenTx&&rx.length<3&&!other(m))rx.unshift(m._t||"")}
  return {rx:rx.join(" "),tx:tx.join("  "),last}}
function cwQsoRender(){const box=$("cwQso");if(P.cwHintsOn===false||cwMode()==="macro"){box.style.display="none";return}
  const {rx,tx,last}=cwQsoTexts(),st=(serverCfg&&serverCfg.station)||{},lang=P.lang==="pl"?"pl":"en",partner=cwPartner();
  const r=cwAnalyze(rx,{my:myCall()||"",name:st.name||"",qth:st.qth||"",rig:st.rig||"",ant:st.ant||"",pwr:st.pwr||"",wx:typeof wxUse==="function"?wxUse(st,window.wxNow):"",dict:abbr,lang,sent:tx,lastSent:last,partner});
  if(!r.explain&&!r.reply){box.style.display="none";return}box.style.display="";
  $("cwQx").innerHTML=r.parts.map(p=>p.c?`<b class="q-${p.c}">${esc(p.t)}</b>`:esc(p.t)).join("");
  const lastRx=rx.split(/\s+/).slice(-14).join(" ");$("cwQg").textContent=lastRx?lx("cwGl")+" "+cwGloss(lastRx,abbr,lang):"";
  $("cwQr").textContent=r.reply||"—";$("cwQUse").disabled=!r.reply;
  const nd=r.need.map(x=>lx(x==="name"?"cwNeedName":"cwNeedQth"));$("cwQNeed").innerHTML=nd.length?`<a href="#" id="cwQSet">${esc(lx("cwNeed").replace("{x}",nd.join(" / ")))}</a>`:(!partner&&r.dx?esc(lx("cwPickDx")):"");
  // AUTO: propozycja trafia do pola nadawania (tylko gdy puste albo z poprzednią propozycją) – nadaje dopiero NADAJ
  const ci=$("cwIn");if(cwMode()==="auto"&&r.reply&&(ci.value===""||ci.value===cwQAuto)){ci.value=r.reply;cwQAuto=r.reply}
  // 3.2.0: kliknięty znak – wiadomość dla tej stacji od razu w polu (nadaje dopiero NADAJ / Enter)
  if(cwFill){cwFill=false;const rp=r.reply||(partner?`${partner} DE ${myCall()||"?"} ${myCall()||"?"} K`:"");if(rp&&cwMode()!=="macro"){ci.value=rp;cwQAuto=rp;ci.focus()}}
  // szybki log: edytowalne podpowiedzi (nie nadpisujemy wpisanych ręcznie)
  const set=(id,k,v)=>{const el=$(id);if(v&&(el.value===""||el.value===cwQLog[k]||(k==="rr"&&/^(59|599)$/.test(el.value)))){el.value=v;cwQLog[k]=v;el.dispatchEvent(new Event("input"));return true}return false};
  const dx=partner||r.dx;if(set("cqCall","call",dx)){v1Lookup(dx)}set("cqRr","rr",r.rst);set("cqName","name",r.name);
  if(r.name&&!$("cwDxName").value)$("cwDxName").value=r.name}
function cwQsoSoon(){clearTimeout(cwQsT);cwQsT=setTimeout(cwQsoRender,300)}
$("cwQUse").onclick=()=>{const t=$("cwQr").textContent;if(t&&t!=="—"){$("cwIn").value=t;cwQAuto=t;$("cwIn").focus()}};
$("cwQNeed").addEventListener("click",e=>{if(e.target.id==="cwQSet"){e.preventDefault();$("setBtn").click();setTimeout(()=>{const b=document.querySelector('#setTabs button[data-v="st"]');b&&b.click()},100)}});
$("cwIn").addEventListener("input",()=>{cwQAuto=""});
// tryb
function cwModeUpd(){segOn("cwModeSeg",cwMode());document.body.classList.toggle("cw-macro",cwMode()==="macro");cwQsoRender()}
$("cwModeSeg").addEventListener("click",e=>{const b=e.target.closest("button");if(!b)return;P.cwMode=b.dataset.v;save();if(P.cwMode!=="auto"&&$("cwIn").value===cwQAuto){$("cwIn").value="";cwQAuto=""}cwModeUpd()});
// partner: DX CALL / DX NAME
function cwSetPartner(c){if(c!==cwPartner()){for(const [id,k] of [["cqName","name"],["cqRr","rr"]])if($(id).value&&$(id).value===cwQLog[k]){$(id).value="";$(id).dispatchEvent(new Event("input"))}}
  $("cwDxCall").value=c||"";$("cwDxName").value="";cwDx=c||"";cwQLog={call:"",rr:"",name:""};$("cwDxCall").classList.toggle("on",!!c);
  if(c){$("cqCall").value=c;cwQLog.call=c;$("cqCall").dispatchEvent(new Event("input"));v1Lookup(c)}cwQsoSoon()}
$("cwDxCall").addEventListener("input",e=>{e.target.value=e.target.value.toUpperCase();cwDx=e.target.value.trim();e.target.classList.toggle("on",!!cwDx);cwQsoSoon()});
$("cwDxName").addEventListener("input",e=>{e.target.value=e.target.value.toUpperCase();if(!$("cqName").value||$("cqName").value===cwQLog.name){$("cqName").value=e.target.value;cwQLog.name=e.target.value;$("cqName").dispatchEvent(new Event("input"))}});
$("cwQrz").onclick=()=>{const c=cwPartner()||($("cqCall").value||"").trim().toUpperCase();if(!c)return;$("lgCall").value=c;v1Lookup(c);
  setTimeout(()=>{if(lkCur&&lkCur.call===c&&lkCur.name&&!$("cwDxName").value){$("cwDxName").value=String(lkCur.name).split(" ")[0].toUpperCase();$("cwDxName").dispatchEvent(new Event("input"))}},1500)};
// szybki log ↔ pasek logu (te same dane, dwa miejsca)
for(const [a,b] of [["cqCall","lgCall"],["cqName","lgName"],["cqRr","lgRr"],["cqRs","lgRs"]]){
  $(a).addEventListener("input",()=>{$(b).value=$(a).value.toUpperCase();if(a==="cqCall"){dupeCheck();v1Lookup($(b).value)}});
  $(b).addEventListener("input",()=>{$(a).value=$(b).value})}
setInterval(()=>{if(!paneVis("cw"))return;const f=curVfo();$("cqMhz").textContent=f?(f/1e6).toFixed(4)+" MHz":"—";$("cqUtc").textContent=fmtHM(new Date())+" UTC"},1000);
$("cqSave").onclick=()=>{$("lgCall").value=$("cqCall").value.toUpperCase();$("lgName").value=$("cqName").value;$("lgRr").value=$("cqRr").value||"599";$("lgRs").value=$("cqRs").value||"599";$("lgAdd").click();cwLogClear()};
function cwLogClear(){for(const id of ["cqCall","cqName","cqRr"])$(id).value="";$("cqRs").value="599";cwQLog={call:"",rr:"",name:""}}
$("cqNew").onclick=()=>{cwLogClear();$("lgCall").value="";$("lgName").value="";$("lgQth").value="";dupeCheck()};
// Koniec QSO: separator, zapis do logu (pytanie, pola wypełnione), czyszczenie partnera
$("cwEnd").onclick=async()=>{const dx=cwPartner()||($("cqCall").value||"").trim().toUpperCase();cwTurnEnd();cwFocus=null;cwLastTurn=null;
  const e=cwEntry("sep","",{dx});cwSepEl(e);chatEnd($("cwChat"));
  if(dx&&$("cqCall").value&&await confirmBox(lx("cwSaveT"),lx("cwSaveD").replace("{c}",dx)))$("cqSave").click();
  cwSetPartner("");cwLogClear();if($("cwIn").value===cwQAuto)$("cwIn").value="";cwQAuto="";cwQsoRender()};
// eksport rozmowy (.txt UTF-8, okno zapisu z domyślną nazwą na Pulpicie)
$("cwExp").onclick=async()=>{const txt=cwExportText(cwEs,myCall(),P.lang==="pl"?"pl":"en"),name=cwExportName(Date.now());
  try{if(window.showSaveFilePicker){const h=await showSaveFilePicker({suggestedName:name,startIn:"desktop",types:[{description:"Text",accept:{"text/plain":[".txt"]}}]});
      const w=await h.createWritable();await w.write(new Blob([txt],{type:"text/plain;charset=utf-8"}));await w.close();showToast(lx("cwExpOk")+" "+h.name);return}}
  catch(err){if(err&&err.name==="AbortError")return}
  const a=document.createElement("a");a.href=URL.createObjectURL(new Blob([txt],{type:"text/plain;charset=utf-8"}));a.download=name;a.click();setTimeout(()=>URL.revokeObjectURL(a.href),5000)};
$("cwClrChat").onclick=async()=>{if(!cwEs.length&&!$("cwChat").children.length)return;if(!await confirmBox(lx("cwClrT"),lx("cwClrD")))return;
  cwEs=[];$("cwChat").innerHTML="";cwLive=null;cwFocus=null;cwLastTurn=null;send({cmd:"cwChatSave",chat:[]});cwQsoRender()};
// WZNÓW: tekst przerwany STOP TX wraca do pola (nie nadaje sam)
$("cwContB").onclick=()=>{const m=[...document.querySelectorAll("#cwChat .cwmsg.tx.err")].pop()||[...document.querySelectorAll("#cwChat .cwmsg.tx")].pop();if(m&&m._t){$("cwIn").value=m._t;cwQAuto="";$("cwIn").focus()}};
// historia z %APPDATA%\sTRXdr
function cwChatRestore(es){if(cwChatLoaded)return;cwChatLoaded=true;if(!es||!es.length)return;const ch=$("cwChat"),keep=[...ch.children];ch.innerHTML="";cwEs=es.concat(cwEs);
  for(const e of es){if(e.k==="sep"){cwSepEl(e);continue}const d=document.createElement("div");d.className="cwmsg "+(e.k==="tx"?"tx":"rx");
    if(e.fr)d._w={from:e.fr,to:e.to||"",guess:!!e.g};if(e.fr)d.style.setProperty("--h",cwHue(e.fr));d.innerHTML=(e.fr?cwWhoHtml(d._w):"")+cwFmt(e.t||"")+`<small>${esc(cwUtcS(e.ts))}${e.f?" · "+(e.f/1e6).toFixed(4)+" MHz":""}</small>`;d._t=e.t;d._e=e;ch.appendChild(d)}
  for(const k of keep)ch.appendChild(k);chatEnd(ch,true)}
function cwUtcS(ts){const d=new Date(ts);return d.toISOString().slice(0,10)+" "+fmtHM(d)+" UTC"}
$("cwHint").addEventListener("click",e=>{const b=e.target.closest("button");if(!b)return;if(b.dataset.h){$("cwIn").value=b.dataset.h;$("cwIn").focus()}
  else if(b.dataset.log){$("lgCall").value=b.dataset.log;$("lgRs").value="599";$("lgRr").value="599";dupeCheck();v1Lookup(b.dataset.log);$("lgAdd").click();cwDx=""}});
$("cwChat").addEventListener("click",e=>{const c=e.target.closest(".call");if(c){const b=c.closest(".cwmsg");cwSetPartner(c.dataset.c);$("lgCall").value=c.dataset.c;dupeCheck();cwHintsRender(cwLive&&cwLive._t);
  cwFocus=b&&b.classList.contains("rx")?b:null;cwFill=true;for(const m of document.querySelectorAll("#cwChat .cwmsg.rx"))m.classList.toggle("dx",!!m._w&&m._w.from===c.dataset.c);cwQsoRender()}});
function cwEstMs(t,wpm){wpm=wpm||22;let u=0;for(const ch of t)u+=ch===" "?7:12;return Math.ceil(u*1200/wpm)+2000}
function cwShowTx(t){cwTurnEnd();cwFocus=null;const wpm=+$("cwWpm").value||22;const tw=cwWho(t,myCall()||"");cwLastTurn={k:"tx",from:myCall()||"",to:tw.to&&tw.to!=="CQ"?tw.to:(cwPartner()||cwDx)};
  const b=cwBubble("tx pending",t,new Date().toISOString().slice(11,16)+" UTC · "+wpm+" WPM");cwPending=b;
  cwTxUntil=Math.max(cwTxUntil||0,Date.now()+cwEstMs(t,wpm))}
function cwSend(t){t=(t||"").toUpperCase().replace(/\{MY\}/g,myCall()).replace(/\{CALL\}/g,cwDx||($("lgCall").value||"").toUpperCase()).replace(/\{RST\}/g,"5NN").replace(/\{GRID\}/g,myGrid()).trim();
  if(!t)return;if(v1.active!=="cw"){showToast(lx("needCw"),true);return}
  t=t.replace(/[ĄĆĘŁŃÓŚŹŻ]/g,c=>"ACELNOSZZ"["ĄĆĘŁŃÓŚŹŻ".indexOf(c)]);
  cwShowTx(t);cwQ.push(t);if(!cwQBusy)cwNext()}
let cwQ=[],cwQBusy=false,cwQT=0,cwPending=null;
function cwNext(){clearTimeout(cwQT);const t=cwQ.shift();if(!t){cwQBusy=false;return}cwQBusy=true;send({cmd:"cwSend",text:t,n:+$("cwWpm").value});cwQT=setTimeout(()=>{cwQBusy=false;cwQ=[]},180000)}
function cwQDone(ms){if(!cwQBusy)return;clearTimeout(cwQT);cwQT=setTimeout(cwNext,(ms||0)+300)}
function cwQStop(){cwQ=[];cwQBusy=false;clearTimeout(cwQT);if(cwPending){cwPending.classList.add("err");cwPending.classList.remove("pending")}}
$("cwIn").addEventListener("keydown",e=>{if(e.key==="Enter"){e.preventDefault();cwSend($("cwIn").value);$("cwIn").value=""}else if(e.key==="Escape"){cwQStop();send({cmd:"cwStop"})}});
$("cwSendB").onclick=()=>{cwSend($("cwIn").value);$("cwIn").value=""};$("cwStopB").onclick=()=>{cwQStop();send({cmd:"cwStop"})};
$("cwWpm").oninput=e=>{$("cwWpmV").textContent=e.target.value};$("cwWpm").onchange=e=>send({cmd:"cwCfg",cw:{WPM:+e.target.value}});
$("cwLeadIn").onchange=()=>{let n=+$("cwLeadIn").value;if(Number.isNaN(n)||n<0)n=0;if(n>3)n=3;n=Math.round(n);$("cwLeadIn").value=n;send({cmd:"cwCfg",cw:{LeadSpaces:n}})};
{const wk=()=>!!(serverCfg&&serverCfg.cw&&serverCfg.cw.weak);tgl("cwWeak",wk());
 $("cwWeak").onclick=()=>{const v=!wk();send({cmd:"cwWeak",on:v});if(serverCfg){serverCfg.cw=serverCfg.cw||{};serverCfg.cw.weak=v}tgl("cwWeak",v)};
 const cp=$("cwPlanQ");if(cp)cp.onchange=e=>{send({cmd:"cwPlanQRG",on:e.target.checked});if(serverCfg&&serverCfg.cw)serverCfg.cw.planQRG=e.target.checked};
 const oa=applyConfig;window.applyConfig=function(c){oa(c);tgl("cwWeak",wk());if(cp)cp.checked=!!(c&&c.cw&&c.cw.planQRG)}}
tgl("cwRaw",P.cwRaw!==false);$("cwRaw").onclick=()=>{P.cwRaw=P.cwRaw===false;save();tgl("cwRaw",P.cwRaw!==false)};
for(const [id,k,f] of [["cwMatch","cwMatchOn","Match"],["cwAbbr","cwAbbrOn","Abbr"],["cwHints","cwHintsOn","Hints"]]){tgl(id,P[k]!==false);$(id).onclick=()=>{P[k]=P[k]===false;save();tgl(id,P[k]!==false);send({cmd:"cwCfg",cw:{[f]:P[k]!==false}});cwHintsRender(cwLive&&cwLive._t)}}
const CWM_DEF=[["CQ","CQ CQ DE {MY} {MY} K"],["QRZ?","QRZ? DE {MY} K"],["5NN","{CALL} 5NN 5NN BK"],["TU","TU {CALL} 73 DE {MY} SK"],["AGN","AGN AGN"],["?","?"],["QTH","QTH {GRID} {GRID}"],["73","73 TU SK"]];
function renderMacros(){const m=P.cwMacros||CWM_DEF;$("cwMacros").innerHTML=m.map((x,i)=>`<button class="btn" data-m="${i}" data-tip="${esc(x[1])} (${esc(lx("macroEd"))})">${esc(x[0])}</button>`).join("")}
$("cwMacros").addEventListener("click",e=>{const b=e.target.closest("button");if(!b)return;const m=(P.cwMacros||CWM_DEF).slice(),i=+b.dataset.m;
  if(e.shiftKey){askText(m[i][0],m[i][1],v=>{if(v!=null){m[i]=[m[i][0],v.toUpperCase()];P.cwMacros=m;save();renderMacros()}});return}cwSend(m[i][1])});
renderMacros();
function cwSent(m){cwQDone(m.ms);if(cwLive)cwLive.classList.remove("live");cwLive=null;cwTxUntil=Date.now()+(m.ms||0)+600;
  const pend=[...document.querySelectorAll("#cwChat .cwmsg.tx.pending")];const want=(m.text||"").toUpperCase();
  const hit=pend.find(d=>(d._t||"").toUpperCase()===want)||pend[0];if(hit){hit.classList.remove("pending");if(cwPending===hit)cwPending=null}}

// ---------------- FT8 ----------------
Object.assign(T.pl,{spT:"Dźwięk przestrzenny (mono → stereo)",haasL:"Efekt Haasa (opóźnienie kanału P)",haasD:"Opóźnienie",
 xoL:"Crossover (niskie → L, wysokie → P)",xoD:"Podział",phInvL:"Odwrócenie fazy P (pseudo-binauralne)",
 ft8MapT:"Mapa stacji odbieranych w FT8 (ostatnie 5 min, z lokatorem): znaki, linie od Twojego QTH, odświeżana na żywo"});
Object.assign(T.en,{spT:"Spatial sound (mono → stereo)",haasL:"Haas effect (right channel delay)",haasD:"Delay",
 xoL:"Crossover (lows → L, highs → R)",xoD:"Split",phInvL:"Invert right phase (pseudo-binaural)",
 ft8MapT:"Map of stations heard in FT8 (last 5 min, with locator): callsigns, lines from your QTH, updated live"});
let ft8={st:{},rows:[],lastSlot:0};
// 2.2.0: słyszane stacje FT8 (znak → lokator, SNR, Hz, czas) do mapy; lokator zapamiętany z wcześniejszych komunikatów
const ft8Heard=new Map();
function ft8Stations(){const now=Date.now(),out=[];for(const [k,s] of ft8Heard){if(now-s.t>6e5){ft8Heard.delete(k);continue}if(s.grid&&now-s.t<=3e5)out.push(s)}return out}
function ft8Hear(list){for(const d of list){if(!d.from||d.from===myCall())continue;const o=ft8Heard.get(d.from)||{};
    ft8Heard.set(d.from,{call:d.from,grid:d.grid||o.grid||"",snr:d.snr,f:d.f,t:Date.now()})}
  const n=ft8Stations().length;$("ft8MapN").textContent=n?"("+n+")":"";window.dxMapRefresh&&window.dxMapRefresh()}
const FT8M_DEF=[["CQ DX","CQ DX {MY} {GRID4}"],["CQ POTA","CQ POTA {MY} {GRID4}"],["73","{CALL} {MY} 73"],["RR73","{CALL} {MY} RR73"]];
function ft8Row(d){const t=fmtHM((d.slot||0)*1000,{sec:true,compact:true});const cls=[d.cq?"cq":"",d.toMe?"me":"",d.dupe?"dupe":""].join(" ");
  return `<div class="ft8row ${cls}" data-i="${ft8.rows.indexOf(d)}"><span>${t}</span><span>${Math.round(d.snr)}</span><span>${(d.dt||0).toFixed(1)}</span><span>${Math.round(d.f)}</span><span class="m">${esc(d.text)}${d.cty?`<span class="cty">${esc(d.cty)}</span>`:""}</span></div>`}
function ft8Decodes(m){if(m.st)ft8St(m.st);const list=m.decodes||[];if(!list.length&&m.slot==null)return;
  // lista rysuje się od nowa: gdy użytkownik czyta starsze, wraca ten sam wiersz w to samo miejsce
  const el=$("ft8List"),top=el.scrollTop,i=chatUp(el)?[...el.children].findIndex(r=>r.offsetTop+r.offsetHeight>el.offsetTop+top):-1,seen=ft8.rows[i],dy=i<0?0:el.children[i].offsetTop-top;
  if(m.slot==null){ft8.rows=list.slice(-150)}else{ft8.rows=ft8.rows.concat(list).slice(-150)}ft8Hear(list);
  let h="",prev=null;for(const d of ft8.rows){h+=ft8Row(d).replace('class="ft8row',d.slot!==prev&&prev!=null?'class="ft8row sep':'class="ft8row');prev=d.slot}
  el.innerHTML=h;const j=ft8.rows.indexOf(seen);if(i>=0)el.scrollTop=j>=0?el.children[j].offsetTop-dy:m.slot==null?top:0;chatEnd(el)}
$("ft8List").addEventListener("click",e=>{const r=e.target.closest(".ft8row");if(!r)return;const d=ft8.rows[+r.dataset.i];if(!d)return;
  if(!d.from||d.from===myCall())return;send({cmd:"ft8Call",msg:d});$("lgCall").value=d.from;dupeCheck();v1Lookup(d.from)});
function ft8St(st){ft8.st=st||{};const s=ft8.st,L2=P.lang==="pl";const ntp=s.ntp||{};
  $("ft8Clock").textContent=(ntp.ok?"NTP ✓ ":"NTP ✗ ")+(ntp.offset!=null?(ntp.offset>0?"+":"")+(+ntp.offset).toFixed(2)+" s":"");
  tgl("ft8Auto",serverCfg&&serverCfg.ft8&&serverCfg.ft8.autoTx);tgl("ft8Ret",serverCfg&&serverCfg.ft8&&serverCfg.ft8.returnCq);tgl("ft8Next",s.next);
  if(document.activeElement!==$("ft8Hz"))$("ft8Hz").value=s.txHz||((serverCfg&&serverCfg.ft8&&serverCfg.ft8.txHz)||1500);segOn("ft8Odd",s.txOdd?"1":"0");
  $("ft8St").innerHTML=(s.dx?`DX <b>${esc(s.dx)}</b> ${esc(s.dxGrid||"")} · ${esc(s.step||"")} · ${L2?"raport":"rpt"} ${esc(s.rptS||"—")}/${esc(s.rptR||"—")}<br>`:"")+
    (s.txMsg?`TX: <b>${esc(s.txMsg)}</b> ${s.sending?`<span class="tx on">${lx("ft8Sending")}</span>`:s.txOn?`<span class="mini">${lx("ft8Wait")} (${s.txOdd?lx("odd"):lx("even")})</span>`:""}`:"")+
    (s.why?`<br><span class="mini">${lx("ft8NoTx")} ${esc(s.why)}</span>`:"")+(s.logged&&s.logged.length?`<br><span class="mini">LOG: ${s.logged.slice(-3).map(esc).join(", ")}</span>`:"")}
$("ft8CQ").onclick=()=>{if(v1.active!==ftMode){showToast(lx("needFt8").replace("FT8",ftName()),true);return}send({cmd:"ft8CQ",odd:ft8.st.txOdd||false})};
$("ft8Halt").onclick=()=>send({cmd:"ft8Halt"});
// 3.0.3 (t991u–t993u): „Dalej” po zakończonym QSO; akcja operatora (mysz, klawiatura, dotyk) kasuje watchdog obecności
$("ft8Next").onclick=()=>send({cmd:"ft8Next"});
{let at=0;const alive=()=>{const n=Date.now();if(isFT(v1.active)&&n-at>15000){at=n;send({cmd:"ft8Alive"})}};["pointerdown","keydown","wheel"].forEach(e=>document.addEventListener(e,alive,{passive:true,capture:true}))}
$("ft8Pres").onchange=()=>{const n=Math.max(1,Math.min(30,Math.round(+$("ft8Pres").value)||6));$("ft8Pres").value=n;send({cmd:"ft8Cfg",ft8:{Presence:n}})};
$("rigClock").onclick=()=>send({cmd:"rigClock"});
$("ft8Ret").onclick=()=>{const v=!(serverCfg&&serverCfg.ft8&&serverCfg.ft8.returnCq);send({cmd:"ft8Cfg",ft8:{ReturnCQ:v}});if(serverCfg&&serverCfg.ft8)serverCfg.ft8.returnCq=v;tgl("ft8Ret",v)};
$("ft8Auto").onclick=()=>{const v=!(serverCfg&&serverCfg.ft8&&serverCfg.ft8.autoTx);send({cmd:"ft8Cfg",ft8:{AutoTX:v}});if(serverCfg&&serverCfg.ft8)serverCfg.ft8.autoTx=v;tgl("ft8Auto",v)};
$("ft8Hz").onchange=e=>{const v=Math.max(200,Math.min(2900,+e.target.value||1500));send({cmd:"ft8Tx",n:v});send({cmd:"ft8Cfg",ft8:{TxHz:v}})};
$("ft8Odd").addEventListener("click",e=>{const b=e.target.closest("button");if(b)send({cmd:"ft8Tx",odd:b.dataset.v==="1"})});
function ft8MacroText(t){return t.replace(/\{MY\}/g,myCall()).replace(/\{GRID4\}/g,myGrid().slice(0,4)).replace(/\{CALL\}/g,ft8.st.dx||($("lgCall").value||"").toUpperCase())}
function renderFt8Macros(){const m=P.ft8Macros||FT8M_DEF;$("ft8Macros").innerHTML=m.map((x,i)=>`<button class="btn" data-m="${i}" data-tip="${esc(x[1])} (${esc(lx("macroEd"))})">${esc(x[0])}</button>`).join("")}
$("ft8Macros").addEventListener("click",e=>{const b=e.target.closest("button");if(!b)return;const m=(P.ft8Macros||FT8M_DEF).slice(),i=+b.dataset.m;
  if(e.shiftKey){askText(m[i][0],m[i][1],v=>{if(v!=null){m[i]=[m[i][0],v.toUpperCase()];P.ft8Macros=m;save();renderFt8Macros()}});return}send({cmd:"ft8Tx",text:ft8MacroText(m[i][1])})});
renderFt8Macros();
// 2.2.0: czytelny wodospad audio w stylu WSJT-X (wspólny dla FT8 i PSK31): podziałka 0–3000 Hz, paleta WSJT
// (granat → cyjan → żółty → czerwień), wolny auto-kontrast, widmo 4096 pkt (~11,7 Hz/bin), znaczniki RX (zielony) i TX
// (czerwony) z szerokością pasma, krzyżyk z dokładną częstotliwością pod myszą; klik = wybór częstotliwości.
const WSJT_LUT=(()=>{const st=[[0,[0,6,40]],[.3,[0,40,150]],[.5,[0,190,255]],[.7,[255,255,70]],[.87,[255,140,0]],[1,[255,40,20]]],o=[];
  for(let i=0;i<256;i++){const t=i/255;let k=1;while(k<st.length-1&&st[k][0]<t)k++;const [t0,A]=st[k-1],[t1,B]=st[k],u=(t-t0)/(t1-t0);o.push(A.map((v,j)=>Math.round(v+(B[j]-v)*u)))}return o})();
// 3.2.0: wodospad rysowany, gdy panel widać – w prawym panelu albo na tablicy (paneVis, modboard.js); side = zakładka lub lista (FT8 i FT4 mają ten sam panel)
const wfVis=s=>[].concat(s).some(m=>typeof paneVis==="function"?paneVis(m):P.side===m);
function audioWf(cv,side,marks,onPick,pre){const RH=16,FMAX=3000,wf=document.createElement("canvas"),wc=wf.getContext("2d"),c=cv.getContext("2d");let lastSp=null,hov=null,gain=20;
  const dpr=()=>Math.max(1,Math.min(2,devicePixelRatio||1)),hzX=hz=>hz/FMAX*cv.width;
  const size=()=>{const r=dpr(),W=Math.round(cv.clientWidth*r),H=Math.round(cv.clientHeight*r);if(!W||!H)return false;
    if(cv.width!==W||cv.height!==H){const old=document.createElement("canvas"),had=lastSp&&wf.width&&wf.height;if(had){old.width=wf.width;old.height=wf.height;old.getContext("2d").drawImage(wf,0,0)}
      cv.width=wf.width=W;cv.height=H;wf.height=Math.max(1,H-Math.round(RH*r));wc.fillStyle="rgb("+WSJT_LUT[0]+")";wc.fillRect(0,0,W,wf.height);if(had)wc.drawImage(old,0,0,W,old.height)}return true};
  function row(m){const sp=m.sp2||m.sp,bh=m.sp2?m.sp2hz:4000/m.sp.length,nb=Math.min(sp.length,Math.ceil(FMAX/bh)); // bh = Hz na bin
    const srt=Array.from(sp.slice(0,nb)).sort((a,b)=>a-b),med=srt[nb>>1],top=srt[Math.floor(nb*.995)];
    gain+=(Math.max(10,top-med)-gain)*.05;
    const W=wf.width,img=wc.createImageData(W,1),d=img.data;
    for(let x=0;x<W;x++){const fb=(x+.5)/W*FMAX/bh,i=Math.floor(fb),u=fb-i,v=(sp[i]||0)*(1-u)+(sp[i+1]||0)*u,
      col=WSJT_LUT[Math.max(0,Math.min(255,Math.round((v-med+4)/(gain+4)*255)))];d[x*4]=col[0];d[x*4+1]=col[1];d[x*4+2]=col[2];d[x*4+3]=255}
    wc.drawImage(wf,0,1);wc.putImageData(img,0,0)}
  function draw(){const r=dpr(),W=cv.width,H=cv.height,rh=Math.round(RH*r);c.drawImage(wf,0,rh);
    c.fillStyle="#0d1117";c.fillRect(0,0,W,rh);c.font=Math.round(10*r)+"px Consolas,monospace";c.textBaseline="top";c.lineWidth=1;
    for(let f=0;f<=FMAX;f+=100){const x=Math.round(hzX(f))+.5,maj=f%500===0;
      c.strokeStyle=maj?"#c9d1d9":"#6e7681";c.beginPath();c.moveTo(x,rh);c.lineTo(x,rh-(maj?7:3)*r);c.stroke();
      if(maj){c.strokeStyle="rgba(255,255,255,.13)";c.beginPath();c.moveTo(x,rh);c.lineTo(x,H);c.stroke();
        if(f>0&&f<FMAX){const t=String(f);c.fillStyle="#c9d1d9";c.fillText(t,x-c.measureText(t).width/2,r)}}}
    for(const mk of marks()){if(mk.hz==null||isNaN(mk.hz))continue;const x0=hzX(mk.hz),x1=hzX(mk.hz+mk.bw);
      c.fillStyle=mk.col;c.fillRect(x0,rh-4*r,Math.max(2,x1-x0),3*r);c.fillRect(x0,rh-10*r,2*r,10*r);c.fillRect(x1-2*r,rh-10*r,2*r,10*r);
      c.strokeStyle=mk.col;c.globalAlpha=.6;c.setLineDash([4*r,4*r]);c.beginPath();c.moveTo(Math.round(x0)+.5,rh);c.lineTo(Math.round(x0)+.5,H);c.stroke();c.setLineDash([]);c.globalAlpha=1}
    if(hov!=null){const x=Math.round(hzX(hov))+.5;c.strokeStyle="rgba(255,255,255,.75)";c.beginPath();c.moveTo(x,rh);c.lineTo(x,H);c.stroke();
      const t=pre+": "+hov+" Hz",w=c.measureText(t).width+8*r,tx=Math.min(W-w-2,Math.max(2,x+6*r));c.fillStyle="rgba(0,0,0,.82)";c.fillRect(tx,rh+3*r,w,14*r);c.fillStyle="#fff";c.fillText(t,tx+4*r,rh+5*r)}}
  setInterval(()=>{if(!wfVis(side)&&!cv.closest("#wfWrap")||!size())return; // #wfWrap: na miejscu dużego wodospadu (ftbig.js)
    if(aMeters&&aMeters.sp&&aMeters.sp!==lastSp){lastSp=aMeters.sp;row(aMeters)}draw()},120);
  const hzAt=e=>Math.max(0,Math.min(FMAX,Math.round(evX(e,cv)/cv.clientWidth*FMAX/10)*10));
  cv.addEventListener("mousemove",e=>{hov=hzAt(e)});cv.addEventListener("mouseleave",()=>{hov=null});cv.addEventListener("click",e=>onPick(hzAt(e)))}
audioWf($("ft8Wf"),["ft8","ft4"],()=>{const dx=ft8.st.dx,rx=dx&&[...ft8.rows].reverse().find(d=>d.from===dx);
  return [rx?{hz:rx.f,bw:50,col:"#3fb950"}:{},{hz:+$("ft8Hz").value||1500,bw:50,col:"#ff4d3d"}]},
  hz=>{$("ft8Hz").value=Math.max(200,Math.min(2900,hz));$("ft8Hz").onchange({target:$("ft8Hz")})},"TX");

// ---------------- Modulacja TX: parametryczny EQ radia (menu EX 03 03 02–19) ----------------
const EQB=[{f:[0,100,200,300,400,500,600,700],n:"EQ1"},{f:[0,700,800,900,1000,1100,1200,1300,1400,1500],n:"EQ2"},{f:[0].concat(Array.from({length:18},(_,i)=>1500+i*100)),n:"EQ3"}];
P.txEqSet=P.txEqSet||"0";
const eqId=(b,k)=>{const base=P.txEqSet==="1"?311:302;return "030"+String(base+b*3+k)};
let eqVal=[[0,0,5],[0,0,5],[0,0,5]];
$("txEq").innerHTML=EQB.map((b,i)=>`<div class="b"><b>${b.n}</b><select data-b="${i}" data-k="0">${b.f.map((f,j)=>`<option value="${j}">${f?f+" Hz":lx("offW")}</option>`).join("")}</select>
  <label><span class="mini">dB</span><input type="range" min="-20" max="10" data-b="${i}" data-k="1" data-slv="db"></label><label><span class="mini">Q</span><input type="range" min="0" max="10" data-b="${i}" data-k="2" data-slv="num"></label></div>`).join("");
function eqUI(){document.querySelectorAll("#txEq [data-b]").forEach(el=>{const v=eqVal[+el.dataset.b][+el.dataset.k];if(document.activeElement!==el)el.value=v});drawEq();segOn("xEqSet",P.txEqSet)}
function renderEqFromX(x){if(Date.now()<eqHold)return;let ch=false;for(let b=0;b<3;b++)for(let k=0;k<3;k++){const a=x["EX"+eqId(b,k)];if(a&&a.length>8){const v=parseInt(a.slice(8),10);if(!isNaN(v)&&eqVal[b][k]!==v){eqVal[b][k]=v;ch=true}}}if(ch&&paneVis("tx"))eqUI()}
// 1.1.0: zmiana EQ (suwak dB/Q, częstotliwość, przeciąganie na wykresie) od razu idzie do radia (EX 03 03 xx,
// oficjalne menu PRMTRC EQ) – po puszczeniu krzywa zostaje; odczyt z radia nie cofa jej przez 4 s.
let eqHold=0,eqT={};
const eqCmd=(b,k)=>{const v=eqVal[b][k];return "EX"+eqId(b,k)+(k===1?(v<0?"-":"+")+String(Math.abs(v)).padStart(2,"0"):String(v).padStart(2,"0"))+";"};
function eqSend(b,ks){eqHold=Date.now()+4000;for(const k of ks){clearTimeout(eqT[b+"/"+k]);eqT[b+"/"+k]=setTimeout(()=>{eqHold=Date.now()+4000;if(canTune())send({cmd:"cat",value:eqCmd(b,k)})},250)}}
$("txEq").addEventListener("input",e=>{const el=e.target;if(el.dataset.b==null)return;const b=+el.dataset.b,k=+el.dataset.k;eqVal[b][k]=+el.value;drawEq();eqSend(b,[k])});
$("xEqSet").addEventListener("click",e=>{const b=e.target.closest("button");if(!b)return;P.txEqSet=b.dataset.v;save();renderEqFromX(X());eqUI()});
$("xEqRead").onclick=()=>{send({cmd:"backupNow"});setTimeout(()=>{renderEqFromX(X());eqUI()},2500)};
$("xEqSend").onclick=()=>{if(!canTune()){showToast(L().cat_needed,true);return}
  eqHold=Date.now()+4000;for(let b=0;b<3;b++)for(let k=0;k<3;k++)send({cmd:"cat",value:eqCmd(b,k)});
  showToast(lx("saved"))};
function drawEq(){const cv=$("txEqCv"),c=cv.getContext("2d"),dpr=devicePixelRatio||1,W=cv.clientWidth,H=cv.clientHeight;if(!W)return;
  if(cv.width!==Math.round(W*dpr)){cv.width=Math.round(W*dpr);cv.height=Math.round(H*dpr)}c.setTransform(dpr,0,0,dpr,0,0);c.clearRect(0,0,W,H);
  const lf=f=>Math.log(f/80)/Math.log(4000/80)*W, y=g=>H/2-g/22*(H/2-6);
  c.strokeStyle="rgba(255,255,255,.08)";c.fillStyle=CS.axis||"#999";c.font="9px Consolas,monospace";
  for(const f of [100,200,500,1000,2000,3000]){c.beginPath();c.moveTo(lf(f),0);c.lineTo(lf(f),H);c.stroke();c.fillText(f>=1000?f/1000+"k":f,lf(f)+2,H-2)}
  for(const g of [-20,-10,0,10]){c.beginPath();c.moveTo(0,y(g));c.lineTo(W,y(g));c.stroke();c.fillText(g+" dB",2,y(g)-2)}
  c.beginPath();for(let x=0;x<=W;x+=2){const f=80*Math.pow(4000/80,x/W);let g=0;
    for(let b=0;b<3;b++){const v=eqVal[b],f0=EQB[b].f[v[0]];if(!f0)continue;const oct=Math.log2(f/f0),bw=0.3+ (10-v[2])*0.17;g+=v[1]*Math.exp(-(oct*oct)/(2*bw*bw))}
    x?c.lineTo(x,y(g)):c.moveTo(x,y(g))}
  c.strokeStyle=CS.amber||"#ffb23f";c.lineWidth=2;c.stroke();
  for(let b=0;b<3;b++){const v=eqVal[b],f0=EQB[b].f[v[0]];if(!f0)continue;c.fillStyle=CS.cyan||"#38e8ff";c.beginPath();c.arc(lf(f0),y(v[1]),4,0,7);c.fill()}}
// przeciąganie punktów EQ na wykresie
{const cv=$("txEqCv");let dragB=-1;
 cv.addEventListener("pointerdown",e=>{const W=cv.clientWidth,H=cv.clientHeight;let best=-1,bd=14;for(let b=0;b<3;b++){const v=eqVal[b],f0=EQB[b].f[v[0]];if(!f0)continue;
   const x=Math.log(f0/80)/Math.log(4000/80)*W,y=H/2-v[1]/22*(H/2-6),d=Math.hypot(e.offsetX-x,e.offsetY-y);if(d<bd){bd=d;best=b}}dragB=best;if(best>=0)cv.setPointerCapture(e.pointerId)});
 cv.addEventListener("pointermove",e=>{if(dragB<0)return;const W=cv.clientWidth,H=cv.clientHeight,f=80*Math.pow(4000/80,e.offsetX/W),fs=EQB[dragB].f;let j=1,bd=1e9;
   fs.forEach((x,i)=>{if(i&&Math.abs(x-f)<bd){bd=Math.abs(x-f);j=i}});eqVal[dragB][0]=j;eqVal[dragB][1]=Math.max(-20,Math.min(10,Math.round((H/2-e.offsetY)/(H/2-6)*22)));eqHold=Date.now()+4000;eqUI()});
 cv.addEventListener("pointerup",()=>{if(dragB>=0)eqSend(dragB,[0,1]);dragB=-1});}
$("sideTabs").addEventListener("click",()=>setTimeout(()=>{if(P.side==="tx"){renderEqFromX(X());eqUI();drawSwr()}},30));

// ---------------- SWR sweep (1.1.0: cały zakres pasma, tylko przy trzymaniu, z potwierdzeniem; 2.2.0 E5: 5 W FM, jedno TX, 41 punktów) ----------------
let swrPts=[],swrBeatT=0,swrOk=false,swrBand=null,swrN=0;
async function swrDown(e){e.preventDefault();try{$("swrBtn").setPointerCapture(e.pointerId)}catch(_){} // zjechanie kursorem z przycisku nie przerywa – kończy dopiero puszczenie (Tomek 2.01.2027)
  if(!(serverCfg&&serverCfg.tx&&serverCfg.tx.enabled)){showToast(lx("noTx"),true);return}
  if(!swrOk){if(!await confirmBox(lx("cfSwrT"),lx("cfSwrD")))return;swrOk=true;return}
  swrPts=[];swrBand=null;swrN=0;drawSwr();send({cmd:"swrStart",confirm:true,band:curBand(),n:41});clearInterval(swrBeatT);swrBeatT=setInterval(()=>send({cmd:"swrBeat"}),250);$("swrBtn").classList.add("on")}
function swrUp(e){if(swrBeatT)send({cmd:"swrStop",value:(e&&e.type)||""});clearInterval(swrBeatT);swrBeatT=0;$("swrBtn").classList.remove("on")}
$("swrBtn").addEventListener("pointerdown",swrDown);for(const ev of ["pointerup","lostpointercapture","pointercancel"])$("swrBtn").addEventListener(ev,swrUp);
const swrLim=()=>(serverCfg&&serverCfg.tx&&serverCfg.tx.swrLimit)||4;
function drawSwr(forPng){const cv=$("swrCv"),c=cv.getContext("2d"),dpr=devicePixelRatio||1,W=cv.clientWidth,H=cv.clientHeight;if(!W)return;
  if(cv.width!==Math.round(W*dpr)){cv.width=Math.round(W*dpr);cv.height=Math.round(H*dpr)}c.setTransform(dpr,0,0,dpr,0,0);c.clearRect(0,0,W,H);
  if(forPng){c.fillStyle=CS.bg||"#111";c.fillRect(0,0,W,H)}
  const lim=swrLim(),top=Math.max(4,Math.ceil(lim+1)),L=30,R=8,T=6,B=16;
  const y=s=>H-B-(Math.min(top,Math.max(1,s))-1)/(top-1)*(H-B-T);
  c.strokeStyle="rgba(128,128,128,.25)";c.fillStyle=CS.axis||"#999";c.font="9px Consolas,monospace";c.lineWidth=1;
  for(const s of [1,1.5,2,3,top]){c.beginPath();c.moveTo(L,y(s));c.lineTo(W-R,y(s));c.stroke();c.fillText(s.toFixed(1),2,y(s)+3)}
  c.strokeStyle=CS.red||"#f44";c.setLineDash([4,3]);c.beginPath();c.moveTo(L,y(lim));c.lineTo(W-R,y(lim));c.stroke();c.setLineDash([]);
  const f0=swrBand?swrBand[0]:(swrPts[0]&&swrPts[0].f),f1=swrBand?swrBand[1]:(swrPts.length?swrPts[swrPts.length-1].f:0);
  if(!f0||!f1){$("swrInfo").textContent="";return}
  const x=f=>L+(f-f0)/Math.max(1,f1-f0)*(W-L-R);
  c.fillStyle=CS.axis||"#999";for(let k=0;k<=4;k++){const f=f0+(f1-f0)*k/4,t=(f/1e6).toFixed(3);c.fillText(t,Math.min(W-R-c.measureText(t).width,Math.max(L,x(f)-c.measureText(t).width/2)),H-4)}
  const ok=swrPts.filter(p=>!p.norf);
  c.beginPath();let first=true;for(const p of ok){const yy=y(p.over?top:p.swr);if(first){c.moveTo(x(p.f),yy);first=false}else c.lineTo(x(p.f),yy)}c.strokeStyle=CS.amber||"#ffb23f";c.lineWidth=2;c.stroke();
  for(const p of swrPts){if(p.norf){c.strokeStyle=CS.axis||"#888";c.lineWidth=1.5;const xx=x(p.f),yy=H-B-4;c.beginPath();c.moveTo(xx-3,yy-3);c.lineTo(xx+3,yy+3);c.moveTo(xx+3,yy-3);c.lineTo(xx-3,yy+3);c.stroke();continue}
    c.fillStyle=p.over||p.swr>lim?CS.red||"#f44":p.swr>2?CS.amber||"#ffb23f":CS.green||"#5fdc6a";c.beginPath();c.arc(x(p.f),y(p.over?top:p.swr),3,0,7);c.fill();
    if(p.over){c.fillStyle=CS.red||"#f44";c.fillText(">"+lim.toFixed(1),Math.min(W-R-26,x(p.f)+6),y(top)+4)}}
  const nr=swrPts.filter(p=>p.norf).length,b=ok.filter(p=>!p.over).reduce((a,p)=>!a||p.swr<a.swr?p:a,null);
  const prog=swrN?`${swrPts.length}/${swrN}`:"";
  $("swrInfo").textContent=[prog,b?`${lx("swrMin")} ${b.swr.toFixed(2)} @ ${(b.f/1e6).toFixed(3)} MHz`:"",nr?`${lx("swrNoRf")}: ${nr}`:""].filter(Boolean).join(" · ");
  $("swrPng").disabled=!swrPts.length}
$("swrPng").onclick=()=>{drawSwr(true);const a=document.createElement("a");a.href=$("swrCv").toDataURL("image/png");
  const d=new Date(),p2=n=>String(n).padStart(2,"0");a.download=`sTRXdr-SWR-${curBand()||""}-${d.getUTCFullYear()}${p2(d.getUTCMonth()+1)}${p2(d.getUTCDate())}-${p2(d.getUTCHours())}${p2(d.getUTCMinutes())}.png`;a.click();drawSwr()};
langHooks.push(()=>drawSwr());

// ---------------- Ustawienia: stacja i QRZ / HamQTH ----------------
function fillV1Cfg(c){if(!c)return;const st=c.station||{},lk=c.lookup||{};
  $("stCall").value=st.call||"";$("stGrid").value=st.grid||"";$("stName").value=st.name||"";$("stQth").value=st.qth||"";$("stRig").value=st.rig||"";$("stAnt").value=st.ant||"";$("stPwr").value=st.pwr||"";$("lkQrzU").value=lk.qrzUser||"";$("lkHqU").value=lk.hamqthUser||"";
  $("lkQrzP").placeholder=lk.qrzPassSet?"••••••":"";$("lkHqP").placeholder=lk.hamqthPassSet?"••••••":"";$("lkKeyS").textContent=lk.qrzLogKeySet?"✓":"";$("lkAuto").checked=!!lk.qrzAuto;$("lkTest").checked=lk.qrzTest!==false;lnKey(lk);
  $("stChip").textContent=(st.call||"—")+(st.grid?" · "+st.grid:"");
  if(c.cw){if(document.activeElement!==$("cwWpm")){$("cwWpm").value=c.cw.wpm||22;$("cwWpmV").textContent=c.cw.wpm||22}
    const el=$("cwLeadIn");if(el&&document.activeElement!==el)el.value=c.cw.leadSpaces==null?1:c.cw.leadSpaces}
  {const el=$("ft8Pres");if(el&&c.ft8&&document.activeElement!==el)el.value=c.ft8.presence||6}
  if(c.contest)ctCur=c.contest;if(contests.length)renderContests();
  setActive(c.modes&&c.modes.active);if(P.side==="qmb")renderQMB();
  if(c.firstRunDone===false&&!wz.shown)setTimeout(()=>wzOpen(),800);
  else if(c.openRadio&&!wz.radioShown)setTimeout(openRadioSettings,900);
  else if(c.firstRunDone&&!wz.callAsked&&!(c.station&&c.station.call&&c.station.grid)){wz.callAsked=true;setTimeout(()=>{if($("modal").classList.contains("on"))return;showToast(lx("needCall"),true);$("modal").classList.add("on");const b=document.querySelector('#setTabs [data-v="st"]');b&&b.click()},1500)}}
// 2.0.0: pierwsze uruchomienie (także po aktualizacji) otwiera Ustawienia → Radio
function openRadioSettings(){wz.radioShown=true;$("modal").classList.add("on");const b=document.querySelector('#setTabs [data-v="radio"]');b&&b.click();send({cmd:"openRadioDone"})}
$("lkSave").onclick=()=>{const lk={Call:$("stCall").value.trim().toUpperCase(),Grid:$("stGrid").value.trim().toUpperCase(),Name:$("stName").value.trim(),QTH:$("stQth").value.trim(),Rig:$("stRig").value.trim().toUpperCase(),Ant:$("stAnt").value.trim().toUpperCase(),Pwr:$("stPwr").value.replace(/\D/g,""),WX:wxKeep($("stWxA").checked,$("stWx").value,(serverCfg&&serverCfg.station)||{}),WXAuto:$("stWxA").checked,StormOff:!$("stStorm").checked,QRZUser:$("lkQrzU").value.trim(),HamQTHUser:$("lkHqU").value.trim(),QRZAuto:$("lkAuto").checked,QRZTest:$("lkTest").checked};
  if($("lkQrzP").value)lk.QRZPass=$("lkQrzP").value;if($("lkHqP").value)lk.HamQTHPass=$("lkHqP").value;if($("lkKey").value.trim())lk.QRZLogKey=$("lkKey").value.trim();
  send({cmd:"lookupCfg",lk:lsSave(lk)});$("lkQrzP").value="";$("lkHqP").value="";$("lkKey").value="";setTimeout(()=>send({cmd:"getConfig"}),300)};
$("lkQrzT").onclick=()=>{$("lkSave").click();setTimeout(()=>send({cmd:"lookupTest",value:"qrz"}),500)};
$("lkHqT").onclick=()=>{$("lkSave").click();setTimeout(()=>send({cmd:"lookupTest",value:"hamqth"}),500)};

// ---------------- Ustawienia: CW conf / FT8 conf ----------------
let confMode="cw",confData={};
function openConf(m){confMode=m;$("modal").classList.add("on");send({cmd:"getConfig"});P.setTab="modes";save();document.querySelector('#setTabs [data-v="modes"]').click();send({cmd:"modeConfGet",value:m});segOn("confSel",m)}
$("confSel").addEventListener("click",e=>{const b=e.target.closest("button");if(!b)return;confMode=b.dataset.v;segOn("confSel",confMode);send({cmd:"modeConfGet",value:confMode})});
$("setTabs").addEventListener("click",e=>{const b=e.target.closest("button");if(!b)return;if(b.dataset.v==="modes")send({cmd:"modeConfGet",value:confMode});if(b.dataset.v==="bk")send({cmd:"backupList"});if(b.dataset.v==="diag")send({cmd:"diagText"})});
// 2.0.0: panel FM 10 m – tylko polecenia z instrukcji CAT FT-710 (MD04, FA, OS0, CT0, CN00, EX010318)
const CTCSS=[67.0,69.3,71.9,74.4,77.0,79.7,82.5,85.4,88.5,91.5,94.8,97.4,100.0,103.5,107.2,110.9,114.8,118.8,123.0,127.3,131.8,136.5,141.3,146.2,151.4,156.7,159.8,162.2,165.5,167.9,171.3,173.8,177.3,179.9,183.5,186.2,189.9,192.8,196.6,199.5,203.5,206.5,210.7,218.1,225.7,229.1,233.6,241.8,250.3,254.1];
const FMCH=[{n:"SIMPLEX 29.600",f:29600000,os:0}].concat([1,2,3,4,5,6,7].map(i=>({n:`RH${i} ${(29.61+i*0.01).toFixed(3)} (−100 kHz)`,f:29610000+i*10000,os:2})));
Object.assign(T.pl,{ft8Next:"Dalej",ft8PresL:"Watchdog operatora FT8 (min)",rigClockB:"Ustaw zegar radia",clock_ok:"Zegar radia ustawiony:",clock_err:"Zegar radia nieustawiony:",fbT:"Facebook",coffeeT:"Postaw kawę autorowi (buycoffee.to)",ft8Ret:"Wróć do CQ",ft8RetT:"Przy wyłączonym Auto TX: po zakończonym QSO (RR73/73) program wraca do CQ. Przy włączonym Auto TX zawsze wraca do CQ (ten przełącznik nie ma wtedy znaczenia).",cdn_PL:"Poziom procesora (PROC LEVEL)",cdd_PL:"W modułach cyfrowych 1 (radio nie przyjmuje PL000); po wyłączeniu wraca Twoja wartość.",fmFreq:"Częstotliwość (MHz)",fmDirL:"Przesunięcie",fmShiftK:"Odstęp (kHz)",fmManual:"Ręcznie",fmNeed:"Najpierw włącz moduł FM 10 m.",fmBad:"Nieprawidłowa wartość: częstotliwość 28,000–29,700 MHz, odstęp 0–1000 kHz co 10.",fmDir0:"brak (simplex)",modeOnFm:"Moduł FM 10 m włączony – ustawienia radia zapamiętane, wrócą po wyłączeniu.",
 fmHint:"Przemienniki 10 m (IARU R1): wyjście 29,620–29,680 MHz, wejście 100 kHz niżej. Włączenie modułu zapamiętuje ustawienia radia (tryb, częstotliwość, kierunek, odstęp, ton), wyłączenie lub wyjście z zakładki przywraca je. Odstęp zapisywany jest do menu radia RPT SHIFT 28 MHz (EX010318) w krokach 10 kHz – sprawdź w menu radia, czy pokazuje tę samą wartość (np. 100 kHz), bo jednostka nie jest w instrukcji jednoznaczna. Nic nie jest nadawane – nadajesz sam z radia."});
Object.assign(T.en,{ft8Next:"Next",ft8PresL:"FT8 operator watchdog (min)",rigClockB:"Set radio clock",clock_ok:"Radio clock set:",clock_err:"Radio clock not set:",fbT:"Facebook",coffeeT:"Buy the author a coffee (buymeacoffee.com)",ft8Ret:"Back to CQ",ft8RetT:"When Auto TX is off: after a finished QSO (RR73/73) the program returns to CQ. When Auto TX is on it always returns to CQ (this toggle then has no effect).",cdn_PL:"Processor level (PROC LEVEL)",cdd_PL:"1 in digital modules (the radio rejects PL000); your value returns when the module is switched off.",fmFreq:"Frequency (MHz)",fmDirL:"Shift",fmShiftK:"Offset (kHz)",fmManual:"Manual",fmNeed:"Enable the FM 10 m module first.",fmBad:"Invalid value: frequency 28.000–29.700 MHz, offset 0–1000 kHz in steps of 10.",fmDir0:"none (simplex)",modeOnFm:"FM 10 m module on – radio settings saved, they return when you switch it off.",
 fmHint:"10 m repeaters (IARU R1): output 29.620–29.680 MHz, input 100 kHz lower. Enabling the module saves the radio settings (mode, frequency, direction, offset, tone); disabling it or leaving the tab restores them. The offset is written to the radio menu RPT SHIFT 28 MHz (EX010318) in 10 kHz steps – check in the radio menu that it shows the same value (e.g. 100 kHz), because the unit is not unambiguous in the manual. Nothing is transmitted – you transmit from the radio yourself."});
if($("fmCh")){
  const fmK=()=>+$("fmShiftK").value;
  function fmFill(){$("fmCh").innerHTML=FMCH.map((c,i)=>`<option value="${i}">${c.n}</option>`).join("")+`<option value="m">${esc(lx("fmManual"))}</option>`;$("fmCh").value=P.fmCh!=null?String(P.fmCh):"0";
    $("fmDir").innerHTML=[["0",lx("fmDir0")],["1","+"],["2","−"]].map(([v,n])=>`<option value="${v}">${esc(n)}</option>`).join("");$("fmDir").value=String(P.fmDir!=null?P.fmDir:0)}
  $("fmTone").innerHTML=CTCSS.map((t,i)=>`<option value="${i}">${t.toFixed(1)} Hz</option>`).join("");
  if(P.fmCh==null)P.fmCh="0";const c0=FMCH[+P.fmCh]||FMCH[0];
  if(P.fmF==null){P.fmF=(c0.f/1e6).toFixed(3);P.fmDir=c0.os;P.fmK=100}
  $("fmFreq").value=P.fmF;$("fmShiftK").value=P.fmK!=null?P.fmK:100;fmFill();window.langHooks.push(fmFill);
  $("fmTone").value=P.fmTone!=null?P.fmTone:12;$("fmEnc").checked=P.fmEnc!==false;
  const fmManual=()=>{P.fmCh="m";$("fmCh").value="m";fmSave()};
  const fmSave=()=>{P.fmF=$("fmFreq").value;P.fmDir=+$("fmDir").value;P.fmK=$("fmShiftK").value;P.fmCh=$("fmCh").value;P.fmTone=+$("fmTone").value;P.fmEnc=$("fmEnc").checked;save()};
  $("fmCh").onchange=()=>{const c=FMCH[+$("fmCh").value];if(c){$("fmFreq").value=(c.f/1e6).toFixed(3);$("fmDir").value=String(c.os);if(c.os)$("fmShiftK").value=100}fmSave()};
  for(const id of ["fmFreq","fmDir","fmShiftK"])$(id).addEventListener("change",fmManual);
  $("fmTone").onchange=fmSave;$("fmEnc").onchange=fmSave;
  const fmRead=()=>{for(const c of ["OS0;","CT0;","CN00;","EX010318;"])catSet(c)};
  $("fmRead").onclick=fmRead;
  // Ustaw radio: tylko gdy moduł FM włączony (wtedy ustawienia radia są zapamiętane i wrócą)
  window.fmApply=()=>{const f=Math.round(parseFloat(String($("fmFreq").value).replace(",","."))*1e6),dir=+$("fmDir").value,k=Math.round(fmK()),t=+$("fmTone").value||0,enc=$("fmEnc").checked;
    if(!(f>=28000000&&f<=29700000)||!(k>=0&&k<=1000&&k%10===0)||!(dir>=0&&dir<=2)){showToast(lx("fmBad"),true);return false}
    fmSave();
    const seq=["MD04;","FA"+String(f).padStart(9,"0")+";","OS0"+dir+";"];
    // Icom i Hamlib: odstęp przed kierunkiem – program liczy z niego częstotliwość nadawania; Yaesu: kolejność bez zmian
    if(dir)seq.splice(/\br-(ic|hamlib)/.test(document.body.className)?2:3,0,"EX010318"+String(k).padStart(4,"0")+";");
    seq.push("CN00"+String(t).padStart(3,"0")+";","CT0"+(enc?"2":"0")+";");
    if(!catSet(seq[0]))return false;seq.slice(1).forEach((s,i)=>setTimeout(()=>catSet(s),250*(i+1)));setTimeout(fmRead,250*(seq.length+1));return true};
  $("fmSet").onclick=()=>{if(v1.active!=="fm"){showToast(lx("fmNeed"),true);return}window.fmApply()};
  $("fmOn").onclick=()=>{if(!canTune()){showToast(L().cat_needed,true);return}window.fmWant=v1.active!=="fm";send({cmd:v1.active==="fm"?"modeExit":"modeEnter",value:"fm"})}}
function fmFromX(x){if(!$("fmInfo")||!x)return;const os={"0":"SIMPLEX","1":"+","2":"−"}[(x.OS0||"").slice(-1)]||"—",ct={"0":"OFF","1":"ENC/DEC","2":"ENC"}[(x.CT0||"").slice(-1)]||"—",tn=x.CN00?CTCSS[+x.CN00.slice(4)]:null;
  $("fmInfo").textContent=`OS ${os} · CTCSS ${ct}${tn?" "+tn.toFixed(1)+" Hz":""}${x.EX010318?" · "+(+x.EX010318.slice(8))+" kHz":""}`}
// 2.0.0: opis po ludzku – co moduł zmienia i jakie masz teraz ustawienia radia (wrócą po wyłączeniu)
const MDN={"1":"LSB","2":"USB","3":"CW-U","4":"FM","5":"AM","6":"RTTY-L","7":"CW-L","8":"DATA-L","9":"RTTY-U","A":"DATA-FM","B":"FM-N","C":"DATA-U","D":"AM-N","E":"PSK","F":"DATA-FM-N"};
const onoff=v=>v.slice(-1)==="1"?"ON":"OFF";
const CDESC={PL:v=>parseInt(v.slice(2),10)+"",MD0:v=>MDN[v.slice(3)]||v,EX010414:v=>(["MIC","USB","REAR","AUTO"][+v.slice(8)]||v),NB0:onoff,NR0:onoff,BC0:onoff,NA0:onoff,ST:onoff,PC:v=>parseInt(v.slice(2),10)+" W",BI:onoff,KR:onoff,EX020210:v=>v.slice(-1)==="0"?"TEXT":"MESSAGE",SD:v=>((parseInt(v.slice(2),10)-3)*100)+" ms"};
const LIVE={MD0:()=>rig&&rig.md?"MD0"+rig.md:"",PC:()=>rig&&rig.power>0?"PC"+String(rig.power).padStart(3,"0"):""};
function renderConfHuman(){const x=(rig&&rig.x)||{};
  const head=[lx("cdhSet"),lx("cdhYours"),lx("cdhMod")];
  const rows=Object.keys(confData).sort().map(k=>{const d=CDESC[k],v=confData[k],live=(LIVE[k]?LIVE[k]():x[k])||"";
    const f=s=>s?(d?d(s):s):"—";return `<tr><td>${esc(d?lx("cdn_"+k):k)}</td><td class="mono">${esc(f(live))}</td><td><b class="mono">${esc(f(v))}</b><div class="d">${esc(d?lx("cdd_"+k):"")}</div></td></tr>`});
  rows.push(`<tr><td>VFO</td><td class="mono">${rig&&rig.fa?esc(fmtVFO(rig.fa)):"—"}</td><td><b>${esc(lx("cdnPlan"))}</b><div class="d">${esc(lx("cddPlan"))}</div></td></tr>`);
  rows.push(`<tr><td>MIC GAIN / AMC</td><td class="mono">${esc([x.MG,x.AO].map(s=>s?parseInt(s.slice(2),10):"—").join(" / "))}</td><td><b>${esc(lx("cdnKeep"))}</b><div class="d">${esc(lx("cddKeep"))}</div></td></tr>`);
  $("confHuman").innerHTML=`<tr>${head.map(h=>`<th>${esc(h)}</th>`).join("")}</tr>`+rows.join("")}
function renderConf(){renderConfHuman();$("confTable").innerHTML=Object.keys(confData).sort().map(k=>`<tr><td><input value="${esc(k)}" data-ck></td><td><input value="${esc(confData[k])}" data-cv class="mono"></td><td><button class="btn sm" data-del>✕</button></td></tr>`).join("")}
$("confTable").addEventListener("click",e=>{if(e.target.dataset.del!=null){e.target.closest("tr").remove()}});
$("confAdd").onclick=()=>{$("confTable").insertAdjacentHTML("beforeend",`<tr><td><input data-ck placeholder="opis"></td><td><input data-cv class="mono" placeholder="np. NB00"></td><td><button class="btn sm" data-del>✕</button></td></tr>`)};
$("confSave").onclick=()=>{const conf={};$("confTable").querySelectorAll("tr").forEach(tr=>{const k=tr.querySelector("[data-ck]").value.trim(),v=tr.querySelector("[data-cv]").value.trim();if(k&&v)conf[k]=v});send({cmd:"modeConf",value:confMode,conf});showToast(lx("saved"))};
$("confDef").onclick=()=>send({cmd:"modeConf",value:confMode});

// ---------------- Ustawienia: kopie ustawień radia ----------------
$("bkNow").onclick=()=>send({cmd:"backupNow"});
$("bkList").addEventListener("click",async e=>{const b=e.target.closest("[data-bk]");if(!b)return;if(await confirmBox(lx("cfRestT"),lx("cfRestD")+" "+b.dataset.bk))send({cmd:"backupRestore",value:b.dataset.bk,confirm:true})});

// ---------------- Kontakt ----------------
$("coffeeBtn").onclick=()=>{coffeeHit();send({cmd:"openUrl",value:window.coffeeURL()})};
$("ctMail").onclick=()=>{const s=$("ctSubj").value||"sTRXdr – uwagi",b=$("ctMsg").value||"";location.href="mailto:sq9tn.cq@gmail.com?subject="+encodeURIComponent(s)+"&body="+encodeURIComponent(b)};
$("ctDiag").onclick=()=>send({cmd:"diagText"});

// ---------------- Kreator pierwszego uruchomienia ----------------
const wz={i:0,shown:false};
const WZ=()=>{const pl=P.lang==="pl";return [
 {t:pl?"Witaj w sTRXdr":"Welcome to sTRXdr",h:()=>`<p>${pl?"Kilka kroków: język, Twoja stacja, audio z radia, mikrofon, telefon. Wszystko można zmienić później w ⚙ Ustawieniach.":"A few steps: language, your station, radio audio, microphone, phone. Everything can be changed later in ⚙ Settings."}</p>
   <p><span class="seg" id="wzLang"><button data-v="pl" class="${pl?"on":""}">Polski</button><button data-v="en" class="${pl?"":"on"}">English</button></span></p>`,
  init:()=>{$("wzLang").onclick=e=>{const b=e.target.closest("button");if(b){P.lang=b.dataset.v;save();applyLang();wzShow()}}}},
 {t:pl?"Twoja stacja":"Your station",h:()=>`<div class="form"><label><span>${lx("myCall")}</span><input id="wzCall" class="mono" value="${esc(myCall())}"></label><label><span>${lx("myGrid")}</span><input id="wzGrid" class="mono" value="${esc(myGrid())}"></label><label><span>${lx("myName")}</span><input id="wzName" value="${esc((serverCfg&&serverCfg.station&&serverCfg.station.name)||"")}"></label></div>`,
  done:()=>send({cmd:"lookupCfg",lk:{Call:$("wzCall").value.trim().toUpperCase(),Grid:$("wzGrid").value.trim().toUpperCase(),Name:$("wzName").value.trim()}})},
 {t:pl?"Dźwięk z radia":"Radio audio",h:()=>`<p class="mini">${pl?"Wejście: „Mikrofon (USB Audio CODEC)” to odbiór z radia. Wyjście: Twoje głośniki lub słuchawki.":"Input: “Microphone (USB Audio CODEC)” is the radio receive audio. Output: your speakers or headphones."}</p>
   <div class="form"><label><span>${lx("rxIn")}</span><select id="wzIn"></select></label><label><span>${lx("rxOut")}</span><select id="wzOut"></select></label></div>`,
  init:async()=>{await refreshDevices(true);fillSel("wzIn",devs.inputs,pickDev(devs.inputs,P.aIn),[["",lx("auto")]]);fillSel("wzOut",devs.outputs,P.aOut,[["",lx("sysDef")]])},
  done:()=>{P.aIn=$("wzIn").value;P.aOut=$("wzOut").value;rememberDev("aIn");rememberDev("aOut");P.aAuto=true;save();startRx()}},
 {t:pl?"Mikrofon komputera (nadawanie)":"PC microphone (transmit)",h:()=>`<p class="mini">${pl?"Wybierz mikrofon komputera i wyjście do radia (USB Audio CODEC). Nadawanie z programu włączysz osobno w Ustawienia → Nadawanie (domyślnie wyłączone).":"Pick the PC microphone and the output to the radio (USB Audio CODEC). Transmitting from the program is enabled separately in Settings → Transmit (off by default)."}</p>
   <div class="form"><label><span>${lx("txMic")}</span><select id="wzMic"></select></label><label><span>${lx("txOut")}</span><select id="wzTxOut"></select></label></div>`,
  init:()=>{const mics=devs.inputs.filter(d=>!S710A.isRadioCodec(d.label));fillSel("wzMic",devs.inputs,P.txMic||(mics[0]&&mics[0].deviceId)||"",[["none",lx("noMic")]]);fillSel("wzTxOut",devs.outputs,pickDev(devs.outputs,P.txOut),[["",lx("none")]])},
  done:()=>{P.txMic=$("wzMic").value;P.txOut=$("wzTxOut").value;rememberDev("txMic");rememberDev("txOut");save()}},
 {t:pl?"Telefon i dostęp zdalny":"Phone and remote access",h:()=>`<p>${pl?"Telefon, tablet albo drugi laptop otwierają program w przeglądarce Chrome. W domu: Ustawienia → Telefon / Internet → zezwól i ustaw PIN. Przez Internet: Tailscale.":"Phone, tablet or a second laptop open the program in Chrome. At home: Settings → Phone / Internet → allow and set a PIN. Over the Internet: Tailscale (see the PDF manual)."}</p>`},
 {t:pl?"Gotowe":"Done",h:()=>`<p>${pl?"Najedź myszą na dowolny element i poczekaj 2 s – pojawi się opis. Za chwilę otworzą się Ustawienia → Radio: wybierz swoje radio.":"Hover over any control for 2 s to see a description. Settings → Radio opens next: choose your radio."}</p>`}]};
function wzOpen(){wz.shown=true;wz.i=0;$("wizard").classList.add("on");wzShow()}
async function wzShow(){const st=WZ()[wz.i];$("wzBody").innerHTML=`<h3>${esc(st.t)}</h3>`+st.h();$("wzPrev").style.visibility=wz.i?"":"hidden";$("wzNext").textContent=wz.i===WZ().length-1?lx("wzDone"):"→";if(st.init)await st.init()}
$("wzNext").onclick=()=>{const st=WZ()[wz.i];if(st.done)st.done();if(wz.i===WZ().length-1){wzClose();return}wz.i++;wzShow()};
$("wzPrev").onclick=()=>{if(wz.i){wz.i--;wzShow()}};
function wzClose(){$("wizard").classList.remove("on");send({cmd:"firstRunDone"});if(!wz.radioShown)setTimeout(openRadioSettings,300)}
$("wzClose").onclick=wzClose;

// ---------------- Wiadomości z serwera ----------------
const onMsg0=window.onMsg;
window.onMsg=m=>{onMsg0&&onMsg0(m);
  switch(m.type){
    case "config":fillV1Cfg(m.config);fillSec(m.config);break;
    case "mode":{const was=v1.active;setActive(m.active);if(m.active&&m.active!==was)showToast(lx(m.active==="cw"?"modeOnCw":m.active==="sstv"?"modeOnSstv":m.active==="fm"?"modeOnFm":m.active==="wx"?"modeOnWx":"modeOnFt8").replace(m.active==="ft4"?/FT8(?!\s*conf)/:/^$/,"FT4"));else if(!m.active&&was)showToast(lx("modeOff"));if(isFT(m.active))send({cmd:"ft8State"});if(m.active==="fm"&&was!=="fm"&&window.fmWant&&window.fmApply){window.fmWant=false;setTimeout(window.fmApply,300)}break}
    case "cwRx":cwRx(m);break;
    case "cwSent":cwSent(m);break;
    case "toast":if(m.code==="ptt_err"||m.code==="cw_err")cwQStop();break;
    case "ft8":ft8Decodes(m);break;
    case "ft8st":ft8St(m.st);break;
    case "lookup":renderLk(m.info);cwSpotLk(m.info);break;
    case "dupe":if(m.call===($("lgCall").value||"").trim().toUpperCase()){if(m.info&&!(lkCur&&lkCur.call===m.call))renderLk(m.info);/* dane z „lookup” są pełniejsze (QRZ, stopnie) */if(m.dupe){$("lgDupe").innerHTML=`<b class="dupeT">DUPE</b> ${esc(m.call)} (${esc($("ctSel").selectedOptions[0]?$("ctSel").selectedOptions[0].textContent:"")})`;$("lgCall").classList.add("dupe")}
      if(v1Contest()&&m.serial&&$("lgEs").dataset.auto==="1"){const c=contests.find(x=>x.id===v1Contest());if(c&&c.serial)$("lgEs").value=String(m.serial).padStart(3,"0")}}break;
    case "contests":contests=m.list||[];ctCur=m.cur||{};renderContests();break;
    case "contestCur":ctCur=m.cur||{};renderContests();break;
    case "modeConf":if(m.mode===confMode){confData=m.conf||{};renderConf()}break;
    case "backups":$("bkList").innerHTML=(m.list||[]).map(n=>`<div class="bk"><span class="mono">${esc(n)}</span><span class="sp"></span><button class="btn sm warn" data-bk="${esc(n)}">${lx("restore")}</button></div>`).join("")||"—";break;
    case "cwChat":cwChatRestore(m.chat);break;
    case "swrBegin":swrBand=[m.f0,m.f1];swrN=m.n||0;swrPts=[];drawSwr();break;
    case "swrPoint":swrPts.push(m.p);if(m.p.n)swrN=m.p.n;drawSwr();break;
    case "swrDone":swrUp();if(m.points&&m.points.length)swrPts=m.points;drawSwr();if(m.err)showToast("SWR: "+m.err,true);break;
    case "diagText":if($("modal").classList.contains("on")&&P.setTab==="diag")$("diagRaw").textContent=m.text;
      if(P.setTab==="about"){navigator.clipboard&&navigator.clipboard.writeText(m.text).then(()=>{$("ctInfo").textContent=lx("copied")}).catch(()=>{$("ctMsg").value+=(($("ctMsg").value?"\n\n":"")+m.text)})}break;
    case "tone":host.tone(m.on,m.hz);break;
    case "focus":window.focus();break;
    case "diagPath":if($("diagPathInfo"))$("diagPathInfo").textContent=m.path||"";break;
    case "packLogs":if($("packLogsInfo"))$("packLogsInfo").textContent=m.path||"";if(m.info)logMail(m);else if(m.path)showToast(m.path);break;
  }};
const onBin0=window.onBin;
window.onBin=(t,buf)=>{if(t===0x54){host.ft8Play(buf,send);return}onBin0&&onBin0(t,buf)};
const onWsOpen0=window.onWsOpen;
window.onWsOpen=()=>{onWsOpen0&&onWsOpen0();send({cmd:"contests"});send({cmd:"getConfig"});send({cmd:"ft8State"});send({cmd:"cwChatGet"})};

// ---------------- Czas lokalny obok UTC ----------------
setInterval(()=>{$("loc").textContent=fmtHM(new Date(),{utc:false,sec:true})},1000);
applyLang();
setInterval(()=>{if(window.__errs&&__errs.length)document.body.dataset.errs=__errs.slice(0,8).join(" | ")},2000);
// Zrzuty ekranu do instrukcji: #tab=cw / #set=diag / #mode=ft8 (tylko gdy w adresie)
setTimeout(()=>{const h=new URLSearchParams(location.hash.slice(1));
  if(h.get("tab")){const b=document.querySelector(`#sideTabs button[data-v="${h.get("tab")}"]`);b&&b.click()}
  if(h.get("set")){$("setBtn").click();setTimeout(()=>{const b=document.querySelector(`#setTabs button[data-v="${h.get("set")}"]`);b&&b.click()},100)}
  if(h.get("mode"))setActive(h.get("mode"));},1500);

// 1.0.3: druga linia paska widma zawsze w jednej linii – gdy po zagęszczeniu (v1.css) nadal się nie mieści,
// całość jest proporcjonalnie pomniejszana (zoom), nigdy nie zawija się ani nie ucina.
(function(){const b=$("specBar2");if(!b)return;let pend=0;
  const fit=()=>{pend=0;b.style.zoom="";let z=1;for(let i=0;i<5&&b.scrollWidth>b.clientWidth+1;i++){z=Math.max(.5,z*b.clientWidth/b.scrollWidth*0.99);b.style.zoom=z}};
  const req=()=>{if(!pend)pend=requestAnimationFrame(fit)};
  new ResizeObserver(req).observe(b.parentElement);
  new MutationObserver(req).observe(b,{subtree:true,childList:true,characterData:true});
  window.addEventListener("resize",req);req()})();

function cwTitles(){$("cwExp").title=lx("cwExp");$("cwClrChat").title=lx("cwClrChat")}
{const al=window.applyLang;window.applyLang=function(){const r=al.apply(this,arguments);try{cwTitles()}catch(e){}return r}}cwTitles();
cwModeUpd();$("cqRs").value=$("cqRs").value||"599";
// 1.1.0: po przełączeniu języka – treści rysowane przez ten moduł
langHooks.push(()=>{renderMacros();renderFt8Macros()},()=>{if(typeof contests!=="undefined"&&contests.length)renderContests()},
  ()=>document.querySelectorAll("#txEq option").forEach(o=>{if(o.value==="0"&&/^(WYŁ|OFF)$/.test(o.textContent))o.textContent=lx("offW")}),
  ()=>document.querySelectorAll("#bkList [data-bk]").forEach(b=>b.textContent=lx("restore")),
  ()=>document.querySelectorAll("#cwChat .cwsep").forEach(d=>{if(d._e)d.textContent=cwSepText(d._e,P.lang==="pl"?"pl":"en")}),
  ()=>document.querySelectorAll("#cwChat .cwmsg").forEach(d=>{if(d._t==null)return;const sm=d.querySelector("small");d.innerHTML=cwFmt(d._t)+(sm?sm.outerHTML:"")}),
  ()=>cwTitles(),()=>cwQsoRender(),()=>{if(lkCur)renderLk(lkCur)},()=>{const c=($("lgCall").value||"").trim();if(c&&window.v1Lookup)v1Lookup(c)});

// 3.0.2: CW na FTDX101D/FTDX10 przez DTR drugiego portu – komunikaty z instrukcją (polecenie Tomasza)
Object.assign(T.pl,{cw_port_none:"Port CW: — Wybierz w ustawieniach Port CW – drugi port radia (Standard COM)",cw_port_open:"Port CW: {p} Nie można otworzyć portu {p} – zamknij inne programy używające tego portu",cw_pckey:"PC KEYING: DTR Włącz w menu radia PC KEYING = DTR: [FUNC] → CW SETTING → MODE CW → PC KEYING → DTR. Jeśli radio pracuje też z innymi programami, po skończonej pracy w sTRXdr wyłącz PC KEYING (OFF). Jeśli używasz tylko sTRXdr, może zostać włączone."});
Object.assign(T.en,{cw_port_none:"CW port: — Select the CW port in Settings – the radio's second port (Standard COM)",cw_port_open:"CW port: {p} Cannot open port {p} – close other programs using this port",cw_pckey:"PC KEYING: DTR Set PC KEYING = DTR in the radio menu: [FUNC] → CW SETTING → MODE CW → PC KEYING → DTR. If the radio is also used with other programs, turn PC KEYING off (OFF) when you finish working in sTRXdr. If you use only sTRXdr, it can stay on."});
