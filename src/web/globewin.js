// SPDX-License-Identifier: GPL-3.0-only
// Przycisk „Kula DX” w zakładce DX: otwiera okno globe.html, pamięta jego miejsce (P.glWin – otwarte, P.glAt – ostatnie) i widok (P.globe),
// a na prośbę okna przestraja radio tą samą drogą co kliknięcie spotu (spotClick w app.js).
Object.assign(T.pl,{gwB:"🌍 Kula DX",gwT:"Kula ziemska w osobnym oknie: kto kogo słyszy na wybranych pasmach i które pasmo jest teraz najlepsze"});
Object.assign(T.en,{gwB:"🌍 DX globe",gwT:"The globe in a separate window: who hears whom on the selected bands and which band is best right now"});
{const bc=new BroadcastChannel("strx-mod"),b=document.createElement("button");b.className="btn sm";b.id="globeBtn";b.dataset.i="gwB";b.dataset.ti="gwT";$("dxMapBtn").after(b);
  let win=null,quit=false,can=false,top=null; // can: program umie trzymać okno na wierzchu (Windows, komputer przy radiu); top: prośba okna
  const pin=()=>{if(!can||!top)return;send({cmd:"winTop",value:top.title,on:top.on});top=null;bc.postMessage({t:"gtopok"})};
  addEventListener("pagehide",()=>{quit=true});
  const open=g=>{const av={w:screen.availWidth,h:screen.availHeight},max=modWantMax(g,av),w=g&&g.w||Math.min(1360,av.w-80),h=g&&g.h||Math.min(860,av.h-100),x=g?g.x:(screen.availLeft||0)+60,y=g?g.y:(screen.availTop||0)+40;
    win=window.open("globe.html?g="+[x,y,w,h].map(Math.round).join(",")+(max?"&max=1":""),"strx-globe",`popup,left=${Math.round(x)},top=${Math.round(y)},width=${Math.round(w)},height=${Math.round(h)}`);
    if(!win)showToast(lx("modBlocked"),true)};
  b.onclick=()=>{b.blur();if(win&&!win.closed){win.focus();return}modAskScreens(window);open(P.glWin||P.glAt||null)};
  if(!MODV){
    {const om=window.onMsg;window.onMsg=m=>{om&&om(m);if(m.type==="config"&&m.config&&m.config.winTop){can=true;pin()}}}
    bc.onmessage=e=>{const m=e.data||{};
      if(m.t==="gpos"){P.glWin=m.g;save()}
      else if(m.t==="gbye")setTimeout(()=>{if(!quit&&P.glWin){P.glAt=P.glWin;delete P.glWin;save()}},800); // zamknięte przez użytkownika – po starcie nie wraca
      else if(m.t==="gtop"){top=m;pin()}
      else if(m.t==="gopt"){P.globe=m.o;save()}
      else if(m.t==="gtune"){if(!canTune()){bc.postMessage({t:"gmsg",m:lx("cat_needed")});return}spotClick({f:m.f,c:m.c,md:m.md});bc.postMessage({t:"gtuned",f:m.f,c:m.c})}};
    if(P.glWin)setTimeout(()=>{if(P.glWin)open(P.glWin)},1900)}} // okno było otwarte przy zamknięciu programu
