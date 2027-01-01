// SPDX-License-Identifier: GPL-3.0-only
// Okno „Kula DX” (3.6, prośba Tomka 28.12): kula ziemska z łukami „kto kogo słyszy” i doradca pasm. Otwiera je globewin.js z zakładki DX.
// Dane: /api/globe co 15 s (globe.go). Ustawienia widoku trzyma główne okno (P.globe), strojenie radia też robi ono (BroadcastChannel).
// Kamera, mysz, podpisy i panel opcji: globe-view.js (wspólne z Kulą LOG).
"use strict";{
Object.assign(T.pl,{glTitle:"Kula DX",glBest:"Teraz najlepiej {b}",glSelBest:"Z wybranych najlepiej {b}",glWorld:"{b}: słychać świat",glNearH:"{b}: słychać blisko",glQuiet:"{b}: cisza",glQuietAll:"Cisza w zgłoszeniach",glWait:"Zbieram zgłoszenia",
  glSum:"Zgłoszenia z Twojej okolicy w {m} min: {n}.",glDirs:"Kierunki: {k}.",glOnlyNear:"Tylko bliskie stacje.",glNone:"Nikt w Twojej okolicy nic nie zgłosił. Pasmo może być otwarte, tylko nikt go teraz nie używa.",
  glNoQth:"Wpisz swój lokator w Ustawieniach (Stacja), wtedy kula pokaże Twój dom, a doradca oceni pasma z Twojej okolicy.",glNoData:"Nie ma jeszcze zgłoszeń. Sprawdź, czy w zakładce DX są włączone źródła. Kula zapełnia się w ciągu kilku minut.",glOffline:"Praca bez internetu jest włączona w Ustawieniach, więc nie ma zgłoszeń ani zorzy.",
  glGQ:"Łączności",glWho:"Skąd",glWAll:"cały świat",glWNear:"moja okolica",glWMe:"tylko mój znak",glR:"Moja okolica to",
  glWin:"Okno czasu",glAur:"Zorza polarna",glRch:"Zasięg z mojej okolicy",
  glFc:"Prognoza ze Słońca",
  glClose:"blisko",glSil:"cisza",glF:["Prognoza ze Słońca: zamknięte","Prognoza ze Słońca: słabo","Prognoza ze Słońca: średnio","Prognoza ze Słońca: dobrze"],
  glHeard:"słyszą go: {c}",glOnlyRx:"Tylko odbiera. Słyszy: {c}",glTune:"Przestrój na {f} {m}",glTuned:"Radio: {f} kHz, znak {c} wpisany do logu.",glNow:"Teraz",glAgo:"{n} min temu",glPlay:"Odtwórz ostatnie 3 godziny",glTimeA:"Czas",glNoAur:"NOAA nie podało mapy zorzy."});
Object.assign(T.en,{glTitle:"DX globe",glBest:"Best right now: {b}",glSelBest:"Best of the selected: {b}",glWorld:"{b}: the world is audible",glNearH:"{b}: nearby stations only",glQuiet:"{b}: quiet",glQuietAll:"No reports right now",glWait:"Collecting reports",
  glSum:"Reports from your area in {m} min: {n}.",glDirs:"Directions: {k}.",glOnlyNear:"Nearby stations only.",glNone:"Nobody in your area has reported anything. The band may be open, just not in use right now.",
  glNoQth:"Enter your locator in Settings (Station): the globe will show your home and the advisor will rate the bands from your area.",glNoData:"No reports yet. Check that sources are turned on in the DX tab. The globe fills up within a few minutes.",glOffline:"Working without internet is turned on in Settings, so there are no reports and no aurora.",
  glGQ:"Contacts",glWho:"From",glWAll:"whole world",glWNear:"my area",glWMe:"my call only",glR:"My area is",
  glWin:"Time window",glAur:"Aurora",glRch:"Reach from my area",
  glFc:"Forecast from the Sun",
  glClose:"nearby",glSil:"quiet",glF:["Forecast from the Sun: closed","Forecast from the Sun: poor","Forecast from the Sun: fair","Forecast from the Sun: good"],
  glHeard:"heard by: {c}",glOnlyRx:"Receiving only. Hears: {c}",glTune:"Tune to {f} {m}",glTuned:"Radio: {f} kHz, call {c} entered in the log.",glNow:"Now",glAgo:"{n} min ago",glPlay:"Play the last 3 hours",glTimeA:"Time",glNoAur:"NOAA has not provided the aurora map."});

// ---------- ustawienia okna (pamięta je główne okno w P.globe) ----------
const S=Object.assign({on:[],mode:"all",who:"all",win:15,col:"band",max:300,r:1500,hg:.5,wd:2.6,q:1,o:{}},P.globe);
S.o=Object.assign({top:true,spin:!still,aur:true,moon:true,sun:true,lights:true,brd:true,lab:true,rch:true,fc:true,grey:false,grid:false},S.o);
const on=new Set(S.on);

// ---------- dane ----------
let Q=null,reps=[],wx={kp:-1,sfi:0,au:0},off=0,now=Date.now()/1000,vis=[],pts=[],rb=[],best=0,sel=null,auV=0,got=false,reach=new Float32Array(144),src={},offline=false;
const bandName=i=>G_BANDS[i][0].replace("m"," m"),col=s=>S.col==="band"?G_BANDS[s.b][1]:MC[s.m]||"#c9d3db",khz=f=>(f/1000).toFixed(1);
async function load(){if(document.hidden&&got)return;
  try{const r=await fetch("/api/globe",{cache:"no-store"});if(!r.ok)throw 0;const j=await r.json(),d=gParse(j),first=!Q&&d.q;Q=d.q;reps=d.reps;wx=j.wx;src=j.src||{};offline=j.offline;now=j.now;got=true;
    if(first)V.home();if(sel){sel=reps.some(s=>s.a.c===sel.c||s.z.c===sel.c)?reps.map(s=>s.a.c===sel.c?s.a:s.z.c===sel.c?s.z:null).find(Boolean):null}
    if(wx.au&&wx.au!==auV){const a=await fetch("/api/globe/aurora");if(a.ok){V.G.aurora(new Uint8Array(await a.arrayBuffer()));auV=wx.au}}
    if(!wx.au)auV=0;if(!wx.t&&!wx.err&&!offline)setTimeout(load,3000);say("");refresh()}
  catch(_){say(tx("glConn"))}}

function refresh(){const end=now+off*60,c=gCalc(reps,S,end),pr=gCalc(reps,S,end-S.win*60),L=[...on].sort((a,b)=>a-b);best=gBest(c,L);
  const x=c[best],b=bandName(best),ks=Object.entries(x.k).sort((a,z)=>z[1]-a[1]).map(k=>cont(k[0])),mx=Math.max(1,...c.map(q=>q.n)),elev=Q?Math.asin(gDot(Q.v,sunV()))/GR:0;
  $("h").textContent=!reps.length?tx("glWait"):!Q?tx("glTitle"):!x.n?(L.length===1?tx("glQuiet",{b}):tx("glQuietAll")):tx(L.length===1?(x.far?"glWorld":"glNearH"):L.length?"glSelBest":"glBest",{b});
  $("s").textContent=offline&&!reps.length?tx("glOffline"):!Q?tx("glNoQth"):!reps.length?tx("glNoData"):x.n?(ks.length?tx("glDirs",{k:ks.slice(0,3).join(", ")}).replace("..","."):tx("glOnlyNear"))+" "+tx("glSum",{m:S.win,n:x.n}):tx("glNone");
  $("wx").innerHTML=[wx.sfi>0&&`SFI <b>${Math.round(wx.sfi)}</b>`,wx.kp>=0&&`Kp <b>${wx.kp.toFixed(1)}</b>`,S.o.aur&&!wx.au&&wx.err&&esc(tx("glNoAur"))].filter(Boolean).join(" · ");
  const bh=`<button class="all" aria-pressed="${!L.length}" data-b="all"><b>${esc(tx("glAllB"))}</b><span>${esc(tx("glBands"))}</span></button>`+G_BANDS.map((q,i)=>{if(q[3]&&!c[i].n&&!on.has(i)&&!reps.some(s=>s.b===i))return "";
    const d=c[i].n-pr[i].n,k=Object.entries(c[i].k).sort((a,z)=>z[1]-a[1])[0],f=S.o.fc&&Q?gForecast(q[2],wx.sfi,wx.kp,elev):null;
    return `<button style="--b:${q[1]}" class="${c[i].n<2?"q":""}" aria-pressed="${on.has(i)}" data-b="${i}" title="${esc(tx("glSum",{m:S.win,n:c[i].n})+" "+(f!=null?tx("glF")[f]+". ":"")+tx("glClick"))}"><i style="height:${Math.round(c[i].n/mx*62)}px"></i><b>${parseInt(q[0])} ${d>1?"↗":d<-1?"↘":""}</b><span>${esc(k?cont(k[0]):tx(c[i].n?"glClose":"glSil"))}</span><em>${f!=null?[1,2,3].map(n=>`<u class="${f>=n?"on":""}"></u>`).join(""):""}</em></button>`}).join("");
  V.bands(bh);
  reach.fill(0);rb=Q?L.filter(i=>c[i].n).sort((a,z)=>c[z].n-c[a].n).slice(0,3):[];if(Q&&!L.length&&x.n)rb=[best];rb.forEach((i,k)=>reach.set(gPetal(Q,c[i].f),k*48));
  vis=reps.filter(s=>gOk(s,S,end)&&(!on.size||on.has(s.b)));if(sel)vis.sort((a,z)=>mine(z)-mine(a));vis=vis.slice(0,S.max);
  const m=new Map();for(const s of vis)for(const p of [s.a,s.z]){const o=m.get(p)||{p,n:0,s};o.n++;m.set(p,o)}pts=[...m.values()].sort((a,z)=>z.n-a.n);
  V.upload();card();$("tl").textContent=(off?tx("glAgo",{n:-off}):tx("glNow"))+` · ${S.win} min`}
const mine=s=>+(s.a===sel||s.z===sel),sunV=()=>{const s=gSun((now+off*60)*1000);return gV(s.la,s.lo)};
function upload(dpr){const a=[],p=Q?[...Q.v,0xffffff,26*dpr,0,0]:[];for(const s of vis)a.push(...s.a.v,...s.z.v,int(col(s)),s.ph,sel&&!mine(s)?.12:1,0);
  for(const x of pts)if(!x.p.me)p.push(...x.p.v,int(col(x.s)),Math.min(20,11+x.n)*dpr*(x.p===sel?1.6:1),0,0);V.G.arcs.set(a);V.G.dots.set(p)}

// ---------- podpisy i scena (kamera, mysz i panel: globe-view.js) ----------
const list=()=>sel?[sel,...pts.filter(x=>x.p!==sel&&vis.some(s=>mine(s)&&(s.a===x.p||s.z===x.p))).map(x=>x.p)]:pts.filter(x=>!x.p.me).map(x=>x.p);
function scene(){const c=[];for(let i=0;i<3;i++){const x=int(G_BANDS[rb[i]??0][1]);c.push((x>>16)/255,(x>>8&255)/255,(x&255)/255)}
  return {bc:c,reach,nr:S.o.rch?rb.length:0,o:{...S.o,aur:S.o.aur&&auV}}}
let rep=0;function step(dt){if(!rep)return;rep+=dt;const o=Math.min(0,-165+Math.round(rep*7/5)*5);if(o!==off){off=o;$("tr").value=o;refresh()}if(o>=0)stopPlay()}

// ---------- karta stacji ----------
function pick(p){sel=p;refresh()}
function card(){const c=$("card");c.hidden=!sel;if(!sel)return;const l=vis.filter(mine),tx1=gTx(l,sel),hears=l.filter(s=>s.a!==sel).map(s=>s.a);
  // znaki w karcie są przyciskami: klik przechodzi do tej stacji (stamtąd można przestroić radio)
  const some=(k,a)=>esc(tx(k,{c:"\n"})).replace("\n",()=>[...new Set(a)].slice(0,5).map(p=>p.me?esc(p.c):`<button class="cs" data-c="${esc(p.c)}">${esc(p.c)}</button>`).join(", "));
  c.innerHTML=`<b>${esc(sel.c)}</b><p>${esc(sel.n)}${Q?"<br>"+esc(tx("glPos",{d:Math.round(sel.d/10)*10,a:Math.round(gAz(Q,sel)/GR)})):""}${sel.x?"<br>≈ "+esc(tx("glApx")):""}</p>`+
    tx1.slice(0,4).map((o,i)=>`<button data-n="${i}">${esc(tx("glTune",{f:khz(o.f),m:["CW",tx("glPh"),tx("glDg")][o.m]||""}))}</button><p>${esc(tx("glAgo",{n:Math.max(0,Math.round((now-o.t)/60))}))} · ${some("glHeard",o.z)}</p>`).join("")+(tx1.length?"":`<p>${some("glOnlyRx",hears)}</p>`);
  const z=sel;c.onclick=e=>{const b=e.target.closest("[data-n]");if(b)return tuneTo(z,tx1[+b.dataset.n]);const w=e.target.closest("[data-c]"),p=w&&l.map(s=>s.a===z?s.z:s.a).find(x=>x.c===w.dataset.c);if(p){V.go(gClamp(p.la,-60,60),p.lo);pick(p.me?null:p)}};V.place()}
const tuneTo=(p,o)=>bc.postMessage({t:"gtune",f:o.f,c:p.c,md:G_MODES[o.m]||""});

// ---------- okno ----------
const stopPlay=()=>{rep=0;$("play").textContent="▶"};$("tr").oninput=e=>{stopPlay();off=+e.target.value;refresh()};$("play").onclick=()=>{if(rep)stopPlay();else{rep=.001;$("play").textContent="❚❚"}};
const V=globeView({w:"",title:tx("glTitle"),S,on,q:()=>Q,sel:()=>sel,pick,list,upload,refresh,step,scene,load,time:()=>Date.now()+off*60000,
  toggles:[["spin","glSpin"],["aur","glAur"],["moon","glMoonO"],["sun","glSunO"],["lights","glLights"],["brd","glBrd"],["lab","glLab"],["rch","glRch"],["fc","glFc"],["grey","glGrey"],["grid","glGrid"]],
  msg:m=>{if(m.t==="gtuned")say(tx("glTuned",{f:khz(m.f),c:m.c}),4000);if(m.t==="gmsg")say(m.m,5000)},
  panel:(sl,rg)=>`<details open><summary>${esc(tx("glGQ"))}</summary>${sl("who","glWho",[["all",tx("glWAll")],["near",tx("glWNear")],["me",tx("glWMe")]])}${sl("r","glR",[500,1000,1500,3000].map(n=>[n,n+" km"]))}${sl("mode","glMode",[["all",tx("glAll")],["0","CW"],["1",tx("glPh")],["2",tx("glDg")]])}${sl("win","glWin",[5,15,30,60].map(n=>[n,n+" min"]))}${sl("max","glMax",[100,300,600,1200].map(n=>[n,n]))}${sl("col","glCol",[["band",tx("glCB")],["mode",tx("glCM")]])}<div class="half">${rg("hg","glHg",0,1)}${rg("wd","glWd",1.4,6)}</div></details>`});
$("play").setAttribute("aria-label",tx("glPlay"));$("play").title=tx("glPlay");$("tr").setAttribute("aria-label",tx("glTimeA"));
V.start().catch(e=>say(String(e.message||e)));
}
