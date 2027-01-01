// SPDX-License-Identifier: GPL-3.0-only
// Polowanie 🎯 (3.3.0 jako „Lista znaków”; kraje DXCC: huntwin.js): guzik na dole zakładki DX, powiadomienie u góry okna i czerwony podpis stacji z listy na wykresie i w 3D.
// Okno z wierszami i wklejaniem listy: watchwin.js. Serwer: watch.go. Test: testdata/watch_test.js.
"use strict";
// kolor podpisu na widmie i w 3D: z listy znaków – czerwony, zwykły spot – jak dotąd
// hunt(kraj) = polujemy na ten kraj DXCC (huntwin.js) – zielony
function spotCol(s,watch,hunt){return watchHit(watch,s.c)?"#ff8f7a":s.x&&hunt&&hunt(s.x,s.md)?"#8fe38a":"#ffd27a"}
// jak watchMatch w watch.go: „SQ9TN” pasuje też do SQ9TN/P, „3Y*” = początek znaku
function watchHit(l,c){if(!l||!l.length)return false;const p=c.split("/");return l.some(w=>w.endsWith("*")?c.startsWith(w.slice(0,-1)):c===w||p.includes(w))}
// treść powiadomienia: {b} = pasmo („20 m · ”)
const alertText=(t,m)=>t.replace("{c}",m.c).replace("{b}",m.b?String(m.b).replace(/^(\d+)(c?m)?$/,(x,n,u)=>n+" "+(u||"m"))+" · ":"").replace("{f}",(m.f/1e6).toFixed(3)).replace("{m}",m.md||"").replace("{k}",m.k||"");
if(typeof module!=="undefined")module.exports={spotCol,watchHit,alertText};
else{
Object.assign(T.pl,{wtBtn:"🎯 Polowanie",wtBtnT:"Znaki i kraje DXCC, na które polujesz: powiadomienie, gdy pojawią się w Clusterze",
  wtOff:"wyłączona",wtAl:"🔔 {c} · {b}{f} MHz {m} – kliknij, aby przestroić",wtX:"Zamknij",wtAll:"Zamknij wszystkie"});
Object.assign(T.en,{wtBtn:"🎯 Hunting",wtBtnT:"Calls and DXCC entities you are hunting: a notification when they appear in the Cluster",
  wtOff:"off",wtAl:"🔔 {c} · {b}{f} MHz {m} – click to tune",wtX:"Close",wtAll:"Close all"});
window.WATCH=(()=>{
  const st=document.createElement("style");
  st.textContent="#wtAlerts{position:fixed;top:70px;left:50%;transform:translateX(-50%);z-index:70;display:flex;flex-direction:column;gap:6px;max-height:142px;overflow-y:auto}body:has(#modal.on) #wtAlerts{z-index:19}.wtalert{cursor:pointer;position:relative;flex:none;font-weight:bold;background:var(--panel2);border:1px solid #ff8f7a;color:var(--txt);padding:9px 44px 9px 14px;border-radius:6px;box-shadow:0 6px 20px #0008;max-width:80vw}.wtx{position:absolute;right:6px;top:5px}.wtalert.storm{order:-1;cursor:default;border-color:var(--amber)}#wtAll{order:-2;position:sticky;top:0;z-index:1;align-self:center;flex:none;display:none;background:var(--panel2)}.wtnote{font-weight:normal;margin-top:3px;color:var(--amber)}";
  document.head.appendChild(st);
  const al=document.createElement("div");al.id="wtAlerts";document.body.appendChild(al); // u góry, z dala od PTT i TUNE (klik przestraja radio)
  // powiadomienie znika tylko ręcznie (Tomek 1.01.2027): ✕, kliknięcie (przestraja) albo „Zamknij wszystkie”; najnowsze na górze, reszta po przewinięciu; otwarte Ustawienia je przykrywają
  const all=document.createElement("button");all.id="wtAll";all.className="btn sm warn";al.appendChild(all);
  const wtCount=()=>{const n=al.querySelectorAll(".wtalert").length;all.style.display=n>1?"block":"";all.textContent=lx("wtAll")+" ("+n+")"};
  all.onclick=()=>{al.querySelectorAll(".wtalert").forEach(d=>d.remove());wtCount()};
  const watch=()=>typeof serverCfg!=="undefined"&&serverCfg&&serverCfg.watch||[];
  function wtShow(){const n=$("wtN"),l=watch();if(n)n.textContent=l.length?l.slice(0,8).join(", ")+(l.length>8?" … ("+l.length+")":""):window.HUNT&&(HUNT.active()||HUNT.label())?"":lx("wtOff");if(n&&window.HUNT)n.textContent=[n.textContent,HUNT.label()].filter(Boolean).join(" · ")}
  if($("wtBtn"))$("wtBtn").onclick=()=>watchWin(watch(),serverCfg&&serverCfg.watchN,(l,n)=>send({cmd:"watchCfg",watch:l,watchN:n}));
  langHooks.push(wtShow);
  const om=window.onMsg;window.onMsg=m=>{om&&om(m);if(m.type==="config")setTimeout(wtShow,0);
    if(m.type!=="alert"||typeof MODV!=="undefined"&&MODV)return; // okna modułów nie powtarzają powiadomienia
    box(m.x?alertText(lx(m.nw?"huAl":"huAl2"),{...m,k:HUNT.name(m.x,m.k)}):alertText(lx("wtAl"),m),m.n,()=>{if(!canTune()){showToast(L().cat_needed,true);return}spotClick({c:m.c,f:m.f,md:m.md})})};
  // box: okienko z ✕; click = co zrobić po kliknięciu w treść (też zamyka), bez click zamyka tylko ✕
  function box(txt,note,click){const d=document.createElement("div");d.className="wtalert";d.textContent=txt;
    if(note){const n=document.createElement("div");n.className="wtnote";n.textContent=note;d.appendChild(n)}
    const x=document.createElement("button");x.className="btn sm wtx";x.textContent="✕";x.title=lx("wtX");d.appendChild(x);
    x.onclick=e=>{e.stopPropagation();d.remove();wtCount()};
    if(click)d.onclick=()=>{d.remove();wtCount();click()};
    all.after(d);al.scrollTop=0;wtCount();return d}
  return {box,watch,show:wtShow}})();
}
