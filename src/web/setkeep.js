// SPDX-License-Identifier: GPL-3.0-only
// Ustawienia: wpisane, jeszcze niezapisane pola nie znikają, gdy w tym czasie przyjdzie konfiguracja z programu (zgłoszenie Tomka 29.12:
// radio i moc w „Stacja i QRZ” robiły się puste przed kliknięciem „Zapisz”). Radio ma własną ochronę (fillForm w radio.js).
// app.js woła setKeep() przed obsługą wiadomości „config”, a zwróconą funkcję po niej. Test: testdata/setkeep_test.js.
"use strict";
{const KEEP={ // przycisk zapisu → pola, które zapisuje
  lkSave:["stCall","stGrid","stName","stQth","stRig","stAnt","stPwr","stWxA","stStorm","stWx","lkQrzU","lkHqU","lkAuto","lkTest","lsLoc","lsLotwA","lsEqU","lsEqA","lsClubA"],
  clSave:["clTelnet","clNode","clSummit","clHamqth","clSpothole","clAge"],
  catConn:["catPort","catBaud","catStop","catRts"],
  txApply:["txEn","txMax","txSwr","txHP","txLP"],
  remApply:["remEn","remTx","remU8","remLan","remLanPort"],
  secApply:["secMode","secUrl","secProxy","secDays","secOff"]};
const EXTRA={lkKey:"lkSave",lkQrzP:"lkSave",lkHqP:"lkSave",lsEqP:"lkSave",lsClubK:"lkSave"},edited=new Set(),
  groupOf=id=>EXTRA[id]||Object.keys(KEEP).find(k=>KEEP[k].includes(id));
const touch=e=>{const g=groupOf(e.target.id);if(g)edited.add(g)};
document.addEventListener("input",touch,true);document.addEventListener("change",touch,true);
document.addEventListener("click",e=>{const b=e.target.closest&&e.target.closest("button"),id=b&&b.id;
  if(id==="setBtn")edited.clear();else if(id==="catGo")edited.delete("catConn");else if(id==="clNodeAdd")edited.add("clSave");else if(KEEP[id])edited.delete(id)},true);
const put=([e,k,v])=>{if(e.disabled)return;
  if(e.tagName==="SELECT"&&![...e.options].some(o=>o.value===v)){const o=document.createElement("option");o.value=o.textContent=v;e.appendChild(o)}
  e[k]=v};
window.setKeep=()=>{if(!$("modal").classList.contains("on"))edited.clear(); // Ustawienia zamknięte bez zapisu = wracają zapisane wartości
  const l=[...edited].flatMap(g=>KEEP[g]).map($).filter(e=>!e.disabled).map(e=>{const k=e.type==="checkbox"?"checked":"value";return [e,k,e[k]]});
  return ()=>{l.forEach(put);if(l.length)setTimeout(()=>l.forEach(put),0)}}} // drugi raz po wxFill (wxauto.js)
