// SPDX-License-Identifier: GPL-3.0-only
// sTRXdr 2.0.0 (t535/t536): kreator SDR – model z listy, procedura krok po kroku dla modelu (tylko oficjalne źródła producentów),
// wykryte serwery (rtl_tcp / rsp_tcp), komunikaty i pomoc dla nowych błędów (SDRplay API, VC++). Serwer uruchamia zawsze program.
(function(){
const U={v4:"https://www.rtl-sdr.com/V4/",qsg:"https://www.rtl-sdr.com/qsg",zadig:"https://zadig.akeo.ie/",api:"https://www.sdrplay.com/api/",
 dl:"https://www.sdrplay.com/downloads/",vc:"https://learn.microsoft.com/cpp/windows/latest-supported-vc-redist",rsp:"https://github.com/SDRplay/RSPTCPServer",rspf:"https://github.com/Sortam/RSPTCPServer/releases/tag/V.1.1.1"};
const a=(u,t)=>`<a href="${u}" target="_blank">${t||u}</a>`;
const MODELS=[["unknown","Inny / nie wiem","Other / not sure"],["rtl-v4","RTL-SDR Blog V4"],["rtl-v3","RTL-SDR Blog V3"],["rtl-generic","RTL2832U – inny / generyczny","RTL2832U – other / generic"],
 ["rsp1b","SDRplay RSP1B"],["rsp1a","SDRplay RSP1A"],["rspdx","SDRplay RSPdx / RSPdx-R2"],["rsp-other","SDRplay – inny RSP","SDRplay – other RSP"]];
const pl=()=>P.lang!=="en";
// wspólne kroki
function zadigPL(){return `<li><b>Sterownik WinUSB (Zadig)</b> – raz na komputer: Ustawienia → Radio → przy błędzie „zły sterownik” program sam pokaże kreator; albo ręcznie: uruchom Zadig (dołączony, ${a(U.zadig,"zadig.akeo.ie")}), <b>Options → List All Devices</b>, wybierz <b>Bulk-In, Interface (Interface 0)</b> (USB ID <code>0BDA 2838</code>), sterownik <b>WinUSB</b>, <b>Replace Driver</b>. Nie wybieraj innych urządzeń. Instrukcja producenta: ${a(U.qsg,"RTL-SDR Quick Start Guide")}.</li>`}
function zadigEN(){return `<li><b>WinUSB driver (Zadig)</b> – once per PC: on a “wrong driver” error the program opens the wizard; or by hand: run Zadig (bundled, ${a(U.zadig,"zadig.akeo.ie")}), <b>Options → List All Devices</b>, pick <b>Bulk-In, Interface (Interface 0)</b> (USB ID <code>0BDA 2838</code>), driver <b>WinUSB</b>, <b>Replace Driver</b>. Do not pick other devices. Maker's guide: ${a(U.qsg,"RTL-SDR Quick Start Guide")}.</li>`}
const ifPL=`<li><b>Podłączenie do radia</b>: FTDX101D – gniazdo <b>IF OUT (MAIN)</b> z tyłu radia, w programie „Sygnał do SDR” = <b>wyjście IF</b>, 9 005 000 Hz. Inne radio – wyjście RX OUT (w.cz.).</li>`;
const ifEN=`<li><b>Connection</b>: FTDX101D – rear <b>IF OUT (MAIN)</b> jack, in the program “Signal to SDR” = <b>radio IF output</b>, 9,005,000 Hz. Other radios – RX OUT (RF).</li>`;
const autoPL=`<li><b>Serwer uruchamia program</b> – nic nie uruchamiasz w CMD. sTRXdr szuka zainstalowanego serwera (PATH, Program Files, Pobrane, już działający), sprawdza, czy się nadaje, a jeśli nie – używa dołączonego. Port zajęty → inny port; stary własny proces → zamykany; błąd → komunikat i ponowienie co 10 s.</li>`;
const autoEN=`<li><b>The program starts the server</b> – nothing to run in CMD. sTRXdr looks for an installed server (PATH, Program Files, Downloads, already running), checks it, and otherwise uses the bundled one. Busy port → another port; own stale process → closed; errors → message and retry every 10 s.</li>`;
const chkPL=`<li><b>Jak sprawdzić</b>: Ustawienia → Radio → Widmo = <b>Zewnętrzny SDR</b> → <b>Zapisz</b>. W pasku stanu: „Widmo z SDR …” z nazwą odbiornika, na widmie stacje w tym samym miejscu co w radiu (wodospad ma prążki stacji, nie tylko jednolity szum).</li>`;
const chkEN=`<li><b>How to check</b>: Settings → Radio → Scope = <b>External SDR</b> → <b>Save</b>. The status shows “SDR scope …” with the receiver name and stations appear where the radio shows them (not only flat noise).</li>`;
const biasPL=`<li><b>Bias-T</b>: program zawsze wyłącza (zasilanie anteny przez kabel mogłoby uszkodzić wyjście radia). Nie włączaj go w innych programach przy podłączeniu do radia.</li>`;
const biasEN=`<li><b>Bias-T</b>: the program always turns it off (DC on the cable could harm the radio output). Do not enable it elsewhere while connected to the radio.</li>`;
const rspPL=m=>`<ol><li><b>Sterownik</b>: zainstaluj <b>SDRplay API 3.15</b> (Windows) ze strony producenta: ${a(U.api)}${m==="rsp1b"?" – RSP1B wymaga API co najmniej 3.14":m==="rspdx"?" – RSPdx-R2 wymaga API co najmniej 3.15":""}. Zadig <b>nie</b> jest potrzebny (sterownik jest w instalatorze API). Po instalacji program sam ponowi start – nie trzeba go restartować.</li>
<li><b>Serwer</b>: rsp_tcp V1.1.1 (RSPTCPServer, GPL-3.0: oryginał ${a(U.rsp,"SDRplay/RSPTCPServer")}, wersja dla API 3 ${a(U.rspf,"Sortam/RSPTCPServer")}) – dołączony do sTRXdr. Sama biblioteka sdrplay_api.dll nie jest dołączana (licencja SDRplay) – instaluje ją instalator API.</li>
<li><b>Biblioteki Microsoft VC++</b>: jeśli program zgłosi brak VCRUNTIME140.dll – zainstaluj „Visual C++ Redistributable x64” z ${a(U.vc,"learn.microsoft.com")}.</li>
<li><b>Inne programy</b>: zamknij SDRuno / SDRconnect / HDSDR, gdy używasz RSP w sTRXdr – odbiornik może mieć otwarty tylko jeden program.</li>${m==="rspdx"?"<li><b>Antena</b>: rsp_tcp używa wejścia <b>A</b> (domyślne).</li>":""}
${ifPL}${autoPL}${biasPL}${chkPL}<li><b>Gdy nie działa</b>: „Brak SDRplay API” → zainstaluj API (link wyżej) i poczekaj 10 s; „za stare API” → zainstaluj 3.15; „nie widzę odbiornika” → podłącz RSP bezpośrednio do USB komputera; „zajęty” → zamknij inne programy SDR. Kliknij <b>Sprawdź serwery</b> poniżej i wyślij mi dziennik (Ustawienia → Diagnostyka).</li></ol>`;
const rspEN=m=>`<ol><li><b>Driver</b>: install <b>SDRplay API 3.15</b> (Windows) from the maker: ${a(U.api)}${m==="rsp1b"?" – the RSP1B needs API 3.14 or later":m==="rspdx"?" – the RSPdx-R2 needs API 3.15 or later":""}. Zadig is <b>not</b> needed (the driver comes with the API installer). After installing, the program retries by itself – no restart needed.</li>
<li><b>Server</b>: rsp_tcp V1.1.1 (RSPTCPServer, GPL-3.0: original ${a(U.rsp,"SDRplay/RSPTCPServer")}, API 3 build ${a(U.rspf,"Sortam/RSPTCPServer")}) – bundled with sTRXdr. sdrplay_api.dll itself is not bundled (SDRplay licence) – the API installer provides it.</li>
<li><b>Microsoft VC++ libraries</b>: if the program reports a missing VCRUNTIME140.dll – install “Visual C++ Redistributable x64” from ${a(U.vc,"learn.microsoft.com")}.</li>
<li><b>Other programs</b>: close SDRuno / SDRconnect / HDSDR while sTRXdr uses the RSP – only one program can open it.</li>${m==="rspdx"?"<li><b>Antenna</b>: rsp_tcp uses input <b>A</b> (default).</li>":""}
${ifEN}${autoEN}${biasEN}${chkEN}<li><b>If it fails</b>: “SDRplay API missing” → install the API (link above), wait 10 s; “API too old” → install 3.15; “receiver not found” → plug the RSP directly into the PC; “busy” → close other SDR programs. Click <b>Scan servers</b> below and send me the log (Settings → Diagnostics).</li></ol>`;
function proc(m){const p=pl();
 if(m&&m.startsWith("rsp"))return p?rspPL(m):rspEN(m);
 if(m==="rtl-v4")return p?`<ol>${zadigPL()}<li><b>Serwer</b>: rtl_tcp z pakietu <b>RTL-SDR Blog</b> (dołączony, wersja 1.4.1) – stare rtl_tcp (Osmocom) nie znają V4: brak sygnałów albo zła częstotliwość (${a(U.v4,"rtl-sdr.com/V4")}). Znaleziony serwer bez obsługi V4 program pominie.</li>
<li><b>Ustawienia</b>: KF odbierany przez wbudowany konwerter – <b>Direct sampling = WYŁ</b> (na V4 nic nie daje), <b>bez offset tuning</b> (program go nigdy nie wysyła). Wzmocnienie: 0 = automatyczne programu.</li>${ifPL}${autoPL}${biasPL}${chkPL}
<li><b>Gdy nie działa</b>: „zły sterownik” → kreator Zadig; „nie widzę odbiornika” → podłącz bezpośrednio do USB, potem Zadig; „zajęty” → zamknij SDR#, SDR++, HDSDR, inne rtl_tcp; płaski szum bez stacji → sprawdź kabel IF OUT i „Sygnał do SDR = wyjście IF”.</li></ol>`
  :`<ol>${zadigEN()}<li><b>Server</b>: rtl_tcp from the <b>RTL-SDR Blog</b> package (bundled, 1.4.1) – old Osmocom rtl_tcp does not know the V4: no signals or wrong frequency (${a(U.v4,"rtl-sdr.com/V4")}). A found server without V4 support is skipped.</li>
<li><b>Settings</b>: HF via the built-in upconverter – <b>Direct sampling = OFF</b> (no effect on the V4), <b>no offset tuning</b> (never sent). Gain 0 = program auto.</li>${ifEN}${autoEN}${biasEN}${chkEN}
<li><b>If it fails</b>: “wrong driver” → Zadig wizard; “receiver not found” → plug directly into USB, then Zadig; “busy” → close SDR#, SDR++, HDSDR, other rtl_tcp; flat noise only → check the IF OUT cable and “Signal to SDR = IF”.</li></ol>`;
 if(m==="rtl-v3")return p?`<ol>${zadigPL()}<li><b>Serwer</b>: rtl_tcp (dołączony RTL-SDR Blog 1.4.1 albo znaleziony Osmocom).</li>
<li><b>Ustawienia</b>: poniżej 24 MHz (KF, IF 9 MHz) V3 odbiera tylko przez <b>direct sampling Q</b> – program włącza go sam (${a(U.qsg,"Quick Start Guide")}). Powyżej 24 MHz – normalnie. Bez offset tuning.</li>${ifPL}${autoPL}${biasPL}${chkPL}
<li><b>Gdy nie działa</b>: jak dla V4; w trybie direct sampling sygnał jest słabszy – podnieś poziom IF/wzmocnienie.</li></ol>`
  :`<ol>${zadigEN()}<li><b>Server</b>: rtl_tcp (bundled RTL-SDR Blog 1.4.1 or a found Osmocom one).</li>
<li><b>Settings</b>: below 24 MHz (HF, 9 MHz IF) the V3 works only in <b>direct sampling Q</b> – set automatically (${a(U.qsg,"Quick Start Guide")}). Above 24 MHz – normal. No offset tuning.</li>${ifEN}${autoEN}${biasEN}${chkEN}
<li><b>If it fails</b>: as for the V4; in direct sampling the signal is weaker – raise gain.</li></ol>`;
 if(m==="rtl-generic")return p?`<ol>${zadigPL()}<li><b>Serwer</b>: rtl_tcp (dołączony albo znaleziony).</li>
<li><b>Uwaga</b>: zwykłe tunery R820T/E4000 <b>nie odbierają KF poniżej 24 MHz</b> – do IF 9 MHz FTDX101D potrzebny jest konwerter albo RTL-SDR Blog V4/V3 (program to wykryje i pokaże ostrzeżenie).</li>${ifPL}${autoPL}${biasPL}${chkPL}</ol>`
  :`<ol>${zadigEN()}<li><b>Server</b>: rtl_tcp (bundled or found).</li><li><b>Note</b>: plain R820T/E4000 tuners <b>do not receive HF below 24 MHz</b> – the FTDX101D 9 MHz IF needs an upconverter or an RTL-SDR Blog V4/V3 (the program warns).</li>${ifEN}${autoEN}${biasEN}${chkEN}</ol>`;
 return p?`<ol><li>Program najpierw próbuje <b>RTL-SDR</b> (rtl_tcp); jeśli go nie ma, a jest zainstalowane <b>SDRplay API</b> – <b>SDRplay RSP</b> (rsp_tcp).</li><li>Najlepiej jednak wybierz model z listy – wtedy dostaniesz właściwą procedurę.</li>${autoPL}${biasPL}${chkPL}</ol>`
  :`<ol><li>The program first tries <b>RTL-SDR</b> (rtl_tcp); if none and the <b>SDRplay API</b> is installed – <b>SDRplay RSP</b> (rsp_tcp).</li><li>Better pick the model from the list to get the right procedure.</li>${autoEN}${biasEN}${chkEN}</ol>`}
// formularz: model na górze sekcji SDR
const box=$("rdSdr");
if(box){const w=document.createElement("div");w.innerHTML=`<label><span data-i="sdwModel">Model SDR</span><span class="ctl"><select id="rdSdrModel"></select></span></label>
<div id="sdwProc" class="hint sdwproc"></div><div class="row" style="gap:8px"><button class="btn sm" id="sdwScan" data-i="sdwScan">Sprawdź serwery</button><button class="btn sm" id="sdwRetry" data-i="sdwRetry">Uruchom ponownie</button></div><div id="sdwRes" class="mini mono" style="white-space:pre-wrap"></div>`;
 box.insertBefore(w,box.firstChild);}
function fillModels(){const s=$("rdSdrModel");if(!s)return;const v=s.value;s.innerHTML=MODELS.map(m=>`<option value="${m[0]}">${pl()?m[1]:(m[2]||m[1])}</option>`).join("");s.value=v||"unknown"}
function upd(){const s=$("rdSdrModel");if(s)$("sdwProc").innerHTML=proc(s.value)}
fillModels();
$("rdSdrModel")&&$("rdSdrModel").addEventListener("change",upd);
$("sdwScan")&&($("sdwScan").onclick=()=>{$("sdwRes").textContent="…";send({cmd:"sdrScan",value:$("rdSdrModel").value})});
$("sdwRetry")&&($("sdwRetry").onclick=()=>send({cmd:"source",value:"radio"}));
Object.assign(T.pl,{sdwModel:"Model SDR",sdwScan:"Sprawdź serwery",sdwRetry:"Uruchom ponownie"});
Object.assign(T.en,{sdwModel:"SDR model",sdwScan:"Scan servers",sdwRetry:"Restart server"});
Object.assign(T.pl.st||{},{"sdr-noapi":"SDRplay: brak SDRplay API","sdr-oldapi":"SDRplay: za stare API","sdr-novc":"Brak bibliotek Microsoft VC++","sdr-missing":"Brak serwera SDR","sdr-nodevice":"SDR: nie widzę odbiornika","sdr-busy":"SDR zajęty przez inny program","sdr-bind":"Port serwera SDR zajęty","sdr-openfail":"Serwer SDR nie wystartował","sdr-limit":"Serwer SDR zatrzymany"});
Object.assign(T.en.st||{},{"sdr-noapi":"SDRplay: API missing","sdr-oldapi":"SDRplay: API too old","sdr-novc":"Microsoft VC++ libraries missing","sdr-missing":"SDR server missing","sdr-nodevice":"SDR: receiver not found","sdr-busy":"SDR busy (another program)","sdr-bind":"SDR server port busy","sdr-openfail":"SDR server did not start","sdr-limit":"SDR server stopped"});
// pomoc do nowych błędów (pasek stanu → okno pomocy)
const h0=helpHTML;
helpHTML=function(code,lang,dir){const p=lang!=="en",RB=`<div class="row" style="gap:8px;margin-top:8px"><button class="btn" data-retry>${p?"Sprawdź ponownie":"Check again"}</button></div>`;
 const m=($("rdSdrModel")&&$("rdSdrModel").value)||"rsp1b";
 if(code==="sdr-noapi"||code==="sdr-oldapi")return (p?`<p>Odbiornik SDRplay wymaga <b>SDRplay API 3.15</b> od producenta. Program sam ponawia start co 10 s – po instalacji widmo pojawi się bez restartu.</p>`:`<p>SDRplay receivers need the <b>SDRplay API 3.15</b> from the maker. The program retries every 10 s – after installing, the scope appears without a restart.</p>`)+(p?rspPL(m.startsWith("rsp")?m:"rsp1b"):rspEN(m.startsWith("rsp")?m:"rsp1b"))+RB;
 if(code==="sdr-novc")return (p?`<ol><li>Pobierz <b>Visual C++ Redistributable (x64)</b> z oficjalnej strony Microsoft: ${a(U.vc)} (plik <code>vc_redist.x64.exe</code>).</li><li>Uruchom, zaakceptuj licencję, <b>Zainstaluj</b>.</li><li>Program sam ponowi start serwera w ciągu 10 s.</li></ol>`:`<ol><li>Download <b>Visual C++ Redistributable (x64)</b> from Microsoft: ${a(U.vc)} (<code>vc_redist.x64.exe</code>).</li><li>Run it and <b>Install</b>.</li><li>The program retries within 10 s.</li></ol>`)+RB;
 if(code==="sdr-missing")return (p?`<p>Nie ma dołączonego serwera i nie znalazłem innego, który się nadaje. Zainstaluj sTRXdr ponownie (instalator zawiera rtl_tcp i rsp_tcp).</p>`:`<p>The bundled server is missing and no suitable one was found. Reinstall sTRXdr (the installer includes rtl_tcp and rsp_tcp).</p>`)+RB;
 return h0(code,lang,dir)};
const om=window.onMsg;window.onMsg=m=>{om&&om(m);if(m.type==="sdrScan"){const p=pl(),L=[];
 const row=c=>`${c.ok?"✓":"✗"} ${c.path}${c.bundled?(p?"  (dołączony)":"  (bundled)"):""}${c.note?"  – "+c.note:""}`;
 if(m.rtl)L.push("rtl_tcp:",...(m.rtl.length?m.rtl.map(row):[p?"  brak":"  none"]));
 if(m.rsp)L.push("rsp_tcp:",...(m.rsp.length?m.rsp.map(row):[p?"  brak":"  none"]));
 L.push((p?"SDRplay API: ":"SDRplay API: ")+(m.api||(p?"nie zainstalowane":"not installed")));
 if(m.last&&m.last.path)L.push((p?"Ostatnio uruchomiony: ":"Last started: ")+m.last.path+" :"+m.last.port+(m.last.ext?(p?" (już działał)":" (already running)"):""));
 $("sdwRes").textContent=L.join("\n")}};
window.sdrWizSet=v=>{const s=$("rdSdrModel");if(s){s.value=v||"unknown";upd()}};
(window.langHooks=window.langHooks||[]).push(()=>{fillModels();upd()});
upd();
})();
