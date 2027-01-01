// SPDX-License-Identifier: GPL-3.0-only
// Okno „Kula LOG” (po 3.7.0, prośba Tomka 1.01.2027): łączności z logu na kuli ziemskiej, łuki od mojego domu, znaki do wyboru, odtwarzanie
// historii i zapis filmu. Otwiera je globewin.js z zakładki LOG. Dane: /api/globe/log (globelog.go). Kula i panel: globe-view.js, obliczenia: globelog-core.js.
"use strict";{
Object.assign(T.pl,{klTitle:"Kula LOG",klN:"Łączności: {n}",klSum:"Stacje: {s}. Kraje: {c}.",klFar:"Najdalej: {c}, {n}, {d} km.",klBad:"Bez znanego miejsca: {n}.",klEmpty:"Log jest pusty. Zapisz pierwszą łączność albo zaimportuj log.",klNoneF:"Brak łączności dla tego wyboru.",
  klNoQth:"Wpisz swój lokator w Ustawieniach (Stacja), wtedy pojawią się łuki i odległości.",klShow:"Co pokazać",klPer:"Okres",klPAll:"cały log",klPR:"zakres od – do",klFrom:"Od (UTC)",klTo:"Do (UTC)",klRecW:"Zapis filmu mocno obciąża komputer, czasem przez kilkanaście minut. Widmo i dźwięk mogą się wtedy przycinać, więc nie zapisuj filmu w trakcie pracy na radiu.",klRngT:"Data i godzina UTC, np. 2026-12-30 18:30. Bez godziny liczy się cały dzień.",klPD:"ostatnie {n} dni",klArc:"Łuki",klOther:"inne",klCnt:"Łączności z tą stacją: {n}",klMore:"i {n} więcej",
  klHist:"Historia i film",klDur:"Długość",klAuto:"dobierz automatycznie",klFmt:"Format filmu",klFW:"poziomy 1920×1080",klFS:"kwadrat 1080×1080",klFT:"pionowy 1080×1920",klSz:"Wielkość filmu",klSzN:"zwykła (ok. 75 MB na minutę)",klSzM:"do 25 MB, na komunikator",klPlay:"▶ Odtwórz historię",klRec:"⏺ Zapisz film",klStop:"■ Przerwij (Esc)",
  klRecT:"Zapisuje odtwarzanie historii do pliku MP4, klatka po klatce, więc film jest płynny na każdym komputerze. Na wolniejszym trwa to dłużej.",klQC:"Łączności: {n}   Kraje: {c}",klSaved:"Film zapisany w pobranych plikach: {f}",klNoRec:"Ta przeglądarka nie umie zapisać filmu. Użyj Chrome albo Edge na komputerze przy radiu.",klRecErr:"Nagranie filmu się nie udało: {e}"});
Object.assign(T.en,{klTitle:"Log globe",klN:"Contacts: {n}",klSum:"Stations: {s}. Countries: {c}.",klFar:"Farthest: {c}, {n}, {d} km.",klBad:"Without a known place: {n}.",klEmpty:"The log is empty. Save your first contact or import a log.",klNoneF:"No contacts for this selection.",
  klNoQth:"Enter your locator in Settings (Station) to see the arcs and distances.",klShow:"What to show",klPer:"Period",klPAll:"whole log",klPR:"range from – to",klFrom:"From (UTC)",klTo:"To (UTC)",klRecW:"Saving a video puts a heavy load on the computer, sometimes for over ten minutes. The spectrum and audio may stutter, so do not save a video while operating the radio.",klRngT:"UTC date and time, e.g. 2026-12-30 18:30. Without the time the whole day counts.",klPD:"last {n} days",klArc:"Arcs",klOther:"other",klCnt:"Contacts with this station: {n}",klMore:"and {n} more",
  klHist:"History and video",klDur:"Length",klAuto:"automatic",klFmt:"Video format",klFW:"landscape 1920×1080",klFS:"square 1080×1080",klFT:"portrait 1080×1920",klSz:"Video size",klSzN:"normal (about 75 MB per minute)",klSzM:"up to 25 MB, for messengers",klPlay:"▶ Play the history",klRec:"⏺ Save a video",klStop:"■ Stop (Esc)",
  klRecT:"Saves the playback to an MP4 file, frame by frame, so the video is smooth on any computer. On a slower one it takes longer.",klQC:"Contacts: {n}   Countries: {c}",klSaved:"Video saved to your downloads: {f}",klNoRec:"This browser cannot save a video. Use Chrome or Edge on the computer at the radio.",klRecErr:"Recording the video failed: {e}"});

const S=Object.assign({on:[],mode:"all",per:"all",col:"band",max:300,hg:.8,wd:2.6,q:1,dur:0,fmt:"w",size:"n",from:"",to:"",o:{}},P.globeLog);
S.o=Object.assign({top:true,spin:!still,arc:true,lab:true,moon:true,sun:true,lights:true,brd:true,grey:false,grid:false},S.o);
const on=new Set(S.on),reach=new Float32Array(144),FMT={w:[1920,1080],s:[1080,1080],t:[1080,1920]};

// ---------- dane ----------
let D={me:null,rows:[],bad:0},ver="",sel=null,view=lgView([],S,on,0),got=false,busy=false;
const bandName=i=>LG_BANDS[i][0]==="?"?tx("klOther"):LG_BANDS[i][0].replace(/(\d)([a-z])/,"$1 $2"),col=r=>S.col==="band"?LG_BANDS[r.b][1]:MC[r.m]||"#c9d3db",utc=t=>new Date(t*1000).toISOString().slice(0,16).replace("T"," ");
async function load(){if(busy||film||document.hidden&&got)return;busy=true;
  try{const r=await fetch("/api/globe/log?v="+encodeURIComponent(ver),{cache:"no-store"});if(!r.ok)throw 0;const j=await r.json();if(!got||$("msg").textContent===tx("glConn"))say("");
    if(!j.same&&!film){const was=D.me;ver=j.v;D=lgParse(j);if(sel)sel=D.rows.map(x=>x.s).find(s=>s.c===sel.c&&s.la===sel.la&&s.lo===sel.lo)||null;years();if(!was&&D.me)V.home();refresh()}got=true}
  catch(_){say(tx("glConn"))}finally{busy=false}}
function years(){const s=document.querySelector("[data-s=per]");if(!s)return;const y=[...new Set(D.rows.map(r=>new Date(r.t*1000).getUTCFullYear()))].reverse().map(x=>["y"+x,x]);
  const l=[["all",tx("klPAll")],...[7,30,365].map(n=>["d"+n,tx("klPD",{n})]),["r",tx("klPR")],...y];if(!l.some(x=>x[0]===S.per))S.per="all";s.innerHTML=l.map(([v,n])=>`<option value="${v}"${v===S.per?" selected":""}>${esc(n)}</option>`).join("")}
// zakres „od – do”: na początek cały log; zła data = czerwone pole, a zakres zostaje poprzedni
function range(){const b=$("rng");if(!b)return;b.hidden=S.per!=="r";if(b.hidden||!D.rows.length)return;S.from||=utc(D.rows[0].t);S.to||=utc(D.rows[D.rows.length-1].t);
  for(const i of b.querySelectorAll("input"))if(document.activeElement!==i&&!i.classList.contains("bad"))i.value=S[i.dataset.t]}
$("opt").addEventListener("input",e=>{const k=e.target.dataset.t;if(!k)return;const ok=lgTime(e.target.value,k==="to")!==null;e.target.classList.toggle("bad",!ok);if(ok){S[k]=e.target.value.trim();V.keep();pick(null)}});
function refresh(){if(film)return;range();view=lgView(D.rows,S,on,Date.now()/1000);const w=view,mx=Math.max(1,...w.n),f=w.far;
  if(sel&&!w.st.some(x=>x.p===sel))sel=null;
  $("h").textContent=tx("klN",{n:w.rows.length});
  $("s").textContent=!D.rows.length?(got?tx("klEmpty"):""):!w.rows.length?tx("klNoneF"):tx("klSum",{s:w.st.length,c:w.dxcc})+" "+(D.me?tx("klFar",{c:f.c,n:f.n||"?",d:Math.round(f.d/10)*10}):tx("klNoQth"));
  $("wx").textContent=D.bad?tx("klBad",{n:D.bad}):"";$("play").disabled=$("rec").disabled=!w.rows.length||!D.me;
  V.bands(`<button class="all" aria-pressed="${!on.size}" data-b="all"><b>${esc(tx("glAllB"))}</b><span>${esc(tx("glBands"))}</span></button>`+LG_BANDS.map((q,i)=>q[3]&&!w.n[i]&&!on.has(i)?"":
    `<button style="--b:${q[1]}" class="${w.n[i]?"":"q"}" aria-pressed="${on.has(i)}" data-b="${i}" title="${esc(bandName(i)+" · "+tx("klN",{n:w.n[i]})+". "+tx("glClick"))}"><i style="height:${Math.round(w.n[i]/mx*62)}px"></i><b>${esc(q[0]==="?"?tx("klOther"):q[0].replace(/m$/,w=>/c/.test(q[0])?w:""))}</b><span>${w.n[i]}</span></button>`).join(""));
  V.upload();card()}

// ---------- kula ----------
const home=dpr=>D.me?[...D.me.v,0xffffff,26*dpr,0,0]:[],dot=(r,z)=>[...r.s.v,int(col(r)),z,0,0];
function upload(dpr){const a=[],p=home(dpr),big=view.st.length>3000?8:view.st.length>600?10:13; // w dużym logu mniejsze kropki, żeby Europa nie była jedną plamą
  if(film)return film.up(dpr);
  if(D.me&&S.o.arc){const l=view.st.slice(0,S.max);if(sel&&!l.some(x=>x.p===sel))l.push(view.st.find(x=>x.p===sel));for(const x of l)a.push(...D.me.v,...x.p.v,int(col(x.r)),x.p.ph,sel&&x.p!==sel?.12:1,0)}
  for(const x of view.st)p.push(...dot(x.r,Math.min(big+5,big+x.n-1)*dpr*(x.p===sel?1.8:1)));V.G.arcs.set(a);V.G.dots.set(p)}
const list=()=>film?film.near:sel?[sel,...view.st.filter(x=>x.p!==sel).map(x=>x.p)]:view.names||(view.names=view.st.map(x=>x.p));
const scene=()=>({...(film?{sun:gV(...film.sun),T:film.t}:{}),bc:[1,1,1,1,1,1,1,1,1],reach,nr:0,o:{...S.o,aur:false}});

// ---------- karta stacji ----------
function pick(p){if(film)return;sel=p;refresh()}
function card(){const c=$("card");c.hidden=!sel;if(!sel)return;const l=view.rows.filter(r=>r.s===sel).reverse();
  c.innerHTML=`<b>${esc(sel.c)}</b><p>${esc(sel.n)}${D.me?"<br>"+esc(tx("glPos",{d:Math.round(sel.d/10)*10,a:Math.round(gAz(D.me,sel)/GR)})):""}${sel.x?"<br>≈ "+esc(tx("glApx")):""}<br>${esc(tx("klCnt",{n:l.length}))}</p><ul>`+
    l.slice(0,8).map(r=>`<li>${utc(r.t)} · ${esc(bandName(r.b))} · ${esc(r.md)}</li>`).join("")+(l.length>8?`<li>${esc(tx("klMore",{n:l.length-8}))}</li>`:"")+"</ul>";V.place()}

// ---------- historia i film ----------
let film=null; // odtwarzanie: {p: plan, t, near: podpisane stacje, born: kiedy wskoczyły, up: łuki i kropki na tę chwilę, v: prędkość kamery, rec: zapis filmu}
const ease=x=>{x=gClamp(x,0,1);return x*x*(3-2*x)};
function play(rec){if(film||!view.rows.length||!D.me)return;sel=null;card();const p=lgPlan(view.rows,S.dur),c=V.cam,was={la:c.la,lo:c.lo,td:c.td};
  const aim=p.steps.map(s=>lgMid(D.me.v,view.rows[s.f].s.v,.52)); // kamera patrzy między dom a stację – widać cały łuk
  film={p,t:0,sunT:Date.now()/1000,sun:null,near:[],past:[],born:new Map(),k:-1,old:[],rec,was,aim,v:[0,0],
    up(dpr){const t=film.t,R=view.rows,x=lgAt(p,t),end=t>=p.play,a=[];
      if(x.k!==film.k||film.end!==end){film.k=x.k;film.end=end;film.old=[];film.past=[];const q=new Set(),n=end?R.length:p.steps[Math.max(0,x.k-1)].a; // wcześniejsze łączności: przygaszone łuki, na końcu pełne
        for(let i=n-1;i>=0&&q.size<S.max;i-=Math.max(1,Math.floor(n/S.max/3)))if(!q.has(R[i].s)){q.add(R[i].s);film.past.push(R[i].s);film.old.push(...D.me.v,...R[i].s.v,int(col(R[i])),R[i].s.ph,end?1:.4,0)}}
      const near=[];if(!end)for(let k=Math.max(0,x.k-1);k<=x.k;k++){const s=p.steps[k],d=Math.max(1,Math.ceil((s.b-s.a)/50));for(let i=s.a;i<(k===x.k?x.n:s.b);i++){if((i-s.a)%d&&i!==s.f)continue;
        const r=R[i],age=t-lgBorn(p,k,i);if(age<=0)continue;a.push(...D.me.v,...r.s.v,int(col(r)),r.s.ph,Math.max(.4,1.3-age/p.sl*.5),Math.max(.01,Math.min(1,age/.7)));film.born.set(r.s,lgBorn(p,k,i));near.unshift(r.s)}}
      const old=end?view.st.map(s=>s.p):film.past;film.near=[...new Set([...near,...old.filter(V.lit),...old])]; // świeże znaki mają pierwszeństwo, starsze zostają, gdy jest miejsce
      V.G.arcs.set(S.o.arc?[...film.old,...a]:[]);
      if(film.dpr!==dpr){film.dpr=dpr;const z=p.pts.length>3000?8:p.pts.length>600?10:13;V.G.dots.set([...home(dpr),...p.pts.flatMap(r=>dot(r,z*dpr))])} // kropki w kolejności pojawiania się: wystarczy rysować ich coraz więcej
      V.G.dots.n=1+(end?p.pts.length:x.n&&p.np[x.n-1])}};
  light(0);V.upload();V.unlit();V.fast=true;document.body.classList.add("hist");$("stop").hidden=false}
// Ziemia oświetlona jak w czasie łączności, która właśnie się pojawia (życzenie Tomka); Słońce dojeżdża na miejsce razem ze znakiem
function light(t){const p=film.p,R=view.rows,x=lgAt(p,t),T=k=>k<0?film.sunT:R[p.steps[k].f].t,K=p.steps.length;
  film.sun=t>=p.play?lgSun(T(K-1),R[R.length-1].t,ease((t-p.play)/1.2)):lgSun(T(x.k-1),T(x.k),ease(x.u/lgFrac(p.steps[x.k],p.steps[x.k].f)))}
// znak wskakuje na kulę w chwili swojej łączności: rośnie z lekkim „podskokiem”
const pop=p=>{const b=film&&film.born.get(p);if(b==null)return 1;const a=film.t-b;return a<.25?1.5*ease(a/.25):1+.5*Math.exp(-(a-.25)*5)};
// kamera płynie do kolejnych miejsc bez zatrzymań i szarpnięć (jak na sprężynie), na końcu wraca nad dom i pokazuje całość
function step(dt){if(!film)return;const f=film,c=V.cam,p=f.p;f.t+=dt;if(f.t>=p.total){if(!f.rec)finish();return}
  const end=f.t>=p.play,x=lgAt(p,f.t),to=end?[gClamp(D.me.la-14,-50,50),D.me.lo-12+(f.t-p.play)*5]:f.aim[x.k],w=end?1.9:Math.min(5,5.5/p.sl),go=[gClamp(to[0],-65,65)-c.la,gMod(to[1]-c.lo+180,360)-180];
  for(let i=0;i<2;i++)f.v[i]+=(go[i]*w*w-2*w*f.v[i])*dt;c.la=c.tla=gClamp(c.la+f.v[0]*dt,-85,85);c.lo=c.tlo=c.lo+f.v[1]*dt;
  const td=end?5.3:4.5;c.d=c.td=c.d+(td-c.d)*(1-Math.exp(-dt*1.3));light(Math.min(f.t,p.total));V.upload()}
function finish(){const f=film;if(!f)return;film=null;V.fast=V.still=false;document.body.classList.remove("hist","film");$("stop").hidden=true;V.cam.td=f.was.td;V.go(f.was.la,f.was.lo);if(f.rec)V.film(null);refresh()}
// napisy na obrazie: znak i liczniki, data i godzina UTC łączności, podpis programu (życzenie Tomka)
function over(c,W,H){if(!film)return;const p=film.p,R=view.rows,end=film.t>=p.play,x=lgAt(p,film.t),n=end?R.length:x.n,fi=p.steps[x.k].f,f=R[fi],seen=!end&&n>fi,r=seen?f:R[Math.max(0,n-1)],u=Math.max(.55,Math.min(W,H)/1080),m=44*u; // zegar staje na łączności z podpisu – wtedy światło jest dokładnie z tej chwili
  for(const [q,b] of film.born){const a=(film.t-b)/.9;if(a<0||a>1||end)continue;const o=V.spot(q);if(!o)continue;c.beginPath();c.arc(...o,(6+44*ease(a))*u,0,7);c.lineWidth=3*u*(1-a)+.5;c.strokeStyle=`rgba(255,215,106,${(1-a)*.9})`;c.stroke()} // krąg rozchodzi się od nowej stacji
  const put=(s,X,Y,z,w,k)=>{c.font=`${w} ${z*u}px "Segoe UI",system-ui,"DejaVu Sans",sans-serif`;c.lineWidth=6*u;c.strokeStyle="#02060ab0";c.strokeText(s,X,Y);c.fillStyle=k;c.fillText(s,X,Y)};
  c.direction="ltr";c.lineJoin="round";c.textAlign="left";put(D.me.c,m,m+44*u,58,700,"#fff");put(tx("klQC",{n,c:n&&p.nd[n-1]}),m,m+88*u,30,400,"#d5e2ec");
  if(seen)put([f.s.c,f.s.n,bandName(f.b),f.md].filter(Boolean).join(" · "),m,H-m,30,600,"#fff");
  put(utc(r.t)+" UTC",m,H-m-46*u,46,700,"#ffc94d");c.textAlign="right";put("sTRXdr powered SQ9TN",W-m,H-m,28,600,"#ffc94d");c.textAlign="left";
}
// film: to samo odtwarzanie, ale klatka po klatce co 1/60 s do pliku MP4 (vidfile.js); podgląd widać w oknie
async function record(){if(film||!D.me)return;$("rec").disabled=true;const sm=S.size==="m",sec=lgPlan(view.rows,S.dur).total,[w,h]=(FMT[S.fmt]||FMT.w).map(x=>sm?vidSmall(x,sec):x),fps=sm?30:60,out=await vidFile(w,h,fps,sm?24e6:Infinity,Math.ceil(sec*fps)).catch(()=>null);$("rec").disabled=false;if(!out){say(tx("klNoRec"),8000);return}
  const cv=document.createElement("canvas"),x=cv.getContext("2d",{alpha:false});cv.width=w;cv.height=h;play(out);const f=film;if(!f){out.stop();return}
  V.still=true;say("⚠ "+tx("klRecW"),15000);document.body.classList.add("film");V.film([w,h]);const n=Math.ceil(f.p.total*fps),stop=$("stop");
  try{for(let i=0;i<n;i++){V.tick(1/fps);x.drawImage($("gl"),0,0,w,h);x.drawImage($("lab"),0,0,w,h);await out.add(cv);if(film!==f){out.stop();return}stop.textContent=tx("klStop")+" · "+Math.round((i+1)/n*100)+"%"}
    const b=await out.end(),a=document.createElement("a"),nm=`sTRXdr-log-${new Date().toISOString().slice(0,10)}.mp4`;finish();a.href=URL.createObjectURL(b);a.download=nm;a.click();setTimeout(()=>URL.revokeObjectURL(a.href),60000);say(tx("klSaved",{f:nm}),8000)}
  catch(e){out.stop();finish();say(tx("klRecErr",{e:e&&e.message||e}),8000)}finally{stop.textContent=tx("klStop")}}
$("play").onclick=()=>play(null);$("rec").onclick=record;$("stop").onclick=finish;addEventListener("keydown",e=>{if(e.key==="Escape")finish()});

// ---------- okno ----------
const V=globeView({w:"log",title:tx("klTitle"),S,on,q:()=>D.me,sel:()=>sel,pick,list,pop,upload,refresh,step,scene,over,load,time:()=>film?view.rows[film.p.steps[Math.max(0,film.k)].f].t*1000:Date.now(),
  toggles:[["lab","glLab"],["arc","klArc"],["spin","glSpin"],["moon","glMoonO"],["sun","glSunO"],["lights","glLights"],["brd","glBrd"],["grey","glGrey"],["grid","glGrid"]],
  panel:(sl,rg)=>`<details open><summary>${esc(tx("klShow"))}</summary>${sl("per","klPer",[])}<div id="rng" title="${esc(tx("klRngT"))}" hidden>${["from","to"].map(k=>`<label>${esc(tx(k==="to"?"klTo":"klFrom"))}<input data-t="${k}" maxlength="16" spellcheck="false" placeholder="2026-12-30 18:30"></label>`).join("")}</div>${sl("mode","glMode",[["all",tx("glAll")],["0","CW"],["1",tx("glPh")],["2",tx("glDg")]])}${sl("max","glMax",[100,300,600,1500].map(n=>[n,n]))}${sl("col","glCol",[["band",tx("glCB")],["mode",tx("glCM")]])}<div class="half">${rg("hg","glHg",0,1)}${rg("wd","glWd",1.4,6)}</div></details>`+
    `<details open><summary>${esc(tx("klHist"))}</summary>${sl("dur","klDur",[[0,tx("klAuto")],...[15,30,60,120].map(n=>[n,n+" s"])])}${sl("fmt","klFmt",[["w",tx("klFW")],["s",tx("klFS")],["t",tx("klFT")]])}${sl("size","klSz",[["n",tx("klSzN")],["m",tx("klSzM")]])}<p class="note">⚠ ${esc(tx("klRecW"))}</p></details>`});
$("play").textContent=tx("klPlay");$("rec").textContent=tx("klRec");$("rec").title=tx("klRecT");$("stop").textContent=tx("klStop");
V.start().catch(e=>say(String(e.message||e)));
}
