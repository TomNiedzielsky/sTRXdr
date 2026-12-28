// SPDX-License-Identifier: GPL-3.0-only
// Lista znaków 🔔 (3.3.0): guzik na dole zakładki DX, powiadomienie u góry okna i czerwony podpis stacji z listy na wykresie i w 3D.
// Okno z wierszami i wklejaniem listy: watchwin.js. Serwer: watch.go. Test: testdata/watch_test.js.
"use strict";
// kolor podpisu na widmie i w 3D: z listy znaków – czerwony, zwykły spot – jak dotąd
function spotCol(s,watch){return watchHit(watch,s.c)?"#ff8f7a":"#ffd27a"}
// jak watchMatch w watch.go: „SQ9TN” pasuje też do SQ9TN/P, „3Y*” = początek znaku
function watchHit(l,c){if(!l||!l.length)return false;const p=c.split("/");return l.some(w=>w.endsWith("*")?c.startsWith(w.slice(0,-1)):c===w||p.includes(w))}
// treść powiadomienia: {b} = pasmo („20 m · ”)
const alertText=(t,m)=>t.replace("{c}",m.c).replace("{b}",m.b?String(m.b).replace(/^(\d+)(c?m)?$/,(x,n,u)=>n+" "+(u||"m"))+" · ":"").replace("{f}",(m.f/1e6).toFixed(3)).replace("{m}",m.md||"");
if(typeof module!=="undefined")module.exports={spotCol,watchHit,alertText};
else{
Object.assign(T.pl,{wtBtn:"🔔 Lista znaków",wtBtnT:"Powiadom, gdy stacja z listy pojawi się w Clusterze (komputer, telefon, zegarek)",
  wtOff:"wyłączona",wtAl:"🔔 {c} · {b}{f} MHz {m} – kliknij, aby przestroić"});
Object.assign(T.en,{wtBtn:"🔔 Call list",wtBtnT:"Notify when a station from the list appears in the Cluster (computer, phone, watch)",
  wtOff:"off",wtAl:"🔔 {c} · {b}{f} MHz {m} – click to tune"});
window.WATCH=(()=>{
  const st=document.createElement("style");
  st.textContent="#wtAlerts{position:fixed;top:70px;left:50%;transform:translateX(-50%);z-index:70;display:flex;flex-direction:column;gap:6px}.wtalert{cursor:pointer;font-weight:bold;background:var(--panel2);border:1px solid #ff8f7a;color:var(--txt);padding:9px 14px;border-radius:6px;box-shadow:0 6px 20px #0008;max-width:80vw}.wtnote{font-weight:normal;margin-top:3px;color:var(--amber)}";
  document.head.appendChild(st);
  const al=document.createElement("div");al.id="wtAlerts";document.body.appendChild(al); // u góry, z dala od PTT i TUNE (klik przestraja radio)
  const watch=()=>typeof serverCfg!=="undefined"&&serverCfg&&serverCfg.watch||[];
  function wtShow(){const n=$("wtN"),l=watch();if(n)n.textContent=l.length?l.slice(0,8).join(", ")+(l.length>8?" … ("+l.length+")":""):lx("wtOff")}
  if($("wtBtn"))$("wtBtn").onclick=()=>watchWin(watch(),serverCfg&&serverCfg.watchN,(l,n)=>send({cmd:"watchCfg",watch:l,watchN:n}));
  langHooks.push(wtShow);
  const om=window.onMsg;window.onMsg=m=>{om&&om(m);if(m.type==="config")setTimeout(wtShow,0);
    if(m.type!=="alert"||typeof MODV!=="undefined"&&MODV)return; // okna modułów nie powtarzają powiadomienia
    const d=document.createElement("div");d.className="wtalert";d.textContent=alertText(lx("wtAl"),m);
    if(m.n){const n=document.createElement("div");n.className="wtnote";n.textContent=m.n;d.appendChild(n)}
    d.onclick=()=>{d.remove();if(!canTune()){showToast(L().cat_needed,true);return}spotClick({c:m.c,f:m.f,md:m.md})};al.appendChild(d);while(al.children.length>4)al.firstChild.remove();setTimeout(()=>d.remove(),20000)};
  return {watch}})();
}
