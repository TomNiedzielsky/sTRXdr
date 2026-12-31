// SPDX-License-Identifier: GPL-3.0-only
// Odczepiane moduły (3.1.0): widmo (etap 1) i zakładki prawego panelu (etap 2) w osobnych oknach (inny monitor, pełny ekran).
// Okno modułu = ten sam program z ?mod=spec / ?mod=audio…, ale bez audio, mikrofonu i PTT (hello host:false, strażnicy w panel.js).
// Zakładki TX i EMISJE zostają w głównym oknie (mają przyciski nadawania).
// Magnes: okno modułu zatrzymane na 0,6 s nad swoim miejscem w głównym oknie wraca do programu. Zamknięcie okna też.
// Główne okno ↔ okno modułu: BroadcastChannel „strx-mod” (pozycja co 250 ms, puls główne okna co 1 s).
const MODV=(typeof location!=="undefined"&&new URLSearchParams(location.search).get("mod"))||"";
const MOD_SNAP_MS=600,MOD_LOST_MS=3000,MOD_TABS=["dx","pskr","audio","qmb","log"]; // 3.2.0: PSKR też do odczepienia

// Prostokąt elementu na ekranie (px CSS ekranu): r = getBoundingClientRect, w = okno (screenX, outer*, inner*), z = zoom strony.
function modScreenRect(r,w,z){z=z||1;const bx=Math.max(0,(w.outerWidth-w.innerWidth*1)/2),by=Math.max(0,w.outerHeight-w.innerHeight-bx);
  return {x:w.screenX+bx+r.left*z,y:w.screenY+by+r.top*z,w:r.width*z,h:r.height*z}}
// Czy okno modułu a „siedzi” na miejscu t: wspólna część ≥ 60% mniejszego z prostokątów. Zakładka (tab): ≥ 60% samego okna – powiększone
// okno logu zakrywało cały wąski panel przy zwykłym przesuwaniu i magnes je zabierał (zgłoszenie Jeffa 31.12); wraca przez ⤓ albo krzyżyk.
function modOver(a,t,tab){const ix=Math.max(0,Math.min(a.x+a.w,t.x+t.w)-Math.max(a.x,t.x)),iy=Math.max(0,Math.min(a.y+a.h,t.y+t.h)-Math.max(a.y,t.y));
  const m=tab?a.w*a.h:Math.min(a.w*a.h,t.w*t.h);return m>0&&ix*iy>=0.6*m}
// Magnes: krok decyzji. st = {at, key}; p = pozycja z okna modułu (moved: przesunięte od otwarcia; fs: pełny ekran).
// Zwraca "dock" (przypnij), "hot" (podświetl miejsce) albo "" (nic). Przypięcie dopiero po MOD_SNAP_MS bez ruchu.
function modSnapStep(st,p,t,now){
  if(!p||!t||!p.moved||p.fs||p.max||!modOver(p,t,p.mod&&p.mod!=="spec")){st.at=0;st.key="";return ""}
  const key=[p.x,p.y,p.w,p.h].map(Math.round).join(",");
  if(key!==st.key){st.key=key;st.at=now;return "hot"}
  return now-st.at>=MOD_SNAP_MS?"dock":"hot"}

// Rozmiar okna modułu (zgłoszenie Tomka 18.12.2026: „wylatuje na cały ekran, ciężko złapać”): okno ma mieć wielkość
// elementu z programu. g = zamierzony rozmiar treści {w,h}, cur = {ow,oh,iw,ih} okna, av = {w,h} ekranu.
// Zwraca rozmiar zewnętrzny do resizeTo albo null, gdy okno już ma dobry rozmiar.
function modFixSize(g,cur,av){if(!g||!(g.w>0)||!(g.h>0))return null;const W=Math.min(g.w,av.w-40),H=Math.min(g.h,av.h-40);
  if(Math.abs(cur.iw-W)<=40&&Math.abs(cur.ih-H)<=40)return null;return {w:Math.round(W+Math.max(0,cur.ow-cur.iw)),h:Math.round(H+Math.max(0,cur.oh-cur.ih))}}
// Gdzie otworzyć odczepiane okno (prośba Tomka 26.12: „niech się odczepia obok”): r = miejsce elementu na ekranie, w/h = rozmiar okna,
// a = obszar roboczy {x,y,w,h}. Zakładka: tuż obok panelu (z lewej, a gdy brak miejsca – z prawej). Widmo i ciasny ekran: lekko przesunięte, całe na ekranie.
function modBeside(r,w,h,a){const G=32,fitX=x=>Math.max(a.x,Math.min(x,a.x+a.w-w-16)),y=Math.max(a.y,Math.min(r.y,a.y+a.h-h-40));
  if(r.x-w-G>=a.x)return {x:r.x-w-G,y};
  if(r.x+r.w+G+w+16<=a.x+a.w)return {x:r.x+r.w+G,y};
  return {x:fitX(r.x+40),y:Math.max(a.y,Math.min(r.y+40,a.y+a.h-h-40))}}
// Czy użytkownik przesunął okno: st = {p0, moved}, pos = położenie, t = ms od otwarcia okna. Do MOD_SETTLE_MS okno ustawia sam program
// (modPlace) albo Chrome – to nie jest ruch użytkownika (inaczej magnes od razu wciągał okno z powrotem, zgłoszenie Tomka 26.12).
const MOD_SETTLE_MS=1500;
function modMoved(st,pos,t){if(t<MOD_SETTLE_MS||st.p0==null)st.p0=pos;else if(pos!==st.p0)st.moved=true;return !!st.moved}
// Zgoda Chrome na okna na drugim monitorze (pyta raz, tylko po kliknięciu). Bez niej okno otwierane przez program zawsze trafia
// na ekran głównego okna, nawet z zapamiętanym miejscem na drugim.
function modAskScreens(w){if(w.screen.isExtended&&w.getScreenDetails)w.getScreenDetails().catch(()=>{})}
// ---- okno na cały monitor (prośba Tomka 23.12: „program dopasowany do monitora” – nie F11, paski tytułu i zadań zostają) ----
// Chrome nie odtwarza maksymalizacji okien programu, więc pamiętamy ją sami (max:1) i po starcie rozciągamy okno na obszar roboczy.
function modIsMax(w){return w.outerWidth>=w.screen.availWidth-2&&w.outerHeight>=w.screen.availHeight-45} // 45: Linux nie wlicza paska tytułu
// Prostokąt wypełniający monitor: ramka Windows ma z boków i u dołu niewidoczny margines b – wystaje poza ekran jak przy maksymalizacji.
function modFillRect(w){const s=w.screen,b=Math.max(0,Math.round((w.outerWidth-w.innerWidth)/2));
  return {x:(s.availLeft||0)-b,y:s.availTop||0,w:s.availWidth+2*b,h:s.availHeight+b}}
function modFill(w){if(modIsMax(w))return;const r=modFillRect(w);try{w.moveTo(r.x,r.y);w.resizeTo(r.w,r.h)}catch(_){}}
// Wypełnij monitor, na którym leży zapamiętany punkt g=[x,y] (zgłoszenie IS0FVE 25.12: okno otwarte na styku monitorów rozciągało się
// na pierwszym): najpierw małe okno w tym miejscu, a gdy Chrome poda już nowy monitor – na cały. Bez zgody Chrome zostaje na obecnym.
function modFillAt(w,g){const s=w.screen,L=s.availLeft||0,T=s.availTop||0;
  if(!(g.length===4)||g[0]>=L&&g[0]<L+s.availWidth&&g[1]>=T&&g[1]<T+s.availHeight){modFill(w);return}
  try{w.resizeTo(Math.min(g[2],800),Math.min(g[3],450));w.moveTo(g[0],g[1])}catch(_){}
  w.setTimeout(()=>modFill(w),400)}
// Główne okno startuje w zapamiętanym miejscu (P.winAt → --window-position w window.go). Gdy tego monitora już nie ma, Chrome otwiera
// je poza ekranem – wtedy wraca na obecny monitor. Widoczne musi być co najmniej 100 px okna z paskiem tytułu.
function modRescue(w){const s=w.screen,L=s.availLeft||0,T=s.availTop||0,x=w.screenX,y=w.screenY;
  if(x+w.outerWidth>=L+100&&x<=L+s.availWidth-100&&y>=T-40&&y<=T+s.availHeight-40)return false;
  try{w.moveTo(L,T)}catch(_){}return true}
// Miejsce okna do zapamiętania (null = nie teraz: okno schowane albo dopiero się układa). Przy max zostaje rozmiar sprzed niego (o).
function modGeoNow(w,o){if(w.document.hidden||w.performance.now()<2000)return null;const s=w.screen;
  if(modIsMax(w))return Object.assign({},o&&o.w?{w:o.w,h:o.h}:{},{x:(s.availLeft||0)+40,y:(s.availTop||0)+40,max:1});
  return {x:w.screenX,y:w.screenY,w:w.innerWidth,h:w.innerHeight}}
// Główne okno: zapisz w P miejsce (winAt), rozmiar z ramką (winSz, zgłoszenie 161OS222 28.12) i „na cały monitor” (winMax); true = coś się
// zmieniło. Przy oknie na cały monitor winSz zostaje sprzed niego. Czyta to window.go przy następnym starcie.
function modRemember(w,P){const g=modGeoNow(w);if(!g)return false;
  const at=[Math.round(g.x),Math.round(g.y)],sz=g.max?P.winSz:[Math.round(w.outerWidth),Math.round(w.outerHeight)];
  if(!!g.max===!!P.winMax&&String(at)===String(P.winAt)&&String(sz)===String(P.winSz))return false;
  if(g.max)P.winMax=1;else delete P.winMax;
  P.winAt=at;if(sz)P.winSz=sz;return true}
// Okno modułu / S-metra po otwarciu: &max=1 = wypełnij monitor, inaczej miejsce i rozmiar z &g=x,y,w,h (Chrome potrafi otworzyć
// okno zmaksymalizowane albo w rozmiarze okna głównego). Zwraca [x,y,w,h] z adresu albo [].
function modPlace(){const q=new URLSearchParams(location.search),g=(q.get("g")||"").split(",").map(Number);
  setTimeout(()=>{if(q.get("max")==="1"){modFillAt(window,g);return}if(g.length!==4)return;
    const r=modFixSize({w:g[2],h:g[3]},{ow:outerWidth,oh:outerHeight,iw:innerWidth,ih:innerHeight},{w:screen.availWidth,h:screen.availHeight});
    if(r)try{resizeTo(r.w,r.h);moveTo(g[0],g[1])}catch(_){}},300);
  return g.length===4?g:[]}
// Czy zapamiętane okno ma wypełnić monitor (także stary zapis bez „max” o rozmiarze prawie całego ekranu).
function modWantMax(g,av){return !!(g&&(g.max||g.w&&!modSavedOk(g,av)))}
// rozmiar prawie całego ekranu = okno było zmaksymalizowane, nie jest to jego zwykły rozmiar
function modSavedOk(g,av){return !!(g&&g.w&&g.h&&!(g.w>=av.w*0.95&&g.h>=av.h*0.9))}
if(typeof module!=="undefined")module.exports={modBeside,modMoved,modIsMax,modRescue,modFillAt,modFillRect,modGeoNow,modRemember,modWantMax,modAskScreens,modScreenRect,modOver,modSnapStep,MOD_SNAP_MS,MOD_TABS,modFixSize,modSavedOk};
else if(!window.GLOBE){ // GLOBE: globe.html używa tylko funkcji okien powyżej
  if(MODV)document.body.classList.add("modv","modv-"+(MODV==="spec"?"spec":MODV==="smeter"?"sm":"tab"));
  window.addEventListener("DOMContentLoaded",()=>{
    Object.assign(T.pl,{modOut:"Odczep widmo do osobnego okna (kliknij albo wyciągnij poza okno)",modOutTab:"Odczep tę zakładkę do osobnego okna (kliknij albo wyciągnij poza okno)",
      modPh:"Widmo jest w osobnym oknie",modPhHot:"Puść, aby przypiąć",modBack:"Przywróć widmo",modFs:"Pełny ekran (Esc – wyjście)",
      modDock:"Przypnij z powrotem do programu",modTitle:"widmo",modBlocked:"Chrome zablokował nowe okno – zezwól na wyskakujące okna dla sTRXdr"});
    Object.assign(T.en,{modOut:"Detach the spectrum to a separate window (click or drag it out of the window)",modOutTab:"Detach this tab to a separate window (click or drag it out of the window)",
      modPh:"The spectrum is in a separate window",modPhHot:"Release to dock",modBack:"Restore the spectrum",modFs:"Full screen (Esc to exit)",
      modDock:"Dock back into the program",modTitle:"spectrum",modBlocked:"Chrome blocked the new window – allow pop-ups for sTRXdr"});
    const bc=new BroadcastChannel("strx-mod");
    // ustawienia z drugiego okna (ten sam localStorage): bez tego okna nadpisywałyby sobie nawzajem zmiany; zakładka (side) – każde okno swoja
    window.addEventListener("storage",e=>{if(e.key!=="sTRXdr"||!e.newValue)return;const side=P.side;try{Object.assign(P,JSON.parse(e.newValue))}catch(_){return}P.side=side;
      (window.SEGU||[]).forEach(f=>f());$("lo").value=P.lo;$("hi").value=P.hi;$("palSel").value=P.palette;buildLUT();window.applyLayout&&applyLayout();
      if(typeof host==="undefined")return;dspShow(document,P);dspLabels();syncDock(); // AUDIO w obu oknach pokazuje to samo (dspshow.js)
      if(!MODV)host.setDSP(dspParams())}); // AUDIO w osobnym oknie – dźwięk gra w głównym
    if(!MODV&&/^(127\.0\.0\.1|localhost)$/.test(location.hostname)){ // główne okno na tym komputerze: miejsce, rozmiar i „na cały monitor”
      setTimeout(()=>{modRescue(window);if(P.winMax)modFill(window)},300);
      setInterval(()=>{if(modRemember(window,P))save()},1000)}
    if(!MODV)modMain(bc);else if(MODV!=="smeter")modChild(bc); // S-metr: smwin.js
    applyLang();
  });
}
const modBtn=(par,txt,tip)=>{const b=document.createElement("button");b.className="btn sm modbtn";b.textContent=txt;b.dataset.ti=tip;b.title=lx(tip);par.appendChild(b);return b};
const modName=m=>m==="spec"?lx("modTitle"):((document.querySelector('#sideTabs [data-v="'+m+'"]')||{}).textContent||m);

// ---------- okno modułu ----------
function modChild(bc){
  let bar=document.querySelector("main .bar");
  if(MODV!=="spec"){ // zakładka: tylko jej panel, pasek z nazwą u góry
    P.side=MODV;document.querySelectorAll('#side [id^="pane-"]').forEach(p=>p.classList.toggle("on",p.id==="pane-"+MODV));
    bar=document.createElement("div");bar.className="modbar";bar.innerHTML="<b>"+esc(modName(MODV))+'</b><span class="sp"></span>';$("side").prepend(bar);
    if(MODV==="log"&&typeof loadLog==="function")loadLog();
    $("sideTabs").dispatchEvent(new MouseEvent("click")); // odświeżenia zakładki jak po jej wybraniu (QMB, SWEEP…)
    $("aStart").onclick=()=>bc.postMessage({t:"do",id:"aStart",mod:MODV}); // start/stop odbioru – w głównym oknie
  }
  document.title="sTRXdr – "+modName(MODV);
  const fs=modBtn(bar,"⛶","modFs"),dk=modBtn(bar,"⤓","modDock");
  fs.onclick=()=>document.fullscreenElement?document.exitFullscreen():document.documentElement.requestFullscreen().catch(()=>{});
  dk.onclick=()=>window.close();
  const gq=modPlace();
  const mv={},t0=performance.now();let geo=gq.length===4?{w:gq[2],h:gq[3]}:null,last="",lastT=0,mainT=Date.now();
  setInterval(()=>{const now=Date.now(),moved=modMoved(mv,[screenX,screenY].join(","),performance.now()-t0);
    const g=modGeoNow(window,geo);if(g)geo=g;
    const p={t:"pos",g,max:modIsMax(window),mod:MODV,x:screenX,y:screenY,w:outerWidth,h:outerHeight,fs:!!document.fullscreenElement,moved};
    const k=JSON.stringify(p);if(k!==last||now-lastT>500){bc.postMessage(p);last=k;lastT=now}
    if(now-mainT>MOD_LOST_MS)window.close(); // główne okno zamknięte – moduł też
  },250);
  bc.onmessage=e=>{const m=e.data||{};if(m.t==="hb")mainT=Date.now();if(m.t==="am")aMeters=m.m;if(m.t==="dock"&&m.mod===MODV)window.close()};
  window.addEventListener("pagehide",()=>bc.postMessage({t:"bye",mod:MODV}));
}

// ---------- główne okno ----------
function modMain(bc){
  const ph=document.createElement("div");ph.id="modPh";ph.innerHTML='<b data-i="modPh"></b><b class="hidT" data-i="specHidT"></b><button class="btn" data-i="modBack"></button>';
  document.querySelector("main").appendChild(ph);
  const phS=document.createElement("div");phS.id="modPhSide";phS.innerHTML="<b></b>";$("side").appendChild(phS);
  const M={}; // mod → {win, seen, pos, st}
  let quitting=false;window.addEventListener("pagehide",()=>{quitting=true});

  const isOut=m=>!!M[m];
  const tabBtn=m=>document.querySelector('#sideTabs [data-v="'+m+'"]');
  const target=m=>modScreenRect((m==="spec"?ph:$("side")).getBoundingClientRect(),window,1);
  const firstTab=()=>[...document.querySelectorAll("#sideTabs>button")].find(b=>!b.classList.contains("modHid")&&!b.classList.contains("bdHid")&&b.dataset.v);
  // etap 3: P.mods[m] = położenie i rozmiar okna modułu (x, y, w, h treści) – po starcie programu okna wracają na swoje miejsca
  const mark=(m,on)=>{const was=!!(P.mods&&P.mods[m]);if(on!==was){P.mods=Object.assign({},P.mods);if(on)P.mods[m]=P.mods[m]||1;else delete P.mods[m];save()}};
  let geoT=0;const geo=(m,p)=>{const g=p&&!p.fs&&p.g;if(!g||JSON.stringify(g)===JSON.stringify(P.mods&&P.mods[m]))return;
    P.mods=Object.assign({},P.mods,{[m]:g});clearTimeout(geoT);geoT=setTimeout(save,1500)};
  const out=(m,on)=>{
    if(on){M[m]=M[m]||{win:null,seen:Date.now()+5000,pos:null,st:{at:0,key:""}}}else delete M[m];
    if(m==="spec"){document.body.classList.toggle("specOut",on);if(!on)ph.classList.remove("hot")}
    else{const b=tabBtn(m);if(b)b.classList.toggle("modHid",on);
      if(on&&P.side===m){const f=firstTab();if(f)f.click()}
      if(!on&&b)b.click()} // wraca na swoje miejsce i od razu widać zakładkę
    mark(m,on);tabUpd()};
  const dock=m=>{bc.postMessage({t:"dock",mod:m});const s=M[m];try{s&&s.win&&s.win.close()}catch(_){}out(m,false)};
  ph.querySelector("button").onclick=()=>isOut("spec")?dock("spec"):specHideSet(false);
  const open=(m,x,y,gw,gh,max)=>{const r=modScreenRect((m==="spec"?document.querySelector("main"):$("side")).getBoundingClientRect(),window,1);
    const w=Math.round(gw||Math.max(r.w,m==="spec"?0:420)),h=Math.round(gh||r.h+40);if(x==null)({x,y}=modBeside(r,w,h,{x:screen.availLeft||0,y:screen.availTop||0,w:screen.availWidth,h:screen.availHeight}));
    if(!gw)modAskScreens(window); // raz: zgoda Chrome na okna na drugim monitorze
    const win=window.open(location.pathname+"?mod="+m+"&g="+[x,y,w,h].map(Math.round).join(",")+(max?"&max=1":""),"strx-"+m,`popup,left=${Math.round(x)},top=${Math.round(y)},width=${w},height=${h}`);
    if(!win){showToast(lx("modBlocked"),true);return}
    out(m,true);M[m].win=win};
  // przycisk ⧉: klik = odczep obok; przeciągnięcie poza okno = odczep w miejscu puszczenia
  const grab=(b,mod)=>{let drag=false;
    b.addEventListener("click",e=>e.stopPropagation()); // nie przełączaj zakładki (pasek #sideTabs)
    b.addEventListener("pointerdown",e=>{drag=true;b.setPointerCapture(e.pointerId)});
    b.addEventListener("pointerup",e=>{if(!drag)return;drag=false;const m=mod();if(!m)return;
      if(e.clientX<0||e.clientY<0||e.clientX>innerWidth||e.clientY>innerHeight)open(m,e.screenX-200,e.screenY-20);else open(m)})};
  grab(modBtn(document.querySelector("main .bar"),"⧉","modOut"),()=>"spec");
  const tb=modBtn($("sideTabs"),"⧉","modOutTab");tb.classList.add("modTabBtn");
  const tabUpd=()=>{tb.hidden=!MOD_TABS.includes(P.side)||isOut(P.side)};
  $("sideTabs").addEventListener("click",()=>setTimeout(tabUpd));tabUpd();
  grab(tb,()=>MOD_TABS.includes(P.side)?P.side:"");
  bc.onmessage=e=>{const m=e.data||{};const k=m.mod;if(!k||!(k==="spec"||MOD_TABS.includes(k)))return;
    if(m.t==="bye"){setTimeout(()=>{if(!quitting&&isOut(k)&&Date.now()-M[k].seen>700)out(k,false)},800);return}
    if(m.t==="do"&&m.id==="aStart"){$("aStart").click();return}
    if(m.t!=="pos")return;if(!isOut(k))out(k,true);M[k].seen=Date.now();M[k].pos=m;geo(k,m)};
  setInterval(()=>{if(quitting)return;let hotSide="";
    for(const m of Object.keys(M)){const s=M[m];
      if(s.win&&s.win.closed||Date.now()-s.seen>MOD_LOST_MS){out(m,false);continue}
      const r=document.visibilityState==="visible"?modSnapStep(s.st,s.pos,target(m),Date.now()):"";
      if(m==="spec"){ph.classList.toggle("hot",!!r);ph.querySelector("b").textContent=r?lx("modPhHot")+": "+modName(m):lx("modPh")}else if(r)hotSide=m;
      if(r==="dock")dock(m)}
    phS.classList.toggle("hot",!!hotSide);if(hotSide)phS.querySelector("b").textContent=lx("modPhHot")+": "+modName(hotSide);
  },150);
  setInterval(()=>bc.postMessage({t:"hb"}),1000);
  // po starcie: zapamiętane okna modułów (jeśli nie odezwały się same – np. po odświeżeniu głównego okna)
  setTimeout(()=>{for(const [m,g] of Object.entries(P.mods||{})){if(isOut(m)||!(m==="spec"||MOD_TABS.includes(m)))continue;
    const max=modWantMax(g,{w:screen.availWidth,h:screen.availHeight}),ok=modSavedOk(g,{w:screen.availWidth,h:screen.availHeight});
    open(m,g.x,g.y,ok?g.w:0,ok?g.h:0,max)}},1500);
  setInterval(()=>{if(M.audio&&typeof aMeters!=="undefined"&&aMeters)bc.postMessage({t:"am",mod:"audio",m:aMeters})},50); // mierniki i widmo audio
}
