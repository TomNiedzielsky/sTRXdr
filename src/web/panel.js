"use strict";
// SPDX-License-Identifier: GPL-3.0-only
// sTRXdr v0.3 — panel: sterowanie radiem (udokumentowane CAT), mierniki, audio + DSP, nadawanie (PTT przytrzymaniem),
// keyer głosowy, log zawodów, filtry klastra, zdalny dostęp, diagnostyka osi FIX.

// ---------------- Teksty ----------------
Object.assign(T.pl,{phoneF:"Fonia",title:"panel SDR",width:"Filtr",power:"Moc",mem:"Pamięć",sources:"Źródła",modeF:"Emisja",bandF:"Pasmo",all:"Wszystkie",allF:"wszystko",
 needed:"tylko nowe (nie w logu)",age:"Wiek",aStart:"▶ Start odbioru",mute:"Wycisz",vol:"Głośność",rnnD:"RNNoise (sieć neuronowa)",mix:"Siła / mieszanie",passes:"Przejścia",vadGate:"Bramka VAD",vadAuto:"Bramka VAD – AUTO",vadTalk:"mowa",vadSens:"Czułość mowy",vadSensT:"50 % = jak dotąd. W prawo: łapie słabsze głosy, ale częściej przepuszcza szum. W lewo: tylko wyraźna mowa.",vadAutoLv:"AUTO – najgłębiej (dB)",vadAutoD:"najmniejsze wyciszenie, które usuwa szum",
 snrD:"spektralny (Wiener)",strength:"Siła",bpD:"pasmowy 48 dB/okt",lowcut:"Dół (Hz)",highcut:"Góra (Hz)",nbD:"wygaszanie impulsów",thr:"Próg",anfD:"auto-notch (LMS)",notchD:"ręczny",
 maxgain:"Maks. wzmocnienie",ingain:"Wzmocnienie wejścia",ingainT:"Głośność sygnału przed filtrami. Działa zawsze, także przy wyłączonym AGC; gdy AGC jest włączone, samo wyrównuje głośność, więc zmianę słabo słychać.",eqD:"korektor 10 pasm (±12 dB)",recRx:"Nagraj odbiór",
 vcNote:"VC-Tune w radiu to preselektor RF przed odbiornikiem — programowo na audio się go nie zastąpi. Te filtry działają na audio z kodeka USB radia.",
 mic:"Mikrofon",micLvl:"Poziom",micGain:"Wzmocnienie",txComp:"Kompresor TX (programowy)",pttHold:"PTT — przytrzymaj",kRep:"Powtarzaj F1 co",kStop:"STOP ■",
 txHint:"Nadawanie: tylko trzymając PTT (przycisk, klawisz lub pedał). Puszczenie, utrata fokusu okna, zerwanie połączenia lub limit czasu = natychmiast TX0. Gruszka (PTT na mikrofonie) działa jak zawsze — z mikrofonu radia.",
 exS:"Nr S",exR:"Nr R",logIt:"Zapisz QSO (Enter)",clear:"Wyczyść (Esc)",adif:"Eksport ADIF",dbgB:"Diagnostyka osi",
 tAudio:"Audio",tTx:"Nadawanie",tKeys:"PTT i skróty",tCl:"Klaster",tRem:"Telefon / Internet",tDiag:"Diagnostyka osi",
 catHint:"Port „Enhanced COM Port” z pary CP210x. Program używa wyłącznie udokumentowanych poleceń CAT radia (lista w INSTRUKCJI). DTR zawsze wyłączone.",
 rxIn:"Wejście odbioru (z radia)",rxOut:"Wyjście (głośnik / słuchawki PC)",aAuto:"Uruchamiaj odbiór audio przy starcie programu",aMuteTx:"Wycisz odbiór podczas nadawania",aRefresh:"↻ Wykryj urządzenia",apply:"Zastosuj",
 audHint:"Wejście: „Mikrofon (USB Audio CODEC)” = odbiór z radia (poziom: menu USB OUT LEVEL). Program sam podpowiada kodek radia.",
 txEn:"Zezwól na nadawanie z programu",txMax:"Limit jednego nadawania (s)",txSwr:"Ochrona SWR: przerwij nadawanie, gdy SWR >",txSwrH:"1,5–9,9, domyślnie 4,0 (odczyt miernika przybliżony)",txMic:"Mikrofon PC",txOut:"Wyjście do radia (modulacja)",micTest:"🎙 Test mikrofonu",txBand:"Pasmo audio TX (Hz)",
 txHelp:"Wymagane w radiu: RADIO SETTING → MODE SSB → MOD SOURCE = AUTO (fabrycznie). Wtedy nadawanie z programu (CAT TX) bierze dźwięk z USB, a PTT gruszki – z mikrofonu radia. Pierwszy test zawsze na sztucznym obciążeniu, małą mocą.",
 pttKey:"Klawisz PTT",assign:"Naciśnij, aby przypisać…",default:"Spacja",pttInInput:"PTT działa także podczas pisania w polach (tylko klawisze niedrukowalne, np. F12, pedał)",
 keysHint:"Przypisać można klawisz, boczny przycisk myszy albo pedał USB (pedały działają jako klawisz, przycisk myszy albo gamepad). PTT działa tylko przy trzymaniu; puszczenie lub utrata fokusu okna = TX0.",
 addNode:"Dodaj węzeł (host:port)",clHint:"Włączone źródła są łączone: ten sam znak na tej samej częstotliwości = jeden spot z listą źródeł. Program wysyła spot tylko po kliknięciu „Spot” przy logu i potwierdzeniu.",
 remEn:"Zezwól na dostęp z telefonu / Internetu",setPin:"Ustaw PIN",remTx:"Zezwól na nadawanie z telefonu",remTxD:"(osobna zgoda)",remU8:"Oszczędny dźwięk dla zdalnych klientów (domyślnie μ-law 8 kHz, 64 kb/s; telefon może wybrać ADPCM 32 kb/s)",
 remLan:"Także w sieci lokalnej (Wi-Fi), port",logoutAll:"Wyloguj wszystkie telefony",
 remHint:"Przez Internet: Tailscale na komputerze i telefonie, potem w konsoli Windows: tailscale serve --bg 8712 — telefon otwiera https://NAZWA-KOMPUTERA.TWOJA-SIEC.ts.net/ (szczegóły w README). Bez otwierania portów w routerze.",
 spotMode:"Kliknięcie spotu ustawia też emisję",axisOff:"Korekta osi – wszystkie tryby (Hz)",fixAuto:"Automatyczna kalibracja osi w trybie FIX (porównanie z CENTER)",fixCorr:"Korekta FIX dla bieżącego spanu (Hz)",
 fixHint:"Jak skalibrować: ustaw w radiu tryb widma CENTER i dany span, poczekaj 3 s, przełącz na FIX (ten sam span). Program porówna oba widma i zapisze przesunięcie (pokaże komunikat). Korekta jest pamiętana osobno dla każdego spanu. Surowe wartości poniżej — prześlij je, jeśli oś się nie zgadza.",
 fixDone:"Oś FIX skalibrowana: {hz} Hz (span {span})",fixFail:"Kalibracja FIX: za słaba zgodność widm – zostawiam bez zmian, ustaw ręcznie w Diagnostyce",
 assignT:"Naciśnij klawisz, przycisk myszy lub pedał…",assignD:"Esc = anuluj. Lewy przycisk myszy jest zablokowany.",shortcuts:"Skróty klawiszowe",
 txOffState:"Nadawanie z programu WYŁĄCZONE — włącz w ⚙ Ustawienia → Nadawanie.",txReady:"Gotowe do nadawania — trzymaj PTT.",txOn:"NADAJE",txNoCat:"Brak radia (CAT) — nadawanie niemożliwe.",
 txNoOut:"Wybierz wyjście do radia (USB Audio CODEC) w Ustawienia → Nadawanie.",txInhibit:"Radio zgłasza TX INHIBIT.",txHiSwr:"Radio zgłasza wysoki SWR!",
 cfTxT:"Włączyć nadawanie z programu?",cfTxD:"Przed pierwszym użyciem: sztuczne obciążenie albo dopasowana antena, mała moc, w radiu MOD SOURCE = AUTO. PTT działa tylko przy trzymaniu; limit {s} s; utrata fokusu/połączenia = TX0.",
 cfRemT:"Zezwolić na nadawanie z telefonu?",cfRemD:"Telefon (po PIN-ie) będzie mógł kluczować nadajnik trzymając PTT. Zerwanie połączenia = TX0 w < 1 s.",yes:"Rozumiem, włącz",no:"Anuluj",
 local_only:"Tylko z komputera:",ptt_err:"PTT:",tx_confirm:"Wymagane potwierdzenie",tx_swr_err:"Nadawanie przerwane: SWR > {l} – sprawdź antenę",hl_split_err:"Hamlib: radio nie przyjęło przesunięcia – ustaw je w radiu (SPLIT). Bez tego nadasz na częstotliwości wyjściowej przemiennika.",hl_tone_err:"Hamlib: radio nie przyjęło tonu CTCSS – ustaw ton w radiu.",hl_ptt_err:"Hamlib: radio odrzuciło nadawanie (PTT, kod {l}) – sprawdź PTT w Ustawienia → Radio (CAT / RTS / DTR)",pin_ok:"PIN ustawiony – telefony muszą zalogować się ponownie.",pin_err:"PIN:",remote_ok:"Ustawienia zdalne zapisane.",
 rec_on:"Nagrywam odbiór:",scope_cursor:"Tryb CURSOR nieobsługiwany – ustaw FIX lub CENTER. Przełączono radio na CENTER.",logClear:"Wyczyść log",logDelT:"Usunąć QSO?",logDelD:"Usunąć z logu QSO z {c}?",logClrT:"Wyczyścić cały log?",logClrD:"Usunąć wszystkie QSO ({n})? Przed wyczyszczeniem kopia ADIF zostanie zapisana na Pulpicie.",log_cleared:"Log wyczyszczony. Kopia ADIF:",rec_off:"Nagranie zapisane:",rec_err:"Nagrywanie:",log_err:"Log:",keyer_empty:"Brak nagrania keyera F",auth_lost:"Sesja wygasła",
 hostLost:"Audio przejęło inne okno sTRXdr.",dupe:"DUPE — już w logu na tym paśmie:",dupL:"Duplikaty",dupDay:"ten sam dzień (UTC)",dupAll:"cały log",dupSegT:"Zakres sprawdzania duplikatów: ten sam dzień UTC (akcje dyplomowe – stacja zrobiona poprzedniego dnia nie jest DUPE) albo cały log.",dupeDay:"DUPE — dziś (UTC) już w logu na tym paśmie i emisji:",dupEarlier:"wcześniej w logu: {n} QSO, ostatnie {d} UTC",newOne:"nowy na tym paśmie",qsos:"QSO w logu",logged:"Zapisano QSO:",
 aOff:"audio wył.",aOn:"odbiór",aErr:"błąd audio",aSusp:"kliknij, aby włączyć dźwięk",kRec:"nagraj (klik = nagrywanie / koniec, maks. 30 s)",kDel:"usuń",kPlay:"nadaj komunikat",
 rawNote:"jedn. radia 0–255 (skala nieskalibrowana)",rxLoop:"Wyjście odbioru to to samo urządzenie co wyjście do radia – dźwięk odbioru trafiałby z powrotem do radia (pętla, zniekształcona modulacja). Wybierz inne wyjście odbioru (głośniki/słuchawki).",rxLoopMoved:"Wyjście odbioru było tym samym urządzeniem co wyjście do radia (pętla) – przełączyłem odbiór na inne wyjście. Sprawdź Ustawienia → Audio.",phones:"Połączeni:",lanAddr:"Adresy w sieci lokalnej:",tsHow:"Tailscale: tailscale serve --bg 8712 → https://<komputer>.<sieć>.ts.net/",
 none:"(brak)",auto:"(auto)",sysDef:"Domyślne urządzenie systemu",noMic:"— bez mikrofonu PC —",help:"Pomoc"});
Object.assign(T.en,{phoneF:"Phone",title:"SDR panel",width:"Filter",power:"Power",mem:"Memory",sources:"Sources",modeF:"Mode",bandF:"Band",all:"All",allF:"all",
 needed:"needed only (not in log)",age:"Age",aStart:"▶ Start RX audio",mute:"Mute",vol:"Volume",rnnD:"RNNoise (neural network)",mix:"Strength / mix",passes:"Passes",vadGate:"VAD gate",vadAuto:"VAD gate – AUTO",vadTalk:"voice",vadSens:"Speech sensitivity",vadSensT:"50 % = as before. Right: catches weaker voices but lets noise through more often. Left: clear speech only.",vadAutoLv:"AUTO – deepest (dB)",vadAutoD:"the smallest attenuation that removes the noise",
 snrD:"spectral (Wiener)",strength:"Strength",bpD:"bandpass 48 dB/oct",lowcut:"Low (Hz)",highcut:"High (Hz)",nbD:"impulse blanker",thr:"Threshold",anfD:"auto-notch (LMS)",notchD:"manual",
 maxgain:"Max gain",ingain:"Input gain",ingainT:"Signal level before the filters. Always active, also with AGC off; with AGC on the loudness is levelled automatically, so the change is hardly audible.",eqD:"10-band EQ (±12 dB)",recRx:"Record RX",
 vcNote:"VC-Tune in the radio is an RF preselector ahead of the receiver — it cannot be replaced by audio processing. These filters work on the radio's USB codec audio.",
 mic:"Microphone",micLvl:"Level",micGain:"Gain",txComp:"TX compressor (software)",pttHold:"PTT — hold",kRep:"Repeat F1 every",kStop:"STOP ■",
 txHint:"Transmit only while holding PTT (button, key or pedal). Release, window focus loss, connection loss or time limit = immediate TX0. The hand mic PTT works as always — from the radio's mic.",
 exS:"Sent #",exR:"Rcvd #",logIt:"Log QSO (Enter)",clear:"Clear (Esc)",adif:"Export ADIF",dbgB:"Axis diagnostics",
 tAudio:"Audio",tTx:"Transmit",tKeys:"PTT & shortcuts",tCl:"Cluster",tRem:"Phone / Internet",tDiag:"Axis diagnostics",
 catHint:"Use the “Enhanced COM Port” of the CP210x pair. Only documented radio CAT commands are used (list in the MANUAL). DTR is always off.",
 rxIn:"RX input (from radio)",rxOut:"Output (PC speaker / headphones)",aAuto:"Start RX audio when the program starts",aMuteTx:"Mute RX while transmitting",aRefresh:"↻ Detect devices",apply:"Apply",
 audHint:"Input: “Microphone (USB Audio CODEC)” = radio receive audio (level: menu USB OUT LEVEL). The radio codec is suggested automatically.",
 txEn:"Allow transmitting from the program",txMax:"Max single transmission (s)",txSwr:"SWR protection: stop transmitting when SWR >",txSwrH:"1.5–9.9, default 4.0 (meter reading is approximate)",txMic:"PC microphone",txOut:"Output to radio (modulation)",micTest:"🎙 Mic test",txBand:"TX audio band (Hz)",
 txHelp:"Radio requirement: RADIO SETTING → MODE SSB → MOD SOURCE = AUTO (factory default). Then program TX (CAT TX) takes audio from USB, while the hand-mic PTT uses the radio mic. First test always into a dummy load at low power.",
 pttKey:"PTT key",assign:"Press to assign…",default:"Space",pttInInput:"PTT also works while typing in fields (non-printing keys only, e.g. F12, pedal)",
 keysHint:"You can assign a key, a side mouse button or a USB foot pedal (pedals act as a key, mouse button or gamepad). PTT works only while held; release or window focus loss = TX0.",
 addNode:"Add node (host:port)",clHint:"Enabled sources are merged: same call on the same frequency = one spot with a list of sources. A spot is sent only when you click “Spot” next to the log and confirm.",
 remEn:"Allow access from phone / Internet",setPin:"Set PIN",remTx:"Allow transmitting from the phone",remTxD:"(separate permission)",remU8:"Low-bandwidth audio for remote clients (default μ-law 8 kHz, 64 kb/s; the phone can switch to ADPCM 32 kb/s)",
 remLan:"Also on the local network (Wi-Fi), port",logoutAll:"Log out all phones",
 remHint:"Over the Internet: Tailscale on the PC and phone, then in a Windows console: tailscale serve --bg 8712 — the phone opens https://PC-NAME.YOUR-TAILNET.ts.net/ (see README). No router port forwarding.",
 spotMode:"Clicking a spot also sets the mode",axisOff:"Axis correction – all modes (Hz)",fixAuto:"Automatic FIX-mode axis calibration (compared with CENTER)",fixCorr:"FIX correction for the current span (Hz)",
 fixHint:"How to calibrate: set the radio scope to CENTER with the span you use, wait 3 s, switch to FIX (same span). The program compares both spectra and stores the offset (with a message). Stored per span. Raw values below — send them if the axis is off.",
 fixDone:"FIX axis calibrated: {hz} Hz (span {span})",fixFail:"FIX calibration: spectra do not match well enough – unchanged, set it manually in Diagnostics",
 assignT:"Press a key, mouse button or pedal…",assignD:"Esc = cancel. The left mouse button is blocked.",shortcuts:"Keyboard shortcuts",
 txOffState:"Program TX is OFF — enable in ⚙ Settings → Transmit.",txReady:"Ready — hold PTT to transmit.",txOn:"ON AIR",txNoCat:"No radio (CAT) — cannot transmit.",
 txNoOut:"Select the output to the radio (USB Audio CODEC) in Settings → Transmit.",txInhibit:"Radio reports TX INHIBIT.",txHiSwr:"Radio reports high SWR!",
 cfTxT:"Enable transmitting from the program?",cfTxD:"Before first use: dummy load or a matched antenna, low power, MOD SOURCE = AUTO in the radio. PTT only while held; limit {s} s; focus/connection loss = TX0.",
 cfRemT:"Allow transmitting from the phone?",cfRemD:"The phone (after PIN) will be able to key the transmitter while holding PTT. Connection loss = TX0 in < 1 s.",yes:"I understand, enable",no:"Cancel",
 local_only:"PC only:",ptt_err:"PTT:",tx_confirm:"Confirmation required",tx_swr_err:"Transmission stopped: SWR > {l} – check the antenna",hl_split_err:"Hamlib: the radio did not accept the repeater shift – set it on the radio (SPLIT). Without it you will transmit on the repeater output frequency.",hl_tone_err:"Hamlib: the radio did not accept the CTCSS tone – set the tone on the radio.",hl_ptt_err:"Hamlib: the radio refused to transmit (PTT, code {l}) – check PTT in Settings → Radio (CAT / RTS / DTR)",pin_ok:"PIN set – phones must log in again.",pin_err:"PIN:",remote_ok:"Remote settings saved.",
 rec_on:"Recording RX:",scope_cursor:"CURSOR mode not supported – set FIX or CENTER. Radio switched to CENTER.",logClear:"Clear log",logDelT:"Delete QSO?",logDelD:"Delete the QSO with {c} from the log?",logClrT:"Clear the whole log?",logClrD:"Delete all QSOs ({n})? An ADIF backup will be saved to the Desktop first.",log_cleared:"Log cleared. ADIF backup:",rec_off:"Recording saved:",rec_err:"Recording:",log_err:"Log:",keyer_empty:"No keyer recording F",auth_lost:"Session expired",
 hostLost:"Audio was taken over by another sTRXdr window.",dupe:"DUPE — already logged on this band:",dupL:"Dupes",dupDay:"same day (UTC)",dupAll:"whole log",dupSegT:"Dupe check range: same UTC day (award activities – a station worked on an earlier day is not a DUPE) or the whole log.",dupeDay:"DUPE — already logged today (UTC) on this band and mode:",dupEarlier:"earlier in log: {n} QSO(s), last {d} UTC",newOne:"new on this band",qsos:"QSOs in log",logged:"QSO logged:",
 aOff:"audio off",aOn:"RX",aErr:"audio error",aSusp:"click to enable sound",kRec:"record (click = start/stop, max 30 s)",kDel:"delete",kPlay:"transmit message",
 rawNote:"radio units 0–255 (uncalibrated)",rxLoop:"The RX output is the same device as the output to the radio – RX audio would go back into the radio (loop, distorted modulation). Pick another RX output (speakers/headphones).",rxLoopMoved:"The RX output was the same device as the output to the radio (loop) – RX moved to another output. Check Settings → Audio.",phones:"Connected:",lanAddr:"Local network addresses:",tsHow:"Tailscale: tailscale serve --bg 8712 → https://<pc>.<tailnet>.ts.net/",
 none:"(none)",auto:"(auto)",sysDef:"System default device",noMic:"— no PC microphone —",help:"Help"});

// ---------------- Domyślne ustawienia v0.3 ----------------
const PD={aVol:70,aMute:false,aIn:"",aOut:"",aAuto:true,aMuteTx:true,txMic:"",txOut:"",micGain:0,digLvl:100,digAuto:false,digAlcMax:50,txHP:120,txLP:2900,txComp:false,
  pttKey:{t:"key",code:"Space",name:"Space"},pttInInput:false,kRepS:6,side:"dx",setTab:"cat",dbg:false,
  dsp:{dsMix:100,rnn:true,rnnMix:85,rnnPasses:1,rnnVad:0,rnnVadAuto:false,rnnVadLv:3,rnnSens:50,rnnHang:300,rnnLA:30,snr:false,snrStr:50,bp:true,lo:200,hi:2900,nb:false,nbThr:6,anf:false,notch:false,notchF:1000,notchQ:8,agc:true,agcSpeed:"med",agcMax:24,inGainDb:0,boostDb:0,eq:false,eqG:[0,0,0,0,0,0,0,0,0,0],haas:false,haasMs:12,xo:false,xoHz:600,phInv:false}};
for(const k in PD)if(P[k]===undefined)P[k]=JSON.parse(JSON.stringify(PD[k]));
for(const k in PD.dsp)if(P.dsp[k]===undefined)P.dsp[k]=PD.dsp[k];
if(P.setTab==="tr")P.setTab="aud"; // 2.2.0: tłumacz ma własne okno (nie zakładkę Ustawień)
if(P.setTab==="disp")P.setTab="look"; // 3.0.5: „Wyświetlanie” jest teraz częścią zakładki „Wygląd”
let myId="", lastPTT=null, rig=null;
const lx=k=>L()[k]||T.pl[k]||k;

// ---------------- Zakładki ----------------
function tabs(id,key,prefix,cb){const el=$(id);const upd=()=>{el.querySelectorAll("button").forEach(b=>b.classList.toggle("on",b.dataset.v===P[key]));
  document.querySelectorAll(`[id^="${prefix}"]`).forEach(p=>p.classList.toggle("on",p.id===prefix+P[key]))};
  el.addEventListener("click",e=>{const b=e.target.closest("button");if(!b)return;const next=b.dataset.v;
    if(id==="sideTabs"&&!allowLeaveModule(P[key],next))return;
    P[key]=next;save();upd();cb&&cb(P[key])});upd();return upd}
function allowLeaveModule(from,to){
  if(from===to)return true;
  const act=serverCfg&&serverCfg.modes&&serverCfg.modes.active||"";
  if(!act)return true;
  const tab={cw:"cw",ft8:"ft8",ft4:"ft4",sstv:"sstv",psk31:"psk31",rtty:"rtty",js8:"js8",fm:"fm",winlink:"winlink"}[act];
  if(tab&&tab===from){
    if(!confirm(lx("leaveMod")))return false;
    send({cmd:"modeExit"});
  }
  return true;
}
// 3.1.0 (decyzja Tomka 18.12): bez zakładki SWEEP w prawym panelu – sweep tylko z Ustawienia → Radio (przyciski nad widmem)
if(P.side==="sweep")P.side="dx";
tabs("sideTabs","side","pane-",v=>{if(v==="log")loadLog()});
tabs("setTabs","setTab","sp-",v=>{if(v==="aud"||v==="tx")refreshDevices(true)});

// ---------------- Radio: emisja, filtr, moc, RIT, pamięci ----------------
let SSBW=["(def)",300,400,600,850,1100,1200,1500,1650,1800,1950,2100,2250,2400,2450,2500,2600,2700,2800,2900,3000,3200,3500,4000];
let CWW=["(def)",50,100,150,200,250,300,350,400,450,500,600,800,1200,1400,1700,2000,2400,3000,3200,3500,4000];
// SH: CAT OM 2306-C s. 20, Tabela 3 – SSB 00–23, CW/DATA-L/DATA-U/PSK 00–21; AM/FM stałe.
function widthTable(md){if("12".includes(md))return SSBW;if("378CE69".includes(md))return CWW;return null}
let widthMd="";
function fillWidth(md){const s=$("widthSel"),t=widthTable(md);if(widthMd===md)return;widthMd=md;s.innerHTML="";
  if(!t){s.disabled=true;const o=document.createElement("option");o.textContent=md==="4"||md==="A"?"16 kHz":md==="B"||md==="F"?"9 kHz":"6/9 kHz";s.appendChild(o);return}
  s.disabled=false;t.forEach((w,i)=>{const o=document.createElement("option");o.value=i;o.textContent=typeof w==="number"?(w>=1000?(w/1000)+" kHz":w+" Hz"):lx("wDef");s.appendChild(o)})}
let widthSent=0;$("widthSel").onchange=e=>{widthSent=Date.now();send({cmd:"width",n:+e.target.value})};
// odczyt SH z radia (gałka WIDTH): lista i opis Hz z tej samej wartości; pomijane tylko tuż po wyborze w programie (lista po wyborze zostaje w fokusie, więc sam fokus nie może blokować)
function syncWidth(rig,md){if(!(rig.width>=0))return;const sel=$("widthSel");if(document.activeElement===sel&&Date.now()-widthSent<2500)return;
  sel.value=rig.width;const t=widthTable(md);$("widthHz").textContent=t&&typeof t[rig.width]==="number"?t[rig.width]+" Hz":(rig.width===0?lx("wDef"):"")}
function fmtIS(hz){hz=Math.round((+hz||0)/20)*20;hz=Math.max(-1200,Math.min(1200,hz));const s=hz<0?"-":"+";return "IS00"+s+String(Math.abs(hz)).padStart(4,"0")+";"}
// 3.0.1: IF SHIFT jak WIDTH – odczyt IS z radia (gałka) pomijany tylko ~2,5 s po własnej zmianie w polu (fokus zostaje po wpisaniu)
let isSent=0;if($("ifShift")){$("ifShift").addEventListener("input",()=>{isSent=Date.now()});$("ifShift").addEventListener("change",e=>{isSent=Date.now();const v=+e.target.value||0;e.target.value=v;if(typeof catSet==="function")catSet(fmtIS(v))})}
function syncIS(rig){const el=$("ifShift");if(!el||rig.ifShift==null)return;if(document.activeElement===el&&Date.now()-isSent<2500)return;el.value=rig.ifShift}
$("modeSeg").addEventListener("click",e=>{const b=e.target.closest("button");if(!b)return;if(!canTune()){showToast(L().cat_needed,true);return}
  let v=b.dataset.v; if(v==="3"&&rig&&rig.md==="3")v="7"; else if(v==="C"&&rig&&rig.md==="C")v="8"; else if(v==="9"&&rig&&rig.md==="9")v="6"; // drugi klik: CW-L / DATA-L / RTTY-L
  send({cmd:"mode",value:v})});
let pwrT=0;$("pwr").oninput=e=>{$("pwrV").textContent=e.target.value+" W";clearTimeout(pwrT);pwrT=setTimeout(()=>send({cmd:"power",n:+e.target.value}),250)};
{const s=$("memSel");for(let i=1;i<=99;i++){const o=document.createElement("option");o.value=i;o.textContent="M"+String(i).padStart(2,"0");s.appendChild(o)}}
$("memGo").onclick=()=>{if(!canTune()){showToast(L().cat_needed,true);return}send({cmd:"mem",n:+$("memSel").value})};
$("lcd").addEventListener("wheel",e=>{if(!canTune())return;e.preventDefault();const st=(+P.step||100)*(e.shiftKey?10:e.ctrlKey?100:1);tuneTo(stepFrom(st,(e.deltaY||e.deltaX)<0?1:-1))},{passive:false}); // Shift: Chrome podaje ruch kółka w deltaX

// ---------------- Mierniki ----------------
const METERS=[["sm","S"],["po","PO"],["swr","SWR"],["alc","ALC"],["comp","COMP"]];
const MSCALE={po:["0","100 W"],swr:["1","3+"],alc:["0","MAX"],comp:["0","30 dB"]};
$("meters").innerHTML=METERS.slice(1).map(([k,n])=>`<div class="mtr" id="mt-${k}"><span class="lbl">${n}</span><div class="mbar"><i></i><u></u></div><small class="mv mono">—</small></div>`).join("");
const mPeak={};
// 1.0/2.0.1: wartość liczbowa za paskiem = maksimum trzymane 1 s; przeliczenie przybliżone (skala miernika radia 0–255)
function swrFromRaw(r){const P=[[0,1],[48,1.5],[80,2],[128,3],[255,9.9]];for(let i=1;i<P.length;i++)if(r<=P[i][0]){const a=P[i-1],b=P[i];return a[1]+(r-a[0])*(b[1]-a[1])/(b[0]-a[0])}return 9.9}
const MFMT={"mt-po":r=>Math.round(r/255*100)+" W","mt-swr":r=>swrFromRaw(r).toFixed(1),"mt-alc":r=>Math.round(r/255*100)+"%","mt-comp":r=>Math.round(r/255*30)+" dB"};
$("txMeters").innerHTML=METERS.slice(1).map(([k,n])=>`<div class="mtr big" id="tm-${k}"><span class="lbl">${n}</span><div class="mbar"><i></i></div><b class="mono">—</b></div>`).join("");
function setMeter(id,v,tx){const el=$(id);if(!el)return;const i=el.querySelector("i"),b=el.querySelector("b");
  if(v==null||v<0){i.style.width="0";if(b)b.textContent="—";const mv0=el.querySelector(".mv");if(mv0)mv0.textContent="—";return}
  i.style.width=Math.min(100,v/255*100)+"%";if(b)b.textContent=String(v);el.classList.toggle("act",!!tx);
  const u=el.querySelector("u");if(u){const now=Date.now(),pk=mPeak[id]||{v:0,t:0};if(v>=pk.v||now-pk.t>1000){pk.v=v;pk.t=now}mPeak[id]=pk;u.style.left=Math.min(100,pk.v/255*100)+"%";const mv=el.querySelector(".mv");if(mv&&MFMT[id])mv.textContent=MFMT[id](pk.v)}}
function sText(v){if(v==null||v<0)return "—";return String(v)}

// ---------------- Stan z serwera ----------------
window.onStatus=s=>{
  renderSrcChips();
  rig=s.rig||{}; const tx=rig.tx>0;
  {const ht=!!host.tx,nw=Date.now();if(ht!==window.__hostTx||(s.audio&&s.audio.hostTx!==ht&&nw-(window.__hostTxAt||0)>3000)){window.__hostTx=ht;window.__hostTxAt=nw;send({cmd:"hostTx",on:ht})}} // 2.0.0: telefon wie, czy PC ma wyjście do radia
  const md=rig.md||""; if(md)fillWidth(md);
  $("modeSeg").querySelectorAll("button").forEach(b=>{const v=b.dataset.v;b.classList.toggle("on",v===md||(v==="3"&&md==="7")||(v==="C"&&md==="8")||(v==="9"&&md==="6"));b.disabled=!canTune()});
  syncWidth(rig,md)
  syncIS(rig)
  if(rig.power>0&&document.activeElement!==$("pwr")&&Date.now()-pwrSent>1500){$("pwr").value=rig.power;$("pwrV").textContent=rig.power+" W"}
  setMeter("mt-po",rig.po,tx);setMeter("mt-swr",rig.swr,tx);setMeter("mt-alc",rig.alc,tx);setMeter("mt-comp",rig.comp,tx);
  for(const k of ["po","swr","alc","comp"])setMeter("tm-"+k,rig[k],tx);
  // telefon / zdalni
  const r=s.remote||{}; const rc=$("remChip"); rc.textContent="📱 "+(r.remoteN||0); rc.className="chip "+(r.enabled?(r.remoteN?"ok":"wait"):"");
  rc.title=(r.clients||[]).map(c=>`${c.local?"PC":"📱"} ${c.name||c.id} ${c.ip||""}${c.host?" ("+lx("hostAud")+")":""}${c.audio?" 🔊":""}`).join("\n");
  // audio: wysyłka 16 kHz tylko gdy ktoś słucha albo nagrywamy
  const modeA=serverCfg&&serverCfg.modes&&serverCfg.modes.active||"";
  const need=true; // 16 kHz do serwera zawsze (lokalnie): czarna skrzynka 60 s, telefon, nagrywanie, dekodery CW/FT8
  const raw=!!modeA&&!(modeA==="cw"&&P.cwRaw===false); // 2.0.0: CW może dekodować po filtrach AUDIO (opcja; domyślnie jak dotąd – przed)
  if(host.dsp.raw16!==raw)host.setDSP({raw16:raw});
  host.setSend16(!!need);
  $("recBtn").classList.toggle("on",!!(s.audio&&s.audio.rec)); $("recInfo").textContent=s.audio&&s.audio.rec?`⏺ ${s.audio.recSec} s  ${s.audio.recFile||""}`:"";
  if(s.source!==lastAudioSrc){lastAudioSrc=s.source;(async()=>{if(P.aAuto||host.rx)await startRx();await applyTxAudio({force:true})})()}
  else if(P.aAuto&&!(host.rx&&host.rx.ctx&&host.rx.ctx.state==="running")&&!window.__audRetry&&audRetryOk()){window.__audRetry=1;setTimeout(()=>{window.__audRetry=0;if(P.aAuto&&!(host.rx&&host.rx.ctx&&host.rx.ctx.state==="running")){if(host.rx&&host.rx.ctx&&host.rx.ctx.state==="suspended")host.resume();else startRx()}},800)}
  renderKeyer(s.keyer||[]); if(s.logVer!==logVer){logVer=s.logVer;loadLog()}
  applyPTTState(s.ptt); renderTxState(); renderAudChip(); renderDiag(s); renderRemoteInfo(s);
};
let pwrSent=0; $("pwr").addEventListener("change",()=>pwrSent=Date.now());
window.onMsg=m=>{
  switch(m.type){
    case "hello":myId=m.id;break;
    case "ptt":applyPTTState(m.ptt);break;
    case "keyerPlay":host.keyerPlay(m.n,send);break;
    case "keyerStop":host.stopKeyer();break;
    case "hostLost":showToast(lx("hostLost"),true);host.stopRX();host.stopTX();break;
    case "logAdded":showToast(lx("logged")+" "+m.qso.call);loadLog();break;
    case "logChanged":loadLog();break;
  }
};
window.onBin=(t,buf)=>{if(t===0x4d)host.remoteMic(buf)};
window.onConfig=c=>{fillServerCfg(c);applyTxAudio()};
window.onWsOpen=()=>{send({cmd:"hello",role:"pc",host:!MODV,audio:false,name:MODV?"PC "+MODV:"PC",maxFps:MODV&&MODV!=="spec"?1:0});}; // 3.1.0: okno modułu (modwin.js) nie przejmuje audio
window.onWsClose=()=>{pttRelease("ws")};

// ---------------- Audio (host) ----------------
const host=new S710Host({send,sendBin,toast:(t,e)=>showToast(t,e),onState:()=>renderAudChip(),
  onMeters:m=>{aMeters=m},onMic:m=>{micM=m},onKeyer:(n,d)=>{keyerPlaying=n;renderKeyer()},onKeyerEnd:n=>{keyerPlaying=0;renderKeyer();scheduleRepeat(n)}});
let aMeters=null,micM=null,lastAudioSrc=null,devs={inputs:[],outputs:[]};
// 2.0.0: ponawianie startu odbioru najwyżej 3× na minutę (wcześniej co 0,8 s w kółko – razem z przebudową list audio)
let audRetries=[];function audRetryOk(){const n=Date.now();audRetries=audRetries.filter(t=>n-t<60000);if(audRetries.length>=3)return false;audRetries.push(n);return true}
function dspParams(){const d=P.dsp;return {rnn:d.rnn,rnnMix:d.rnnMix/100,rnnPasses:+d.rnnPasses,rnnVad:d.rnnVad/100,rnnVadAuto:!!d.rnnVadAuto,rnnVadLv:+(d.rnnVadLv??3),rnnSens:(d.rnnSens??50)/100,rnnHang:+(d.rnnHang??300),rnnLA:+(d.rnnLA??30),snr:d.snr,snrStr:d.snrStr/100,bp:d.bp,lo:+d.lo,hi:+d.hi,nb:d.nb,nbThr:+d.nbThr,
  anf:d.anf,notch:d.notch,notchF:+d.notchF,notchQ:+d.notchQ,agc:d.agc,agcSpeed:d.agcSpeed,agcMax:+d.agcMax,inGain:Math.pow(10,(+d.inGainDb||0)/20),boost:Math.pow(10,(+d.boostDb||0)/20),eq:d.eq,eqG:d.eqG.map(Number),
  haas:!!d.haas,haasMs:+d.haasMs,xo:!!d.xo,xoHz:+d.xoHz,phInv:!!d.phInv,
  vol:P.aVol/100,mute:!!P.aMute,muteOnTx:!!P.aMuteTx,dsMix:(d.dsMix??100)/100}}
function pickDev(list,want){return S710A.pickDev(list||[],want||"")}
try{window.__boot=(+localStorage.getItem("sTRXdr-boot")||0)+1;localStorage.setItem("sTRXdr-boot",window.__boot)}catch(e){window.__boot="ERR"}
let noCodecAt=0;
async function startRx(){if(MODV)return; // 3.1.0: okno modułu bez audio
  const silent=!status||S710A.isSimSource(status.source); // replay / brak statusu – bez wejścia z kodeka (cisza)
  if(!silent&&!devs.inputs.some(d=>d.deviceId))await refreshDevices(true); // bez zgody na mikrofon id/etykiety są puste – najpierw zgoda, potem wybór
  const inDev=silent?"":pickDev(devs.inputs,P.aIn);
  // t582: toast „nie znaleziono kodeka” najwyżej raz na 10 min (wcześniej seria przy każdym ponowieniu startu)
  if(!silent&&!inDev&&devs.inputs.some(d=>d.deviceId)&&Date.now()-noCodecAt>600000){noCodecAt=Date.now();showToast(lx("noCodec"),true)}
  let outDev=P.aOut;
  {const r=S710A.rxOutSafe(devs.outputs,P.aOut,host.tx?host.tx.outDev:P.txOut);if(r.warn){outDev=r.dev;showToast(lx(r.warn==="loop"?"rxLoop":"rxLoopMoved"),true)}}
  await host.startRX({silent,inDev,outDev,dsp:dspParams()});
}
// po zmianie listy kart: odbiór sam przechodzi na kartę radia włączonego później; odbioru zatrzymanego ręcznie nie rusza
async function rxFollow(){await host._rxq; // trwający start mógł wybrać kartę ze starej listy
  if(S710A.rxStale(host.rx,pickDev(devs.inputs,P.aIn))||(!host.rx&&P.aAuto&&host.state.rx==="error"))await startRx()}
async function refreshDevices(ask){try{devs=await S710A.listDevices(ask)}catch(e){devs={inputs:[],outputs:[]}}remapDevIds();fillDevSelects()}
// t567–t570: Chrome na Windows potrafi zmienić deviceId (np. po zgodzie na mikrofon / devicechange). Zapamiętujemy etykietę i groupId
// wybranego urządzenia (P.<klucz>Dev) i gdy zapisane id zniknie z listy, odnajdujemy to samo urządzenie po etykiecie – wybór nie wraca do „(brak)”.
const DEVLIST={aIn:"inputs",txMic:"inputs",aOut:"outputs",txOut:"outputs"};
function devMeta(key,id){const d=(devs[DEVLIST[key]]||[]).find(x=>x.deviceId===id&&id);return d?{label:d.label||"",groupId:d.groupId||""}:null}
function rememberDev(key){const m=devMeta(key,P[key]);if(m&&m.label)P[key+"Dev"]=m}
function normDevLabel(l){return String(l||"").toLowerCase().replace(/^(default|communications|domyślne|domyslne|komunikacja)\s*[—–-]\s*/,"").replace(/\s*\(([0-9a-f]{4}):?([0-9a-f]{4})\)\s*$/,"").replace(/\s+/g," ").trim()}
function remapDevIds(){let ch=false;
  for(const key of Object.keys(DEVLIST)){const want=P[key];if(!want||want==="none")continue;const list=devs[DEVLIST[key]]||[];
    if(list.some(d=>d.deviceId===want)){const m=devMeta(key,want);if(m&&m.label&&(!P[key+"Dev"]||P[key+"Dev"].label!==m.label)){P[key+"Dev"]=m;ch=true}continue}
    const meta=P[key+"Dev"];if(!meta||!meta.label)continue;
    // t575: etykieta w Chrome potrafi się zmienić (dopisek „(0d8c:0012)”, przedrostek „Domyślne —”), więc porównujemy etykiety znormalizowane;
    // gdy i to nie pomoże – urządzenie o tym samym groupId (jednoznaczne, bez default/communications).
    const nl=normDevLabel(meta.label);
    let c=list.filter(d=>d.deviceId&&nl&&normDevLabel(d.label)===nl);
    if(!c.length&&meta.groupId){const g=list.filter(d=>d.deviceId&&d.deviceId!=="default"&&d.deviceId!=="communications"&&d.groupId===meta.groupId);if(g.length===1)c=g}
    const alias=d=>d.deviceId==="default"||d.deviceId==="communications";
    const wasAlias=want==="default"||want==="communications";
    const hit=wasAlias?(c.find(d=>d.deviceId===want)||c[0]):(c.find(d=>!alias(d))||c.find(d=>meta.groupId&&d.groupId===meta.groupId)||c[0]);
    if(hit){P[key]=hit.deviceId;P[key+"Dev"]={label:hit.label||"",groupId:hit.groupId||""};ch=true}}
  if(ch)save()}
// 2.0.0 (t536): lista przebudowywana tylko, gdy realnie się zmieniła (inaczej rozwinięta lista zamykała się i wybór „przeskakiwał”);
// wybór użytkownika jest od razu zapisywany (devSelChange), więc żadne odświeżenie go nie kasuje.
function fillSel(id,list,val,extra){const s=$(id);if(!s)return;
  const sig=JSON.stringify([(extra||[]).map(e=>e.join("|")),list.map(d=>d.deviceId+"|"+d.label)]);
  if(s.dataset.sig!==sig){s.innerHTML="";for(const [v,t] of extra||[]){const o=document.createElement("option");o.value=v;o.textContent=t;s.appendChild(o)}
    for(const d of list){const o=document.createElement("option");o.value=d.deviceId;o.textContent=(d.label||d.deviceId.slice(0,8))+(S710A.isRadioCodec(d.label)?"  ★ radio":"");o.title=o.textContent;s.appendChild(o)}
    s.dataset.sig=sig}
  else if(document.activeElement===s)return;
  s.value=val||"";if(s.value!==(val||""))s.value=extra&&extra.length?extra[0][0]:"";s.title=s.selectedOptions[0]?s.selectedOptions[0].textContent:""}
// t575: zapisany wybór, którego nie ma teraz na liście (urządzenie odłączone / zmienione id i etykieta), nie może pokazywać „(brak)”:
// dokładamy pozycję z zapamiętaną etykietą, żeby było widać, co wybrano.
function withSaved(key,list){const want=P[key];if(!want||want==="none"||(list||[]).some(d=>d.deviceId===want))return list;
  const meta=P[key+"Dev"];return (list||[]).concat([{deviceId:want,label:(meta&&meta.label)||want.slice(0,8),groupId:(meta&&meta.groupId)||""}])}
function fillDevSelects(){
  fillSel("aIn",withSaved("aIn",devs.inputs),pickDev(withSaved("aIn",devs.inputs),P.aIn),[["",lx("auto")]]);
  fillSel("aOut",withSaved("aOut",devs.outputs),P.aOut,[["",lx("sysDef")]]);
  const mics=devs.inputs.filter(d=>!S710A.isRadioCodec(d.label));
  fillSel("txMic",withSaved("txMic",devs.inputs),P.txMic||(mics[0]&&mics[0].deviceId)||"",[["none",lx("noMic")]]);
  for(const id of ["txOut","aTxOut"])fillSel(id,withSaved("txOut",devs.outputs),pickDev(withSaved("txOut",devs.outputs),P.txOut),[["",lx("none")]]);
  txOutWarn();
  const mic=devs.inputs.find(d=>d.deviceId===(P.txMic||(mics[0]&&mics[0].deviceId)));$("micName").textContent=mic?mic.label:"—";
  if(typeof wlAudioFill==="function")wlAudioFill(); // Winlink: lista kart (web/wlcard.js)
}
const DEVKEY={aIn:"aIn",aOut:"aOut",txMic:"txMic",txOut:"txOut",aTxOut:"txOut"};
// 2.2.0 (t607): kontrola „Wyjście do radia” – znak ! przy polu (Audio i Nadawanie), blokada FT8/PSK przy złej karcie.
const txOutChk=()=>S710A.txOutCheck({inputs:devs.inputs,outputs:devs.outputs,aIn:P.aIn,txOut:P.txOut});
function txOutWarn(){const c=txOutChk();for(const id of ["txOutW","aTxOutW"]){const e=$(id);if(e){e.classList.toggle("bad",!c.ok);e.dataset.tip=lx(c.ok?"txOutTip":"txOutBadTip")}}}
const TXDATA=o=>o&&(o.cmd==="ft8Call"||o.cmd==="ft8CQ"||o.cmd==="pskTx"||o.cmd==="rttyTx"||(o.cmd==="ft8Tx"&&o.text)||(o.cmd==="ft8Cfg"&&o.ft8&&o.ft8.AutoTX===true));
window.txDataGuard=o=>{if(!TXDATA(o)||P.txOutAny)return true;const c=txOutChk();if(c.ok)return true;
  const lab=id=>{const d=(devs.outputs||[]).find(x=>x.deviceId===id);return d?d.label:"—"};
  if(confirm(lx("txOutBad").replace("{a}",lab(P.txOut)).replace("{b}",lab(c.want)))){P.txOut=c.want;rememberDev("txOut");save();fillDevSelects();applyTxAudio({force:true});return true}
  showToast(lx("txOutBlocked"),true);return false};
// Kopiuj do schowka (Tailscale, folder ustawień)
async function copyText(t){try{await navigator.clipboard.writeText(t)}catch(e){const a=document.createElement("textarea");a.value=t;document.body.appendChild(a);a.select();document.execCommand("copy");a.remove()}}
function devSelChange(e){const el=e.target;el.title=el.selectedOptions[0]?el.selectedOptions[0].textContent:"";P[DEVKEY[el.id]]=el.value;rememberDev(DEVKEY[el.id]);save();
  if(DEVKEY[el.id]==="txOut")fillDevSelects();else txOutWarn();
  if(el.id==="aOut"&&host.rx&&host.rx.sink)host.rx.sink.set(el.value||"") // web/sinkout.js: Chrome i Firefox
  if(DEVKEY[el.id]==="txOut"||el.id==="txMic")applyTxAudio({force:true})}
for(const id of ["aIn","aOut","txMic","txOut","aTxOut"])$(id).addEventListener("change",e=>{devSelChange(e);audioDiag("wybor "+id)});
$("aRefresh").onclick=()=>refreshDevices(true);
async function applyAudio(){if(MODV)return;if($("aIn")){P.aIn=$("aIn").value;P.aOut=$("aOut").value;rememberDev("aIn");rememberDev("aOut");P.aAuto=$("aAuto").checked;P.aMuteTx=$("aMuteTx").checked;save()}
  try{host.resume&&host.resume()}catch(e){}
  await startRx();
  try{await applyTxAudio({force:true})}catch(e){}}
$("aApply").onclick=()=>applyAudio();
if($("audEnable"))$("audEnable").onclick=()=>applyAudio();
$("aStart").onclick=()=>{if(host.rx&&host.rx.ctx.state==="suspended")host.resume();else if(host.rx)host.stopRX().then(renderAudChip);else startRx()};
document.addEventListener("pointerdown",()=>host.resume(),true);
function renderAudChip(){const c=$("audChip"),st=host.state;
  const t=st.rx==="on"?lx("aOn")+(host.rnn&&P.dsp.rnn?" · NR AI":""):st.rx==="suspended"?lx("aSusp"):st.rx==="error"?lx("aErr"):lx("aOff");
  c.textContent="🔊 "+t;c.className="chip "+(st.rx==="on"?"ok":st.rx==="error"?"err":st.rx==="suspended"?"wait":"");c.title=st.err||"";
  $("aState").textContent=t;$("aStart").textContent=host.rx?(st.rx==="suspended"?"▶":lx("aStop")):lx("aStart")}
// DSP – kontrolki
function bindDsp(){
  document.querySelectorAll("[data-k]").forEach(el=>{const k=el.dataset.k;
    if(el.type==="checkbox")el.checked=!!P.dsp[k];else el.value=P.dsp[k];
    el.addEventListener("input",()=>{P.dsp[k]=el.type==="checkbox"?el.checked:+el.value;save();host.setDSP(dspParams());dspLabels();syncDock()})});
  document.querySelectorAll("[data-seg]").forEach(el=>{const k=el.dataset.seg;const upd=()=>el.querySelectorAll("button").forEach(b=>b.classList.toggle("on",String(P.dsp[k])===b.dataset.v));
    el.addEventListener("click",e=>{const b=e.target.closest("button");if(!b)return;P.dsp[k]=b.dataset.v;save();upd();host.setDSP(dspParams())});upd()});
  $("bpPresets").addEventListener("click",e=>{const b=e.target.closest("button");if(!b)return;const [lo,hi]=b.dataset.v.split("-").map(Number);P.dsp.lo=lo;P.dsp.hi=hi;P.dsp.bp=true;save();
    document.querySelectorAll('[data-k="lo"],[data-k="hi"],[data-k="bp"]').forEach(x=>{if(x.type==="checkbox")x.checked=true;else x.value=P.dsp[x.dataset.k]});host.setDSP(dspParams());dspLabels()});
  const EQF=["100","200","400","600","800","1k","1.5k","2k","2.5k","3k"];
  $("eq").innerHTML=EQF.map((f,i)=>`<label><input type="range" min="-12" max="12" step="1" value="${P.dsp.eqG[i]}" data-eq="${i}" orient="vertical"><span>${f}</span></label>`).join("");
  $("eq").addEventListener("input",e=>{const i=e.target.dataset.eq;if(i==null)return;P.dsp.eqG[+i]=+e.target.value;P.dsp.eq=true;document.querySelector('[data-k="eq"]').checked=true;save();host.setDSP(dspParams())});
  $("eqFlat").onclick=()=>{P.dsp.eqG=P.dsp.eqG.map(()=>0);$("eq").querySelectorAll("input").forEach(x=>x.value=0);save();host.setDSP(dspParams())};
  $("aVol").value=P.aVol;$("dVol").value=P.aVol;
  for(const id of ["aVol","dVol"])$(id).oninput=e=>{P.aVol=+e.target.value;$("aVol").value=P.aVol;$("dVol").value=P.aVol;save();host.setDSP(dspParams());dspLabels()};
  const mute=()=>{P.aMute=!P.aMute;save();host.setDSP(dspParams());syncDock()};$("aMute").onclick=mute;$("dMute").onclick=mute;
  for(const [id,k] of [["dRnn","rnn"],["dAnf","anf"],["dNb","nb"]])$(id).onclick=()=>toggleDsp(k);
  dspLabels();syncDock();
}
function toggleDsp(k){P.dsp[k]=!P.dsp[k];save();const el=document.querySelector(`[data-k="${k}"]`);if(el)el.checked=P.dsp[k];host.setDSP(dspParams());syncDock();renderAudChip()}
function dspLabels(){document.querySelectorAll("[data-v]").forEach(b=>{if(b.tagName==="B"&&P.dsp[b.dataset.v]!=null)b.textContent=P.dsp[b.dataset.v]+({dsMix:" %",lo:" Hz",hi:" Hz",notchF:" Hz",rnnMix:" %",rnnVad:" %",rnnSens:" %",rnnHang:" ms",rnnLA:" ms",snrStr:" %",agcMax:" dB",inGainDb:" dB",boostDb:" dB",haasMs:" ms",xoHz:" Hz"}[b.dataset.v]||"")});$("aVolV").textContent=P.aVol+"%"}
// 3.1.0: bramka VAD AUTO – suwak nieaktywny, przy nim to, co bramka robi teraz: „mowa 0 dB” (otwarta) albo „AUTO −12 dB” (wycisza przerwę)
function vadAutoTxt(ga,gs){return ga==null?"AUTO …":gs?lx("vadTalk")+" 0 dB":"AUTO "+(ga>0?"−":"")+ga+" dB"}
function vadAutoShow(ga,gs){const on=!!P.dsp.rnnVadAuto,sl=document.querySelector('[data-k="rnnVad"]'),b=document.querySelector('b[data-v="rnnVad"]');if(!sl||!b)return;
  const was=sl.disabled;sl.disabled=on;b.parentNode.classList.toggle("vadA",on);if(on)b.textContent=vadAutoTxt(ga,gs);else if(was)dspLabels()}
function syncDock(){$("dRnn").classList.toggle("on",!!P.dsp.rnn);$("dAnf").classList.toggle("on",!!P.dsp.anf);$("dNb").classList.toggle("on",!!P.dsp.nb);
  $("dMute").classList.toggle("on",!!P.aMute);$("aMute").classList.toggle("on",!!P.aMute);$("dMute").textContent=P.aMute?"🔇":"🔊"}
bindDsp();
// mierniki audio + widmo audio (pętla 20 Hz)
const asc=$("aScope"),actx=asc.getContext("2d");let aSpec=null;
setInterval(()=>{
  if(aMeters){const m=aMeters;const w=v=>Math.max(0,Math.min(100,(v+60)/60*100))+"%";$("amIn").style.width=w(m.pk);$("amOut").style.width=w(m.out+6);
    $("amNr").textContent=(P.dsp.rnn||P.dsp.snr||P.dsp.anf)?(m.nr>0?"-":"")+Math.abs(m.nr).toFixed(1)+" dB":"—";$("amAgc").textContent=P.dsp.agc?(m.agc>=0?"+":"")+m.agc.toFixed(0)+" dB":"—";
    $("amVad").style.width=Math.round((m.vad||0)*100)+"%";vadAutoShow(m.ga,m.gs);if(m.sp)aSpec=m.sp;}
  if(micM){const w=Math.max(0,Math.min(100,(micM.pk+60)/60*100));$("micLvl").style.width=w+"%";$("micTestLvl").style.width=w+"%";$("micDb").textContent=micM.pk.toFixed(0)+" dBFS";
    $("micLvl").classList.toggle("clip",micM.pk>-3)}
  drawAScope();
},50);
function drawAScope(){
  if(P.side!=="audio"&&!asc.closest("#modBoard"))return; // 3.1.0: AUDIO na tablicy zakładek (modboard.js)
  const dpr=devicePixelRatio||1,W=asc.clientWidth,H=asc.clientHeight;if(!W)return;
  if(asc.width!==W*dpr){asc.width=W*dpr;asc.height=H*dpr}
  actx.setTransform(dpr,0,0,dpr,0,0);actx.clearRect(0,0,W,H);actx.fillStyle="rgba(0,0,0,.25)";actx.fillRect(0,0,W,H);
  const x=f=>f/4000*W;
  if(P.dsp.bp){actx.fillStyle="rgba(120,200,255,.10)";actx.fillRect(x(P.dsp.lo),0,x(P.dsp.hi)-x(P.dsp.lo),H)}
  actx.strokeStyle="rgba(255,255,255,.08)";actx.fillStyle=CS.axis||"#999";actx.font="9px Consolas,monospace";
  for(let f=500;f<4000;f+=500){actx.beginPath();actx.moveTo(x(f)+.5,0);actx.lineTo(x(f)+.5,H);actx.stroke();if(f%1000===0)actx.fillText(f/1000+"k",x(f)+2,H-2)}
  if(aSpec){const bw=4000/aSpec.length, pw=Math.max(1,x(bw)-1); // mikro-słupki (23 Hz/słupek), kolor wg poziomu
    for(let k=1;k<aSpec.length;k++){const v=aSpec[k]/255, yy=H-v*H, h=v*H;const seg=Math.max(2,Math.round(H/40));
      for(let yb=H;yb>yy;yb-=seg){const lv=(H-yb)/H;actx.fillStyle=lv>.8?"#ff5a3c":lv>.6?"#ffb23f":"#7dffa0";actx.globalAlpha=.85;actx.fillRect(x(k*bw)-pw/2,yb-seg+1,pw,seg-1)}}
    actx.globalAlpha=1}
  if(P.dsp.bp){actx.strokeStyle="rgba(120,200,255,.8)";actx.beginPath();actx.moveTo(x(P.dsp.lo)+.5,0);actx.lineTo(x(P.dsp.lo)+.5,H);actx.moveTo(x(P.dsp.hi)+.5,0);actx.lineTo(x(P.dsp.hi)+.5,H);actx.stroke()}
  if(P.dsp.notch){actx.strokeStyle=CS.red||"#f44";actx.beginPath();actx.moveTo(x(P.dsp.notchF)+.5,0);actx.lineTo(x(P.dsp.notchF)+.5,H);actx.stroke()}
}
let aDrag=null;
function aHzOf(e){const W=asc.clientWidth||1,x=typeof evX==="function"?evX(e,asc):(e.offsetX||0);return Math.round(x/W*4000/10)*10}
asc.addEventListener("mousedown",e=>{if(!P.dsp.bp)return;const W=asc.clientWidth,x=typeof evX==="function"?evX(e,asc):(e.offsetX||0),xl=P.dsp.lo/4000*W,xh=P.dsp.hi/4000*W;
  if(Math.abs(x-xl)<8)aDrag="lo";else if(Math.abs(x-xh)<8)aDrag="hi";else aDrag=null;asc._drag=false});
asc.addEventListener("mousemove",e=>{const W=asc.clientWidth,x=typeof evX==="function"?evX(e,asc):(e.offsetX||0);if(!aDrag){const xl=P.dsp.lo/4000*W,xh=P.dsp.hi/4000*W;asc.style.cursor=P.dsp.bp&&(Math.abs(x-xl)<8||Math.abs(x-xh)<8)?"ew-resize":"crosshair";return}
  if(!(e.buttons&1)){aDrag=null;return}asc._drag=true;let f=Math.round(x/W*4000/10)*10;
  if(aDrag==="lo")P.dsp.lo=Math.max(50,Math.min(P.dsp.hi-200,f));else P.dsp.hi=Math.min(4500,Math.max(P.dsp.lo+200,f));
  document.querySelectorAll('[data-k="lo"],[data-k="hi"]').forEach(el=>el.value=P.dsp[el.dataset.k]);host.setDSP(dspParams());dspLabels();save()});
window.addEventListener("mouseup",()=>{aDrag=null});
asc.addEventListener("click",e=>{if(asc._drag){asc._drag=false;return}const f=Math.max(100,Math.min(3500,aHzOf(e)));P.dsp.notchF=f;P.dsp.notch=true;save();
  document.querySelectorAll('[data-k="notchF"],[data-k="notch"]').forEach(x=>{if(x.type==="checkbox")x.checked=true;else x.value=P.dsp.notchF});host.setDSP(dspParams());dspLabels()});
const ascTip=()=>{asc.dataset.tip=lx("ascTip")};ascTip();langHooks.push(ascTip);
$("recBtn").onclick=()=>send({cmd:status&&status.audio&&status.audio.rec?"recStop":"recStart"});

// ---------------- Nadawanie (PTT) ----------------
let pttHeld=null, beatT=0;
function txAllowedReason(){
  const cfg=serverCfg||{};
  if(!cfg.tx||!cfg.tx.enabled)return lx("txOffState");
  if(!rig||!rig.connected)return lx("txNoCat");
  if(status&&!S710A.isSimSource(status.source)&&rig.src==="cat"&&!host.tx)return lx("txNoOut");
  return "";
}
// 1.1.1: jedna ścieżka startu toru TX (kodek USB, worklet) – ta sama przy starcie i przy Zastosuj.
// Wcześniej: albo tor wcale nie startował (puste etykiety urządzeń przed zgodą), albo startował przed statusem „radio” na głośnik PC i już nie był przebudowywany – PTT kluczowało radio, ale bez dźwięku.
let ensuring=false,txAskTried=false;
async function applyTxAudio(opts){if(MODV)return;
  opts=opts||{};
  const cfg=serverCfg||{};
  if(!cfg.tx||!cfg.tx.enabled){if(host.tx)await host.stopTX();return}
  if(ensuring)return;ensuring=true;
  try{
    const planOf=()=>S710A.txAudioPlan({enabled:true,source:status&&status.source,outputs:devs.outputs,savedOut:P.txOut||S710A.radioOut(devs.inputs,devs.outputs,P.aIn),runningOut:host.tx?host.tx.outDev:undefined,force:!!opts.force});
    let plan=planOf();
    if(plan.action==="wait")return;
    if(plan.action==="needDevices"||!(devs.outputs||[]).some(d=>d.label||d.deviceId)){
      await refreshDevices(false);plan=planOf();
    }
    if(plan.action==="needDevices"&&!txAskTried){txAskTried=true;await refreshDevices(true);plan=planOf()}
    if(plan.action==="needDevices"||plan.action==="wait")return;
    if(plan.action==="keep"){await host.resume();return}
    const outDev=plan.outDev||"";
    if(outDev&&!P.txOut){P.txOut=outDev;rememberDev("txOut");save()} // t582: tylko gdy użytkownik nic nie wybrał – ręczny wybór nigdy nie jest nadpisywany
    const mics=devs.inputs.filter(d=>!S710A.isRadioCodec(d.label));
    const micDev=P.txMic||(mics[0]&&mics[0].deviceId)||"";
    await host.startTX({outDev,micDev,micGain:P.micGain,digLvl:P.digLvl,txHP:P.txHP,txLP:P.txLP,txComp:P.txComp});
    host.txSilent=!!(status&&S710A.isSimSource(status.source));if(host.txSilent&&host.tx)host.tx.out.gain.value=0;
  }catch(e){showToast("TX audio: "+(e.message||e),true)}
  finally{ensuring=false}
}
const ensureTx=(opts)=>applyTxAudio(opts);
function pttPress(src){
  if(MODV||pttHeld)return; // 3.1.0: okno modułu nie nadaje const why=txAllowedReason(); if(why){showToast(why,true);return}
  host.resume();
  pttHeld=src; send({cmd:"ptt",on:true}); clearInterval(beatT); beatT=setInterval(()=>send({cmd:"beat"}),150);
  cancelRepeat(); renderPttBtns();
}
function pttRelease(src){
  if(!pttHeld)return; pttHeld=null; clearInterval(beatT); send({cmd:"ptt",on:false}); renderPttBtns();
}
function applyPTTState(p){
  if(!p)return; const was=lastPTT&&lastPTT.on; lastPTT=p; host.applyPTT(p,myId);
  if(was&&!p.on&&p.reason&&!/puszczony|koniec/.test(p.reason))showToast("TX0: "+p.reason,/watchdog|limit|błąd|rozłącz/.test(p.reason));
  if(!p.on&&pttHeld&&p.reason&&!/puszczony/.test(p.reason)){pttHeld=null;clearInterval(beatT);} // serwer wyłączył (limit/watchdog)
  renderPttBtns();renderOnAir();
}
function renderPttBtns(){const on=lastPTT&&lastPTT.on&&lastPTT.owner===myId;for(const id of ["pttBtn","pttDock"]){$(id).classList.toggle("on",!!on);$(id).classList.toggle("held",!!pttHeld)}}
let onairT=0;
function renderOnAir(){const p=lastPTT,el=$("onair");const on=p&&p.on;el.classList.toggle("on",!!on);document.body.classList.toggle("txon",!!on);
  $("tx").classList.toggle("on",!!on);
  clearInterval(onairT);if(on){const f=()=>{const s=Math.floor((Date.now()-p.since)/1000),m=p.maxSec||180;$("onairT").textContent=`${Math.floor(s/60)}:${String(s%60).padStart(2,"0")} / ${Math.floor(m/60)}:${String(m%60).padStart(2,"0")}`;
    $("onairW").textContent=p.kind==="remote"?"📱 "+(P.lang==="pl"?"telefon":"phone"):p.kind==="keyer"?"KEYER":"PC"};f();onairT=setInterval(f,250)}}
function renderTxState(){const el=$("txState"),why=txAllowedReason();let t,c;
  if(lastPTT&&lastPTT.on){t=lx("txOn");c="on"}else if(why){t=why;c="off"}else{t=lx("txReady");c="ok"}
  if(rig&&rig.inhibit)t+=" "+lx("txInhibit");if(rig&&rig.hiSwr){t+=" "+lx("txHiSwr");c="on"}
  el.textContent=t;el.className="txstate "+c;
  applyTxAudio();
}
for(const id of ["pttBtn","pttDock"]){const b=$(id);
  b.addEventListener("pointerdown",e=>{if(e.button!==0)return;e.preventDefault();b.setPointerCapture(e.pointerId);pttPress("btn")});
  for(const ev of ["pointerup","pointercancel","lostpointercapture"])b.addEventListener(ev,()=>{if(pttHeld==="btn")pttRelease("btn")});
  b.addEventListener("contextmenu",e=>e.preventDefault())}
// bezpieczeństwo: utrata fokusu / ukrycie okna / zamknięcie = puść PTT
window.addEventListener("blur",()=>pttRelease("blur"));
document.addEventListener("visibilitychange",()=>{if(document.hidden)pttRelease("hidden")});
window.addEventListener("pagehide",()=>{pttRelease("close");host.stopRX();host.stopTX()});
window.addEventListener("beforeunload",()=>{if(pttHeld){send({cmd:"ptt",on:false})}});

// ---------------- Klawisz PTT (dowolny: klawisz / mysz / gamepad-pedał) ----------------
function keyName(k){if(!k)return "—";if(k.t!=="mouse"&&k.t!=="pad"&&(k.code==="Space"||k.name==="Space"||k.name===" "))return lx("spaceK");if(k.t==="mouse")return (P.lang==="pl"?"Mysz ":"Mouse ")+["L","M","R","4","5"][k.button]||k.button;if(k.t==="pad")return `Pad ${k.index}:${k.button}`;return k.name||k.code}
function showKey(){const n=keyName(P.pttKey);$("pttKeyCur").textContent=n;$("pttKeyName").textContent=n;$("pttDockKey").textContent=n}
showKey();
let assigning=false;
$("pttAssign").onclick=()=>{assigning=true;$("assignOv").classList.add("on");padBase=padSnapshot()};
$("pttKeyDef").onclick=()=>{P.pttKey={t:"key",code:"Space",name:"Space"};save();showKey()};
$("pttInInput").checked=!!P.pttInInput;$("pttInInput").onchange=e=>{P.pttInInput=e.target.checked;save()};
function endAssign(k){assigning=false;$("assignOv").classList.remove("on");if(k){P.pttKey=k;save();showKey();showToast(lx("pttKey")+": "+keyName(k))}}
const isTyping=()=>{const a=document.activeElement;return a&&(a.tagName==="INPUT"&&!["checkbox","range","button","radio"].includes(a.type)||a.tagName==="TEXTAREA"||a.tagName==="SELECT"||a.isContentEditable)};
const printable=e=>e.key&&e.key.length===1;
window.addEventListener("keydown",e=>{
  if(assigning){e.preventDefault();e.stopPropagation();if(e.code==="Escape")return endAssign(null);
    return endAssign({t:"key",code:e.code,name:e.code==="Space"?"Space":(e.key&&e.key.length===1?e.key.toUpperCase():e.code)})}
  const k=P.pttKey;
  if(k&&k.t==="key"&&e.code===k.code){
    if(isTyping()&&(printable(e)||!P.pttInInput)){return}
    e.preventDefault();if(!e.repeat)pttPress("key");return}
  if(e.code==="Escape"){host.stopKeyer();send({cmd:"keyerStop"});cancelRepeat();window.vfoDigKey&&vfoDigKey(e)}
  if(isTyping())return;
  if(/^F[1-4]$/.test(e.key)&&!e.ctrlKey&&!e.altKey){e.preventDefault();keyerPlay(+e.key.slice(1));return}
  if(e.ctrlKey||e.altKey||e.metaKey)return;
  if(window.vfoDigKey&&vfoDigKey(e))return; // wybrana cyfra VFO
  switch(e.key){
    case "ArrowLeft":case "ArrowRight":{e.preventDefault();if(!canTune())return;const st=(+P.step||100)*(e.shiftKey?10:1);tuneTo(stepFrom(st,e.key==="ArrowRight"?1:-1));break}
    case "ArrowUp":case "ArrowDown":{e.preventDefault();const steps=[...document.querySelectorAll("#stepSeg button")].map(b=>b.dataset.v);let i=steps.indexOf(String(P.step));i=Math.max(0,Math.min(steps.length-1,i+(e.key==="ArrowUp"?1:-1)));P.step=steps[i];save();document.querySelectorAll("#stepSeg button").forEach(b=>b.classList.toggle("on",b.dataset.v===P.step));break}
    case "m":case "M":$("dMute").click();break;
    case "n":case "N":toggleDsp("rnn");break;
    case "a":case "A":toggleDsp("anf");break;
    case "b":case "B":toggleDsp("nb");break;
    case "r":case "R":$("recBtn").click();break;
    case "l":case "L":e.preventDefault();$("lgCall").focus();break;
    case "p":case "P":$("peakSeg").querySelector('[data-v="'+(P.peak==="off"?"10":"off")+'"]').click();break;
    case "?":kbHelp();break;
  }
},true);
window.addEventListener("keyup",e=>{const k=P.pttKey;if(k&&k.t==="key"&&e.code===k.code&&pttHeld==="key"){e.preventDefault();pttRelease("key")}},true);
window.addEventListener("mousedown",e=>{
  if(assigning){if(e.button===0)return;e.preventDefault();return endAssign({t:"mouse",button:e.button})}
  const k=P.pttKey;if(k&&k.t==="mouse"&&e.button===k.button){e.preventDefault();pttPress("mouse")}},true);
window.addEventListener("mouseup",e=>{const k=P.pttKey;if(k&&k.t==="mouse"&&e.button===k.button){e.preventDefault();if(pttHeld==="mouse")pttRelease("mouse")}},true);
window.addEventListener("auxclick",e=>{const k=P.pttKey;if(k&&k.t==="mouse"&&e.button===k.button)e.preventDefault()},true);
window.addEventListener("contextmenu",e=>{const k=P.pttKey;if(k&&k.t==="mouse"&&k.button===2)e.preventDefault()},true);
// gamepad / pedał HID
let padBase=null;
function padSnapshot(){const out={};for(const g of (navigator.getGamepads?navigator.getGamepads():[]))if(g)out[g.index]=g.buttons.map(b=>b.pressed);return out}
function padLoop(){
  const pads=navigator.getGamepads?navigator.getGamepads():[];
  if(assigning&&padBase){for(const g of pads){if(!g)continue;g.buttons.forEach((b,i)=>{if(b.pressed&&!(padBase[g.index]||[])[i])endAssign({t:"pad",index:g.index,button:i})})}}
  const k=P.pttKey;if(k&&k.t==="pad"){const g=pads[k.index];const pr=!!(g&&g.buttons[k.button]&&g.buttons[k.button].pressed);
    if(pr&&!pttHeld&&document.hasFocus())pttPress("pad");else if(!pr&&pttHeld==="pad")pttRelease("pad")}
  requestAnimationFrame(padLoop)}
requestAnimationFrame(padLoop);

// ---------------- Mikrofon PC (ustawienia TX) ----------------
$("micGain").value=P.micGain;$("micGainV").textContent=P.micGain+" dB";
$("micGain").oninput=e=>{P.micGain=+e.target.value;$("micGainV").textContent=P.micGain+" dB";save();host.setTxParams({micGain:P.micGain})};
$("txComp").checked=!!P.txComp;$("txComp").onchange=e=>{P.txComp=e.target.checked;save();host.setTxParams({txComp:P.txComp})};
let micTestCtx=null;
$("micTest").onclick=async()=>{ // test bez nadawania: sam poziom
  if(micTestCtx){micTestCtx.s.getTracks().forEach(t=>t.stop());micTestCtx.c.close();micTestCtx=null;$("micTest").classList.remove("on");return}
  try{const dev=$("txMic").value;const s=await navigator.mediaDevices.getUserMedia({audio:{deviceId:dev&&dev!=="none"?{exact:dev}:undefined,echoCancellation:false,noiseSuppression:false,autoGainControl:false}});
    const c=new AudioContext({sampleRate:48000});await c.audioWorklet.addModule("dsp-worklet.js");const n=new AudioWorkletNode(c,"s710-cap");n.port.postMessage({t:"on",v:false});n.port.postMessage({t:"gain",v:Math.pow(10,P.micGain/20)});
    c.createMediaStreamSource(s).connect(n);const g=c.createGain();g.gain.value=0;n.connect(g);g.connect(c.destination);n.port.onmessage=e=>{if(e.data.t==="m")micM=e.data};
    micTestCtx={s,c};$("micTest").classList.add("on");setTimeout(()=>{if(micTestCtx)$("micTest").click()},20000)}catch(e){showToast("Mic: "+e.message,true)}};
$("txApply").onclick=async()=>{P.txMic=$("txMic").value;P.txOut=$("txOut").value;rememberDev("txMic");rememberDev("txOut");P.txHP=+$("txHP").value||120;P.txLP=+$("txLP").value||2900;save();
  const maxSec=Math.max(10,Math.min(900,+$("txMax").value||180));
  const swrLimit=Math.max(1.5,Math.min(9.9,+String($("txSwr").value).replace(",",".")||4));
  const want=$("txEn").checked, was=!!(serverCfg&&serverCfg.tx&&serverCfg.tx.enabled);
  if(want&&!was){if(!await confirmBox(lx("cfTxT"),lx("cfTxD").replace("{s}",maxSec))){$("txEn").checked=false;return}
    send({cmd:"txEnable",on:true,confirm:true,maxSec,swrLimit})}
  else send({cmd:"txEnable",on:want,confirm:want,maxSec,swrLimit});
  await applyTxAudio({force:true});fillDevSelects()};
function confirmBox(t,d){return new Promise(res=>{$("cfT").textContent=t;$("cfD").textContent=d;$("cfYes").textContent=lx("yes");$("cfNo").textContent=lx("no");$("confirmOv").classList.add("on");
  const done=v=>{$("confirmOv").classList.remove("on");$("cfYes").onclick=$("cfNo").onclick=null;res(v)};$("cfYes").onclick=()=>done(true);$("cfNo").onclick=()=>done(false)})}

// ---------------- Keyer F1–F4 ----------------
let keyerHas=[false,false,false,false],keyerPlaying=0,recSlot=0,recT=0,repT=0;
function renderKeyer(h){if(h&&h.length)keyerHas=h;
  $("keyer").innerHTML=[1,2,3,4].map(n=>`<div class="kslot${keyerHas[n-1]?" has":""}${keyerPlaying===n?" play":""}${recSlot===n?" rec":""}"><button class="btn kplay" data-n="${n}" title="${lx("kPlay")}">F${n} ▶</button><button class="btn sm krec" data-n="${n}" title="${lx("kRec")}">${recSlot===n?"■":"⏺"}</button><button class="btn sm kdel" data-n="${n}" title="${lx("kDel")}">🗑</button></div>`).join("");
  $("kDock").innerHTML=[1,2,3,4].map(n=>`<button class="btn sm kplay${keyerHas[n-1]?" has":""}${keyerPlaying===n?" play":""}" data-n="${n}">F${n}</button>`).join("")}
function keyerPlay(n){if(!keyerHas[n-1]){showToast(lx("keyer_empty")+n,true);return}const why=txAllowedReason();if(why){showToast(why,true);return}send({cmd:"keyerPlay",n})}
function scheduleRepeat(n){cancelRepeat();if(n===1&&$("kRep").checked){const s=Math.max(2,+$("kRepS").value||6);repT=setTimeout(()=>keyerPlay(1),s*1000)}}
function cancelRepeat(){clearTimeout(repT)}
$("kStop").onclick=()=>{host.stopKeyer();send({cmd:"keyerStop"});cancelRepeat()};
document.addEventListener("click",async e=>{const b=e.target.closest(".kplay,.krec,.kdel");if(!b)return;const n=+b.dataset.n;
  if(b.classList.contains("kplay")){if(keyerPlaying){send({cmd:"keyerStop"});cancelRepeat()}else keyerPlay(n)}
  else if(b.classList.contains("kdel")){if(confirm("F"+n+"?")){await fetch("/api/keyer/"+n,{method:"DELETE"});keyerHas[n-1]=false;renderKeyer()}}
  else if(b.classList.contains("krec")){
    if(recSlot===n){clearTimeout(recT);recSlot=0;renderKeyer();const f=await host.recStop();if(f&&f.length>4800){await fetch("/api/keyer/"+n,{method:"PUT",body:S710A.wavEncode(f,48000)});keyerHas[n-1]=true;renderKeyer();showToast("F"+n+": "+(f.length/48000).toFixed(1)+" s")}}
    else{if(recSlot)return;if(!host.tx){await ensureTxForRec()}try{host.recStart();recSlot=n;renderKeyer();recT=setTimeout(()=>{if(recSlot===n)b.click()},30000)}catch(err){showToast("Keyer: "+err.message+" — "+lx("txOffState"),true)}}}
});
async function ensureTxForRec(){ // nagrywanie wymaga tylko mikrofonu (nie nadaje)
  if(host.tx)return;const mics=devs.inputs.filter(d=>!S710A.isRadioCodec(d.label));if(!devs.inputs.length)await refreshDevices(true);
  await host.startTX({outDev:"",micDev:P.txMic||(mics[0]&&mics[0].deviceId)||"",micGain:P.micGain});if(host.tx)host.tx.out.gain.value=0}
renderKeyer();

// ---------------- Log ----------------
let logVer=-1, logList=[];
async function loadLog(){try{const r=await fetch("/api/log",{cache:"no-store"});logList=await r.json()||[]}catch(e){return}
  loggedCalls=new Set(logList.map(q=>q.call+"|"+q.band));renderLog();renderDX()}
function adifMode(md){return {"1":"LSB","2":"USB","3":"CW","7":"CW","5":"AM","D":"AM","4":"FM","B":"FM","6":"RTTY","9":"RTTY","E":"PSK","C":"DATA"}[md]||"DATA"}
function logFreqs(){const rx=typeof curVfo==="function"?curVfo():(rig&&rig.fa||0),fb=rig&&rig.fb||0,x=rig&&rig.x||{};
  const split=/^ST1/.test(x.ST||"")||/^FT1/.test(x.FT||"");
  if(split&&fb)return {f:fb,frx:rx};return {f:rx}}
let serialHi=0; // kolejny numer także przy szybkich wpisach, zanim lista logu wróci z serwera
function peekSerial(){return String(Math.max(logList.length+1,serialHi+1)).padStart(3,"0")}
function nextSerial(){const n=Math.max(logList.length+1,serialHi+1);serialHi=n;return String(n).padStart(3,"0")}
const logWhere=q=>[[q.qth,q.country].filter(Boolean).join(" · "),q.note].filter(Boolean).join(" — "); // pod wpisem: miasto · kraj — komentarz (pomysł IS0FVE)
function renderLog(){
  const flt=window.logFilter?logFilter(logList):logList; // 2.1.0: szukaj / filtr (v210.js)
  $("lgCount").textContent=(flt.length!==logList.length?flt.length+" / ":"")+`${logList.length} ${lx("qsos")}`;
  if(!$("lgEs").value||$("lgEs").dataset.auto==="1"){$("lgEs").value=peekSerial();$("lgEs").dataset.auto="1"}
  $("logList").innerHTML=flt.slice(0,500).map(q=>{const d=new Date(q.t);return `<div class="lrow"><span class="mono ldt" title="${fmtDHM(d)} UTC"><small>${fmtYMD(d)}</small>${fmtHM(d)}</span><a class="c" href="https://www.qrz.com/db/${encodeURIComponent(q.call)}" target="_blank" rel="noopener">${esc(q.call)}</a><span class="mono">${(q.f/1e6).toFixed(3)}</span><span>${esc(q.mode)}</span><span class="mono lrst" title="${esc(`${q.rsts}/${q.rstr} · ${q.exs}/${q.exr}`)}">${esc(q.rsts)}/${esc(q.rstr)}<small>${esc(q.exs)}/${esc(q.exr)}</small></span><button class="btn sm ledit" data-id="${q.id}" title="${esc(lx("qeT"))}">✎</button><button class="btn sm ldel" data-id="${q.id}">✕</button>${logWhere(q)?`<div class="lnote" title="${esc(logWhere(q))}">${esc(logWhere(q))}</div>`:""}</div>`}).join("");
  dupeCheck();
}
// 1.0.3: ✕ – potwierdzenie w oknie programu; lista odświeżana po potwierdzeniu z serwera (logChanged)
$("logList").addEventListener("click",async e=>{const b=e.target.closest(".ldel");if(!b)return;const r=b.closest(".lrow"),c=r?r.querySelector(".c").textContent:"";
  if(await confirmBox(lx("logDelT"),lx("logDelD").replace("{c}",c)))send({cmd:"logDel",id:Number(b.dataset.id)})});
$("logClear").onclick=async()=>{if(!logList.length)return;if(await confirmBox(lx("logClrT"),lx("logClrD").replace("{n}",logList.length)))send({cmd:"logClear",confirm:true})};
function curBand(){const b=bandOf(curVfo());return b?b[0]+"m":""}
// 2.2.0 (t637): zakres duplikatów (P.dupScope, localStorage): "all" – cały log (jak dotąd: znak + pasmo), "day" – tylko
// ta sama data UTC (znak + pasmo + emisja); wcześniejsze dni = nieczerwona informacja (akcje dyplomowe na kolejne dni).
function dupeCheck(){const c=($("lgCall").value||"").trim().toUpperCase();$("lgQrz").href=c?"https://www.qrz.com/db/"+encodeURIComponent(c):"https://www.qrz.com/";
  const day=P.dupScope==="day";document.querySelectorAll("#lgDupSeg button").forEach(x=>x.classList.toggle("on",x.dataset.v===(day?"day":"all")));
  if(!c){$("lgDupe").textContent="";$("lgCall").classList.remove("dupe");return}
  const b=curBand(),prev=logList.filter(q=>q.call===c),md=adifMode(rig&&rig.md),today=fmtYMD(Date.now());
  const dups=prev.filter(q=>q.band===b&&(!day||(q.mode===md&&fmtYMD(q.t)===today))),dup=dups.length>0;
  const last=prev.reduce((a,q)=>!a||q.t>a.t?q:a,null);
  $("lgDupe").innerHTML=dup?`<b class="dupeT">${lx(day?"dupeDay":"dupe")}</b> ${dups.map(q=>(day?"":fmtYMD(q.t)+" ")+fmtHM(q.t)+" "+q.mode).join(", ")}`
    :!prev.length?"":day?`<span class="dupInfo">${lx("dupEarlier").replace("{n}",prev.length).replace("{d}",esc(fmtDHM(last.t)+" "+last.band+" "+last.mode))}</span>`
    :`${lx("newOne")} (${prev.map(q=>q.band).join(", ")})`;
  $("lgCall").classList.toggle("dupe",dup)}
$("lgDupSeg").addEventListener("click",e=>{const b=e.target.closest("button");if(!b)return;P.dupScope=b.dataset.v;save();dupeCheck()});
function logQSO(call,rs,rr,es,er,note,mode){ // mode: emisja z modułu (np. RTTY); domyślnie z radia
  call=(call||"").trim().toUpperCase();if(!call)return false;
  if(/^\d+$/.test(es||""))serialHi=Math.max(serialHi,+es);
  send({cmd:"logAdd",qso:Object.assign(logFreqs(),{call,mode:mode||adifMode(rig&&rig.md),band:curBand(),rsts:rs||"59",rstr:rr||"59",exs:es||"",exr:er||"",note:note||"",pwr:rig&&rig.power>0?rig.power:0,
    contest:window.v1Contest?v1Contest():""},window.v1LkFields?v1LkFields(call):{})});
  setTimeout(loadLog,300);return true}
$("lgAdd").onclick=()=>{if(logQSO($("lgCall").value,$("lgRs").value,$("lgRr").value,$("lgEs").value,$("lgEr").value,$("lgNote").value.trim())){$("lgNote").value="";$("lgCall").value="";$("lgEr").value="";$("lgEs").dataset.auto="1";$("lgEs").value="";$("lgCall").focus();$("lgName").value="";$("lgQth").value="";$("lgName").dataset.auto="";$("lgQth").dataset.auto=""}};
$("lgClr").onclick=()=>{$("lgCall").value="";$("lgNote").value="";$("lgEr").value="";$("lgName").value="";$("lgQth").value="";dupeCheck()};
$("lgEs").addEventListener("input",()=>$("lgEs").dataset.auto="0");
for(const id of ["lgCall","lgRs","lgRr","lgEs","lgEr","lgNote"])$(id).addEventListener("keydown",e=>{if(e.key==="Enter"){e.preventDefault();$("lgAdd").click()}else if(e.key==="Escape")$("lgClr").click()});
$("lgCall").addEventListener("input",dupeCheck);
window.onSpotPicked=s=>{$("lgCall").value=s.c;dupeCheck();window.v1Lookup&&v1Lookup(s.c)};

// ---------------- Klaster: źródła i filtry ----------------
// Kolory źródeł idą za stanem z serwera (co 0,5 s). Podmiana tylko przy zmianie i nie w trakcie kliknięcia (zgubiłoby klik).
let srcChipsH="";
function renderSrcChips(){const c=(serverCfg&&serverCfg.cluster)||{},st=(status&&status.cluster&&status.cluster.srcs)||{};
  const items=[["telnet","Telnet",c.telnet],["dxsummit","DXSummit",c.dxsummit],["hamqth","HamQTH",c.hamqth],["spothole","Spothole",c.spothole]];
  const h=items.map(([k,n,on])=>{const s=st[k]||{};return `<button class="chip src ${on?"on":""} st-${s.st||"off"}" data-k="${k}" title="${esc(s.err||"")}${k==="telnet"?" "+esc(c.node||""):""}">${n}${on&&s.n?" "+s.n:""}</button>`}).join("");
  if(h!==srcChipsH&&!$("srcChips").matches(":active")){srcChipsH=h;$("srcChips").innerHTML=h}}
$("srcChips").addEventListener("click",e=>{const b=e.target.closest("button");if(!b||!serverCfg)return;const k=b.dataset.k,c=serverCfg.cluster;const o={cmd:"cluster",call:c.call||"",maxAge:c.maxAgeMin||30};o[k]=!c[k];
  if(k==="telnet"&&!c.call&&!c[k]){showToast(P.lang==="pl"?"Telnet wymaga znaku – Ustawienia → Klaster":"Telnet needs your call – Settings → Cluster",true)}send(o)});
seg("fModeSeg","fMode",renderDX);
{const s=$("fBand");for(const [v,t] of [["ALL",lx("all")],["160m","160"],["80m","80"],["60m","60"],["40m","40"],["30m","30"],["20m","20"],["17m","17"],["15m","15"],["12m","12"],["10m","10"],["6m","6"]]){const o=document.createElement("option");o.value=v;o.textContent=t;if(v==="ALL")o.dataset.i="all";s.appendChild(o)}
  s.value=P.fBand;s.onchange=()=>{P.fBand=s.value;save();renderDX()}}
$("fNeeded").checked=!!P.fNeeded;$("fNeeded").onchange=e=>{P.fNeeded=e.target.checked;save();renderDX()};
$("fAge").value=String(P.fAge);$("fAge").onchange=e=>{P.fAge=+e.target.value;maxAge=P.fAge;save();renderDX()};

// ---------------- Ustawienia z serwera ----------------
let remPinSet=false;const remPinTxt=()=>{$("remPinState").textContent=remPinSet?lx("pinSetOk"):lx("pinNone")};langHooks.push(remPinTxt);
function fillServerCfg(c){
  if(!c)return;
  const cl=c.cluster||{};
  $("clTelnet").checked=!!cl.telnet;$("clSummit").checked=!!cl.dxsummit;$("clHamqth").checked=!!cl.hamqth;$("clSpothole").checked=!!cl.spothole;$("clCall").value=(c.station&&c.station.call)||cl.call||"";$("clAge").value=cl.maxAgeMin||30;
  const ns=$("clNode");ns.innerHTML="";for(const n of cl.nodes||[]){const o=document.createElement("option");o.value=n;o.textContent=n;ns.appendChild(o)}ns.value=cl.node||"";ns.title=cl.node||"";
  const tx=c.tx||{};$("txEn").checked=!!tx.enabled;$("txMax").value=tx.maxSec||180;$("txSwr").value=tx.swrLimit||4;$("txHP").value=P.txHP;$("txLP").value=P.txLP;
  const r=c.remote||{};$("remEn").checked=!!r.enabled;$("remTx").checked=!!r.allowTx;$("remU8").checked=!!r.audioU8;$("remLan").checked=!!r.lan;$("remLanPort").value=r.lanPort||8713;
  remPinSet=!!r.pinSet;remPinTxt();
  $("aAuto").checked=!!P.aAuto;$("aMuteTx").checked=!!P.aMuteTx;$("optSpotMode").checked=P.spotMode!==false;
  renderSrcChips();renderTxState();
}
$("clNodeAdd").onclick=()=>{const v=$("clNodeNew").value.trim();if(!/^[\w.-]+:\d{1,5}$/.test(v)){showToast("host:port",true);return}const o=document.createElement("option");o.value=v;o.textContent=v;$("clNode").appendChild(o);$("clNode").value=v;$("clNodeNew").value=""};
$("clSave").onclick=()=>{const nodes=[...$("clNode").options].map(o=>o.value);
  send({cmd:"cluster",telnet:$("clTelnet").checked,node:$("clNode").value,nodes,call:$("clCall").value.trim().toUpperCase(),dxsummit:$("clSummit").checked,hamqth:$("clHamqth").checked,spothole:$("clSpothole").checked,maxAge:+$("clAge").value||30})};
$("remPinSet").onclick=()=>{const p=$("remPin").value;if(p.length<4){showToast("PIN ≥ 4",true);return}send({cmd:"remoteCfg",pin:p});$("remPin").value=""};
$("remApply").onclick=async()=>{const allow=$("remTx").checked,was=!!(serverCfg&&serverCfg.remote&&serverCfg.remote.allowTx);let confirm_=false;
  if(allow&&!was){if(!await confirmBox(lx("cfRemT"),lx("cfRemD"))){$("remTx").checked=false;return}confirm_=true}
  send({cmd:"remoteCfg",remote:$("remEn").checked,allowTx:allow,confirm:confirm_,audioU8:$("remU8").checked,lan:$("remLan").checked,lanPort:+$("remLanPort").value||8713})};
$("remLogout").onclick=()=>send({cmd:"remoteCfg",value:"logoutAll"});
$("optSpotMode").onchange=e=>{P.spotMode=e.target.checked;save()};
function renderRemoteInfo(s){if(!$("modal").classList.contains("on")||P.setTab!=="rem")return;const r=s.remote||{};
  $("remInfo").innerHTML=`<b>${lx("phones")}</b> ${(r.clients||[]).filter(c=>!c.local).map(c=>`📱 ${esc(c.name||c.id)} (${esc(c.ip)})${c.audio?" 🔊":""}`).join(", ")||lx("none")}<br>`+
    (r.lan&&r.lanAddr?`<b>${lx("lanAddr")}</b> ${r.lanAddr.map(esc).join("  ")}<br>`:"")+`${esc(lx("tsHow"))}`}

// ---------------- Diagnostyka osi (surowe wartości) ----------------
function renderDiag(s){
  if(!F)return; const hex=s.paramHex||"";const by=i=>parseInt(hex.substr(i*2,2),16);
  const famN=["CENTER","CURSOR","FIX"][F.fam]||F.fam, lines=[];
  lines.push(`tryb/mode: ${famN} (b52=${F.fam}, b17=0x${F.r17.toString(16).toUpperCase()} '${F.code}')  span idx b32=0x${F.r32.toString(16).toUpperCase()} → ${fmtSpan(F.end-F.start)}`);
  lines.push(`VFO-A (BCD b64..68) = ${F.vfoA}   VFO bin (b132 BE) = ${F.raw132}   start (b144 BE) = ${F.raw144}`);
  lines.push(`${lx("diagEdges")}: ${F.rawStart} – ${F.rawEnd}   ${lx("diagCorr")}: ${F.corr} Hz  →  ${F.start} – ${F.end}`);
  if(rig&&rig.connected&&rig.fa)lines.push(`CAT FA = ${rig.fa}   FA − VFO(widmo) = ${rig.fa-F.vfoA} Hz`);
  if(hex.length>=300){let h="";for(let r=112;r<152;r+=8){h+=`b${String(r).padStart(3,"0")}: `;for(let i=r;i<r+8&&i<150;i++)h+=hex.substr(i*2,2).toUpperCase()+" ";h+="\n"}lines.push(h.trimEnd())}
  const t=lines.join("\n");
  if($("modal").classList.contains("on")&&P.setTab==="diag")$("diagRaw").textContent=t;
}

// ---------------- Skróty – pomoc ----------------
const KEYS=()=>[[keyName(P.pttKey),P.lang==="pl"?"PTT (trzymaj)":"PTT (hold)"],["F1–F4",lx("vKeyer")],["Esc",P.lang==="pl"?"stop keyera / wyczyść":"stop keyer / clear"],["← →",P.lang==="pl"?"strojenie o krok (Shift ×10)":"tune by step (Shift ×10)"],
  ["↑ ↓",P.lang==="pl"?"zmiana kroku":"change step"],[P.lang==="pl"?"kółko myszy":"mouse wheel",P.lang==="pl"?"strojenie (widmo, wodospad, VFO)":"tuning (scope, waterfall, VFO)"],["L",P.lang==="pl"?"szybki log (pole znaku)":"quick log (call field)"],["Enter",P.lang==="pl"?"zapisz QSO":"log QSO"],
  ["M",P.lang==="pl"?"wycisz":"mute"],["N","NR AI"],["A","ANF"],["B","NB"],["R",P.lang==="pl"?"nagrywanie odbioru":"record RX"],["P",P.lang==="pl"?"wskazanie szczytów":"Peak Hold"],["?",P.lang==="pl"?"ta pomoc":"this help"]];
function kbHelp(){const h=KEYS().map(([k,v])=>`<tr><td><kbd>${esc(k)}</kbd></td><td>${esc(v)}</td></tr>`).join("");$("kbTable").innerHTML=h;$("kbHelp").classList.add("on")}
$("helpBtn").onclick=kbHelp;
function fillKeysTable(){$("keysTable").innerHTML=KEYS().map(([k,v])=>`<tr><td><kbd>${esc(k)}</kbd></td><td>${esc(v)}</td></tr>`).join("")}
$("setBtn").addEventListener("click",()=>{fillKeysTable();fillServerCfg(serverCfg);if(P.setTab==="aud"||P.setTab==="tx")refreshDevices(true)});
bgClick($("assignOv"),()=>endAssign(null));

// ---------------- start ----------------
applyLang(); renderAudChip();
refreshDevices(false).then(async()=>{if(P.aAuto&&status)await startRx();await applyTxAudio()});
if(navigator.mediaDevices&&navigator.mediaDevices.addEventListener){
  // 2.0.0: devicechange z opóźnieniem 1 s; tor TX restartowany tylko, gdy lista urządzeń naprawdę się zmieniła
  let dcT=0;const devSig=()=>JSON.stringify([devs.inputs,devs.outputs].map(l=>(l||[]).map(d=>d.deviceId+"|"+d.label)));
  navigator.mediaDevices.addEventListener("devicechange",()=>{clearTimeout(dcT);dcT=setTimeout(async()=>{const a=devSig();await refreshDevices(false);if(devSig()!==a){await rxFollow();applyTxAudio({force:true})}},1000)})}
window.applyTxAudio=applyTxAudio;
// 1.1.0: odświeżenie treści zależnych od języka po przełączeniu PL/ENG
langHooks.push(()=>{if(widthMd!==""){const m=widthMd,v=$("widthSel").value;widthMd="";fillWidth(m);$("widthSel").value=v}},
  ()=>{if(devs&&(devs.inputs||devs.outputs))fillDevSelects()},()=>showKey(),()=>{if(typeof logList!=="undefined")$("lgCount").textContent=`${logList.length} ${lx("qsos")}`},
  ()=>dupeCheck(),()=>renderTxState&&renderTxState(),()=>{if(status)renderAudChip()},()=>fillKeysTable(),()=>{if(status&&status.type){renderDiag(status);renderRemoteInfo(status)}});

// 2.0.0 (t535): okno Telefon / Internet – komenda Tailscale z przyciskiem Kopiuj i krótka instrukcja (PL/ENG).
Object.assign(T.pl,{tsCmdL:"Komenda do CMD",tsCopy:"Kopiuj",tsCopied:"Skopiowano – wklej w CMD (Ctrl+V) i Enter",tsCheck:"Sprawdź adres",tsNone:"Nie znalazłem Tailscale na tym komputerze – zainstaluj z tailscale.com/download.",tsAddrL:"Adres dla telefonu:",
 tsSteps:["Zainstaluj <b>Tailscale</b> na komputerze i telefonie (<a href=\"https://tailscale.com/download\" target=\"_blank\">tailscale.com/download</a>) i zaloguj się na obu <b>tym samym kontem</b>.",
  "Raz: w panelu Tailscale (<a href=\"https://login.tailscale.com/admin/dns\" target=\"_blank\">login.tailscale.com/admin/dns</a>) włącz <b>MagicDNS</b> i <b>HTTPS Certificates</b>.",
  "Na komputerze: <b>Start</b> → wpisz <b>cmd</b> → Enter. Kliknij <b>Kopiuj</b> powyżej, w oknie CMD wklej (<b>Ctrl+V</b> albo prawy przycisk myszy) i naciśnij <b>Enter</b>. Wystarczy raz – Tailscale pamięta to ustawienie (--bg).",
  "Kliknij <b>Sprawdź adres</b> – pokaże się adres <b>https://…ts.net/</b>. Otwórz go w Chrome na telefonie (Tailscale na telefonie włączony).",
  "Tu na komputerze zaznacz <b>Zezwól na dostęp z telefonu</b> i ustaw <b>PIN</b>; na telefonie wpisz PIN.",
  "Mikrofon telefonu działa tylko przez <b>https</b> (adres z Tailscale, nie http://192.168…). Do nadawania z telefonu: zaznacz <b>Zezwól na nadawanie z telefonu</b> i wybierz <b>Wyjście do radia</b> w Ustawienia → Nadawanie. Na telefonie: menu ☰ → <b>Zezwól na mikrofon</b>."]});
Object.assign(T.en,{tsCmdL:"Command for CMD",tsCopy:"Copy",tsCopied:"Copied – paste in CMD (Ctrl+V) and press Enter",tsCheck:"Check address",tsNone:"Tailscale not found on this PC – install it from tailscale.com/download.",tsAddrL:"Address for the phone:",
 tsSteps:["Install <b>Tailscale</b> on the PC and the phone (<a href=\"https://tailscale.com/download\" target=\"_blank\">tailscale.com/download</a>) and sign in on both with <b>the same account</b>.",
  "Once: in the Tailscale admin (<a href=\"https://login.tailscale.com/admin/dns\" target=\"_blank\">login.tailscale.com/admin/dns</a>) enable <b>MagicDNS</b> and <b>HTTPS Certificates</b>.",
  "On the PC: <b>Start</b> → type <b>cmd</b> → Enter. Click <b>Copy</b> above, paste in CMD (<b>Ctrl+V</b> or right click) and press <b>Enter</b>. Once is enough – Tailscale remembers it (--bg).",
  "Click <b>Check address</b> – the <b>https://…ts.net/</b> address appears. Open it in Chrome on the phone (Tailscale on).",
  "Here on the PC tick <b>Allow access from phone</b> and set a <b>PIN</b>; enter the PIN on the phone.",
  "The phone microphone works only over <b>https</b> (the Tailscale address, not http://192.168…). To transmit from the phone: tick <b>Allow transmitting from the phone</b> and pick <b>Output to radio</b> in Settings → Transmit. On the phone: menu ☰ → <b>Allow microphone</b>."]});
function tsRender(){const port=location.port||"8712";$("tsCmd").textContent="tailscale serve --bg "+port;$("tsSteps").innerHTML=(lx("tsSteps")||[]).map(x=>"<li>"+x+"</li>").join("")}
if($("tsCmd")){tsRender();langHooks.push(tsRender);
 $("tsCopy").onclick=async()=>{await copyText($("tsCmd").textContent);showToast(lx("tsCopied"))};
 $("tsAddrCopy").onclick=async()=>{await copyText($("tsAddrCopy").dataset.v||"");showToast(lx("copied"))};
 $("tsCheck").onclick=()=>{$("tsAddr").textContent="…";send({cmd:"tsInfo"})};
 const om=window.onMsg;window.onMsg=m=>{om&&om(m);if(m.type==="tsInfo"){if(!m.found){$("tsAddr").textContent=lx("tsNone");return}
   $("tsAddr").innerHTML=m.name?`${esc(lx("tsAddrL"))} <b>https://${esc(m.name)}/</b>${m.serve?" ✓ serve":""}`:esc(m.err||"Tailscale: ?");
   $("tsAddrCopy").dataset.v=m.name?"https://"+m.name+"/":"";$("tsAddrCopy").hidden=!m.name}}}
if($("diagPathCopy"))$("diagPathCopy").onclick=async()=>{const p=$("diagPathInfo").textContent||"";await copyText(p.replace(/[\\/][^\\/]*$/,""));showToast(lx("copied"))};
if($("txOutAny")){$("txOutAny").checked=!!P.txOutAny;$("txOutAny").onchange=e=>{P.txOutAny=e.target.checked;save()}}
Object.assign(T.pl,{copied:"Skopiowano",copyB:"Kopiuj",txOutAnyL:"Pozwól nadawać FT8/PSK przez inne wyjście niż karta radia (zaawansowane)",
 txOutTip:"Wyjście do radia musi być kartą dźwiękową radia (ta sama co „Wejście odbioru”, np. Głośniki (USB Audio CODEC)). Inna karta (HDMI, głośniki PC) = radio nadaje ciszę (0 W). Wybór zapisuje się w %LOCALAPPDATA%\\sTRXdr\\sTRXdr.json.",
 txOutBadTip:"UWAGA: wybrane wyjście to nie karta radia – FT8/PSK będą zablokowane (radio dostałoby ciszę, 0 W). Wybierz kartę radia (★ radio).",
 txOutBad:"Wyjście do radia to „{a}”, a karta radia to „{b}”. Radio nadałoby ciszę (0 W).\n\nOK – przełącz na kartę radia i nadawaj\nAnuluj – nie nadawaj",
 txOutBlocked:"Nie nadano: „Wyjście do radia” to nie karta radia (Ustawienia → Audio).",cwWeak:"słabe",cwWeakT:"Tryb słabych sygnałów: niższy próg dekodera, szerszy zakres tonu (więcej śmieci przy szumie).",
 cwPlanL:"Moduł CW: przy włączeniu ustaw QRG z planu pasma",cwPlanH:"Domyślnie wyłączone – moduł CW pracuje na bieżącej częstotliwości i przy wyłączeniu jej nie cofa.",diagDirCopy:"Kopiuj folder"});
Object.assign(T.en,{copied:"Copied",copyB:"Copy",txOutAnyL:"Allow FT8/PSK transmit through an output other than the radio card (advanced)",
 txOutTip:"The output to the radio must be the radio's sound card (the same as the “RX input”, e.g. Speakers (USB Audio CODEC)). Another card (HDMI, PC speakers) = the radio transmits silence (0 W). The choice is saved in %LOCALAPPDATA%\\sTRXdr\\sTRXdr.json.",
 txOutBadTip:"WARNING: the selected output is not the radio card – FT8/PSK will be blocked (the radio would get silence, 0 W). Pick the radio card (★ radio).",
 txOutBad:"The output to the radio is “{a}”, but the radio card is “{b}”. The radio would transmit silence (0 W).\n\nOK – switch to the radio card and transmit\nCancel – do not transmit",
 txOutBlocked:"Not sent: the “Output to radio” is not the radio card (Settings → Audio).",cwWeak:"weak",cwWeakT:"Weak-signal mode: lower decoder threshold, wider tone range (more garbage in noise).",
 cwPlanL:"CW module: set the band-plan QRG when enabling",cwPlanH:"Off by default – the CW module works on the current frequency and does not revert it when disabled.",diagDirCopy:"Copy folder"});

// 2.0.0 (t544): migawka toru audio okna PC w dzienniku diagnostycznym (AUDIO: …) – start RX/TX, wyciszenie, zmiana PTT.
function audioDiag(tag){try{
  const lab=(l,id)=>{const d=(l||[]).find(x=>x.deviceId===id);return d?`${(d.label||"?").slice(0,40)}[${(d.deviceId||"").slice(0,6)}/${(d.groupId||"").slice(0,6)}]`:(id?"?"+id.slice(0,6):"default-dev")};
  const def=(devs.outputs||[]).find(d=>d.deviceId==="default");
  const t=host.tx;
  const ls=(()=>{try{const o=JSON.parse(localStorage.getItem("sTRXdr")||"{}");return (o.aIn||"")===(P.aIn||"")&&(o.txOut||"")===(P.txOut||"")?"ok":"ROZJAZD"}catch(e){return "BLAD"}})();
  const v=`${tag} raw=${(P.aIn||"-").slice(0,6)}/${(P.aOut||"-").slice(0,6)}/${(P.txMic||"-").slice(0,6)}/${(P.txOut||"-").slice(0,6)} ls=${ls} boot=${window.__boot||"?"} host=${location.host} rx=${host.rx?host.rx.ctx.state:"off"} in=${lab(devs.inputs,P.aIn)} out=${lab(devs.outputs,P.aOut)} default=${def?(def.label||"?").slice(0,40)+"/"+(def.groupId||"").slice(0,6):"-"} mute=${!!P.aMute} muteTx=${!!P.aMuteTx} tx=${t?t.ctx.state:"off"} txOut=${t?lab(devs.outputs,t.outDev):lab(devs.outputs,P.txOut)} txMic=${t?(t.micDev||"default-mic"):"-"} gates=${t?[t.gate,t.micGate,t.remGate,t.keyGate,t.out].map(g=>g.gain.value.toFixed(1)).join("/"):"-"} ptt=${lastPTT&&lastPTT.on?lastPTT.kind+"@"+lastPTT.owner:"off"}`;
  if(tag==="applyTx"){if(v===lastAudioDiag)return;lastAudioDiag=v} // t582: ta sama linia co 250 ms zaśmiecała log (1,6 MB) – zapis tylko przy zmianie
  send({cmd:"audioDiag",value:v})}catch(e){}}
let lastAudioDiag="";
{const _sr=startRx;startRx=async function(){await _sr.apply(this,arguments);audioDiag("startRx")}}
{const _at=applyTxAudio;applyTxAudio=async function(){await _at.apply(this,arguments);audioDiag("applyTx")}}
{const _ap=applyPTTState;applyPTTState=function(p){const was=lastPTT&&lastPTT.on;_ap(p);if(!!was!==!!(p&&p.on))setTimeout(()=>audioDiag("ptt"),150)}}
