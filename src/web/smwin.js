// SPDX-License-Identifier: GPL-3.0-only
// S-metr w osobnym oknie (prośba Tomka 21.12): przycisk ⧉ obok S-metra otwiera drugie okno (?mod=smeter) z tą samą tarczą,
// linijką S i wskaźnikami PO/SWR/ALC/COMP – na inny monitor, też na pełny ekran. Wskaźniki w programie zostają (są podwójnie).
// Wszystko leży na „scenie” o stałym układzie (SMW×SMH px), która skaluje się w całości do okna; tarcza rysuje się od razu
// w docelowej rozdzielczości (window.smScale w drawNeedle), więc na dużym ekranie jest ostra. Test: testdata/smwin_test.js.
"use strict";
const SMW=372,SMH=206;
// skala sceny: cała mieści się w oknie w×h z marginesem 3%
function smFit(w,h){return Math.max(.2,Math.min(w/SMW,h/SMH)*.97)}
if(typeof module!=="undefined")module.exports={smFit,SMW,SMH};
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
    let hb=Date.now(),last="";bc.onmessage=e=>{const m=e.data||{};if(m.t==="hb")hb=Date.now();if(m.t==="dock"&&m.mod==="smeter")window.close()};
    setInterval(()=>{if(Date.now()-hb>MOD_LOST_MS){window.close();return} // główne okno zamknięte
      if(document.fullscreenElement)return;const g={x:screenX,y:screenY,w:innerWidth,h:innerHeight},k=JSON.stringify(g);
      if(k!==last){last=k;bc.postMessage({t:"smpos",g})}},500);
  }

  // ---- główne okno ----
  function main(){
    const b=document.createElement("button");b.className="btn sm";b.id="smOutBtn";b.textContent="⧉";b.dataset.ti="smOut";document.querySelector(".smeter2").appendChild(b);
    let win=null,quit=false;window.addEventListener("pagehide",()=>{quit=true});
    const open=g=>{const w=g&&g.w||Math.min(1100,screen.availWidth-80),h=g&&g.h||Math.round(w*SMH/SMW),x=g?g.x:(screen.availLeft||0)+60,y=g?g.y:(screen.availTop||0)+60;
      win=window.open(location.pathname+"?mod=smeter","strx-smeter",`popup,left=${Math.round(x)},top=${Math.round(y)},width=${Math.round(w)},height=${Math.round(h)}`);
      if(!win){showToast(lx("modBlocked"),true);return}
      b.classList.add("on");P.smWin=g||{x,y,w,h};save()};
    const closed=()=>{win=null;b.classList.remove("on");delete P.smWin;save()}; // zamknięte przez użytkownika – po starcie nie wraca
    b.onclick=()=>{b.blur();if(win){win.close();closed()}else open(null)};
    bc.onmessage=e=>{const m=e.data||{};if(m.t==="smpos"&&win){P.smWin=m.g;save()}};
    setInterval(()=>{if(win&&win.closed&&!quit)closed()},500);
    if(P.smWin)setTimeout(()=>open(P.smWin),1700); // okno było otwarte przy zamknięciu programu – wraca na swoje miejsce
  }
});
