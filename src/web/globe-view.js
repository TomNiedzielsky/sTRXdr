// SPDX-License-Identifier: GPL-3.0-only
// Wspólna część okien z kulą ziemską (globe.js = Kula DX, globelog.js = Kula LOG): kamera, mysz i klawisze, podpisy, panel opcji, klatki,
// miejsce okna i zamykanie razem z programem. Ustawienia zapisuje główne okno (globewin.js). Testy: testdata/globe_test.js, testdata/globelog_test.js.
"use strict";
Object.assign(T.pl,{glLoad:"Wczytuję mapę Ziemi…",glNoGl:"Ten komputer nie ma włączonej grafiki 3D (WebGL2).",glConn:"Brak połączenia z programem.",glMode:"Emisja",glAll:"wszystkie",glPh:"fonia",glDg:"cyfrowe",glCol:"Kolor łuków",glCB:"według pasma",
  glCM:"według emisji",glMax:"Najwięcej łuków",glHg:"Wysokość łuków",glWd:"Grubość łuków",glGV:"Widok",glSpin:"Obracaj sama",glMoonO:"Księżyc",glSunO:"Słońce",glLights:"Światła miast",glBrd:"Granice państw",glLab:"Znaki stacji",
  glGrey:"Szarówka",glGrid:"Pola lokatora",glQ:"Jakość obrazu",glQ0:"oszczędna",glQ1:"zwykła",glQ2:"najwyższa",glFly:"Pokaż Księżyc",glFlyS:"Pokaż Słońce",glTop:"Zawsze na wierzchu",glHome:"Nad mój dom",glFs:"Pełny ekran",
  glClean:"Sama kula (H)",glCleanT:"Klawisz H albo dwuklik przywraca panele.",glAllB:"Wszystkie",glBands:"pasma",glClick:"Kliknięcie dodaje albo zdejmuje pasmo, podwójne zostawia tylko to.",glPos:"{d} km, azymut {a}°",
  glApx:"położenie przybliżone",glCont:{EU:"Europa",NA:"Ameryka Płn.",SA:"Ameryka Płd.",AS:"Azja",OC:"Oceania",AF:"Afryka",AN:"Antarktyda"}});
Object.assign(T.en,{glLoad:"Loading the map of the Earth…",glNoGl:"3D graphics (WebGL2) is not available on this computer.",glConn:"No connection to the program.",glMode:"Mode",glAll:"all",glPh:"phone",glDg:"digital",glCol:"Arc colour",glCB:"by band",
  glCM:"by mode",glMax:"Maximum arcs",glHg:"Arc height",glWd:"Arc thickness",glGV:"View",glSpin:"Rotate by itself",glMoonO:"Moon",glSunO:"Sun",glLights:"City lights",glBrd:"Country borders",glLab:"Callsigns",glGrey:"Greyline",
  glGrid:"Locator fields",glQ:"Image quality",glQ0:"economy",glQ1:"normal",glQ2:"highest",glFly:"Show the Moon",glFlyS:"Show the Sun",glTop:"Always on top",glHome:"Over my home",glFs:"Full screen",glClean:"Globe only (H)",
  glCleanT:"Press H or double-click to bring the panels back.",glAllB:"All",glBands:"bands",glClick:"A click adds or removes the band, a double click leaves only this one.",glPos:"{d} km, azimuth {a}°",glApx:"approximate position",
  glCont:{EU:"Europe",NA:"North America",SA:"South America",AS:"Asia",OC:"Oceania",AF:"Africa",AN:"Antarctica"}});

const $=i=>document.getElementById(i),P=JSON.parse(localStorage.getItem("sTRXdr")||"{}"),lang=P.lang||"en",
  tx=(k,v)=>{let s=(T[lang]||(window.TX||{})[lang]||{})[k]??T.en[k];if(v)for(const q in v)s=s.replace("{"+q+"}",v[q]);return s},cont=k=>(tx("glCont")||{})[k]||k,
  esc=s=>String(s).replace(/[&<>"]/g,c=>({"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;"})[c]);
const still=matchMedia("(prefers-reduced-motion:reduce)").matches,bc=new BroadcastChannel("strx-mod"),
  MC=["#ffc53d","#ff6f8a","#46c8ff"],int=h=>parseInt(h.slice(1),16); // MC: kolory emisji CW, fonia, cyfrowe
let mt;const say=(t,ms)=>{clearTimeout(mt);$("msg").textContent=t;if(ms)mt=setTimeout(()=>$("msg").textContent="",ms)};
document.documentElement.lang=lang;if(lang==="ar")document.documentElement.dir="rtl";

// h: w – nazwa okna ("" = Kula DX, "log"), title, S – ustawienia, on – wybrane pasma, toggles – [[klucz opcji, tekst]], panel(sl,rg) – początek panelu,
// q() – mój dom, sel() – wybrana stacja, pick(p), list() – stacje do podpisania i kliknięcia, ważniejsze pierwsze, pop(p) – wielkość podpisu (1 = zwykły), upload(dpr), refresh(), time() – ms,
// step(dt) – przed klatką, scene(v) – reszta opisu sceny dla globe-gl.js, over(ctx,szer,wys) – napisy na wierzchu, msg(m), load()
function globeView(h){
const S=h.S,on=h.on,cv=$("gl"),lc=$("lab"),l2=lc.getContext("2d"),cam={la:34,lo:8,d:5.1,t:1,tt:1,tla:34,tlo:8,td:5.1,vla:0,vlo:0},V={G:null,cam};
document.title="sTRXdr – "+h.title;
let kT=0;const keep=V.keep=()=>{S.on=[...on];clearTimeout(kT);kT=setTimeout(()=>bc.postMessage({t:"gopt",w:h.w,o:S}),400)};

// ---------- kamera ----------
let dpr=1,W=0,H=0,foc=1,foc0=1,bas,drag=false;
let film=null; // [szer., wys.]: stały rozmiar obrazu na czas nagrywania filmu (globelog.js)
function size(){[W,H]=film||[innerWidth,innerHeight];const d=film?1:devicePixelRatio||1,lim=film?1e9:[1.2e6,3.2e6,1e9][S.q];dpr=Math.min(d,Math.max(.4,Math.sqrt(lim/(W*H)))); // jakość = najwięcej punktów obrazu
  cv.width=W*dpr;cv.height=H*dpr;lc.width=W*d;lc.height=H*d;l2.setTransform(d,0,0,d,0,0);foc0=Math.min(H,W*1.25)*1.75;V.upload()}
V.upload=()=>{if(V.G)h.upload(dpr)};
function basis(){foc=foc0*cam.t;const D=cam.d*cam.t,z=gV(cam.la,cam.lo),x=gNorm(gCross([0,1,0],z)),y=gCross(z,x),up=H*.035/foc0/cam.t;bas={C:z.map((q,i)=>q*D-y[i]*up*D),X:x,Y:y,Z:z}}
function scr(p){const q=p.map((x,i)=>x-bas.C[i]),k=foc/-gDot(q,bas.Z);return [W/2+gDot(q,bas.X)*k,H/2-gDot(q,bas.Y)*k]}
function go(la,lo){cam.tla=la;cam.tlo=cam.lo+gMod(lo-cam.lo+180,360)-180}
function home(){const Q=h.q();cam.tt=1;cam.td=5.1;go(gClamp(Q?Q.la-14:34,-60,60),Q?Q.lo-8:8)}
V.go=go;V.home=home;V.film=f=>{film=f;size()};V.spot=p=>spot(p);
// miejsce stacji na ekranie; null = za kulą albo poza oknem
const spot=p=>{if(gDot(p.v,bas.C)<=1.02)return null;const [a,b]=scr(p.v);return a<0||b<0||a>W||b>H?null:[a,b]};
const all=()=>h.q()?[h.q(),...h.list()]:h.list();
// podpisy bez nachodzenia na siebie. Na filmie (V.fast) gasną i zapalają się łagodnie i trzymają swoją stronę punktu, żeby nic nie migało
let lit=new Set();
function labels(dt){l2.clearRect(0,0,W,H);if(!S.o.lab)return;const fs=film?19*Math.min(W,H)/1080:13,font=z=>l2.font=`600 ${13*z}px "Segoe UI",system-ui,sans-serif`;font(1);l2.lineJoin="round";
  const bx=[],lim=V.fast?22:gClamp(26*5/cam.d,18,70),sel=h.sel(),now=new Set();let left=1500; // prób na klatkę, duży log
  const at=(p,w,z)=>[[9,4],[-w-9,4],[-w/2,-10],[-w/2,20]],draw1=(p,x,y,z,al)=>{if(z!==1)font(z);l2.globalAlpha=al;l2.lineWidth=3.5*z;l2.strokeStyle="#02060acc";l2.strokeText(p.c,x,y);l2.fillStyle=p.me||p===sel?"#ffd76a":"#f4f8fb";l2.fillText(p.c,x,y);l2.globalAlpha=1;if(z!==1)font(1)},
    limb=p=>V.fast?gClamp((gDot(p.v,bas.C)-1.02)/.3,0,1):1; // przy brzegu kuli napis blednie
  for(const p of all()){if(bx.length>lim||!left)break;const s=spot(p);if(!s)continue;left--;const [a,b]=s,w0=p.w??=l2.measureText(p.c).width,z=fs/13*(h.pop?h.pop(p):1),w=w0*z;if(z<.1)continue;
    const o=at(p,w,z);for(const i of V.fast&&p.side?[p.side,0,1,2,3]:[0,1,2,3]){const [dx,dy]=o[i],r=[a+dx-2,b+dy-12*z,w+4,15*z];if(bx.some(o=>r[0]<o[0]+o[2]&&o[0]<r[0]+r[2]&&r[1]<o[1]+o[3]&&o[1]<r[1]+r[3]))continue;bx.push(r);
      p.side=i;p.al=V.fast?Math.min(1,(p.al||0)+dt*4):1;now.add(p);draw1(p,a+dx,b+dy,z,p.al*limb(p));break}}
  if(V.fast)for(const p of lit)if(!now.has(p)){const s=spot(p);p.al-=dt*3;if(!s||p.al<=0){p.al=0;continue}const z=fs/13,[dx,dy]=at(p,p.w*z,z)[p.side];now.add(p);draw1(p,s[0]+dx,s[1]+dy,z,p.al*limb(p))}
  lit=now}
V.lit=p=>lit.has(p);V.unlit=()=>{for(const p of lit)p.al=0;lit=new Set()}; // film zaczyna od pustej kuli
// V.fast: płynne odtwarzanie (bez oszczędzania procesora); V.still: klatki robi zapis filmu, nie ekran
let last=0;V.fast=V.still=false;
function frame(t){requestAnimationFrame(frame);if(V.still||document.hidden||t-last<(P.cpuSave===false||V.fast?15:31))return;const dt=Math.min(.1,(t-last)/1000);last=t;tick(dt)} // „Oszczędzaj procesor”: ok. 30 klatek/s
const tick=V.tick=dt=>{
  if(!drag){cam.tlo+=cam.vlo;cam.tla=gClamp(cam.tla+cam.vla,-85,85);cam.vlo*=.92;cam.vla*=.92;if(S.o.spin&&!h.sel())cam.tlo+=dt*1.6}
  const k=1-Math.exp(-dt*9);cam.lo+=(cam.tlo-cam.lo)*k;cam.la+=(cam.tla-cam.la)*k;cam.d+=(cam.td-cam.d)*k;cam.t*=Math.exp(Math.log(cam.tt/cam.t)*Math.min(1,dt*2.2));
  if(h.step)h.step(dt);draw(dt)};
function draw(dt){basis();const t=h.time(),s=gSun(t),m=gMoon(t),Q=h.q(),q=Q?Q.v:[0,1,0],qn=Q?gNorm([0,1,0].map((x,i)=>x-q[i]*q[1])):[1,0,0];
  V.G.draw({...bas,foc:foc*dpr,foc0:foc0*dpr,T:performance.now()/1000,sun:gV(s.la,s.lo),moon:{p:gV(m.la,m.lo).map(x=>x*m.r),r:.2725},Q:q,Qn:qn,Qe:gCross(qn,q),wd:S.wd*dpr,hg:S.hg,move:still?0:1,...h.scene()});
  labels(dt);if(h.over)h.over(l2,W,H);if(h.sel())place()}

// ---------- karta stacji ----------
const place=V.place=()=>{if(!bas)return;const [a,b]=scr(h.sel().v),c=$("card");c.style.left=gClamp(a+26,8,W-c.offsetWidth-8)+"px";c.style.top=gClamp(b-60,8,H-c.offsetHeight-8)+"px"};

// ---------- obsługa ----------
const ptr=new Map();let mv=0;
cv.onpointerdown=e=>{cv.setPointerCapture(e.pointerId);ptr.set(e.pointerId,[e.clientX,e.clientY]);drag=true;mv=0;cam.vlo=cam.vla=0;cv.classList.add("d")};
cv.onpointermove=e=>{const o=ptr.get(e.pointerId);if(!o)return;const n=[e.clientX,e.clientY];if(ptr.size===2){const z=[...ptr].find(x=>x[0]!==e.pointerId)[1];cam.td=gClamp(cam.td*Math.hypot(o[0]-z[0],o[1]-z[1])/Math.max(20,Math.hypot(n[0]-z[0],n[1]-z[1])),1.35,14)}
  else{const k=(cam.d-1)/foc0/GR*.95,dx=(n[0]-o[0])*k,dy=(n[1]-o[1])*k,f=1/Math.max(.3,Math.cos(cam.tla*GR));mv+=Math.abs(n[0]-o[0])+Math.abs(n[1]-o[1]);cam.tlo-=dx*f;cam.tla=gClamp(cam.tla+dy,-85,85);cam.vlo=-dx*f*.6;cam.vla=dy*.6}ptr.set(e.pointerId,n)};
const up=e=>{ptr.delete(e.pointerId);if(!ptr.size){drag=false;cv.classList.remove("d")}};
cv.onpointercancel=up;cv.onpointerup=e=>{up(e);if(mv>5||!bas)return;let b=null,d=20;for(const p of all()){const s=spot(p);if(!s)continue;const q=Math.hypot(s[0]-e.clientX,s[1]-e.clientY);if(q<d){d=q;b=p}}h.pick(b&&!b.me?b:null)};
cv.addEventListener("wheel",e=>{e.preventDefault();cam.td=gClamp(cam.td*Math.exp(e.deltaY*.0011),1.35,14)},{passive:false});
addEventListener("keydown",e=>{const m={ArrowLeft:[0,-8],ArrowRight:[0,8],ArrowUp:[8,0],ArrowDown:[-8,0]}[e.key];if(m&&!/INPUT|SELECT/.test(e.target.tagName)){cam.tla=gClamp(cam.tla+m[0],-85,85);cam.tlo+=m[1]}
  if(e.key==="+")cam.td=Math.max(1.35,cam.td*.85);if(e.key==="-")cam.td=Math.min(14,cam.td*1.18);if(e.key==="Escape")h.pick(null);if(e.key==="h"||e.key==="H")clean()});
const clean=()=>{if(document.body.classList.toggle("clean"))say(tx("glCleanT"),3500)};cv.ondblclick=()=>{if(document.body.classList.contains("clean"))clean()};
const set=(k,v)=>{S.o[k]=v;const b=document.querySelector(`[data-o=${k}]`);if(b)b.setAttribute("aria-pressed",v);keep()};
function panel(){const sl=(k,t,o)=>`<label>${esc(tx(t))}<select data-s="${k}">${o.map(([v,n])=>`<option value="${v}"${String(S[k])===String(v)?" selected":""}>${esc(n)}</option>`).join("")}</select></label>`,rg=(k,t,a,b)=>`<label>${esc(tx(t))}<input data-r="${k}" type="range" min="${a}" max="${b}" step="any" value="${S[k]}"></label>`;
  $("opt").innerHTML=`<div class="half" id="acts">${[["fly","glFly"],["flyS","glFlyS"],["home","glHome"],["fs","glFs"],["clean","glClean"]].map(([k,t])=>`<button id="${k}" class="go">${esc(tx(t))}</button>`).join("")}</div>${h.panel(sl,rg)}`+
    `<details open><summary>${esc(tx("glGV"))}</summary>${[...h.toggles,["top","glTop"]].map(([k,t])=>`<button data-o="${k}"${k==="top"?" hidden":""} aria-pressed="${!!S.o[k]}">${esc(tx(t))}</button>`).join("")}${sl("q","glQ",[[0,tx("glQ0")],[1,tx("glQ1")],[2,tx("glQ2")]])}</details>`;
  if(innerWidth<820||innerHeight<860)document.querySelectorAll("#opt details").forEach((d,i)=>d.open=innerWidth>=820&&!i);
  const beside=(o,f,a,b,d,z)=>()=>{cam.vlo=cam.vla=0;set("spin",false);set(o,true);h.pick(null);const m=f(h.time());cam.td=d;cam.tt=z;go(gClamp(-m.la+a,-60,60),m.lo+180-b/Math.cos(m.la*GR))};
  $("fly").onclick=beside("moon",gMoon,.8,3.2,6.4,14);$("flyS").onclick=beside("sun",gSun,5,15,5.1,1); // tuż obok brzegu Ziemi; Księżyc w naturalnej skali z daleka, Słońce bez zbliżenia (blask zalałby obraz)
  $("home").onclick=home;$("clean").onclick=clean;$("fs").onclick=()=>document.fullscreenElement?document.exitFullscreen():document.documentElement.requestFullscreen().catch(()=>{})}
$("opt").addEventListener("click",e=>{const b=e.target.closest("[data-o]");if(b){set(b.dataset.o,!S.o[b.dataset.o]);if(b.dataset.o==="top")pin();h.refresh()}});
$("opt").addEventListener("change",e=>{const k=e.target.dataset.s;if(!k)return;const v=e.target.value;S[k]=typeof S[k]==="number"?+v:v;keep();if(k==="q")size();h.pick(null)});
$("opt").addEventListener("input",e=>{const k=e.target.dataset.r;if(k){S[k]=+e.target.value;keep()}});
let lb=-1,lt=0;$("bands").onclick=e=>{const b=e.target.closest("[data-b]");if(!b)return;if(b.dataset.b==="all")on.clear();else{const n=+b.dataset.b,t=performance.now();if(lb===n&&t-lt<350){on.clear();on.add(n)}else on.has(n)?on.delete(n):on.add(n);lb=n;lt=t}keep();h.pick(null)};
let bandH="";V.bands=b=>{if(b!==bandH&&!$("bands").matches(":active")){bandH=b;$("bands").innerHTML=b}}; // odświeżenie w trakcie kliknięcia gubiłoby klik

// ---------- okno: miejsce, zamykanie razem z programem ----------
modPlace();let hb=Date.now(),geo=null,gk="";
bc.onmessage=e=>{const m=e.data||{};if(m.t==="hb")hb=Date.now();if(m.t==="gtopok"&&m.w===h.w)document.querySelector("[data-o=top]").hidden=false;if(h.msg)h.msg(m)};
// zawsze na wierzchu: okno prosi główne okno, a ono program (wintop.go); przełącznik widać dopiero, gdy program to umie
const pin=()=>bc.postMessage({t:"gtop",w:h.w,on:!!S.o.top,title:document.title});addEventListener("fullscreenchange",pin);
setInterval(()=>{if(!V.still&&Date.now()-hb>MOD_LOST_MS*2){window.close();return}if(document.fullscreenElement)return;const g=modGeoNow(window,geo);if(!g)return;geo=g;const k=JSON.stringify(g);if(k!==gk){gk=k;bc.postMessage({t:"gpos",w:h.w,g})}},500);
addEventListener("pagehide",()=>bc.postMessage({t:"gbye",w:h.w}));
addEventListener("resize",size);document.addEventListener("visibilitychange",()=>{if(!document.hidden)h.load()});

V.start=async()=>{say(tx("glLoad"));cv.setAttribute("aria-label",h.title);panel();pin();
  const img=s=>new Promise((y,n)=>{const i=new Image();i.onload=()=>y(i);i.onerror=n;i.src=s});V.G=globeGL(cv,await Promise.all([img("globe-day.jpg"),img("globe-nb.jpg")]));
  if(!V.G){say(tx("glNoGl"));return}
  size();h.refresh();requestAnimationFrame(frame);await h.load();setInterval(h.load,15000)};
return V}
