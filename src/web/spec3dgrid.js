// SPDX-License-Identifier: GPL-3.0-only
// Siatka głębi widma 3D (3.3.0, prośba Tomka 22.12: „ma się ustawiać do perspektywy, linie czytelne”). Jedna scena zamiast kilku krat
// jedna za drugą: tylna ściana (linie na tych samych częstotliwościach co podpisy wykresu + poprzeczki czasu) i podłoga, na której te same
// linie częstotliwości biegną w głąb do punktu zbiegu wstęg. Gdy punkt zbiegu leży poniżej górnej krawędzi – tak samo sufit.
// Podłoga i sufit kończą się z przodu dokładnie na krawędzi okna. Bliższe wstęgi zasłaniają siatkę (ten sam bufor głębi).
// Używa s3Proj z spec3d.js. Test: testdata/spec3dgrid_test.js.
"use strict";
// płaszczyzna podłogi (edge = wysokość okna) / sufitu (edge = 0): y, które na pełnej głębi trafia w krawędź okna
function s3GridY(edge,cy,kmax,A){return cy+(edge-cy)*(1-kmax)/A}
// o: {proj, padL,pw,ph, cx,cy,kmax,A, xs: px linii częstotliwości na osi, row: odstęp poprzeczek czasu, nz: poprzeczki w głąb, a: jasność 0…1, v: udział linii pionowych 0…1, min: najmniejszy odstęp poprzeczek}
// → odcinki [x0,y0,k0,al0, x1,y1,k1,al1] w px ekranu
function s3GridSegs(o){const S=[],P=(x,y,k)=>o.proj(x,y,k,o.cx,o.cy,o.A),K=o.kmax,add=(p,k,a,q,l,b)=>S.push([p[0],p[1],k,a,q[0],q[1],l,b]);
  const yf=s3GridY(o.ph,o.cy,K,o.A),yc=s3GridY(0,o.cy,K,o.A),floor=K>0&&o.cy<o.ph,ceil=K>0&&o.cy>0,y0=ceil?yc:0,y1=floor?yf:o.ph;
  const back=o.a*(.15+.35*o.v),far=o.a*.3,near=o.a*.8;
  for(const x of o.xs){add(P(x,y0,0),0,back,P(x,y1,0),0,back);
    if(floor)add(P(x,yf,0),0,far,P(x,yf,K),K,near);if(ceil)add(P(x,yc,0),0,far,P(x,yc,K),K,near)}
  let st=o.row;while(st<o.min)st*=2;
  for(let y=st;y<y1-st/3;y+=st)if(y>y0+st/3)add(P(o.padL,y,0),0,back,P(o.pw,y,0),0,back);
  const n=o.nz;for(let i=0;i<n;i++){const k=K*i/n,a=i?far+(near-far)*i/n:near; // styk ściany z podłogą najwyraźniejszy
    if(floor)add(P(o.padL,yf,k),k,a,P(o.pw,yf,k),k,a);if(ceil)add(P(o.padL,yc,k),k,a,P(o.pw,yc,k),k,a)}
  return S}
// odcinki → trójkąty wstążek o miękkim brzegu (x,y,k,al,d – d = odległość od środka linii); w = grubość px
function s3GridTri(S,w){const v=[],h=w/2+1;for(const [x0,y0,k0,a0,x1,y1,k1,a1] of S){const l=Math.hypot(x1-x0,y1-y0)||1,nx=-(y1-y0)/l*h,ny=(x1-x0)/l*h;
    const A=[x0+nx,y0+ny,k0,a0,h],B=[x0-nx,y0-ny,k0,a0,-h],C=[x1+nx,y1+ny,k1,a1,h],D=[x1-nx,y1-ny,k1,a1,-h];v.push(...A,...B,...C,...C,...B,...D)}
  return new Float32Array(v)}
// rysowanie w płótnie 3D: gl, sh = kompilacja shadera (spec3d.js); zwraca draw(odcinki, szer., wys., grubość)
function s3GridGL(gl,sh){const p=gl.createProgram();
  gl.attachShader(p,sh(gl.VERTEX_SHADER,`#version 300 es
layout(location=0) in vec3 aP;layout(location=1) in vec2 aA;uniform vec2 uSz;out vec2 vA;
void main(){vA=aA;gl_Position=vec4(aP.x/uSz.x*2.-1.,1.-aP.y/uSz.y*2.,.5-aP.z,1.);}`));
  gl.attachShader(p,sh(gl.FRAGMENT_SHADER,`#version 300 es
precision mediump float;in vec2 vA;uniform float uW;out vec4 o;void main(){float a=vA.x*clamp(uW*.5+.5-abs(vA.y),0.,1.);o=vec4(vec3(.6,.75,.9)*a,a);}`));
  gl.linkProgram(p);if(!gl.getProgramParameter(p,gl.LINK_STATUS))throw new Error(gl.getProgramInfoLog(p));
  const vao=gl.createVertexArray(),buf=gl.createBuffer(),uSz=gl.getUniformLocation(p,"uSz"),uW=gl.getUniformLocation(p,"uW");
  gl.bindVertexArray(vao);gl.bindBuffer(gl.ARRAY_BUFFER,buf);gl.enableVertexAttribArray(0);gl.vertexAttribPointer(0,3,gl.FLOAT,false,20,0);
  gl.enableVertexAttribArray(1);gl.vertexAttribPointer(1,2,gl.FLOAT,false,20,12);gl.bindVertexArray(null);
  return (S,W,H,w)=>{const t=s3GridTri(S,w);gl.useProgram(p);gl.uniform2f(uSz,W,H);gl.uniform1f(uW,w);gl.bindVertexArray(vao);gl.bindBuffer(gl.ARRAY_BUFFER,buf);
    gl.bufferData(gl.ARRAY_BUFFER,t,gl.DYNAMIC_DRAW);gl.enable(gl.BLEND);gl.blendFunc(gl.ONE,gl.ONE_MINUS_SRC_ALPHA);gl.depthMask(false);gl.drawArrays(gl.TRIANGLES,0,t.length/5);
    gl.depthMask(true);gl.disable(gl.BLEND);gl.bindVertexArray(null)}}
if(typeof module!=="undefined")module.exports={s3GridY,s3GridSegs,s3GridTri};
