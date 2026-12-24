// SPDX-License-Identifier: GPL-3.0-only
// Wspólne zachowanie wyskakujących okien (zgłoszenie Tomka 24.12): przesuwanie za pasek tytułu i zamykanie kliknięciem obok.
// Program bywa pomniejszony lub powiększony (uiZoom, web/autoscale.js), a mysz podaje punkty ekranu – bez przeliczenia
// okno rozjeżdżało się z kursorem. Miejsce okna liczymy zawsze w jednostkach CSS (punkty ekranu / zoom).
// winDrag(okno, ".pasek", {end, full}) → {put(x,y)}: end(x,y) po puszczeniu; full = całe okno zostaje na ekranie
// (bez tego wystarczy kawałek paska tytułu). bgClick(tło, fn): fn tylko, gdy naciśnięcie też było na tle.
// Test: testdata/windrag_test.js.
"use strict";
// Miejsce okna w×h przycięte do ekranu vw×vh.
function wdClamp(x,y,w,h,vw,vh,full){
  const mx=full?vw-w:vw-Math.min(w,120),my=full?vh-h:vh-40;
  return [Math.round(Math.max(0,Math.min(mx,x))),Math.round(Math.max(0,Math.min(my,y)))]}
function winDrag(win,bar,o){
  o=o||{};let d=null,at=null;
  const put=(x,y)=>{const z=uiZoom();at=wdClamp(x,y,win.offsetWidth,win.offsetHeight,innerWidth/z,innerHeight/z,o.full);
    Object.assign(win.style,{position:"fixed",right:"auto",bottom:"auto",transform:"none",left:at[0]+"px",top:at[1]+"px"})};
  // słucha całe okno, nie pasek: okno bywa rysowane od nowa w trakcie (kanały CB)
  win.addEventListener("pointerdown",e=>{if(e.button!==0||!e.target.closest(bar)||e.target.closest("button,select,input"))return;
    const r=win.getBoundingClientRect();d={x:e.clientX-r.left,y:e.clientY-r.top,mv:false};win.setPointerCapture(e.pointerId)});
  win.addEventListener("pointermove",e=>{if(!d)return;const z=uiZoom();d.mv=true;put((e.clientX-d.x)/z,(e.clientY-d.y)/z)});
  const end=()=>{const m=d&&d.mv;d=null;if(m&&o.end)o.end(at[0],at[1])};
  win.addEventListener("pointerup",end);win.addEventListener("pointercancel",end);
  addEventListener("resize",()=>{if(at&&win.isConnected&&win.offsetWidth)setTimeout(()=>put(at[0],at[1]),150)}); // po applyZoom (100 ms)
  return {put,reset(){at=null;Object.assign(win.style,{position:"",left:"",top:"",right:"",bottom:"",transform:""})}}}
// Rozciąganie okna za narożnik albo zaznaczanie tekstu z puszczeniem myszy obok też daje „click” na tle – to nie jest zamknięcie.
function bgClick(bg,fn){let on=false;
  bg.addEventListener("pointerdown",e=>{on=e.target===bg},true);
  bg.addEventListener("click",e=>{const ok=on&&e.target===bg;on=false;if(ok)fn()})}
if(typeof module!=="undefined")module.exports={wdClamp,winDrag,bgClick};
else{
  // Okna na środku ekranu (.modal z paskiem .mhead): przesuwalne, przy każdym otwarciu znów na środku.
  // Ustawienia (#modal) wracają tam, gdzie je zostawiono (P.setXY), i stoją lewym górnym rogiem w miejscu – rozciągany narożnik idzie za kursorem.
  document.querySelectorAll(".modal").forEach(m=>{const b=m.querySelector(".mbox");if(!b||!b.querySelector(":scope>.mhead"))return;
    const set=m.id==="modal",w=winDrag(b,".mhead",{full:set,end:set?(x,y)=>{P.setXY=[x,y];save()}:null});let was=false;
    new MutationObserver(()=>{const on=m.classList.contains("on");if(on===was)return;was=on;if(!on)return;
      w.reset();if(!set)return;
      if(Array.isArray(P.setXY))w.put(P.setXY[0],P.setXY[1]);else{const r=b.getBoundingClientRect(),z=uiZoom();w.put(r.left/z,r.top/z)}
    }).observe(m,{attributes:true,attributeFilter:["class"]})});
}
