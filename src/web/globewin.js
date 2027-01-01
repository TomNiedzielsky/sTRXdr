// SPDX-License-Identifier: GPL-3.0-only
// Przyciski „Kula DX” (zakładka DX, okno globe.html) i „Kula LOG” (zakładka LOG, okno globelog.html): otwierają okno, pamiętają jego miejsce
// (P.glWin / P.glLogWin – otwarte, P.glAt / P.glLogAt – ostatnie) i widok (P.globe / P.globeLog), a na prośbę Kuli DX przestrajają radio
// tą samą drogą co kliknięcie spotu (spotClick w app.js).
Object.assign(T.pl,{gwB:"🌍 Kula DX",gwT:"Kula ziemska w osobnym oknie: kto kogo słyszy na wybranych pasmach i które pasmo jest teraz najlepsze",gwLB:"🌍 Kula LOG",gwLT:"Twoje łączności z logu na kuli ziemskiej w osobnym oknie, z odtwarzaniem historii i zapisem filmu"});
Object.assign(T.en,{gwB:"🌍 DX globe",gwT:"The globe in a separate window: who hears whom on the selected bands and which band is best right now",gwLB:"🌍 Log globe",gwLT:"Your logged contacts on the globe in a separate window, with history playback and video export"});
{const bc=new BroadcastChannel("strx-mod");let quit=false,can=false; // can: program umie trzymać okno na wierzchu (Windows, komputer przy radiu)
  addEventListener("pagehide",()=>{quit=true});
  // k: id – przycisku, i – teksty, after – za czym stoi, page, name – okno, win / at / opt – nazwy w P
  const globe=k=>{const b=document.createElement("button");b.className="btn sm";b.id=k.id;b.dataset.i=k.i+"B";b.dataset.ti=k.i+"T";$(k.after).after(b);let win=null;
    const open=g=>{const av={w:screen.availWidth,h:screen.availHeight},max=modWantMax(g,av),w=g&&g.w||Math.min(1360,av.w-80),h=g&&g.h||Math.min(860,av.h-100),x=g?g.x:(screen.availLeft||0)+60,y=g?g.y:(screen.availTop||0)+40;
      win=window.open(k.page+"?g="+[x,y,w,h].map(Math.round).join(",")+(max?"&max=1":""),k.name,`popup,left=${Math.round(x)},top=${Math.round(y)},width=${Math.round(w)},height=${Math.round(h)}`);
      if(!win)showToast(lx("modBlocked"),true)};
    b.onclick=()=>{b.blur();if(win&&!win.closed){win.focus();return}modAskScreens(window);open(P[k.win]||P[k.at]||null)};
    if(!MODV&&P[k.win])setTimeout(()=>{if(P[k.win])open(P[k.win])},1900); // okno było otwarte przy zamknięciu programu
    k.pin=()=>{if(!can||!k.top)return;send({cmd:"winTop",value:k.top.title,on:k.top.on});k.top=null;bc.postMessage({t:"gtopok",w:k.w})}; // k.top: prośba okna
    return k};
  const W=[globe({w:"",id:"globeBtn",i:"gw",after:"dxMapBtn",page:"globe.html",name:"strx-globe",win:"glWin",at:"glAt",opt:"globe"}),
    globe({w:"log",id:"globeLogBtn",i:"gwL",after:"logFMode",page:"globelog.html",name:"strx-globelog",win:"glLogWin",at:"glLogAt",opt:"globeLog"})];
  if(!MODV){
    {const om=window.onMsg;window.onMsg=m=>{om&&om(m);if(m.type==="config"&&m.config&&m.config.winTop){can=true;W.forEach(k=>k.pin())}}}
    bc.onmessage=e=>{const m=e.data||{},k=W.find(k=>k.w===(m.w||""));if(!k)return;
      if(m.t==="gpos"){P[k.win]=m.g;save()}
      else if(m.t==="gbye")setTimeout(()=>{if(!quit&&P[k.win]){P[k.at]=P[k.win];delete P[k.win];save()}},800); // zamknięte przez użytkownika – po starcie nie wraca
      else if(m.t==="gtop"){k.top=m;k.pin()}
      else if(m.t==="gopt"){P[k.opt]=m.o;save()}
      else if(m.t==="gtune"){if(!canTune()){bc.postMessage({t:"gmsg",m:lx("cat_needed")});return}spotClick({f:m.f,c:m.c,md:m.md});bc.postMessage({t:"gtuned",f:m.f,c:m.c})}}}}
