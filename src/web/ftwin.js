// SPDX-License-Identifier: GPL-3.0-only
// Wodospad FT8/FT4 w osobnym oknie (prośba Tomka 31.12): ⧉ w nagłówku listy odczepia go do okna ftwf.html, które można dowolnie
// powiększać (wyższe okno = dłuższy czas), a w zakładce jego miejsce zajmuje lista łączności. Klik w wolne miejsce ustawia TX jak w zakładce.
// Okno stoi zawsze na wierzchu (Windows, komputer przy radiu: wintop.go). Miejsce: P.ftWin – otwarte (wraca po starcie), P.ftAt – ostatnie.
// Test: testdata/ftwin_test.js.
"use strict";
Object.assign(T.pl,{ftWfOutT:"Wodospad w osobnym oknie: wyższe okno pokazuje dłuższy czas, a tutaj mieści się więcej łączności. Ponowne kliknięcie zamyka."});
Object.assign(T.en,{ftWfOutT:"Waterfall in a separate window: a taller window shows a longer time, and more messages fit here. Click again to close."});
if(MODV)$("ftWfOut").style.display="none";
else{
  const bc=new BroadcastChannel("strx-mod"),b=$("ftWfOut");let win=null,quit=false,can=false;
  addEventListener("pagehide",()=>{quit=true});
  const mark=on=>{document.body.classList.toggle("ftOut",on);b.classList.toggle("on",on)};
  const top=()=>{if(can&&win&&!win.closed)send({cmd:"winTop",value:"sTRXdr – FT8/FT4",on:true})};
  const open=g=>{const max=modWantMax(g,{w:screen.availWidth,h:screen.availHeight}),w=g&&g.w||Math.min(900,screen.availWidth-80),h=g&&g.h||Math.min(600,screen.availHeight-120),
      x=g?g.x:screenX+60,y=g?g.y:screenY+160;
    win=window.open("ftwf.html?g="+[x,y,w,h].map(Math.round).join(",")+(max?"&max=1":""),"strx-ftwf",`popup,left=${Math.round(x)},top=${Math.round(y)},width=${Math.round(w)},height=${Math.round(h)}`);
    if(!win){showToast(lx("modBlocked"),true);return}
    P.ftWin=g||{x,y,w,h};save();mark(true)};
  const closed=()=>{win=null;mark(false);if(P.ftWin)P.ftAt=P.ftWin;delete P.ftWin;save()}; // zamknięte przez użytkownika – po starcie nie wraca
  b.onclick=()=>{b.blur();if(win){win.close();closed()}else{modAskScreens(window);open(P.ftWin||P.ftAt||null)}};
  bc.onmessage=e=>{const m=e.data||{};if(!win)return;
    if(m.t==="fwready"){audioWf(win.document.getElementById("wf"),null,...ftWfArgs);top()}
    else if(m.t==="fwpos"){P.ftWin=m.g;save()}};
  {const om=window.onMsg;window.onMsg=m=>{om&&om(m);if(m.type==="config"&&m.config&&m.config.winTop&&!can){can=true;top()}}}
  setInterval(()=>{if(win&&win.closed&&!quit)closed()},500);
  if(P.ftWin)setTimeout(()=>{if(P.ftWin&&!win)open(P.ftWin)},2100); // było otwarte przy zamknięciu programu
}
