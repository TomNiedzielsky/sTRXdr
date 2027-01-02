// SPDX-License-Identifier: GPL-3.0-only
// Makra CW (EMISJE → CW): klik = nadaj, Shift+klik = zmiana nazwy przycisku i tekstu w jednym okienku (Tomek i Jerzy SP7ISV 2.01.2027).
// Zapis P.cwMacros = [[nazwa, tekst], …], null = domyślne. Test: testdata/cwmac_test.js.
"use strict";
Object.assign(T.pl,{cwmName:"Nazwa przycisku",cwmText:"Tekst do nadania ({MY} {CALL} {RST} {GRID})"});
Object.assign(T.en,{cwmName:"Button name",cwmText:"Text to send ({MY} {CALL} {RST} {GRID})"});
const CWM_DEF=[["CQ","CQ CQ DE {MY} {MY} K"],["QRZ?","QRZ? DE {MY} K"],["5NN","{CALL} 5NN 5NN BK"],["TU","TU {CALL} 73 DE {MY} SK"],["AGN","AGN AGN"],["?","?"],["QTH","QTH {GRID} {GRID}"],["73","73 TU SK"]];
const CWM_NAME=12; // dłuższe nazwy rozpychałyby panel
function renderMacros(){$("cwMacros").innerHTML=(P.cwMacros||CWM_DEF).map((x,i)=>`<button class="btn" data-m="${i}" data-tip="${esc(x[1])} (${esc(lx("macroEd"))})">${esc(x[0])}</button>`).join("")}
function cwmSet(i,name,text){ // pusta nazwa = zostaje dotychczasowa
  const m=(P.cwMacros||CWM_DEF).slice();m[i]=[name.trim().slice(0,CWM_NAME)||m[i][0],text.toUpperCase()];P.cwMacros=m;save();renderMacros()}
function cwmEdit(i){const m=(P.cwMacros||CWM_DEF)[i];
  const w=askText(lx("cwmName"),m[1],v=>{if(v!=null)cwmSet(i,n.value,v)}),t=w.querySelector("input");
  const n=t.cloneNode();n.maxLength=CWM_NAME;n.value=m[0];
  const l=document.createElement("div");l.className="mhead";l.style.marginTop="10px";l.textContent=lx("cwmText");
  t.before(n,l);n.focus();n.select()}
$("cwMacros").addEventListener("click",e=>{const b=e.target.closest("button");if(!b)return;const i=+b.dataset.m;
  if(e.shiftKey)cwmEdit(i);else cwSend((P.cwMacros||CWM_DEF)[i][1])});
renderMacros();
if(typeof module!=="undefined")module.exports={cwmSet,cwmEdit,CWM_DEF};
