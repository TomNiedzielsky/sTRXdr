// SPDX-License-Identifier: GPL-3.0-only
// 2.2.0 (PLAN-T607 E7): RTTY 45,45 Bd / 170 Hz – osobny moduł w EMISJE (wzór: psk.js). Modem w programie (rttyx.go):
// odbiór tylko przy włączonym module, nadawanie tą samą ścieżką co PSK31 (zgoda na TX, karta TX, watchdog PTT, limit TX).
(function(){
Object.assign(T.pl,{rttyConfL:"Ustawienia radia",rttyConfT:"RTTY używa tych samych ustawień radia co PSK31 (DATA-U, modulacja z USB, pasmo 3000 Hz).",
  rttyTones:"Tony",rttyQ:"Jakość",rttySqL:"Squelch",rttySqT:"Odrzuca tekst, gdy jakość sygnału (udział energii tonów Mark/Space) jest poniżej progu. 0 = wyłączony.",
  rttyRevT:"REV – odwrócona polaryzacja (Mark ↔ Space). Normalnie w DATA-U Mark to wyższy ton (jak na RF: Mark wyżej o 170 Hz).",
  rttyUsosT:"USOS – po spacji odbiornik wraca na litery (standard). Wyłącz, gdy korespondent nadaje bez USOS.",
  rttyWait:"odbiór – kliknij środek sygnału na wodospadzie",rttyTxOn:"Nadawanie RTTY",modeOnRtty:"Moduł RTTY włączony – radio ustawione jak PSK31 (DATA-U).",
  rtty_err:"RTTY:",rttyTest:"Autotest",rttyTestT:"Sprawdza modem bez radia: tekst → modulator → demodulator.",rttyTestOk:"Autotest RTTY: OK – zdekodowano: ",rttyTestBad:"Autotest RTTY: BŁĄD – zdekodowano: ",
  rttyLog:"Do logu",rttyLogT:"Zapisz QSO z tym znakiem do logu (emisja RTTY, RST 599).",rttyLogged:"Zapisano QSO RTTY: ",rttyMacT:"Klik – wstaw makro do pola. Prawy klik – edytuj treść makra ({MY} = mój znak, {DX} = korespondent).",
  rttyMacEd:"Treść makra",rttyClr:"Wyczyść"});
Object.assign(T.en,{rttyConfL:"Radio settings",rttyConfT:"RTTY uses the same radio settings as PSK31 (DATA-U, modulation from USB, 3000 Hz passband).",
  rttyTones:"Tones",rttyQ:"Quality",rttySqL:"Squelch",rttySqT:"Drops text when the signal quality (share of Mark/Space tone energy) is below the threshold. 0 = off.",
  rttyRevT:"REV – reversed polarity (Mark <-> Space). Normally in DATA-U Mark is the higher tone (as on RF: Mark 170 Hz higher).",
  rttyUsosT:"USOS – after a space the receiver returns to letters (standard). Turn off when the other station sends without USOS.",
  rttyWait:"receiving – click the centre of a signal on the waterfall",rttyTxOn:"RTTY transmit",modeOnRtty:"RTTY module on – radio set like PSK31 (DATA-U).",
  rtty_err:"RTTY:",rttyTest:"Self-test",rttyTestT:"Checks the modem without the radio: text -> modulator -> demodulator.",rttyTestOk:"RTTY self-test: OK – decoded: ",rttyTestBad:"RTTY self-test: FAILED – decoded: ",
  rttyLog:"Log it",rttyLogT:"Save a QSO with this call to the log (mode RTTY, RST 599).",rttyLogged:"RTTY QSO logged: ",rttyMacT:"Click – insert the macro into the field. Right-click – edit the macro text ({MY} = my call, {DX} = other station).",
  rttyMacEd:"Macro text",rttyClr:"Clear"});
const SHIFT=170,TEST="CQ CQ DE SQ9TN 599 599 K";
const S={hz:+(P.rttyHz||2125),txTill:0,cur:null,curAt:0};
if(P.rttyUsos===undefined)P.rttyUsos=true;
const MAC0=[["CQ","CQ CQ CQ DE {MY} {MY} {MY} PSE K"],["599","{DX} DE {MY} UR RST 599 599 {DX} DE {MY} K"],["TU 73","{DX} DE {MY} TU 73 GL SK"]];
const macs=()=>Array.isArray(P.rttyMac)&&P.rttyMac.length===MAC0.length?P.rttyMac:MAC0;
const dx=()=>($("rttyDx").value||"").trim().toUpperCase();
const fill=t=>t.replace(/\{MY\}/g,myCall()||"").replace(/\{DX\}/g,dx()||"???");
function renderMac(){$("rttyMacros").innerHTML=macs().map((m,i)=>'<button class="btn sm" data-rm="'+i+'" data-tip="'+esc(lx("rttyMacT"))+'">'+esc(m[0])+'</button>').join("")}
$("rttyMacros").addEventListener("click",e=>{const b=e.target.closest("[data-rm]");if(!b)return;$("rttyIn").value=fill(macs()[+b.dataset.rm][1]);$("rttyIn").focus()});
$("rttyMacros").addEventListener("contextmenu",e=>{const b=e.target.closest("[data-rm]");if(!b)return;e.preventDefault();
  const m=macs().map(x=>x.slice()),i=+b.dataset.rm;askText(lx("rttyMacEd")+" ("+m[i][0]+")",m[i][1],v=>{if(v==null)return;m[i][1]=v.toUpperCase();P.rttyMac=m;save()})});
const on=()=>v1.active==="rtty";
function cfg(){send({cmd:"rttyCfg",hz:S.hz,rev:!!P.rttyRev,usos:!!P.rttyUsos,sq:(+$("rttySq").value)/100})}
function st(){tgl("rttyOn",on());$("rttyOn").textContent=lx(on()?"modOff":"modOn");tgl("rttyRev",!!P.rttyRev);tgl("rttyUsos",!!P.rttyUsos);
  $("rttySt").textContent=S.txTill>Date.now()?lx("rttyTxOn"):on()?lx("rttyWait"):lx("sstvOff");
  const mk=P.rttyRev?S.hz:S.hz+SHIFT,sp=P.rttyRev?S.hz+SHIFT:S.hz;$("rttyHz").textContent="M "+mk+" · S "+sp+" Hz"}
function setHz(lo){S.hz=Math.max(300,Math.min(2700,Math.round(lo)));P.rttyHz=S.hz;save();cfg();st()}
function bubble(kind,txt){const c=$("rttyChat"),el=document.createElement("div");el.className="cwmsg "+kind;el.innerHTML='<div class="pskt"></div>';
  el.firstChild.textContent=txt;c.appendChild(el);while(c.children.length>200)c.firstChild.remove();c.scrollTop=c.scrollHeight;return el}
function rxText(txt){txt=String(txt).replace(/[^\x20-\x7e\n]/g,"");if(!txt)return;
  if(!S.cur||Date.now()-S.curAt>6000||txt.startsWith("\n"))S.cur=bubble("rx","");S.curAt=Date.now();
  const p=S.cur.firstChild;p.textContent=(p.textContent+txt).replace(/^\n+/,"");const c=$("rttyChat");c.scrollTop=c.scrollHeight}
$("rttySq").value=P.rttySq!=null?P.rttySq:20;$("rttySqV").textContent=$("rttySq").value+" %";
let sqT=0;$("rttySq").oninput=e=>{$("rttySqV").textContent=e.target.value+" %";P.rttySq=+e.target.value;save();clearTimeout(sqT);sqT=setTimeout(cfg,200)};
$("rttyRev").onclick=()=>{P.rttyRev=!P.rttyRev;save();cfg();st()};
$("rttyUsos").onclick=()=>{P.rttyUsos=!P.rttyUsos;save();cfg();st()};
$("rttyOn").onclick=()=>{if(!canTune()){showToast(L().cat_needed,true);return}send({cmd:on()?"modeExit":"modeEnter",value:"rtty"})};
$("rttyConfBtn").onclick=()=>window.openConf&&openConf("psk31");
$("rttyTest").onclick=()=>{cfg();send({cmd:"rttyTest",text:TEST})};
$("rttyClr").onclick=()=>{$("rttyChat").innerHTML="";S.cur=null};
$("rttyLog").onclick=()=>{const c=dx();if(c&&logQSO(c,"599","599","","","","RTTY"))showToast(lx("rttyLogged")+c)};
function sendTx(){const t=$("rttyIn").value.trim();if(t)send({cmd:"rttyTx",text:t})}
$("rttySend").onclick=sendTx;$("rttyIn").addEventListener("keydown",e=>{if(e.key==="Enter"){e.preventDefault();sendTx()}});
$("rttyStop").onclick=()=>{host.stopKeyer&&host.stopKeyer();send({cmd:"rttyStop"})};
// wodospad audio 0–3 kHz (wspólny z FT8/PSK31): niebieski = Space, czerwony = Mark; klik = środek sygnału
audioWf($("rttyWf"),"rtty",()=>{const lo=S.hz,hi=S.hz+SHIFT,ms=P.rttyRev?[lo,hi]:[hi,lo];return [{hz:ms[1]-8,bw:16,col:"#4da3ff"},{hz:ms[0]-8,bw:16,col:"#ff4d3d"}]},hz=>setHz(hz-SHIFT/2),"RTTY");
const on0=window.onMsg;
window.onMsg=m=>{on0&&on0(m);
  switch(m.type){
    case "mode":st();if(m.active==="rtty"){cfg();showToast(lx("modeOnRtty"))}break;
    case "rttyRx":if(m.text)rxText(m.text);$("rttyQV").textContent=Math.round((m.q||0)*100)+" %";break;
    case "rttyTx":S.txTill=m.sec?Date.now()+m.sec*1000+1500:0;if(m.text){S.cur=null;bubble("tx",m.text);$("rttyIn").value=""}st();break;
    case "rttyTest":showToast(lx(m.ok?"rttyTestOk":"rttyTestBad")+(m.text||"-"),!m.ok);break;
    case "toast":if(m.code==="rtty_err")S.txTill=0;break;
    case "ptt":if(!(m.ptt&&m.ptt.on)&&S.txTill){S.txTill=0;st()}break;
  }};
(window.langHooks||[]).push(()=>{renderMac();st()});
renderMac();st();setInterval(()=>{if(paneVis("rtty"))st()},1000);
})();
if(typeof applyLang==="function")applyLang();
