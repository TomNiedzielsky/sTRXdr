// SPDX-License-Identifier: GPL-3.0-only
"use strict";
// 3.1.0: okno „Regulacje 3D” – wszystkie parametry widma 3D (tabela S3PAR/S3OPT w spec3d.js) z wartością przy suwaku,
// „Zeruj” (wartości, na których testował Claude) i „Kopiuj ustawienia” (tekst do wklejenia razem ze zrzutem ekranu).
(function(){
const pl=()=>P.lang==="pl",nm=p=>pl()?p.n:p.ne;
Object.assign(T.pl,{s3vpHint:"Kropka = punkt zbiegu (w bok → stały, 2× klik → za VFO); kwadracik albo kółko myszy = głębia."});
Object.assign(T.en,{s3vpHint:"Dot = vanishing point (sideways → fixed, double-click → follows VFO); square or mouse wheel = depth."});
const st=document.createElement("style");
st.textContent="#s3Win{position:fixed;right:16px;top:120px;z-index:60;width:360px;max-height:calc(100vh - 130px);overflow-y:auto;background:var(--panel);border:1px solid var(--line);border-radius:8px;box-shadow:0 8px 30px rgba(0,0,0,.5);padding:8px 10px;font-size:12px}"+
 "#s3Win .hd{display:flex;align-items:center;gap:6px;cursor:move;margin-bottom:6px;font-weight:bold}#s3Win .hd span{flex:1}"+
 "#s3Win .r{display:grid;grid-template-columns:1fr 110px 44px;align-items:center;gap:6px;margin:2px 0;line-height:1.15}#s3Win .r input[type=range]{width:100%}"+
 "#s3Win .v{text-align:right;font-family:Consolas,'DejaVu Sans Mono',monospace}#s3Win .vh{font-size:11px;opacity:.75;margin:-2px 0 6px}#s3Win .ft{display:flex;gap:6px;margin-top:8px;position:sticky;bottom:-8px;background:var(--panel);padding:6px 0}";
document.head.appendChild(st);
let win=null;
const fmt=(p,v)=>{const d=(String(p.st).split(".")[1]||"").length;return (+v).toFixed(d)};
const val=p=>{const v=+P[p.k];return Number.isFinite(v)?v:p.d};
function setV(p,v){P[p.k]=v;if(p.k==="s3Fr"&&P.s3d){P.specFr=v;if(typeof applyLayout==="function")applyLayout()}
  if(/^s3(Sm|Gap|Edge|Ttl|Up|Down|Thr|Sig|Glue)$/.test(p.k)&&window.S3D)S3D.clearTracks();save()}
function build(){win=document.createElement("div");win.id="s3Win";
  const rows=S3PAR.filter(p=>!p.h).map(p=>`<label class="r"><span>${esc(nm(p))}</span><input type="range" data-k="${p.k}" min="${p.min}" max="${p.max}" step="${p.st}"><b class="v" data-v="${p.k}"></b></label>`).join("")+
    S3OPT.filter(p=>!p.h).map(p=>p.c?`<label class="r"><span>${esc(nm(p))}</span><input type="color" data-k="${p.k}" list="s3l_${p.k}"><datalist id="s3l_${p.k}">${p.o.map(o=>`<option value="${o[0]}">`).join("")}</datalist><b></b></label>`:
    `<label class="r"><span>${esc(nm(p))}</span><select data-k="${p.k}">${p.o.map(o=>`<option value="${o[0]}">${esc(pl()?o[1]:o[2])}</option>`).join("")}</select><b></b></label>`).join("");
  win.innerHTML=`<div class="hd"><span>${esc(pl()?"Regulacje widma 3D":"3D spectrum adjustments")}</span><button class="btn sm" data-a="x">×</button></div><div class="vp"></div><div class="vh">${esc(lx("s3vpHint"))}</div>${rows}`+
    `<div class="ft"><button class="btn sm" data-a="zero">${esc(pl()?"Zeruj":"Reset")}</button><button class="btn sm" data-a="copy">${esc(pl()?"Kopiuj ustawienia":"Copy settings")}</button></div>`;
  win.addEventListener("input",e=>{const k=e.target.dataset.k;if(!k)return;const p=S3PAR.find(x=>x.k===k);
    if(p){setV(p,+e.target.value);if(k==="s3Cx"&&P.s3CxV!=="fix"){P.s3CxV="fix";save();fill()} // suwak % działa tylko w trybie „stały”
      if(window.S3VP)S3VP.draw();win.querySelector(`[data-v="${k}"]`).textContent=fmt(p,e.target.value)}else{P[k]=e.target.value;save();if(window.S3VP)S3VP.draw()}});
  win.addEventListener("click",e=>{const a=e.target.dataset.a;if(a==="x")close();else if(a==="zero")zero();else if(a==="copy")copy()});
  let d=null;const hd=win.querySelector(".hd");
  hd.addEventListener("pointerdown",e=>{if(e.target.dataset.a)return;const r=win.getBoundingClientRect();d={x:e.clientX-r.left,y:e.clientY-r.top};hd.setPointerCapture(e.pointerId)});
  hd.addEventListener("pointermove",e=>{if(!d)return;win.style.left=Math.max(0,e.clientX-d.x)+"px";win.style.top=Math.max(0,e.clientY-d.y)+"px";win.style.right="auto"});
  hd.addEventListener("pointerup",()=>{d=null});
  document.body.appendChild(win);if(window.S3VP)S3VP.mount(win.querySelector(".vp"),()=>fill());fill()}
function fill(){if(!win)return;for(const p of S3PAR){if(p.h)continue;const v=p.k==="s3Fr"&&P.s3d?(+P.specFr||p.d):val(p);win.querySelector(`[data-k="${p.k}"]`).value=v;win.querySelector(`[data-v="${p.k}"]`).textContent=fmt(p,v)}
  for(const p of S3OPT)if(!p.h)win.querySelector(`[data-k="${p.k}"]`).value=P[p.k]||p.d}
function zero(){for(const p of S3PAR)setV(p,p.d);for(const p of S3OPT)P[p.k]=p.d;save();fill();if(window.S3VP)S3VP.draw()}
// tekst do wklejenia ze zrzutem: „Głębia=50; Siła perspektywy=0.35; …”
function text(){return "sTRXdr 3D: "+S3PAR.filter(p=>!p.h).map(p=>nm(p)+"="+fmt(p,p.k==="s3Fr"&&P.s3d?(+P.specFr||p.d):val(p))).concat(S3OPT.filter(p=>!p.h).map(p=>nm(p)+"="+(P[p.k]||p.d))).join("; ")}
function copy(){const t=text();const ok=()=>showToast(pl()?"Ustawienia 3D skopiowane – wklej je razem ze zrzutem.":"3D settings copied – paste them with the screenshot.");
  if(navigator.clipboard)navigator.clipboard.writeText(t).then(ok,()=>prompt("",t));else prompt("",t)}
function close(){if(win){win.remove();win=null}}
window.S3UI={fill,toggle:()=>{if(win)close();else build()},close,text};
langHooks.push(()=>{if(win){close();build()}});
})();
