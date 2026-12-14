// SPDX-License-Identifier: GPL-3.0-only
// 2.0.0: PSK31 – wodospad audio z klikiem (częstotliwość RX/TX), AFC, czat, makra, nadawanie z pola.
(function(){
Object.assign(T.pl,{pskConfL:"Ustawienia PSK31",pskFreqL:"Częstotliwość audio",pskLvl:"Sygnał",psk_err:"PSK31:",modeOnPsk:"Moduł PSK31 włączony – radio ustawione wg „Ustawienia PSK31”.",
  pskTxOn:"Nadawanie PSK31",pskWait:"odbiór – kliknij sygnał na wodospadzie",pskSqL:"Squelch SNR",pskSqT:"Odrzuca tekst, gdy stosunek sygnał/szum jest poniżej progu (0 = tylko blokada szumu i nośnej).",pskAll:"pokaż wszystko",pskAllT:"Pokaż także linie ze zdekodowanych losowych znaków (szare). Domyślnie są ukryte.",pskJunk:"szum",pskImdIns:"UR IMD",pskImdInsT:"Wstaw raport IMD do pola nadawania (np. UR IMD -26dB)."});
Object.assign(T.en,{pskConfL:"PSK31 settings",pskFreqL:"Audio frequency",pskLvl:"Signal",psk_err:"PSK31:",modeOnPsk:"PSK31 module on – radio set by “PSK31 settings”.",
  pskTxOn:"PSK31 transmit",pskWait:"receiving – click a signal on the waterfall",pskSqL:"Squelch SNR",pskSqT:"Drops decoded text when the signal-to-noise ratio is below the threshold (0 = only noise/carrier blocking).",pskAll:"show all",pskAllT:"Also show lines of decoded random characters (greyed). Hidden by default.",pskJunk:"noise",pskImdIns:"UR IMD",pskImdInsT:"Insert an IMD report into the TX field (e.g. UR IMD -26dB)."});
const S={hz:+(P.pskHz||1500),pend:"",baud:+(P.pskBaud||31.25),txTill:0,cur:null,curAt:0,curT:"",rxAt:0,imd:null};
// 2.0.5: SNR na żywo, IMD – ostatnia wiarygodna wartość (tylko z idle); brak = „--”
function showPskMeters(snr,imd){
  const s=snr>0?("SNR "+Math.round(snr)+" dB"):"SNR --";
  let i="IMD --",cls="";
  if(imd!=null&&isFinite(+imd)){const v=Math.round(+imd);i="IMD "+v+" dB";cls=v<=-25?"ok":v<=-20?"warn":"bad";S.imd=v}
  else S.imd=null;
  $("pskLvlV").innerHTML=s+"  "+(cls?`<span class="pskImd ${cls}">${i}</span>`:i);
  const b=$("pskImdBtn");if(b)b.disabled=S.imd==null}
$("pskImdBtn").onclick=()=>{if(S.imd==null)return;$("pskIn").value=($("pskIn").value+" UR IMD "+S.imd+"dB").trim();$("pskIn").focus()};

const MAC=[["CQ","CQ CQ CQ DE {MY} {MY} {MY} PSE K"],["ANS","{DX} DE {MY} {MY} K"],["RST","{DX} DE {MY} UR RST 599 599 NAME {NAME} QTH {QTH} HW? {DX} DE {MY} K"],["73","{DX} DE {MY} TNX QSO 73 GL SK"]];
function fill(t){const st=(serverCfg&&serverCfg.station)||{};return t.replace(/\{MY\}/g,myCall()||"").replace(/\{DX\}/g,($("pskDx").value||"").trim().toUpperCase()||"???").replace(/\{NAME\}/g,(st.name||"").toUpperCase()).replace(/\{QTH\}/g,(st.qth||"").toUpperCase())}
$("pskMacros").innerHTML=MAC.map((m,i)=>`<button class="btn sm" data-pm="${i}">${m[0]}</button>`).join("");
$("pskMacros").addEventListener("click",e=>{const b=e.target.closest("[data-pm]");if(!b)return;$("pskIn").value=fill(MAC[+b.dataset.pm][1]);$("pskIn").focus()});
function on(){return v1.active==="psk31"}
function st(){tgl("pskOn",on());$("pskOn").textContent=lx(on()?"modOff":"modOn");$("pskSt").textContent=S.txTill>Date.now()?lx("pskTxOn"):on()?lx("pskWait"):lx("sstvOff");
  segOn("pskBaud",String(S.baud));$("pskHz").textContent=Math.round(S.hz)+" Hz"}
// czat w dymkach: moje po prawej, odbierane po lewej ze znakiem nad dymkiem; linie ze „śmieci” szare/ukryte (przełącznik „pokaż wszystko”)
const CALLRE=/^\d?[A-Z]{1,2}\d{1,2}[A-Z]{1,4}(\/[A-Z0-9]{1,4})?$/;
function callOf(s){const w=s.toUpperCase().split(/[^A-Z0-9\/]+/).filter(Boolean),i=w.indexOf("DE");if(i>=0&&w[i+1]&&CALLRE.test(w[i+1]))return w[i+1];return w.find(x=>CALLRE.test(x))||""}
function bubble(kind){const c=$("pskChat"),el=document.createElement("div");el.className="cwmsg "+kind;
  if(kind==="rx"){el.innerHTML='<div class="pskfrom mini mono"></div><div class="pskt"></div>'}else el.innerHTML='<div class="pskt"></div>';
  c.appendChild(el);while(c.children.length>200)c.firstChild.remove();return el}
// 2.0.4: dymek powstaje dopiero z sensownego tekstu (nie ze szumu); bez etykiety „?”, gdy nie ma znaku
const pskSensible=t=>window.pskSensible?window.pskSensible(t):true;
function rxText(txt){S.rxAt=Date.now();
  txt=String(txt).replace(/[^\x20-\x7e\n]/g,""); // tylko drukowalne ASCII (serwer już filtruje – druga linia obrony)
  const parts=txt.split(/\n/);
  parts.forEach((seg,i)=>{if(i>0){S.cur=null;S.pend=""}if(!seg)return;
    if(Date.now()-S.curAt>6000){S.cur=null;S.pend=""}
    S.curAt=Date.now();
    if(!S.cur){S.pend=(S.pend+seg).slice(-300);
      const ok=pskSensible(S.pend);if(!ok&&!P.pskAll)return;
      S.cur=bubble("rx");S.curT=S.pend;S.pend=""}else S.curT+=seg;
    S.cur.querySelector(".pskt").textContent=S.curT;S.cur.querySelector(".pskfrom").textContent=callOf(S.curT);
    S.cur.classList.toggle("junk",!pskSensible(S.curT))});
  const c=$("pskChat");c.scrollTop=c.scrollHeight}
function txText(txt){S.cur=null;const el=bubble("tx");el.querySelector(".pskt").textContent=txt;const c=$("pskChat");c.scrollTop=c.scrollHeight}
function showAll(v){P.pskAll=!!v;save();$("pskChat").classList.toggle("all",!!v);tgl("pskAll",!!v)}
$("pskAll").onclick=()=>showAll(!P.pskAll);showAll(!!P.pskAll);
let sqT=0;function sqSend(){send({cmd:"pskSq",sq:+$("pskSq").value})}
// 2.0.4: nowa skala SNR (kanały boczne) – nowy klucz, domyślnie 6 dB
$("pskSq").value=P.pskSq2!=null?P.pskSq2:6;$("pskSqV").textContent=$("pskSq").value+" dB";
$("pskSq").oninput=e=>{$("pskSqV").textContent=e.target.value+" dB";P.pskSq2=+e.target.value;save();clearTimeout(sqT);sqT=setTimeout(sqSend,200)};
function setHz(hz){S.hz=Math.max(200,Math.min(2900,Math.round(hz)));P.pskHz=S.hz;save();send({cmd:"pskFreq",hz:S.hz});showPskMeters(0,null);st()}
$("pskOn").onclick=()=>{if(!canTune()){showToast(L().cat_needed,true);return}send({cmd:on()?"modeExit":"modeEnter",value:"psk31"})};
$("pskConfBtn").onclick=()=>window.openConf&&openConf("psk31");
$("pskBaud").addEventListener("click",e=>{const b=e.target.closest("button");if(!b)return;S.baud=+b.dataset.v;P.pskBaud=S.baud;save();send({cmd:"pskBaud",baud:S.baud});st()});
function sendTx(){const t=$("pskIn").value.trim();if(!t)return;send({cmd:"pskTx",text:t})}
$("pskSend").onclick=sendTx;$("pskIn").addEventListener("keydown",e=>{if(e.key==="Enter"){e.preventDefault();sendTx()}});
$("pskStop").onclick=()=>{host.stopKeyer&&host.stopKeyer();send({cmd:"pskStop"})};
// wodospad audio 0–3 kHz (jak FT8), klik = częstotliwość odbioru i nadawania
audioWf($("pskWf"),"psk31",()=>[{hz:S.hz-16,bw:32,col:"#ff4d3d"}],hz=>setHz(hz),"RX/TX"); // 2.2.0: wspólny wodospad (v1.js)
const on0=window.onMsg;
window.onMsg=m=>{on0&&on0(m);
  switch(m.type){
    case "mode":st();if(m.active==="psk31"){send({cmd:"pskBaud",baud:S.baud});send({cmd:"pskFreq",hz:S.hz});sqSend();showToast(lx("modeOnPsk"))}break;
    case "pskRx":if(m.text)rxText(m.text);if(m.freq&&Math.abs(m.freq-S.hz)>=1){S.hz=m.freq;$("pskHz").textContent=Math.round(S.hz)+" Hz"}showPskMeters(m.snr,m.imd);break;
    case "pskTx":S.txTill=m.sec?Date.now()+m.sec*1000+1500:0;if(m.text){txText(m.text);$("pskIn").value=""}st();break;
    case "toast":if(m.code==="psk_err")S.txTill=0;break;
    case "ptt":if(!(m.ptt&&m.ptt.on)&&S.txTill){S.txTill=0;st()}break;
  }};
st();setInterval(st,1000);
})();
if(typeof applyLang==="function")applyLang(); // 2.0.0: słownik PSK dopisany po pierwszym applyLang
