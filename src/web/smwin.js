// SPDX-License-Identifier: GPL-3.0-only
// S-metr w osobnym oknie (prośba Tomka 21.12): przycisk ⧉ obok S-metra otwiera drugie okno (?mod=smeter) z tą samą tarczą,
// linijką S i wskaźnikami PO/SWR/ALC/COMP – na inny monitor, też na pełny ekran. Wskaźniki w programie zostają (są podwójnie).
// Wszystko leży na „scenie” o stałym układzie (SMW×SMH px), która skaluje się w całości do okna; tarcza rysuje się od razu
// w docelowej rozdzielczości (window.smScale w drawNeedle), więc na dużym ekranie jest ostra. Test: testdata/smwin_test.js.
"use strict";
const SMW=372,SMH=206;
// skala sceny: cała mieści się w oknie w×h z marginesem 3%
function smFit(w,h){return Math.max(.2,Math.min(w/SMW,h/SMH)*.97)}
// okno zawsze w proporcjach sceny (prośba Tomka 21.12): po zmianie z pw×ph na w×h zostaje wymiar, który ruszono bardziej; mw×mh = najwięcej na ekranie
function smSnap(w,h,pw,ph,mw,mh){const r=SMW/SMH;if(Math.abs(w-pw)>=Math.abs(h-ph)*r)h=w/r;else w=h*r;
  const k=Math.min(1,mw/w,mh/h);return [Math.round(w*k),Math.round(h*k)]}
if(typeof module!=="undefined")module.exports={smFit,smSnap,SMW,SMH};
else window.addEventListener("DOMContentLoaded",()=>{
  if(MODV&&MODV!=="smeter")return;
  Object.assign(T.pl,{smOut:"S-metr w osobnym oknie (np. na drugi monitor); ponowne kliknięcie zamyka"});
  Object.assign(T.en,{smOut:"S-meter in a separate window (e.g. on a second monitor); click again to close"});
  const bc=new BroadcastChannel("strx-mod");
  window.addEventListener("storage",e=>{if(e.key==="sTRXdr")smDial=null}); // styl tarczy zmieniony w drugim oknie – narysuj od nowa
  if(MODV)child();else main();
  applyLang();

  // ---- okno S-metra ----
  function child(){
    document.title="sTRXdr – "+lx("smStyle");
    const big=document.createElement("div");big.id="smBig";big.innerHTML='<div class="stage"></div>';
    const stage=big.firstChild;stage.append(document.querySelector(".smeter2"),$("meters"));document.body.appendChild(big);
    const fs=document.createElement("button");fs.className="btn";fs.textContent="⛶";fs.dataset.ti="modFs";big.appendChild(fs);
    fs.onclick=()=>document.fullscreenElement?document.exitFullscreen():document.documentElement.requestFullscreen().catch(()=>{});
    const fit=()=>{const k=smFit(innerWidth,innerHeight);window.smScale=k;stage.style.transform=`translate(-50%,-50%) scale(${k})`;smDial=null};
    addEventListener("resize",fit);fit();
    let pw=innerWidth,ph=innerHeight,tm=0,done="";
    const snap=()=>{const w=innerWidth,h=innerHeight,bw=outerWidth-w,bh=outerHeight-h;
      if(document.fullscreenElement||modIsMax(window))return; // pełny ekran / zmaksymalizowane: na środku
      const [a,b]=smSnap(w,h,pw,ph,screen.availWidth-bw,screen.availHeight-bh),k=[w,h,a,b].join();pw=a;ph=b;
      if(Math.abs(a-w)+Math.abs(b-h)>2&&k!==done){done=k;resizeBy(a-w,b-h)}}; // done: system nie pozwolił – nie próbuj w kółko
    addEventListener("resize",()=>{clearTimeout(tm);tm=setTimeout(snap,250)});tm=setTimeout(snap,700);
    modPlace();
    let hb=Date.now(),last="",geo=null;bc.onmessage=e=>{const m=e.data||{};if(m.t==="hb")hb=Date.now();if(m.t==="dock"&&m.mod==="smeter")window.close()};
    setInterval(()=>{if(Date.now()-hb>MOD_LOST_MS){window.close();return} // główne okno zamknięte
      if(document.fullscreenElement)return;const g=modGeoNow(window,geo);if(!g)return;geo=g;const k=JSON.stringify(g);
      if(k!==last){last=k;bc.postMessage({t:"smpos",g})}},500);
  }

  // ---- główne okno ----
  function main(){
    const b=document.createElement("button");b.className="btn sm";b.id="smOutBtn";b.textContent="⧉";b.dataset.ti="smOut";document.querySelector(".smeter2").appendChild(b);
    let win=null,quit=false;window.addEventListener("pagehide",()=>{quit=true});
    const open=g=>{const max=modWantMax(g,{w:screen.availWidth,h:screen.availHeight});if(max)g={x:g.x,y:g.y,max:1};
      const w=g&&g.w||Math.min(1100,screen.availWidth-80),h=g&&g.h||Math.round(w*SMH/SMW),x=g?g.x:(screen.availLeft||0)+60,y=g?g.y:(screen.availTop||0)+60;
      win=window.open(location.pathname+"?mod=smeter&g="+[x,y,w,h].map(Math.round).join(",")+(max?"&max=1":""),"strx-smeter",`popup,left=${Math.round(x)},top=${Math.round(y)},width=${Math.round(w)},height=${Math.round(h)}`);
      if(!win){showToast(lx("modBlocked"),true);return}
      b.classList.add("on");P.smWin=g||{x,y,w,h};save()};
    const closed=()=>{win=null;b.classList.remove("on");if(P.smWin)P.smAt=P.smWin;delete P.smWin;save()}; // zamknięte przez użytkownika – po starcie nie wraca
    // ⧉ otwiera tam, gdzie okno stało ostatnio (zgłoszenie IS0FVE 28.12: Firefox blokuje okno przy starcie, a po kliknięciu miejsce było domyślne)
    b.onclick=()=>{b.blur();if(win){win.close();closed()}else{modAskScreens(window);open(P.smWin||P.smAt||null)}};
    bc.onmessage=e=>{const m=e.data||{};if(m.t==="smpos"&&win){P.smWin=m.g;save()}};
    setInterval(()=>{if(win&&win.closed&&!quit)closed()},500);
    if(P.smWin){setTimeout(()=>open(P.smWin),1700);addEventListener("click",()=>modAskScreens(window),{once:true})} // okno było otwarte przy zamknięciu
    // programu – wraca na swoje miejsce; zgoda na drugi monitor przy pierwszym kliknięciu (bez kliknięcia Chrome nie zapyta)
  }
});
