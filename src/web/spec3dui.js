// SPDX-License-Identifier: GPL-3.0-only
"use strict";
// 3.1.0: okno „Regulacje 3D” – wszystkie parametry widma 3D (tabela S3PAR/S3OPT w spec3d.js) z wartością przy suwaku,
// „Zeruj” (wartości domyślne) i „Kopiuj ustawienia” (tekst do wklejenia razem ze zrzutem ekranu).
// 3.2.0: opcje w grupach (S3GRP), obrazek punktu zbiegu (spec3dvp.js), zestawy Zapisz/Wczytaj/Usuń (spec3dsets.js).
(function(){
const pl=()=>P.lang==="pl",nm=p=>pl()?p.n:p.ne;
Object.assign(T.pl,{s3vpHint:"Kropka = punkt zbiegu (w bok → stały, 2× klik → za VFO); kwadracik albo kółko myszy = głębia."});
Object.assign(T.pl,{s3gDepth:"Głębia i perspektywa",s3gLook:"Obraz",s3gSt:"Stacje",s3gVfo:"VFO",s3gFx:"Siatka i efekty",
  s3Sets:"Zestawy",s3Save:"Zapisz",s3Load:"Wczytaj",s3Del:"Usuń",s3SetName:"Nazwa zestawu:",s3Saved:"Zestaw zapisany",s3Loaded:"Zestaw wczytany",s3Ro:"Gotowego zestawu nie można usunąć"});
Object.assign(T.en,{s3gDepth:"Depth and perspective",s3gLook:"Image",s3gSt:"Stations",s3gVfo:"VFO",s3gFx:"Grid and effects",
  s3Sets:"Presets",s3Save:"Save",s3Load:"Load",s3Del:"Delete",s3SetName:"Preset name:",s3Saved:"Preset saved",s3Loaded:"Preset loaded",s3Ro:"A built-in preset cannot be deleted"});
// grupy opcji w oknie (klucze spoza listy trafiają do ostatniej grupy)
const S3GRP=[["s3gDepth",["s3Depth","s3Scale","s3Rng","s3Cx","s3Cy","s3CxV","s3Drag","s3Row"]],["s3gLook",["s3Pt","s3Bri","s3Thr","s3Fr","s3Graph"]],
  ["s3gSt",["s3Ttl","s3Glue","s3Lbl","s3SmS","s3SmC","s3SmHide"]],["s3gVfo",["s3VfoC","s3VfoBw","s3VfoW","s3VfoA"]],["s3gFx",["s3Grid","s3Fx"]]];
Object.assign(T.en,{s3vpHint:"Dot = vanishing point (sideways → fixed, double-click → follows VFO); square or mouse wheel = depth."});
const st=document.createElement("style");
st.textContent="#s3Win{position:fixed;right:16px;top:120px;z-index:60;width:360px;max-height:calc(100vh - 130px);overflow-y:auto;background:var(--panel);border:1px solid var(--line);border-radius:8px;box-shadow:0 8px 30px rgba(0,0,0,.5);padding:8px 10px;font-size:12px}"+
 "#s3Win .hd{display:flex;align-items:center;gap:6px;cursor:move;margin-bottom:6px;font-weight:bold}#s3Win .hd span{flex:1}"+
 "#s3Win .r{display:grid;grid-template-columns:1fr 110px 44px;align-items:center;gap:6px;margin:2px 0;line-height:1.15}#s3Win .r input[type=range]{width:100%}"+
 "#s3Win .g{margin:8px 0 2px;padding-top:4px;border-top:1px solid var(--line);font-size:11px;letter-spacing:.06em;text-transform:uppercase;opacity:.8;font-weight:bold}"+
 "#s3Win .sets{display:flex;gap:4px;align-items:center;margin:6px 0 2px}#s3Win .sets select{flex:1;min-width:0}"+
 "#s3Win .v{text-align:right;font-family:Consolas,'DejaVu Sans Mono',monospace}#s3Win .vh{font-size:11px;opacity:.75;margin:-2px 0 6px}#s3Win .ft{display:flex;gap:6px;margin-top:8px;position:sticky;bottom:-8px;background:var(--panel);padding:6px 0}";
document.head.appendChild(st);
let win=null;
const fmt=(p,v)=>{const d=(String(p.st).split(".")[1]||"").length;return (+v).toFixed(d)};
const val=p=>{const v=+P[p.k];return Number.isFinite(v)?v:p.d};
function setV(p,v){P[p.k]=v;if(p.k==="s3Fr"&&P.s3d){P.specFr=v;if(typeof applyLayout==="function")applyLayout()}
  if(/^s3(Sm|Gap|Edge|Ttl|Up|Down|Thr|Sig|Glue)$/.test(p.k)&&window.S3D)S3D.clearTracks();save()}
function build(){win=document.createElement("div");win.id="s3Win";
  const row=p=>p.min!==undefined?`<label class="r"><span>${esc(nm(p))}</span><input type="range" data-k="${p.k}" min="${p.min}" max="${p.max}" step="${p.st}"><b class="v" data-v="${p.k}"></b></label>`:
    p.c?`<label class="r"><span>${esc(nm(p))}</span><input type="color" data-k="${p.k}" list="s3l_${p.k}"><datalist id="s3l_${p.k}">${p.o.map(o=>`<option value="${o[0]}">`).join("")}</datalist><b></b></label>`:
    `<label class="r"><span>${esc(nm(p))}</span><select data-k="${p.k}">${p.o.map(o=>`<option value="${o[0]}">${esc(pl()?o[1]:o[2])}</option>`).join("")}</select><b></b></label>`;
  const all=[...S3PAR,...S3OPT].filter(p=>!p.h),used=new Set(S3GRP.flatMap(g=>g[1])),grp=S3GRP.map(g=>[g[0],g[1].map(k=>all.find(p=>p.k===k)).filter(Boolean)]);
  grp[grp.length-1][1].push(...all.filter(p=>!used.has(p.k)));
  const rows=grp.map(([t,ps])=>`<div class="g">${esc(lx(t))}</div>`+ps.map(row).join("")).join("");
  win.innerHTML=`<div class="hd"><span>${esc(pl()?"Regulacje widma 3D":"3D spectrum adjustments")}</span><button class="btn sm" data-a="x">×</button></div><div class="vp"></div><div class="vh">${esc(lx("s3vpHint"))}</div>`+
    `<div class="sets"><b>${esc(lx("s3Sets"))}</b><select data-a="list"></select><button class="btn sm" data-a="load">${esc(lx("s3Load"))}</button><button class="btn sm" data-a="save">${esc(lx("s3Save"))}</button><button class="btn sm" data-a="del" title="${esc(lx("s3Del"))}">🗑</button></div>${rows}`+
    `<div class="ft"><button class="btn sm" data-a="zero">${esc(pl()?"Zeruj":"Reset")}</button><button class="btn sm" data-a="copy">${esc(pl()?"Kopiuj ustawienia":"Copy settings")}</button></div>`;
  win.addEventListener("input",e=>{const k=e.target.dataset.k;if(!k)return;const p=S3PAR.find(x=>x.k===k);
    if(p){setV(p,+e.target.value);if(k==="s3Cx"&&P.s3CxV!=="fix"){P.s3CxV="fix";save();fill()} // suwak % działa tylko w trybie „stały”
      if(window.S3VP)S3VP.draw();win.querySelector(`[data-v="${k}"]`).textContent=fmt(p,e.target.value)}else{P[k]=e.target.value;save();if(window.S3VP)S3VP.draw();if(window.S3D&&S3D.apply)S3D.apply()}});
  win.addEventListener("click",e=>{const a=e.target.dataset.a;if(a==="x")close();else if(a==="zero")zero();else if(a==="copy")copy();else if(a==="save")saveSet();else if(a==="load")loadSet();else if(a==="del")delSet()});
  let d=null;const hd=win.querySelector(".hd");
  hd.addEventListener("pointerdown",e=>{if(e.target.dataset.a)return;const r=win.getBoundingClientRect();d={x:e.clientX-r.left,y:e.clientY-r.top};hd.setPointerCapture(e.pointerId)});
  hd.addEventListener("pointermove",e=>{if(!d)return;win.style.left=Math.max(0,e.clientX-d.x)+"px";win.style.top=Math.max(0,e.clientY-d.y)+"px";win.style.right="auto"});
  hd.addEventListener("pointerup",()=>{d=null});
  document.body.appendChild(win);if(window.S3VP)S3VP.mount(win.querySelector(".vp"),()=>fill());fillSets();fill()}
// ---- zestawy (spec3dsets.js) ----
const sets=()=>P.s3Sets&&typeof P.s3Sets==="object"?P.s3Sets:(P.s3Sets={});
function fillSets(sel){const l=win&&win.querySelector('[data-a="list"]');if(!l)return;const cur=sel||l.value;
  l.innerHTML=s3SetNames(sets()).map(n=>`<option>${esc(n)}</option>`).join("");if(cur&&s3SetNames(sets()).includes(cur))l.value=cur}
function snap(){const o=s3Snap(P,S3D0);if(P.s3d&&+P.specFr)o.s3Fr=+P.specFr;return o}
function saveSet(){const d=new Date(),def=d.toISOString().slice(0,16).replace("T"," ")+" UTC";askText(lx("s3SetName"),def,v=>{const n=(v||"").trim().slice(0,40);
  if(!n)return;if(n in S3SETS0){showToast(lx("s3Ro"),true);return}sets()[n]=snap();save();fillSets(n);showToast(lx("s3Saved")+": "+n)})}
function loadSet(){const n=win.querySelector('[data-a="list"]').value,set=S3SETS0[n]||sets()[n];if(!set)return;s3Load(P,set,S3D0);
  if(P.s3d&&+set.s3Fr){P.specFr=+set.s3Fr;if(typeof applyLayout==="function")applyLayout()}
  if(window.S3D)S3D.clearTracks();save();fill();if(window.S3VP)S3VP.draw();if(window.S3D&&S3D.apply)S3D.apply();showToast(lx("s3Loaded")+": "+n)}
function delSet(){const n=win.querySelector('[data-a="list"]').value;if(n in S3SETS0){showToast(lx("s3Ro"),true);return}
  if(!(n in sets()))return;askYes(lx("s3Del")+": "+n+"?",()=>{delete sets()[n];save();fillSets()})}
function fill(){if(!win)return;for(const p of S3PAR){if(p.h)continue;const v=p.k==="s3Fr"&&P.s3d?(+P.specFr||p.d):val(p);win.querySelector(`[data-k="${p.k}"]`).value=v;win.querySelector(`[data-v="${p.k}"]`).textContent=fmt(p,v)}
  for(const p of S3OPT)if(!p.h)win.querySelector(`[data-k="${p.k}"]`).value=P[p.k]||p.d}
function zero(){for(const p of S3PAR)setV(p,p.d);for(const p of S3OPT)P[p.k]=p.d;save();fill();if(window.S3VP)S3VP.draw();if(window.S3D&&S3D.apply)S3D.apply()}
// tekst do wklejenia ze zrzutem: „Głębia=50; Siła perspektywy=0.35; …”
function text(){return "sTRXdr 3D: "+S3PAR.map(p=>nm(p)+"="+fmt(p,p.k==="s3Fr"&&P.s3d?(+P.specFr||p.d):val(p))).concat(S3OPT.map(p=>nm(p)+"="+(P[p.k]||p.d))).join("; ")}
function copy(){const t=text();const ok=()=>showToast(pl()?"Ustawienia 3D skopiowane – wklej je razem ze zrzutem.":"3D settings copied – paste them with the screenshot.");
  if(navigator.clipboard)navigator.clipboard.writeText(t).then(ok,()=>askText("",t,()=>{}));else askText("",t,()=>{})}
function close(){if(win){win.remove();win=null}}
window.S3UI={fill,toggle:()=>{if(win)close();else build()},close,text};
langHooks.push(()=>{if(win){close();build()}});
})();
