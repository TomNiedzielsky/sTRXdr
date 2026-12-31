// SPDX-License-Identifier: GPL-3.0-only
// Znacznik VFO przy kręceniu gałką Icoma w trybie FIX (zgłoszenie SP7ISV, IC-7610): ramki widma z radia przychodzą rzadko
// (u niego ok. 4 na sekundę), a znacznik ruszał się tylko z nimi. Tu idzie za częstotliwością z wiadomości „m” (co 0,1 s).
// W CENTER nie wolno: znacznik uciekałby ze środka, zanim przesunie się widmo. Test: testdata/vfofresh_test.js.
"use strict";
const VF_TAU=60; // ms: wygładzenie ruchu między odczytami
function vfoFreshOn(source,fam,zoom,cat){return source==="icscope"&&fam===2&&!(zoom>1)&&!!cat}
// vfoEase: następne położenie znacznika po dt ms; skok większy niż widoczny zakres = od razu
function vfoEase(cur,to,dt,span){const d=to-cur;if(Math.abs(d)>span||Math.abs(d)<1)return to;return cur+d*(1-Math.exp(-Math.max(0,dt)/VF_TAU))}
if(typeof module!=="undefined")module.exports={vfoFreshOn,vfoEase};
if(typeof window!=="undefined"&&typeof document!=="undefined"){
  let fa=0,cur=0,t0=0;
  window.vfoFeed=hz=>{fa=hz>0?hz:0};
  // vfoMark: położenie znacznika do narysowania (cv = dotychczasowe, z ramek widma)
  window.vfoMark=(cv,now)=>{
    if(!fa||!F||!vfoFreshOn(status&&status.source,F.fam,+P.zoom||1,catState&&catState.connected)){cur=0;return cv}
    cur=cur?vfoEase(cur,fa,now-t0,view.span):cv;t0=now;return cur};
}
