// SPDX-License-Identifier: GPL-3.0-only
// ft4tab.js (3.2.0): zakładka FT4 w EMISJE. FT4 używa tego samego panelu co FT8 (lista, wodospad, CQ, Auto TX, makra) –
// treść panelu jest przenoszona między #pane-ft8 i #pane-ft4 (te same elementy i identyfikatory), a moduł to "ft4"
// (serwer: ten sam silnik, sloty 7,5 s, częstotliwość FT4 pasma przy włączeniu).
let ftMode="ft8"; // która zakładka (FT8/FT4) trzyma teraz treść panelu
const isFT=m=>m==="ft8"||m==="ft4";
function ftName(){return ftMode.toUpperCase()}
// ftPick: zakładka FT8/FT4, która ma pokazać panel (widoczna w prawym panelu albo na tablicy); "" = żadna
function ftPick(vis){return vis("ft4")&&!vis("ft8")?"ft4":vis("ft8")&&!vis("ft4")?"ft8":""}
if(typeof module!=="undefined")module.exports={ftPick,isFT};
else{
  function ftMove(m){if(m===ftMode)return;const from=$("pane-"+ftMode),to=$("pane-"+m);if(!from||!to)return;
    while(from.firstChild)to.appendChild(from.firstChild);ftMode=m;ftTitle()}
  window.ftTitle=function(){const t=$("ft8Title");if(t)t.textContent=ftName();
    const on=typeof v1!=="undefined"&&v1.active===ftMode,b=$("ft8On");if(b){b.classList.toggle("on",on);b.textContent=lx(on?"modOff":"modOn")}};
  const sync=()=>{const m=ftPick(paneVis);if(m)ftMove(m)};
  window.addEventListener("DOMContentLoaded",()=>{
    if(typeof MODV!=="undefined"&&MODV)return;
    new MutationObserver(sync).observe(document.body,{subtree:true,attributes:true,attributeFilter:["class"],childList:true});sync()});
}
