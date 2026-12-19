// SPDX-License-Identifier: GPL-3.0-only
// Wartości przy suwakach (19.12, prośba Tomka): suwak z atrybutem data-slv dostaje obok liczbę z jednostką.
// Rodzaje: pct (%), num (poziom bez jednostki), db (dB ze znakiem), vfo (wielkość cyfr VFO-A/B w px).
// Pole <b class="slv"> zaraz za suwakiem (jak w HTML) albo tworzone tutaj. Odświeżanie: przy ruchu suwaka
// i co 0,5 s (wartości ustawiane z radia nie wysyłają zdarzeń). Ukryty suwak = ukryta wartość (miejsce zostaje).
// Test: testdata/slval_test.js.
"use strict";
function slvText(kind,v){
  v=+v;if(!Number.isFinite(v))return "";
  if(kind==="pct")return v+"%";
  if(kind==="db")return (v>0?"+":"")+v+" dB";
  if(kind==="vfo"&&typeof vfoSizes==="function"){const z=vfoSizes(v);return z.fA+"/"+z.fB+" px"}
  return String(v);
}
if(typeof document!=="undefined"&&typeof module==="undefined"){
  const box=el=>{let b=el.nextElementSibling;if(!b||!b.classList.contains("slv")){b=document.createElement("b");b.className="mono slv";el.after(b)}return b};
  const paint=el=>{const b=box(el),t=slvText(el.dataset.slv,el.value);if(b.textContent!==t)b.textContent=t;
    const vis=el.style.display==="none"?"hidden":"";if(b.style.visibility!==vis)b.style.visibility=vis};
  const all=()=>document.querySelectorAll("input[type=range][data-slv]").forEach(paint);
  document.addEventListener("input",e=>{if(e.target.dataset&&e.target.dataset.slv)paint(e.target)});
  setInterval(all,500);setTimeout(all,0);
}
if(typeof module!=="undefined")module.exports={slvText};
