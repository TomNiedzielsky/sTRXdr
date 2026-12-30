// SPDX-License-Identifier: GPL-3.0-only
// „Ukryj widmo” (3.6.1, P.specHide, Ustawienia → Wygląd, domyślnie wył.; prośba SP7LK, FT-450D bez widma): w miejscu
// widma i wodospadu zostaje tablica zakładek (modboard.js), a jej układ jest pamiętany (P.board).
// Samo widmo nie jest wyłączane, tylko zasłonięte (#modPh, modwin.css: body.specHid). Test: testdata/spechide_test.js.
"use strict";
// boardStart: co położyć na tablicy po zmianie stanu (odczepione widmo zaczyna od pustej – decyzja Tomka 18.12)
function boardStart(state,saved,tabs){return state==="hid"&&Array.isArray(saved)?saved.filter((m,i)=>tabs.includes(m)&&saved.indexOf(m)===i):[]}
function boardState(cl){return cl.contains("specOut")?"out":cl.contains("specHid")?"hid":""}
if(typeof module!=="undefined")module.exports={boardStart,boardState};
else if(!MODV){
  Object.assign(T.pl,{specHide:"Ukryj widmo i wodospad",specHideD:"(dla radia bez widma: w tym miejscu możesz ułożyć zakładki, układ jest pamiętany)",specHidT:"Widmo jest ukryte"});
  Object.assign(T.en,{specHide:"Hide spectrum and waterfall",specHideD:"(for radios without a spectrum: place tabs here instead, the layout is remembered)",specHidT:"The spectrum is hidden"});
  const c=$("specHide"),show=()=>{c.checked=!!P.specHide;document.body.classList.toggle("specHid",!!P.specHide)};
  window.specHideSet=v=>{P.specHide=v;save();show();window.dispatchEvent(new Event("resize"))}; // po powrocie widmo mierzy się od nowa
  c.onchange=()=>specHideSet(c.checked);
  {const o=window.applyThemeMix;window.applyThemeMix=function(){o();show()}} // ustawienia wczytane z programu
  show();
}
