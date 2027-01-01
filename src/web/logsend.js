// SPDX-License-Identifier: GPL-3.0-only
// Wysyłanie logu do LoTW, eQSL i Club Log: pola w Ustawienia → Stacja i QRZ oraz przyciski w oknie „Eksport” (lognew.js woła lsRows).
// Serwer: logsend.go, lotw.go. QRZ Logbook ma swoje pola i przycisk w lognew.js. Test: testdata/logsend_test.js.
"use strict";
const LS=[["lotw","LoTW",1],["eqsl","eQSL",2],["club","Club Log",4]];
// lsLeft: ile łączności nie poszło jeszcze do serwisu (bez CB, jak sendable w logsend.go)
const lsLeft=(l,bit)=>(l||[]).filter(q=>!((q.out||0)&bit)&&!(q.f>=26e6&&q.f<28e6)&&!(q.band||"").startsWith("11")).length;
// lsSay: treść komunikatu po wysłaniu; t = tłumacz (lx)
const lsSay=(m,t)=>{const n=(LS.find(s=>s[0]===m.svc)||[])[1]||m.svc,p=[];
  if(m.ok)p.push(t("lsOk").replace("{n}",m.ok));
  if(m.bad)p.push(t("lsBad").replace("{n}",m.bad)+(m.why?" ("+m.why+")":""));
  if(m.code){const k="lsE_"+m.code,s=t(k);p.push((s===k||!s?t("lsE_err"):s)+(m.text?" ("+m.text+")":""))}
  return n+": "+(p.join(" · ")||t("lsNone"))};
if(typeof module!=="undefined")module.exports={lsLeft,lsSay};
else{
Object.assign(T.pl,{lsLotw:"LoTW – lokalizacja stacji z TQSL",lsEqsl:"eQSL.cc – login",lsClub:"Club Log – klucz API",lsAuto:"wysyłaj nowe same",lsAutoT:"Nowe łączności wysyłają się same minutę po zapisaniu (do LoTW paczkami co 10 minut). Starsze wyślesz przyciskiem Eksport.",
  lsPick:"— wybierz —",lsNoTqsl:"brak programu TQSL",lsNoLoc:"brak lokalizacji w TQSL",
  lsHint:"Wysyłanie logu: włącz tylko te serwisy, z których korzystasz. LoTW wymaga zainstalowanego programu TQSL z certyfikatem. Klucz Club Log: clublog.org → Settings → API → Create token. Serwis dostaje same dane łączności, bez imion i notatek.",
  gbN:"Własna baza lokatorów: {n} znaków. Zbiera się sama z FT8/FT4, PSK Reportera, QRZ, HamQTH i logu, zostaje tylko na tym komputerze i pomaga, gdy serwisy nie znają lokatora.",lsHead:"Wyślij do serwisu",lsSend:"Wyślij ({n})",lsMark:"Uznaj za wysłane",lsMarkQ:"Uznać {n} łączności za już wysłane do {s}? Nic nie zostanie wysłane. Wybierz to, gdy cały log jest już w tym serwisie.",lsSet:"włącz w Ustawienia → Stacja i QRZ",lsBusy:"Wysyłam…",lsDone:"wszystko wysłane",
  lsOk:"wysłano {n}",lsBad:"nie przyjęto {n}",lsNone:"nie ma nic do wysłania",lsE_nokey:"uzupełnij dane w Ustawienia → Stacja i QRZ",lsE_nocall:"wpisz swój znak w Ustawienia → Stacja i QRZ",lsE_net:"brak połączenia, spróbuj później",lsE_busy:"wysyłanie już trwa",lsE_auth:"złe hasło albo klucz",lsE_call:"to konto nie ma Twojego znaku",lsE_limit:"za dużo zapytań, spróbuj później",lsE_notqsl:"zainstaluj program TQSL",lsE_lotwslow:"TQSL nie odpowiada (może czeka na hasło certyfikatu)",lsE_eqsldate:"złe hasło do eQSL albo łączności sprzed daty początku konta (zmienisz ją w profilu eQSL)",lsE_lotwnone:"TQSL nic nie wysłał. Jeśli te łączności są już w LoTW, użyj „Uznaj za wysłane”",lsE_tqsl:"TQSL zgłosił błąd",lsE_save:"nie udało się zapisać logu",lsE_err:"nie wysłano"});
Object.assign(T.en,{lsLotw:"LoTW – station location from TQSL",lsEqsl:"eQSL.cc – login",lsClub:"Club Log – API token",lsAuto:"send new ones",lsAutoT:"New QSOs are sent automatically a minute after saving (to LoTW in batches every 10 minutes). Send older ones with the Export button.",
  lsPick:"— select —",lsNoTqsl:"TQSL not found",lsNoLoc:"no location in TQSL",
  lsHint:"Sending the log: turn on only the services you use. LoTW needs the TQSL program with your certificate. Club Log token: clublog.org → Settings → API → Create token. The service receives only the QSO data, without names and notes.",
  gbN:"Your own locator base: {n} call signs. It builds itself from FT8/FT4, PSK Reporter, QRZ, HamQTH and the log, stays only on this computer and helps when the services do not know a locator.",lsHead:"Send to a service",lsSend:"Send ({n})",lsMark:"Mark as sent",lsMarkQ:"Mark {n} QSOs as already sent to {s}? Nothing will be sent. Choose this if the whole log is already in that service.",lsSet:"turn on in Settings → Station & QRZ",lsBusy:"Sending…",lsDone:"everything sent",
  lsOk:"sent {n}",lsBad:"not accepted {n}",lsNone:"nothing to send",lsE_nokey:"fill in the details in Settings → Station & QRZ",lsE_nocall:"enter your call sign in Settings → Station & QRZ",lsE_net:"no connection, try again later",lsE_busy:"sending is already in progress",lsE_auth:"wrong password or token",lsE_call:"this account does not have your call sign",lsE_limit:"too many requests, try again later",lsE_notqsl:"install the TQSL program",lsE_lotwslow:"TQSL is not responding (it may be waiting for the certificate password)",lsE_eqsldate:"wrong eQSL password or QSOs older than the account start date (change it in your eQSL profile)",lsE_lotwnone:"TQSL sent nothing. If these QSOs are already in LoTW, use “Mark as sent”",lsE_tqsl:"TQSL reported an error",lsE_save:"could not save the log",lsE_err:"not sent"});
let on={},busy={},cfg={};
const fill=c=>{const s=c.logSend||{},w=c.lotw||{},l=w.locs||[],e=$("lsLoc");cfg=c;
  on={lotw:!!s.lotwLoc,eqsl:!!(s.eqslUser&&s.eqslPassSet),club:!!s.clubKeySet};
  const all=s.lotwLoc&&!l.some(x=>x.name===s.lotwLoc)?[...l,{name:s.lotwLoc}]:l;
  e.replaceChildren(new Option(lx(!w.tqsl?"lsNoTqsl":all.length?"lsPick":"lsNoLoc"),""),...all.map(x=>new Option(x.name+(x.call?" · "+x.call:""),x.name)));
  e.value=s.lotwLoc||"";$("lsEqU").value=s.eqslUser||"";$("lsEqP").placeholder=s.eqslPassSet?"••••••":"";$("lsClubS").textContent=s.clubKeySet?"✓":"";
  $("lsLotwA").checked=!!s.lotwAuto;$("lsEqA").checked=!!s.eqslAuto;$("lsClubA").checked=!!s.clubAuto;$("gbN").textContent=lx("gbN").replace("{n}",c.grids||0)};
// pierwsze wpisanie danych samo zaznacza wysyłanie nowych (jak przy kluczu QRZ)
for(const [id,a,k] of [["lsLoc","lsLotwA","lotw"],["lsEqP","lsEqA","eqsl"],["lsClubK","lsClubA","club"]])$(id).addEventListener("input",()=>{if(!on[k]&&$(id).value)$(a).checked=true});
// lsSave: pola dopisywane do „Zapisz” w v1.js; puste hasło i klucz = bez zmian
window.lsSave=lk=>{lk.LotwLoc=$("lsLoc").value;lk.LotwAuto=$("lsLotwA").checked;lk.EqslUser=$("lsEqU").value.trim();lk.EqslAuto=$("lsEqA").checked;lk.ClubAuto=$("lsClubA").checked;
  if($("lsEqP").value)lk.EqslPass=$("lsEqP").value;if($("lsClubK").value.trim())lk.ClubKey=$("lsClubK").value.trim();$("lsEqP").value=$("lsClubK").value="";return lk};
const rows=b=>{b.innerHTML=`<div class="mhead">${esc(lx("lsHead"))}</div>`+LS.map(([id,n,bit])=>{const k=lsLeft(logList,bit),z=busy[id];
  return `<div class="lsr"><b>${n}</b>`+(!on[id]?`<span class="hint">${esc(lx("lsSet"))}</span>`:z?`<span>${esc(lx("lsBusy"))} ${esc(z===true?"":z)}</span>`:!k?`<span class="hint">✓ ${esc(lx("lsDone"))}</span>`:
    `<button class="btn sm" data-s="${id}" data-w="mark">${esc(lx("lsMark"))}</button><button class="btn sm on" data-s="${id}" data-w="all">${esc(lx("lsSend").replace("{n}",k))}</button>`)+`</div>`}).join("")};
let box=null;const draw=()=>{if(box&&box.isConnected)rows(box)};
window.lsRows=w=>{box=document.createElement("div");box.id="lsBox";w.appendChild(box);rows(box);
  box.addEventListener("click",e=>{const {s,w}=e.target.dataset;if(!s)return;e.stopPropagation();const go=()=>send({cmd:"logSend",text:s,value:w});
    if(w==="all"){busy[s]=true;draw();go();return}
    const [,n,bit]=LS.find(x=>x[0]===s);askYes(lx("lsMarkQ").replace("{n}",lsLeft(logList,bit)).replace("{s}",n),go)})};
const om=window.onMsg;window.onMsg=m=>{om&&om(m);
  if(m.type==="config"&&m.config)fill(m.config);
  else if(m.type==="logChanged")setTimeout(draw,600); // lista logu dociąga się po wiadomości (panel.js)
  else if(m.type==="logSend"){if(m.all){busy[m.svc]=m.done<m.all?m.done+" / "+m.all:true}else{if(!m.auto)busy[m.svc]=false;showToast(lsSay(m,lx),!!(m.code||m.bad))}draw()}};
langHooks.push(()=>{if(cfg.logSend)setTimeout(()=>{const v=$("lsLoc").value;fill(cfg);$("lsLoc").value=v})});
}
