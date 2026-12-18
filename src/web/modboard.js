// SPDX-License-Identifier: GPL-3.0-only
// Tablica zakładek (3.1.0, prośba Tomka): gdy widmo jest w osobnym oknie, w jego miejscu w głównym oknie można ułożyć
// zakładki prawego panelu (DX, AUDIO, QMB, LOG, SWEEP) obok siebie w równych kolumnach. ✕ odkłada zakładkę do panelu.
// Panel zakładki jest przenoszony (ten sam element, te same identyfikatory) – działa jak w prawym panelu.
// TX i EMISJE zostają w prawym panelu (nadawanie; jeden moduł emisji naraz). Decyzja Tomka 18.12: nic samo – zakładka
// trafia na tablicę tylko po kliknięciu jej przycisku (bez zapamiętywania układu).
function boardNext(list,m){return list.includes(m)?list.filter(x=>x!==m):list.concat(m)} // dodaj / zabierz (kolejność = kolejność kolumn)
if(typeof module!=="undefined")module.exports={boardNext};
else if(!MODV)window.addEventListener("DOMContentLoaded",()=>{
  Object.assign(T.pl,{bdHint:"Ułóż tutaj zakładki:",bdBack:"Odłóż do prawego panelu"});
  Object.assign(T.en,{bdHint:"Place tabs here:",bdBack:"Return to the right panel"});
  const ph=$("modPh"),side=$("side"),bar=document.createElement("div"),board=document.createElement("div");
  bar.className="bdBar";board.id="modBoard";ph.appendChild(bar);ph.appendChild(board);
  const tabBtn=m=>document.querySelector('#sideTabs [data-v="'+m+'"]');
  const name=m=>(tabBtn(m)||{}).textContent||m;
  const refresh=m=>{if(m==="log"&&typeof loadLog==="function")loadLog();if(m==="qmb"&&typeof renderQMB==="function")renderQMB()};
  let cur=[];
  const place=list=>{ // układa tablicę według listy; reszta paneli wraca do prawego panelu
    for(const m of cur){const p=$("pane-"+m);if(p)side.insertBefore(p,$("modPhSide"));const b=tabBtn(m);if(b)b.classList.remove("bdHid")} // najpierw wszystkie z powrotem
    board.innerHTML="";
    for(const m of list){const p=$("pane-"+m);if(!p)continue;const col=document.createElement("div");col.className="bdCol";
      col.innerHTML='<div class="bdHead"><b>'+esc(name(m))+'</b><button class="btn sm" title="'+esc(lx("bdBack"))+'">✕</button></div>';
      col.querySelector("button").onclick=()=>set(boardNext(cur,m));col.appendChild(p);board.appendChild(col);
      const b=tabBtn(m);if(b)b.classList.add("bdHid");if(P.side===m){const f=[...document.querySelectorAll("#sideTabs>button")].find(x=>x.dataset.v&&!x.classList.contains("bdHid")&&!x.classList.contains("modHid"));if(f)f.click()}
      if(!cur.includes(m))refresh(m)}
    cur=list;ph.classList.toggle("hasBoard",list.length>0);
    bar.innerHTML='<span class="lbl">'+esc(lx("bdHint"))+"</span>";
    for(const m of MOD_TABS){if(tabBtn(m)&&tabBtn(m).classList.contains("modHid"))continue; // zakładka w osobnym oknie
      const b=document.createElement("button");b.className="btn sm"+(list.includes(m)?" on":"");b.textContent=name(m);b.onclick=()=>set(boardNext(cur,m));bar.appendChild(b)}};
  const set=place;
  // widmo odczepione → pusta tablica z przyciskami; widmo wraca → zakładki wracają do prawego panelu
  let was=false;new MutationObserver(()=>{const out=document.body.classList.contains("specOut");if(out!==was){was=out;place([])}})
    .observe(document.body,{attributes:true,attributeFilter:["class"]});
});
