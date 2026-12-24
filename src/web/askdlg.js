// SPDX-License-Identifier: GPL-3.0-only
// Okienko pytania w samym programie (zamiast prompt()/confirm() przeglądarki).
// Powód (zgłoszenie Tomka 19.12): okienko przeglądarki zatrzymuje całą stronę – widmo, audio, połączenie z programem.
// Gdy ktoś dłużej wpisuje nazwę, program uznaje okno za zamknięte i się wyłącza. To okienko niczego nie zatrzymuje.
// askText(pytanie, domyślnie, cb) – cb(tekst) po OK/Enter, cb(null) po ✕/Esc; askYes(pytanie, tak, nie) – tak() po OK, nie() po ✕/Esc.
// Test: testdata/askdlg_test.js.
"use strict";
function askDlg(msg,def,input,cb,no){
  const old=document.getElementById("askDlg");if(old)old.remove();
  const w=document.createElement("div");w.id="askDlg";w.className="modal on";w.style.zIndex="90";
  w.innerHTML=`<div class="mbox" style="width:min(420px,92vw);height:auto;min-width:0;min-height:0;resize:none;display:block">`+
    `<div class="mhead" style="white-space:pre-wrap"></div>`+(input?`<input type="text" style="width:100%;box-sizing:border-box">`:"")+
    `<div style="display:flex;justify-content:flex-end;gap:8px;margin-top:10px"><button class="btn sm" data-a="no">✕</button><button class="btn sm" data-a="ok">OK</button></div></div>`;
  w.querySelector(".mhead").textContent=msg;
  const inp=w.querySelector("input");if(inp)inp.value=def==null?"":String(def);
  let done=false;const end=ok=>{if(done)return;done=true;w.remove();if(input)cb(ok?inp.value:null);else if(ok)cb();else if(no)no()};
  w.addEventListener("click",e=>{const a=e.target.dataset.a;if(a==="ok")end(true);else if(a==="no")end(false)});bgClick(w,()=>end(false)); // bgClick: windrag.js
  w.addEventListener("keyup",e=>e.stopPropagation());w.addEventListener("keydown",e=>{e.stopPropagation();if(e.key==="Enter"){e.preventDefault();end(true)}else if(e.key==="Escape"){e.preventDefault();end(false)}});
  document.body.appendChild(w);
  if(inp){inp.focus();inp.select()}else w.querySelector('[data-a="ok"]').focus();
  return w}
function askText(msg,def,cb){return askDlg(msg,def,true,cb)}
function askYes(msg,yes,no){return askDlg(msg,null,false,yes,no)}
if(typeof module!=="undefined")module.exports={askDlg,askText,askYes};
