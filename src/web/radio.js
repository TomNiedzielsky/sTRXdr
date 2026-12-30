// SPDX-License-Identifier: GPL-3.0-only
// sTRXdr: wybór radia (Ustawienia → Radio), ukrywanie funkcji, których radio nie ma (caps z serwera), tabele szerokości filtrów.
(function(){
Object.assign(T.pl,{openExe:"📁 Otwórz folder programu",rxSelTip:"FTDX101D / IC-7610: którym odbiornikiem steruje program (MAIN albo SUB). Przy SUB te same przyciski (IPO/AMP, ATT, AGC, NB, DNR, emisja, szerokość, SHIFT, RF/SQL, S-metr) sterują odbiornikiem SUB – jak przycisk MAIN/SUB w radiu. FTDX101D: głośność AF ma osobne suwaki MAIN i SUB. Nie zmienia VFO nadawania. Widmo jest zawsze z MAIN.",ftdiPick:"Wskaż folder z bibliotekami FTDI",ftdiH:"Wskaż rozpakowany folder LibFT4222 (np. LibFT4222-v1.4.8) – program sam znajdzie LibFT4222-64.dll i ftd2xx.dll (64-bit), sprawdzi je i skopiuje do swojego folderu ustawień.",ftdiNone:"W tym folderze nie ma LibFT4222-64.dll ani ftd2xx.dll.",ftdiOk:"Zapisano biblioteki FTDI:",clCallGo:"zmień w „Stacja i QRZ”",needCall:"Wpisz swój znak i lokator (Ustawienia → Stacja i QRZ) – używane w FT8, logu, klastrze i mapie.",rdExt:"Zewnętrzny serwer rtl_tcp (zamiast dołączonego do sTRXdr)",spanRoTip:"Faktyczna szerokość widma odczytana z ramki (z radia albo SDR).",zadig_err:"Zadig:",tRadio:"Radio",rdModel:"Radio",rdCiv:"Adres CI-V (hex)",rdCivH:"IC-7300: 94h, IC-7300MK2: B6h, IC-7610: 98h (MENU > SET > Connectors > CI-V > CI-V Address)",catHintY2:"FTDX10 / FTDX3000: port „Enhanced COM Port”; w radiu CAT RATE taki jak w programie (38400), CAT RTS = ENABLE. Bity stopu: 1. DTR zawsze wyłączone.",scY2:"To radio nie wysyła widma przez USB/CAT. Wybierz zewnętrzny SDR albo sweep S-metrem (przestraja VFO radia).",
 rdVct:"Ustaw VC TUNE przy połączeniu (komenda VT – eksperymentalne, do sprawdzenia na radiu)",rdVctMain:"VC TUNE MAIN włączony",rdVctSub:"VC TUNE SUB włączony",
 rdScope:"Widmo i wodospad",rdScB:"Wbudowane w radiu",rdScS:"Zewnętrzny SDR (RTL-SDR / SDRplay)",rdScW:"Sweep S-metrem",rdScN:"Bez widma",
 rdHost:"Serwer rtl_tcp",rdFeed:"Sygnał do SDR",rdFeedRF:"w.cz. (antena / RX OUT) – SDR stroi się za VFO",rdFeedIF:"wyjście IF radia",rdIf:"Częstotliwość IF (Hz)",rdInv:"widmo odwrócone",
 rdOff:"Korekta (Hz) / ppm",rdGain:"Wzmocnienie (dB, 0 = auto)",rdDirect:"Direct sampling",rdDirQ:"Q (RTL-SDR V3 < 24 MHz)",rdRate:"Próbkowanie / szerokość widma",rdDrv:"Sterowniki i serwery",
 rdSdrH:"sTRXdr sam szuka i uruchamia serwer SDR (rtl_tcp dla RTL-SDR, rsp_tcp dla SDRplay) – nic nie uruchamiasz w CMD. Wybierz model SDR na górze, procedura krok po kroku pokaże się pod listą. „Zewnętrzny serwer” zaznacz tylko, gdy serwer działa na innym komputerze.",
 rdSwSpan:"Zakres sweepu",rdSwStep:"krok",rdSwConfirm:"Sweep S-metrem będzie PRZESTRAJAĆ VFO A radia w krótkich przerwach (zawsze wraca na Twoją częstotliwość). Włączony tylko na czas tej sesji programu (po restarcie sweep jest znów wyłączony). Kontynuować?",rdSwH:"Sweep przestraja radio po kolei w widocznym zakresie widma (tryb FIX) i czyta S-metr; zawsze wraca na Twoją częstotliwość. Stop, bramka i ustawienia – przyciski nad widmem. Nie działa podczas nadawania, CW i modułów FT8/PSK31/SSTV/FM.",
 rdSave:"Zapisz i zastosuj",rdH:"Zmiana radia nie wymaga ponownej instalacji. Ustawienia modułów (FT8, PSK31, SSTV, CW) są zapamiętywane osobno dla każdego radia. Funkcje, których wybrane radio nie ma, są ukryte.",
 rdSaved:"Zapisano – radio: ",rdBadCiv:"Adres CI-V: 02–DF (hex)",drvCP:"Sterownik USB (CP210x)",
 catHintMK2:"CI-V przez USB-C: w radiu nie ustawia się prędkości (menu CI-V Baud Rate dotyczy tylko gniazda REMOTE) – w programie zostaw 115200. CI-V Address B6h (lub jak w Ustawienia → Radio). Port: CI-V radia (USB A).",catHint891:"FT-891: port „Enhanced COM Port”; w radiu menu 05-06 CAT RATE taki jak w programie (38400), 05-08 CAT RTS = ENABLE. USB w FT-891 to tylko CAT – dźwięk do emisji cyfrowych przez gniazdo DATA i osobny interfejs audio.",
 scMk2:"IC-7300MK2: widmo przez CI-V (komenda 27) z portu USB – program sam je włącza, w radiu nic nie trzeba ustawiać.",
 catHintIC:"CI-V: w radiu MENU > SET > Connectors > CI-V: CI-V USB Baud Rate taki jak w programie (do widma 115200), CI-V Address 94h (lub jak w Ustawienia → Radio). Bity stopu: 1. Kabel USB: CP2102 (sterownik Silicon Labs CP210x).",
 catHintDX:"FTDX101D: port „Enhanced COM Port” z pary CP210x; w radiu CAT RATE (EX030111) taki jak w programie (38400; fabrycznie 4800). CAT RTS (EX030113) fabrycznie ON: radio wysyła tylko przy aktywnym RTS. Program na porcie Enhanced ma RTS włączone (DTR zawsze wyłączone). Jeśli nadal milczy, w radiu ustaw CAT RTS = OFF. Bity stopu: 1 (instrukcja FTDX101 nie podaje bitów stopu). DTR zawsze wyłączone.",
 aboutD:"panel SDR dla Yaesu FT-710, FTDX101D i Icom IC-7300",gplD:"Program na licencji GNU GPL v3 – bez żadnej gwarancji. Kod źródłowy u autora.",gplT:"GNU GPL v3 – bez gwarancji",betaT:"sTRXdr",
 scFt:"FT-710: widmo z radia przez układ FT4222 (USB). Wymaga sterownika FTDI D2XX i LibFT4222 (Ustawienia → CAT) oraz w radiu SCU-LAN10 = ON.",
 scIc:"IC-7300: widmo przez CI-V (komenda 27). W radiu: MENU > SET > Connectors > CI-V: CI-V USB Port = Unlink from [REMOTE], CI-V USB Baud Rate = 115200; w programie (CAT) 115200 bd.",
 scDx:"FTDX101D nie wysyła widma przez USB/CAT. Wybierz płytkę na gnieździe ACC albo zewnętrzny SDR (wyjście IF OUT albo RX OUT z tyłu radia). Sweep S-metrem jest tylko dla świadomych: przestraja VFO radia.",
 scSdr:"Zewnętrzny SDR przez protokół rtl_tcp (RTL-SDR, SDRplay RSP1B przez rsp_tcp).",scSw:"Sweep S-metrem – działa z każdym radiem, tylko tryb FIX.",scNone:"Bez widma – panel sterowania działa normalnie.",
 ioNone:"To radio nie ma wyjścia IF ani RX OUT – SDR potrzebuje własnej anteny albo rozgałęźnika z ochroną przed mocą nadajnika (przełącznik/limiter). Nigdy nie podłączaj SDR bezpośrednio do gniazda antenowego radia!",
 ioIF:"Wyjście IF: ",ioRF:"Wyjście w.cz.: ",
 rdHamlib:"Inne radio (Hamlib)",hlMode:"Połączenie z rigctld",hlLocal:"własny rigctld (uruchamia sTRXdr)",hlExt:"zewnętrzny rigctld (host:port)",hlDl:"Pobierz Hamlib",
 hlModel:"Model radia (Hamlib)",hlFindPh:"szukaj…",hlPort:"Port COM / prędkość",hlPortPh:"COM3",hlPtt:"PTT (nadawanie)",hlPttCat:"przez CAT",hlPttPh:"port jak CAT",hlPttH:"Dla radiów bez PTT przez CAT (np. IC-725): wybierz tę samą linię, RTS albo DTR, która działa w WSJT-X. Puste pole portu = ten sam port co CAT. Pierwszą próbę zrób na sztucznym obciążeniu i małej mocy.",hlBaudDef:"domyślna modelu",hlDir:"Folder z rigctld (opcjonalnie)",hlDirPh:"C:\Hamlib\bin",
 hlHost:"Serwer rigctld",hlH:"Hamlib obsługuje kilkaset transceiverów: częstotliwość, emisja, PTT, moc i S-metr, a także NB, DNR, DNF, przedwzmacniacz, tłumik, AGC, SPLIT i inne – jeśli zna je Twoje radio (reszta przycisków jest wyszarzona). Widma z radia przez Hamlib nie ma – wodospad z SDR, sweep albo bez widma. rigctld działa tylko przy tym profilu i jest zamykany razem z połączeniem.",
 catHintHL:"Hamlib: model radia, port COM i prędkość ustawiasz w Ustawienia → Radio (pola portu powyżej są dla transceiverów natywnych). Połącz CAT uruchamia rigctld albo łączy z zewnętrznym rigctld.",
 hlBinOk:"rigctld: ",hlBinNo:"Brak rigctld – pobierz Hamlib (ok. 3 MB, oficjalne wydanie) albo wskaż folder z rigctld.",hlBinNoOs:"Brak rigctld w PATH – zainstaluj Hamlib z pakietów systemu.",
 hlDling:"Pobieranie",hlDlErr:"Hamlib – błąd pobierania: ",hlDlOk:"Hamlib pobrany – rigctld gotowy.",hlPick:"— wybierz model —",hlNoList:"(lista modeli po pobraniu Hamlib – albo wpisz numer)",
 hlBadModel:"Hamlib: podaj numer modelu radia (np. 1 = Dummy, 1035 = FT-991/FT-991A, 1049 = FT-710).",scHl:"Hamlib nie przesyła widma radia – wybierz zewnętrzny SDR, sweep S-metrem albo pracę bez widma."});
Object.assign(T.en,{openExe:"📁 Open program folder",rxSelTip:"FTDX101D / IC-7610: which receiver the program controls (MAIN or SUB). With SUB the same controls (IPO/AMP, ATT, AGC, NB, DNR, mode, width, SHIFT, RF/SQL, S-meter) work on the SUB receiver – like the MAIN/SUB button on the radio. FTDX101D: AF gain has separate MAIN and SUB sliders. Does not change the TX VFO. The scope is always MAIN.",ftdiPick:"Pick the folder with FTDI libraries",ftdiH:"Pick the unpacked LibFT4222 folder (e.g. LibFT4222-v1.4.8) – the program finds LibFT4222-64.dll and ftd2xx.dll (64-bit), checks them and copies them to its settings folder.",ftdiNone:"No LibFT4222-64.dll or ftd2xx.dll in this folder.",ftdiOk:"FTDI libraries saved:",clCallGo:"change in “Station & QRZ”",needCall:"Enter your callsign and locator (Settings → Station & QRZ) – used by FT8, log, cluster and map.",rdExt:"External rtl_tcp server (instead of the one bundled with sTRXdr)",spanRoTip:"Actual spectrum width read from the frame (radio or SDR).",zadig_err:"Zadig:",tRadio:"Radio",rdModel:"Radio",rdCiv:"CI-V address (hex)",rdCivH:"IC-7300: 94h, IC-7300MK2: B6h, IC-7610: 98h (MENU > SET > Connectors > CI-V > CI-V Address)",catHintY2:"FTDX10 / FTDX3000: use the “Enhanced COM Port”; set CAT RATE in the radio as here (38400), CAT RTS = ENABLE. Stop bits: 1. DTR always off.",scY2:"This radio does not send spectrum data over USB/CAT. Choose an external SDR or the S-meter sweep (it moves the radio VFO).",
 rdVct:"Set VC TUNE on connect (VT command – experimental, to be verified on the radio)",rdVctMain:"VC TUNE MAIN on",rdVctSub:"VC TUNE SUB on",
 rdScope:"Spectrum and waterfall",rdScB:"Built into the radio",rdScS:"External SDR (RTL-SDR / SDRplay)",rdScW:"S-meter sweep",rdScN:"No spectrum",
 rdHost:"rtl_tcp server",rdFeed:"SDR input",rdFeedRF:"RF (antenna / RX OUT) – SDR follows the VFO",rdFeedIF:"radio IF output",rdIf:"IF frequency (Hz)",rdInv:"inverted spectrum",
 rdOff:"Correction (Hz) / ppm",rdGain:"Gain (dB, 0 = auto)",rdDirect:"Direct sampling",rdDirQ:"Q (RTL-SDR V3 < 24 MHz)",rdRate:"Sample rate / spectrum width",rdDrv:"Drivers and servers",
 rdSdrH:"sTRXdr finds and starts the SDR server itself (rtl_tcp for RTL-SDR, rsp_tcp for SDRplay) – nothing to run in CMD. Pick the SDR model at the top; the step-by-step procedure appears below it. Tick “External server” only when the server runs on another computer.",
 rdSwSpan:"Sweep range",rdSwStep:"step",rdSwConfirm:"The S-meter sweep will RETUNE the radio VFO A in short gaps (it always returns to your frequency). It is enabled only for this program session (after a restart the sweep is off again). Continue?",rdSwH:"The sweep retunes the radio step by step across the visible spectrum range (FIX mode) and reads the S-meter; it always returns to your frequency. Stop, gate and settings – buttons above the spectrum. It does not run during TX, CW or the FT8/PSK31/SSTV/FM modules.",
 rdSave:"Save and apply",rdH:"Changing the radio does not need a reinstall. Module settings (FT8, PSK31, SSTV, CW) are kept separately for each radio. Functions the selected radio lacks are hidden.",
 rdSaved:"Saved – radio: ",rdBadCiv:"CI-V address: 02–DF (hex)",drvCP:"USB driver (CP210x)",
 catHintMK2:"CI-V over USB-C: the radio has no baud rate setting for USB (the CI-V Baud Rate menu applies only to the REMOTE jack) – leave 115200 here. CI-V Address B6h (or as in Settings → Radio). Port: the radio's CI-V port (USB A).",catHint891:"FT-891: “Enhanced COM Port”; in the radio menu 05-06 CAT RATE same as here (38400), 05-08 CAT RTS = ENABLE. USB on the FT-891 is CAT only – audio for digital modes goes through the DATA jack and a separate audio interface.",
 scMk2:"IC-7300MK2: spectrum over CI-V (command 27) from the USB port – the program turns it on, nothing to set in the radio.",
 catHintIC:"CI-V: in the radio MENU > SET > Connectors > CI-V: CI-V USB Baud Rate same as here (115200 for the spectrum), CI-V Address 94h (or as in Settings → Radio). Stop bits: 1. USB cable: CP2102 (Silicon Labs CP210x driver).",
 catHintDX:"FTDX101D: use the “Enhanced COM Port” of the CP210x pair; set CAT RATE (EX030111) as here (38400; factory default 4800). CAT RTS (EX030113) is ON from the factory: the radio transmits only while RTS is asserted. On the Enhanced port the program turns RTS on (DTR always off). If the radio is still silent, set CAT RTS = OFF in the radio. Stop bits: 1 (the FTDX101 manual does not specify stop bits). DTR is always off.",
 aboutD:"SDR panel for Yaesu FT-710, FTDX101D and Icom IC-7300",gplD:"Licensed under GNU GPL v3 – no warranty. Source code from the author.",gplT:"GNU GPL v3 – no warranty",betaT:"sTRXdr",
 scFt:"FT-710: spectrum from the radio via the FT4222 chip (USB). Needs FTDI D2XX and LibFT4222 drivers (Settings → CAT) and SCU-LAN10 = ON in the radio.",
 scIc:"IC-7300: spectrum over CI-V (command 27). In the radio: MENU > SET > Connectors > CI-V: CI-V USB Port = Unlink from [REMOTE], CI-V USB Baud Rate = 115200; set 115200 baud in CAT here.",
 scDx:"FTDX101D does not send spectrum data over USB/CAT. Choose a board on the ACC socket or an external SDR (IF OUT or RX OUT on the rear panel). The S-meter sweep is for deliberate use only: it moves the radio VFO.",
 scSdr:"External SDR via the rtl_tcp protocol (RTL-SDR, SDRplay RSP1B via rsp_tcp).",scSw:"S-meter sweep – works with any radio, FIX mode only.",scNone:"No spectrum – the control panel works normally.",
 ioNone:"This radio has no IF or RX OUT – the SDR needs its own antenna or a splitter with TX protection (switch/limiter). Never connect an SDR directly to the radio's antenna jack!",
 ioIF:"IF output: ",ioRF:"RF output: ",
 rdHamlib:"Other radio (Hamlib)",hlMode:"rigctld connection",hlLocal:"own rigctld (started by sTRXdr)",hlExt:"external rigctld (host:port)",hlDl:"Download Hamlib",
 hlModel:"Radio model (Hamlib)",hlFindPh:"search…",hlPort:"COM port / speed",hlPortPh:"COM3",hlPtt:"PTT (transmit)",hlPttCat:"via CAT",hlPttPh:"same port as CAT",hlPttH:"For radios without PTT via CAT (e.g. IC-725): choose the same line, RTS or DTR, that works in WSJT-X. Empty port field = the same port as CAT. Make the first test into a dummy load at low power.",hlBaudDef:"model default",hlDir:"rigctld folder (optional)",hlDirPh:"C:\Hamlib\bin",
 hlHost:"rigctld server",hlH:"Hamlib supports hundreds of transceivers: frequency, mode, PTT, power and S-meter, plus NB, DNR, DNF, preamp, attenuator, AGC, SPLIT and more if your radio supports them (other buttons are greyed out). Hamlib provides no radio spectrum – use an external SDR, the S-meter sweep or no spectrum. rigctld runs only with this profile and is closed together with the connection.",
 catHintHL:"Hamlib: the radio model, COM port and speed are set in Settings → Radio (the port fields above are for native radios). Connect CAT starts rigctld or connects to an external rigctld.",
 hlBinOk:"rigctld: ",hlBinNo:"rigctld not found – download Hamlib (about 3 MB, official release) or point to a folder with rigctld.",hlBinNoOs:"rigctld not found in PATH – install Hamlib from your system packages.",
 hlDling:"Downloading",hlDlErr:"Hamlib – download error: ",hlDlOk:"Hamlib downloaded – rigctld ready.",hlPick:"— choose a model —",hlNoList:"(model list after downloading Hamlib – or type the number)",
 hlBadModel:"Hamlib: enter the radio model number (e.g. 1 = Dummy, 1035 = FT-991/FT-991A, 1049 = FT-710).",scHl:"Hamlib provides no radio spectrum – choose an external SDR, the S-meter sweep or no spectrum."});
const D=()=>L();
window.RADIO=null;
const SS_SDR=["ftdx101d","ftdx10"]; // 2.2.2: SPAN ekranu radia (SS05/SS06) = szerokość widma SDR (jak ssSpanSDR w radio.go)
function show(el,on){if(el)el.style.display=on?"":"none"}
function hideRow(id,on,closest){const e=$(id);if(!e)return;const r=closest?e.closest(closest)||e:e;show(r,on)}
function rebuildSeg(id,labels){const s=$(id);if(!s||!labels)return;s.innerHTML="";labels.forEach((t,i)=>{const b=document.createElement("button");b.dataset.v=String(i);b.textContent=t;s.appendChild(b)})}
function applyRadio(r){if(!r||!r.caps)return;window.RADIO=r;const c=r.caps,h=c.has||{},id=c.id;
  document.body.className=document.body.className.replace(/\b(r-\S+|nocap-\S+)\b/g,"").trim();
  document.body.classList.add("r-"+id);for(const k in h)if(h[k]===false)document.body.classList.add("nocap-"+k);
  document.querySelectorAll("[data-radio]").forEach(e=>show(e,e.dataset.radio.split(",").includes(id)));
  const n=$("rigName");if(n)n.textContent=c.model.replace(/^(Yaesu|Icom) /,"");
  // tabele szerokości (indeks SH/1A 03 → Hz)
  if(c.ssbw&&c.ssbw.length){SSBW=c.ssbw.map((w,i)=>i===0&&c.proto==="yaesu"?"(def)":w);CWW=c.cww.map((w,i)=>i===0&&c.proto==="yaesu"?"(def)":w);widthMd=""}
  // ATT/PRE wg radia
  const raS=$("raSeg");if(raS&&[...raS.children].slice(1).map(b=>b.textContent).join()!==c.att.slice(1).map(t=>t.replace(" dB","")).join())rebuildSeg("raSeg",c.att.map(t=>t==="OFF"?(D().off||"OFF"):t.replace(" dB","")));
  const paS=$("paSeg");if(paS&&paS.children.length!==c.pre.length||paS&&paS.firstChild&&paS.firstChild.textContent!==(c.pre[0]==="OFF"?(D().off||"OFF"):c.pre[0]))rebuildSeg("paSeg",c.pre.map(t=>t==="OFF"?(D().off||"OFF"):t));
  // AGC
  document.querySelectorAll("#gtSeg button").forEach(b=>show(b,(c.agc||[]).includes(+b.dataset.v)));
  // FINE/FAST
  document.querySelectorAll("#fnSeg button").forEach(b=>show(b,h.fine!==false&&(b.dataset.v!=="2"||h.fast!==false)));
  show($("fnSeg"),h.fine!==false);
  hamlibDim(id==="hamlib"?h:null,c);
  // SHIFT, NAR, CONTOUR/APF, AMC, P-EQ, span/tryb widma, BK delay
  const is=$("ifShift");if(is){show(is.parentElement,h.shift!==false);const l=is.parentElement.previousElementSibling;if(l&&l.classList.contains("lbl"))show(l,h.shift!==false)}
  show($("xNA"),h.nar!==false);show($("xNL"),h.nbLevel!==false);show($("xRL"),h.dnrLevel!==false);show($("xDnrL")&&$("xDnrL").parentElement,h.dnrLevel!==false);
  show($("d-co"),h.contour!==false);
  hideRow("xAo2",h.amc!==false,".vrow");hideRow("xAo",h.amc!==false,".arow");
  hideRow("xEqOn",h.eq!==false,".arow");show($("txEqCv"),h.eq!==false);show($("txEq"),h.eq!==false);
  const builtin=r.conf&&r.conf.scope==="builtin";
  // 2.0.0 (t517–t523): belka SPAN także na FTDX101D z SDR (SS05/SS06 z instrukcji CAT FTDX101 s. 23; span z radia = szerokość widma SDR) i na IC-7300 (27 15/27 14)
  const spanBar=h.spanCtl!==false&&(builtin||(SS_SDR.includes(id)&&r.conf&&(r.conf.scope==="sdr"||r.conf.scope==="acc")));
  const sweepSrc=r.conf&&r.conf.scope==="sweep";
  show($("spanSeg"),spanBar);show($("scopeSeg"),spanBar||sweepSrc);
  {const cb=$("scopeSeg").querySelector('[data-v="4"]');if(cb)cb.disabled=!!sweepSrc} // 3.0.3 (t985u): sweep tylko w trybie FIX
  show($("rigClockRow"),!!h.clock); // 3.0.3: DT tylko w radiach z DT w instrukcji CAT
  show($("cropWrap"),spanBar&&id==="ft710");
  {const c8=$("spanSeg").querySelector('[data-v="8c"]');show(c8,spanBar&&id==="ft710")}
  {const v=r.rxSub&&(id==="ftdx101d"||id==="ic7610")?"sub":"main";document.querySelectorAll("#rxSelSeg button").forEach(b=>b.classList.toggle("on",b.dataset.v===v));rxSubMark(v)}
  fillForm(r);formVis()}
window.applyRadio=applyRadio;
// Hamlib: przyciski funkcji, których wybrane radio nie ma, są wyszarzone (h=null: inne radia – wszystko czynne)
const HL_DIM={xNB:"nb",xNR:"dnr",xDnr:"dnr",xBC:"dnf",xST:"split",xSV:"swap",xAB:"copy",atuBtn:"atu",tuneBtn:"tune",xMg:"mic",xMg2:"mic",xPl:"proc",xPl2:"proc"};
function hamlibDim(h,c){for(const id in HL_DIM){const e=$(id);if(e)e.disabled=!!h&&!h[HL_DIM[id]]}
  for(const [id,n] of [["paSeg",c.pre.length],["raSeg",c.att.length]])for(const b of $(id).children)b.disabled=!!h&&n<2}
// 3.1.2 (zgłoszenie IK3CHK): przy SUB widać, czym steruje program – klasa body.rxsub (v1.css: znaczek „SUB” w Odbiorniku, ramka ATT/IPO)
function rxSubMark(v){document.body.classList.toggle("rxsub",v==="sub")}
$("rxSelSeg")&&$("rxSelSeg").addEventListener("click",e=>{const b=e.target.closest("button");if(!b)return;send({cmd:"rxSel",value:b.dataset.v});document.querySelectorAll("#rxSelSeg button").forEach(x=>x.classList.toggle("on",x===b));rxSubMark(b.dataset.v)});
// 2.0.0: biblioteki FTDI z jednego folderu (rekurencyjnie; preferowane amd64/x64, i386 pomijane)
if($("ftdiPick")){$("ftdiPick").onclick=()=>$("ftdiDir").click();
 $("ftdiDir").onchange=async()=>{const fs=[...$("ftdiDir").files],ok=[],errs=[];
  for(const want of ["ftd2xx.dll","libft4222-64.dll","libft4222.so","libft4222.dylib","libftd2xx.dylib"]){const c=fs.filter(f=>{const n=f.name.toLowerCase();return (n===want||(want==="ftd2xx.dll"&&n==="ftd2xx64.dll")||(want==="libft4222.so"&&/^libft4222\.so\.\d/.test(n)&&/x86_64/.test(f.webkitRelativePath))||(/\.dylib$/.test(want)&&n.startsWith(want.slice(0,-6)+".")&&n.endsWith(".dylib")))&&!/i386|x86[\/\\]/i.test(f.webkitRelativePath)});
   c.sort((a,b)=>(/amd64|x64/i.test(b.webkitRelativePath)?1:0)-(/amd64|x64/i.test(a.webkitRelativePath)?1:0));
   for(const f of c){const r=await fetch("/api/ftdilib?name="+encodeURIComponent(f.name),{method:"POST",body:f});if(r.ok){ok.push(f.name);break}errs.push(await r.text())}}
  $("ftdiDir").value="";
  if(ok.length){showToast(D().ftdiOk+" "+ok.join(", "));$("ftdiSt").textContent="✓ "+ok.join(", ");send({cmd:"source",value:"radio"})}
  else showToast(errs[0]||D().ftdiNone,true)}}
$("clCallGo")&&($("clCallGo").onclick=()=>{const b=document.querySelector('#setTabs [data-v="st"]');b&&b.click()});
// ---- Ustawienia → Radio ----
let formFor="";
function fillForm(r){const k=r.conf||{},s=k.sdr||{};const key=JSON.stringify(k);if(formFor===key)return;formFor=key;
  $("rdModel").value=k.model||"ft710";$("rdCiv").value=((k.civAddr||148)).toString(16).toUpperCase();
  $("rdVct").checked=!!k.vcTuneSet;$("rdVctMain").checked=!!k.vcTuneMain;$("rdVctSub").checked=!!k.vcTuneSub;
  $("rdScope").value=k.scope||"builtin";$("rdHost").value=s.host||"127.0.0.1";$("rdExt").checked=!!s.external;$("rdPort").value=s.port||1234;$("rdFeed").value=s.feed||"rf";
  $("rdIf").value=s.ifHz||9005000;$("rdInv").checked=!!s.invert;$("rdOffHz").value=s.offsetHz||0;$("rdPpm").value=s.ppm||0;$("rdGain").value=(s.gain||0)/10;
  if(window.sdrWizSet)sdrWizSet(s.model||"unknown");accUI.fill(k.acc);
  $("rdDirect").value=String(s.direct||0);$("rdRate").value=String(s.rate||2048000);$("rdSpan").value=String(s.span||100000);
  $("rdSwSpan").value=String(k.sweepSpan||50000);$("rdSwStep").value=String(k.sweepStep||1000);
  const hl=k.hamlib||{};$("hlMode").value=hl.mode||"local";$("hlNum").value=String(hl.model||0);$("hlPort").value=hl.port||"";$("hlBaud").value=String(hl.baud||0);
  $("hlPtt").value=hl.ptt||"";$("hlPttPort").value=hl.pttPort||"";$("hlDir").value=hl.dir||"";$("hlHost").value=hl.host||"127.0.0.1";$("hlTcp").value=String(hl.tcpPort||4532);formUpd()}
// formVis: pola Ustawienia → Radio wg radia wybranego w formularzu (także przed zapisem – odświeżenie konfiguracji z serwera ich nie chowa)
function formVis(){const id=$("rdModel").value;document.querySelectorAll("#sp-radio [data-radio]").forEach(e=>show(e,e.dataset.radio.split(",").includes(id)))}
function capsSel(){const id=$("rdModel").value;const l=(window.RADIO&&RADIO.list)||[];return (l.find(x=>x.id===id)||{scope:""})}
function formUpd(){const id=$("rdModel").value,sc=capsSel().scope;const sel=$("rdScope");
  const bo=sel.querySelector('option[value="builtin"]');bo.hidden=!sc;{const ao=sel.querySelector('option[value="acc"]');ao.hidden=!accUI.ok(id);if(ao.hidden&&sel.value==="acc")sel.value="builtin"}
  if(!sc&&sel.value==="builtin")sel.value="none";
  formVis();
  const v=sel.value;show($("rdSdr"),v==="sdr");show($("rdAcc"),v==="acc");show($("rdSweep"),v==="sweep");show($("rdIfRow"),$("rdFeed").value==="if");
  const d=D();$("rdScopeInfo").textContent=v==="builtin"?(id==="ic7300mk2"?d.scMk2:capsSel().proto==="civ"?d.scIc:d.scFt):v==="sdr"?d.scSdr:v==="acc"?d.scAcc:v==="sweep"?d.scSw:(id==="ftdx101d"?d.scDx+" ":id==="hamlib"?d.scHl+" ":id==="ftdx10"||id==="ftdx3000"?d.scY2+" ":"")+d.scNone;
  hlUpd(id==="hamlib");
  const cur=window.RADIO&&RADIO.caps&&RADIO.caps.id===id?RADIO.caps:null;
  let io=d.ioNone;if(capsSel().ifHz){io=(cur&&cur.ifOut?d.ioIF+cur.ifOut+". ":"")+(cur&&cur.rfOut?d.ioRF+cur.rfOut+".":"");if(!cur)io=d.scDx} // 2.2.4: wg danych modelu (ifHz z Caps), nie wg nazwy
  $("rdIoInfo").textContent=io;
  const ul=$("rdNotes");ul.innerHTML="";(cur&&cur.notes||[]).forEach(t=>{const li=document.createElement("li");li.textContent=t;ul.appendChild(li)})}
// ---- 2.2.1 (E8): profil „Inne radio (Hamlib)” – tylko gdy wybrany; przy radiach natywnych nic nie jest odpytywane ----
let hlModels=null,hlTimer=0;
function hlUpd(on){if(!on){clearTimeout(hlTimer);hlTimer=0;return}
  const loc=$("hlMode").value==="local";show($("hlLocalBox"),loc);show($("hlExtBox"),!loc);hlPttUpd();if(loc&&!hlTimer)hlStatus()}
async function hlStatus(){hlTimer=0;let s;try{s=await (await fetch("/api/hamlib/status")).json()}catch(e){return}
  const d=D(),busy=!!s.busy;$("hlBin").textContent=s.bin?d.hlBinOk+s.path:(s.win?d.hlBinNo:d.hlBinNoOs);show($("hlDl"),!s.bin&&s.win&&!busy);
  show($("hlProg"),busy);if(busy){const pc=s.total>0?Math.round(100*s.done/s.total):0;$("hlProgI").style.width=pc+"%";$("hlProgT").textContent=d.hlDling+" "+(s.what||"")+" "+pc+"%"}
  if(s.err&&!busy)$("hlBin").textContent=d.hlDlErr+s.err;
  if(s.bin&&!hlModels)hlLoad();else if(!s.bin)hlFill();
  if(busy&&$("rdModel").value==="hamlib")hlTimer=setTimeout(hlStatus,1000)}
async function hlLoad(){try{const r=await (await fetch("/api/hamlib/list")).json();if(r.models)hlModels=r.models}catch(e){}hlFill()}
function hlFill(){const s=$("hlList"),q=$("hlFind").value.trim().toLowerCase(),cur=+$("hlNum").value||0,d=D();s.innerHTML="";
  const add=(v,t)=>{const o=document.createElement("option");o.value=String(v);o.textContent=t;s.appendChild(o)};
  if(!hlModels){add(cur,cur?"#"+cur:d.hlNoList);return}
  add(0,d.hlPick);let n=0;for(const m of hlModels){const t=m.mfg+" "+m.model+" (#"+m.n+")";if((q&&!t.toLowerCase().includes(q))&&m.n!==cur)continue;if(++n>400)break;add(m.n,t)}
  s.value=String(cur);if(s.value!==String(cur))s.value="0"}
// PTT przez RTS/DTR: pole portu i podpowiedź tylko po wyborze linii
function hlPttUpd(){const l=!!$("hlPtt").value;show($("hlPttPort"),l);show($("hlPttHint"),l)}
$("hlPtt").addEventListener("change",hlPttUpd);
$("hlMode").addEventListener("change",()=>hlUpd(true));$("hlFind").addEventListener("input",hlFill);
$("hlList").addEventListener("change",()=>{if(+$("hlList").value)$("hlNum").value=$("hlList").value});$("hlNum").addEventListener("change",hlFill);
$("hlDl").onclick=async()=>{show($("hlDl"),false);try{const r=await (await fetch("/api/hamlib/download",{method:"POST"})).json();if(r.err)showToast(D().hlDlErr+r.err,true)}catch(e){}hlStatus()};
["rdModel","rdScope","rdFeed"].forEach(i=>$(i).addEventListener("change",()=>{if(i==="rdModel"&&capsSel().ifHz&&$("rdFeed").value==="rf"){$("rdFeed").value="if";$("rdIf").value=capsSel().ifHz}
  if(i==="rdModel"&&capsSel().civ)$("rdCiv").value=capsSel().civ.toString(16).toUpperCase(); // 2.2.2: domyślny adres CI-V modelu (94h/B6h/98h)
  if(i==="rdModel"&&capsSel().scope&&$("rdScope").value==="none")$("rdScope").value="builtin"; // 2.0.0 (t536): po przejściu z 101D na FT-710/IC-7300 widmo z radia, nie „brak”
  formUpd()}));
$("rdSave").onclick=()=>{const civ=parseInt($("rdCiv").value,16);if(!(civ>=2&&civ<=0xDF)){showToast(D().rdBadCiv,true);return}
  const num=(i,d)=>{const v=parseInt($(i).value,10);return isNaN(v)?d:v};
  const radio={model:$("rdModel").value,civAddr:civ,scope:$("rdScope").value,vcTuneSet:$("rdVct").checked,vcTuneMain:$("rdVctMain").checked,vcTuneSub:$("rdVctSub").checked,
    sdr:{external:$("rdExt").checked,host:$("rdHost").value.trim(),port:num("rdPort",1234),feed:$("rdFeed").value,ifHz:num("rdIf",9005000),invert:$("rdInv").checked,offsetHz:num("rdOffHz",0),ppm:num("rdPpm",0),
      gain:Math.round((parseFloat($("rdGain").value)||0)*10),model:($("rdSdrModel")&&$("rdSdrModel").value)||"unknown",direct:num("rdDirect",0),rate:num("rdRate",2048000),span:num("rdSpan",100000)},
    acc:accUI.get(),sweepSpan:num("rdSwSpan",50000),sweepStep:num("rdSwStep",1000),
    hamlib:{mode:$("hlMode").value,model:num("hlNum",0),port:$("hlPort").value.trim(),baud:num("hlBaud",0),ptt:$("hlPtt").value,pttPort:$("hlPttPort").value.trim(),host:$("hlHost").value.trim(),tcpPort:num("hlTcp",4532),dir:$("hlDir").value.trim()}};
  if(radio.model==="hamlib"&&radio.hamlib.mode==="local"&&!(radio.hamlib.model>0)){showToast(D().hlBadModel,true);return}
  if(radio.scope==="sweep"&&!confirm(D().rdSwConfirm))return;
  formFor="";send({cmd:"radioCfg",radio});$("rdInfo").textContent=D().rdSaved+$("rdModel").selectedOptions[0].textContent};
const onMsg0=window.onMsg;
window.onMsg=m=>{onMsg0&&onMsg0(m);if(m.type==="config"&&m.config&&m.config.radio)applyRadio(m.config.radio);
  if(m.type==="ports"){accUI.setPorts(m.ports);const dl=$("hlPorts");dl.innerHTML="";(m.ports||[]).forEach(p=>{const o=document.createElement("option");o.value=p.name;o.label=p.desc||"";dl.appendChild(o)})}};
(window.langHooks=window.langHooks||[]).push(()=>{if(window.RADIO){formUpd();if($("rdModel").value==="hamlib")hlFill()}});
})();
