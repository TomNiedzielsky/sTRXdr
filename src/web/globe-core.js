// SPDX-License-Identifier: GPL-3.0-only
// Kula DX: obliczenia bez ekranu – położenie Słońca i Księżyca, odległości i azymuty, przeliczenie zgłoszeń na ocenę pasm (doradca),
// prognoza ze Słońca (zasady z Super Clustera SQ9TN) i kształt zasięgu. Test: testdata/globe_test.js.
"use strict";
const GR=Math.PI/180,gDot=(a,b)=>a[0]*b[0]+a[1]*b[1]+a[2]*b[2],gCross=(a,b)=>[a[1]*b[2]-a[2]*b[1],a[2]*b[0]-a[0]*b[2],a[0]*b[1]-a[1]*b[0]],
  gNorm=a=>{const l=Math.hypot(...a);return a.map(x=>x/l)},gMod=(a,b)=>((a%b)+b)%b,gClamp=(x,a,b)=>Math.max(a,Math.min(b,x)),
  gV=(la,lo)=>[Math.cos(la*GR)*Math.cos(lo*GR),Math.sin(la*GR),-Math.cos(la*GR)*Math.sin(lo*GR)],gKm=(a,b)=>Math.acos(gClamp(gDot(a,b),-1,1))*6371;

// ---- Słońce i Księżyc: punkt na Ziemi, nad którym stoją (dokładność ok. 0,01° i 0,3°) ----
const gDays=t=>t/864e5+2440587.5-2451545;
function gEqu(L,B,d){const e=(23.439-4e-7*d)*GR;L*=GR;B*=GR;const x=Math.cos(B)*Math.cos(L),y=Math.cos(e)*Math.cos(B)*Math.sin(L)-Math.sin(e)*Math.sin(B),z=Math.sin(e)*Math.cos(B)*Math.sin(L)+Math.cos(e)*Math.sin(B);
  return {la:Math.asin(z)/GR,lo:gMod(Math.atan2(y,x)/GR-(280.46061837+360.98564736629*d)+180,360)-180}}
function gSun(t){const d=gDays(t),g=(357.529+.98560028*d)*GR;return gEqu(280.459+.98564736*d+1.915*Math.sin(g)+.02*Math.sin(2*g),0,d)}
function gMoon(t){const d=gDays(t),r=x=>x*GR,s=Math.sin,c=Math.cos,L=218.316+13.176396*d,M=r(134.963+13.064993*d),F=r(93.272+13.22935*d),D=r(297.85+12.190749*d),N=r(357.529+.98560028*d); // największe wyrazy teorii ruchu Księżyca
  return Object.assign(gEqu(L+6.289*s(M)+1.274*s(2*D-M)+.658*s(2*D)+.214*s(2*M)-.185*s(N)-.114*s(2*F),5.128*s(F)+.281*s(M+F)+.278*s(M-F)+.173*s(2*D-F),d),
    {r:(385001-20905*c(M)-3699*c(2*D-M)-2956*c(2*D)-570*c(2*M))/6371})} // r: odległość w promieniach Ziemi

// ---- pasma: nazwa, kolor, MHz; x = pokazywane tylko, gdy coś na nich jest ----
const G_BANDS=[["160m","#ff5a5a",1.8],["80m","#ff8a3d",3.5],["60m","#d9a86c",5.3,1],["40m","#ffc53d",7],["30m","#d6e34a",10.1],["20m","#6fdc5c",14],["17m","#35d6a4",18],["15m","#35c3ee",21],["12m","#5a93ff",24.9],["10m","#a77bff",28],["6m","#ff78c8",50],["4m","#ff9fb0",70,1],["2m","#e8e8f0",144,1]];
const G_MODES=["CW","PHONE","DIGI"];

function gAz(q,p){const y=Math.sin((p.lo-q.lo)*GR)*Math.cos(p.la*GR),x=Math.cos(q.la*GR)*Math.sin(p.la*GR)-Math.sin(q.la*GR)*Math.cos(p.la*GR)*Math.cos((p.lo-q.lo)*GR);return gMod(Math.atan2(y,x),2*Math.PI)}
function gHash(s){let h=7;for(let i=0;i<s.length;i++)h=(h*31+s.charCodeAt(i))>>>0;return h%1000/1000}

// odpowiedź /api/globe → {q: mój dom albo null, reps: [{b,m,f,t,a: nadaje,z: odbiera,ph}]}
function gParse(j){const st=(j.st||[]).map(s=>({c:s.c,la:s.la,lo:s.lo,k:s.k||"",n:s.n||"",x:!!s.x,v:gV(s.la,s.lo)})),bi={};G_BANDS.forEach((b,i)=>bi[b[0]]=i);
  let q=null;if(j.me){q=st.find(s=>s.c===j.me.c)||{c:j.me.c,la:j.me.la,lo:j.me.lo,k:j.me.k||"",n:j.me.n||"",v:gV(j.me.la,j.me.lo)};q.me=true}
  for(const s of st)s.d=q?gKm(q.v,s.v):1e9;
  const reps=[];for(const [a,z,b,m,f,t] of j.reps||[])if(bi[b]!=null&&st[a]&&st[z]&&a!==z)reps.push({b:bi[b],m:G_MODES.indexOf(m),f,t,a:st[a],z:st[z],ph:gHash(st[a].c+st[z].c+b)});
  return {q,reps}}

// o: {mode:"all"|0..2, who:"all"|"near"|"me", win: min, r: km okolicy}; end = koniec okna czasu (unix s)
const gNear=(s,o)=>s.me||s.d<o.r;
function gOk(s,o,end){return s.t<=end&&s.t>end-o.win*60&&(o.mode==="all"||s.m===+o.mode)&&(o.who==="all"||(o.who==="near"?gNear(s.a,o)||gNear(s.z,o):!!(s.a.me||s.z.me)))}
// ocena pasm z mojej okolicy: n zgłoszeń, far = dalej niż 3000 km, k = kontynenty dalekich, f = [stacja, km]
function gCalc(reps,o,end){const c=G_BANDS.map(()=>({n:0,far:0,k:{},f:[]}));for(const s of reps){if(!gOk(s,o,end))continue;const na=gNear(s.a,o),x=na?s.z:gNear(s.z,o)?s.a:null;if(!x)continue;
    const r=c[s.b];r.n++;r.f.push([x,x.d]);if(x.d>3000){r.far++;r.k[x.k]=(r.k[x.k]||0)+1}}return c}
const gScore=x=>x.far+x.n*.3; // daleka łączność waży więcej niż bliska
function gBest(c,on){const l=on.length?on:c.map((_,i)=>i);return l.reduce((m,i)=>gScore(c[i])>gScore(c[m])?i:m,l[0])}

// ocena pasma jedną liczbą (kreski pod przyciskami pasm, bandprop.js): 0 zamknięte, 1 słabo, 2 średnio, 3 dobrze, null = nie wiadomo.
// Zgłoszenia z okolicy mają pierwszeństwo; sama prognoza daje najwyżej „średnio”, bo nikt jej nie potwierdził.
function gLevel(x,f){const s=gScore(x),o=s>=3?3:s>=1?2:s>0?1:0;return f==null?o||null:Math.max(o,Math.min(f,2))}
// gLevels: odpowiedź /api/globe → dla każdego pasma {l: ocena, n, far} albo null, gdy nie ma lokatora
function gLevels(j,win){const d=gParse(j);if(!d.q)return null;const c=gCalc(d.reps,{mode:"all",who:"all",win,r:1500},j.now),s=gSun(j.now*1000),el=Math.asin(gDot(d.q.v,gV(s.la,s.lo)))/GR;
  return c.map((x,i)=>({l:gLevel(x,gForecast(G_BANDS[i][2],j.wx.sfi,j.wx.kp,el)),n:x.n,far:x.far}))}

// kształt zasięgu pasma: 48 kierunków, promień w radianach (najdalsza stacja w pobliżu tego azymutu, wygładzone)
function gPetal(q,f){const t=new Float32Array(48).fill(.05),o=new Float32Array(48);for(const [p,d] of f){const a=gAz(q,p)/(2*Math.PI)*48;for(let i=0;i<48;i++){let e=Math.abs(i-a);e=Math.min(e,48-e);t[i]=Math.max(t[i],Math.min(2.9,d/6371)*Math.exp(-e*e/9))}}
  for(let i=0;i<48;i++)o[i]=t[gMod(i-2,48)]*.1+t[gMod(i-1,48)]*.24+t[i]*.32+t[(i+1)%48]*.24+t[(i+2)%48]*.1;return o}

// prognoza ze Słońca: 0 zamknięte … 3 dobre, null = brak danych NOAA albo pasmo, którego Słońce nie tłumaczy (6 m i wyżej)
function gForecast(mhz,sfi,kp,elev){if(!(sfi>0)||!(kp>=0)||mhz>=30)return null;const day=elev>-6;let s;
  if(mhz>=24)s=day?(sfi>=150?3:sfi>=120?2:sfi>=95?1:0):0;else if(mhz>=18)s=day?(sfi>=110?3:sfi>=85?2:1):(sfi>=150?1:0);else if(mhz>=14)s=day?(sfi>=80?3:2):(sfi>=130?2:1);
  else if(mhz>=10)s=2;else if(mhz>=5)s=day?1:3;else s=mhz<2.5?(day?0:2):(day?1:3); // 80 m w dzień: blisko, po kraju, da się rozmawiać
  return gClamp(s-(kp>=5?2:kp>=4?1:0),0,3)}
// gTx: na czym nadaje stacja (po jednym wpisie na pasmo i emisję, najnowsze pierwsze) – karta i podwójne kliknięcie
const gTx=(l,st)=>{const r=[];for(const s of l)if(s.a===st){const o=r.find(x=>x.b===s.b&&x.m===s.m);if(!o)r.push({b:s.b,m:s.m,f:s.f,t:s.t,z:[s.z.c]});else{o.z.push(s.z.c);if(s.t>o.t){o.t=s.t;o.f=s.f}}}return r.sort((a,b)=>b.t-a.t)};
if(typeof module!=="undefined")module.exports={gTx,gV,gKm,gSun,gMoon,gAz,gParse,gCalc,gBest,gLevel,gLevels,gPetal,gForecast,gOk,G_BANDS};
