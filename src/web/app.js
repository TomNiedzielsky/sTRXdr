"use strict";
// ---------------- Teksty PL / ENG + pomoc ----------------
const T={
pl:{title:"widmo SDR",source:"Źródło",dark:"Ciemny",light:"Jasny",quit:"Zakończ",mode:"Emisja",scopemode:"Tryb widma",range:"Zakres",smeter:"S-metr (surowy)",
off:"WYŁ",reset:"Reset",avg:"Uśrednianie",low:"Małe",high:"Duże",levels:"Poziomy",manual:"Ręcznie",floor:"Dół",top:"Góra",
fps:"ramek/s",frames:"ramki",sync:"utraty synchr.",reopens:"ponowne otwarcia",readerr:"błędy odczytu",short:"niepełne odczyty",
dump:"Zapisz surowe ramki (300)",dumping:"Zapisuję… zostało",saved:"Zapisano:",ro:"Tylko odczyt — program nic nie wysyła do radia.",
approx:"Tryb CURSOR nieobsługiwany – ustaw FIX lub CENTER (program przełącza radio na CENTER).",fixedNote:"Tryb FIXED: oś z bloku parametrów (niepotwierdzone).",
noconn:"Brak połączenia z programem. Czy okno konsoli „sTRXdr” jest otwarte?",
sim:"dane symulowane",rec:"nagranie z pliku",level:"poziom",units:"jedn. radia 0–255",
st:{"sdr-wrongdriver":"RTL-SDR: zły sterownik (DVB-T)","sdr-nodevice":"RTL-SDR: nie widzę odbiornika","sdr-busy":"RTL-SDR zajęty przez inny program","sdr-bind":"Port rtl_tcp zajęty","sdr-openfail":"rtl_tcp: błąd otwarcia RTL-SDR","sdr-limit":"rtl_tcp zatrzymany","sdr-missing":"Brak dołączonego rtl_tcp","sdr-nohf":"Ten SDR nie odbiera KF",ok:"Odbieram widmo z radia",opened:"FT4222 otwarty, czekam na pierwsze ramki…",replay:"Odtwarzanie zrzutu z pliku",none:"Widmo wyłączone",sweep:"Sweep S-metrem",sdr:"Widmo z SDR",icscope:"Widmo CI-V (IC-7300)",icscope_nodata:"Brak danych widma z IC-7300",
sync_lost:"Utrata synchronizacji — odzyskuję…",stalled:"Strumień stanął — ponownie otwieram FT4222…",no_frames:"FT4222 otwarty, ale nie przychodzą poprawne ramki",
bad_frame:"Ramka z błędnym blokiem parametrów",acc:"Widmo z płytki ACC: czekam na dane",acc_port:"Widmo z płytki ACC: wybierz port płytki w Ustawienia → Radio",acc_radio:"To port radia, nie płytki – wybierz inny w Ustawienia → Radio",acc_open:"Nie mogę otworzyć portu płytki ACC",acc_nodata:"Płytka ACC nic nie wysyła: sprawdź, czy radio jest włączone, kabel i gniazdo USB płytki",acc_bad:"Płytka ACC wysyła dane w innym formacie: sprawdź wybór płytki w Ustawienia → Radio",pick_radio:"Wybierz swoje radio: ⚙ Ustawienia → Radio → Zapisz i zastosuj",dll_missing:"Brak biblioteki LibFT4222-64.dll",lin_lib:"Brak biblioteki libft4222.so (Linux)",mac_lib:"Brak biblioteki libft4222.dylib (macOS)",lin_usb:"Brak uprawnień do FT4222 (Linux, reguła udev)",dll_32bit:"Zła (32-bitowa) wersja LibFT4222",dll_bad:"Nieprawidłowa wersja biblioteki FTDI",
d2xx_missing:"Brak sterownika FTDI D2XX (ftd2xx.dll)",dev_none:"Nie widzę układu FT4222 w radiu",dev_busy:"FT4222 jest zajęty przez inny program",spi_init:"Nie udało się ustawić SPI w FT4222",
read_err:"Błędy odczytu z FT4222",not_windows:"Odczyt widma FT4222 działa w Windows, Linuksie x86_64 i macOS",replay_err:"Nie mogę odczytać pliku zrzutu",dump_err:"Nie mogę zapisać zrzutu"}},
en:{title:"SDR scope",source:"Source",dark:"Dark",light:"Light",quit:"Quit",mode:"Mode",scopemode:"Scope mode",range:"Range",smeter:"S-meter (raw)",
off:"OFF",reset:"Reset",avg:"Averaging",low:"Low",high:"High",levels:"Levels",manual:"Manual",floor:"Floor",top:"Top",
fps:"frames/s",frames:"frames",sync:"sync losses",reopens:"re-opens",readerr:"read errors",short:"short reads",
dump:"Save raw frames (300)",dumping:"Saving… left",saved:"Saved:",ro:"Read-only — nothing is sent to the radio.",
approx:"CURSOR mode not supported – set FIX or CENTER (the program switches the radio to CENTER).",fixedNote:"FIXED mode: axis from the parameter block (unverified).",
noconn:"No connection to the program. Is the “sTRXdr” console window open?",
sim:"simulated data",rec:"recorded file",level:"level",units:"radio units 0–255",
st:{"sdr-wrongdriver":"RTL-SDR: wrong driver (DVB-T)","sdr-nodevice":"RTL-SDR: receiver not found","sdr-busy":"RTL-SDR busy (another program)","sdr-bind":"rtl_tcp port busy","sdr-openfail":"rtl_tcp: cannot open RTL-SDR","sdr-limit":"rtl_tcp stopped","sdr-missing":"Bundled rtl_tcp missing","sdr-nohf":"This SDR has no HF",ok:"Receiving the radio scope",opened:"FT4222 opened, waiting for the first frames…",replay:"Replaying a capture file",none:"Scope off",sweep:"S-meter sweep",sdr:"SDR scope",icscope:"CI-V scope (IC-7300)",icscope_nodata:"No scope data from IC-7300",
sync_lost:"Sync lost — recovering…",stalled:"Stream stalled — re-opening FT4222…",no_frames:"FT4222 opened, but no valid frames arrive",
bad_frame:"Frame with a bad parameter block",acc:"Spectrum from the ACC board: waiting for data",acc_port:"Spectrum from the ACC board: choose the board's port in Settings → Radio",acc_radio:"This is the radio's port, not the board's – choose another one in Settings → Radio",acc_open:"Cannot open the ACC board's port",acc_nodata:"The ACC board sends nothing: check that the radio is on, the cable and the board's USB socket",acc_bad:"The ACC board sends data in another format: check the board selected in Settings → Radio",pick_radio:"Choose your radio: ⚙ Settings → Radio → Save and apply",dll_missing:"LibFT4222-64.dll library not found",lin_lib:"libft4222.so library not found (Linux)",mac_lib:"libft4222.dylib library not found (macOS)",lin_usb:"No permission for the FT4222 (Linux, udev rule)",dll_32bit:"Wrong (32-bit) LibFT4222 version",dll_bad:"Wrong FTDI library version",
d2xx_missing:"FTDI D2XX driver (ftd2xx.dll) not found",dev_none:"FT4222 chip in the radio not found",dev_busy:"FT4222 is in use by another program",spi_init:"Could not set up SPI on the FT4222",
read_err:"FT4222 read errors",not_windows:"FT4222 scope reading works on Windows, Linux x86_64 and macOS",replay_err:"Cannot read the capture file",dump_err:"Cannot write the capture"}}
};
Object.assign(T,window.TX||{}); // 2.2.2: DE/AR/RU/IT/FR/ES/PT z i18n.js
// i18nLink: słowniki nowych języków dziedziczą po ENG (klucz dopisany później w ENG → ENG zamiast pustego napisu)
function i18nLink(){for(const l in T){if(l==="pl"||l==="en")continue;const d=T[l];if(Object.getPrototypeOf(d)!==T.en)Object.setPrototypeOf(d,T.en);
  for(const k in T.en){const e=T.en[k];if(e&&typeof e==="object"&&Object.prototype.hasOwnProperty.call(d,k)&&Object.getPrototypeOf(d[k])!==e)Object.setPrototypeOf(d[k],e)}}}
const ZIP="https://ftdichip.com/wp-content/uploads/2025/06/LibFT4222-v1.4.8.zip";
const PAGE="https://ftdichip.com/products/ft4222h/#tab-downloads_tab";
const D2XX="https://ftdichip.com/drivers/d2xx-drivers/";
let helpLast=""; // ostatnia treść okna pomocy (bez przerysowania co 0,5 s)
function helpHTML(code,lang,dir){
  const pl=lang==="pl";
  const dllSteps=pl?`<p><b>Najprościej:</b> pobierz i rozpakuj LibFT4222, potem ⚙ Ustawienia → Radio → <b>Wskaż folder z bibliotekami FTDI</b> (program sam znajdzie i sprawdzi pliki).</p><ol>
<li>Pobierz zip biblioteki <b>LibFT4222 dla Windows</b> (wersja 1.4.8), bezpośrednio: <a href="${ZIP}" target="_blank">LibFT4222-v1.4.8.zip</a>. Lista na stronie FTDI (zakładka <i>Downloads</i> → „LibFT4222 Windows Library”): <a href="${PAGE}" target="_blank">${PAGE}</a>.</li>
<li>Rozpakuj archiwum (np. prawy przycisk → Wypakuj wszystkie).</li>
<li>Z folderu <code>LibFT4222-v1.4.8\\imports\\LibFT4222\\dll\\amd64</code> skopiuj plik <code>LibFT4222-64.dll</code> do folderu programu <code>C:\\Program Files\\sTRXdr</code> (tam, gdzie leży <code>sTRXdr.exe</code>; u Ciebie: <code>${dir}</code>) ${openDirBtn(pl)}. Albo w instalatorze wskaż ten plik przyciskiem <b>Wskaż plik…</b> — instalator sam skopiuje go do Program Files.</li>
<li>Kliknij <b>RADIO</b> u góry (albo poczekaj 3 s — program sam spróbuje ponownie).</li></ol>`:`<p><b>Easiest:</b> download and unpack LibFT4222, then ⚙ Settings → Radio → <b>Pick the folder with FTDI libraries</b> (files are found and checked automatically).</p><ol>
<li>Download the <b>LibFT4222 for Windows</b> zip (version 1.4.8), direct file: <a href="${ZIP}" target="_blank">LibFT4222-v1.4.8.zip</a>. Official list (Downloads → “LibFT4222 Windows Library”): <a href="${PAGE}" target="_blank">${PAGE}</a>.</li>
<li>Unpack the archive.</li>
<li>From <code>LibFT4222-v1.4.8\\imports\\LibFT4222\\dll\\amd64</code> copy <code>LibFT4222-64.dll</code> into the program folder <code>C:\\Program Files\\sTRXdr</code> (where <code>sTRXdr.exe</code> is; on this PC: <code>${dir}</code>) ${openDirBtn(pl)}. Or pick that file in the installer with <b>Pick file…</b> — the installer copies it into Program Files.</li>
<li>Click <b>RADIO</b> (it also retries every 3 s).</li></ol>`;
  const H={
  dll_missing:dllSteps,
  lin_lib:pl?`<ol><li>Pobierz <b>LibFT4222 dla Linuksa</b> (plik „libft4222-linux-….zip”) ze strony FTDI: <a href="${PAGE}" target="_blank">${PAGE}</a>.</li><li>Rozpakuj archiwum i plik .tgz w środku.</li><li>⚙ Ustawienia → Radio → <b>Wskaż folder z bibliotekami FTDI</b> – wskaż rozpakowany folder (program weźmie <code>build-x86_64/libft4222.so.…</code>).</li><li>Program ponawia próbę co 3 s.</li></ol>`:`<ol><li>Download <b>LibFT4222 for Linux</b> (“libft4222-linux-….zip”) from FTDI: <a href="${PAGE}" target="_blank">${PAGE}</a>.</li><li>Unpack the archive and the .tgz inside it.</li><li>⚙ Settings → Radio → <b>Pick the folder with FTDI libraries</b> – pick the unpacked folder (the program takes <code>build-x86_64/libft4222.so.…</code>).</li><li>Retrying every 3 s.</li></ol>`,
  lin_usb:(pl?`<p>Układ FT4222 jest widoczny, ale Linux nie daje programowi dostępu do USB (⚙ Ustawienia → Problemy → „Linux: brak dostępu…”). Reguła udev, plik <code>/etc/udev/rules.d/99-strxdr.rules</code>:</p>`:`<p>The FT4222 is visible, but Linux gives the program no USB access (⚙ Settings → Troubleshooting → “Linux: no access…”). udev rule, file <code>/etc/udev/rules.d/99-strxdr.rules</code>:</p>`)+`<pre>SUBSYSTEM=="usb", ATTRS{idVendor}=="0403", ATTRS{idProduct}=="601c", MODE="0660", GROUP="plugdev", TAG+="uaccess"</pre><p>sudo udevadm control --reload-rules &amp;&amp; sudo udevadm trigger</p>`,
  mac_lib:pl?`<ol><li>Pobierz <b>LibFT4222 dla macOS</b> (plik „LibFT4222-mac-….zip”) ze strony FTDI: <a href="${PAGE}" target="_blank">${PAGE}</a>, a w niej także <code>libftd2xx.dylib</code> (D2XX dla macOS).</li><li>Rozpakuj archiwum.</li><li>⚙ Ustawienia → Radio → <b>Wskaż folder z bibliotekami FTDI</b> – wskaż rozpakowany folder (program weźmie <code>libft4222.…dylib</code> i <code>libftd2xx.…dylib</code>).</li><li>Program ponawia próbę co 3 s.</li></ol>`:`<ol><li>Download <b>LibFT4222 for macOS</b> (“LibFT4222-mac-….zip”) from FTDI: <a href="${PAGE}" target="_blank">${PAGE}</a>, together with <code>libftd2xx.dylib</code> (D2XX for macOS).</li><li>Unpack the archive.</li><li>⚙ Settings → Radio → <b>Pick the folder with FTDI libraries</b> – pick the unpacked folder (the program takes <code>libft4222.…dylib</code> and <code>libftd2xx.…dylib</code>).</li><li>Retrying every 3 s.</li></ol>`,
  dll_32bit:pl?`<p>W folderze jest 32-bitowa wersja biblioteki (z katalogu <code>i386</code>). Ten program jest 64-bitowy.</p>`+dllSteps:`<p>A 32-bit library (from <code>i386</code>) was found; this program is 64-bit.</p>`+dllSteps,
  dll_bad:pl?`<p>Biblioteka nie ma potrzebnych funkcji — pobierz aktualną wersję.</p>`+dllSteps:`<p>The library lacks required functions — get the current version.</p>`+dllSteps,
  d2xx_missing:pl?`<ol><li>Zainstaluj sterownik <b>FTDI D2XX</b> (instalator „CDM… setup executable”): <a href="${D2XX}" target="_blank">${D2XX}</a>, albo zainstaluj pakiet sterowników USB radia ze strony producenta.</li>
<li>Albo skopiuj <code>ftd2xx.dll</code> z paczki LibFT4222 (<code>imports\\ftd2xx\\dll\\amd64</code>) do folderu programu <code>${dir}</code> ${openDirBtn(pl)}.</li>
<li>Kliknij <b>RADIO</b>.</li></ol>`:`<ol><li>Install the <b>FTDI D2XX</b> driver: <a href="${D2XX}" target="_blank">${D2XX}</a> (or the radio maker's USB driver pack),</li><li>or copy <code>ftd2xx.dll</code> from the LibFT4222 package into <code>${dir}</code> ${openDirBtn(pl)}.</li><li>Click <b>RADIO</b>.</li></ol>`,
  dev_none:pl?`<ol>
<li>Radio włączone i połączone kablem USB bezpośrednio z komputerem (najlepiej bez huba, dobry kabel).</li>
<li>W radiu: <b>MENU → OPERATION SETTING → GENERAL → SCU-LAN10 = ON</b>.</li>
<li><b>Wyłącz i włącz radio</b>, a potem <b>wypnij i wepnij kabel USB</b> (bez tego układ się nie pojawia).</li>
<li>W Menedżerze urządzeń Windows (Win+X → Menedżer urządzeń) w „Kontrolery uniwersalnej magistrali szeregowej” powinno być urządzenie <b>FT4222</b> / <code>USB\\VID_0403&amp;PID_601C</code>. Jeśli ma żółty wykrzyknik — zainstaluj sterownik FTDI D2XX: <a href="${D2XX}" target="_blank">${D2XX}</a>.</li>
<li>Firmware radia co najmniej: MAIN 01-11, DISPLAY 01-08, DSP 01-01, SDR 01-04.</li>
<li>Program sam ponawia próbę co 2 s.</li></ol>`:`<ol><li>Radio on, USB connected directly (no hub, good cable).</li><li>Radio: <b>MENU → OPERATION SETTING → GENERAL → SCU-LAN10 = ON</b>.</li><li><b>Power-cycle the radio</b>, then <b>unplug and replug USB</b>.</li><li>Device Manager should show <b>FT4222</b> / <code>USB\\VID_0403&amp;PID_601C</code>; if it has a warning sign, install the FTDI D2XX driver: <a href="${D2XX}" target="_blank">${D2XX}</a>.</li><li>Firmware at least MAIN 01-11, DISPLAY 01-08, DSP 01-01, SDR 01-04.</li><li>Retrying every 2 s.</li></ol>`,
  dev_busy:pl?`<ol><li>Zamknij inne programy, które czytają widmo: <b>wfview, 710 Console, Station Master, QSO Director, n1mm-scope-bridge, MRRC</b> — tylko jeden program naraz może mieć otwarty FT4222.</li><li>Sprawdź, czy nie działa druga kopia tego programu (inne okno konsoli).</li><li>W razie potrzeby wypnij i wepnij USB. Program ponawia próbę co 2 s.</li></ol>`:`<ol><li>Close other programs using the scope: wfview, 710 Console, Station Master, QSO Director, n1mm-scope-bridge, MRRC — only one can open the FT4222.</li><li>Check for a second copy of this program.</li><li>Replug USB if needed. Retrying every 2 s.</li></ol>`,
  spi_init:pl?`<ol><li>Wypnij i wepnij USB, ewentualnie wyłącz i włącz radio.</li><li>Upewnij się, że masz LibFT4222 w wersji 1.4.8 (64-bit).</li></ol>`:`<ol><li>Replug USB / power-cycle the radio.</li><li>Use LibFT4222 1.4.8 (64-bit).</li></ol>`,
  no_frames:pl?`<ol><li>Sprawdź wersje firmware (MAIN ≥ 01-11, DISPLAY ≥ 01-08, DSP ≥ 01-01, SDR ≥ 01-04) i czy <b>SCU-LAN10 = ON</b>.</li><li>Wyłącz i włącz radio, przepnij USB.</li><li>Kliknij <b>Zapisz surowe ramki</b> na dole i wyślij mi plik <code>zrzut-widma-….raw</code> oraz <code>sTRXdr.log</code> z folderu programu — przeanalizuję, co przychodzi.</li></ol>`:`<ol><li>Check firmware versions and SCU-LAN10 = ON.</li><li>Power-cycle, replug USB.</li><li>Click <b>Save raw frames</b> and send the .raw file and sTRXdr.log.</li></ol>`,
  read_err:pl?`<ol><li>Wypnij i wepnij USB (spróbuj innego portu i kabla, bez huba).</li><li>Program sam ponownie otworzy urządzenie.</li></ol>`:`<ol><li>Replug USB (other port/cable, no hub).</li><li>The program re-opens the device itself.</li></ol>`,
  not_windows:pl?`<p>Ta wersja czyta radio tylko pod Windows 10/11. Tutaj działa tylko odtwarzanie zrzutu.</p>`:`<p>This build reads the radio on Windows 10/11 only. Only replay works here.</p>`,
  replay_err:"",dump_err:""};
  // 2.0.0 (t510): dołączony rtl_tcp – kreator Zadig i komunikaty; przyciski obsługuje helpBox (data-zadig / data-retry)
  const rtT=pl?"Sprawdź ponownie":"Check again", zdT=pl?"Uruchom Zadig":"Run Zadig";
  const RB=`<div class="row" style="gap:8px;margin-top:8px"><button class="btn" data-retry>${rtT}</button></div>`;
  const ZB=`<div class="row" style="gap:8px;margin-top:8px"><button class="btn warn" data-zadig>${zdT}</button><button class="btn" data-retry>${rtT}</button></div>`;
  const zSteps=pl?`<ol>
<li>Kliknij <b>Uruchom Zadig</b> (jest dołączony do sTRXdr). Windows zapyta o uprawnienia administratora – <b>Tak</b>.</li>
<li>W Zadig: menu <b>Options → List All Devices</b>.</li>
<li>Z listy wybierz <b>Bulk-In, Interface (Interface 0)</b> albo <b>RTL2838UHIDIR</b> / <b>RTL2832U</b>. Pole USB ID: <code>0BDA 2838</code> (albo <code>0BDA 2832</code>). Nie wybieraj innych urządzeń (radio, klawiatura, mysz)!</li>
<li>Po prawej od strzałki ustaw <b>WinUSB</b> i kliknij <b>Replace Driver</b> (albo Install Driver). Poczekaj na „The driver was installed successfully”.</li>
<li>Zamknij Zadig, <b>wypnij i wepnij RTL-SDR</b>, kliknij <b>Sprawdź ponownie</b>.</li></ol>
<p class="mini">Sterownika nie zmieniam sam. Programy SDR (SDR#, SDR++, HDSDR) działają dalej na WinUSB; przestaną działać tylko programy do telewizji DVB-T.</p>`:`<ol>
<li>Click <b>Run Zadig</b> (bundled with sTRXdr). Windows asks for administrator rights – <b>Yes</b>.</li>
<li>In Zadig: <b>Options → List All Devices</b>.</li>
<li>Pick <b>Bulk-In, Interface (Interface 0)</b> or <b>RTL2838UHIDIR</b> / <b>RTL2832U</b>. USB ID: <code>0BDA 2838</code> (or <code>0BDA 2832</code>). Do not pick other devices (radio, keyboard, mouse)!</li>
<li>Right of the arrow choose <b>WinUSB</b> and click <b>Replace Driver</b> (or Install Driver). Wait for “The driver was installed successfully”.</li>
<li>Close Zadig, <b>unplug and replug the RTL-SDR</b>, click <b>Check again</b>.</li></ol>
<p class="mini">The driver is never changed automatically. SDR programs (SDR#, SDR++, HDSDR) keep working with WinUSB; only DVB-T TV programs stop working.</p>`;
  Object.assign(H,{"sdr-wrongdriver":zSteps+ZB,"sdr-nodevice":(pl?`<p>1. Sprawdź, czy RTL-SDR jest podłączony (najlepiej bezpośrednio do komputera). 2. Jeśli jest – zainstaluj sterownik WinUSB:</p>`:`<p>1. Check the RTL-SDR is plugged in (preferably directly). 2. If it is – install the WinUSB driver:</p>`)+zSteps+ZB,
   "sdr-busy":RB,"sdr-bind":RB,"sdr-openfail":RB,"sdr-limit":RB,"sdr-missing":"","sdr-nohf":RB});
  if(H[code]===undefined&&/^sdr/.test(code))return RB;
  return H[code]??"";
}

// ---------------- Nowe teksty v0.2 ----------------
Object.assign(T.pl,{title:"widmo SDR",settings:"Ustawienia",replayB:"ZRZUT",bands:"Pasma",step:"Krok",decay:"Opada",palette:"Paleta",wfspeed:"Wodospad",
 inView:"w widoku",inBand:"pasmo",call:"Znak",port:"Port",baud:"Prędkość",stop:"Bity stopu",rts:"RTS włączone (tylko jeśli w menu CAT-1 RTS = ENABLE)",
 catAutoL:"Łącz automatycznie przy starcie",connect:"Połącz CAT",disconnect:"Rozłącz",catHint:"Program wysyła tylko FA (ustaw częstotliwość) oraz odczyty FA; MD0;. Nigdy TX/PTT. DTR jest zawsze wyłączone.",
 clSt:{ok:"połączono",off:"wył.",connecting:"łączenie",error:"błąd",wait:"czekam"},host:"Węzeł",summit:"DX Summit (HTTPS, zapasowo)",maxage:"Pokazuj spoty z ostatnich (min)",saveCl:"Zapisz i połącz",display:"Wyświetlanie",peakcol:"Kolor Peak Hold",perSec:"jedn./s",
 passband:"Pokaż pasmo filtra",bandplan:"Pokaż plan pasma IARU R1",clickCenter:"Kliknięcie ustawia środek filtra (SSB)",glow:"Poświata",axisOff:"Korekta osi (Hz)",
 ro:"Widmo: tylko odczyt. CAT: wyłącznie strojenie (FA), nigdy nadawanie.",
 noSpots:"Brak spotów w tym zakresie.",spotsN:"spotów",clOff:"cluster wyłączony",cat_needed:"Strojenie wymaga połączenia CAT (⚙ Ustawienia → Połącz CAT).",
 cat_ok:"CAT połączony:",cat_err:"CAT: błąd połączenia —",tune_err:"Strojenie:",cluster_ok:"Ustawienia clustra zapisane.",catOff:"CAT: brak",catGo:"Połącz CAT",catGoing:"Łączę CAT…",catNoRx:"CAT: brak odpowiedzi radia",
 diag:"oś: VFO z CAT − VFO z widma ="});
Object.assign(T.en,{clSt:{ok:"connected",off:"off",connecting:"connecting",error:"error",wait:"waiting"},title:"SDR scope",settings:"Settings",replayB:"FILE",bands:"Bands",step:"Step",decay:"Decay",palette:"Palette",wfspeed:"Waterfall",
 inView:"in view",inBand:"band",call:"Call",port:"Port",baud:"Baud",stop:"Stop bits",rts:"RTS on (only if menu CAT-1 RTS = ENABLE)",
 catAutoL:"Connect automatically on start",connect:"Connect CAT",disconnect:"Disconnect",catHint:"Sends only FA (set frequency) and reads FA; MD0;. Never TX/PTT. DTR is always off.",
 host:"Node",summit:"DX Summit (HTTPS, fallback)",maxage:"Show spots from last (min)",saveCl:"Save and connect",display:"Display",peakcol:"Peak Hold colour",perSec:"units/s",
 passband:"Show filter passband",bandplan:"Show IARU R1 band plan",clickCenter:"Click sets filter centre (SSB)",glow:"Glow",axisOff:"Axis correction (Hz)",
 ro:"Scope: read-only. CAT: tuning only (FA), never transmit.",
 noSpots:"No spots in this range.",spotsN:"spots",clOff:"cluster off",cat_needed:"Tuning needs a CAT connection (⚙ Settings → Connect CAT).",
 cat_ok:"CAT connected:",cat_err:"CAT: connection error —",tune_err:"Tuning:",cluster_ok:"Cluster settings saved.",catOff:"CAT: off",catGo:"Connect CAT",catGoing:"Connecting CAT…",catNoRx:"CAT: no reply from radio",
 diag:"axis: CAT VFO − scope VFO ="});

// ---------------- Ustawienia okna ----------------
const $=id=>document.getElementById(id);
const DEF={lang:"pl",theme:"dark",peak:"10",avg:"4",auto:"1",lo:60,hi:200,palette:"sdr",wf:"1",step:"100",dxRange:"view",
  pkCol:"#38e8ff",pkDecay:8,cropKhz:300,pass:true,plan:true,center:true,glow:false,cpuSave:true,logMid:true,axisOff:0,bandMem:{},
  fMode:"ALL",fBand:"ALL",fNeeded:false,fAge:30,spotMode:true,side:"dx"};
// nowy, pusty profil okna: czeka na ustawienia z pliku. Sprawdzane tu, bo moduły (np. psk.js) wołają save() już przy starcie.
let freshWin=!localStorage.getItem("sTRXdr");
let P=Object.assign({},DEF,JSON.parse(localStorage.getItem("sTRXdr")||"{}"));
if(!P.glowV2){P.glow=false;P.glowV2=1} // poświata obciąża procesor (bez karty graficznej nawet 2×): raz wyłączona wszystkim, potem decyduje użytkownik
if(!P.cpuV2){P.cpuSave=true;P.cpuV2=1} // „Oszczędzaj procesor”: raz włączone wszystkim (decyzja Tomka 24.12), potem decyduje użytkownik
let prefsTimer=0;
// 2.1.0: format godziny w oknie (P.timeFmt "24" | "12"); pliki logów zawsze UTC 24 h.
// o.utc (domyślnie true), o.sec – sekundy, o.compact – bez dwukropków (24 h) / „2:05p” (12 h).
function fmtHM(d,o){o=o||{};if(!(d instanceof Date))d=new Date(d);const u=o.utc!==false,p=n=>String(n).padStart(2,"0");
  let h=u?d.getUTCHours():d.getHours();const m=u?d.getUTCMinutes():d.getMinutes(),s=u?d.getUTCSeconds():d.getSeconds();
  const tf=(typeof P!=="undefined"&&P&&P.timeFmt)||"24";
  if(tf==="12"){const ap=h<12?"AM":"PM";h=h%12||12;return h+":"+p(m)+(o.sec?":"+p(s):"")+(o.compact?ap[0].toLowerCase():" "+ap)}
  const sep=o.compact?"":":";return p(h)+sep+p(m)+(o.sec?sep+p(s):"")}
window.fmtHM=fmtHM;
// 2.2.0 (t637): data QSO w UTC (jak fmtHM) – lista logu i mini-log: „YYYY-MM-DD HH:MM”
function fmtYMD(d){if(!(d instanceof Date))d=new Date(d);return d.toISOString().slice(0,10)}
function fmtDHM(d){return fmtYMD(d)+" "+fmtHM(d)}
window.fmtYMD=fmtYMD;window.fmtDHM=fmtDHM;
function save(){localStorage.setItem("sTRXdr",JSON.stringify(P));clearTimeout(prefsTimer);prefsTimer=setTimeout(()=>{if(!freshWin)send({cmd:"prefs",ui:P})},1500)} // freshWin: domyślne nie mogą nadpisać pliku
const L=()=>T[P.lang]||T.en; // 2.2.2: 9 języków (i18n.js), brakujący klucz → ENG (prototyp słownika)
// 2.2.2: języki interfejsu – kod, nazwa własna; „ar” = od prawej do lewej (dir="rtl")
const LANGS=[["pl","Polski"],["en","English"],["de","Deutsch"],["ar","العربية"],["ru","Русский"],["it","Italiano"],["fr","Français"],["es","Español"],["pt","Português"]];

// ---------------- Palety wodospadu ----------------
const PALS={
 sdr:{n:"SDR",s:[[0,0,0,0],[.12,0,0,60],[.3,0,40,160],[.45,0,150,220],[.6,40,220,120],[.72,240,240,40],[.86,255,120,0],[.95,255,20,20],[1,255,255,255]]},
 amber:{n:"Bursztyn",ne:"Amber",s:[[0,0,0,0],[.18,12,6,30],[.38,90,30,10],[.58,230,120,20],[.78,255,200,60],[.92,255,245,180],[1,255,255,255]]},
 turbo:{n:"Turbo",s:[[0,20,10,40],[.12,50,60,170],[.25,40,130,250],[.38,25,200,220],[.5,60,240,130],[.62,170,250,50],[.75,250,200,40],[.88,245,110,20],[1,180,20,5]]},
 ice:{n:"Lód",ne:"Ice",s:[[0,0,0,0],[.2,0,10,50],[.45,10,70,160],[.7,60,180,240],[.88,170,235,255],[1,255,255,255]]},
 fire:{n:"Ogień",ne:"Fire",s:[[0,0,0,0],[.25,60,0,0],[.5,200,30,0],[.7,255,140,0],[.88,255,230,80],[1,255,255,255]]},
 gray:{n:"Szary",ne:"Gray",s:[[0,0,0,0],[1,255,255,255]]},
};
const LUT=new Uint32Array(256), LUTc=new Array(256);
function buildLUT(){
  const st0=(PALS[P.palette]||PALS.sdr).s,bg=/^#[0-9a-f]{6}$/i.test(P.lookBg||"")?parseInt(P.lookBg.slice(1),16):-1; // 2.2.0: tło wodospadu z Wyglądu
  const st=bg<0?st0:[[0,bg>>16&255,bg>>8&255,bg&255],...st0.slice(1)];
  for(let i=0;i<256;i++){const x=i/255;let k=0;while(k<st.length-2&&x>st[k+1][0])k++;
    const a=st[k],b=st[k+1],t=Math.max(0,Math.min(1,(x-a[0])/(b[0]-a[0])));
    const r=Math.round(a[1]+(b[1]-a[1])*t),g=Math.round(a[2]+(b[2]-a[2])*t),bl=Math.round(a[3]+(b[3]-a[3])*t);
    LUT[i]=(255<<24)|(bl<<16)|(g<<8)|r;LUTc[i]=[r,g,bl];}
  wfDirtyAll=true;window.S3D&&S3D.lut(); // 3.1.0: paleta także w widmie 3D
}

// ---------------- Plan pasm IARU R1 (uproszczony) ----------------
const PLAN=[
 [1810,1838,"CW"],[1838,1843,"DIGI"],[1843,2000,"SSB"],
 [3500,3570,"CW"],[3570,3600,"DIGI"],[3600,3800,"SSB"],
 [5351.5,5354,"CW"],[5354,5366,"SSB"],
 [7000,7040,"CW"],[7040,7060,"DIGI"],[7060,7200,"SSB"],
 [10100,10130,"CW"],[10130,10150,"DIGI"],
 [14000,14070,"CW"],[14070,14099,"DIGI"],[14099,14101,"BCN"],[14101,14350,"SSB"],
 [18068,18095,"CW"],[18095,18109,"DIGI"],[18109,18111,"BCN"],[18111,18168,"SSB"],
 [21000,21070,"CW"],[21070,21149,"DIGI"],[21149,21151,"BCN"],[21151,21450,"SSB"],
 [24890,24915,"CW"],[24915,24929,"DIGI"],[24929,24931,"BCN"],[24931,24990,"SSB"],
 [28000,28070,"CW"],[28070,28190,"DIGI"],[28190,28225,"BCN"],[28225,29000,"SSB"],[29000,29700,"FM"],
 [50000,50100,"CW"],[50100,50300,"SSB"],[50300,50400,"DIGI"]];
const PLANCOL={CW:"#3d7bff",DIGI:"#2fd07a",SSB:"#ffb23f",BCN:"#ff4d3d",FM:"#c070ff"};
const BANDS=[["160",1810e3,2000e3,1850e3],["80",3500e3,3800e3,3750e3],["60",5351e3,5367e3,5357e3],["40",7000e3,7200e3,7100e3],["30",10100e3,10150e3,10120e3],["20",14000e3,14350e3,14200e3],
 ["17",18068e3,18168e3,18130e3],["15",21000e3,21450e3,21250e3],["12",24890e3,24990e3,24950e3],["10",28000e3,29700e3,28500e3],["6",50000e3,52000e3,50150e3],["11",26965e3,27405e3,27555e3]];
const BSCODE={"160":"00","80":"01","60":"02","40":"03","30":"04","20":"05","17":"06","15":"07","12":"08","10":"09","6":"10"};
function bandOf(hz){for(const b of BANDS)if(hz>=b[1]-20e3&&hz<=b[2]+20e3)return b;return null}
// Oś widma: pomiar SQ9TN (ANALIZA.md §10) – 850 binów radia obejmuje span/0,93; serwer podaje prawdziwe krawędzie, okno pokazuje nominalny span.
const KAX=0.93;
const cropSt={abs:null}; // (zgodność; CURSOR usunięty w 1.0.4)

// ---------------- Tryby i filtr ----------------
const OPN=["LSB","USB","CW-L","CW-U","AM","AM-N","FM","FM-N","DATA-L","DATA-U","DATA-FM","DATA-FM-N","RTTY-L","RTTY-U","PSK"];
const CATMD={"1":"LSB","2":"USB","3":"CW-U","4":"FM","5":"AM","6":"RTTY-L","7":"CW-L","8":"DATA-L","9":"RTTY-U","A":"DATA-FM","B":"FM-N","C":"DATA-U","D":"AM-N","E":"PSK","F":"DATA-FM-N"};
function filtW(mode){ // szerokość filtra z odpowiedzi SH (tabele w panel.js), inaczej typowa
  const w=catState&&catState.width;let t=null;try{t=/LSB|USB/.test(mode)&&mode.indexOf("DATA")<0?SSBW:/CW|DATA|RTTY|PSK/.test(mode)?CWW:null}catch(e){}
  if(t&&w>=0&&typeof t[w]==="number")return t[w];return /CW/.test(mode)?500:/DATA|RTTY|PSK/.test(mode)?3000:2400}
function passband(mode){ // [od, do] Hz względem VFO – pojaśnienie zaczyna się od czerwonej linii
  const W=filtW(mode);
  switch(mode){case "LSB":case "DATA-L":case "RTTY-L":return [-W,0];case "USB":case "DATA-U":case "RTTY-U":case "PSK":return [0,W];
   case "CW-U":case "CW-L":return [-W/2,W/2];case "AM":return [-4500,4500];case "AM-N":return [-3000,3000];case "FM":case "DATA-FM":return [-8000,8000];
   case "FM-N":case "DATA-FM-N":return [-5000,5000];default:return [-1500,1500]}}

function passNow(){return passband(catState&&catState.connected&&catState.md?CATMD[catState.md]:curMode)}

// ---------------- Stan danych ----------------
const N=850;
let status=null,lastSource=null,ws=null,connected=false,curMode="";
let F=null;                       // ostatnia ramka
const avg=new Float32Array(N), raw=new Float32Array(N);
const dispA=new Float32Array(N), dispB=new Float32Array(N), disp=new Float32Array(N);
let tFrame=0, frameIv=90, haveData=false;
const peak=new Float32Array(N); let buckets=[]; const peakInf=new Float32Array(N); let lastDecayT=0;
let view={s0:0,s1:0,v0:0,v1:0,span:0}; // animacja widoku: start od->do, VFO od->do
let autoLo=70,autoHi=170, floorEst=80; const txFl={}, fixSt={}; // stan txQuiet
let spots=[], spotNow=Date.now(), maxAge=30, spotRects=[], hlSpot=null;
let hover=null, lastTuneHz=0, lastTuneT=0, wheelAcc=0, tunePend=null, tuneTimer=0, tuneSrcLast="";
let catState=null, dragS={on:false,moved:false};

function shiftArr(a,k,fill){ // przesunięcie o k binów (k>0: dane uciekają w lewo, bo start rośnie)
  if(k===0)return; const n=a.length;
  if(Math.abs(k)>=n){a.fill(fill);return}
  if(k>0){a.copyWithin(0,k);a.fill(fill,n-k)}else{a.copyWithin(-k,0,n+k);a.fill(fill,0,-k)}
}

// ---------------- Wodospad (bufor pierścieniowy, każdy wiersz zna swój start/span) ----------------
const wf=$("wf"), wctx=wf.getContext("2d");
const RH=1400, ring=document.createElement("canvas"); ring.width=N; ring.height=RH;
const rctx=ring.getContext("2d"); rctx.fillStyle="#000"; rctx.fillRect(0,0,N,RH);
const rowImg=rctx.createImageData(N,1), row32=new Uint32Array(rowImg.data.buffer);
const rowMeta=new Array(RH).fill(null); let rTop=0, rowsFilled=0, wfDirtyAll=true;
// 2.0.0 (t535): powiększenie widma w programie (×1…×8) – tylko widok, radio bez zmian; środek na VFO, w granicach ramki.
function zoomWin(vw,f){const z=+P.zoom||1;if(z<=1)return vw;const sp=vw.sp/z;let s=(f.vfoA||vw.s+vw.sp/2)-sp/2;s=Math.max(vw.s,Math.min(vw.s+vw.sp-sp,s));return {s,sp}}
function wfPush(f,bins){
  const [lo,hi]=wfLevels(), k=255/Math.max(5,hi-lo);
  for(let i=0;i<N;i++){let v=(bins[i]-lo)*k;v=v<0?0:v>255?255:v;row32[i]=LUT[v|0]}
  rTop=(rTop-1+RH)%RH; rctx.putImageData(rowImg,0,rTop); rowMeta[rTop]={s:f.start,sp:f.end-f.start,t:Date.now()};
  rowsFilled=Math.min(RH,rowsFilled+1);
  window.S3D&&S3D.push(f,bins); // 3.1.0: ten sam wiersz do widma 3D (spec3d.js)
}
function drawWF(){
  const dpr=window.devicePixelRatio||1, W=wf.clientWidth, H=wf.clientHeight;
  const pw=Math.round(W*dpr), ph=Math.round(H*dpr);
  if(wf.width!==pw||wf.height!==ph){wf.width=pw;wf.height=ph}
  const c=wctx; c.setTransform(1,0,0,1,0,0); c.fillStyle="#000"; c.fillRect(0,0,pw,ph);
  if(!F)return;
  c.imageSmoothingQuality="high";
  const rowPx=(+P.wf)*dpr, rows=Math.min(rowsFilled,Math.ceil(ph/rowPx)+1);
  const vs=view.cs, vsp=view.span, padL=SPEC_PADL*dpr, pwW=pw-padL;
  const up=window.wfSlideNow?wfSlideNow():0; // wfsmooth.js
  let k=0;
  while(k<rows){ // grupuj kolejne wiersze o tym samym starcie/spanie (bez zawijania bufora w grupie)
    const r=(rTop+k)%RH, m=rowMeta[r]; if(!m){k++;continue}
    let n=1;
    while(k+n<rows&&r+n<RH){const m2=rowMeta[r+n];if(!m2||m2.s!==m.s||m2.sp!==m.sp)break;n++}
    const x0=hzToX(m.s,vs,vsp,padL,pw), w=m.sp/vsp*pwW;
    c.imageSmoothingEnabled=!(window.wfSharp&&wfSharp(P.wfSharp,w,N)); // „Ostry wodospad” (wfsmooth.js)
    c.drawImage(ring,0,r,N,n,x0,k*rowPx-up,w,n*rowPx);
    k+=n;
  }
  if(window.wfPassDraw)wfPassDraw(c,hz=>hzToX(hz,vs,vsp,padL,pw),ph,dpr);
  // linia VFO i kursor
  if(F){const xv=hzToX(view.cv,vs,vsp,padL,pw); c.strokeStyle="rgba(255,77,61,.55)"; c.lineWidth=1*dpr; c.setLineDash([4*dpr,4*dpr]); c.beginPath(); c.moveTo(xv,0); c.lineTo(xv,ph); c.stroke(); c.setLineDash([])}
  if(hover&&hover.el===wf){c.strokeStyle="rgba(255,255,255,.35)";c.lineWidth=dpr;c.beginPath();c.moveTo(hover.x*dpr,0);c.lineTo(hover.x*dpr,ph);c.stroke()}
  // znacznik czasu historii
  const secs=Math.round(rows*(frameIv/1000)/(1));
  $("wfTime").textContent=rows>10?`↓ ${secs} s`:"";
}

// ---------------- Poziomy ----------------
function levels(){return P.auto==="1"?[autoLo,autoHi]:[Math.min(P.lo,P.hi-5),P.hi]}
function wfLevels(){const [lo,hi]=levels();return P.auto==="1"?[floorEst-4,floorEst+(hi-floorEst)*0.82]:[lo,hi]}

function fmtSpan(sp){return sp>=1e6?(sp/1e6)+" MHz":(sp/1e3)+" kHz"}

// ---------------- Ramka z radia ----------------
function onFrame(buf){
  const dv=new DataView(buf);
  if(dv.getUint8(0)!==2||buf.byteLength<36+N)return;
  const f={flags:dv.getUint8(1),spanIdx:dv.getUint8(2),op:dv.getUint8(3),fam:dv.getUint8(4),sm:dv.getUint8(5),code:String.fromCharCode(dv.getUint8(6)),r27:dv.getUint8(7),
    start:dv.getUint32(8,true),end:dv.getUint32(12,true),vfoA:dv.getUint32(16,true),vfoB:dv.getUint32(20,true),
    raw144:dv.getUint32(24,true),raw132:dv.getUint32(28,true),r32:dv.getUint8(32),r17:dv.getUint8(33),bins:new Uint8Array(buf,36,N)};
  f.rawStart=f.start; f.rawEnd=f.end;
  f.corr=0; // oś: stała skala k=0,93 liczona w serwerze, bez korekt ręcznych
  // kosmetyka: pierwszy kubełek w ramkach z prawdziwego FT-710 jest stale zawyżony (artefakt) – na ekranie kopiujemy sąsiada; surowy zrzut bez zmian
  if(f.bins[0]>f.bins[1]+25) f.bins[0]=f.bins[1];
  const now=performance.now(), tx=!!(f.flags&1), span=f.end-f.start, binHz=span/N;
  // percentyle (poziom szumu, maksimum)
  const s=Array.from(f.bins).sort((x,y)=>x-y); const p10=s[85], p50=s[425], mx=s[N-1];
  const txq=txQuiet(txFl,tx||!!(catState&&(catState.tx>0||catState.radioTx)),now); // nadawanie + 0,6 s po nim: poziomy stoją (txfloor.js)
  if(fixHold(fixSt,F,f,txq,now))return; // FIX: obraz przy nadawaniu stoi (txfix.js)
  if(!txq)floorEst=floorEst*0.9+p50*0.1;
  else window.S3D&&S3D.txKeep(); // AUTO-HOLD trzyma miarkę przez nadawanie
  // obecnie wyświetlana (interpolowana) linia -> punkt startowy nowej interpolacji
  const t=haveData?Math.min(1,(now-tFrame)/frameIv):1;
  for(let i=0;i<N;i++)dispA[i]=dispA[i]+(dispB[i]-dispA[i])*t;
  let reset=!F||span!==(F.end-F.start)||Math.abs(f.start-F.start)>=span;
  if(!reset&&F&&f.start!==F.start){ // strojenie: przesuń historię o różnicę częstotliwości (jak w radiu)
    const k=Math.round((f.start-F.start)/binHz);
    if(k){shiftArr(avg,k,p50);shiftArr(dispA,k,p50);shiftArr(peak,k,0);shiftArr(peakInf,k,0);for(const b of buckets)shiftArr(b.v,k,0)}
  }
  if(reset){for(let i=0;i<N;i++){avg[i]=f.bins[i];dispA[i]=f.bins[i]}peak.fill(0);peakInf.fill(0);buckets=[]}
  // uśrednianie wykładnicze: okno ~N ramek
  const n=+P.avg, a=n<=1?0:1-1/n;
  for(let i=0;i<N;i++){raw[i]=f.bins[i];avg[i]=a?avg[i]*a+f.bins[i]*(1-a):f.bins[i];dispB[i]=avg[i]}
  // animacja widoku: od bieżącej (interpolowanej) pozycji do nowej
  const cv=haveData?view.cv:f.vfoA;
  if(typeof setCropHz==="function")setCropHz((+P.cropKhz||300)*1000);
  const crop=!!(P.crop300&&f.spanIdx===8), hold=!!(window.holdOn&&holdOn(f)), w0=viewWin(f,KAX,crop,cropSt); // wycinek z oficjalnego 500 kHz
  const vw=hold?holdWin(w0,f.vfoA,holdSt):zoomWin(w0,f); // 3.2.0: HOLD = stały wycinek (hold.js); 2.0.0: powiększenie programu
  if(!crop)cropSt.abs=null;
  if(!hold&&window.holdSt)holdSt.s=null;
  if(window.swUI)swUI.view(vw.s,vw.s+vw.sp); // 3.0.3: zakres sweepu = widoczny wycinek
  const vst=vw.s;
  const cs2=haveData?view.cs:vst;
  view={s0:reset||vw.sp!==view.span?vst:cs2,s1:vst,v0:reset?f.vfoA:cv,v1:f.vfoA,span:vw.sp,cs:reset||vw.sp!==view.span?vst:cs2,cv};
  if(haveData){const iv=now-tFrame; if(iv>5&&iv<1000)frameIv=frameIv*0.85+iv*0.15}
  tFrame=now; haveData=true;
  if(!txq){
    updPeak(dispB,now);
    autoLo=autoLo*0.93+(p10-10)*0.07; autoHi=autoHi*0.93+Math.max(p10+55,mx+22)*0.07;
    wfPush(f,raw);
  }
  F=f; curMode=OPN[f.op]||"";
  updInfo(f,tx);
}
function updPeak(src,now){
  if(P.peak==="inf"){for(let i=0;i<N;i++)if(src[i]>peakInf[i])peakInf[i]=src[i];peak.set(peakInf)}
  else if(P.peak==="2"||P.peak==="5"||P.peak==="10"){
    const hold=+P.peak||10;
    const sec=Math.floor(now/1000);
    let b=buckets.length&&buckets[buckets.length-1].t===sec?buckets[buckets.length-1]:null;
    if(!b){b={t:sec,v:new Float32Array(N)};buckets.push(b)}
    for(let i=0;i<N;i++)if(src[i]>b.v[i])b.v[i]=src[i];
    buckets=buckets.filter(x=>sec-x.t<hold);
    peak.fill(0);for(const x of buckets){const v=x.v;for(let i=0;i<N;i++)if(v[i]>peak[i])peak[i]=v[i]}
  }else if(P.peak==="decay"){
    const dt=lastDecayT?Math.min(0.5,(now-lastDecayT)/1000):0; lastDecayT=now; const d=(+P.pkDecay||8)*dt;
    for(let i=0;i<N;i++){peak[i]=Math.max(src[i],peak[i]-d)}
  }
}
function resetPeak(){peak.fill(0);peakInf.fill(0);buckets=[]}

// ---------------- Widmo (60 fps, HiDPI) ----------------
const SPEC_PADL=36, PLAN_H=7;
const spec=$("spec"), sctx=spec.getContext("2d");
function css(v){return getComputedStyle(document.documentElement).getPropertyValue(v).trim()}
let CS={};function readCss(){CS={cyan:css("--cyan"),grid:css("--grid"),axis:css("--axis"),txt:css("--txt"),dim:css("--dim"),red:css("--red"),amber:css("--amber"),line:css("--line"),light:document.documentElement.dataset.theme==="light"}}
function fmtMHz(hz,dec){return (hz/1e6).toFixed(dec)}
window.vfoText=(id,hz)=>fmtVFO(hz); // vfodigit.js podmienia: wyróżniona cyfra
function fmtVFO(hz){const s=String(Math.round(hz)).padStart(7,"0");return `${s.slice(0,-6)}.${s.slice(-6,-3)}.${s.slice(-3)}`}
function niceStep(span){for(const s of [100,200,250,500,1000,2000,2500,5000,10000,20000,25000,50000,100000,200000,250000])if(span/s<=10)return s;return 500000}
function rgba(c,a){return `rgba(${c[0]},${c[1]},${c[2]},${a})`}

function drawSpec(now){
  const dpr=window.devicePixelRatio||1, W=spec.clientWidth, H=spec.clientHeight;
  if(spec.width!==Math.round(W*dpr)||spec.height!==Math.round(H*dpr)){spec.width=Math.round(W*dpr);spec.height=Math.round(H*dpr)}
  const c=sctx; c.setTransform(dpr,0,0,dpr,0,0); c.clearRect(0,0,W,H);
  const axisH=18, planH=P.plan?PLAN_H:0, padL=SPEC_PADL, pw=W-padL, ph=H-axisH-planH;
  const [lo,hi]=levels(), y=v=>Math.max(0,Math.min(ph,ph-((v-lo)/(hi-lo))*ph));
  c.font="11px Consolas,'DejaVu Sans Mono',monospace"; c.lineWidth=1;
  for(let v=Math.ceil(lo/20)*20;v<=hi;v+=20){const yy=Math.round(y(v))+.5;c.strokeStyle=CS.grid;c.beginPath();c.moveTo(padL,yy);c.lineTo(W,yy);c.stroke()} // 1.0.6: bez liczb poziomu (surowe 0–255) na osi
  if(!F){c.fillStyle=CS.dim;c.fillText("…",padL+10,20);return}
  // interpolacja między ramkami (płynne 60 fps)
  const t=Math.min(1,(now-tFrame)/frameIv), e=t<1?t*(2-t):1;
  view.cs=view.s0+(view.s1-view.s0)*e; view.cv=view.v0+(view.v1-view.v0)*e;
  if(window.vfoMark)view.cv=vfoMark(view.cv,now); // Icom w FIX: świeża częstotliwość (vfofresh.js)
  for(let i=0;i<N;i++)disp[i]=dispA[i]+(dispB[i]-dispA[i])*t;
  const span=view.span, vs=view.cs, xOf=hz=>hzToX(hz,vs,span,padL,W), binHz=(F.end-F.start)/N, ds=F.start;
  const gx=i=>xOf(ds+(i+0.5)*binHz);
  // siatka pionowa + oś
  const step=niceStep(span), dec=step>=10000?2:step>=1000?3:4;
  c.textAlign="center";
  for(let hz=Math.ceil(vs/step)*step;hz<=vs+span;hz+=step){const xx=Math.round(xOf(hz))+.5;c.strokeStyle=CS.grid;c.beginPath();c.moveTo(xx,0);c.lineTo(xx,ph);c.stroke();c.fillStyle=CS.axis;c.fillText(fmtMHz(hz,dec),xx,H-4)}
  c.textAlign="left";
  // plan pasma
  if(P.plan){const y0=ph+1;for(const [a,b,k] of PLAN){const x0=xOf(a*1e3),x1=xOf(b*1e3);if(x1<padL||x0>W)continue;c.fillStyle=PLANCOL[k];c.globalAlpha=.75;c.fillRect(Math.max(padL,x0),y0,Math.min(W,x1)-Math.max(padL,x0),planH-2);c.globalAlpha=1;
    if(x1-x0>40){c.fillStyle=CS.light?"#000":"#fff";c.font="8px Consolas,monospace";c.globalAlpha=.8;c.fillText(k,Math.max(padL,x0)+3,y0+planH-2.5);c.globalAlpha=1;c.font="11px Consolas,'DejaVu Sans Mono',monospace"}}}
  // filtr (pasmo przepuszczania)
  if(P.pass){const [a,b]=passNow();const x0=xOf(view.cv+a),x1=xOf(view.cv+b);
    const g=c.createLinearGradient(0,0,0,ph);g.addColorStop(0,"rgba(120,200,255,.16)");g.addColorStop(1,"rgba(120,200,255,.05)");
    c.fillStyle=g;c.fillRect(x0,0,x1-x0,ph);c.strokeStyle="rgba(140,210,255,.45)";c.beginPath();c.moveTo(Math.round(x0)+.5,0);c.lineTo(Math.round(x0)+.5,ph);c.moveTo(Math.round(x1)+.5,0);c.lineTo(Math.round(x1)+.5,ph);c.stroke()}
  c.save();c.beginPath();c.rect(padL,0,pw,ph);c.clip();
  // wypełnienie gradientem z palety
  const g=c.createLinearGradient(0,0,0,ph);
  for(let k=0;k<=6;k++){const lv=Math.round(255*(1-k/6)), col=LUTc[Math.max(30,lv)]; g.addColorStop(k/6,rgba(col,k===6?0.02:0.55-k*0.07))}
  c.beginPath();c.moveTo(gx(0),ph);for(let i=0;i<N;i++)c.lineTo(gx(i),y(disp[i]));c.lineTo(gx(N-1),ph);c.closePath();c.fillStyle=g;c.fill();
  // Peak Hold (pod linią widma)
  if(P.peak!=="off"){
    if(P.glow){c.shadowColor=P.pkCol;c.shadowBlur=8}
    if(P.pkStyle==="dots"){c.fillStyle=P.pkCol;const sk=Math.max(1,Math.round(N/Math.max(1,pw/3)));for(const [i,v] of pkDots(peak,sk,lastSource))c.fillRect(gx(i)-1,y(v)-1,2.4,2.4)} // 2.2.0: szczyty kropkami; 3.0.4: sweep – kropka na schodek; 3.0.5: sweep – kropka pośrednia (średnia)
    else{c.beginPath();for(let i=0;i<N;i++){const yy=y(peak[i]);i?c.lineTo(gx(i),yy):c.moveTo(gx(i),yy)}
      c.strokeStyle=P.pkCol;c.globalAlpha=.95;c.lineWidth=1.6;c.stroke();c.globalAlpha=1}
    c.shadowBlur=0}
  // linia widma
  const lc=P.gCol&&P.gCol!=="auto"?P.gCol:(CS.light?"#7a3e00":"#ffe2a6");
  if(P.gStyle==="bars"){ // mikro-słupki: jeden słupek na piksel, kolor wg poziomu
    const x0=Math.max(padL,gx(0)),x1=Math.min(W,gx(N-1)),bw=Math.max(1,pw/N*0.8);
    for(let x=x0;x<x1;x+=Math.max(2,bw+1)){const i=Math.max(0,Math.min(N-1,Math.round((vs+(x-padL)/pw*span-ds)/binHz-0.5)));const yy=y(disp[i]);
      c.fillStyle=P.gCol&&P.gCol!=="auto"?lc:rgba(LUTc[Math.max(60,Math.min(255,Math.round((disp[i]-lo)/(hi-lo)*255)))],.95);c.fillRect(x,yy,Math.max(1,bw),ph-yy)}
  }else{
    c.beginPath();for(let i=0;i<N;i++){const yy=y(disp[i]);i?c.lineTo(gx(i),yy):c.moveTo(gx(i),yy)}
    if(P.glow){c.shadowColor=CS.light?"rgba(180,90,0,.5)":"rgba(255,190,80,.9)";c.shadowBlur=7}
    c.strokeStyle=lc;c.lineWidth=1.25;c.stroke();c.shadowBlur=0}
  c.restore();
  // spoty z clustra
  drawSpots(c,xOf,padL,W,ph);
  // VFO
  const xv=Math.round(xOf(view.cv))+.5; c.strokeStyle=CS.red;c.lineWidth=1.2;c.beginPath();c.moveTo(xv,0);c.lineTo(xv,ph);c.stroke();
  // kursor
  if(hover){const hx=hover.x; if(hx>=padL){const hz=xToHzV(hx,vs,span,padL,W);const i=Math.max(0,Math.min(N-1,Math.floor((hz-ds)/binHz)));
    c.strokeStyle=CS.txt;c.globalAlpha=.4;c.beginPath();c.moveTo(hx+.5,0);c.lineTo(hx+.5,ph);c.stroke();c.globalAlpha=1;
    const tune=tuneTarget(hz);
    const txt=`${fmtMHz(hz,4)} MHz${canTune()?" · ⏎ "+fmtMHz(tune,4):""}`; // 1.0.6: bez surowego poziomu
    c.font="12px Consolas,'DejaVu Sans Mono',monospace";const tw=c.measureText(txt).width+10;const bx=Math.min(hx+8,W-tw-2);
    c.fillStyle="rgba(0,0,0,.78)";c.fillRect(bx,ph-38,tw,18);c.fillStyle="#fff";c.fillText(txt,bx+5,ph-25)}}
  // Split & Pile-up: miejsce, gdzie ostatnio odebrano korespondenta (VFO-B)
  if(window.splitMark&&splitMark.on&&catState&&catState.fb){const xb=Math.round(xOf(catState.fb))+.5;if(xb>padL&&xb<W){c.strokeStyle=CS.cyan||"#38e8ff";c.setLineDash([5,3]);c.beginPath();c.moveTo(xb,0);c.lineTo(xb,ph);c.stroke();c.setLineDash([]);c.fillStyle=CS.cyan||"#38e8ff";c.font="bold 10px Consolas,monospace";c.fillText("B",xb+3,ph-6)}}
}

// ---------------- Spoty ----------------
function spotsInView(){
  // bez widma (np. FTDX10 bez płytki) nie ma „widoku”: pasmo z VFO radia, a bez CAT wszystkie spoty
  if(!F){const v=P.dxRange!=="all"&&curVfo(),b=v&&bandOf(v);return spots.filter(s=>spotOK(s)&&(!b||s.f>=b[1]-20e3&&s.f<=b[2]+20e3))}
  // YAE-29: przy wybranej emisji (CW/Fonia/Digi) „w widoku” rozszerza się do całego pasma – inaczej np. Fonia przy VFO w części CW dawała pustą listę
  const rng=P.dxRange==="view"&&P.fMode&&P.fMode!=="ALL"?"band":P.dxRange, b=rng==="band"&&bandOf(view.cv);
  const lo=b?b[1]-20e3:view.cs, hi=b?b[2]+20e3:view.cs+view.span;
  return spots.filter(s=>spotOK(s)&&(rng==="all"||(s.f>=lo&&s.f<=hi)));
}
let loggedCalls=new Set();
function spotOK(s){
  if(P.fMode&&P.fMode!=="ALL"&&s.md!==P.fMode)return false;
  if(P.fBand&&P.fBand!=="ALL"&&s.b!==P.fBand)return false;
  if(P.fNeeded&&loggedCalls.has(s.c+"|"+s.b))return false;
  if(P.fAge&&(spotNow-s.t)>P.fAge*60000)return false;
  return true;
}
function drawSpots(c,xOf,padL,W,ph){
  spotRects=[]; if(!F||!spots.length)return;
  const vis=spots.filter(s=>s.f>=view.cs&&s.f<=view.cs+view.span&&spotOK(s)).sort((a,b)=>a.f-b.f);
  const rowsEnd=[-1e9,-1e9,-1e9,-1e9]; c.font="bold 11px Consolas,'DejaVu Sans Mono',monospace";
  for(const s of vis){
    const x=xOf(s.f); if(x<padL||x>W)continue;
    const age=(spotNow-s.t)/60000, al=Math.max(.3,1-age/maxAge*.75);
    const tw=c.measureText(s.c).width+8; let r=0; while(r<3&&rowsEnd[r]>x-2)r++; if(r>3)r=3; rowsEnd[r]=x+tw;
    const yy=4+r*17, hl=hlSpot&&hlSpot.c===s.c&&hlSpot.f===s.f,col=window.WATCH?spotCol(s,WATCH.watch(),HUNT.want):"#ffd27a";
    c.globalAlpha=al*.55;c.strokeStyle=hl?"#fff":col;c.setLineDash([2,3]);c.beginPath();c.moveTo(Math.round(x)+.5,yy+14);c.lineTo(Math.round(x)+.5,ph);c.stroke();c.setLineDash([]);
    c.globalAlpha=al;c.fillStyle=hl?"rgba(255,210,122,.95)":"rgba(20,16,10,.82)";c.strokeStyle=col;c.lineWidth=1;
    c.beginPath();c.roundRect?c.roundRect(x,yy,tw,14,3):c.rect(x,yy,tw,14);c.fill();c.stroke();
    c.fillStyle=hl?"#000":col;c.fillText(s.c,x+4,yy+11);c.globalAlpha=1;
    spotRects.push({x,y:yy,w:tw,h:14,s});
  }
}
// Tylko widoczna zakładka i na początek 100 wierszy (dalsze przy przewijaniu): setki wierszy zatrzymywały okno w Edge
// na 5–10 s, a wtedy program puszczał PTT w połowie nadawania FT8 (SP9AQF 30.12).
let dxMax=100;
function renderDX(){
  const list=$("dxList"), vis=spotsInView(), Lx=L(), show=typeof paneVis!=="function"||paneVis("dx");
  if(!vis.length){list.innerHTML=`<div class="dxEmpty">${Lx.noSpots}</div>`}
  else list.innerHTML=vis.slice(0,show?dxMax:0).map((s,i)=>{const d=new Date(s.t), hh=fmtHM(d,{compact:true});
    const age=(spotNow-s.t)/60000, op=Math.max(.35,1-age/maxAge*.7), cur=Math.abs(s.f-(F?view.v1:curVfo()))<700;
    const lg=loggedCalls.has(s.c+"|"+s.b);
    return `<div class="dxRow${cur?" cur":""}${lg?" wkd":""}" data-i="${i}" style="opacity:${op.toFixed(2)}"><span class="f">${(s.f/1000).toFixed(1)}</span><span class="c"${window.HUNT&&s.x&&HUNT.want(s.x,s.md)?' style="color:#8fe38a"':""}>${esc(s.c)}${lg?' <i class="wk">✓</i>':""}</span><span class="t">${hh}</span><span class="m"><i class="md md-${(s.md||"").toLowerCase()}">${s.md==="PHONE"?"PH":(s.md||"?")}</i> ${esc(s.m||"")}${s.s?" · de "+esc(s.s):""}${s.srcs&&s.srcs.length?' <i class="srcs">'+s.srcs.map(x=>(SRCN[x]||x).slice(0,3)).join("·")+'</i>':""}</span></div>`}).join("");
  list._vis=vis;
  const cl=status&&status.cluster;
  $("dxFoot").textContent=`${vis.length} / ${spots.length} ${Lx.spotsN} · ≤ ${maxAge} min`;
}
$("dxList").addEventListener("scroll",()=>{const l=$("dxList");if(!l.scrollTop)dxMax=100;
  else if(l._vis&&l._vis.length>dxMax&&l.scrollTop+l.clientHeight>l.scrollHeight-300){dxMax+=100;renderDX()}});
$("sideTabs").addEventListener("click",()=>setTimeout(renderDX,0)); // wejście na DX: lista od razu, nie po 2 s
$("dxList").addEventListener("click",e=>{const r=e.target.closest(".dxRow");if(!r)return;const s=$("dxList")._vis[+r.dataset.i];if(s)spotClick(s)});
$("dxList").addEventListener("mouseover",e=>{const r=e.target.closest(".dxRow");hlSpot=r?$("dxList")._vis[+r.dataset.i]:null});
$("dxList").addEventListener("mouseleave",()=>{hlSpot=null});

// Najpierw częstotliwość, potem emisja: odwrotnie radio zapisuje emisję spotu w pamięci poprzedniego pasma (USB na 40 m).
function spotClick(s){
  tuneTo(s.f,true);tuneFlush();
  if(P.spotMode!==false&&canTune()){const m=s.md==="CW"?"3":s.md==="DIGI"?"C":s.md==="PHONE"?((s.f<10e6&&!(s.f>5e6&&s.f<5.5e6))?"1":"2"):"";
    if(m&&catState.md!==m)send({cmd:"mode",value:m})}
  window.onSpotPicked&&window.onSpotPicked(s);
}
// ---------------- Strojenie (CAT FA) ----------------
function canTune(){return !!(catState&&catState.connected)}
const SRCN={telnet:"Telnet",dxsummit:"DXSummit",hamqth:"HamQTH",spothole:"Spothole"};
function tuneTarget(hz){ // kliknięcie = ta sama częstotliwość co spot klastra (oś), tylko krok
  const st=+P.step||10; return Math.round(hz/st)*st;
}
function curVfo(){if(performance.now()-lastTuneT<800&&lastTuneHz)return lastTuneHz;if(catState&&catState.connected&&catState.fa)return catState.fa;return F?F.vfoA:0}
// 1.0.3: krok z bieżącej częstotliwości: poza siatką kroku pierwszy krok dochodzi do najbliższej kreski W KIERUNKU ruchu (nie „najbliżej”),
// więc kręcenie nigdy nie cofa się ani nie dodaje pół kroku. src (stos wywołań) – tylko do dziennika diagnostycznego.
function stepFrom(st,n){const v=curVfo();if(v%st===0)return v+n*st;return n>0?Math.ceil(v/st)*st+(n-1)*st:Math.floor(v/st)*st+(n+1)*st}
function tuneSrc(){try{return (new Error().stack||"").split("\n").slice(3,6).map(l=>l.trim().replace(/^at /,"").replace(/\(.*[\\\/]/,"(")).join(" < ").slice(0,160)}catch(e){return ""}}
function tuneTo(hz,exact){
  if(!canTune()){showToast(L().cat_needed,true);return}
  hz=Math.round(hz); if(hz<30000||hz>vfoTop(window.RADIO&&RADIO.caps&&RADIO.caps.id))return;
  lastTuneHz=hz; lastTuneT=performance.now(); tunePend=hz; tuneSrcLast=tuneSrc();
  if(!tuneTimer)tuneTimer=setTimeout(tuneFlush,35);
}
function tuneFlush(){clearTimeout(tuneTimer);tuneTimer=0;if(tunePend){send({cmd:"tune",hz:tunePend,src:tuneSrcLast});tunePend=null}}
function xToHz(el,x){return xToHzV(x,view.cs,view.span,SPEC_PADL,el.clientWidth)}
// 1.0.4: pozycja myszy w pikselach CSS płótna z getBoundingClientRect – poprawna przy skali interfejsu (zoom body),
// dowolnym DPI i zmianie rozmiaru (e.offsetX przy zoom ≠ 100% dawał przesunięty krzyżyk i strojenie).
function evX(e,el){const r=el.getBoundingClientRect();return (e.clientX-r.left)*(el.clientWidth/(r.width||1))}
function evY(e,el){const r=el.getBoundingClientRect();return (e.clientY-r.top)*(el.clientHeight/(r.height||1))}
for(const el of [spec,wf]){
  el.addEventListener("mousemove",e=>{hover={x:evX(e,el),y:evY(e,el),el};
    if(dragS.on&&(e.buttons&1)){const dx=evX(e,el)-dragS.x;if(Math.abs(dx)>4)dragS.moved=true;if(dragS.moved){const hz=dragS.f-dx/(el.clientWidth-SPEC_PADL)*view.span;const st=+P.step;tuneTo(Math.round(hz/st)*st)}}});
  el.addEventListener("mousedown",e=>{dragS={on:!!P.drag&&e.button===0&&canTune(),x:evX(e,el),f:curVfo(),moved:false}});
  el.addEventListener("mouseup",()=>{dragS.on=false;setTimeout(()=>dragS.moved=false,0)});
  el.addEventListener("mouseleave",()=>{hover=null});
  el.addEventListener("click",e=>{
    if(!F||dragS.moved)return;
    if((e.ctrlKey||e.altKey)&&evX(e,el)>=SPEC_PADL&&canTune()){window.splitClick&&splitClick(Math.round(xToHz(el,evX(e,el))/10)*10);return}
    if(el===wf&&window.S3D){const s3=S3D.spotAt(evX(e,el),evY(e,el));if(s3){spotClick(s3);return}} // 3.2.0: znak Clustera w 3D
    if(el===spec)for(const r of spotRects)if(evX(e,el)>=r.x&&evX(e,el)<=r.x+r.w&&evY(e,el)>=r.y&&evY(e,el)<=r.y+r.h){spotClick(r.s);return}
    if(evX(e,el)<SPEC_PADL)return;
    if(window.swUI)swUI.specTap(); // 3.0.3 (t1045u): sweep staje, obraz zamrożony
    tuneTo(tuneTarget(xToHz(el,evX(e,el))));
  });
  el.addEventListener("wheel",e=>{
    if(!F||!canTune())return; e.preventDefault();
    wheelAcc+=e.deltaY; const unit=Math.abs(e.deltaY)>=50?100:50;
    const n=Math.trunc(wheelAcc/unit); if(!n)return; wheelAcc-=n*unit;
    const st=(+P.step||100)*(e.shiftKey?10:e.ctrlKey?100:1); tuneTo(stepFrom(st,-n));
  },{passive:false});
}

// ---------------- UI: przełączniki ----------------
function seg(id,key,cb){const el=$(id);const upd=()=>el.querySelectorAll("button").forEach(b=>b.classList.toggle("on",b.dataset.v===String(P[key])));
  el.addEventListener("click",e=>{const b=e.target.closest("button");if(!b||b.disabled)return;P[key]=b.dataset.v;save();upd();cb&&cb(b.dataset.v)});upd();(window.SEGU=window.SEGU||[]).push(upd);return upd} // 3.1.0: SEGU – odświeżenie po zmianie w drugim oknie (modwin.js)
// 1.1.0: przełączenie języka zmienia WSZYSTKO od razu: teksty (data-i), podpowiedzi w polach (data-ph), opisy (data-ti),
// dymki (data-tk) i treści rysowane dynamicznie (langHooks – każdy moduł rejestruje swoje odświeżenie)
window.langHooks=window.langHooks||[];
function applyLang(){i18nLink();if(!T[P.lang])P.lang="en";document.documentElement.lang=P.lang;document.documentElement.dir=P.lang==="ar"?"rtl":"ltr";const D=L();
  const ls=$("langSel");if(ls&&ls.value!==P.lang)ls.value=P.lang;
  document.querySelectorAll("[data-i]").forEach(e=>{const v=D[e.dataset.i];if(typeof v==="string")e.textContent=v});
  document.querySelectorAll("[data-ph]").forEach(e=>{const v=D[e.dataset.ph];if(typeof v==="string")e.placeholder=v});
  document.querySelectorAll("[data-ti]").forEach(e=>{const v=D[e.dataset.ti];if(typeof v!=="string")return;if(e.hasAttribute("title"))e.title=v;else e.dataset.tip=v}); // dymki programu przenoszą title do data-tip
  document.querySelectorAll("[data-tk]").forEach(e=>{const v=D[e.dataset.tk];if(typeof v==="string")e.dataset.tip=v});
  renderStatus();renderDX();
  for(const f of window.langHooks)try{f()}catch(e){console.error("langHook",e)}}
{const ls=$("langSel");if(ls){for(const [v,n] of LANGS){const o=document.createElement("option");o.value=v;o.textContent=v.toUpperCase();o.title=n;ls.appendChild(o)}
  ls.value=P.lang;ls.addEventListener("change",()=>{P.lang=ls.value;save();window.applyLang()})}}
// 2.0.0 (t537): suwak motywu – płynne przejście ciemny (0) → jasny (100) przez interpolację zmiennych CSS.
// Krańce = dokładnie motywy z app.css (bez stylów inline). Tła interpolowane; kolory tekstu/akcentów przełączane
// według jasności tła (czytelność w położeniach pośrednich); data-theme przełączany w tym samym punkcie.
const THV={bg:["#07080a","#ece7de"],panel:["#111214","#faf7f1"],panel2:["#181a1d","#f1ebe0"],line:["#2b2d31","#cfc3b0"],lcd:["#0d0904","#e3d8c2"],
  btn:["#1c1d20","#ede5d7"],btnon:["#2f2615","#f6d9a8"],grid:["rgba(255,255,255,.055)","rgba(60,40,10,.10)"],specbg1:["#06080c","#fdfcf9"],specbg2:["#0b0f16","#f3efe7"]};
const THF={txt:["#e9e2d4","#2a2117"],dim:["#8f8a80","#776a57"],amber:["#ffb23f","#b86200"],cyan:["#38e8ff","#0083a8"],red:["#ff4d3d","#c62a1c"],green:["#5fdc6a","#2a8a35"],axis:["#a99f8c","#5b4c37"]};
const THL={lcdtxt:["#ffb23f","#6f3800"]};
function thRGBA(c){if(c[0]==="#"){const n=parseInt(c.slice(1),16);return [n>>16&255,n>>8&255,n&255,1]}const m=c.match(/[\d.]+/g).map(Number);return [m[0],m[1],m[2],m.length>3?m[3]:1]}
function thMix(a,b,t){const x=thRGBA(a),y=thRGBA(b),r=x.map((v,i)=>v+(y[i]-v)*t);return `rgba(${Math.round(r[0])},${Math.round(r[1])},${Math.round(r[2])},${+r[3].toFixed(3)})`}
function thLum(c){const [r,g,b]=thRGBA(c).map(v=>{v/=255;return v<=.03928?v/12.92:Math.pow((v+.055)/1.055,2.4)});return .2126*r+.7152*g+.0722*b}
function applyThemeMix(){const t=Math.max(0,Math.min(100,+P.themeMix||0))/100,st=document.documentElement.style;window.themeMix=t;
  const keys=[...Object.keys(THV),...Object.keys(THF),...Object.keys(THL)];
  if(t===0||t===1){for(const k of keys)st.removeProperty("--"+k);document.documentElement.dataset.theme=t===1?"light":"dark"}
  else{for(const k in THV)st.setProperty("--"+k,thMix(THV[k][0],THV[k][1],t));
    // tekst: ten zestaw, który ma większy kontrast z interpolowanym tłem panelu (WCAG)
    const lp=thLum(thMix(THV.panel[0],THV.panel[1],t)),ld=thLum(THF.txt[0]),ll=thLum(THF.txt[1]);
    const light=(Math.max(lp,ll)+.05)/(Math.min(lp,ll)+.05)>(Math.max(lp,ld)+.05)/(Math.min(lp,ld)+.05);
    for(const k in THF)st.setProperty("--"+k,THF[k][light?1:0]);
    const lc=thLum(thMix(THV.lcd[0],THV.lcd[1],t));st.setProperty("--lcdtxt",THL.lcdtxt[lc>.18?1:0]);
    document.documentElement.dataset.theme=light?"light":"dark"}
  P.theme=t>=.5?"light":"dark";if(typeof smDial!=="undefined")smDial=null;readCss();
  const r=$("themeMix");if(r&&+r.value!==Math.round(t*100))r.value=Math.round(t*100);
  document.querySelectorAll("#themeSeg button").forEach(b=>b.classList.toggle("on",(b.dataset.v==="light"&&t===1)||(b.dataset.v==="dark"&&t===0)))}
if(P.themeMix==null)P.themeMix=P.theme==="light"?100:0;
{const sg=$("themeSeg");if(sg){const r=document.createElement("input");r.type="range";r.id="themeMix";r.min=0;r.max=100;r.step=1;r.value=P.themeMix;r.dataset.ti="themeMixTip";r.style.width="70px";sg.after(r);
  r.addEventListener("input",()=>{P.themeMix=+r.value;applyThemeMix()});r.addEventListener("change",()=>save())}}
Object.assign(T.pl,{themeMixTip:"Płynnie od ciemnego (lewo) do jasnego (prawo)."});Object.assign(T.en,{themeMixTip:"Smoothly from dark (left) to light (right)."});
$("themeSeg").addEventListener("click",e=>{const b=e.target.closest("button");if(!b)return;P.themeMix=b.dataset.v==="light"?100:0;save();applyThemeMix()});
applyThemeMix();
seg("peakSeg","peak",()=>{resetPeak();if(F)peak.set(dispB)});
// 2.0.0: powiększenie widma programu (−/+ i ×1…×8)
Object.assign(T.pl,{zoomTip:"Powiększenie widma i wodospadu w programie (tylko widok – span w radiu bez zmian). −/+ zmienia o krok."});
Object.assign(T.en,{zoomTip:"Spectrum and waterfall zoom in the program (view only – the radio span is unchanged). −/+ step."});
{const ZS=[1,2,4,8],zs=$("zoomSeg");const zupd=()=>zs.querySelectorAll("button").forEach(b=>b.classList.toggle("on",b.dataset.v===String(+P.zoom||1)));
 if(zs){zs.addEventListener("click",e=>{const b=e.target.closest("button");if(!b)return;let z=+P.zoom||1,i=ZS.indexOf(z);if(i<0)i=0;
  z=b.dataset.v==="in"?ZS[Math.min(ZS.length-1,i+1)]:b.dataset.v==="out"?ZS[Math.max(0,i-1)]:+b.dataset.v;P.zoom=z;save();zupd()});zupd()}}
seg("avgSeg","avg"); const updAuto=seg("autoSeg","auto"); seg("wfSeg","wf"); seg("stepSeg","step"); seg("dxRangeSeg","dxRange",renderDX);
$("lo").value=P.lo;$("hi").value=P.hi;
// Poziom/Zakres nie mogą się minąć: przesunięcie jednego popycha drugi (wcześniej Poziom > Zakres−5 był ignorowany)
$("lo").oninput=e=>{P.lo=+e.target.value;if(P.lo>P.hi-5){P.hi=Math.min(255,P.lo+5);P.lo=P.hi-5;$("hi").value=P.hi;e.target.value=P.lo}P.auto="0";save();updAuto()};
$("hi").oninput=e=>{P.hi=+e.target.value;if(P.hi<P.lo+5){P.lo=Math.max(0,P.hi-5);P.hi=P.lo+5;$("lo").value=P.lo;e.target.value=P.hi}P.auto="0";save();updAuto()};
const pal=$("palSel"); for(const k in PALS){const o=document.createElement("option");o.value=k;pal.appendChild(o)} pal.value=P.palette;
const palNames=()=>{for(const o of pal.options){const q=PALS[o.value];o.textContent=P.lang==="pl"?q.n:(q.ne||q.n)}};palNames();langHooks.push(palNames);
pal.onchange=()=>{P.palette=pal.value;save();buildLUT();recolorRing()};
function recolorRing(){/* historia zostaje w starych kolorach; nowe wiersze w nowej palecie */}
const bandSeg=$("bandSeg"); for(const b of BANDS){const bt=document.createElement("button");bt.dataset.v=b[0];bt.textContent=b[0];bandSeg.appendChild(bt)}
bandSeg.addEventListener("click",e=>{const b=e.target.closest("button");if(!b)return;
  if(!canTune()){showToast(L().cat_needed,true);return}
  send({cmd:"band",value:BSCODE[b.dataset.v]})}); // BS – przywołanie pasma z pamięci pasm radia (band stack), CAT OM s. 7
$("srcSeg").addEventListener("click",e=>{const b=e.target.closest("button");if(!b)return;send({cmd:"source",value:b.dataset.v});resetPeak()});
$("peakReset").onclick=()=>resetPeak();
$("dump").onclick=()=>send({cmd:"dump",frames:300});
$("quit").onclick=()=>{send({cmd:"quit"});setTimeout(()=>window.close(),300)};

// ---------------- Ustawienia (modal) ----------------
const modal=$("modal");
$("setBtn").onclick=()=>{modal.classList.add("on");send({cmd:"ports"});send({cmd:"getConfig"});fillDisp()};
$("mClose").onclick=()=>modal.classList.remove("on");
bgClick(modal,()=>modal.classList.remove("on"));
$("catRefresh").onclick=()=>send({cmd:"ports"});
$("catConn").onclick=()=>send({cmd:"catConnect",port:$("catPort").value,baud:+$("catBaud").value,stopBits:+$("catStop").value,rts:$("catRts").checked,auto:$("catAuto").checked});
$("catAuto").onchange=e=>send({cmd:"catAuto",value:e.target.checked?"on":"off"}); // zapis od razu (catauto.go)
$("catDisc").onclick=()=>send({cmd:"catDisconnect"});
let catGoT=0;$("catGo").onclick=()=>{catGoT=Date.now();const p=$("catPort")&&$("catPort").value;if(p)send({cmd:"catConnect",port:p,baud:+$("catBaud").value,stopBits:+$("catStop").value,rts:$("catRts").checked,auto:$("catAuto").checked});else send({cmd:"catGo"});$("catGo").textContent=L().catGoing;$("catGo").classList.add("busy")};
function fillDisp(){$("pkDecay").value=P.pkDecay;$("optPass").checked=P.pass;$("optPlan").checked=P.plan;$("optCenter").checked=P.center;$("optGlow").checked=P.glow}
for(const [id,key,typ] of [["pkDecay","pkDecay","n"],["optPass","pass","c"],["optPlan","plan","c"],["optCenter","center","c"],["optGlow","glow","c"]] ){
  $(id).addEventListener("change",e=>{P[key]=typ==="c"?e.target.checked:typ==="n"?(+e.target.value||0):e.target.value;save()})}
let serverCfg=null;
function applyConfig(c){const fresh=freshWin;freshWin=false;serverCfg=c;fillCWPort();
  $("catBaud").value=String((c.cat&&c.cat.baud)||38400);$("catStop").value=String((c.cat&&c.cat.stopBits)||2);$("catRts").checked=!!(c.cat&&c.cat.rts);$("catAuto").checked=!!(c.cat&&c.cat.autoConnect);
  if(c.cat&&c.cat.port)selectPort(c.cat.port);
  // ustawienia z pliku json (np. po zmianie przeglądarki) – zapis lokalny i jednorazowe przeładowanie, bez pętli
  if((!c.ui||!Object.keys(c.ui).length)&&c.langHint&&fresh&&P.lang!==c.langHint){P.lang=c.langHint;save();if(window.applyLang)applyLang()}
  // 2.0.0: ustawienia okna przeniesione z s710dr (serwer scalił je w config.ui) – raz nadpisują localStorage
  if(c.uiImport&&c.ui&&typeof c.ui==="object"&&localStorage.getItem("sTRXdr-uiImport")!==c.uiImport){localStorage.setItem("sTRXdr-uiImport",c.uiImport);
    const keep={};for(const k of ["aIn","aOut","txMic","txOut"])if(P[k]!=null&&P[k]!=="")keep[k]=P[k]; // t584: puste "" w oknie nie kasuje wyboru z pliku
    localStorage.setItem("sTRXdr",JSON.stringify(Object.assign({},DEF,c.ui,keep)));location.reload();return}
  if(c.ui&&typeof c.ui==="object"&&Object.keys(c.ui).length&&fresh&&!sessionStorage.getItem("sTRXdr-cfg-loaded")){
    sessionStorage.setItem("sTRXdr-cfg-loaded","1");
    localStorage.setItem("sTRXdr",JSON.stringify(Object.assign({},DEF,c.ui)));location.reload();return}
  // t584: nowy origin (inny port po zajętym 8712) albo wyczyszczone dane okna = puste localStorage, a wybór audio jest w pliku
  // sTRXdr.json (ui). Gdy w oknie nie ma ŻADNEGO wyboru audio, a serwer go ma – przejmij tylko klucze audio (bez nadpisywania wyboru w oknie).
  if(c.ui&&typeof c.ui==="object"&&audioRestoreFromServer(c.ui)){save();location.reload();return}
  window.onConfig&&window.onConfig(c);
}
const AUDIO_KEYS=["aIn","aOut","txMic","txOut","aInDev","aOutDev","txMicDev","txOutDev"];
function audioRestoreFromServer(ui){
  const has=k=>P[k]!=null&&P[k]!=="";
  if(["aIn","aOut","txMic","txOut"].some(has))return false;          // okno ma własny wybór – nie ruszamy
  if(!["aIn","aOut","txMic","txOut"].some(k=>ui[k]!=null&&ui[k]!==""))return false; // serwer też nic nie ma
  let ch=false;for(const k of AUDIO_KEYS)if(ui[k]!=null&&ui[k]!==""&&P[k]!==ui[k]){P[k]=ui[k];ch=true}
  return ch;
}
function selectPort(p){const s=$("catPort");if(![...s.options].some(o=>o.value===p)){const o=document.createElement("option");o.value=p;o.textContent=p;s.appendChild(o)}s.value=p}
let cwPortList=null;
function fillCWPort(list){if(list)cwPortList=list;else list=cwPortList;const s=$("cwPort");if(!s)return;const m=(serverCfg&&serverCfg.radio&&serverCfg.radio.model)||"",keep=(serverCfg&&serverCfg.cw&&serverCfg.cw.port)||"";
  $("cwPortL").hidden=!(m==="ftdx101d"||m==="ftdx10");s.innerHTML="";const z=document.createElement("option");z.value="";z.textContent="—";s.appendChild(z);
  for(const p of list||[]){const o=document.createElement("option");o.value=p.name;o.textContent=p.name+(p.desc?" — "+p.desc:"");s.appendChild(o)}
  if(keep&&![...s.options].some(o=>o.value===keep)){const o=document.createElement("option");o.value=keep;o.textContent=keep;s.appendChild(o)}
  s.value=keep}
$("cwPort").onchange=()=>send({cmd:"cwPort",value:$("cwPort").value});
function fillPorts(list){fillCWPort(list);const s=$("catPort"),keep=s.value||(serverCfg&&serverCfg.cat.port)||"";s.innerHTML="";
  let pick=keep; for(const p of list||[]){const o=document.createElement("option");o.value=p.name;o.textContent=p.name+(p.desc?" — "+p.desc:"");s.appendChild(o);if(!pick&&/enhanced/i.test(p.desc))pick=p.name}
  if(pick)selectPort(pick)}

// ---------------- Toasty ----------------
function showToast(t,err){const d=document.createElement("div");d.textContent=t;if(err)d.className="err";$("toast").appendChild(d);setTimeout(()=>d.remove(),4500)}

// ---------------- Status ----------------
// 1.0.5: częstotliwość VFO A do wyświetlenia – ze stanu CAT, gdy połączenie jest świeże,
// także bez ramek widma (źródło „none”: 1.0.4 wyłączyło sweep i LCD zostawało na kreskach).
function vfoHz(cat,frameVfo){if(cat&&cat.connected&&cat.fa&&cat.lastRx>=0&&cat.lastRx<2000)return cat.fa;return frameVfo||0}
function paintVfo(){ // bez ramek widma (źródło none) – tylko LCD z CAT, bez zerowania osi widma
  const hz=vfoHz(catState,0),useCat=!!(catState&&catState.connected&&hz&&hz===catState.fa);
  setHtml($("vfo"),hz?`${vfoText("vfo",hz)}<small>MHz</small>`:"—.———.———<small>MHz</small>");
  $("vfoSrc").textContent=useCat?"CAT":"";
  if(useCat&&catState.md)$("opmode").textContent=CATMD[catState.md]||$("opmode").textContent;
  $("tx").classList.toggle("on",!!(catState&&(catState.tx>0||catState.radioTx)));
}
// updInfo idzie przy każdej ramce widma (do ~50/s): ten sam napis wpisany od nowa każe przeglądarce malować okno – wpisujemy tylko zmiany
const setTxt=(e,v)=>{v=String(v);if(e.textContent!==v)e.textContent=v}, setHtml=(e,v)=>{if(e.innerHTML!==v)e.innerHTML=v};
function updInfo(f,tx){
  $("tx").classList.toggle("on",tx);
  const hz=vfoHz(catState,f&&f.vfoA),useCat=!!(catState&&catState.connected&&hz&&hz===catState.fa);
  setHtml($("vfo"),hz?`${vfoText("vfo",hz)}<small>MHz</small>`:"—.———.———<small>MHz</small>"); setTxt($("vfoSrc"),useCat?"CAT":"");
  setTxt($("opmode"),(useCat&&catState.md?CATMD[catState.md]:OPN[f.op])||("?"+(f&&f.op||"")));
  const sp=f.end-f.start;setTxt($("span"),sp>=1e6?(sp/1e6)+" MHz":(sp/1e3)+" kHz");
  {const r=$("spanRO");if(r){const v=Math.round(sp*KAX/500)*500;setTxt(r,(v>=1e6?(v/1e6)+" MHz":(v/1e3)+" kHz")+((+P.zoom||1)>1?" ×"+P.zoom:""))}} // 2.0.0: faktyczny span z osi ramki (każde radio i źródło)
  const SM={"0":"3DSS Center","1":"3DSS Cursor","2":"3DSS Fixed","3":"Center (Exp)","4":"Center","5":"Center (Exp)","6":"Cursor (Exp)","7":"Cursor","8":"Cursor (Exp)","9":"Fixed (Exp)","A":"Fixed"};
  setTxt($("smode"),SM[f.code]||f.code);
  setTxt($("edges"),`${fmtMHz(f.start,3)} – ${fmtMHz(f.end,3)}`);
  setTxt($("preatt"),`${["IPO","AMP1","AMP2","?"][f.r27>>2&3]} / ${["OFF","6 dB","12 dB","18 dB"][f.r27&3]}`);
  // 1.0.6: bez surowego bajtu 27 w diagnostyce
  const Lx=L(); const note=!tx&&f.fam===1?Lx.approx:""; // przy nadawaniu bez komunikatu (Tomek 31.12)
  if($("banner").dataset.note!==note)$("banner").dataset.note=note;
  if(useCat&&f&&f.vfoA){const d=catState.fa-f.vfoA;setTxt($("axisDiag"),`${Lx.diag} ${d} Hz`)}else setTxt($("axisDiag"),"");
}
function renderStatus(){
  const Lx=L(), s=status, help=$("help"), banner=$("banner");
  if(!connected){$("dot").className="dot error";$("stText").textContent=Lx.noconn;help.style.display="none";banner.style.display="block";banner.textContent=Lx.noconn;return}
  if(!s)return;
  $("dot").className="dot "+s.state; $("stText").innerHTML=`<b>${Lx.st[s.code]||s.code}</b>`;
  // Brak CAT: komunikat, nie tryb DEMO (FTDX101D / sweep / none).
  if(!S710A.isSimSource(s.source)&&!(s.cat&&s.cat.connected)){$("stText").innerHTML+=` · ${Lx.catOff}`}
  $("fps").textContent=s.fps;$("frames").textContent=s.frames;$("sync").textContent=s.syncLoss;$("reopens").textContent=s.reopens;$("readerr").textContent=s.readErrors;$("short").textContent=s.shortReads;
  $("ver").textContent=s.version; $("lib").textContent=s.lib?("FTDI: "+s.lib):"";
  const sim=S710A.isSimSource(s.source);
  if(lastSource!==null&&s.source!==lastSource){F=null;haveData=false;resetPeak();rowsFilled=0;rowMeta.fill(null);$("vfo").innerHTML="—.———.———<small>MHz</small>"}
  lastSource=s.source;
  $("srcBadge").textContent=(s.source||"").toUpperCase()+(sim?" · "+(s.source==="replay"?Lx.rec:Lx.sim):""); $("srcBadge").className="badge"+(sim?" sim":"");
  $("srcSeg").querySelectorAll("button").forEach(b=>{
    const on=s.source==="replay"?b.dataset.v==="replay":b.dataset.v==="radio";
    b.classList.toggle("on",on);
  }); if(s.source==="replay")$("replayBtn").style.display="";
  $("dumpInfo").textContent=s.dumping?`${Lx.dumping} ${s.dumpLeft}`:(s.dumpFile?`${Lx.saved} ${s.dumpFile}`:""); $("dump").disabled=s.dumping;
  catState=s.rig; if(catState&&(catState.tx>0||catState.radioTx))window.S3D&&S3D.txKeep(); // też gdy radio przy TX nie śle widma
  maxAge=P.fAge?+P.fAge:(s.maxAge||30);
  if(F)updInfo(F,!!(F.flags&1)||!!(catState&&(catState.tx>0||catState.radioTx)));
  else paintVfo();
  const cc=$("catChip"); if(s.cat&&s.cat.connected){const ok=s.cat.lastRx>=0&&s.cat.lastRx<2000;cc.className="chip "+(ok?"ok":"wait");cc.textContent="CAT "+s.cat.port+(ok?(s.cat.idNote?" ⚠":" ✓"):" …");cc.title=(ok?"":Lx.catNoRx+(s.cat.err?" — "+s.cat.err:""))+(s.cat.idNote?(ok?"":" — ")+s.cat.idNote:"")}
  else{cc.className="chip";cc.textContent=Lx.catOff;cc.title=s.cat&&s.cat.err||""}
  // 1.0.7: bez połączenia CAT – w miejscu wskaźnika przycisk „Połącz CAT” (zapisane ustawienia; Rozłącz w Ustawieniach)
  {const g=$("catGo"),on=!!(s.cat&&s.cat.connected);if(on)catGoT=0;const busy=catGoT&&Date.now()-catGoT<8000,err=!on&&s.cat&&s.cat.err;
   cc.style.display=on?"":"none";g.style.display=on?"none":"";g.className="btn sm catgo"+(busy?" busy":err?" err":"");g.textContent=busy?Lx.catGoing:Lx.catGo;g.title=err?Lx.cat_err+" "+s.cat.err:"";g.disabled=!!busy}
  { const cl=s.cluster||{}, srcs=cl.srcs||{}, on=Object.entries(srcs).filter(([k,v])=>v.st!=="off"), okN=on.filter(([k,v])=>v.st==="ok");
    const ch=$("clChip"); ch.className="chip "+(!on.length?"":okN.length===on.length?"ok":okN.length?"wait":on.some(([k,v])=>v.st==="error")?"err":"wait");
    ch.textContent="DX: "+(!on.length?Lx.clOff:okN.map(([k])=>SRCN[k]||k).join("+")||"…");
    ch.title=Object.entries(srcs).map(([k,v])=>`${SRCN[k]||k}: ${(Lx.clSt||{})[v.st]||v.st}${v.n?" ("+v.n+")":""}${v.err?" — "+v.err:""}`).join("\n")+(cl.node?"\ntelnet: "+cl.node:""); }
  const tb=canTune(); bandSeg.querySelectorAll("button").forEach(b=>b.disabled=!tb);
  if(s.state==="error"){help.style.display="flex";banner.style.display="none";
    {const hh=`<h2>${Lx.st[s.code]||s.code}</h2>${helpHTML(s.code,P.lang,s.exeDir||".")}${s.detail?`<span class="det">${esc(s.detail)}</span>`:""}`;if(hh!==helpLast){helpLast=hh;$("helpBox").innerHTML=hh}}}
  else{help.style.display="none";const note=banner.dataset.note||"",rg=s.rig||{};
    const show=s.state==="wait"?!((s.code==="sync_lost"||s.code==="stalled")&&(rg.tx>0||rg.radioTx)):note; // przerwa w widmie przy nadawaniu jest normalna
    banner.style.display=show?"block":"none";
    if(s.state==="wait")banner.textContent=(Lx.st[s.code]||s.code)+(s.detail?" — "+s.detail:"")+(s.code==="sync_lost"||s.code==="stalled"?(P.lang==="pl"?" (podczas nadawania to normalne)":" (normal while transmitting)"):"");
    else if(note)banner.textContent=note;else banner.textContent="";}
}
$("helpBox")&&$("helpBox").addEventListener("click",e=>{if(e.target.closest("[data-zadig]"))send({cmd:"zadig"});else if(e.target.closest("[data-retry]"))send({cmd:"source",value:"radio"})});
function esc(t){return String(t).replace(/[&<>"]/g,c=>({"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;"}[c]))}

// ---------------- Pętla rysowania ----------------
let lastWfKey="";
function loop(now){
  if(window.cpuSkip&&cpuSkip(now)){requestAnimationFrame(loop);return} // „Oszczędzaj procesor” (cpusave.js)
  drawSpec(now);
  const key=rTop+"|"+(view.cs|0)+"|"+(view.cv|0)+"|"+(hover&&hover.el===wf?hover.x:"")+"|"+wf.clientWidth+"x"+wf.clientHeight+"|"+P.wf;
  const kx=key+(window.wfxKey?wfxKey():"");
  if(window.S3D&&S3D.on())S3D.draw(); // 3.1.0: widmo 3D zamiast wodospadu
  else if(kx!==lastWfKey||wfDirtyAll){drawWF();lastWfKey=kx;wfDirtyAll=false}
  requestAnimationFrame(loop);
}
setInterval(()=>{const d=new Date();$("utc").textContent=fmtHM(d,{sec:true})},500);
setInterval(()=>{spotNow=Date.now();renderDX()},2000);

// ---------------- WebSocket ----------------
function send(o){if(window.txDataGuard&&!txDataGuard(o))return;if(ws&&ws.readyState===1)ws.send(JSON.stringify(o))}
function sendBin(b){if(ws&&ws.readyState===1&&ws.bufferedAmount<256*1024)ws.send(b)}
function connect(){
  ws=new WebSocket(`${location.protocol==="https:"?"wss":"ws"}://${location.host}/ws`);ws.binaryType="arraybuffer";
  ws.onopen=()=>{connected=true;renderStatus();window.onWsOpen&&window.onWsOpen()};
  ws.onmessage=e=>{if(typeof e.data!=="string"){const t=new Uint8Array(e.data,0,1)[0];if(t===2)onFrame(e.data);else window.onBin&&window.onBin(t,e.data);return}
    const m=JSON.parse(e.data),kept=m.type==="config"&&window.setKeep&&setKeep(); // setkeep.js: niezapisane pola Ustawień
    window.onMsg&&window.onMsg(m);
    switch(m.type){
      case "status":status=m;{const r=m.rig||{};SMV.feed(r.sm,r.po,r.tx>0||r.radioTx)}renderStatus();window.onStatus&&window.onStatus(m);break;
      case "m":SMV.feed(m.sm,m.po,m.tx);window.vfoFeed&&vfoFeed(m.fa);break; // 3.0.3: S-metr co 100 ms (smval.js)
      case "sweepMute":if(typeof host!=="undefined")host.sweepMute(m.on);break; // 3.0.3: pomiary sweepu poza QRG
      case "spots":spots=m.spots||[];spotNow=m.now||Date.now();renderDX();break;
      case "ports":fillPorts(m.ports);break;
      case "config":applyConfig(m.config);break;
      case "toast":{const Lx=L();const err=/err|needed|only|lost|confirm/.test(m.code);let tt=Lx[m.code]||m.code;tt=tt.includes("{l}")?tt.replace("{l}",m.detail||"4"):tt.includes("{p}")?tt.split("{p}").join(m.detail||"?"):tt+(m.detail?" "+m.detail:"");showToast(tt,err);if(m.code==="cat_ok")modal.classList.remove("on");break}
    }
    kept&&kept()};
  ws.onclose=()=>{connected=false;ws=null;renderStatus();window.onWsClose&&window.onWsClose();setTimeout(connect,1500)};
}
readCss(); buildLUT(); applyLang(); requestAnimationFrame(loop);
// po załadowaniu panel.js/v1.js/sstv.js (haki onMsg/onConfig/onWsOpen już są)
if(document.readyState==="loading")document.addEventListener("DOMContentLoaded",connect);else connect();

