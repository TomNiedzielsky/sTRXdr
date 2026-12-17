// SPDX-License-Identifier: GPL-3.0-only
"use strict";
// 3.1.0 (C1): widmo 3D – nowy typ widma (WebGL2) w miejscu wodospadu, nad nim mniejszy wykres.
// Oś X i czas (w dół) jak w wodospadzie; siła sygnału = głębokość: mocne wstęgi wychodzą do przodu.
// Płaszczyzna odniesienia (z=0) pokrywa się z osią wykresu, więc klik i strojenie działają jak w wodospadzie
// (płótna 3D nie łapią myszy – klik trafia w #wf pod spodem). Ukryte przy widmie ze sweepu S-metra.

// ---- Matematyka rzutu (wspólna dla shadera, nakładki i testu testdata/spec3d_test.js) ----
// k ∈ [0, kmax): 0 = płaszczyzna odniesienia (szum, oś wykresu), większe = bliżej widza.
// Najnowsze wiersze startują z płaszczyzny (wstęgi „spadają” z wykresu), głębię zyskują w pierwszych RAMP wierszach.
const S3_RAMP=0.15;
function s3K(v,thr,hi,kmax,age){const t=Math.max(0,Math.min(1,(v-thr)/Math.max(1,hi-thr)));return t*kmax*Math.min(1,age/S3_RAMP)}
function s3Proj(x,y,k,cx,cy){const s=1/(1-k);return [cx+(x-cx)*s,cy+(y-cy)*s,s]}
if(typeof module!=="undefined")module.exports={s3K,s3Proj,S3_RAMP};

if(typeof document!=="undefined")(function(){
Object.assign(T.pl,{s3dDepth:"Głębia",s3dThr:"Próg",s3dTip:"Widmo 3D: mocne wstęgi wychodzą do przodu, słabe zostają w głębi. Klik – strojenie jak w wodospadzie.",
  s3dDepthTip:"Głębia efektu 3D.",s3dThrTip:"Próg i zakres 3D ustawiają się same (AUTO) tuż nad szumem. Suwak tylko koryguje: w lewo – więcej słabych sygnałów, w prawo – czystsze tło.",s3dNoGl:"Widmo 3D wymaga WebGL2 – karta graficzna lub przeglądarka go nie udostępnia."});
Object.assign(T.en,{s3dDepth:"Depth",s3dThr:"Threshold",s3dTip:"3D spectrum: strong signals come forward, weak ones stay deep. Click – tune as on the waterfall.",
  s3dDepthTip:"Depth of the 3D effect.",s3dThrTip:"The 3D threshold and range set themselves (AUTO) just above the noise. The slider only corrects: left – more weak signals, right – cleaner background.",s3dNoGl:"The 3D spectrum needs WebGL2 – the graphics card or browser does not provide it."});
const DEF3={s3d:false,s3Depth:50,s3Thr:10,s3Fr:28};
for(const k in DEF3)if(P[k]===undefined)P[k]=DEF3[k];
const RING=512, wrap=$("wfWrap");
const cv=document.createElement("canvas"), ov=document.createElement("canvas");
for(const c of [cv,ov]){c.style.cssText="position:absolute;inset:0;width:100%;height:100%;pointer-events:none;display:none";wrap.insertBefore(c,$("wfTime"))}
const gl=cv.getContext("webgl2",{antialias:false,alpha:false,preserveDrawingBuffer:false}), oc=ov.getContext("2d");
let prog=null,U={},tD,tM,tL,top=0,filled=0,base=0,dirty=true,lastKey="";
let nf=0,sd=0,pk=0; // AUTO 3D: poziom szumu, rozrzut szumu, poziom najsilniejszych wstęg (średnie kroczące)
const rowB=new Uint8Array(N), meta=new Float32Array(2);

const VS=`#version 300 es
uniform sampler2D uD,uM,uL;uniform int uN,uRows,uTop,uVis;uniform vec2 uSz;
uniform float uVs,uVsp,uPadL,uCx,uCy,uThr,uHi,uKmax,uLo,uKc,uRowPx,uRamp;out vec4 vC;
void main(){int i=gl_VertexID%uN,j=gl_VertexID/uN;gl_PointSize=0.;gl_Position=vec4(2.,2.,2.,1.);
 if(j>=uVis)return;int r=(uTop+j)%uRows;vec2 m=texelFetch(uM,ivec2(0,r),0).rg;float v=texelFetch(uD,ivec2(i,r),0).r*255.;
 if(m.y<=0.||v<uThr)return;
 float hz=m.x+(float(i)+.5)/float(uN)*m.y,x=uPadL+(hz-uVs)/uVsp*(uSz.x-uPadL),y=(float(j)+.5)*uRowPx;
 float age=float(j)/float(max(uVis,1));
 float k=clamp((v-uThr)/max(1.,uHi-uThr),0.,1.)*uKmax*min(1.,age/uRamp),s=1./(1.-k);
 vec2 p=vec2(uCx,uCy)+(vec2(x,y)-vec2(uCx,uCy))*s;
 gl_Position=vec4(p.x/uSz.x*2.-1.,1.-p.y/uSz.y*2.,.5-k,1.);
 gl_PointSize=clamp(max(m.y/float(uN)/uVsp*(uSz.x-uPadL),uRowPx)*s*1.6,1.,64.);
 vC=texelFetch(uL,ivec2(int(clamp((v-uLo)*uKc,0.,255.)),0),0);}`;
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
  tD=tex(gl.RED,gl.R8,gl.UNSIGNED_BYTE,N,RING);tM=tex(gl.RG,gl.RG32F,gl.FLOAT,1,RING);tL=tex(gl.RGBA,gl.RGBA8,gl.UNSIGNED_BYTE,256,1);
  for(const n of ["uD","uM","uL","uN","uRows","uTop","uVis","uSz","uVs","uVsp","uPadL","uCx","uCy","uThr","uHi","uKmax","uLo","uKc","uRowPx","uRamp"])U[n]=gl.getUniformLocation(prog,n);
  clear();return true}
function clear(){filled=0;base=0;dirty=true;if(!tM)return;gl.bindTexture(gl.TEXTURE_2D,tM);gl.texSubImage2D(gl.TEXTURE_2D,0,0,0,1,RING,gl.RG,gl.FLOAT,new Float32Array(RING*2))}
const active=()=>!!P.s3d&&!!prog&&!(typeof isSweep==="function"&&isSweep());
// wiersz z wfPush (app.js) – te same surowe biny co wodospad
function push(f,bins){if(!active())return;
  if(!filled||Math.abs(f.start-base)>5e6){clear();base=f.start}
  top=(top-1+RING)%RING;rowB.set(bins);meta[0]=f.start-base;meta[1]=f.end-f.start;
  gl.bindTexture(gl.TEXTURE_2D,tD);gl.texSubImage2D(gl.TEXTURE_2D,0,0,top,N,1,gl.RED,gl.UNSIGNED_BYTE,rowB);
  gl.bindTexture(gl.TEXTURE_2D,tM);gl.texSubImage2D(gl.TEXTURE_2D,0,0,top,1,1,gl.RG,gl.FLOAT,meta);
  filled=Math.min(RING,filled+1);dirty=true;autoLv(bins)}
// AUTO 3D (zawsze włączone, niezależne od „Poziomy” wykresu): próg tuż nad szumem, zakres do najsilniejszych wstęg
function autoLv(bins){const s=Array.from(bins).sort((a,b)=>a-b),p50=s[N>>1],p75=s[(N*3)>>2],mx=s[N-3],a=nf?0.92:0;
  nf=nf*a+p50*(1-a);sd=sd*a+Math.max(1,p75-p50)*(1-a);pk=pk*a+mx*(1-a)}
function s3Levels(){const thr=nf+2.5*sd+4+((+P.s3Thr||0)-10);return [thr,Math.max(thr+15,pk)]}
function lut(){if(!tL)return;const a=new Uint8Array(LUT.buffer.slice(0));gl.bindTexture(gl.TEXTURE_2D,tL);gl.texSubImage2D(gl.TEXTURE_2D,0,0,0,256,1,gl.RGBA,gl.UNSIGNED_BYTE,a)}
function geo(){const dpr=devicePixelRatio||1,W=wrap.clientWidth,H=wrap.clientHeight,pw=Math.round(W*dpr),ph=Math.round(H*dpr),padL=SPEC_PADL*dpr;
  return {dpr,pw,ph,padL,cx:padL+(pw-padL)/2,cy:0,rowPx:2*(+P.wf||1)*dpr,kmax:Math.max(0,Math.min(100,+P.s3Depth))/100*0.35}}
function draw(){
  const g=geo(),[lo,hi]=wfLevels(),[thr,zHi]=s3Levels();
  const key=[top,filled,view.cs|0,view.span|0,g.pw,g.ph,P.wf,P.s3Depth,P.s3Thr,P.palette,P.lookBg,lo|0,hi|0,thr|0,hover&&hover.el===wf?hover.x:""].join("|");
  if(key===lastKey&&!dirty)return;lastKey=key;dirty=false;
  for(const c of [cv,ov])if(c.width!==g.pw||c.height!==g.ph){c.width=g.pw;c.height=g.ph}
  const vis=Math.min(filled,Math.ceil(g.ph/g.rowPx)+1);
  gl.viewport(0,0,g.pw,g.ph);const b=LUTc[0]||[0,0,0];gl.clearColor(b[0]/255,b[1]/255,b[2]/255,1);gl.clear(gl.COLOR_BUFFER_BIT|gl.DEPTH_BUFFER_BIT);
  oc.setTransform(1,0,0,1,0,0);oc.clearRect(0,0,g.pw,g.ph);
  if(!F||!vis)return;
  gl.enable(gl.DEPTH_TEST);gl.depthFunc(gl.LEQUAL);gl.useProgram(prog);
  [[tD,"uD"],[tM,"uM"],[tL,"uL"]].forEach(([t,n],i)=>{gl.activeTexture(gl.TEXTURE0+i);gl.bindTexture(gl.TEXTURE_2D,t);gl.uniform1i(U[n],i)});
  gl.uniform1i(U.uN,N);gl.uniform1i(U.uRows,RING);gl.uniform1i(U.uTop,top);gl.uniform1i(U.uVis,vis);gl.uniform2f(U.uSz,g.pw,g.ph);
  gl.uniform1f(U.uVs,view.cs-base);gl.uniform1f(U.uVsp,view.span);gl.uniform1f(U.uPadL,g.padL);gl.uniform1f(U.uCx,g.cx);gl.uniform1f(U.uCy,g.cy);
  gl.uniform1f(U.uThr,thr);gl.uniform1f(U.uHi,zHi);gl.uniform1f(U.uKmax,g.kmax);gl.uniform1f(U.uLo,lo);gl.uniform1f(U.uKc,255/Math.max(5,hi-lo));
  gl.uniform1f(U.uRowPx,g.rowPx);gl.uniform1f(U.uRamp,S3_RAMP);
  gl.drawArrays(gl.POINTS,0,N*vis);
  // VFO: półprzezroczysta płaszczyzna od płaszczyzny odniesienia do pełnej głębi (na środku widać tylko kreskę)
  const xv=hzToX(view.cv,view.cs,view.span,g.padL,g.pw),y1=vis*g.rowPx,[xf,yf]=s3Proj(xv,y1,g.kmax,g.cx,g.cy);
  oc.fillStyle="rgba(255,77,61,.16)";oc.beginPath();oc.moveTo(xv,0);oc.lineTo(xv,y1);oc.lineTo(xf,yf);oc.lineTo(s3Proj(xv,0,g.kmax,g.cx,g.cy)[0],0);oc.closePath();oc.fill();
  oc.strokeStyle="rgba(255,77,61,.85)";oc.lineWidth=1.5*g.dpr;oc.beginPath();oc.moveTo(xv,0);oc.lineTo(xv,y1);oc.stroke();
  oc.strokeStyle="rgba(255,77,61,.35)";oc.lineWidth=g.dpr;oc.beginPath();oc.moveTo(s3Proj(xv,0,g.kmax,g.cx,g.cy)[0],0);oc.lineTo(xf,yf);oc.stroke();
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
for(const [id,k] of [["s3Depth","s3Depth"],["s3Thr","s3Thr"]]){const el=$(id);el.value=P[k];el.oninput=()=>{P[k]=+el.value;save()}}
if(P.s3d&&!init())P.s3d=false;
const os=window.onStatus;window.onStatus=m=>{os&&os(m);apply()};
apply();applyLang();
window.S3D={on:active,push,draw,lut:()=>{if(active())lut()}};
})();
