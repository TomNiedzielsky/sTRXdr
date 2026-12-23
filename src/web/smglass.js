// SPDX-License-Identifier: GPL-3.0-only
// 3.3.0: 10 S-metrów ze szklaną szybką (style 11–20, wybór Tomka 21.12; style 1–10 i przełączanie: smeter.js).
// Układ: wysokość = 100, szerokość = w (jednostki względne). under = warstwa stała, dyn = ruchoma, over = szkło; stałe są w pamięci.
// Test: testdata/smglass_test.js.
Object.assign(T.pl,{smS11:"Fortepian",smS12:"Żarówka",smS13:"Błękit hi-fi",smS14:"Magiczne oko",smS15:"Nixie",smS16:"Lotniczy",smS17:"Bulaj",smS18:"Karbon",smS19:"Szklana rurka",smS20:"Porcelana"});
Object.assign(T.en,{smS11:"Grand piano",smS12:"Light bulb",smS13:"Hi-fi blue",smS14:"Magic eye",smS15:"Nixie",smS16:"Aviation",smS17:"Porthole",smS18:"Carbon",smS19:"Glass tube",smS20:"Porcelain"});
const SMG=(()=>{
const PI=Math.PI,S9=130/255,SANS='"Segoe UI",Inter,Arial,sans-serif',SERIF='Georgia,"DejaVu Serif",serif',MONO='Consolas,"DejaVu Sans Mono",monospace',COND='"Arial Narrow","Liberation Sans Narrow","Roboto Condensed",Arial,sans-serif';
const cl=(x,a=0,b=1)=>Math.max(a,Math.min(b,x)),pS=s=>130*s/9/255,pD=d=>(130+125*d/60)/255;
const MK=[["1",pS(1)],["3",pS(3)],["5",pS(5)],["7",pS(7)],["9",S9],["+20",pD(20)],["+40",pD(40)],["+60",1]];
const TK=[];for(let i=1;i<=18;i++)TK.push([pS(i/2),i%2?0:(i/2)%2?2:1]);for(let d=5;d<=60;d+=5)TK.push([pD(d),d%20?d%10?0:1:2]);
const sT=r=>r<=130?"S"+Math.round(r/130*9):"S9+"+Math.round((r-130)/125*12)*5;
const dB=r=>"−"+Math.abs(Math.round(r<=130?-127+54*r/130:-73+(r-130)/125*60));
const G=(g,s)=>{for(const [o,k] of s)g.addColorStop(o,k);return g};
const L=(c,x0,y0,x1,y1,s)=>G(c.createLinearGradient(x0,y0,x1,y1),s),R=(c,x,y,r0,r1,s)=>G(c.createRadialGradient(x,y,r0,x,y,r1),s);
const rr=(c,x,y,w,h,r)=>{c.beginPath();c.roundRect(x,y,w,h,r)};
const circ=(c,x,y,r)=>{c.beginPath();c.arc(x,y,r,0,2*PI)};
const sh=(c,k,b,x=0,y=0)=>{const t=c.getTransform(),m=Math.hypot(t.a,t.b);c.shadowColor=k;c.shadowBlur=b*m;c.shadowOffsetX=x*m;c.shadowOffsetY=y*m};
const no=c=>{c.shadowColor="transparent";c.shadowBlur=c.shadowOffsetX=c.shadowOffsetY=0};
function T(c,s,x,y,fs,col,o={}){c.save();c.font=(o.w||600)+" "+fs+"px "+(o.f||SANS);c.fillStyle=col;c.textAlign=o.a||"center";c.textBaseline="middle";if(o.ls)c.letterSpacing=o.ls+"px";if(o.g)sh(c,o.g,o.gb||5);c.fillText(s,x,y);c.restore()}
let sd=5;const rnd=()=>(sd=sd*16807%2147483647)/2147483647;
const grain=(c,x,y,w,h,n,k,a)=>{for(let i=0;i<n;i++){c.fillStyle=`rgba(${k},${(rnd()*a).toFixed(3)})`;c.fillRect(x+rnd()*w,y+rnd()*h,.5,.5)}};
// ---- obudowy
const rim=(c,w,s,r=9)=>{rr(c,.5,.5,w-1,99,r);c.fillStyle=L(c,0,0,0,100,s);c.fill();c.strokeStyle="rgba(0,0,0,.7)";c.lineWidth=.6;c.stroke();rr(c,1.3,1.3,w-2.6,97.4,r-1);c.strokeStyle="rgba(255,255,255,.28)";c.lineWidth=.5;c.stroke()};
const win=(m,w)=>({x:m,y:m,w:w-2*m,h:100-2*m,r:6});
const path=(c,b)=>b.c?circ(c,b.cx,b.cy,b.c):rr(c,b.x,b.y,b.w,b.h,b.r);
const box=b=>b.c?{x:b.cx-b.c,y:b.cy-b.c,w:2*b.c,h:2*b.c}:b;
// zagłębienie: cień krawędzi ramki na tarczy
function recess(c,b,a=.75){const q=box(b);c.save();path(c,b);c.clip();c.beginPath();c.rect(q.x-30,q.y-30,q.w+60,q.h+60);if(b.c)c.arc(b.cx,b.cy,b.c+.6,0,2*PI);else c.roundRect(b.x-.6,b.y-.6,b.w+1.2,b.h+1.2,b.r);sh(c,`rgba(0,0,0,${a})`,9,0,4);c.fillStyle="#000";c.fill("evenodd");c.restore()}
// szkło: odbicie okna, połysk górny, światło na krawędzi, refleks w dolnym rogu
function glass(c,b,k=1){const q=box(b);c.save();path(c,b);c.clip();
  c.fillStyle=L(c,0,q.y,0,q.y+q.h*.62,[[0,`rgba(255,255,255,${.30*k})`],[.55,`rgba(255,255,255,${.09*k})`],[1,`rgba(255,255,255,${.02*k})`]]);
  c.beginPath();
  if(b.c){c.ellipse(b.cx,b.cy-b.c*.50,b.c*.80,b.c*.43,0,0,2*PI)}
  else{c.moveTo(q.x,q.y);c.lineTo(q.x+q.w,q.y);c.lineTo(q.x+q.w,q.y+q.h*.20);c.bezierCurveTo(q.x+q.w*.7,q.y+q.h*.52,q.x+q.w*.3,q.y+q.h*.52,q.x,q.y+q.h*.34)}
  c.fill();
  if(!b.c){c.globalCompositeOperation="lighter";const s=q.h*.42;for(const [a,d,o] of [[.10,.12,.075],[.245,.03,.06]]){const x=q.x+q.w*a;c.fillStyle=L(c,0,q.y,0,q.y+q.h,[[0,`rgba(255,255,255,${o*k*1.7})`],[1,"rgba(255,255,255,0)"]]);
    c.beginPath();c.moveTo(x+s,q.y);c.lineTo(x+s+q.w*d,q.y);c.lineTo(x+q.w*d,q.y+q.h);c.lineTo(x,q.y+q.h);c.fill()}
    c.fillStyle=R(c,q.x+q.w*.9,q.y+q.h*1.05,1,q.h*.6,[[0,`rgba(255,255,255,${.16*k})`],[1,"rgba(255,255,255,0)"]]);c.fillRect(q.x,q.y,q.w,q.h)}
  else{c.globalCompositeOperation="lighter";c.strokeStyle=`rgba(255,255,255,${.35*k})`;c.lineCap="round";c.lineWidth=b.c*.045;c.filter="blur("+.5*c.getTransform().a+"px)";c.beginPath();c.arc(b.cx,b.cy,b.c*.9,.25*PI,.42*PI);c.stroke();c.filter="none"}
  c.restore();c.save();path(c,b);c.lineWidth=.9;c.strokeStyle=L(c,0,q.y,0,q.y+q.h,[[0,"rgba(255,255,255,.55)"],[.3,"rgba(255,255,255,.10)"],[.75,"rgba(255,255,255,.06)"],[1,"rgba(255,255,255,.38)"]]);c.stroke();c.restore()}
// ---- łuk i wskazówka
function geo(cx,cy,r,a0,a1){const A=p=>(a0+(a1-a0)*p)*PI/180;return {cx,cy,r,A,P:(q,p)=>[cx+Math.cos(A(p))*q,cy+Math.sin(A(p))*q]}}
const wide=(w,o={})=>{const h=o.h||168,top=o.top||35,r=h-top,th=o.th||Math.min(49,Math.asin(Math.min(.95,(w*.5-26)/r))*180/PI);return geo(w/2,h,r,-90-th,-90+th)};
function arc(c,g,q,p0,p1,col,lw){c.beginPath();c.arc(g.cx,g.cy,q,g.A(p0),g.A(p1));c.strokeStyle=col;c.lineWidth=lw;c.stroke()}
function ticks(c,g,o){const d=o.in?-1:1;for(const [p,l] of TK){if(o.maj&&l<o.maj)continue;const k=(o.len||[3,4.5,7])[l],a=g.P(g.r,p),b=g.P(g.r+d*k,p);c.beginPath();c.moveTo(...a);c.lineTo(...b);c.strokeStyle=p>S9+1e-6?o.red:o.col;c.lineWidth=(o.lw||[.6,.8,1.5])[l];c.lineCap=o.cap||"butt";c.stroke()}}
function labels(c,g,q,fs,o){for(const [t,p] of MK){if(o.skip&&o.skip.includes(t))continue;const [x,y]=g.P(q,p);T(c,t,x,y,t[0]==="+"?fs*(o.ps||.86):fs,p>S9+1e-6?o.red:o.col,{f:o.f,w:o.w,g:p>S9+1e-6?o.gr||o.g:o.g})}}
function needle(c,g,p,o){p=cl(p,-.015,1.015);const a=g.A(p),r0=o.r0||0,r1=o.r1,shp=()=>{c.beginPath();c.moveTo(r0,-o.w0/2);c.lineTo(r1-(o.tip||0),-o.w1/2);c.lineTo(r1,-(o.tip?.1:o.w1/2));c.lineTo(r1,o.tip?.1:o.w1/2);c.lineTo(r1-(o.tip||0),o.w1/2);c.lineTo(r0,o.w0/2);c.closePath()};
  const m=()=>{c.translate(g.cx,g.cy);c.rotate(a)};
  if(o.sh!==0){c.save();c.translate(1.8,2.6);m();c.filter="blur("+.8*Math.hypot(c.getTransform().a,c.getTransform().b)+"px)";c.fillStyle=`rgba(0,0,0,${o.sh||.4})`;shp();c.fill();c.restore()}
  c.save();m();if(o.g)sh(c,o.g,o.gb||4);shp();c.fillStyle=o.col;c.fill();no(c);if(o.hi){c.beginPath();c.moveTo(r0,0);c.lineTo(r1-1,0);c.strokeStyle=o.hi;c.lineWidth=.35;c.stroke()}c.restore()}
const hub=(c,x,y,r,s)=>{c.save();sh(c,"rgba(0,0,0,.6)",3,0,1.5);circ(c,x,y,r);c.fillStyle=R(c,x-r*.35,y-r*.4,r*.05,r*1.3,s);c.fill();c.restore()};
const clip=(c,b,f)=>{c.save();path(c,b);c.clip();f();c.restore()};
const round=w=>({c:43.5,cx:w/2,cy:50});
// boczne okienka z odczytem przy okrągłych tarczach
function side(c,w,k){for(const x of [w*.03,w/2+52]){const ww=w/2-52-w*.03;rr(c,x,30,ww,40,4);c.fillStyle=k;c.fill();c.strokeStyle="rgba(255,255,255,.13)";c.lineWidth=.6;c.stroke()}}
const sx=w=>[(w/2-52+w*.03)/2,w-(w/2-52+w*.03)/2];
const sideTxt=(c,w,r,col,o={})=>{const [a,b]=sx(w);T(c,sT(r),a,48,r>130?17:23,col,{f:MONO,w:700,...o});T(c,dB(r),b,46,19,col,{f:MONO,w:700,...o});T(c,"dBm",b,61,8,col,{f:SANS,...o})};
const LCD=(c,x,y,w,h)=>{rr(c,x,y,w,h,3);c.fillStyle="#020303";c.fill();c.strokeStyle="rgba(255,255,255,.12)";c.lineWidth=.5;c.stroke()};

const M=[
{// Fortepian: czarny lakier, biała skala, chrom
 under(c,w){rim(c,w,[[0,"#fafbfc"],[.12,"#8a9098"],[.45,"#eef0f2"],[.55,"#a4aab1"],[.9,"#50555c"],[1,"#c9cdd2"]]);const b=win(5,w);path(c,b);c.fillStyle=R(c,w/2,120,5,w*.6,[[0,"#2c2f36"],[.6,"#101216"],[1,"#050608"]]);c.fill();
  const g=wide(w);arc(c,g,g.r,0,S9,"#f3f4f6",1.3);arc(c,g,g.r+.9,S9,1,"#e0322b",3.2);ticks(c,g,{col:"#f3f4f6",red:"#ff5a50"});labels(c,g,g.r+13,11,{col:"#fff",red:"#ff6a5f",w:600});
  arc(c,g,g.r-9,0,1,"rgba(255,255,255,.22)",.5);T(c,"SIGNAL",w/2,64,6.5,"rgba(255,255,255,.62)",{ls:2.5,w:500});recess(c,b)},
 dyn(c,w,p){clip(c,win(5,w),()=>{const g=wide(w);needle(c,g,p,{r0:30,r1:g.r+6,w0:2.6,w1:.9,col:"#ff3b2f",hi:"rgba(255,220,210,.8)"})})},
 over(c,w){const b=win(5,w);clip(c,b,()=>{c.beginPath();c.ellipse(w/2,104,42,19,0,PI,2*PI);c.fillStyle=L(c,0,84,0,97,[[0,"#4c5159"],[.25,"#1b1d21"],[1,"#050506"]]);c.fill();c.strokeStyle="rgba(255,255,255,.4)";c.lineWidth=.6;c.stroke()});glass(c,b,1)}},
{// Żarówka: kremowa tarcza podświetlona od dołu, jak w radiach z lat 70.
 under(c,w){rim(c,w,[[0,"#4b4d50"],[.5,"#1d1e20"],[1,"#0c0c0d"]]);const b=win(5,w);path(c,b);c.fillStyle="#d8b46f";c.fill();clip(c,b,()=>{c.fillStyle=R(c,w/2,108,4,w*.56,[[0,"#fffbe6"],[.3,"#ffeab0"],[.65,"#efc474"],[1,"#8d5a20"]]);c.fillRect(0,0,w,100);grain(c,5,5,w-10,90,1500,"90,50,10",.10)});
  const g=wide(w,{top:37});arc(c,g,g.r,0,S9,"#22170a",1.1);arc(c,g,g.r+1.5,S9,1,"#b8201a",4);ticks(c,g,{col:"#22170a",red:"#b8201a"});labels(c,g,g.r+13.5,12,{col:"#22170a",red:"#a81812",f:SERIF,w:700});
  T(c,"S",w*.075,42,15,"#22170a",{f:SERIF,w:700});T(c,"dB",w*.925,42,10,"#a81812",{f:SERIF,w:700});T(c,"Signal strength",w/2,66,7,"rgba(40,25,8,.75)",{f:SERIF,w:"italic 500"});recess(c,b,.8)},
 dyn(c,w,p){clip(c,win(5,w),()=>{const g=wide(w,{top:37});needle(c,g,p,{r0:30,r1:g.r+5,w0:2,w1:.7,col:"#15100a",sh:.28})})},
 over(c,w){const b=win(5,w);clip(c,b,()=>{c.beginPath();c.moveTo(w/2-34,100);c.lineTo(w/2-26,87);c.lineTo(w/2+26,87);c.lineTo(w/2+34,100);c.fillStyle=L(c,0,87,0,97,[[0,"#3c3a37"],[1,"#0c0b0a"]]);c.fill();hub(c,w/2,92,2.6,[[0,"#fff"],[.5,"#9a958c"],[1,"#3b3834"]])});glass(c,b,1.15)}},
{// Błękit hi-fi: świecące błękitem szkło, jak duże wzmacniacze
 under(c,w){rim(c,w,[[0,"#dfe3e7"],[.1,"#6f767e"],[.5,"#b9bfc6"],[.9,"#3f444b"],[1,"#9ba1a8"]]);const b=win(5,w);path(c,b);c.fillStyle="#012a45";c.fill();clip(c,b,()=>{c.fillStyle=R(c,w/2,60,4,w*.55,[[0,"#37c6ff"],[.35,"#0f8fd6"],[.75,"#06497c"],[1,"#02203b"]]);c.fillRect(0,0,w,100)});
  const g=wide(w);const k="#eafaff",gl="rgba(190,240,255,.9)";c.save();sh(c,gl,3);arc(c,g,g.r,0,1,k,1);arc(c,g,g.r-6,0,1,k,.5);ticks(c,g,{col:k,red:k});c.restore();labels(c,g,g.r+13,11.5,{col:k,red:"#fff",w:500,f:SANS,g:gl});
  arc(c,g,g.r-3,S9,1,"rgba(255,70,80,.9)",4);T(c,"S",w*.07,82,12,k,{g:gl,w:500});T(c,"dB",w*.93,82,9,k,{g:gl,w:500});recess(c,b,.85)},
 dyn(c,w,p){clip(c,win(5,w),()=>{const g=wide(w);needle(c,g,p,{r0:30,r1:g.r+6,w0:2.4,w1:1,col:"#04101a",sh:.35})})},
 over(c,w){const b=win(5,w);clip(c,b,()=>{c.beginPath();c.ellipse(w/2,106,34,17,0,PI,2*PI);c.fillStyle="#020a12";c.fill()});glass(c,b,1.1)}},
{// Magiczne oko: lampa strojenia EM34 – cień zamyka się przy silnym sygnale
 under(c,w){rim(c,w,[[0,"#7a4a26"],[.5,"#4a2812"],[1,"#26130a"]]);for(let i=0;i<46;i++){c.strokeStyle=`rgba(${rnd()>.5?"20,8,2":"190,120,70"},${.05+rnd()*.12})`;c.lineWidth=.3+rnd()*.8;const y=3+rnd()*94;c.beginPath();c.moveTo(3,y);c.bezierCurveTo(w*.3,y+rnd()*8-4,w*.7,y+rnd()*8-4,w-3,y);c.stroke()}
  const b=round(w);circ(c,b.cx,b.cy,48);c.fillStyle=L(c,0,2,0,98,[[0,"#f6dfa3"],[.5,"#a77c31"],[1,"#5a3d10"]]);c.fill();path(c,b);c.fillStyle="#020403";c.fill();side(c,w,"#0a0603")},
 dyn(c,w,p,pk,r){const b=round(w),q=cl(p),R0=39;clip(c,b,()=>{const op=(1-q)*.62+.012; // cztery cienie jak w EM34: dwa duże, dwa małe
   c.save();sh(c,"rgba(60,255,150,.9)",9);c.fillStyle=R(c,b.cx,b.cy,8,R0,[[0,"#d6ffe0"],[.35,"#5effa0"],[.8,"#19d876"],[1,"#0b9c52"]]);
   for(const [m,k] of [[0,1],[PI/2,.55],[PI,1],[PI*1.5,.55]]){const n=m+PI/2,kn=k===1?.55:1;c.beginPath();c.moveTo(b.cx,b.cy);c.arc(b.cx,b.cy,R0,m+op*k*1.1,n-op*kn*1.1);c.closePath();c.fill()}c.restore();
   for(let i=8;i<R0;i+=2.2){circ(c,b.cx,b.cy,i);c.strokeStyle="rgba(0,40,20,.13)";c.lineWidth=.5;c.stroke()}
   hub(c,b.cx,b.cy,12,[[0,"#4a4d4a"],[.6,"#161816"],[1,"#050605"]])});
  sideTxt(c,w,r,"#59ff9f",{g:"rgba(60,255,150,.7)"})},
 over(c,w){glass(c,round(w),1.2)}},
{// Nixie: cyfry w szklanych lampach, pod nimi świecąca kreska
 under(c,w){rim(c,w,[[0,"#3a3029"],[.5,"#1a1512"],[1,"#0a0807"]]);const b=win(4,w);path(c,b);c.fillStyle=L(c,0,0,0,100,[[0,"#0d0a09"],[1,"#1c130d"]]);c.fill();recess(c,b)},
 tubes(w){const n=5,tw=Math.min(46,(w-24)/n-4),g=4,x0=(w-n*tw-(n-1)*g)/2;return [...Array(n)].map((_,i)=>({x:x0+i*(tw+g),y:8,w:tw,h:62,r:tw*.42}))},
 dyn(c,w,p,pk,r){const s=(r<=130?"S"+Math.round(r/130*9)+"   ":"S9+"+String(Math.round((r-130)/125*12)*5).padStart(2,"0")).split("");
  this.tubes(w).forEach((b,i)=>{clip(c,b,()=>{if(s[i]!==" "){c.fillStyle=R(c,b.x+b.w/2,b.y+34,2,b.w*.9,[[0,"rgba(255,120,30,.42)"],[1,"rgba(255,90,10,0)"]]);c.fillRect(b.x,b.y,b.w,b.h)}
   T(c,"8",b.x+b.w/2,b.y+36,40,"rgba(255,190,140,.055)",{f:COND,w:300});if(s[i]!==" "){T(c,s[i],b.x+b.w/2,b.y+36,40,"#ff7a1c",{f:COND,w:400,g:"#ff5a00",gb:7});T(c,s[i],b.x+b.w/2,b.y+36,40,"#ffd9a8",{f:COND,w:300})}
   c.strokeStyle="rgba(200,190,180,.13)";c.lineWidth=.3;for(let y=b.y+3;y<b.y+b.h;y+=3.2){c.beginPath();c.moveTo(b.x,y);c.lineTo(b.x+b.w,y);c.stroke()}for(let x=b.x+3;x<b.x+b.w;x+=3.2){c.beginPath();c.moveTo(x,b.y);c.lineTo(x,b.y+b.h);c.stroke()}})});
  const x=22,W=w-44;rr(c,x,77,W,4,2);c.fillStyle="#2a1a10";c.fill();c.save();sh(c,"#ff5a00",6);rr(c,x,77,Math.max(3,W*cl(p)),4,2);c.fillStyle=L(c,x,0,x+W,0,[[0,"#ff8a2a"],[S9,"#ff7418"],[1,"#ff2f12"]]);c.fill();c.restore();c.fillStyle="#ffe2c0";c.fillRect(x+W*cl(pk)-.7,75.5,1.4,7);
  for(const [t,q] of MK)T(c,t,x+W*q,88.5,7.2,q>S9+1e-6?"#ff8a6a":"#e8b48a",{w:600})},
 over(c,w){for(const b of this.tubes(w)){c.save();path(c,b);c.clip();c.fillStyle=L(c,b.x,0,b.x+b.w,0,[[0,"rgba(255,255,255,.26)"],[.10,"rgba(255,255,255,.05)"],[.18,"rgba(255,255,255,.30)"],[.27,"rgba(255,255,255,.03)"],[.8,"rgba(255,255,255,0)"],[.93,"rgba(255,255,255,.16)"],[1,"rgba(255,255,255,.05)"]]);c.fillRect(b.x,b.y,b.w,b.h);c.restore();
   path(c,b);c.strokeStyle="rgba(255,235,220,.38)";c.lineWidth=.7;c.stroke();c.beginPath();c.ellipse(b.x+b.w/2,b.y+6,b.w*.22,2.2,0,0,2*PI);c.fillStyle="rgba(255,255,255,.4)";c.fill()}}},
{// Lotniczy: okrągły zegar z kokpitu, świecące cyfry
 g:w=>geo(w/2,50,36,135,405),
 under(c,w){rim(c,w,[[0,"#4a4f52"],[.5,"#33373a"],[1,"#1b1e20"]]);grain(c,2,2,w-4,96,2600,"0,0,0",.35);const b=round(w);circ(c,b.cx,b.cy,48.5);c.fillStyle=L(c,0,2,0,98,[[0,"#5c6164"],[.5,"#1c1e20"],[1,"#0a0b0c"]]);c.fill();path(c,b);c.fillStyle=R(c,b.cx,b.cy,3,44,[[0,"#17191a"],[1,"#090a0a"]]);c.fill();
  for(const [x,y] of [[-47,-41],[47,-41],[-47,41],[47,41]]){hub(c,b.cx+x*1.0,b.cy+y,3.1,[[0,"#cfd3d6"],[.6,"#6b7074"],[1,"#26292b"]]);c.strokeStyle="#111";c.lineWidth=.8;c.beginPath();c.moveTo(b.cx+x-2,b.cy+y+1);c.lineTo(b.cx+x+2,b.cy+y-1);c.stroke()}
  const g=this.g(w);arc(c,g,38,S9,.84,"#e8b400",3);arc(c,g,38,.84,1,"#e02a1e",3);const k="#e9f7d8";ticks(c,{...g,r:41},{in:1,col:k,red:k,len:[3,4,7],lw:[.6,.9,1.8]});labels(c,g,27,9.4,{col:k,red:k,w:700,ps:.74,f:COND});
  T(c,"SIGNAL",b.cx,b.cy+18,4.6,"rgba(233,247,216,.75)",{ls:.8});side(c,w,"#0b0c0c");recess(c,b,.9)},
 dyn(c,w,p,pk,r){const g=this.g(w);needle(c,g,p,{r0:-9,r1:36,w0:3.6,w1:2.6,tip:7,col:"#f2f7e6",sh:.55});hub(c,g.cx,g.cy,5,[[0,"#5a5e60"],[.5,"#1d1f20"],[1,"#050505"]]);sideTxt(c,w,r,"#d9f5b8",{g:"rgba(190,255,140,.35)"})},
 over(c,w){glass(c,round(w),1)}},
{// Bulaj: mosiądz i nity, zegar z maszynowni statku
 g:w=>geo(w/2,53,34,155,385),
 under(c,w){rim(c,w,[[0,"#223a3a"],[.5,"#142626"],[1,"#081111"]]);grain(c,2,2,w-4,96,1500,"140,200,190",.08);const b=round(w);c.save();sh(c,"rgba(0,0,0,.8)",5,0,2);circ(c,b.cx,b.cy,49);
  const cg=c.createConicGradient(-.6,b.cx,b.cy);G(cg,[[0,"#fff0b8"],[.12,"#b98a2e"],[.25,"#6f4b10"],[.4,"#e7c469"],[.5,"#fff2c4"],[.62,"#a97a22"],[.78,"#5f3f0c"],[.9,"#d9b052"],[1,"#fff0b8"]]);c.fillStyle=cg;c.fill();c.restore();circ(c,b.cx,b.cy,44.6);c.strokeStyle="rgba(50,30,0,.7)";c.lineWidth=1;c.stroke();
  for(let i=0;i<12;i++){const a=i*PI/6+PI/12;hub(c,b.cx+Math.cos(a)*46.6,b.cy+Math.sin(a)*46.6,1.6,[[0,"#fff6d0"],[.5,"#b98a2e"],[1,"#4a300a"]])}
  path(c,b);c.fillStyle=R(c,b.cx,b.cy-6,4,46,[[0,"#fffdf3"],[.7,"#f1e6c8"],[1,"#c9b27c"]]);c.fill();const g=this.g(w);arc(c,g,g.r,0,1,"#2a1c08",.8);arc(c,g,g.r+2.5,S9,1,"#b3221a",3.6);ticks(c,g,{col:"#2a1c08",red:"#7d120c",len:[2.6,3.6,5.5],lw:[.5,.7,1.3]});labels(c,g,25,8.8,{col:"#2a1c08",red:"#a01c14",f:SERIF,w:700,ps:.78});
  T(c,"sTRXdr",b.cx,b.cy+21,6,"#2a1c08",{f:SERIF,w:"italic 700"});T(c,"SQ9TN",b.cx,b.cy+28,3.8,"rgba(42,28,8,.7)",{f:SERIF});side(c,w,"#0a1515");recess(c,b,.7)},
 dyn(c,w,p,pk,r){const g=this.g(w);needle(c,g,p,{r0:-10,r1:36,w0:2.6,w1:1.4,tip:6,col:"#1b2f6b",sh:.3});hub(c,g.cx,g.cy,4.2,[[0,"#fff3c4"],[.5,"#b98a2e"],[1,"#4f340b"]]);sideTxt(c,w,r,"#ffd98a",{g:"rgba(255,190,80,.4)"})},
 over(c,w){glass(c,round(w),1.35)}},
{// Karbon: obrotomierz z auta sportowego, świecący ślad za wskazówką
 g:w=>geo(w/2,118,84,-90-Math.min(62,w*.2),-90+Math.min(62,w*.2)),
 under(c,w){rim(c,w,[[0,"#5b6068"],[.08,"#1c1e22"],[.9,"#0a0b0d"],[1,"#3b3f46"]]);const b=win(4,w);path(c,b);c.fillStyle="#0b0c0e";c.fill();clip(c,b,()=>{for(let y=0;y<100;y+=3)for(let x=0;x<w;x+=6){const o=(y/3%2)*3;c.fillStyle=L(c,x+o,y,x+o+3,y+3,[[0,"#24272b"],[1,"#101214"]]);c.fillRect(x+o,y,3,3)}
   c.fillStyle=R(c,w/2,118,30,w*.55,[[0,"rgba(0,0,0,.95)"],[.55,"rgba(0,0,0,.65)"],[1,"rgba(0,0,0,.15)"]]);c.fillRect(0,0,w,100)});
  const g=this.g(w);arc(c,g,g.r-1.5,0,1,"#23262b",7);ticks(c,{...g,r:g.r+3},{col:"#fff",red:"#ff4334",len:[2.5,3.5,5.5],lw:[.6,.9,1.9]});labels(c,g,g.r+16,11.5,{col:"#fff",red:"#ff5546",w:"italic 800",f:SANS,ps:.84});recess(c,b)},
 dyn(c,w,p,pk,r){const g=this.g(w),q=cl(p,.004);clip(c,win(4,w),()=>{c.save();sh(c,"rgba(255,60,30,.9)",7);const l=c.createLinearGradient(g.cx-g.r*.9,0,g.cx+g.r*.9,0);G(l,[[0,"#ffb02e"],[.5,"#ff6a1a"],[1,"#ff1f1f"]]);arc(c,g,g.r-1.5,0,q,l,5);c.restore();arc(c,g,g.r-1.5,cl(pk-.004),cl(pk+.004),"#fff",7);
   needle(c,g,p,{r0:g.r-13,r1:g.r+7,w0:3.4,w1:1.6,col:"#ff2a1a",g:"rgba(255,50,20,.9)",gb:5,hi:"#ffd0c0"});T(c,sT(r),w/2,66,r>130?21:27,"#fff",{w:"italic 800"});T(c,dB(r)+" dBm",w/2,85,8.5,"#a9b0b8",{w:600})})},
 over(c,w){glass(c,win(4,w),.8)}},
{// Szklana rurka: świecący płyn w szklanej rurce, bez wskazówki
 t:w=>({x:26,y:38,w:w-40,h:24,r:12}),
 under(c,w){rim(c,w,[[0,"#f4f5f6"],[.1,"#aeb4ba"],[.5,"#d5d9dd"],[1,"#7d848c"]]);for(let y=3;y<97;y+=.7){c.strokeStyle=`rgba(${rnd()>.5?"255,255,255":"40,45,50"},${rnd()*.13})`;c.lineWidth=.35;c.beginPath();c.moveTo(3,y);c.lineTo(w-3,y);c.stroke()}
  const b=this.t(w);c.save();sh(c,"rgba(0,0,0,.45)",5,0,2.5);path(c,b);c.fillStyle="#20262c";c.fill();c.restore();path(c,b);c.fillStyle=L(c,0,b.y,0,b.y+b.h,[[0,"#0c1014"],[.5,"#2b333b"],[1,"#11161b"]]);c.fill();
  for(const [p,l] of TK){const x=b.x+8+(b.w-16)*p;c.fillStyle=p>S9+1e-6?"#c0261c":"#1c2228";c.fillRect(x-(l===2?.7:.35),b.y-3-[3,4.5,6.5][l],l===2?1.4:.7,[3,4.5,6.5][l])}
  for(const [t,p] of MK)T(c,t,b.x+8+(b.w-16)*p,20,t[0]==="+"?10:11.5,p>S9+1e-6?"#b01f16":"#1c2228",{w:700});T(c,"S",15,50,17,"#1c2228",{w:800})},
 dyn(c,w,p,pk,r){const b=this.t(w),x1=b.x+8+(b.w-16)*cl(p),t=(self.performance?performance.now():0)/600;clip(c,b,()=>{const top=b.y+5,m=1.2*Math.sin(t);c.save();const hot=p>S9;sh(c,hot?"rgba(255,80,60,.9)":"rgba(0,220,255,.9)",8);c.beginPath();c.moveTo(b.x,b.y+b.h);c.lineTo(b.x,b.y);c.lineTo(x1-2,b.y);c.bezierCurveTo(x1+6+m,b.y+5,x1+3-m,b.y+b.h-6,x1+5,b.y+b.h);c.closePath();
   c.fillStyle=L(c,b.x,0,b.x+b.w,0,[[0,"#00a7d8"],[.42,"#1fe0ff"],[S9+.02,"#8af5d0"],[.68,"#ffb13a"],[1,"#ff3324"]]);c.fill();c.restore();c.fillStyle=L(c,0,b.y,0,b.y+b.h,[[0,"rgba(255,255,255,.25)"],[.5,"rgba(255,255,255,0)"],[1,"rgba(0,20,40,.45)"]]);c.fillRect(b.x,b.y,x1-b.x,b.h);
   for(let i=0;i<9;i++){const k=(i*.137+t*.02*(1+i%3))%1,x=b.x+k*(b.w);if(x<x1-3){circ(c,x,b.y+b.h*(.35+.5*((i*.37)%1)),.7+i%3*.45);c.fillStyle="rgba(255,255,255,.45)";c.fill()}}
   const px=b.x+8+(b.w-16)*cl(pk);c.fillStyle="#fff";c.fillRect(px-.7,b.y+2,1.4,b.h-4)});
  T(c,sT(r),26,81,17,"#14191e",{a:"left",w:800});T(c,dB(r)+" dBm",w-15,81,12,"#3a424a",{a:"right",w:600})},
 over(c,w){const b=this.t(w);clip(c,b,()=>{rr(c,b.x+6,b.y+2.4,b.w-12,5.4,2.7);c.fillStyle=L(c,0,b.y+2,0,b.y+8,[[0,"rgba(255,255,255,.85)"],[1,"rgba(255,255,255,.12)"]]);c.fill();rr(c,b.x+10,b.y+b.h-4,b.w-20,1.6,.8);c.fillStyle="rgba(255,255,255,.28)";c.fill()});path(c,b);c.strokeStyle="rgba(255,255,255,.75)";c.lineWidth=.8;c.stroke()}},
{// Porcelana: biała, spokojna, jak szwajcarski zegar
 under(c,w){rim(c,w,[[0,"#ffffff"],[.5,"#dfe2e5"],[1,"#aeb3b8"]]);const b=win(4,w);path(c,b);c.fillStyle=L(c,0,0,0,100,[[0,"#ffffff"],[1,"#eceef0"]]);c.fill();
  const g=wide(w,{top:33});ticks(c,g,{in:1,col:"#15181b",red:"#e2231a",len:[4,4,9],lw:[.55,.8,2.6]});labels(c,g,g.r-17,11.5,{col:"#15181b",red:"#e2231a",w:700});T(c,"S",w*.07,82,13,"#15181b",{w:700});T(c,"dB",w*.93,82,9,"#e2231a",{w:700});recess(c,b,.35)},
 dyn(c,w,p){clip(c,win(4,w),()=>{const g=wide(w,{top:33});needle(c,g,p,{r0:30,r1:g.r-3,w0:2.4,w1:2.4,col:"#e2231a",sh:.22});const [x,y]=g.P(g.r-3,cl(p));c.save();sh(c,"rgba(0,0,0,.3)",2,1,1.5);circ(c,x,y,4.2);c.fillStyle="#e2231a";c.fill();c.restore()})},
 over(c,w){const b=win(4,w);clip(c,b,()=>{c.beginPath();c.ellipse(w/2,107,26,17,0,PI,2*PI);c.fillStyle=L(c,0,90,0,98,[[0,"#fff"],[1,"#b9bec3"]]);c.fill();c.strokeStyle="rgba(0,0,0,.18)";c.lineWidth=.5;c.stroke()});glass(c,b,.9);
  c.save();path(c,b);c.clip();c.fillStyle=L(c,0,4,0,40,[[0,"rgba(120,150,175,.20)"],[1,"rgba(120,150,175,0)"]]);c.beginPath();c.moveTo(0,0);c.lineTo(w,0);c.lineTo(w,20);c.bezierCurveTo(w*.7,48,w*.3,48,0,34);c.fill();c.restore()}}];
// i = 0..9, p = wskazówka 0..1, pk = szczyt 0..1, raw = średnia 0..255, d = piksele na jednostkę CSS (z powiększeniem okna S-metra)
let cache=null;
function draw(cv,i,p,pk,raw,d){const s=M[i],W=cv.clientWidth,H=cv.clientHeight;if(!W||!H)return;const X=Math.round(W*d),Y=Math.round(H*d),k=Y/100,w=X/k,key=[i,X,Y].join();
  if(cv.width!==X||cv.height!==Y){cv.width=X;cv.height=Y}
  if(!cache||cache.key!==key){const mk=n=>{const o=document.createElement("canvas");o.width=X;o.height=Y;const c=o.getContext("2d");c.scale(k,k);sd=5+i;s[n](c,w);return o};cache={key,u:mk("under"),o:mk("over")}}
  const c=cv.getContext("2d");c.setTransform(1,0,0,1,0,0);c.clearRect(0,0,X,Y);c.drawImage(cache.u,0,0);c.setTransform(k,0,0,k,0,0);c.save();s.dyn(c,w,p,pk,raw);c.restore();
  c.setTransform(1,0,0,1,0,0);c.drawImage(cache.o,0,0)}
// K = klocki dla smxmas.js
return {M,draw,K:{PI,S9,MONO,SERIF,MK,TK,L,R,rr,circ,sh,no,T,rnd,rim,win,path,recess,glass,geo,arc,ticks,labels,clip,cl,sT,dB,needle,hub}}})();
