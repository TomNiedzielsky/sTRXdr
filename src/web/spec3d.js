// SPDX-License-Identifier: GPL-3.0-only
"use strict";
// 3.1.0 (C1): widmo 3D – nowy typ widma (WebGL2) w miejscu wodospadu, nad nim mniejszy wykres.
// Oś X i czas (w dół) jak w wodospadzie; siła sygnału = głębokość: mocne wstęgi wychodzą do przodu.
// Płaszczyzna odniesienia (z=0) pokrywa się z osią wykresu, więc klik i strojenie działają jak w wodospadzie
// (płótna 3D nie łapią myszy – klik trafia w #wf pod spodem). Ukryte przy widmie ze sweepu S-metra.

// ---- Matematyka rzutu (wspólna dla shadera, nakładki i testu testdata/spec3d_test.js) ----
// k ∈ [0, kmax): 0 = płaszczyzna odniesienia (oś wykresu), większe = bliżej widza (mocniejsza wstęga).
// Wstęga od razu ma swoją głębokość i tylko spada (decyzja Tomka: bez „wchodzenia w głąb”).
function s3Proj(x,y,k,cx,cy){const s=1/(1-k);return [cx+(x-cx)*s,cy+(y-cy)*s,s]}
// Wstęgi (3.1.0, prośba Tomka: płaskie, jedna wstęga = jedna głębokość): w wierszu szukamy grup sąsiednich binów nad progiem
// (wygładzenie 1-2-1, przerwa do GAP binów nie dzieli wstęgi, brzegi +1 bin). C2 – śledzenie stacji: każda wstęga jest
// dopasowywana do „śladu” z poprzednich wierszy (największa wspólna szerokość) i dziedziczy jego głębokość, zmienianą powoli
// (szybciej w górę, wolno w dół). Ślad żyje TTL wierszy bez sygnału, więc przerwy w CW nie zmieniają głębokości.
// Wynik: 0 = tło (nie rysujemy), 1…255 = głębokość całej wstęgi. Stan śladów: st={tr:[]}.
const S3_GAP=2,S3_TTL=12,S3_UP=0.2,S3_DOWN=0.03;
function s3Bands(bins,st,thr,hi,out){const n=bins.length;out.fill(0);
  const sm=i=>(bins[Math.max(0,i-1)]+2*bins[i]+bins[Math.min(n-1,i+1)])/4,on=i=>i>=0&&i<n&&sm(i)>=thr;
  const seen=new Set();let i=0;
  while(i<n){if(!on(i)){i++;continue}
    let j=i,gap=0;while(j+1<n&&gap<=S3_GAP){if(on(j+1+gap)){j=j+1+gap;gap=0}else gap++}
    const a=Math.max(0,i-1),b=Math.min(n-1,j+1);let m=0;for(let x=i;x<=j;x++)m=Math.max(m,sm(x));
    const tn=Math.max(0,Math.min(1,(m-thr)/Math.max(1,hi-thr)));
    let best=null,bo=0;for(const tr of st.tr){const o=Math.min(b,tr.b)-Math.max(a,tr.a)+1;if(o>bo){bo=o;best=tr}}
    if(best){best.t+=(tn-best.t)*(tn>best.t?S3_UP:S3_DOWN);if(!seen.has(best)){best.a=a;best.b=b}else{best.a=Math.min(best.a,a);best.b=Math.max(best.b,b)}best.ttl=S3_TTL}
    else{best={a,b,t:tn,ttl:S3_TTL};st.tr.push(best)}
    seen.add(best);const z=Math.round(best.t*254)+1;for(let x=a;x<=b;x++)out[x]=z;i=b+1}
  st.tr=st.tr.filter(tr=>seen.has(tr)||--tr.ttl>0);
  return out}
// Płaszczyzna VFO na głębokości k: wstęga na częstotliwości VFO (x = xv na osi) leży dokładnie na niej – ten sam rzut.
function s3PlaneX(xv,k,cx){return s3Proj(xv,0,k,cx,0)[0]}
function s3Shift(st,k){for(const tr of st.tr){tr.a-=k;tr.b-=k}} // strojenie: ślady jadą z widmem
if(typeof module!=="undefined")module.exports={s3Proj,s3Bands,s3Shift,s3PlaneX};

if(typeof document!=="undefined")(function(){
Object.assign(T.pl,{s3dDepth:"Głębia",s3dThr:"Próg",s3dTip:"Widmo 3D: mocne wstęgi wychodzą do przodu, słabe zostają w głębi. Klik – strojenie jak w wodospadzie.",
  s3dDepthTip:"Głębia efektu 3D.",s3dThrTip:"Próg i zakres 3D ustawiają się same (AUTO) tuż nad szumem. Suwak tylko koryguje: w lewo – więcej słabych sygnałów, w prawo – czystsze tło.",s3dNoGl:"Widmo 3D wymaga WebGL2 – karta graficzna lub przeglądarka go nie udostępnia.",
  s3dW:"Grubość",s3dA:"Przezroczystość",s3dFx:"Efekt",s3dFxOff:"brak",s3dFxFire:"ogień",s3dFxIce:"lód",s3dFxSpark:"iskry",cRed:"czerwony",
  s3dVfoTip:"Kursor VFO w widmie 3D: kolor, grubość i przezroczystość płaszczyzny.",s3dFxTip:"Efekt dla wstęg w paśmie odbiornika (przechodzących przez VFO): ogień, lód albo iskry."});
Object.assign(T.en,{s3dDepth:"Depth",s3dThr:"Threshold",s3dTip:"3D spectrum: strong signals come forward, weak ones stay deep. Click – tune as on the waterfall.",
  s3dDepthTip:"Depth of the 3D effect.",s3dThrTip:"The 3D threshold and range set themselves (AUTO) just above the noise. The slider only corrects: left – more weak signals, right – cleaner background.",s3dNoGl:"The 3D spectrum needs WebGL2 – the graphics card or browser does not provide it.",
  s3dW:"Width",s3dA:"Opacity",s3dFx:"Effect",s3dFxOff:"none",s3dFxFire:"fire",s3dFxIce:"ice",s3dFxSpark:"sparks",cRed:"red",
  s3dVfoTip:"VFO cursor in the 3D spectrum: colour, width and opacity of the plane.",s3dFxTip:"Effect for signals in the receiver passband (passing through the VFO): fire, ice or sparks."});
const DEF3={s3d:false,s3Depth:50,s3Thr:10,s3Fr:28,s3VfoC:"#ff4d3d",s3VfoW:2,s3VfoA:35,s3Fx:"off"};
const FX={off:0,fire:1,ice:2,spark:3};
for(const k in DEF3)if(P[k]===undefined)P[k]=DEF3[k];
const RING=512, wrap=$("wfWrap");
const cv=document.createElement("canvas"), ov=document.createElement("canvas");
for(const c of [cv,ov]){c.style.cssText="position:absolute;inset:0;width:100%;height:100%;pointer-events:none;display:none";wrap.insertBefore(c,$("wfTime"))}
const gl=cv.getContext("webgl2",{antialias:false,alpha:false,preserveDrawingBuffer:false}), oc=ov.getContext("2d");
let prog=null,U={},tD,tM,tL,tZ,top=0,filled=0,base=0,dirty=true,lastKey="";
let nf=0,sd=0,pk=0; // AUTO 3D: poziom szumu, rozrzut szumu, poziom najsilniejszych wstęg (średnie kroczące)
const rowB=new Uint8Array(N), rowZ=new Uint8Array(N), trk={tr:[]}, meta=new Float32Array(2);
let lastStart=0;

// Efekty w paśmie odbiornika (uFx): 1 ogień – mocniejsze palą się jaśniej, 2 lód, 3 iskry (migotanie zależne od wiersza).
const VS=`#version 300 es
uniform sampler2D uD,uM,uL,uZ;uniform int uN,uRows,uTop,uVis;uniform vec2 uSz;
uniform float uVs,uVsp,uPadL,uCx,uCy,uKmax,uLo,uKc,uRowPx,uPa,uPb,uSeed;uniform int uFx;out vec4 vC;
void main(){int i=gl_VertexID%uN,j=gl_VertexID/uN;gl_PointSize=0.;gl_Position=vec4(2.,2.,2.,1.);
 if(j>=uVis)return;int r=(uTop+j)%uRows;vec2 m=texelFetch(uM,ivec2(0,r),0).rg;float v=texelFetch(uD,ivec2(i,r),0).r*255.;
 float z=texelFetch(uZ,ivec2(i,r),0).r;if(m.y<=0.||z<=0.)return;
 float hz=m.x+(float(i)+.5)/float(uN)*m.y,x=uPadL+(hz-uVs)/uVsp*(uSz.x-uPadL),y=(float(j)+.5)*uRowPx;
 float k=(z*255.-1.)/254.*uKmax,s=1./(1.-k);
 vec2 p=vec2(uCx,uCy)+(vec2(x,y)-vec2(uCx,uCy))*s;
 gl_Position=vec4(p.x/uSz.x*2.-1.,1.-p.y/uSz.y*2.,.5-k,1.);
 gl_PointSize=clamp(max(m.y/float(uN)/uVsp*(uSz.x-uPadL),uRowPx)*s*1.08,1.,64.);
 vC=texelFetch(uL,ivec2(int(clamp((v-uLo)*uKc,0.,255.)),0),0);
 if(uFx>0&&hz>=uPa&&hz<=uPb){float L=dot(vC.rgb,vec3(.3,.5,.2)),h=fract(sin(float(i)*12.9898+(float(r)+uSeed)*78.233)*43758.5453);
  if(uFx==1)vC.rgb=mix(vec3(.85,.12,0.),vec3(1.,.9,.35),L)*(1.+.6*h*L);
  else if(uFx==2)vC.rgb=mix(vec3(.2,.5,.95),vec3(.88,.98,1.),L)*(1.+.2*h);
  else vC.rgb=h>.93-L*.15?vec3(1.):vC.rgb*1.25;}}`;
const FS=`#version 300 es
precision mediump float;in vec4 vC;out vec4 o;void main(){o=vC;}`;
function sh(t,s){const x=gl.createShader(t);gl.shaderSource(x,s);gl.compileShader(x);if(!gl.getShaderParameter(x,gl.COMPILE_STATUS))throw new Error(gl.getShaderInfoLog(x));return x}
function tex(fmt,ifmt,type,w,h){const t=gl.createTexture();gl.bindTexture(gl.TEXTURE_2D,t);
  for(const [p,v] of [[gl.TEXTURE_MIN_FILTER,gl.NEAREST],[gl.TEXTURE_MAG_FILTER,gl.NEAREST],[gl.TEXTURE_WRAP_S,gl.CLAMP_TO_EDGE],[gl.TEXTURE_WRAP_T,gl.CLAMP_TO_EDGE]])gl.texParameteri(gl.TEXTURE_2D,p,v);
  gl.texImage2D(gl.TEXTURE_2D,0,ifmt,w,h,0,fmt,type,null);return t}
function init(){if(prog)return true;if(!gl)return false;
  try{prog=gl.createProgram();gl.attachShader(prog,sh(gl.VERTEX_SHADER,VS));gl.attachShader(prog,sh(gl.FRAGMENT_SHADER,FS));gl.linkProgram(prog);
    if(!gl.getProgramParameter(prog,gl.LINK_STATUS))throw new Error(gl.getProgramInfoLog(prog))}catch(e){console.error("spec3d",e);prog=null;return false}
  gl.pixelStorei(gl.UNPACK_ALIGNMENT,1);
  tD=tex(gl.RED,gl.R8,gl.UNSIGNED_BYTE,N,RING);tM=tex(gl.RG,gl.RG32F,gl.FLOAT,1,RING);tL=tex(gl.RGBA,gl.RGBA8,gl.UNSIGNED_BYTE,256,1);tZ=tex(gl.RED,gl.R8,gl.UNSIGNED_BYTE,N,RING);
  for(const n of ["uD","uM","uL","uZ","uN","uRows","uTop","uVis","uSz","uVs","uVsp","uPadL","uCx","uCy","uKmax","uLo","uKc","uRowPx","uPa","uPb","uSeed","uFx"])U[n]=gl.getUniformLocation(prog,n);
  clear();return true}
function clear(){filled=0;base=0;dirty=true;if(!tM)return;gl.bindTexture(gl.TEXTURE_2D,tM);gl.texSubImage2D(gl.TEXTURE_2D,0,0,0,1,RING,gl.RG,gl.FLOAT,new Float32Array(RING*2))}
const active=()=>!!P.s3d&&!!prog&&!(typeof isSweep==="function"&&isSweep());
// wiersz z wfPush (app.js) – te same surowe biny co wodospad
function push(f,bins){if(!active())return;
  if(!filled||Math.abs(f.start-base)>5e6){clear();base=f.start;trk.tr=[]}
  else if(f.start!==lastStart)s3Shift(trk,Math.round((f.start-lastStart)/((f.end-f.start)/N)));
  lastStart=f.start;autoLv(bins);const [thr,hi]=s3Levels();s3Bands(bins,trk,thr,hi,rowZ);
  top=(top-1+RING)%RING;rowB.set(bins);meta[0]=f.start-base;meta[1]=f.end-f.start;
  gl.bindTexture(gl.TEXTURE_2D,tD);gl.texSubImage2D(gl.TEXTURE_2D,0,0,top,N,1,gl.RED,gl.UNSIGNED_BYTE,rowB);
  gl.bindTexture(gl.TEXTURE_2D,tM);gl.texSubImage2D(gl.TEXTURE_2D,0,0,top,1,1,gl.RG,gl.FLOAT,meta);
  gl.bindTexture(gl.TEXTURE_2D,tZ);gl.texSubImage2D(gl.TEXTURE_2D,0,0,top,N,1,gl.RED,gl.UNSIGNED_BYTE,rowZ);
  filled=Math.min(RING,filled+1);dirty=true}
// AUTO 3D (zawsze włączone, niezależne od „Poziomy” wykresu): próg tuż nad szumem, zakres do najsilniejszych wstęg
function autoLv(bins){const s=Array.from(bins).sort((a,b)=>a-b),p50=s[N>>1],p75=s[(N*3)>>2],mx=s[N-3],a=nf?0.92:0;
  nf=nf*a+p50*(1-a);sd=sd*a+Math.max(1,p75-p50)*(1-a);pk=pk*a+mx*(1-a)}
function s3Levels(){const thr=nf+2.5*sd+4+((+P.s3Thr||0)-10);return [thr,Math.max(thr+15,pk)]}
function lut(){if(!tL)return;const a=new Uint8Array(LUT.buffer.slice(0));gl.bindTexture(gl.TEXTURE_2D,tL);gl.texSubImage2D(gl.TEXTURE_2D,0,0,0,256,1,gl.RGBA,gl.UNSIGNED_BYTE,a)}
function geo(){const dpr=devicePixelRatio||1,W=wrap.clientWidth,H=wrap.clientHeight,pw=Math.round(W*dpr),ph=Math.round(H*dpr),padL=SPEC_PADL*dpr;
  return {dpr,pw,ph,padL,cx:padL+(pw-padL)/2,cy:0,rowPx:2*(+P.wf||1)*dpr,kmax:Math.max(0,Math.min(100,+P.s3Depth))/100*0.35}}
function draw(){
  const g=geo(),[lo,hi]=wfLevels();
  const key=[top,filled,view.cs|0,view.span|0,g.pw,g.ph,P.wf,P.s3Depth,P.s3Thr,P.palette,P.lookBg,view.cv|0,curMode,P.s3VfoC,P.s3VfoW,P.s3VfoA,P.s3Fx,lo|0,hi|0,hover&&hover.el===wf?hover.x:""].join("|");
  if(key===lastKey&&!dirty)return;lastKey=key;dirty=false;
  for(const c of [cv,ov])if(c.width!==g.pw||c.height!==g.ph){c.width=g.pw;c.height=g.ph}
  const vis=Math.min(filled,Math.ceil(g.ph/g.rowPx)+1);
  gl.viewport(0,0,g.pw,g.ph);const b=LUTc[0]||[0,0,0];gl.clearColor(b[0]/255,b[1]/255,b[2]/255,1);gl.clear(gl.COLOR_BUFFER_BIT|gl.DEPTH_BUFFER_BIT);
  oc.setTransform(1,0,0,1,0,0);oc.clearRect(0,0,g.pw,g.ph);
  if(!F||!vis)return;
  gl.enable(gl.DEPTH_TEST);gl.depthFunc(gl.LEQUAL);gl.useProgram(prog);
  [[tD,"uD"],[tM,"uM"],[tL,"uL"],[tZ,"uZ"]].forEach(([t,n],i)=>{gl.activeTexture(gl.TEXTURE0+i);gl.bindTexture(gl.TEXTURE_2D,t);gl.uniform1i(U[n],i)});
  gl.uniform1i(U.uN,N);gl.uniform1i(U.uRows,RING);gl.uniform1i(U.uTop,top);gl.uniform1i(U.uVis,vis);gl.uniform2f(U.uSz,g.pw,g.ph);
  gl.uniform1f(U.uVs,view.cs-base);gl.uniform1f(U.uVsp,view.span);gl.uniform1f(U.uPadL,g.padL);gl.uniform1f(U.uCx,g.cx);gl.uniform1f(U.uCy,g.cy);
  gl.uniform1f(U.uKmax,g.kmax);gl.uniform1f(U.uLo,lo);gl.uniform1f(U.uKc,255/Math.max(5,hi-lo));
  gl.uniform1f(U.uRowPx,g.rowPx);const pb=passband(curMode);gl.uniform1f(U.uPa,view.cv-base+pb[0]);gl.uniform1f(U.uPb,view.cv-base+pb[1]);
  gl.uniform1f(U.uSeed,filled);gl.uniform1i(U.uFx,FX[P.s3Fx]||0); // efekt dla wstęg w paśmie odbiornika (przechodzą przez VFO)
  gl.drawArrays(gl.POINTS,0,N*vis);
  // VFO: płaszczyzna od płaszczyzny odniesienia do pełnej głębi (na środku widać tylko kreskę); kolor, grubość, przezroczystość
  const xv=hzToX(view.cv,view.cs,view.span,g.padL,g.pw),y1=vis*g.rowPx,[xf,yf]=s3Proj(xv,y1,g.kmax,g.cx,g.cy),x0=s3Proj(xv,0,g.kmax,g.cx,g.cy)[0];
  const c=/^#[0-9a-f]{6}$/i.test(P.s3VfoC)?parseInt(P.s3VfoC.slice(1),16):0xff4d3d,a=Math.max(0,Math.min(100,+P.s3VfoA))/100,w=Math.max(1,+P.s3VfoW||1)*g.dpr;
  const col=al=>`rgba(${c>>16&255},${c>>8&255},${c&255},${Math.min(1,al)})`;
  oc.fillStyle=col(a*.45);oc.beginPath();oc.moveTo(xv,0);oc.lineTo(xv,y1);oc.lineTo(xf,yf);oc.lineTo(x0,0);oc.closePath();oc.fill();
  oc.lineWidth=w;oc.strokeStyle=col(a+.35);oc.beginPath();oc.moveTo(xv,0);oc.lineTo(xv,y1);oc.stroke();
  oc.lineWidth=Math.max(g.dpr,w/2);oc.strokeStyle=col(a*.8);oc.beginPath();oc.moveTo(x0,0);oc.lineTo(xf,yf);oc.stroke();
  if(hover&&hover.el===wf){oc.strokeStyle="rgba(255,255,255,.35)";oc.beginPath();oc.moveTo(hover.x*g.dpr,0);oc.lineTo(hover.x*g.dpr,g.ph);oc.stroke()}
}
// ---- przełącznik i suwaki ----
const btn=$("s3dBtn"),grp=$("s3dGrp");
let was=false;
function apply(){const ok=!!gl&&!(typeof isSweep==="function"&&isSweep());btn.style.display=ok?"":"none";
  const on=active();btn.classList.toggle("on",!!P.s3d);grp.style.display=on?"":"none";cv.style.display=ov.style.display=on?"block":"none";
  if(on&&!was){lut();dirty=true}else if(!on&&was)wfDirtyAll=true;was=on}
btn.onclick=()=>{if(!P.s3d&&!init()){showToast(lx("s3dNoGl"),true);return}
  P.s3d=!P.s3d;if(P.s3d){P.s3Fr2d=P.specFr;P.specFr=P.s3Fr;clear()}else{P.s3Fr=P.specFr;if(P.s3Fr2d)P.specFr=P.s3Fr2d}
  if(typeof applyLayout==="function")applyLayout();save();apply()};
for(const k of ["s3Depth","s3Thr","s3VfoW","s3VfoA"]){const el=$(k);el.value=P[k];el.oninput=()=>{P[k]=+el.value;save()}}
for(const k of ["s3VfoC","s3Fx"]){const el=$(k);el.value=P[k];el.onchange=()=>{P[k]=el.value;save()}}
if(P.s3d&&!init())P.s3d=false;
const os=window.onStatus;window.onStatus=m=>{os&&os(m);apply()};
apply();applyLang();
window.S3D={on:active,push,draw,lut:()=>{if(active())lut()}};
})();
