// SPDX-License-Identifier: GPL-3.0-only
// 2.2.0 (t632): 10 stylow S-metra (sama skala S). Styl 1 = dotychczasowy S-metr z v1.js (drawNeedle, bez zmian).
// 3.3.0: style 11-20 (ze szklem) sa w smglass.js, swiateczne 21-24 w smxmas.js.
// Klik w lewa/prawa polowe tarczy = poprzedni/nastepny styl (P.smStyle 1..N, N=20, w swieta 24 – smxmas.js; "Zeruj wyglad" wraca do 1).
// Wspolne klocki: ramka, tarcza, luk skali, wskazowka, linijka segmentow, odczyt; kazdy styl = warstwa stala (cache) + ruchoma.
Object.assign(T.pl,{smStyle:"S-metr",smS1:"Bazowy (protoplasta)",smS2:"Bursztyn Yaesu",smS3:"Niebieski Icom",smS4:"Vintage",smS5:"Studyjny hybrydowy",
 smS6:"Linijka LED",smS7:"Neon VU",smS8:"SDR Pro",smS9:"Zielony VFD",smS10:"OLED minimalny"});
Object.assign(T.en,{smStyle:"S-meter",smS1:"Base (original)",smS2:"Yaesu amber",smS3:"Icom blue",smS4:"Vintage",smS5:"Studio hybrid",
 smS6:"LED bar",smS7:"Neon VU",smS8:"SDR Pro",smS9:"Green VFD",smS10:"Minimal OLED"});
(()=>{
const N=10+SMG.M.length,S9=130/255,PI=Math.PI,SANS='"Segoe UI",Arial,sans-serif',SERIF='"DejaVu Serif",Georgia,serif',MONO='Consolas,"DejaVu Sans Mono",monospace';
const pS=s=>130*s/9/255,pD=d=>(130+125*d/60)/255,clamp=(x,a=0,b=1)=>Math.max(a,Math.min(b,x));
const MK=[["1",pS(1)],["3",pS(3)],["5",pS(5)],["7",pS(7)],["9",pS(9)],["+20",pD(20)],["+40",pD(40)],["+60",pD(60)]];
const TK=[];for(let i=1;i<=18;i++)TK.push([pS(i/2),i%2?0:(i/2)%2?2:1]);for(let d=5;d<=60;d+=5)TK.push([pD(d),[20,40,60].includes(d)?2:d%10?0:1]);
const sTxt=raw=>raw<=130?"S"+Math.round(raw/130*9):"S9+"+Math.round((raw-130)/125*12)*5;
const dBm=raw=>Math.round(raw<=130?-127+54*raw/130:-73+(raw-130)/125*60)+" dBm";
const font=(px,w,f)=>(w||700)+" "+Math.max(7,Math.round(px))+"px "+(f||SANS);
const rr=(c,x,y,w,h,r)=>{c.beginPath();c.moveTo(x+r,y);c.arcTo(x+w,y,x+w,y+h,r);c.arcTo(x+w,y+h,x,y+h,r);c.arcTo(x,y+h,x,y,r);c.arcTo(x,y,x+w,y,r);c.closePath()};
const grad=(g,st)=>{for(const [o,col] of st)g.addColorStop(o,col);return g};
const lin=(c,x0,y0,x1,y1,st)=>grad(c.createLinearGradient(x0,y0,x1,y1),st);
const rad=(c,x,y,r0,r1,st)=>grad(c.createRadialGradient(x,y,r0,x,y,r1),st);
// kolor wg pozycji 0..1 (lista [pozycja,"#rrggbb"])
const ramp=st=>t=>{let i=1;while(i<st.length-1&&t>st[i][0])i++;const [a,ca]=st[i-1],[b,cb]=st[i],k=clamp((t-a)/(b-a||1)),h=s=>[1,3,5].map(j=>parseInt(s.slice(j,j+2),16)),A=h(ca),B=h(cb);
  return "rgb("+A.map((v,j)=>Math.round(v+(B[j]-v)*k)).join(",")+")"};
const HEAT=ramp([[0,"#22c55e"],[.3,"#84cc16"],[S9,"#facc15"],[.72,"#f97316"],[1,"#ef4444"]]);
const SDRC=ramp([[0,"#1d4ed8"],[.3,"#06b6d4"],[S9,"#a3e635"],[.7,"#facc15"],[.85,"#f97316"],[1,"#ef4444"]]);
function txt(c,s,x,y,o){c.font=font(o.fs,o.fw,o.ff);c.fillStyle=o.col;c.textAlign=o.al||"center";c.textBaseline="middle";
  if(o.glow){c.save();c.shadowColor=o.glow;c.shadowBlur=o.gb||6;c.fillText(s,x,y);c.restore()}else c.fillText(s,x,y)}
// ramka: chrome (srebrna ze srubami), black (czarna), blue (czarna z niebieska poswiata), none (sama czern)
function bezel(c,W,H,kind){
  if(kind==="chrome"){c.fillStyle=lin(c,0,0,0,H,[[0,"#f2f4f6"],[.18,"#979da6"],[.5,"#e4e7ea"],[.82,"#6a7079"],[1,"#c6cad0"]])}
  else c.fillStyle=lin(c,0,0,0,H,kind==="none"?[[0,"#050505"],[1,"#000"]]:[[0,"#3b3f45"],[.5,"#17191c"],[1,"#0a0b0d"]]);
  rr(c,.5,.5,W-1,H-1,8);c.fill();c.lineWidth=1;c.strokeStyle=kind==="blue"?"rgba(70,150,255,.85)":"rgba(0,0,0,.65)";
  if(kind==="blue"){c.save();c.shadowColor="#3b82f6";c.shadowBlur=6;c.stroke();c.restore()}else c.stroke();
  c.strokeStyle=kind==="chrome"?"rgba(255,255,255,.65)":"rgba(255,255,255,.10)";rr(c,2,2,W-4,H-4,7);c.stroke();
  const m=kind==="none"?3:6,b={bx:m,by:m,bw:W-2*m,bh:H-2*m};rr(c,m-1.5,m-1.5,b.bw+3,b.bh+3,5);c.fillStyle="#050505";c.fill();return b}
function face(c,b,fill){rr(c,b.bx,b.by,b.bw,b.bh,4);c.fillStyle=fill;c.fill()}
function screws(c,b){for(const [x,y] of [[b.bx+6,b.by+6],[b.bx+b.bw-6,b.by+6],[b.bx+6,b.by+b.bh-6],[b.bx+b.bw-6,b.by+b.bh-6]]){
  c.fillStyle=rad(c,x-.8,y-.8,.3,3,[[0,"#f4f4f4"],[.6,"#8b9097"],[1,"#3a3d42"]]);c.beginPath();c.arc(x,y,2.6,0,2*PI);c.fill();
  c.strokeStyle="rgba(20,20,20,.7)";c.lineWidth=.8;c.beginPath();c.moveTo(x-1.8,y+1.1);c.lineTo(x+1.8,y-1.1);c.stroke()}}
function glass(c,b,a){c.fillStyle=lin(c,0,b.by,0,b.by+b.bh*.55,[[0,"rgba(255,255,255,"+a+")"],[1,"rgba(255,255,255,0)"]]);
  c.beginPath();c.moveTo(b.bx,b.by);c.lineTo(b.bx+b.bw,b.by);c.lineTo(b.bx+b.bw,b.by+b.bh*.16);c.quadraticCurveTo(b.bx+b.bw/2,b.by+b.bh*.40,b.bx,b.by+b.bh*.28);c.closePath();c.fill()}
// geometria luku: os ponizej tarczy (pk), szczyt luku na wysokosci tk, polowa kata th
function geo(b,o){o=o||{};const th=(o.th||48)*PI/180,cx=b.bx+b.bw/2,cy=b.by+b.bh*(o.pk||1.55),R=cy-(b.by+b.bh*(o.tk||.36));
  return {cx,cy,R,ang:p=>-PI/2-th+2*th*p,P:(r,a)=>[cx+Math.cos(a)*r,cy+Math.sin(a)*r]}}
function arcScale(c,g,o){const {cx,cy,R,ang,P}=g,lw=o.lw||2,fs=o.fs,L=[.03,.05,.075].map(x=>x*R*(o.tl||1)),dir=o.inward?-1:1;
  c.save();c.lineCap="butt";c.lineWidth=lw;
  for(const [p0,p1,col,gl] of [[0,S9,o.col,o.glow],[S9,1,o.red,o.glowRed||o.glow]]){c.shadowColor=gl||"transparent";c.shadowBlur=gl?(o.gb||6):0;c.strokeStyle=col;c.beginPath();c.arc(cx,cy,R,ang(p0),ang(p1));c.stroke()}
  if(o.wedge){c.fillStyle=o.red;c.beginPath();for(let i=0;i<=24;i++){const [x,y]=P(R+lw/2,ang(S9+(1-S9)*i/24));i?c.lineTo(x,y):c.moveTo(x,y)}
    for(let i=24;i>=0;i--){const [x,y]=P(R+lw/2+o.wedge*i/24,ang(S9+(1-S9)*i/24));c.lineTo(x,y)}c.fill()}
  c.shadowBlur=0;for(const [p,lv] of TK){const a=ang(p),r1=R+dir*lw/2,[x1,y1]=P(r1,a),[x2,y2]=P(r1+dir*L[lv],a);
    c.strokeStyle=p>S9+1e-6?o.red:o.col;c.lineWidth=lv===2?Math.max(1.4,lw*.7):lv?1.1:.8;c.beginPath();c.moveTo(x1,y1);c.lineTo(x2,y2);c.stroke()}
  const lr=R+lw/2+Math.max(o.inward?0:L[2],o.wedge||0)+fs*.72;
  for(const [t,p] of MK){if(o.lab&&!o.lab.includes(t))continue;const red=p>S9+1e-6,[x,y]=P(lr,ang(p));
    txt(c,t,x,y,{fs:t==="9"?fs*1.08:fs,fw:o.fw,ff:o.ff,col:red?(o.labRed||o.red):(o.labCol||o.col),glow:o.labGlow})}
  c.restore()}
// zwezana wskazowka od dolnej krawedzi tarczy (lub od r0) do luku
function needle(c,g,b,p,o){const {cx,cy,R,ang}=g,a=ang(clamp(p,-.02,1.02)),ux=Math.cos(a),uy=Math.sin(a),nx=-uy,ny=ux;
  const r0=o.r0||(cy-b.by-b.bh-2)/Math.max(.2,-uy),rt=R+(o.over!=null?o.over:R*.07),w0=o.w0||3,w1=o.w1||1.2;
  const poly=(dx,dy)=>{c.beginPath();c.moveTo(cx+ux*r0+nx*w0/2+dx,cy+uy*r0+ny*w0/2+dy);c.lineTo(cx+ux*rt+nx*w1/2+dx,cy+uy*rt+ny*w1/2+dy);
    c.lineTo(cx+ux*rt-nx*w1/2+dx,cy+uy*rt-ny*w1/2+dy);c.lineTo(cx+ux*r0-nx*w0/2+dx,cy+uy*r0-ny*w0/2+dy);c.closePath()};
  if(o.sh){c.save();c.filter="blur(2px)";c.fillStyle=o.sh;poly(2,3);c.fill();c.restore()}
  c.save();if(o.glow){c.shadowColor=o.glow;c.shadowBlur=o.gb||6}c.fillStyle=o.col;poly(0,0);c.fill();c.restore()}
// linijka segmentow (pozioma) z kropka/segmentem szczytu; hf(i) = wysokosc segmentu 0..1 (slupki SDR)
function segBar(c,x,y,w,h,n,p,pk,o){const gap=o.gap!=null?o.gap:Math.max(1,w/n*.28),sw=(w-gap*(n-1))/n,pi=Math.min(n-1,Math.floor(pk*n));
  for(let i=0;i<n;i++){const t=(i+.5)/n,on=t<=p,hh=h*(o.hf?o.hf(i/(n-1)):1),sx=x+i*(sw+gap),sy=y+h-hh;
    c.fillStyle=o.col(t);c.globalAlpha=o.dyn?(on?1:i===pi&&o.peak?.95:0):(o.off||.14);if(!c.globalAlpha)continue;
    if(o.dyn&&on&&o.glow){c.shadowColor=o.col(t);c.shadowBlur=o.glow}else c.shadowBlur=0;
    rr(c,sx,sy,sw,hh,Math.min(1.5,sw/3));c.fill()}
  c.globalAlpha=1;c.shadowBlur=0}
function hLabels(c,x,w,y,fs,o){for(const [t,p] of (o.list||MK))txt(c,t,x+p*w,y,{fs,fw:o.fw||600,ff:o.ff,col:p>S9+1e-6?o.red:o.col,glow:o.glow})}
function box(c,x,y,w,h,o){rr(c,x,y,w,h,3);c.fillStyle=o.fill||"#07080a";c.fill();c.lineWidth=1;c.strokeStyle=o.line||"rgba(255,255,255,.18)";c.stroke()}

// ---------------- 10 stylow: under = warstwa stala, over = stala nad wskazowka, dyn = ruchoma (p = wskazowka 0..1, pk = szczyt, raw = surowe 0..255)
const ST=[null,null,
 {// 2: bursztynowe podswietlenie Yaesu
  under(c,x){const b=x.b=bezel(c,x.W,x.H,"chrome");face(c,b,rad(c,b.bx+b.bw/2,b.by+b.bh*1.1,4,b.bw*.6,[[0,"#5a3510"],[.45,"#24140a"],[1,"#0b0604"]]));
   c.save();rr(c,b.bx,b.by,b.bw,b.bh,4);c.clip();c.fillStyle=rad(c,b.bx+b.bw/2,b.by+b.bh,2,b.bh*1.1,[[0,"rgba(255,170,60,.35)"],[1,"rgba(255,170,60,0)"]]);c.fillRect(b.bx,b.by,b.bw,b.bh);
   const g=x.g=geo(b),fs=b.bh*.13;arcScale(c,g,{col:"#ffb84d",red:"#ff3d2e",lw:g.R*.03,fs,glow:"rgba(255,170,60,.8)",glowRed:"rgba(255,70,40,.8)",labCol:"#ffd07a",labRed:"#ff5b48"});
   arcScale(c,{...g,R:g.R*.84},{col:"rgba(255,184,77,.5)",red:"rgba(255,90,70,.55)",lw:1,tl:.6,fs,lab:[]});
   txt(c,"S",b.bx+b.bw*.07,b.by+b.bh*.40,{fs:fs*1.6,col:"#ffc56b",glow:"rgba(255,170,60,.7)"});c.restore();screws(c,b)},
  over(c,x){const b=x.b,cx=b.bx+b.bw/2;c.save();rr(c,b.bx,b.by,b.bw,b.bh,4);c.clip();
   c.fillStyle=lin(c,0,b.by+b.bh*.78,0,b.by+b.bh,[[0,"#3a3a3e"],[.5,"#1b1b1e"],[1,"#050506"]]);c.beginPath();c.ellipse(cx,b.by+b.bh*1.05,b.bw*.2,b.bh*.27,0,PI,2*PI);c.fill();
   c.strokeStyle="rgba(255,190,110,.55)";c.lineWidth=1;c.stroke();glass(c,b,.16);c.restore()},
  dyn(c,x,p){needle(c,x.g,x.b,p,{col:"#ff3b2a",glow:"rgba(255,80,40,.75)",w0:3.4,w1:1.3,sh:"rgba(0,0,0,.5)"})}},
 {// 3: precyzyjny niebieski Icom
  under(c,x){const b=x.b=bezel(c,x.W,x.H,"black");face(c,b,lin(c,0,b.by,0,b.by+b.bh,[[0,"#13294a"],[1,"#060f1c"]]));
   const g=x.g=geo(b),fs=b.bh*.13;arcScale(c,g,{col:"#e6f2ff",red:"#ff4a4a",lw:g.R*.028,fs,labCol:"#f4f9ff"});
   arcScale(c,{...g,R:g.R*.83},{col:"rgba(160,190,225,.6)",red:"rgba(255,110,110,.6)",lw:1,tl:.6,fs,lab:[],inward:true});
   c.strokeStyle="rgba(42,168,255,.14)";c.lineWidth=b.bh*.05;c.beginPath();c.arc(g.cx,g.cy,g.R*.72,g.ang(0),g.ang(1));c.stroke();
   txt(c,"S",b.bx+b.bw*.07,b.by+b.bh*.40,{fs:fs*1.6,col:"#7cc4ff"});txt(c,"dB",b.bx+b.bw*.95,b.by+b.bh*.84,{fs:fs*.85,col:"#ff6b6b",al:"right"})},
  over(c,x){glass(c,x.b,.12)},
  dyn(c,x,p){const g=x.g;c.save();c.lineCap="round";c.lineWidth=x.b.bh*.05;c.strokeStyle=lin(c,g.cx-g.R,0,g.cx+g.R,0,[[0,"#1e6fd9"],[1,"#38e8ff"]]);c.shadowColor="#2aa8ff";c.shadowBlur=6;
   c.beginPath();c.arc(g.cx,g.cy,g.R*.72,g.ang(0),g.ang(clamp(p,.001,1)));c.stroke();c.restore();
   needle(c,g,x.b,p,{col:"#ff2d2d",w0:2.6,w1:1,sh:"rgba(0,0,0,.45)"})}},
 {// 4: vintage – postarzona tarcza, czarna wskazowka, czerwony klin powyzej S9
  under(c,x){const b=x.b=bezel(c,x.W,x.H,"chrome");face(c,b,rad(c,b.bx+b.bw/2,b.by+b.bh*.55,b.bh*.1,b.bw*.6,[[0,"#fbf1d4"],[.55,"#ecd8a6"],[1,"#b4914f"]]));
   c.save();rr(c,b.bx,b.by,b.bw,b.bh,4);c.clip();let s=7;const rnd=()=>(s=(s*16807)%2147483647)/2147483647;
   for(let i=0;i<b.bw*b.bh/14;i++){c.fillStyle="rgba(110,70,20,"+(.04+rnd()*.08).toFixed(3)+")";c.fillRect(b.bx+rnd()*b.bw,b.by+rnd()*b.bh,1,1)}
   const g=x.g=geo(b,{tk:.40}),fs=b.bh*.14;arcScale(c,g,{col:"#1d160a",red:"#b3191c",lw:g.R*.022,fs,wedge:g.R*.06,inward:true,ff:SERIF,labCol:"#1d160a"});
   txt(c,"SIGNAL",g.cx,b.by+b.bh*.66,{fs:fs*.62,fw:600,ff:SERIF,col:"rgba(40,28,10,.8)"});txt(c,"S",b.bx+b.bw*.07,b.by+b.bh*.42,{fs:fs*1.5,ff:SERIF,col:"#1d160a"});
   txt(c,"dB",b.bx+b.bw*.95,b.by+b.bh*.84,{fs:fs*.8,ff:SERIF,col:"#9c1518",al:"right"});
   c.fillStyle=rad(c,b.bx+b.bw/2,b.by+b.bh/2,b.bh*.5,b.bw*.62,[[.6,"rgba(0,0,0,0)"],[1,"rgba(70,40,0,.35)"]]);c.fillRect(b.bx,b.by,b.bw,b.bh);c.restore();screws(c,b)},
  over(c,x){const b=x.b,cx=b.bx+b.bw/2;c.save();rr(c,b.bx,b.by,b.bw,b.bh,4);c.clip();
   c.fillStyle=lin(c,0,b.by+b.bh*.8,0,b.by+b.bh,[[0,"#f3dc9a"],[.4,"#a9832f"],[1,"#5e4514"]]);c.beginPath();c.ellipse(cx,b.by+b.bh*1.04,b.bw*.13,b.bh*.22,0,PI,2*PI);c.fill();
   c.fillStyle=rad(c,cx-1,b.by+b.bh*.9-1,.5,4,[[0,"#ff9a9a"],[.5,"#b3191c"],[1,"#4a0607"]]);c.beginPath();c.arc(cx,b.by+b.bh*.9,3.2,0,2*PI);c.fill();
   glass(c,b,.24);c.restore()},
  dyn(c,x,p){needle(c,x.g,x.b,p,{col:"#16110a",w0:2.4,w1:.9,sh:"rgba(60,40,0,.35)"})}},
 {// 5: studyjny hybrydowy – luk, pas kolorowych segmentow, krotka wskazowka, odczyt S i dBm
  under(c,x){const b=x.b=bezel(c,x.W,x.H,"black");face(c,b,lin(c,0,b.by,0,b.by+b.bh,[[0,"#1a1d22"],[1,"#0b0d10"]]));
   const g=x.g=geo(b,{pk:2.4,tk:.33,th:30}),fs=b.bh*.12;arcScale(c,g,{col:"#eef0f3",red:"#ff4a3a",lw:1.6,fs,tl:.8});
   x.seg=(c,p,dyn)=>{const n=30,g=x.g;for(let i=0;i<n;i++){const t=(i+.5)/n;if(dyn&&t>p)break;const a0=g.ang(i/n)+.004,a1=g.ang((i+1)/n)-.004;
     c.fillStyle=HEAT(t);c.globalAlpha=dyn?1:.13;c.beginPath();c.arc(g.cx,g.cy,g.R-3,a0,a1);c.arc(g.cx,g.cy,g.R-3-b.bh*.14,a1,a0,true);c.closePath();c.fill()}c.globalAlpha=1};
   x.seg(c,0,false);box(c,g.cx-b.bw*.12,b.by+b.bh*.62,b.bw*.24,b.bh*.32,{});txt(c,"S",b.bx+b.bw*.06,b.by+b.bh*.36,{fs:fs*1.6,col:"#f4f6f8"})},
  dyn(c,x,p,pk,raw){const b=x.b,g=x.g;c.save();c.shadowColor="rgba(250,204,21,.6)";c.shadowBlur=5;x.seg(c,p,true);c.restore();
   needle(c,g,b,p,{col:"#ff3b30",w0:2.2,w1:1,r0:g.R-b.bh*.24,over:5});
   txt(c,sTxt(raw),g.cx,b.by+b.bh*.785,{fs:b.bh*.2,ff:MONO,col:"#ffffff"});
   txt(c,dBm(raw),b.bx+b.bw*.96,b.by+b.bh*.80,{fs:b.bh*.12,fw:600,ff:MONO,col:"#7fd0ff",al:"right"});
   txt(c,"PK "+sTxt(pk*255),b.bx+b.bw*.04,b.by+b.bh*.80,{fs:b.bh*.11,fw:600,ff:MONO,col:"#9aa3ad",al:"left"})}},
 {// 6: linijka LED z segmentem szczytu
  under(c,x){const b=x.b=bezel(c,x.W,x.H,"black");face(c,b,lin(c,0,b.by,0,b.by+b.bh,[[0,"#16181c"],[1,"#0b0c0e"]]));
   x.bar=[b.bx+b.bw*.11,b.by+b.bh*.34,b.bw*.86,b.bh*.24];hLabels(c,x.bar[0],x.bar[2],b.by+b.bh*.17,b.bh*.12,{col:"#f2f4f7",red:"#ff4d3d"});
   segBar(c,...x.bar,32,0,0,{col:HEAT,off:.16});txt(c,"S",b.bx+b.bw*.05,b.by+b.bh*.42,{fs:b.bh*.24,col:"#f4f6f8"});
   box(c,b.bx+b.bw*.03,b.by+b.bh*.68,b.bw*.2,b.bh*.27,{})},
  dyn(c,x,p,pk,raw){const b=x.b;segBar(c,...x.bar,32,p,pk,{col:HEAT,dyn:true,peak:true,glow:6});
   txt(c,sTxt(raw),b.bx+b.bw*.13,b.by+b.bh*.82,{fs:b.bh*.17,ff:MONO,col:"#fff"});
   txt(c,dBm(raw),b.bx+b.bw*.27,b.by+b.bh*.82,{fs:b.bh*.13,fw:600,ff:MONO,col:"#d6dbe1",al:"left"});
   txt(c,"PEAK "+sTxt(pk*255),b.bx+b.bw*.97,b.by+b.bh*.82,{fs:b.bh*.11,fw:600,ff:MONO,col:"#ff9a3c",al:"right"})}},
 {// 7: neonowy VU – swiecacy niebieski luk, biala wskazowka
  under(c,x){const b=x.b=bezel(c,x.W,x.H,"blue");face(c,b,rad(c,b.bx+b.bw/2,b.by+b.bh*.8,4,b.bw*.6,[[0,"#10213d"],[1,"#03060c"]]));
   const g=x.g=geo(b),fs=b.bh*.13;arcScale(c,g,{col:"#3fa9ff",red:"#ff3b5c",lw:g.R*.035,fs,glow:"rgba(60,160,255,.95)",glowRed:"rgba(255,60,90,.9)",gb:10,labCol:"#bfe3ff",labRed:"#ff6b85"});
   txt(c,"S - M E T E R",g.cx,b.by+b.bh*.68,{fs:fs*.7,fw:600,col:"#8fc8ff",glow:"rgba(60,160,255,.6)"});
   txt(c,"S",b.bx+b.bw*.07,b.by+b.bh*.40,{fs:fs*1.6,col:"#3fa9ff",glow:"rgba(60,160,255,.8)"});
   txt(c,"dB",b.bx+b.bw*.95,b.by+b.bh*.84,{fs:fs*.85,col:"#ff6b85",al:"right"})},
  over(c,x){glass(c,x.b,.10)},
  dyn(c,x,p){needle(c,x.g,x.b,p,{col:"#f4f7ff",glow:"rgba(170,215,255,.9)",gb:8,w0:2.6,w1:1})}},
 {// 8: SDR Pro – duzy odczyt + rosnace slupki
  under(c,x){const b=x.b=bezel(c,x.W,x.H,"black");face(c,b,lin(c,0,b.by,0,b.by+b.bh,[[0,"#0c1c38"],[1,"#040912"]]));
   x.bar=[b.bx+b.bw*.37,b.by+b.bh*.30,b.bw*.6,b.bh*.62];x.hf=t=>.16+.84*t;
   hLabels(c,x.bar[0],x.bar[2],b.by+b.bh*.15,b.bh*.105,{col:"#7dd3fc",red:"#fb923c",list:[["S1",pS(1)],...MK.slice(1)]});
   segBar(c,...x.bar,24,0,0,{col:SDRC,off:.13,hf:x.hf});txt(c,"S-METER",b.bx+b.bw*.17,b.by+b.bh*.17,{fs:b.bh*.12,col:"#38bdf8"});
   box(c,b.bx+b.bw*.04,b.by+b.bh*.68,b.bw*.27,b.bh*.25,{line:"rgba(56,189,248,.35)",fill:"#06101e"})},
  dyn(c,x,p,pk,raw){const b=x.b,[bx,by,bw,bh]=x.bar;segBar(c,...x.bar,24,p,pk,{col:SDRC,dyn:true,hf:x.hf,glow:5});
   c.fillStyle="#67e8f9";c.shadowColor="#22d3ee";c.shadowBlur=6;c.fillRect(bx+clamp(pk)*bw-1,by-2,2,bh+2);c.shadowBlur=0;
   txt(c,sTxt(raw),b.bx+b.bw*.17,b.by+b.bh*.45,{fs:b.bh*(raw>130?.22:.32),col:"#7dd3fc",glow:"rgba(56,189,248,.6)"});
   txt(c,dBm(raw),b.bx+b.bw*.175,b.by+b.bh*.805,{fs:b.bh*.13,fw:600,ff:MONO,col:"#e0f2fe"})}},
 {// 9: zielony VFD – fosforowa linijka i odczyt
  under(c,x){const b=x.b=bezel(c,x.W,x.H,"black");face(c,b,rad(c,b.bx+b.bw/2,b.by+b.bh/2,4,b.bw*.6,[[0,"#0a1d16"],[1,"#020806"]]));
   c.save();rr(c,b.bx,b.by,b.bw,b.bh,4);c.clip();c.fillStyle="rgba(93,255,176,.035)";for(let y=b.by;y<b.by+b.bh;y+=2)c.fillRect(b.bx,y,b.bw,1);c.restore();
   x.bar=[b.bx+b.bw*.06,b.by+b.bh*.32,b.bw*.88,b.bh*.30];x.col=t=>t>S9+.01?"#ffd166":"#5dffb0";
   hLabels(c,x.bar[0],x.bar[2],b.by+b.bh*.16,b.bh*.115,{col:"#5dffb0",red:"#ffd166",ff:MONO,glow:"rgba(93,255,176,.5)"});
   segBar(c,...x.bar,44,0,0,{col:x.col,off:.10,gap:1.4});txt(c,"RX",b.bx+b.bw*.06,b.by+b.bh*.82,{fs:b.bh*.11,ff:MONO,col:"rgba(93,255,176,.55)",al:"left"})},
  dyn(c,x,p,pk,raw){const b=x.b;segBar(c,...x.bar,44,p,pk,{col:x.col,dyn:true,peak:true,glow:7,gap:1.4});
   const o={ff:MONO,col:"#7dffc0",glow:"rgba(93,255,176,.85)",gb:8};txt(c,sTxt(raw),b.bx+b.bw*.38,b.by+b.bh*.81,{...o,fs:b.bh*.22});
   txt(c,dBm(raw),b.bx+b.bw*.94,b.by+b.bh*.81,{...o,fs:b.bh*.15,al:"right"})}},
 {// 10: minimalny OLED – cienki luk z gradientem, kropka szczytu, duzy odczyt
  under(c,x){const b=x.b=bezel(c,x.W,x.H,"none");face(c,b,"#000");const g=x.g=geo(b,{pk:.98,tk:.22,th:68});
   c.lineCap="round";c.lineWidth=b.bh*.06;c.strokeStyle="#1b1f26";c.beginPath();c.arc(g.cx,g.cy,g.R,g.ang(0),g.ang(1));c.stroke();
   for(const [t,p] of MK){const [tx,ty]=g.P(g.R+b.bh*.12,g.ang(p));txt(c,t,tx,ty,{fs:b.bh*.085,fw:600,col:p>S9+1e-6?"#fb7185":"#7c8594"})}},
  dyn(c,x,p,pk,raw){const b=x.b,g=x.g,q=clamp(p,.003,1);c.save();c.lineCap="round";c.lineWidth=b.bh*.06;
   for(const [p0,p1,col] of [[0,Math.min(q,S9),"#2dd4bf"],[S9,q,"#f43f5e"]])if(p1>p0){c.strokeStyle=col;c.shadowColor=col;c.shadowBlur=8;c.beginPath();c.arc(g.cx,g.cy,g.R,g.ang(p0),g.ang(p1));c.stroke()}
   const [px,py]=g.P(g.R,g.ang(clamp(pk)));c.shadowBlur=6;c.shadowColor="#fff";c.fillStyle="#fff";c.beginPath();c.arc(px,py,b.bh*.03,0,2*PI);c.fill();c.restore();
   txt(c,sTxt(raw),g.cx,b.by+b.bh*.66,{fs:b.bh*(raw>130?.27:.34),col:"#f8fafc"});txt(c,dBm(raw),g.cx,b.by+b.bh*.91,{fs:b.bh*.1,fw:600,ff:MONO,col:"#7c8594"})}}];

// ---------------- rysowanie: styl 1 = oryginal, 2..10 = warstwy z cache
const draw1=drawNeedle;let cache=null;
drawNeedle=function(){const st=P.smStyle|0,s=ST[st],cv=$("smNeedle"),dpr=(devicePixelRatio||1)*(window.smScale||1);
  if(st>10&&st<=N){if(!smDial)smDial={W:0};SMG.draw(cv,st-11,nP,smPos(smPk),smAvg,dpr);return}
  if(!s)return draw1();
  const c=cv.getContext("2d"),W=cv.clientWidth,H=cv.clientHeight;if(!W)return;
  if(cv.width!==Math.round(W*dpr)||cv.height!==Math.round(H*dpr)){cv.width=Math.round(W*dpr);cv.height=Math.round(H*dpr)}
  if(!smDial)smDial={W:0}; // smAnim w v1.js rysuje tylko przy ruchu wskazowki, gdy smDial jest ustawiony
  const key=st+"|"+W+"|"+H+"|"+dpr;
  if(!cache||cache.key!==key){const x={W,H},mk=f=>{if(!f)return null;const o=document.createElement("canvas");o.width=cv.width;o.height=cv.height;const k=o.getContext("2d");k.scale(dpr,dpr);f.call(s,k,x);return o};
    cache={key,x,u:mk(s.under),o:mk(s.over)}}
  const x=cache.x,b=x.b;c.setTransform(1,0,0,1,0,0);c.clearRect(0,0,cv.width,cv.height);c.drawImage(cache.u,0,0);c.setTransform(dpr,0,0,dpr,0,0);
  c.save();rr(c,b.bx,b.by,b.bw,b.bh,4);c.clip();s.dyn(c,x,nP,smPos(smPk),smAvg);c.restore();
  if(cache.o){c.setTransform(1,0,0,1,0,0);c.drawImage(cache.o,0,0)}};
// ---------------- przelaczanie klikiem + plakietka z nazwa
xmasStart(P,new Date()); // bez save(): pusty localStorage = świeża instalacja, app.js wczytuje wtedy język i ustawienia z programu
if(!(P.smStyle>=1&&P.smStyle<=N))P.smStyle=1;
smDial=null; // v1.js mógł już namalować styl 1, zanim wczytał się ten plik – narysuj wybrany bez czekania na ruch wskazówki
const cv=$("smNeedle"),badge=document.createElement("div");badge.className="smbadge";cv.parentElement.appendChild(badge);cv.style.cursor="pointer";let bt=0;
function smSet(n){P.smStyle=n;save();cache=null;smDial=null;drawNeedle();
  badge.textContent=lx("smStyle")+" "+n+"/"+N+": "+lx("smS"+n);badge.classList.add("on");clearTimeout(bt);bt=setTimeout(()=>badge.classList.remove("on"),1600)}
cv.addEventListener("click",e=>{const r=cv.getBoundingClientRect(),d=e.clientX-r.left<r.width/2?-1:1;smSet(((P.smStyle|0)-1+d+N)%N+1)});
window.smSet=smSet;
})();
