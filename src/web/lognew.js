// SPDX-License-Identifier: GPL-3.0-only
// Eksport logu: „tylko nowe” albo cały (3.6), oraz ptaszek „to log z QRZ” w oknie importu. Serwer: lognew.go. Import: v210.js.
"use strict";
const lnNew=l=>(l||[]).filter(q=>!q.up&&!q.exp).length;
if(typeof module!=="undefined")module.exports={lnNew};
else{
Object.assign(T.pl,{lnTest:"także te z zawodów",lnTestT:"Odznacz, a łączności z wybranymi zawodami nie pójdą na QRZ same. Wyślesz je później przyciskiem Eksport.",lnGet:"Pobierz z QRZ",lnGetT:"Pobierz cały swój log z QRZ (potrzebny klucz API). Zobaczysz podgląd, a powtórki zostaną pominięte.",lnGetW:"Pobieram log z QRZ…",lnAuto:"Wysyłaj nowe łączności na QRZ same (minutę po zapisaniu)",lnNoKey:"Najpierw wpisz klucz API QRZ Logbook: Ustawienia → Stacja i QRZ (QRZ wymaga abonamentu XML).",lnT:"Eksport logu do pliku ADIF na Pulpit",lnNew:"Tylko nowe ({n})",lnAll:"Cały log ({n})",lnH:"„Tylko nowe” to łączności, których nie ma jeszcze na QRZ ani w poprzednim takim pliku. Ten plik wgraj na QRZ. „Cały log” przyda się jako kopia.",lnZero:"Nie ma nowych łączności do eksportu.",lnQrz:"To log z QRZ: te łączności już tam są, nie wysyłaj ich ponownie"});
Object.assign(T.en,{lnTest:"contest QSOs too",lnTestT:"Untick and QSOs logged with a contest selected will not go to QRZ automatically. Send them later with the Export button.",lnGet:"Get from QRZ",lnGetT:"Download your whole log from QRZ (API key needed). You will see a preview, and duplicates are skipped.",lnGetW:"Downloading the log from QRZ…",lnAuto:"Send new QSOs to QRZ automatically (a minute after saving)",lnNoKey:"First enter the QRZ Logbook API key: Settings → Station & QRZ (QRZ requires an XML subscription).",lnT:"Export the log to an ADIF file on the Desktop",lnNew:"New only ({n})",lnAll:"Whole log ({n})",lnH:"“New only” means QSOs that are not yet on QRZ or in the previous file of this kind. Upload this file to QRZ. “Whole log” is useful as a backup.",lnZero:"There are no new QSOs to export.",lnQrz:"This is a QRZ log: these QSOs are already there, do not send them again"});
$("lgExp").onclick=()=>{
  const old=$("lnDlg");if(old)old.remove();
  const n=lnNew(logList),w=document.createElement("div");w.id="lnDlg";w.className="modal on";w.style.zIndex="90";
  w.innerHTML=`<div class="mbox" style="width:min(480px,92vw)"><div class="mhead">${esc(lx("lnT"))}</div><p class="hint">${esc(lx("lnH"))}</p>`+
    `<div style="display:flex;flex-wrap:wrap;gap:8px;justify-content:flex-end"><button class="btn" data-a="">${esc(lx("wtCancel"))}</button><button class="btn" data-a="all">${esc(lx("lnAll").replace("{n}",logList.length))}</button><button class="btn on" data-a="new">${esc(lx("lnNew").replace("{n}",n))}</button></div></div>`;
  lsRows(w.firstElementChild);const end=()=>w.remove();bgClick(w,end);
  w.addEventListener("click",e=>{const a=e.target.dataset.a;if(a===undefined)return;if(a==="new"&&!n){showToast(lx("lnZero"));return}end();if(a)send({cmd:"export",value:a})});
  w.addEventListener("keyup",e=>e.stopPropagation());w.addEventListener("keydown",e=>{e.stopPropagation();if(e.key==="Escape")end()});
  document.body.appendChild(w);w.querySelector(n?'[data-a="new"]':'[data-a="all"]').focus()};
// QRZ Logbook z kluczem API (qrzlog.go): pobranie logu do okna importu; wpisanie pierwszego klucza samo zaznacza wysyłkę
let lnHasKey=false;window.lnKey=lk=>{lnHasKey=!!lk.qrzLogKeySet};
$("lkKey").addEventListener("input",()=>{if(!lnHasKey&&$("lkKey").value.trim())$("lkAuto").checked=true});
$("logQrzBtn").onclick=async()=>{if(!lnHasKey){showToast(lx("lnNoKey"),true);return}
  const b=$("logQrzBtn");b.disabled=true;showToast(lx("lnGetW"));try{await liOpen("/api/logimport/fetch","","QRZ")}finally{b.disabled=false}};
{const l=document.createElement("label");l.id="liQrzL";l.style.cssText="display:flex;gap:8px;align-items:center;margin:8px 0";
  l.innerHTML='<input type="checkbox" id="liQrz"><span data-i="lnQrz"></span>';$("liList").before(l);l.lastChild.textContent=lx("lnQrz")}
}
