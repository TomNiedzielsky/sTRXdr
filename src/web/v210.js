// SPDX-License-Identifier: GPL-3.0-only
// 2.1.0: format godziny 24 h / AM-PM, log jako pełny loger (szukaj/filtr, edycja, import ADIF/Cabrillo
// z listą duplikatów, kopia zapasowa), okno mapy DX.
Object.assign(T.pl,{timeFmtL:"Format godziny",testersL:"Testerzy:",testerPiotr:"Piotr (Częstochowa)",testersThx:"dziękuję!",mapClose:"Zamknij mapę",
 logImp:"Import",logImpT:"Dopisz do logu QSO z pliku ADIF albo Cabrillo (duplikaty do wyboru)",logBk:"Kopia",logBkT:"Kopia zapasowa logu teraz (folder danych, sTRXdr-log-kopie). Program robi też kopie automatycznie.",
 logFindPh:"Szukaj…",logFindT:"Szukaj w logu: znak, komentarz, imię, QTH, kraj, lokator",lgNoteL:"Komentarz",qeT:"Edycja QSO",qeDate:"Data i czas UTC",qeTimeBad:"Wpisz godzinę UTC od 00:00 do 23:59, np. 18:30.",qeEx:"Nr S / R",qeDel:"Usuń QSO",cancel:"Anuluj",
 qeSaveT:"Zapisać zmiany?",qeSaveD:"Zmienić QSO z {c}?",liT:"Import logu",liAll:"zaznacz wszystkie",liNone:"odznacz wszystkie",liGo:"Importuj",
 liSum:"Plik {f}: {n} QSO. Nowe: {a} (zostaną dodane). Duplikaty: {d} – zaznacz te, które mimo to dodać.",liNoDup:"Brak duplikatów.",liDone:"Zaimportowano nowych QSO:",liFill:"Numer kraju dostało łączności: {n}.",liNone:"Bez numeru kraju: {n}.",liErr:"Import nieudany:",liEmpty:"W pliku nie ma QSO.",
 log_backup:"Kopia logu:",allBands:"wszystkie pasma",allModes:"wszystkie emisje",dxMapB:"Mapa",mapCap:"cień = noc, półcień = zmierzch",mapNoMe:"ustaw lokator w Ustawieniach",dxMapT:"Okno mapy świata (zawsze na wierzchu): linia dnia i nocy, klik na stację w DX/logu zaznacza ją z linią i odległością"});
Object.assign(T.en,{timeFmtL:"Time format",testersL:"Testers:",testerPiotr:"Piotr (Czestochowa)",testersThx:"thank you!",mapClose:"Close map",
 logImp:"Import",logImpT:"Append QSOs from an ADIF or Cabrillo file (you pick duplicates)",logBk:"Backup",logBkT:"Back up the log now (data folder, sTRXdr-log-kopie). The program also makes backups automatically.",
 logFindPh:"Search…",logFindT:"Search the log: call, comment, name, QTH, country, locator",lgNoteL:"Comment",qeT:"Edit QSO",qeDate:"Date and time UTC",qeTimeBad:"Enter the UTC time from 00:00 to 23:59, e.g. 18:30.",qeEx:"Exch S / R",qeDel:"Delete QSO",cancel:"Cancel",
 qeSaveT:"Save changes?",qeSaveD:"Change the QSO with {c}?",liT:"Log import",liAll:"select all",liNone:"select none",liGo:"Import",
 liSum:"File {f}: {n} QSOs. New: {a} (will be added). Duplicates: {d} – tick the ones to add anyway.",liNoDup:"No duplicates.",liDone:"New QSOs imported:",liFill:"QSOs given a DXCC number: {n}.",liNone:"Without a DXCC number: {n}.",liErr:"Import failed:",liEmpty:"No QSOs in the file.",
 log_backup:"Log backup:",allBands:"all bands",allModes:"all modes",dxMapB:"Map",mapCap:"shade = night, half-shade = twilight",mapNoMe:"set your locator in Settings",dxMapT:"World map window (always on top): day/night line; clicking a station in DX/log marks it with a line and distance"});
applyLang();

// ---------- format godziny ----------
if(P.timeFmt!=="12"&&P.timeFmt!=="24")P.timeFmt="24";
function timeFmtApply(){document.body.classList.toggle("t12",P.timeFmt==="12");if(typeof renderLog==="function")renderLog();if(typeof renderDX==="function")renderDX()}
seg("timeFmtSeg","timeFmt",timeFmtApply);timeFmtApply();

// ---------- log: szukaj / filtr ----------
let lfOpts="";
function logFillSel(list){const bands=[...new Set(list.map(q=>q.band).filter(Boolean))].sort((a,b)=>parseFloat(b)-parseFloat(a)),modes=[...new Set(list.map(q=>q.mode).filter(Boolean))].sort();
  const key=bands.join()+"|"+modes.join()+"|"+P.lang;if(key===lfOpts)return;lfOpts=key;
  for(const [id,arr,all] of [["logFBand",bands,"allBands"],["logFMode",modes,"allModes"]]){const s=$(id),v=s.value;s.innerHTML="";
    const o0=document.createElement("option");o0.value="";o0.textContent=lx(all);s.appendChild(o0);
    for(const x of arr){const o=document.createElement("option");o.value=x;o.textContent=x;s.appendChild(o)}s.value=arr.includes(v)?v:""}}
window.logFilter=list=>{logFillSel(list);const f=($("logFind").value||"").trim().toUpperCase(),b=$("logFBand").value,m=$("logFMode").value;
  if(!f&&!b&&!m)return list;
  return list.filter(q=>(!b||q.band===b)&&(!m||q.mode===m)&&(!f||[q.call,q.note,q.name,q.qth,q.country,q.grid,q.contest].some(v=>(v||"").toUpperCase().includes(f))))};
$("logFind").addEventListener("input",()=>renderLog());$("logFBand").onchange=()=>renderLog();$("logFMode").onchange=()=>renderLog();
langHooks.push(()=>{lfOpts="";renderLog()});

// ---------- log: edycja ----------
// qeHM: godzina wpisana ręcznie (24 h, UTC) → „HH:MM”, "" = zła. Pole type=time w Windows po amerykańsku pokazywało AM/PM (Jeff 31.12)
function qeHM(s){const m=/^(\d{1,2})[:. ]?(\d{2})$/.exec(String(s).trim());return m&&+m[1]<24&&+m[2]<60?m[1].padStart(2,"0")+":"+m[2]:""}
let qeQ=null;const q2=n=>String(n).padStart(2,"0");
function qeOpen(q){qeQ=q;const d=new Date(q.t);
  $("qeCall").value=q.call||"";$("qeDate").value=`${d.getUTCFullYear()}-${q2(d.getUTCMonth()+1)}-${q2(d.getUTCDate())}`;$("qeTime").value=`${q2(d.getUTCHours())}:${q2(d.getUTCMinutes())}`;
  $("qeFreq").value=q.f?(q.f/1e6).toFixed(6).replace(/0+$/,"").replace(/\.$/,""):"";$("qeMode").value=q.mode||"";$("qeRs").value=q.rsts||"";$("qeRr").value=q.rstr||"";
  $("qeEs").value=q.exs||"";$("qeEr").value=q.exr||"";$("qeName").value=q.name||"";$("qeQth").value=q.qth||"";$("qeGrid").value=q.grid||"";$("qeNote").value=q.note||"";
  $("qsoEdit").classList.add("on");$("qeNote").focus()}
function qeClose(){$("qsoEdit").classList.remove("on");qeQ=null}
$("logList").addEventListener("click",e=>{const b=e.target.closest(".ledit");if(!b)return;const q=logList.find(x=>x.id===Number(b.dataset.id));if(q)qeOpen(q)});
$("qeX").onclick=qeClose;$("qeCancel").onclick=qeClose;
$("qeSave").onclick=async()=>{if(!qeQ)return;const q=Object.assign({},qeQ);
  const hm=qeHM($("qeTime").value);if(!hm){showToast(lx("qeTimeBad"),true);$("qeTime").focus();return}
  const t=Date.parse($("qeDate").value+"T"+hm+":00Z");if(!isNaN(t))q.t=t;
  const f=parseFloat(($("qeFreq").value||"").replace(",","."));if(f>0)q.f=Math.round(f*1e6);
  Object.assign(q,{call:$("qeCall").value.trim().toUpperCase(),mode:$("qeMode").value.trim().toUpperCase(),rsts:$("qeRs").value.trim(),rstr:$("qeRr").value.trim(),exs:$("qeEs").value.trim(),exr:$("qeEr").value.trim(),
    name:$("qeName").value.trim(),qth:$("qeQth").value.trim(),grid:$("qeGrid").value.trim().toUpperCase(),note:$("qeNote").value.trim()});
  if(q.f!==qeQ.f)q.band="";
  if(!await confirmBox(lx("qeSaveT"),lx("qeSaveD").replace("{c}",qeQ.call)))return;
  send({cmd:"logEdit",qso:q});qeClose();setTimeout(loadLog,300)};
$("qeDel").onclick=async()=>{if(!qeQ)return;const q=qeQ;if(await confirmBox(lx("logDelT"),lx("logDelD").replace("{c}",q.call))){send({cmd:"logDel",id:q.id});qeClose()}};

// ---------- log: kopia, import ----------
$("logBkBtn").onclick=()=>send({cmd:"logBackup"});
let liItems=[];
$("logImpBtn").onclick=()=>{$("logImpFile").value="";$("logImpFile").click()};
$("logImpFile").onchange=async e=>{const file=e.target.files&&e.target.files[0];if(!file)return;
  liOpen("/api/logimport",await file.text(),file.name)};
// liOpen: okno importu z pliku albo prosto z QRZ (lognew.js)
async function liOpen(url,body,name){
  try{const r=await fetch(url,{method:"POST",body});const txt=await r.text();if(!r.ok)throw new Error(txt.trim());
    const j=JSON.parse(txt);liItems=j.items||[];$("liQrz").checked=!!j.qrz;if(!liItems.length){showToast(lx("liEmpty"),true);return}
    const dups=liItems.filter(x=>x.dup).length;
    $("liSum").textContent=lx("liSum").replace("{f}",name+" ("+j.format+")").replace("{n}",liItems.length).replace("{a}",liItems.length-dups).replace("{d}",dups);
    $("liList").innerHTML=dups?liItems.map((x,i)=>x.dup?`<label><input type="checkbox" data-n="${i}"><span>${new Date(x.qso.t).toISOString().slice(0,10)} ${fmtHM(x.qso.t)}</span><b>${esc(x.qso.call)}</b><span>${esc(x.qso.band||"")}</span><span>${esc(x.qso.mode||"")}</span><span class="why">${esc(x.why||"")}</span></label>`:"").join(""):`<p>${esc(lx("liNoDup"))}</p>`;
    $("liAll").style.display=$("liNone").style.display=dups?"":"none";$("logImp").classList.add("on")}
  catch(err){showToast(lx("liErr")+" "+err.message,true)}}
$("liAll").onclick=()=>$("liList").querySelectorAll("input").forEach(c=>c.checked=true);
$("liNone").onclick=()=>$("liList").querySelectorAll("input").forEach(c=>c.checked=false);
const liClose=()=>{$("logImp").classList.remove("on");liItems=[]};$("liX").onclick=liClose;$("liCancel").onclick=liClose;
$("liGo").onclick=async()=>{const pick=new Set([...$("liList").querySelectorAll("input:checked")].map(c=>+c.getAttribute("data-n")));
  const sel=liItems.filter((x,i)=>!x.dup||pick.has(i)).map(x=>x.qso),all=liItems.map(x=>x.qso),mark=$("liQrz").checked?"":"?mark=0";liClose();if(!sel.length&&!all.length)return;
  let fill="";const hdr={"Content-Type":"application/json"},onQrz=async()=>{if(!all.length)return;const r=await fetch("/api/logimport/qrz"+mark,{method:"POST",headers:hdr,body:JSON.stringify(all)});const t=await r.text();if(!r.ok)throw new Error(t.trim());const j=JSON.parse(t); // lognew.go
    fill=(j.dxcc?" "+lx("liFill").replace("{n}",j.dxcc):"")+(j.none?" "+lx("liNone").replace("{n}",j.none):"")};
  try{if(!sel.length){await onQrz();showToast(lx("liDone")+" 0."+fill);loadLog();return}
    const r=await fetch("/api/logimport/commit",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(sel)});const txt=await r.text();if(!r.ok)throw new Error(txt.trim());
    const j=JSON.parse(txt);await onQrz();showToast(lx("liDone")+" "+j.added+"."+fill);loadLog()}catch(err){showToast(lx("liErr")+" "+err.message,true)}};

// ---------- okno mapy DX (zawsze na wierzchu: Document Picture-in-Picture; zapasowo zwykłe okienko) ----------
// Mapa lądów: Natural Earth (domena publiczna), jak w Super Cluster; linia dnia/nocy liczona z czasu UTC.
const DXM={win:null,cv:null,cap:null,land:null,me:null,dx:null,km:null,timer:0,many:null}; // 2.2.0: many = funkcja zwracająca stacje FT8 (tryb mapy FT8)
// 2.2.0: kadr mapy – cały świat albo (tryb FT8) wycinek obejmujący QTH i odbierane stacje, proporcje 2:1 jak płótno
function dmView(){const W0={l0:-180,l1:180,a0:-90,a1:90};if(!DXM.many)return W0;
  const pts=DXM.many().map(s=>grid2ll(s.grid)).filter(Boolean).map(([lat,lon])=>({lat,lon}));if(DXM.me)pts.push(DXM.me);if(!pts.length)return W0;
  let l0=Math.min(...pts.map(p=>p.lon))-8,l1=Math.max(...pts.map(p=>p.lon))+8,a0=Math.min(...pts.map(p=>p.lat))-5,a1=Math.max(...pts.map(p=>p.lat))+5;
  let w=Math.max(40,l1-l0,2*(a1-a0)),cx=(l0+l1)/2,cy=(a0+a1)/2;w=Math.min(360,w);const h=w/2;
  cx=Math.max(-180+w/2,Math.min(180-w/2,cx));cy=Math.max(-90+h/2,Math.min(90-h/2,cy));return {l0:cx-w/2,l1:cx+w/2,a0:cy-h/2,a1:cy+h/2}}
function dmSubsolar(date){const r=Math.PI/180,d=(+date)/864e5+2440587.5-2451545.0;
  const g=(357.529+0.98560028*d)*r,q=280.459+0.98564736*d,L=(q+1.915*Math.sin(g)+0.020*Math.sin(2*g))*r,e=(23.439-0.00000036*d)*r;
  const dec=Math.asin(Math.sin(e)*Math.sin(L)),ra=Math.atan2(Math.cos(e)*Math.sin(L),Math.cos(L));
  const gmst=((18.697374558+24.06570982441908*d)%24+24)%24;let lon=(ra/r-gmst*15)%360;if(lon>180)lon-=360;if(lon<-180)lon+=360;return {lat:dec/r,lon}}
function dmElev(lat,lon,ss){const r=Math.PI/180;return Math.asin(Math.max(-1,Math.min(1,Math.sin(lat*r)*Math.sin(ss.lat*r)+Math.cos(lat*r)*Math.cos(ss.lat*r)*Math.cos((lon-ss.lon)*r))))/r}
// punkty koła wielkiego (interpolacja sferyczna)
function dmGC(a,b,n){const r=Math.PI/180,v=p=>[Math.cos(p.lat*r)*Math.cos(p.lon*r),Math.cos(p.lat*r)*Math.sin(p.lon*r),Math.sin(p.lat*r)];
  const A=v(a),B=v(b),w=Math.acos(Math.max(-1,Math.min(1,A[0]*B[0]+A[1]*B[1]+A[2]*B[2])));if(w<1e-6)return [a,b];const out=[];
  for(let i=0;i<=n;i++){const t=i/n,s1=Math.sin((1-t)*w)/Math.sin(w),s2=Math.sin(t*w)/Math.sin(w),x=s1*A[0]+s2*B[0],y=s1*A[1]+s2*B[1],z=s1*A[2]+s2*B[2];
    out.push({lat:Math.atan2(z,Math.hypot(x,y))/r,lon:Math.atan2(y,x)/r})}return out}
function dmDraw(){const cv=DXM.cv;if(!cv||!DXM.land)return;const W=cv.width,H=cv.height,c=cv.getContext("2d",{willReadFrequently:true});
  const now=new Date(),ss=dmSubsolar(now),v=dmView(),X=lon=>(lon-v.l0)/(v.l1-v.l0)*W,Y=lat=>(v.a1-lat)/(v.a1-v.a0)*H;
  c.fillStyle="#0b2340";c.fillRect(0,0,W,H);c.fillStyle="#3d6b4f";
  for(const r of DXM.land){c.beginPath();for(let i=0;i<r.length;i+=2){const x=X(r[i]),y=Y(r[i+1]);i?c.lineTo(x,y):c.moveTo(x,y)}c.closePath();c.fill()}
  const img=c.getImageData(0,0,W,H),d=img.data;
  for(let y=0;y<H;y++){const lat=v.a1-(y+.5)/H*(v.a1-v.a0);for(let x=0;x<W;x++){const e=dmElev(lat,v.l0+(x+.5)/W*(v.l1-v.l0),ss);const a=e>0?0:e<-12?0.62:0.62*(-e/12);
    if(a>0){const i=(y*W+x)*4;d[i]*=1-a;d[i+1]*=1-a;d[i+2]=d[i+2]*(1-a)+10*a}}}
  c.putImageData(img,0,0);
  c.fillStyle="#ffd33d";c.beginPath();c.arc(X(ss.lon),Y(ss.lat),5,0,7);c.fill();
  const dot=(p,col)=>{const x=X(p.lon),y=Y(p.lat);c.strokeStyle="#fff";c.lineWidth=2;c.beginPath();c.arc(x,y,5,0,7);c.stroke();c.fillStyle=col;c.beginPath();c.arc(x,y,3.5,0,7);c.fill()};
  const label=(p,t)=>{const x=X(p.lon),y=Y(p.lat);c.font="bold 13px Arial,sans-serif";c.lineWidth=3;c.strokeStyle="#000";const tx=Math.min(W-c.measureText(t).width-4,x+8);c.strokeText(t,tx,y-7);c.fillStyle="#fff";c.fillText(t,tx,y-7)};
  if(DXM.many){const st=DXM.many(),boxes=[];c.font="bold 12px Arial,sans-serif";
    const P2=st.map(s=>{const g=grid2ll(s.grid);return g&&{s,lat:g[0],lon:g[1]}}).filter(Boolean);
    if(DXM.me){c.strokeStyle="rgba(255,179,71,.45)";c.lineWidth=1;for(const p of P2){c.beginPath();let px=null;
      for(const q of dmGC(DXM.me,p,40)){const x=X(q.lon),y=Y(q.lat);if(px===null||Math.abs(x-px)>W/2)c.moveTo(x,y);else c.lineTo(x,y);px=x}c.stroke()}}
    for(const p of P2)dot(p,p.s.snr>=-5?"#3fb950":p.s.snr>=-15?"#ffd33d":"#38e8ff");
    if(DXM.me){const x=X(DXM.me.lon),y=Y(DXM.me.lat);dot(DXM.me,"#f85149");label(DXM.me,DXM.me.call||"");c.font="bold 12px Arial,sans-serif";boxes.push([x-6,y-20,c.measureText(DXM.me.call||"").width+16,26])}
    for(const p of P2){const x=X(p.lon),y=Y(p.lat),t=p.s.call,w=c.measureText(t).width; // podpisy bez nakładania (do 4 pozycji)
      for(const [dx,dy] of [[7,-6],[7,12],[-w-7,-6],[-w-7,12]]){const b=[x+dx,y+dy-11,w,13];if(boxes.some(o=>b[0]<o[0]+o[2]&&o[0]<b[0]+b[2]&&b[1]<o[1]+o[3]&&o[1]<b[1]+b[3]))continue;
        boxes.push(b);c.lineWidth=3;c.strokeStyle="#000";c.strokeText(t,b[0],y+dy);c.fillStyle="#fff";c.fillText(t,b[0],y+dy);break}}
    if(DXM.cap)DXM.cap.textContent="FT8 · "+P2.length+" · "+fmtHM(now)+" UTC"+(DXM.me?"":" · "+lx("mapNoMe"));return}
  if(DXM.me&&DXM.dx){c.strokeStyle="#ffb347";c.lineWidth=2;c.beginPath();let px=null;
    for(const p of dmGC(DXM.me,DXM.dx,180)){const x=X(p.lon),y=Y(p.lat);if(px===null||Math.abs(x-px)>W/2)c.moveTo(x,y);else c.lineTo(x,y);px=x}c.stroke()}
  if(DXM.me){dot(DXM.me,"#f85149");label(DXM.me,DXM.me.call||"")}
  if(DXM.dx){dot(DXM.dx,"#38e8ff");label(DXM.dx,DXM.dx.call||"")}
  let t=fmtHM(now)+" UTC · "+lx("mapCap");
  if(DXM.dx)t=`${DXM.dx.call} · ${DXM.dx.src==="grid"?DXM.dx.grid:(DXM.dx.country||"")}`+(DXM.km!=null?` · ${DXM.km} km`:"")+(DXM.me?"":" · "+lx("mapNoMe"))+" · "+fmtHM(now)+" UTC";
  if(DXM.cap)DXM.cap.textContent=t}
async function dmLocate(call,grid){try{const r=await fetch("/api/locate?call="+encodeURIComponent(call||"")+"&grid="+encodeURIComponent(grid||""),{cache:"no-store"});const j=await r.json();
  DXM.me=j.me||null;if(call){DXM.dx=j.dx||null;DXM.km=j.km!=null?j.km:null}dmDraw()}catch(e){}}
function dmBuild(win){const doc=win.document;doc.title="sTRXdr – DX";
  const st=doc.createElement("style");st.textContent="html,body{margin:0;background:#07080a;color:#ddd;font:12px Arial,sans-serif;overflow:hidden}canvas{width:100vw;height:calc(100vh - 18px);display:block;object-fit:contain}#cap{height:18px;line-height:18px;padding:0 6px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}#x{position:fixed;top:4px;right:4px;width:26px;height:26px;border:1px solid #888;border-radius:6px;background:rgba(0,0,0,.65);color:#fff;font:bold 15px Arial,sans-serif;cursor:pointer;z-index:2}#x:hover{background:#c0392b}";
  doc.head.appendChild(st);doc.body.innerHTML="";const cv=doc.createElement("canvas");cv.width=720;cv.height=360;const cap=doc.createElement("div");cap.id="cap";doc.body.append(cv,cap); // 2.2.0: bez drugiego ✕ – okno zamyka się przyciskiem systemowym
  DXM.win=win;DXM.cv=cv;DXM.cap=cap;win.addEventListener("pagehide",()=>{DXM.win=DXM.cv=DXM.cap=DXM.many=null;clearInterval(DXM.timer)});
  clearInterval(DXM.timer);DXM.timer=setInterval(dmDraw,60000)}
async function dmOpen(){if(DXM.win&&!DXM.win.closed){try{DXM.win.focus()}catch(e){}return}
  if(!DXM.land){try{DXM.land=await (await fetch("land.json")).json()}catch(e){DXM.land=[]}}
  let win=null;
  try{if(window.documentPictureInPicture)win=await documentPictureInPicture.requestWindow({width:560,height:300})}catch(e){win=null}
  if(!win){win=window.open("","sTRXdrDxMap","popup,width=560,height=300");if(!win)return;}
  dmBuild(win);dmDraw();dmLocate(DXM.dx?DXM.dx.call:"",DXM.dx?DXM.dx.grid:"")}
// 2.2.0: ten sam program mapy dla DX (jedna stacja) i FT8 (wszystkie odbierane stacje z lokatorem)
function dmShow(many){DXM.many=many;if(DXM.win&&!DXM.win.closed){dmDraw();try{DXM.win.focus()}catch(e){}}else dmOpen()}
$("dxMapBtn").onclick=()=>dmShow(null);
if($("ft8MapBtn"))$("ft8MapBtn").onclick=()=>dmShow(ft8Stations);
window.dxMapRefresh=()=>{if(DXM.many&&DXM.win)dmDraw()};
window.dxMapMark=(call,grid)=>{call=(call||"").trim().toUpperCase();if(!call)return;if(DXM.win&&!DXM.many)dmLocate(call,grid||"");else DXM.dx={call,grid:grid||""}};
{const prev=window.onSpotPicked;window.onSpotPicked=s=>{prev&&prev(s);window.dxMapMark(s.c,s.grid||s.g||"")}}
$("logList").addEventListener("click",e=>{if(e.target.closest("button,a"))return;const r=e.target.closest(".lrow");if(!r)return;const b=r.querySelector(".ledit");const q=b&&logList.find(x=>x.id===Number(b.dataset.id));if(q)window.dxMapMark(q.call,q.grid)});
langHooks.push(dmDraw);
