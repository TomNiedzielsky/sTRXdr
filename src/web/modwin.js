// SPDX-License-Identifier: GPL-3.0-only
// Odczepiane moduły (3.1.0): widmo w osobnym oknie (inny monitor, pełny ekran).
// Okno modułu = ten sam program z ?mod=spec, ale bez audio, mikrofonu i PTT (hello host:false, strażnicy w panel.js).
// Magnes: okno modułu zatrzymane na 0,6 s nad swoim miejscem w głównym oknie wraca do programu. Zamknięcie okna też.
// Główne okno ↔ okno modułu: BroadcastChannel „strx-mod” (pozycja co 250 ms, puls główne okna co 1 s).
const MODV=(typeof location!=="undefined"&&new URLSearchParams(location.search).get("mod"))||"";
const MOD_SNAP_MS=600,MOD_LOST_MS=3000;

// Prostokąt elementu na ekranie (px CSS ekranu): r = getBoundingClientRect, w = okno (screenX, outer*, inner*), z = zoom strony.
function modScreenRect(r,w,z){z=z||1;const bx=Math.max(0,(w.outerWidth-w.innerWidth*1)/2),by=Math.max(0,w.outerHeight-w.innerHeight-bx);
  return {x:w.screenX+bx+r.left*z,y:w.screenY+by+r.top*z,w:r.width*z,h:r.height*z}}
// Czy okno modułu a „siedzi” na miejscu t: wspólna część ≥ 60% mniejszego z prostokątów.
function modOver(a,t){const ix=Math.max(0,Math.min(a.x+a.w,t.x+t.w)-Math.max(a.x,t.x)),iy=Math.max(0,Math.min(a.y+a.h,t.y+t.h)-Math.max(a.y,t.y));
  const m=Math.min(a.w*a.h,t.w*t.h);return m>0&&ix*iy>=0.6*m}
// Magnes: krok decyzji. st = {at, key}; p = pozycja z okna modułu (moved: przesunięte od otwarcia; fs: pełny ekran).
// Zwraca "dock" (przypnij), "hot" (podświetl miejsce) albo "" (nic). Przypięcie dopiero po MOD_SNAP_MS bez ruchu.
function modSnapStep(st,p,t,now){
  if(!p||!t||!p.moved||p.fs||!modOver(p,t)){st.at=0;st.key="";return ""}
  const key=[p.x,p.y,p.w,p.h].map(Math.round).join(",");
  if(key!==st.key){st.key=key;st.at=now;return "hot"}
  return now-st.at>=MOD_SNAP_MS?"dock":"hot"}

if(typeof module!=="undefined")module.exports={modScreenRect,modOver,modSnapStep,MOD_SNAP_MS};
else{
  if(MODV)document.body.classList.add("modv","modv-"+MODV);
  window.addEventListener("DOMContentLoaded",()=>{
    Object.assign(T.pl,{modOut:"Odczep widmo do osobnego okna (kliknij albo wyciągnij poza okno)",modPh:"Widmo jest w osobnym oknie",
      modPhHot:"Puść, aby przypiąć widmo",modBack:"Przywróć widmo",modFs:"Pełny ekran (Esc – wyjście)",modDock:"Przypnij widmo z powrotem do programu",
      modTitle:"widmo",modBlocked:"Chrome zablokował nowe okno – zezwól na wyskakujące okna dla sTRXdr"});
    Object.assign(T.en,{modOut:"Detach the spectrum to a separate window (click or drag it out of the window)",modPh:"The spectrum is in a separate window",
      modPhHot:"Release to dock the spectrum",modBack:"Restore the spectrum",modFs:"Full screen (Esc to exit)",modDock:"Dock the spectrum back into the program",
      modTitle:"spectrum",modBlocked:"Chrome blocked the new window – allow pop-ups for sTRXdr"});
    const bc=new BroadcastChannel("strx-mod"),bar=document.querySelector("main .bar"),mkBtn=(txt,tip)=>{const b=document.createElement("button");
      b.className="btn sm modbtn";b.textContent=txt;b.dataset.ti=tip;b.title=lx(tip);bar.appendChild(b);return b};
    // ustawienia z drugiego okna (ten sam localStorage): bez tego okna nadpisywałyby sobie nawzajem zmiany
    window.addEventListener("storage",e=>{if(e.key!=="sTRXdr"||!e.newValue)return;try{Object.assign(P,JSON.parse(e.newValue))}catch(_){return}
      (window.SEGU||[]).forEach(f=>f());$("lo").value=P.lo;$("hi").value=P.hi;$("palSel").value=P.palette;buildLUT();window.applyLayout&&applyLayout()});
    if(MODV)modChild(bc,mkBtn);else modMain(bc,mkBtn);
    applyLang();
  });
}

// ---------- okno modułu (widmo) ----------
function modChild(bc,mkBtn){
  document.title="sTRXdr – "+lx("modTitle");
  const fs=mkBtn("⛶","modFs"),dk=mkBtn("⤓","modDock");
  fs.onclick=()=>document.fullscreenElement?document.exitFullscreen():document.documentElement.requestFullscreen().catch(()=>{});
  dk.onclick=()=>window.close();
  const p0=[screenX,screenY].join(",");let last="",lastT=0,mainT=Date.now(),moved=false;
  setInterval(()=>{const now=Date.now();moved=moved||[screenX,screenY].join(",")!==p0;
    const p={t:"pos",mod:MODV,x:screenX,y:screenY,w:outerWidth,h:outerHeight,fs:!!document.fullscreenElement,moved};
    const k=JSON.stringify(p);if(k!==last||now-lastT>500){bc.postMessage(p);last=k;lastT=now}
    if(now-mainT>MOD_LOST_MS)window.close(); // główne okno zamknięte – moduł też
  },250);
  bc.onmessage=e=>{const m=e.data||{};if(m.t==="hb")mainT=Date.now();if(m.t==="dock"&&m.mod===MODV)window.close()};
  window.addEventListener("pagehide",()=>bc.postMessage({t:"bye",mod:MODV}));
}

// ---------- główne okno ----------
function modMain(bc,mkBtn){
  const ph=document.createElement("div");ph.id="modPh";ph.innerHTML='<b data-i="modPh"></b><button class="btn" data-i="modBack"></button>';
  document.querySelector("main").appendChild(ph);
  const st={at:0,key:""};let win=null,seen=0,lastPos=null;
  const out=on=>{document.body.classList.toggle("specOut",on);if(!on){ph.classList.remove("hot");lastPos=null}
    const was=!!(P.mods&&P.mods.spec);if(on!==was){P.mods=Object.assign({},P.mods);if(on)P.mods.spec=1;else delete P.mods.spec;save()}};
  const dock=()=>{bc.postMessage({t:"dock",mod:"spec"});try{win&&win.close()}catch(_){}win=null;out(false)};
  ph.querySelector("button").onclick=dock;
  const open=(x,y)=>{const r=modScreenRect(document.querySelector("main").getBoundingClientRect(),window,1),w=Math.round(r.w),h=Math.round(r.h+40);
    if(x==null){x=r.x+40;y=r.y+40}
    win=window.open(location.pathname+"?mod=spec","strx-spec",`popup,left=${Math.round(x)},top=${Math.round(y)},width=${w},height=${h}`);
    if(win){seen=Date.now()+5000;out(true)}else showToast(lx("modBlocked"),true)}; // +5 s: okno modułu jeszcze się ładuje
  // przycisk ⧉: klik = odczep obok; przeciągnięcie poza okno = odczep w miejscu puszczenia
  const b=mkBtn("⧉","modOut");let drag=false;
  b.addEventListener("pointerdown",e=>{drag=true;b.setPointerCapture(e.pointerId)});
  b.addEventListener("pointerup",e=>{if(!drag)return;drag=false;
    const outside=e.clientX<0||e.clientY<0||e.clientX>innerWidth||e.clientY>innerHeight;
    if(outside)open(e.screenX-200,e.screenY-20);else open()});
  bc.onmessage=e=>{const m=e.data||{};if(m.mod!=="spec")return;
    if(m.t==="bye"){out(false);return}
    if(m.t!=="pos")return;seen=Date.now();lastPos=m;if(!document.body.classList.contains("specOut"))out(true)};
  setInterval(()=>{
    if(!document.body.classList.contains("specOut"))return;
    if(win&&win.closed||Date.now()-seen>MOD_LOST_MS){win=null;out(false);return}
    const t=modScreenRect(ph.getBoundingClientRect(),window,1),r=document.visibilityState==="visible"?modSnapStep(st,lastPos,t,Date.now()):"";
    ph.classList.toggle("hot",!!r);ph.querySelector("b").textContent=lx(r?"modPhHot":"modPh");
    if(r==="dock")dock()},150);
  setInterval(()=>bc.postMessage({t:"hb"}),1000);
}
