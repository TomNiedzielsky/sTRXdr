// SPDX-License-Identifier: GPL-3.0-only
// Zakładka AUDIO: ustaw ptaszki, suwaki, przyciski segmentów, korektor i głośność według P (sam wygląd – bez zapisu i bez dźwięku).
// Używane po imporcie zestawu (zestawy.js) i po zmianie w drugim oknie sTRXdr (modwin.js; zgłoszenie Tomka 26.12: ptaszek pokazywał
// stary stan i trzeba było kliknąć dwa razy). Suwaka właśnie trzymanego myszą nie rusza. Test: testdata/dspshow_test.js.
"use strict";
function dspShow(doc,P){
  const D=P.dsp,put=(el,v)=>{if(!el||el.matches(":active"))return;if(el.type==="checkbox")el.checked=!!v;else el.value=v};
  doc.querySelectorAll("[data-k]").forEach(el=>{const v=D[el.dataset.k];if(v!==undefined)put(el,v)});
  doc.querySelectorAll("[data-seg]").forEach(el=>el.querySelectorAll("button").forEach(b=>b.classList.toggle("on",String(D[el.dataset.seg])===b.dataset.v)));
  doc.querySelectorAll("#eq input[data-eq]").forEach(el=>put(el,D.eqG[+el.dataset.eq]));
  for(const id of ["aVol","dVol"])put(doc.getElementById(id),P.aVol)}
if(typeof module!=="undefined")module.exports={dspShow};
