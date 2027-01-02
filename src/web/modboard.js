// SPDX-License-Identifier: GPL-3.0-only
// Tablica zakładek (3.1.0, prośba Tomka): gdy widmo jest w osobnym oknie, w jego miejscu w głównym oknie można ułożyć
// zakładki prawego panelu obok siebie w równych kolumnach. ✕ odkłada zakładkę do panelu.
// Panel zakładki jest przenoszony (ten sam element, te same identyfikatory) – działa jak w prawym panelu.
// Prośba Tomka 18.12: do wyboru wszystkie zakładki (DX, AUDIO, TX, EMISJE, QMB, LOG), bez SWEEP. Tablica jest w głównym
// oknie, więc nadawanie działa jak w panelu; EMISJE = bieżący moduł z przełącznikiem w nagłówku kolumny – zmiana modułu
// przechodzi przez allowLeaveModule (jeden moduł emisji naraz). Decyzja Tomka 18.12: nic samo – zakładka trafia na
// tablicę tylko po kliknięciu jej przycisku (bez zapamiętywania układu).
const BOARD_TABS=["audio","dx","pskr","tx","em","qmb","log"]; // 3.2.0: AUDIO zawsze pierwsza (prośba Tomka 19.12), PSK Reporter obok DX
const BOARD_EMS=["cw","ft8","ft4","psk31","rtty","sstv","fm","wx","winlink"]; // moduły emisji z własnym panelem (jak #emTabs)
function boardNext(list,m){const l=list.includes(m)?list.filter(x=>x!==m):list.concat(m);return l.includes("audio")?["audio"].concat(l.filter(x=>x!=="audio")):l} // dodaj / zabierz (kolejność kolumn = kolejność kliknięć, AUDIO zawsze pierwsza)
function boardPane(m,emLast){return m==="em"?(BOARD_EMS.includes(emLast)?emLast:"cw"):m} // „em” = panel bieżącego modułu emisji
// czy panel zakładki jest widoczny: wybrany w prawym panelu albo leży na tablicy (odświeżanie co sekundę itp.)
function paneVis(m){if(typeof P!=="undefined"&&P.side===m)return true;const p=typeof document!=="undefined"&&document.getElementById("pane-"+m);return !!(p&&p.closest&&p.closest("#modBoard"))}
if(typeof module!=="undefined")module.exports={boardNext,boardPane,BOARD_TABS,BOARD_EMS};
else if(!MODV)window.addEventListener("DOMContentLoaded",()=>{
  Object.assign(T.pl,{bdHint:"Ułóż tutaj zakładki:",bdBack:"Odłóż do prawego panelu"});
  Object.assign(T.en,{bdHint:"Place tabs here:",bdBack:"Return to the right panel"});
  const ph=$("modPh"),side=$("side"),bar=document.createElement("div"),board=document.createElement("div");
  bar.className="bdBar";board.id="modBoard";ph.appendChild(bar);ph.appendChild(board);
  const tabBtn=m=>m==="em"?$("emTab"):document.querySelector('#sideTabs [data-v="'+m+'"]');
  const name=m=>m==="em"?lx("emTab"):(tabBtn(m)||{}).textContent||m;
  const emName=e=>(document.querySelector('#emTabs [data-v="'+e+'"]')||{}).textContent||e;
  const refresh=id=>{if(id==="log"&&typeof loadLog==="function")loadLog();if(id==="qmb"&&typeof renderQMB==="function")renderQMB();
    if(id==="tx"&&typeof renderEqFromX==="function"){renderEqFromX(X());eqUI();drawSwr()}
    if(id==="ft8"||id==="ft4")send({cmd:"ft8State"});if(id==="sstv")send({cmd:"sstvList"});if(id==="winlink"&&typeof wlTick==="function")wlTick().then(wlLoadBox)};
  let cur=[],curP=[],was="";
  const firstFree=()=>[...document.querySelectorAll("#sideTabs>button")].find(x=>x.dataset.v&&!x.classList.contains("bdHid")&&!x.classList.contains("modHid"));
  const place=list=>{ // układa tablicę według listy; reszta paneli wraca do prawego panelu
    for(const id of curP){const p=$("pane-"+id);if(p)side.insertBefore(p,$("modPhSide"))} // najpierw wszystkie z powrotem
    for(const m of cur){const b=tabBtn(m);if(b)b.classList.remove("bdHid")}
    board.innerHTML="";const placed=[];
    for(const m of list){const id=boardPane(m,P.emLast),p=$("pane-"+id);if(!p)continue;const col=document.createElement("div");col.className="bdCol";
      col.innerHTML='<div class="bdHead"><b>'+esc(name(m))+'</b><button class="btn sm" title="'+esc(lx("bdBack"))+'">✕</button></div>';
      col.querySelector("button").onclick=()=>place(boardNext(cur,m));
      if(m==="em"){const sub=document.createElement("div");sub.className="bdSub";
        for(const e of BOARD_EMS){if(!$("pane-"+e))continue;const b=document.createElement("button");b.className="btn sm"+(e===id?" on":"");b.textContent=emName(e);
          b.onclick=()=>{if(e===id||!allowLeaveModule(id,e))return;P.emLast=e;save();if(typeof emUI==="function")emUI();place(cur)};sub.appendChild(b)}
        col.querySelector(".bdHead").after(sub)}
      col.appendChild(p);board.appendChild(col);placed.push(id);
      const b=tabBtn(m);if(b)b.classList.add("bdHid");
      if(P.side===id||(m==="em"&&BOARD_EMS.includes(P.side))){const f=firstFree();if(f)f.click()}
      if(!curP.includes(id))refresh(id)}
    cur=list;curP=placed;if(was==="hid"){P.board=list;save()} // ukryte widmo: układ zostaje po ponownym uruchomieniu
    ph.classList.toggle("hasBoard",list.length>0);
    bar.innerHTML='<span class="lbl">'+esc(lx("bdHint"))+"</span>";
    for(const m of BOARD_TABS){if(tabBtn(m)&&tabBtn(m).classList.contains("modHid"))continue; // zakładka w osobnym oknie
      const b=document.createElement("button");b.className="btn sm"+(list.includes(m)?" on":"");b.textContent=name(m);b.onclick=()=>place(boardNext(cur,m));bar.appendChild(b)}};
  // widmo odczepione → pusta tablica z przyciskami; „Ukryj widmo” → zapamiętany układ (spechide.js); widmo wraca → zakładki do prawego panelu
  const upd=()=>{const now=boardState(document.body.classList);if(now!==was){was=now;place(boardStart(now,P.board,BOARD_TABS))}};
  new MutationObserver(upd).observe(document.body,{attributes:true,attributeFilter:["class"]});upd();
});
