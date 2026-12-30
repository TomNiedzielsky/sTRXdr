// SPDX-License-Identifier: GPL-3.0-only
// Okno „Kula DX” (3.6, prośba Tomka 28.12): kula ziemska z łukami „kto kogo słyszy” i doradca pasm. Otwiera je globewin.js z zakładki DX.
// Dane: /api/globe co 15 s (globe.go). Ustawienia widoku trzyma główne okno (P.globe), strojenie radia też robi ono (BroadcastChannel).
"use strict";{
Object.assign(T.pl,{glTitle:"Kula DX",glBest:"Teraz najlepiej {b}",glSelBest:"Z wybranych najlepiej {b}",glWorld:"{b}: słychać świat",glNearH:"{b}: słychać blisko",glQuiet:"{b}: cisza",glQuietAll:"Cisza w zgłoszeniach",glWait:"Zbieram zgłoszenia",
  glSum:"Zgłoszenia z Twojej okolicy w {m} min: {n}.",glDirs:"Kierunki: {k}.",glOnlyNear:"Tylko bliskie stacje.",glNone:"Nikt w Twojej okolicy nic nie zgłosił. Pasmo może być otwarte, tylko nikt go teraz nie używa.",
  glNoQth:"Wpisz swój lokator w Ustawieniach (Stacja), wtedy kula pokaże Twój dom, a doradca oceni pasma z Twojej okolicy.",glNoData:"Nie ma jeszcze zgłoszeń. Sprawdź, czy w zakładce DX są włączone źródła. Kula zapełnia się w ciągu kilku minut.",glOffline:"Praca bez internetu jest włączona w Ustawieniach, więc nie ma zgłoszeń ani zorzy.",
  glLoad:"Wczytuję mapę Ziemi…",glNoGl:"Ten komputer nie ma włączonej grafiki 3D (WebGL2).",glConn:"Brak połączenia z programem.",glGQ:"Łączności",glWho:"Skąd",glWAll:"cały świat",glWNear:"moja okolica",glWMe:"tylko mój znak",glR:"Moja okolica to",glMode:"Emisja",glAll:"wszystkie",glPh:"fonia",glDg:"cyfrowe",
  glWin:"Okno czasu",glCol:"Kolor łuków",glCB:"według pasma",glCM:"według emisji",glMax:"Najwięcej łuków",glHg:"Wysokość łuków",glWd:"Grubość łuków",glGV:"Widok",glSpin:"Obracaj sama",glAur:"Zorza polarna",glMoonO:"Księżyc",glSunO:"Słońce",glLights:"Światła miast",glBrd:"Granice państw",glLab:"Znaki stacji",glRch:"Zasięg z mojej okolicy",
  glGrey:"Szarówka",glGrid:"Pola lokatora",glFc:"Prognoza ze Słońca",glQ:"Jakość obrazu",glQ0:"oszczędna",glQ1:"zwykła",glQ2:"najwyższa",glFly:"Pokaż Księżyc",glFlyS:"Pokaż Słońce",glTop:"Zawsze na wierzchu",glHome:"Nad mój dom",glFs:"Pełny ekran",glClean:"Sama kula (H)",glCleanT:"Klawisz H albo dwuklik przywraca panele.",
  glAllB:"Wszystkie",glBands:"pasma",glClose:"blisko",glSil:"cisza",glClick:"Kliknięcie dodaje albo zdejmuje pasmo, podwójne zostawia tylko to.",glF:["Prognoza ze Słońca: zamknięte","Prognoza ze Słońca: słabo","Prognoza ze Słońca: średnio","Prognoza ze Słońca: dobrze"],
  glPos:"{d} km, azymut {a}°",glApx:"położenie przybliżone",glHeard:"słyszą go: {c}",glOnlyRx:"Tylko odbiera. Słyszy: {c}",glTune:"Przestrój na {f} {m}",glTuned:"Radio: {f} kHz, znak {c} wpisany do logu.",glNow:"Teraz",glAgo:"{n} min temu",glPlay:"Odtwórz ostatnie 3 godziny",glTimeA:"Czas",glNoAur:"NOAA nie podało mapy zorzy.",glCont:{EU:"Europa",NA:"Ameryka Płn.",SA:"Ameryka Płd.",AS:"Azja",OC:"Oceania",AF:"Afryka",AN:"Antarktyda"}});
Object.assign(T.en,{glTitle:"DX globe",glBest:"Best right now: {b}",glSelBest:"Best of the selected: {b}",glWorld:"{b}: the world is audible",glNearH:"{b}: nearby stations only",glQuiet:"{b}: quiet",glQuietAll:"No reports right now",glWait:"Collecting reports",
  glSum:"Reports from your area in {m} min: {n}.",glDirs:"Directions: {k}.",glOnlyNear:"Nearby stations only.",glNone:"Nobody in your area has reported anything. The band may be open, just not in use right now.",
  glNoQth:"Enter your locator in Settings (Station): the globe will show your home and the advisor will rate the bands from your area.",glNoData:"No reports yet. Check that sources are turned on in the DX tab. The globe fills up within a few minutes.",glOffline:"Working without internet is turned on in Settings, so there are no reports and no aurora.",
  glLoad:"Loading the map of the Earth…",glNoGl:"3D graphics (WebGL2) is not available on this computer.",glConn:"No connection to the program.",glGQ:"Contacts",glWho:"From",glWAll:"whole world",glWNear:"my area",glWMe:"my call only",glR:"My area is",glMode:"Mode",glAll:"all",glPh:"phone",glDg:"digital",
  glWin:"Time window",glCol:"Arc colour",glCB:"by band",glCM:"by mode",glMax:"Maximum arcs",glHg:"Arc height",glWd:"Arc thickness",glGV:"View",glSpin:"Rotate by itself",glAur:"Aurora",glMoonO:"Moon",glSunO:"Sun",glLights:"City lights",glBrd:"Country borders",glLab:"Callsigns",glRch:"Reach from my area",
  glGrey:"Greyline",glGrid:"Locator fields",glFc:"Forecast from the Sun",glQ:"Image quality",glQ0:"economy",glQ1:"normal",glQ2:"highest",glFly:"Show the Moon",glFlyS:"Show the Sun",glTop:"Always on top",glHome:"Over my home",glFs:"Full screen",glClean:"Globe only (H)",glCleanT:"Press H or double-click to bring the panels back.",
  glAllB:"All",glBands:"bands",glClose:"nearby",glSil:"quiet",glClick:"A click adds or removes the band, a double click leaves only this one.",glF:["Forecast from the Sun: closed","Forecast from the Sun: poor","Forecast from the Sun: fair","Forecast from the Sun: good"],
  glPos:"{d} km, azimuth {a}°",glApx:"approximate position",glHeard:"heard by: {c}",glOnlyRx:"Receiving only. Hears: {c}",glTune:"Tune to {f} {m}",glTuned:"Radio: {f} kHz, call {c} entered in the log.",glNow:"Now",glAgo:"{n} min ago",glPlay:"Play the last 3 hours",glTimeA:"Time",glNoAur:"NOAA has not provided the aurora map.",glCont:{EU:"Europe",NA:"North America",SA:"South America",AS:"Asia",OC:"Oceania",AF:"Africa",AN:"Antarctica"}});

const $=i=>document.getElementById(i),P=JSON.parse(localStorage.getItem("sTRXdr")||"{}"),lang=P.lang||"en",
  tx=(k,v)=>{let s=(T[lang]||(window.TX||{})[lang]||{})[k]??T.en[k];if(v)for(const q in v)s=s.replace("{"+q+"}",v[q]);return s},cont=k=>(tx("glCont")||{})[k]||k,
  esc=s=>String(s).replace(/[&<>"]/g,c=>({"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;"})[c]);
document.documentElement.lang=lang;if(lang==="ar")document.documentElement.dir="rtl";document.title="sTRXdr – "+tx("glTitle");
const still=matchMedia("(prefers-reduced-motion:reduce)").matches,bc=new BroadcastChannel("strx-mod");

// ---------- ustawienia okna (pamięta je główne okno w P.globe) ----------
const S=Object.assign({on:[],mode:"all",who:"all",win:15,col:"band",max:300,r:1500,hg:.5,wd:2.6,q:1,o:{}},P.globe);
S.o=Object.assign({top:true,spin:!still,aur:true,moon:true,sun:true,lights:true,brd:true,lab:true,rch:true,fc:true,grey:false,grid:false},S.o);
const on=new Set(S.on);let kT=0;const keep=()=>{S.on=[...on];clearTimeout(kT);kT=setTimeout(()=>bc.postMessage({t:"gopt",o:S}),400)};
const cam={la:34,lo:8,d:5.1,t:1,tt:1,tla:34,tlo:8,td:5.1,vla:0,vlo:0};

// ---------- dane ----------
let Q=null,reps=[],wx={kp:-1,sfi:0,au:0},off=0,now=Date.now()/1000,vis=[],pts=[],rb=[],best=0,sel=null,auV=0,got=false,reach=new Float32Array(144),G=null,src={},offline=false;
const MC=["#ffc53d","#ff6f8a","#46c8ff"],bandName=i=>G_BANDS[i][0].replace("m"," m"),col=s=>S.col==="band"?G_BANDS[s.b][1]:MC[s.m]||"#c9d3db",int=h=>parseInt(h.slice(1),16),khz=f=>(f/1000).toFixed(1);
async function load(){if(document.hidden&&got)return;
  try{const r=await fetch("/api/globe",{cache:"no-store"});if(!r.ok)throw 0;const j=await r.json(),d=gParse(j),first=!Q&&d.q;Q=d.q;reps=d.reps;wx=j.wx;src=j.src||{};offline=j.offline;now=j.now;got=true;
    if(first)home();if(sel){sel=reps.some(s=>s.a.c===sel.c||s.z.c===sel.c)?reps.map(s=>s.a.c===sel.c?s.a:s.z.c===sel.c?s.z:null).find(Boolean):null}
    if(wx.au&&wx.au!==auV){const a=await fetch("/api/globe/aurora");if(a.ok){G.aurora(new Uint8Array(await a.arrayBuffer()));auV=wx.au}}
    if(!wx.au)auV=0;if(!wx.t&&!wx.err&&!offline)setTimeout(load,3000);say("");refresh()}
  catch(_){say(tx("glConn"))}}
let bandH="";let mt;const say=(t,ms)=>{clearTimeout(mt);$("msg").textContent=t;if(ms)mt=setTimeout(()=>$("msg").textContent="",ms)};

function refresh(){const end=now+off*60,c=gCalc(reps,S,end),pr=gCalc(reps,S,end-S.win*60),L=[...on].sort((a,b)=>a-b);best=gBest(c,L);
  const x=c[best],b=bandName(best),ks=Object.entries(x.k).sort((a,z)=>z[1]-a[1]).map(k=>cont(k[0])),mx=Math.max(1,...c.map(q=>q.n)),elev=Q?Math.asin(gDot(Q.v,sunV()))/GR:0;
  $("h").textContent=!reps.length?tx("glWait"):!Q?tx("glTitle"):!x.n?(L.length===1?tx("glQuiet",{b}):tx("glQuietAll")):tx(L.length===1?(x.far?"glWorld":"glNearH"):L.length?"glSelBest":"glBest",{b});
  $("s").textContent=offline&&!reps.length?tx("glOffline"):!Q?tx("glNoQth"):!reps.length?tx("glNoData"):x.n?(ks.length?tx("glDirs",{k:ks.slice(0,3).join(", ")}).replace("..","."):tx("glOnlyNear"))+" "+tx("glSum",{m:S.win,n:x.n}):tx("glNone");
  $("wx").innerHTML=[wx.sfi>0&&`SFI <b>${Math.round(wx.sfi)}</b>`,wx.kp>=0&&`Kp <b>${wx.kp.toFixed(1)}</b>`,S.o.aur&&!wx.au&&wx.err&&esc(tx("glNoAur"))].filter(Boolean).join(" · ");
  const bh=`<button class="all" aria-pressed="${!L.length}" data-b="all"><b>${esc(tx("glAllB"))}</b><span>${esc(tx("glBands"))}</span></button>`+G_BANDS.map((q,i)=>{if(q[3]&&!c[i].n&&!on.has(i)&&!reps.some(s=>s.b===i))return "";
    const d=c[i].n-pr[i].n,k=Object.entries(c[i].k).sort((a,z)=>z[1]-a[1])[0],f=S.o.fc&&Q?gForecast(q[2],wx.sfi,wx.kp,elev):null;
    return `<button style="--b:${q[1]}" class="${c[i].n<2?"q":""}" aria-pressed="${on.has(i)}" data-b="${i}" title="${esc(tx("glSum",{m:S.win,n:c[i].n})+" "+(f!=null?tx("glF")[f]+". ":"")+tx("glClick"))}"><i style="height:${Math.round(c[i].n/mx*62)}px"></i><b>${parseInt(q[0])} ${d>1?"↗":d<-1?"↘":""}</b><span>${esc(k?cont(k[0]):tx(c[i].n?"glClose":"glSil"))}</span><em>${f!=null?[1,2,3].map(n=>`<u class="${f>=n?"on":""}"></u>`).join(""):""}</em></button>`}).join("");
  if(bh!==bandH&&!$("bands").matches(":active")){bandH=bh;$("bands").innerHTML=bh} // odświeżenie w trakcie kliknięcia gubiłoby klik
  reach.fill(0);rb=Q?L.filter(i=>c[i].n).sort((a,z)=>c[z].n-c[a].n).slice(0,3):[];if(Q&&!L.length&&x.n)rb=[best];rb.forEach((i,k)=>reach.set(gPetal(Q,c[i].f),k*48));
  vis=reps.filter(s=>gOk(s,S,end)&&(!on.size||on.has(s.b)));if(sel)vis.sort((a,z)=>mine(z)-mine(a));vis=vis.slice(0,S.max);
  const m=new Map();for(const s of vis)for(const p of [s.a,s.z]){const o=m.get(p)||{p,n:0,s};o.n++;m.set(p,o)}pts=[...m.values()].sort((a,z)=>z.n-a.n);
  upload();card();$("tl").textContent=(off?tx("glAgo",{n:-off}):tx("glNow"))+` · ${S.win} min`}
const mine=s=>+(s.a===sel||s.z===sel),sunV=()=>{const s=gSun((now+off*60)*1000);return gV(s.la,s.lo)};
function upload(){if(!G)return;const a=[],p=Q?[...Q.v,0xffffff,26*dpr,0,0]:[];for(const s of vis)a.push(...s.a.v,...s.z.v,int(col(s)),s.ph,sel&&!mine(s)?.12:1,0);
  for(const x of pts)if(!x.p.me)p.push(...x.p.v,int(col(x.s)),Math.min(20,11+x.n)*dpr*(x.p===sel?1.6:1),0,0);G.arcs.set(a);G.dots.set(p)}

// ---------- kamera ----------
const cv=$("gl"),lc=$("lab"),l2=lc.getContext("2d");let dpr=1,W=0,H=0,foc=1,foc0=1,bas;
function size(){W=innerWidth;H=innerHeight;const d=devicePixelRatio||1,lim=[1.2e6,3.2e6,1e9][S.q];dpr=Math.min(d,Math.max(.4,Math.sqrt(lim/(W*H)))); // jakość = najwięcej punktów obrazu
  cv.width=W*dpr;cv.height=H*dpr;lc.width=W*d;lc.height=H*d;l2.setTransform(d,0,0,d,0,0);foc0=Math.min(H,W*1.25)*1.75;upload()}
function basis(){foc=foc0*cam.t;const D=cam.d*cam.t,z=gV(cam.la,cam.lo),x=gNorm(gCross([0,1,0],z)),y=gCross(z,x),up=H*.035/foc0/cam.t;bas={C:z.map((q,i)=>q*D-y[i]*up*D),X:x,Y:y,Z:z}}
function scr(p){const q=p.map((x,i)=>x-bas.C[i]),k=foc/-gDot(q,bas.Z);return [W/2+gDot(q,bas.X)*k,H/2-gDot(q,bas.Y)*k]}
function go(la,lo){cam.tla=la;cam.tlo=cam.lo+gMod(lo-cam.lo+180,360)-180}
function home(){cam.tt=1;cam.td=5.1;go(gClamp(Q?Q.la-14:34,-60,60),Q?Q.lo-8:8)}
let hot=[];
function labels(){l2.clearRect(0,0,W,H);hot=[];l2.font='600 13px "Segoe UI",system-ui,sans-serif';l2.lineJoin="round";const bx=[],lim=gClamp(26*5/cam.d,18,70),l=sel?[{p:sel,s:vis[0]},...pts.filter(x=>x.p!==sel&&vis.some(s=>mine(s)&&(s.a===x.p||s.z===x.p)))]:pts.filter(x=>!x.p.me);
  for(const x of [...(Q?[{p:Q}]:[]),...l]){const v=x.p.v;if(gDot(v,bas.C)<=1.02)continue;const [a,b]=scr(v);if(a<0||b<0||a>W||b>H)continue;hot.push([a,b,x.p]);if(!S.o.lab||bx.length>lim)continue;const w=l2.measureText(x.p.c).width;
    for(const [dx,dy] of [[9,4],[-w-9,4],[-w/2,-10],[-w/2,20]]){const r=[a+dx-2,b+dy-12,w+4,15];if(bx.some(o=>r[0]<o[0]+o[2]&&o[0]<r[0]+r[2]&&r[1]<o[1]+o[3]&&o[1]<r[1]+r[3]))continue;bx.push(r);
      l2.lineWidth=3.5;l2.strokeStyle="#02060acc";l2.strokeText(x.p.c,a+dx,b+dy);l2.fillStyle=x.p.me||x.p===sel?"#ffd76a":"#f4f8fb";l2.fillText(x.p.c,a+dx,b+dy);break}}}
let last=0,rep=0,drag=false;
function frame(t){requestAnimationFrame(frame);if(document.hidden||t-last<(P.cpuSave===false?15:31))return;const dt=Math.min(.1,(t-last)/1000);last=t; // „Oszczędzaj procesor”: ok. 30 klatek/s
  if(!drag){cam.tlo+=cam.vlo;cam.tla=gClamp(cam.tla+cam.vla,-85,85);cam.vlo*=.92;cam.vla*=.92;if(S.o.spin&&!sel)cam.tlo+=dt*1.6}
  const k=1-Math.exp(-dt*9);cam.lo+=(cam.tlo-cam.lo)*k;cam.la+=(cam.tla-cam.la)*k;cam.d+=(cam.td-cam.d)*k;cam.t*=Math.exp(Math.log(cam.tt/cam.t)*Math.min(1,dt*2.2));
  if(rep){rep+=dt;const o=Math.min(0,-165+Math.round(rep*7/5)*5);if(o!==off){off=o;$("tr").value=o;refresh()}if(o>=0)stopPlay()}
  draw()}
function draw(){basis();const t=(Date.now()/1000+off*60)*1000,s=gSun(t),m=gMoon(t),q=Q?Q.v:[0,1,0],qn=Q?gNorm([0,1,0].map((x,i)=>x-q[i]*q[1])):[1,0,0],bcs=[];
  for(let i=0;i<3;i++){const c=int(G_BANDS[rb[i]??0][1]);bcs.push((c>>16)/255,(c>>8&255)/255,(c&255)/255)}
  G.draw({...bas,foc:foc*dpr,foc0:foc0*dpr,T:performance.now()/1000,sun:gV(s.la,s.lo),moon:{p:gV(m.la,m.lo).map(x=>x*m.r),r:.2725},Q:q,Qn:qn,Qe:gCross(qn,q),bc:bcs,reach,nr:S.o.rch?rb.length:0,o:{...S.o,aur:S.o.aur&&auV},wd:S.wd*dpr,hg:S.hg,move:still?0:1});
  labels();if(sel)place()}

// ---------- karta stacji ----------
function pick(p){sel=p&&!p.me?p:null;refresh()}
function card(){const c=$("card");c.hidden=!sel;if(!sel)return;const l=vis.filter(mine),tx1=gTx(l,sel),hears=l.filter(s=>s.a!==sel).map(s=>s.a);
  // znaki w karcie są przyciskami: klik przechodzi do tej stacji (stamtąd można przestroić radio)
  const some=(k,a)=>esc(tx(k,{c:"\n"})).replace("\n",()=>[...new Set(a)].slice(0,5).map(p=>p.me?esc(p.c):`<button class="cs" data-c="${esc(p.c)}">${esc(p.c)}</button>`).join(", "));
  c.innerHTML=`<b>${esc(sel.c)}</b><p>${esc(sel.n)}${Q?"<br>"+esc(tx("glPos",{d:Math.round(sel.d/10)*10,a:Math.round(gAz(Q,sel)/GR)})):""}${sel.x?"<br>≈ "+esc(tx("glApx")):""}</p>`+
    tx1.slice(0,4).map((o,i)=>`<button data-n="${i}">${esc(tx("glTune",{f:khz(o.f),m:["CW",tx("glPh"),tx("glDg")][o.m]||""}))}</button><p>${esc(tx("glAgo",{n:Math.max(0,Math.round((now-o.t)/60))}))} · ${some("glHeard",o.z)}</p>`).join("")+(tx1.length?"":`<p>${some("glOnlyRx",hears)}</p>`);
  const z=sel;c.onclick=e=>{const b=e.target.closest("[data-n]");if(b)return tuneTo(z,tx1[+b.dataset.n]);const w=e.target.closest("[data-c]"),p=w&&l.map(s=>s.a===z?s.z:s.a).find(x=>x.c===w.dataset.c);if(p){go(gClamp(p.la,-60,60),p.lo);pick(p)}};if(bas)place()}
const tuneTo=(p,o)=>bc.postMessage({t:"gtune",f:o.f,c:p.c,md:G_MODES[o.m]||""});
function place(){const [a,b]=scr(sel.v),c=$("card");c.style.left=gClamp(a+26,8,W-c.offsetWidth-8)+"px";c.style.top=gClamp(b-60,8,H-c.offsetHeight-8)+"px"}

// ---------- obsługa ----------
const ptr=new Map();let mv=0;
cv.onpointerdown=e=>{cv.setPointerCapture(e.pointerId);ptr.set(e.pointerId,[e.clientX,e.clientY]);drag=true;mv=0;cam.vlo=cam.vla=0;cv.classList.add("d")};
cv.onpointermove=e=>{const o=ptr.get(e.pointerId);if(!o)return;const n=[e.clientX,e.clientY];if(ptr.size===2){const z=[...ptr].find(x=>x[0]!==e.pointerId)[1];cam.td=gClamp(cam.td*Math.hypot(o[0]-z[0],o[1]-z[1])/Math.max(20,Math.hypot(n[0]-z[0],n[1]-z[1])),1.35,14)}
  else{const k=(cam.d-1)/foc0/GR*.95,dx=(n[0]-o[0])*k,dy=(n[1]-o[1])*k,f=1/Math.max(.3,Math.cos(cam.tla*GR));mv+=Math.abs(n[0]-o[0])+Math.abs(n[1]-o[1]);cam.tlo-=dx*f;cam.tla=gClamp(cam.tla+dy,-85,85);cam.vlo=-dx*f*.6;cam.vla=dy*.6}ptr.set(e.pointerId,n)};
const up=e=>{ptr.delete(e.pointerId);if(!ptr.size){drag=false;cv.classList.remove("d")}};
cv.onpointercancel=up;cv.onpointerup=e=>{up(e);if(mv>5)return;let b=null,d=20;for(const [x,y,p] of hot){const q=Math.hypot(x-e.clientX,y-e.clientY);if(q<d){d=q;b=p}}pick(b)};
cv.addEventListener("wheel",e=>{e.preventDefault();cam.td=gClamp(cam.td*Math.exp(e.deltaY*.0011),1.35,14)},{passive:false});
addEventListener("keydown",e=>{const m={ArrowLeft:[0,-8],ArrowRight:[0,8],ArrowUp:[8,0],ArrowDown:[-8,0]}[e.key];if(m&&!/INPUT|SELECT/.test(e.target.tagName)){cam.tla=gClamp(cam.tla+m[0],-85,85);cam.tlo+=m[1]}
  if(e.key==="+")cam.td=Math.max(1.35,cam.td*.85);if(e.key==="-")cam.td=Math.min(14,cam.td*1.18);if(e.key==="Escape")pick(null);if(e.key==="h"||e.key==="H")clean()});
const clean=()=>{if(document.body.classList.toggle("clean"))say(tx("glCleanT"),3500)};cv.ondblclick=()=>{if(document.body.classList.contains("clean"))clean()};
const set=(k,v)=>{S.o[k]=v;const b=document.querySelector(`[data-o=${k}]`);if(b)b.setAttribute("aria-pressed",v);keep()};
function panel(){const mins=[5,15,30,60].map(n=>[n,n+" min"]),sl=(k,t,o)=>`<label>${esc(tx(t))}<select data-s="${k}">${o.map(([v,n])=>`<option value="${v}"${String(S[k])===String(v)?" selected":""}>${esc(n)}</option>`).join("")}</select></label>`,rg=(k,t,a,b)=>`<label>${esc(tx(t))}<input data-r="${k}" type="range" min="${a}" max="${b}" step="any" value="${S[k]}"></label>`;
  $("opt").innerHTML=`<div class="half" id="acts">${[["fly","glFly"],["flyS","glFlyS"],["home","glHome"],["fs","glFs"],["clean","glClean"]].map(([k,t])=>`<button id="${k}" class="go">${esc(tx(t))}</button>`).join("")}</div><details open><summary>${esc(tx("glGQ"))}</summary>${sl("who","glWho",[["all",tx("glWAll")],["near",tx("glWNear")],["me",tx("glWMe")]])}${sl("r","glR",[500,1000,1500,3000].map(n=>[n,n+" km"]))}${sl("mode","glMode",[["all",tx("glAll")],["0","CW"],["1",tx("glPh")],["2",tx("glDg")]])}${sl("win","glWin",mins)}${sl("max","glMax",[100,300,600,1200].map(n=>[n,n]))}${sl("col","glCol",[["band",tx("glCB")],["mode",tx("glCM")]])}<div class="half">${rg("hg","glHg",0,1)}${rg("wd","glWd",1.4,6)}</div></details>`+
    `<details open><summary>${esc(tx("glGV"))}</summary>${[["spin","glSpin"],["aur","glAur"],["moon","glMoonO"],["sun","glSunO"],["lights","glLights"],["brd","glBrd"],["lab","glLab"],["rch","glRch"],["fc","glFc"],["grey","glGrey"],["grid","glGrid"],["top","glTop"]].map(([k,t])=>`<button data-o="${k}"${k==="top"?" hidden":""} aria-pressed="${!!S.o[k]}">${esc(tx(t))}</button>`).join("")}${sl("q","glQ",[[0,tx("glQ0")],[1,tx("glQ1")],[2,tx("glQ2")]])}</details>`;
  if(innerWidth<820||innerHeight<860)document.querySelectorAll("#opt details").forEach((d,i)=>d.open=innerWidth>=820&&!i);
  const beside=(o,f,a,b,d,z)=>()=>{cam.vlo=cam.vla=0;set("spin",false);set(o,true);pick(null);const m=f((now+off*60)*1000);cam.td=d;cam.tt=z;go(gClamp(-m.la+a,-60,60),m.lo+180-b/Math.cos(m.la*GR))};
  $("fly").onclick=beside("moon",gMoon,.8,3.2,6.4,14);$("flyS").onclick=beside("sun",gSun,5,15,5.1,1); // tuż obok brzegu Ziemi; Księżyc w naturalnej skali z daleka, Słońce bez zbliżenia (blask zalałby obraz)
  $("home").onclick=home;$("clean").onclick=clean;$("fs").onclick=()=>document.fullscreenElement?document.exitFullscreen():document.documentElement.requestFullscreen().catch(()=>{})}
$("opt").addEventListener("click",e=>{const b=e.target.closest("[data-o]");if(b){set(b.dataset.o,!S.o[b.dataset.o]);if(b.dataset.o==="top")pin();refresh()}});
$("opt").addEventListener("change",e=>{const k=e.target.dataset.s;if(!k)return;const v=e.target.value;S[k]=["win","max","r","q"].includes(k)?+v:v;keep();if(k==="q")size();pick(null)});
$("opt").addEventListener("input",e=>{const k=e.target.dataset.r;if(k){S[k]=+e.target.value;keep()}});
let lb=-1,lt=0;$("bands").onclick=e=>{const b=e.target.closest("[data-b]");if(!b)return;if(b.dataset.b==="all")on.clear();else{const n=+b.dataset.b,t=performance.now();if(lb===n&&t-lt<350){on.clear();on.add(n)}else on.has(n)?on.delete(n):on.add(n);lb=n;lt=t}keep();pick(null)};
const stopPlay=()=>{rep=0;$("play").textContent="▶"};$("tr").oninput=e=>{stopPlay();off=+e.target.value;refresh()};$("play").onclick=()=>{if(rep)stopPlay();else{rep=.001;$("play").textContent="❚❚"}};

// ---------- okno: miejsce, zamykanie razem z programem ----------
modPlace();let hb=Date.now(),geo=null,gk="";
bc.onmessage=e=>{const m=e.data||{};if(m.t==="hb")hb=Date.now();if(m.t==="gtuned")say(tx("glTuned",{f:khz(m.f),c:m.c}),4000);if(m.t==="gmsg")say(m.m,5000);if(m.t==="gtopok")document.querySelector("[data-o=top]").hidden=false};
// zawsze na wierzchu: okno prosi główne okno, a ono program (wintop.go); przełącznik widać dopiero, gdy program to umie
const pin=()=>bc.postMessage({t:"gtop",on:!!S.o.top,title:document.title});addEventListener("fullscreenchange",pin);
setInterval(()=>{if(Date.now()-hb>MOD_LOST_MS*2){window.close();return}if(document.fullscreenElement)return;const g=modGeoNow(window,geo);if(!g)return;geo=g;const k=JSON.stringify(g);if(k!==gk){gk=k;bc.postMessage({t:"gpos",g})}},500);
addEventListener("pagehide",()=>bc.postMessage({t:"gbye"}));
addEventListener("resize",size);document.addEventListener("visibilitychange",()=>{if(!document.hidden)load()});

(async()=>{say(tx("glLoad"));$("play").setAttribute("aria-label",tx("glPlay"));$("play").title=tx("glPlay");$("tr").setAttribute("aria-label",tx("glTimeA"));cv.setAttribute("aria-label",tx("glTitle"));panel();pin();
  const img=s=>new Promise((y,n)=>{const i=new Image();i.onload=()=>y(i);i.onerror=n;i.src=s});G=globeGL(cv,await Promise.all([img("globe-day.jpg"),img("globe-nb.jpg")]));
  if(!G){say(tx("glNoGl"));return}
  size();refresh();requestAnimationFrame(frame);await load();setInterval(load,15000)})().catch(e=>say(String(e.message||e)));
}
