// SPDX-License-Identifier: GPL-3.0-only
// Kanały CB na 11 m (prośba Tomka 23.12, pomysł IS0FVE): przycisk „CB ▾” pod pasmami VFO-A otwiera listę 40 kanałów i zakresy
// obok (po 40 kanałów, najwyższy ucięty przed 10 m). „Zera” = Polska (kanał 1 = 26,960 MHz), „piątki” = świat (26,965). Klik stroi VFO-A; emisji nie zmienia.
// Zakresy opisane częstotliwością, bo litery (A, B, C…) znaczą co innego w różnych radiach CB. Test: testdata/cb11_test.js.
"use strict";
// kanały 1–40 zakresu podstawowego w kHz („piątki”); 23–25 nie idą po kolei – tak jest w normie
const CB40=[26965,26975,26985,27005,27015,27025,27035,27055,27065,27075,27085,27105,27115,27125,27135,27155,27165,27175,27185,27205,
  27215,27225,27255,27235,27245,27265,27275,27285,27295,27305,27315,27325,27335,27345,27355,27365,27375,27385,27395,27405];
const CB_BANDS=[-3,-2,-1,0,1,2]; // 0 = podstawowy; sąsiedni zakres = 450 kHz dalej
const CB_END=28000000; // od 28,000 MHz zaczyna się pasmo amatorskie 10 m – lista się przed nim kończy (decyzja Tomka 23.12)
const cbHz=(ch,band,zero)=>(CB40[ch-1]+450*band-(zero?5:0))*1000;
// cbList: numery kanałów zakresu (najwyższy zakres jest krótszy – tylko poniżej 10 m)
const cbList=(band,zero)=>CB40.map((_,i)=>i+1).filter(c=>cbHz(c,band,zero)<CB_END);
// cbFind: częstotliwość → {ch, band} albo null, gdy to nie jest środek kanału
function cbFind(hz,zero){for(const b of CB_BANDS)for(const c of cbList(b,zero))if(cbHz(c,b,zero)===hz)return {ch:c,band:b};return null}
if(typeof module!=="undefined")module.exports={CB40,CB_BANDS,cbHz,cbList,cbFind};
else window.addEventListener("DOMContentLoaded",()=>{
  if(MODV)return;
  Object.assign(T.pl,{cbT:"Kanały CB (11 m)",cbBtnT:"Lista kanałów CB na 11 m (VFO-A)",cbZ:"Zera – Polska",cbF:"Piątki – świat",cbBase:"zakres podstawowy CB"});
  Object.assign(T.en,{cbT:"CB channels (11 m)",cbBtnT:"List of CB channels on 11 m (VFO-A)",cbZ:"Zeros – Poland",cbF:"Fives – worldwide",cbBase:"standard CB band"});
  const b=document.createElement("button");b.className="btn sm";b.id="cbBtn";b.textContent="CB ▾";b.dataset.ti="cbBtnT";$("raSeg").parentNode.appendChild(b);
  let win=null,band=0,last="";
  const zero=()=>typeof P.cbZero==="boolean"?P.cbZero:P.lang==="pl"; // bez wyboru użytkownika: po polsku zera
  const mhz=hz=>{const s=(hz/1e6).toFixed(3);return P.lang==="en"?s:s.replace(".",",")};
  function draw(){const z=zero(),on=cbFind(curVfo(),z);last=curVfo()+"";
    win.innerHTML=`<div class="hd"><b>${esc(lx("cbT"))}</b><span class="sp"></span><button class="btn sm" data-x="1">✕</button></div>`+
      `<div class="seg sm">${[[1,"cbZ"],[0,"cbF"]].map(([v,k])=>`<button data-z="${v}" class="${z===!!v?"on":""}">${esc(lx(k))}</button>`).join("")}</div>`+
      `<div class="bn">${CB_BANDS.map(k=>`<button class="btn sm tog mono${k===band?" on":""}${k?"":" base"}" data-b="${k}">${mhz(cbHz(1,k,z))}–${mhz(cbHz(cbList(k,z).pop(),k,z))}${k?"":`<small>★ ${esc(lx("cbBase"))}</small>`}</button>`).join("")}</div>`+
      `<div class="ch">${cbList(band,z).map(c=>`<button class="btn tog${on&&on.band===band&&on.ch===c?" on":""}" data-c="${c}"><b>${c}</b><small class="mono">${mhz(cbHz(c,band,z))}</small></button>`).join("")}</div>`}
  function close(){if(win)win.remove();win=null;b.classList.remove("on")}
  function open(){const f=cbFind(curVfo(),zero());band=f?f.band:0;win=document.createElement("div");win.id="cbWin";winDrag(win,".hd");draw();document.body.appendChild(win);b.classList.add("on");
    const r=b.getBoundingClientRect(),z=uiZoom();win.style.left=Math.max(8,r.right/z-win.offsetWidth)+"px";win.style.top=r.bottom/z+6+"px";
    win.onclick=e=>{const t=e.target.closest("button");if(!t)return;t.blur();const d=t.dataset;
      if(d.x){close();return}
      if(d.z){const old=cbFind(curVfo(),zero());P.cbZero=d.z==="1";save();if(old)band=old.band} // sama zmiana widoku – radia nie przestraja
      else if(d.b)band=+d.b;
      else if(d.c)tuneTo(cbHz(+d.c,band,zero()),true);
      draw()}}
  b.onclick=()=>{b.blur();win?close():open()};
  document.addEventListener("pointerdown",e=>{if(win&&!win.contains(e.target)&&e.target!==b)close()});
  const os=window.onStatus;window.onStatus=m=>{os&&os(m);if(win&&curVfo()+""!==last)draw()};
  langHooks.push(()=>{if(win)draw()});applyLang();
});
