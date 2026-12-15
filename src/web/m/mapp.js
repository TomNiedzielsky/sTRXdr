"use strict";
// SPDX-License-Identifier: GPL-3.0-only
// sTRXdr – dodatki dla aplikacji Android (most window.STRXApp). W zwykłej przeglądarce nic nie robi.
// Natywna aplikacja przejmuje: odsłuch (usługa w tle, działa przy wygaszonym ekranie), PTT (natywny mikrofon – bez HTTPS),
// krok strojenia (wspólny z Android Auto i zegarkiem), język, motyw i „nie wygaszaj ekranu”. Widmo, DX, log – bez zmian (m.js).
(function(){
const A=window.STRXApp;if(!A)return;
document.documentElement.classList.add("app");
const AT={pl:{pttVol:"PTT pod przyciskiem głośności",prof:"Profile",disc:"Rozłącz"},en:{pttVol:"PTT on the volume button",prof:"Profiles",disc:"Disconnect"},
 de:{pttVol:"PTT mit der Lautstärketaste",prof:"Profile",disc:"Trennen"},ar:{pttVol:"PTT بزر الصوت",prof:"الملفات",disc:"قطع الاتصال"},
 ru:{pttVol:"PTT кнопкой громкости",prof:"Профили",disc:"Отключить"},it:{pttVol:"PTT con il tasto volume",prof:"Profili",disc:"Disconnetti"},
 fr:{pttVol:"PTT avec la touche volume",prof:"Profils",disc:"Déconnecter"},es:{pttVol:"PTT con el botón de volumen",prof:"Perfiles",disc:"Desconectar"},
 pt:{pttVol:"PTT no botão de volume",prof:"Perfis",disc:"Desconectar"}};
const at=k=>(AT[S.lang]||AT.en)[k]||AT.en[k];
Object.assign(AT.pl,{updAuto:"Sprawdzaj przy starcie",updAsk:"Jest wersja {v} – zainstalować?",updYes:"Tak",updLater:"Później",updSkip:"Pomiń tę wersję"});
Object.assign(AT.en,{updAuto:"Check at startup",updAsk:"Version {v} is available – install?",updYes:"Yes",updLater:"Later",updSkip:"Skip this version"});
// język i motyw z aplikacji (aplikacja = źródło prawdy, zmiany z panelu wracają do aplikacji)
{const q=new URLSearchParams(location.search);const l=q.get("lang"),th=q.get("theme");
 if(l&&l!==S.lang&&MLANGS.some(x=>x[0]===l)){S.lang=l;save();$("langSel").value=l;texts()}
 if(th&&th!==S.theme){S.theme=th;save();document.documentElement.dataset.theme=th}}
$("langSel").addEventListener("change",()=>{A.lang(S.lang);appTexts()});
$("themeBtn").addEventListener("click",()=>A.theme(S.theme));
// połączenie panelu: bez dźwięku (dźwięk odbiera usługa natywna), pauza w tle (oszczędność danych)
let updAsked=false;
hello=function(){send({cmd:"hello",role:"phone",audio:false,codec:1,lite:true,maxFps:15,name:"sTRXdr Android – panel"});
  if(!updAsked&&S.updAuto!==false){updAsked=true;setTimeout(()=>send({cmd:"updInfo"}),5000)}}; // 3.0.3 (t995u): nowy APK z latest.json
window.onUpdInfo=function(m){const a=m.android||{};if(S.updAuto===false||!a.url||!UpdAsk.newer(a.version,A.version()))return;
  UpdAsk.ask(a.version,{ask:at("updAsk"),yes:at("updYes"),later:at("updLater"),skip:at("updSkip")},()=>{location.href=a.url})};
const _connect=connect;let paused=false;connect=function(){if(!paused)_connect()};
window.__appVis=function(v){paused=!v;if(!v){try{ws&&ws.close()}catch(e){}}else if(!ws||ws.readyState>1)_connect()};
// odsłuch
S.audio=A.isAudio();S.vol=A.getVol();S.u8=A.getU8();$("vol").value=S.vol;showVol();$("u8").checked=S.u8;renderAudio();
setAudio=async function(on){S.audio=!!on;A.audio(S.audio);renderAudio()};
$("vol").oninput=e=>{S.vol=+e.target.value;showVol();save();A.vol(S.vol)};
$("u8").onchange=e=>{S.u8=e.target.checked;save();A.codec(S.u8)};
// PTT: przytrzymanie przycisku na ekranie → natywny kontroler (beat, mikrofon, watchdog); bez wymogu HTTPS
micWarm=function(){return null};
const _tr=txReason;txReason=function(){const r=_tr();return r===t("https")?"":r};
press=function(){if(held)return;const r=txReason();if(r){toast(r,true);return}held=true;$("ptt").classList.add("on");if(!A.ptt(true)){held=false;$("ptt").classList.remove("on")}};
release=function(why){if(!held)return;held=false;A.ptt(false);$("ptt").classList.remove("on")};
const _op=onPTT;onPTT=function(p){if(p&&p.on&&p.owner&&p.owner===A.clientId())p=Object.assign({},p,{owner:myId});_op(p)};
$("micPerm").onclick=()=>A.micPerm();
// krok strojenia: lista aplikacji (wspólna z Android Auto i zegarkiem), dwa rzędy
const fmtSt=v=>+v>=1000?(+v/1000)+"k":String(v);
$("stepSeg").innerHTML=JSON.parse(A.steps()).map(v=>'<button data-v="'+v+'">'+fmtSt(v)+'</button>').join("");
function setStepUI(v){S.step=String(v);save();$("stepSeg").querySelectorAll("button").forEach(b=>b.classList.toggle("on",b.dataset.v===S.step));$("kstep").textContent=(+v>=1000?(+v/1000)+" kHz":v+" Hz")}
setStepUI(A.getStep());
$("stepSeg").addEventListener("click",e=>{const b=e.target.closest("button");if(b){A.step(+b.dataset.v);setStepUI(b.dataset.v)}});
// menu: nie wygaszaj ekranu (natywnie), PTT pod głośnością, profile / rozłącz
$("keepOn").checked=A.getKeepOn();$("keepOn").onchange=e=>{S.keepOn=false;save();A.keepOn(e.target.checked)};
{const r=document.createElement("div");r.className="row";r.innerHTML='<label><input type="checkbox" id="pttVol"> <span id="pttVolL"></span></label>';
 $("keepOn").closest(".row").after(r);$("pttVol").checked=A.getPttVol();$("pttVol").onchange=e=>A.pttVol(e.target.checked)}
{const r=document.createElement("div");r.className="row";r.innerHTML='<label><input type="checkbox" id="updAutoA"> <span id="updAutoAL"></span></label>';
 $("pttVol").closest(".row").after(r);$("updAutoA").checked=S.updAuto!==false;$("updAutoA").onchange=e=>{S.updAuto=e.target.checked;save()}}
$("logout").onclick=()=>{release("logout");A.disconnect()};
{const b=document.createElement("button");b.className="btn";b.id="profB";$("logout").before(b);b.onclick=()=>{release("prof");A.profiles()}}
function appTexts(){$("pttVolL").textContent=at("pttVol");$("updAutoAL").textContent=at("updAuto");$("profB").textContent="☰ "+at("prof");$("logoutL").textContent=at("disc")}
const _tx=texts;texts=function(){_tx();appTexts()};appTexts();
$("ver").textContent="sTRXdr Android "+A.version();
const _os=onStatus;onStatus=function(){_os();$("ver").textContent="sTRXdr "+(status&&status.version||"")+" · Android "+A.version()};
// zdarzenia z aplikacji
window.STRXAppEv=function(e){switch(e.t){
 case "step":setStepUI(e.d);break;
 case "audio":S.audio=e.d==="true";renderAudio();break;
 case "buf":$("aInfo").textContent=e.d+" ms · "+(S.u8?"ADPCM 8k":"PCM 16k");break;
 case "mic":$("micLvl").style.width=Math.max(0,Math.min(100,(+e.d+60)/60*100))+"%";break;
 case "ptt":if(e.d==="false"&&held){held=false;$("ptt").classList.remove("on")}if(e.d==="false")$("micLvl").style.width="0";break;
 case "tx":case "txCut":case "connErr":if(e.msg)toast(e.msg,true);break;
}};
const st=document.createElement("style");st.textContent=".app .ctl{grid-template-columns:156px 1fr}.app .knob{width:150px;height:150px}.app .kdot{width:14px;height:14px;margin-left:-7px;top:10px;transform-origin:7px 65px}.app #stepSeg{flex-wrap:wrap}.app #stepSeg button{flex:1 0 24%;border-top:1px solid var(--line)}.app #stepSeg button:nth-child(-n+4){border-top:0}.app #stepSeg button:nth-child(5){border-left:0}@media (orientation:landscape) and (max-height:520px){.app .ctl{grid-template-columns:96px 1fr}.app .knob{width:90px;height:90px}.app .kdot{transform-origin:7px 35px}}";
document.head.appendChild(st);
})();
