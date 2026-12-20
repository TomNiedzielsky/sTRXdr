// SPDX-License-Identifier: GPL-3.0-only
// 2.2.0: Winlink (EMISJE → WINLINK) – Pat (MIT) + ardopcf (GPL) pobierane na żądanie do %LOCALAPPDATA%\sTRXdr\winlink\.
// Skrzynka przez /api/winlink/pat/* (pośrednik do API Pat na 127.0.0.1), wiadomości w dymkach jak czat CW/PSK.
// Częstotliwość i PTT z Pat/ardopcf idą przez sTRXdr (most rigctld) – port COM zostaje tylko w sTRXdr.
Object.assign(T.pl,{wlSetup:"Ustawienia Winlink",wlPass:"Hasło Winlink",wlPassSet:"zapisane – wpisz, by zmienić",wlGrid:"Lokator",wlGw:"Bramka RMS (znak)",wlFreq:"Częstotliwość bramki (kHz)",
 wlBw:"Pasmo ARDOP",wlAudio:"Karta dźwiękowa radia",wlSave:"Zapisz",wlSaved:"Zapisano ustawienia Winlink.",wlProg:"Programy",wlGo:"Połącz",wlGoing:"Sesja trwa…",
 wlIn:"Odebrane",wlOut:"Do wysłania",wlSent:"Wysłane",wlNew:"Napisz",wlTo:"Do (znak lub e-mail)",wlSubj:"Temat",wlBody:"Treść",wlToOut:"Do wysłania ⤵",wlCancel:"Anuluj",
 wlEmpty:"(pusto)",wlLogL:"Dziennik sesji",wlPatUi:"Pełny Pat ↗",wlOff:"moduł wyłączony",wlOnSt:"gotowy",wlTx:"NADAJE",wlNeedOn:"Najpierw włącz moduł Winlink.",
 wlNeedDl:"Najpierw pobierz Pat i ardopcf (przycisk Pobierz).",wlNeedGw:"Wpisz bramkę RMS i częstotliwość w „Ustawienia Winlink”.",wlNeedTo:"Wpisz adresata i temat.",
 wlQueued:"Wiadomość czeka w „Do wysłania” – pójdzie przy najbliższym połączeniu.",wlDone:"Sesja zakończona. Odebrano wiadomości: ",wlFail:"Sesja nieudana – szczegóły w dzienniku sesji.",
 wlOffline:"Winlink: brak połączenia z programem.",wlVia:"Połączenie",wlArdop:"ARDOP (radio)",wlTelnet:"Telnet (Internet)",wlNoArdop:"sprawdź „Karta dźwiękowa radia” (np. USB Audio CODEC); Telnet działa dalej.",wlDead:"Zatrzymał się: ",
 wlGwName:"Nazwa własna",wlGwAdd:"Dodaj / Zapisz bramkę",wlGwDel:"Usuń bramkę",wlGwSel:"Zapisane bramki",wlGwSelT:"Wybierz zapisaną bramkę RMS – ustawia znak i częstotliwość",
 wlGwSaved:"Zapisano bramkę: ",wlGwDeleted:"Usunięto bramkę: ",wlGwPickDel:"Wybierz z listy bramkę do usunięcia.",wlGwBadF:"Zła częstotliwość bramki (kHz), np. 3601.5.",
 wlHint:"Opcjonalne: nic nie jest w instalatorze. Pobieranie jednorazowe z GitHub (Pat ok. 12 MB – licencja MIT, ardopcf ok. 1 MB – licencja GPL) do %LOCALAPPDATA%\\sTRXdr\\winlink. Pat i ardopcf nie otwierają portu COM: częstotliwość i PTT idą przez sTRXdr (watchdog, limit czasu TX; nadawanie musi być włączone w Ustawieniach → Nadawanie). Telnet = test przez Internet, bez nadawania. Hasło = konto na winlink.org. Polskie litery w wiadomości są zamieniane na łacińskie (Winlink: ISO-8859-1)."});
Object.assign(T.en,{wlSetup:"Winlink settings",wlPass:"Winlink password",wlPassSet:"saved – type to change",wlGrid:"Locator",wlGw:"RMS gateway (call)",wlFreq:"Gateway frequency (kHz)",
 wlBw:"ARDOP bandwidth",wlAudio:"Radio sound card",wlSave:"Save",wlSaved:"Winlink settings saved.",wlProg:"Programs",wlGo:"Connect",wlGoing:"Session running…",
 wlIn:"Inbox",wlOut:"Outbox",wlSent:"Sent",wlNew:"Compose",wlTo:"To (call or e-mail)",wlSubj:"Subject",wlBody:"Message",wlToOut:"To outbox ⤵",wlCancel:"Cancel",
 wlEmpty:"(empty)",wlLogL:"Session log",wlPatUi:"Full Pat ↗",wlOff:"module off",wlOnSt:"ready",wlTx:"TX",wlNeedOn:"Turn the Winlink module on first.",
 wlNeedDl:"Download Pat and ardopcf first (Download button).",wlNeedGw:"Enter the RMS gateway and frequency in “Winlink settings”.",wlNeedTo:"Enter the recipient and subject.",
 wlQueued:"The message waits in the outbox – it goes out on the next connection.",wlDone:"Session finished. Messages received: ",wlFail:"Session failed – see the session log.",
 wlOffline:"Winlink: no connection to the program.",wlVia:"Connection",wlArdop:"ARDOP (radio)",wlTelnet:"Telnet (Internet)",wlNoArdop:"check “Radio sound card” (e.g. USB Audio CODEC); Telnet still works.",wlDead:"Stopped: ",
 wlGwName:"Custom name",wlGwAdd:"Add / save gateway",wlGwDel:"Delete gateway",wlGwSel:"Saved gateways",wlGwSelT:"Pick a saved RMS gateway – sets the call and frequency",
 wlGwSaved:"Gateway saved: ",wlGwDeleted:"Gateway deleted: ",wlGwPickDel:"Pick the gateway to delete from the list.",wlGwBadF:"Bad gateway frequency (kHz), e.g. 3601.5.",
 wlHint:"Optional: nothing is in the installer. One-time download from GitHub (Pat about 12 MB – MIT licence, ardopcf about 1 MB – GPL licence) to %LOCALAPPDATA%\\sTRXdr\\winlink. Pat and ardopcf do not open the COM port: frequency and PTT go through sTRXdr (watchdog, TX time limit; transmit must be enabled in Settings → Transmit). Telnet = test over the Internet, no transmitting. Password = your winlink.org account. Accented letters are converted to plain Latin (Winlink: ISO-8859-1)."});
const WL={st:null,box:"in",since:0,poll:0,going:false,filled:false};
if(!P.wlVia)P.wlVia="ardop";
async function wlApi(p,opt){const r=await fetch("/api/winlink/"+p,opt);const t=await r.text();if(!r.ok)throw new Error(t.trim()||("HTTP "+r.status));try{return JSON.parse(t)}catch(e){return t}}
const wlOnNow=()=>!!(WL.st&&WL.st.on);
function wlFill(){const c=WL.st&&WL.st.conf;if(!c||WL.filled)return;WL.filled=true;
  $("wlCall").value=c.call||"";$("wlGrid").value=c.grid||"";$("wlGw").value=c.gateway||"";$("wlFreq").value=c.freq||"";$("wlBw").value=String(c.bw||500);wlAudioFill(c.audio||""); // web/wlcard.js
  $("wlPass").value="";$("wlPass").placeholder=c.passSet?lx("wlPassSet"):""}
const wlFreqN=v=>String(v||"").trim().replace(",",".");
const wlFreqOK=f=>/^\d+(\.\d+)?$/.test(f)&&+f>0;
const wlGws=()=>(WL.st&&WL.st.conf&&WL.st.conf.gateways)||[];
const wlGwText=g=>(g.name?g.name+" — ":"")+g.call+" ("+g.freq+" kHz)";
// wlGwSelFill: lista zapisanych bramek; zaznaczona ta, która odpowiada aktywnemu znakowi i częstotliwości.
function wlGwSelFill(){const sel=$("wlGwSel"),c=WL.st&&WL.st.conf||{},L=wlGws();
  const key=JSON.stringify(L)+lx("wlGwSel");if(sel.dataset.k!==key){sel.dataset.k=key;sel.innerHTML="";
    const o0=document.createElement("option");o0.value="";o0.textContent=lx("wlGwSel");sel.appendChild(o0);
    L.forEach((g,i)=>{const o=document.createElement("option");o.value=String(i);o.textContent=wlGwText(g);sel.appendChild(o)})}
  const i=L.findIndex(g=>g.call===String(c.gateway||"").toUpperCase()&&g.freq===wlFreqN(c.freq));sel.value=i<0?"":String(i);sel.hidden=!L.length}
// wlSaveGwList: zapis listy bramek; przy okazji aktywny znak/częstotliwość (wybór z listy) – pozostałe ustawienia bez zmian.
async function wlSaveGwList(L,act){const c=WL.st.conf,body={call:c.call||"",grid:c.grid||"",gateway:act?act.call:c.gateway||"",freq:act?act.freq:c.freq||"",bw:c.bw||500,audio:c.audio||"",pass:"",gateways:L};
  WL.st=await wlApi("conf",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(body)});WL.filled=false;wlRender()}
async function wlGwPick(){const g=wlGws()[+$("wlGwSel").value];if(!g||$("wlGwSel").value==="")return;
  $("wlGw").value=g.call;$("wlFreq").value=g.freq;$("wlGwName").value=g.name||"";
  try{await wlSaveGwList(wlGws(),g)}catch(e){showToast(e.message,true)}}
async function wlGwAdd(){const call=$("wlGw").value.trim().toUpperCase(),freq=wlFreqN($("wlFreq").value),name=$("wlGwName").value.trim();
  if(!call||!freq){showToast(lx("wlNeedGw"),true);return}if(!wlFreqOK(freq)){showToast(lx("wlGwBadF"),true);return}
  $("wlGw").value=call;$("wlFreq").value=freq;
  const L=wlGws().map(g=>({...g})),i=L.findIndex(g=>g.call===call&&g.freq===freq);
  if(i<0)L.push({name,call,freq});else L[i].name=name;
  try{await wlSaveGwList(L,{call,freq});showToast(lx("wlGwSaved")+wlGwText({name,call,freq}))}catch(e){showToast(e.message,true)}}
async function wlGwDel(){const v=$("wlGwSel").value,L=wlGws();if(v===""||!L[+v]){showToast(lx("wlGwPickDel"),true);return}
  const g=L[+v];try{await wlSaveGwList(L.filter((_,i)=>i!==+v));showToast(lx("wlGwDeleted")+wlGwText(g))}catch(e){showToast(e.message,true)}}
function wlRender(){const s=WL.st;if(!$("wlSt"))return;
  if(!s){$("wlSt").textContent=lx("wlOffline");return}
  const ok=v=>v?"✓":"✗";
  $("wlBins").textContent="Pat "+s.patVer+" "+ok(s.pat)+" · ardopcf "+ok(s.ardop);
  $("wlDl").hidden=s.pat&&s.ardop;$("wlDl").disabled=!!s.busy;
  $("wlProgBar").hidden=!s.busy;if(s.busy){const pc=s.total>0?Math.round(100*s.done/s.total):0;$("wlProgI").style.width=pc+"%";$("wlProgT").textContent=lx("trDling")+" "+(s.what||"")+" "+pc+"%"}
  $("wlErr").textContent=s.err||(s.on&&s.dead?lx("wlDead")+s.dead+(/ardop/.test(s.dead)?" – "+lx("wlNoArdop"):""):"");
  $("wlSt").textContent=s.tx?lx("wlTx"):s.on?(WL.going?lx("wlGoing"):lx("wlOnSt")):lx("wlOff");$("wlSt").classList.toggle("txon",!!s.tx);
  tgl("wlOn",s.on);$("wlOn").textContent=lx(s.on?"modOff":"modOn");$("wlPatUi").disabled=!s.patUrl;
  $("wlGo").disabled=!s.on||WL.going;$("wlGo").textContent=WL.going?lx("wlGoing"):lx("wlGo");
  segOn("wlVia",P.wlVia);segOn("wlBox",WL.box);wlFill();if(s)wlGwSelFill()}
function wlSched(){clearTimeout(WL.poll);if(!paneVis("winlink"))return;WL.poll=setTimeout(wlTick,WL.st&&(WL.st.busy||WL.st.on)?1000:4000)}
async function wlStatus(){try{WL.st=await wlApi("status")}catch(e){WL.st=null}wlRender()}
async function wlLogPull(){try{const j=await wlApi("log?since="+WL.since);if(!j.lines||!j.lines.length){WL.since=j.n||WL.since;return}
  WL.since=j.n;const el=$("wlLog");el.textContent=(el.textContent+"\n"+j.lines.join("\n")).trim().split("\n").slice(-400).join("\n");el.scrollTop=el.scrollHeight}catch(e){}}
async function wlTick(){await wlStatus();await wlLogPull();wlSched()}
const wlAddr=a=>Array.isArray(a)?a.map(x=>x&&x.Addr||"").join(", "):(a&&a.Addr)||"";
async function wlLoadBox(){const L0=$("wlList");if(!wlOnNow()){L0.innerHTML='<p class="hint"></p>';L0.firstChild.textContent=lx("wlNeedOn");return}
  let list=[];try{list=await wlApi("pat/mailbox/"+WL.box)}catch(e){L0.innerHTML='<p class="hint"></p>';L0.firstChild.textContent=e.message;return}
  list=(Array.isArray(list)?list:[]).sort((a,b)=>String(b.Date).localeCompare(String(a.Date)));L0.innerHTML="";
  if(!list.length){L0.innerHTML='<p class="hint"></p>';L0.firstChild.textContent=lx("wlEmpty");return}
  for(const m of list){const el=document.createElement("div");el.className="cwmsg wlmsg "+(WL.box==="in"?"rx":"tx")+(m.Unread?" unread":"");
    el.innerHTML='<small></small><div class="pskt"></div><div class="wlbody" hidden></div>';
    el.querySelector("small").textContent=String(m.Date||"").replace("T"," ").slice(0,16)+" · "+(WL.box==="in"?wlAddr(m.From):"→ "+wlAddr(m.To));
    el.querySelector(".pskt").textContent=m.Subject||"";
    el.onclick=async()=>{const b=el.querySelector(".wlbody");if(!b.hidden){b.hidden=true;return}
      try{const full=await wlApi("pat/mailbox/"+WL.box+"/"+encodeURIComponent(m.MID));b.textContent=full.Body||"";b.hidden=false}catch(e){showToast(e.message,true)}};
    L0.appendChild(el)}}
async function wlSaveConf(){const body={call:$("wlCall").value.trim(),grid:$("wlGrid").value.trim(),gateway:$("wlGw").value.trim(),freq:wlFreqN($("wlFreq").value),
  bw:+$("wlBw").value,audio:String($("wlAudio").value||"").trim(),pass:$("wlPass").value};
  try{WL.st=await wlApi("conf",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(body)});WL.filled=false;wlRender();showToast(lx("wlSaved"))}catch(e){showToast(e.message,true)}}
async function wlToggle(){if(!WL.st)return;
  if(!wlOnNow()&&!(WL.st.pat&&WL.st.ardop)){showToast(lx("wlNeedDl"),true);return}
  if(!wlOnNow()&&WL.filled&&$("wlAudio").value&&$("wlAudio").value!==(WL.st.conf||{}).audio)await wlSaveConf(); // karta z listy (np. ★ radio) zapisana przed startem ardopcf
  try{const j=await wlApi(wlOnNow()?"stop":"start",{method:"POST"});WL.st=j;if(j.fail)showToast(j.fail,true)}catch(e){showToast(e.message,true)}
  wlRender();await wlLogPull();setTimeout(wlLoadBox,800);wlSched()}
async function wlConnect(){const s=WL.st;if(!wlOnNow()){showToast(lx("wlNeedOn"),true);return}
  let u="telnet";if(P.wlVia==="ardop"){const gw=(s.conf.gateway||"").trim(),f=String(s.conf.freq||"").trim();if(!gw||!f){showToast(lx("wlNeedGw"),true);return}
    u="ardop:///"+encodeURIComponent(gw)+"?freq="+encodeURIComponent(f)}
  WL.going=true;wlRender();
  try{const j=await wlApi("pat/connect?url="+encodeURIComponent(u),{method:"POST"});showToast(lx("wlDone")+((j&&j.NumReceived)||0))}catch(e){showToast(lx("wlFail"),true)}
  finally{WL.going=false;wlRender();wlLoadBox()}}
// Winlink (Pat) koduje treść w ISO-8859-1 – polskie litery i typograficzne znaki zamieniamy na łacińskie zamiast „?”.
const wlAscii=s=>s.replace(/ł/g,"l").replace(/Ł/g,"L").replace(/[–—]/g,"-").replace(/[„”“]/g,'"').replace(/[‘’]/g,"'").normalize("NFD").replace(/[\u0300-\u036f]/g,"");
async function wlQueue(){const to=$("wlTo").value.trim(),sub=$("wlSubj").value.trim();if(!to||!sub){showToast(lx("wlNeedTo"),true);return}
  if(!wlOnNow()){showToast(lx("wlNeedOn"),true);return}
  const fd=new FormData();fd.append("to",to);fd.append("subject",wlAscii(sub));fd.append("body",wlAscii($("wlBody").value).replace(/\r?\n/g,"\r\n"));fd.append("date",new Date().toISOString().replace(/\.\d+Z$/,"Z"));
  try{await wlApi("pat/mailbox/out",{method:"POST",body:fd});showToast(lx("wlQueued"));$("wlTo").value=$("wlSubj").value=$("wlBody").value="";$("wlCompose").hidden=true;WL.box="out";segOn("wlBox","out");wlLoadBox()}
  catch(e){showToast(e.message,true)}}
if($("wlOn")){
  $("wlOn").onclick=wlToggle;$("wlAudio").onchange=wlAudioChange;$("wlSave").onclick=wlSaveConf;$("wlGo").onclick=wlConnect;
  $("wlGwSel").onchange=wlGwPick;$("wlGwAdd").onclick=wlGwAdd;$("wlGwDel").onclick=wlGwDel;
  $("wlDl").onclick=async()=>{try{const j=await wlApi("download",{method:"POST"});WL.st=j;if(j.fail)showToast(j.fail,true)}catch(e){showToast(lx("wlOffline"),true)}wlRender();wlSched()};
  $("wlVia").addEventListener("click",e=>{const b=e.target.closest("button");if(!b)return;P.wlVia=b.dataset.v;save();segOn("wlVia",P.wlVia)});
  $("wlBox").addEventListener("click",e=>{const b=e.target.closest("button");if(!b)return;WL.box=b.dataset.v;segOn("wlBox",WL.box);wlLoadBox()});
  $("wlNew").onclick=()=>{$("wlCompose").hidden=!$("wlCompose").hidden;if(!$("wlCompose").hidden)$("wlTo").focus()};
  $("wlCancel").onclick=()=>{$("wlCompose").hidden=true};$("wlQueue").onclick=wlQueue;
  $("wlPatUi").onclick=()=>{if(WL.st&&WL.st.patUrl)window.open(WL.st.patUrl,"_blank")};
  $("sideTabs").addEventListener("click",e=>{const b=e.target.closest("button");if(b&&b.dataset.v==="winlink"){wlTick().then(wlLoadBox)}});
  langHooks.push(()=>{WL.filled=false;wlRender()});
  if(P.side==="winlink")wlTick().then(wlLoadBox)}
