// SPDX-License-Identifier: GPL-3.0-only
"use strict";
// 3.2.0: obrazek na górze okna „Regulacje 3D” – schemat widma 3D: prostokąt = wodospad (tło), większy = przód
// (najmocniejsze stacje, wg Głębi), linie zbiegają się w punkcie zbiegu, kreska = VFO. Myszą: kropka = punkt zbiegu
// (w bok → tryb „stały”, podwójny klik → „za VFO”), kwadracik na rogu przodu = Głębia, kółko myszy = Głębia.
// Wodospad zajmuje dolną połowę obrazka, żeby było widać punkt zbiegu nad nim (s3Cy od −100 do 100 %).
// vpRect: prostokąt wodospadu w obrazku W×H (z marginesem, żeby większy przód zmieścił się w obrazku)
function vpRect(W,H){return {x:W*.14,y:H*.45,w:W*.72,h:H*.4}}
// vpToPct / vpFromPct: punkt w obrazku ↔ s3Cx (0–100) i s3Cy (−100–100, % wysokości wodospadu od jego góry)
function vpToPct(x,y,W,H){const r=vpRect(W,H);return {cx:Math.round(Math.max(0,Math.min(100,(x-r.x)/r.w*100))),cy:Math.round(Math.max(-100,Math.min(100,(y-r.y)/r.h*100)))}}
function vpFromPct(cx,cy,W,H){const r=vpRect(W,H);return {x:r.x+r.w*cx/100,y:r.y+r.h*cy/100}}
// vpDepth: skala przodu s (≥ 1) → Głębia 0–100 przy danej sile perspektywy (s = 1/(1 − kmax), kmax = głębia/100·persp)
function vpDepth(s,persp){const k=1-1/Math.max(1,s);return Math.round(Math.max(0,Math.min(100,k/persp*100)))}
if(typeof module!=="undefined")module.exports={vpRect,vpToPct,vpFromPct,vpDepth};
if(typeof window!=="undefined"&&typeof document!=="undefined")window.S3VP=(function(){
  const W=340,H=150;let cv=null,drag=null,onCh=null;
  const D=k=>{const v=+P[k];return Number.isFinite(v)?v:S3D0[k]};
  const persp=()=>S3D0.s3Persp,kmax=()=>D("s3Depth")/100*persp();
  const vfoFrac=()=>{try{return Math.max(0,Math.min(1,(view.cv-view.cs)/view.span))}catch(e){return .5}};
  // punkt zbiegu w obrazku (za VFO: poziomo pod kreską VFO)
  function vp(){const r=vpRect(W,H),p=vpFromPct(D("s3Cx"),D("s3Cy"),W,H);if((P.s3CxV||S3D0.s3CxV)!=="fix")p.x=r.x+r.w*vfoFrac();return p}
  function front(){const r=vpRect(W,H),c=vp(),s=1/(1-kmax()),f=(x,y)=>[c.x+(x-c.x)*s,c.y+(y-c.y)*s];return {c,s,r,tl:f(r.x,r.y),tr:f(r.x+r.w,r.y),bl:f(r.x,r.y+r.h),br:f(r.x+r.w,r.y+r.h)}}
  function draw(){if(!cv)return;const dpr=window.devicePixelRatio||1;cv.width=W*dpr;cv.height=H*dpr;const c=cv.getContext("2d");c.setTransform(dpr,0,0,dpr,0,0);
    const cs=getComputedStyle(document.body),fg=(cs.getPropertyValue("--txt")||"").trim()||"#ddd",ac=P.s3VfoC||S3D0.s3VfoC;
    c.clearRect(0,0,W,H);const F=front(),r=F.r;
    c.strokeStyle="rgba(128,128,128,.55)";c.lineWidth=1;c.setLineDash([3,3]);c.beginPath();
    for(const [a,b] of [[[r.x,r.y],F.tl],[[r.x+r.w,r.y],F.tr],[[r.x,r.y+r.h],F.bl],[[r.x+r.w,r.y+r.h],F.br]]){c.moveTo(F.c.x,F.c.y);c.lineTo(b[0],b[1])}
    c.stroke();c.setLineDash([]);
    c.fillStyle="rgba(56,232,255,.12)";c.strokeStyle="rgba(56,232,255,.8)";c.fillRect(r.x,r.y,r.w,r.h);c.strokeRect(r.x,r.y,r.w,r.h); // wodospad (tło)
    c.lineWidth=1.5;c.strokeStyle=fg;c.beginPath();c.moveTo(F.tl[0],F.tl[1]);c.lineTo(F.tr[0],F.tr[1]);c.lineTo(F.br[0],F.br[1]);c.lineTo(F.bl[0],F.bl[1]);c.closePath();c.stroke(); // przód
    const xv=r.x+r.w*vfoFrac();c.strokeStyle=ac;c.lineWidth=2;c.beginPath();c.moveTo(xv,r.y);c.lineTo(xv,r.y+r.h);c.stroke(); // VFO
    c.fillStyle=fg;c.fillRect(F.tr[0]-4,F.tr[1]-4,8,8); // uchwyt głębi
    c.fillStyle=ac;c.beginPath();c.arc(F.c.x,F.c.y,6,0,7);c.fill();c.strokeStyle=fg;c.lineWidth=1;c.stroke(); // punkt zbiegu
    c.fillStyle=fg;c.font="10px sans-serif";c.fillText((P.lang==="pl"?"Głębia ":"Depth ")+Math.round(D("s3Depth")),r.x+3,r.y+r.h-4)}
  const xy=e=>{const b=cv.getBoundingClientRect();return [(e.clientX-b.left)*W/b.width,(e.clientY-b.top)*H/b.height]};
  function set(k,v){P[k]=v;save();if(onCh)onCh(k);draw()}
  function mount(host,cb){onCh=cb;cv=document.createElement("canvas");cv.style.cssText="width:100%;aspect-ratio:"+W+"/"+H+";display:block;margin:0 0 6px;cursor:crosshair;touch-action:none";
    host.prepend(cv);
    cv.addEventListener("pointerdown",e=>{const [x,y]=xy(e),F=front();
      drag=Math.hypot(x-F.tr[0],y-F.tr[1])<10?{t:"d",x0:x}:{t:"v",x0:x};cv.setPointerCapture(e.pointerId);if(drag.t==="v")move(e)});
    const move=e=>{if(!drag)return;const [x,y]=xy(e);
      if(drag.t==="d"){const F=front(),r=F.r,cx=r.x+r.w,cy=r.y,d0=Math.hypot(cx-F.c.x,cy-F.c.y);if(d0>1)set("s3Depth",vpDepth(Math.hypot(x-F.c.x,y-F.c.y)/d0,persp()));return}
      const p=vpToPct(x,y,W,H);P.s3Cy=p.cy;
      if(Math.abs(x-drag.x0)>6||(P.s3CxV||S3D0.s3CxV)==="fix"){P.s3CxV="fix";P.s3Cx=p.cx} // ruch w bok = punkt stały
      save();if(onCh)onCh("s3Cx");draw()};
    cv.addEventListener("pointermove",move);cv.addEventListener("pointerup",()=>{drag=null});
    cv.addEventListener("dblclick",()=>set("s3CxV","vfo"));
    cv.addEventListener("wheel",e=>{e.preventDefault();set("s3Depth",Math.max(0,Math.min(100,Math.round(D("s3Depth")-Math.sign(e.deltaY)*2))))},{passive:false});
    draw()}
  setInterval(()=>{if(cv&&document.body.contains(cv)&&(P.s3CxV||S3D0.s3CxV)!=="fix")draw()},500); // kreska VFO idzie za strojeniem
  return {mount,draw}})();
