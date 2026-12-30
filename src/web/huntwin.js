// SPDX-License-Identifier: GPL-3.0-only
// Zakładka „Kraje DXCC” okna „Polowanie” (3.6, pomysł Tomka 28.12.2026): zrobione i brakujące kraje, dzwonki, szukanie.
// Dane i powiadomienia: hunt.go (GET /api/hunt, polecenie huntCfg); nazwy i grupy: huntdx.js; okno: watchwin.js.
"use strict";
Object.assign(T.pl,{huCalls:"Znaki",huDx:"Kraje DXCC",huOn:"Powiadamiaj o wszystkich brakujących krajach",huNoLog:"Najpierw wczytaj swój log (zakładka LOG → Import, np. plik ADIF pobrany z QRZ) albo zaznacz ręcznie zrobione kraje.",huCnt:"Zrobione: {n} z {a}",huFind:"Szukaj kraju, np. Hiszpania albo EA8",huMiss:"tylko brakujące",huMd:"Powiadamiaj o emisjach:",huDig:"Cyfrowe",huClose:"Zamknij",huDoneT:"Zrobiony kraj. Program zaznacza go sam z logu, kliknięciem możesz to poprawić.",huBellT:"Powiadom, gdy ten kraj pojawi się w Clusterze. Wyłączy się samo po zrobieniu łączności.",huGrpT:"Powiadom o całej grupie",huNone:"Brak takich krajów.",huAl:"🎯 Nowy kraj: {k} · {c} · {b}{f} MHz {m} – kliknij, aby przestroić",huAl2:"🎯 {k} · {c} · {b}{f} MHz {m} – kliknij, aby przestroić",huParts:"zrobione {n} z {a}"});
Object.assign(T.en,{huCalls:"Calls",huDx:"DXCC entities",huOn:"Notify about all missing entities",huNoLog:"First load your log (LOG tab → Import, e.g. an ADIF file downloaded from QRZ) or mark the worked entities by hand.",huCnt:"Worked: {n} of {a}",huFind:"Find an entity, e.g. Spain or EA8",huMiss:"missing only",huMd:"Notify about modes:",huDig:"Digital",huClose:"Close",huDoneT:"Worked entity. The program marks it from the log; click to correct it.",huBellT:"Notify when this entity appears in the Cluster. Switches off by itself after a QSO.",huGrpT:"Notify about the whole group",huNone:"No such entities.",huAl:"🎯 New one: {k} · {c} · {b}{f} MHz {m} – click to tune",huAl2:"🎯 {k} · {c} · {b}{f} MHz {m} – click to tune",huParts:"worked {n} of {a}"});
window.HUNT=(()=>{
  let st=null,done=new Set(),bell=new Set(),el=null,quit=null,timer=0,groups=null,gl="";
  const lang=()=>P.lang||"en",reg=c=>{try{return new Intl.DisplayNames([lang()],{type:"region",fallback:"none"}).of(c)||""}catch(e){return ""}};
  const name=(p,en)=>hdEntry(p,st&&st.names[p]||en||p,lang(),reg).name;
  // polujemy na ten kraj: dzwonek albo „wszystkie brakujące” (jak wants w hunt.go); md = emisja spotu, odznaczone emisje pomijamy
  const want=(p,md)=>!!st&&!(st.off||[]).includes(md)&&p in st.names&&hdLit(p,done,bell,st.on);
  const active=()=>!!st&&(bell.size>0||st.on),label=()=>st&&(done.size||bell.size)?`DXCC ${done.size}/${Object.keys(st.names).length}`:"";
  async function load(){try{const r=await fetch("/api/hunt",{cache:"no-store"});if(!r.ok)return;st=await r.json()}catch(e){return}
    done=new Set(st.done);bell=new Set(st.bell);groups=null;if(window.WATCH)WATCH.show();if(el&&el.isConnected)draw()}
  const later=()=>{clearTimeout(timer);timer=setTimeout(load,400)}; // import logu = wiele zmian naraz
  const cfg=(value,ps,on)=>send({cmd:"huntCfg",value,ps,on});
  function draw(){if(!st)return;if(!groups||gl!==lang()){gl=lang();groups=hdGroups(st.names,gl,reg)}
    const miss=$("huMiss").checked,all=Object.keys(st.names).length,box=$("huList"),top=box.scrollTop;
    $("huCnt").textContent=lx("huCnt").replace("{n}",done.size).replace("{a}",all);
    $("huOn").checked=!!st.on&&done.size>0;$("huOn").disabled=!done.size;for(const b of $("huMd").querySelectorAll("input"))b.checked=!st.off.includes(b.dataset.md);
    $("huNo").style.display=done.size?"none":"";
    const lit=p=>hdLit(p,done,bell,st.on),auto=ps=>st.on&&ps.every(p=>lit(p)&&!done.has(p)); // auto: świeci z „wszystkie brakujące”, wyłącza to ptaszek u góry
    const bl=(ps,on,tip)=>auto(ps)?`<button class="btn sm bl on" disabled title="${esc(lx("huOn"))}">🔔</button>`:`<button class="btn sm bl${on?" on":""}" data-bell="${esc(ps.join(" "))}" title="${esc(tip)}">🔔</button>`;
    const row=(e,sub)=>{const w=st.wk[e.p],d=done.has(e.p);return `<div class="hur${sub?" hus":""}${d?" dn":""}"><button class="btn sm ck" data-done="${esc(e.p)}" title="${esc(lx("huDoneT"))}">${d?"✓":""}</button><span class="nm">${esc(e.name)} <i>${esc(e.p.split("/")[0])}</i></span><span class="bd">${w?w.n+"× · "+esc(w.b.slice().sort((a,b)=>parseFloat(b)-parseFloat(a)).join(" ")):""}</span>${bl([e.p],lit(e.p),lx("huBellT"))}</div>`};
    box.innerHTML=hdFind(groups,$("huFind").value,e=>!miss||hdMissing(e.p,done,st.wk)).map(g=>g.all.length<2?row(g.rows[0]):
      `<div class="hur hd"><span></span><span class="nm">${esc(g.name)}</span><span class="bd">${esc(lx("huParts").replace("{n}",g.all.filter(e=>done.has(e.p)).length).replace("{a}",g.all.length))}</span>${bl(g.rows.map(e=>e.p),g.rows.every(e=>lit(e.p)),lx("huGrpT"))}</div>`+g.rows.map(e=>row(e,true)).join("")).join("")||`<p class="hint">${esc(lx("huNone"))}</p>`;
    box.scrollTop=top}
  window.huntPane=(host,close)=>{el=host;quit=close;
    if(!host.firstChild){host.innerHTML=`<div class="hut"><b id="huCnt"></b><label><input type="checkbox" id="huOn"> ${esc(lx("huOn"))}</label></div><p class="hint" id="huNo" style="color:var(--amber)">${esc(lx("huNoLog"))}</p>`+
      `<div class="hut"><input type="text" id="huFind" spellcheck="false" placeholder="${esc(lx("huFind"))}"><label><input type="checkbox" id="huMiss"> ${esc(lx("huMiss"))}</label></div><div class="hut" id="huMd"><span>${esc(lx("huMd"))}</span>${[["PHONE",lx("phoneF")],["CW","CW"],["DIGI",lx("huDig")]].map(([m,n])=>`<label><input type="checkbox" data-md="${m}"> ${esc(n)}</label>`).join("")}</div><div id="huList"></div><div class="foot"><span style="flex:1"></span><button class="btn sm on" id="huX">${esc(lx("huClose"))}</button></div>`;
      $("huFind").oninput=()=>{$("huList").scrollTop=0;draw()};$("huMiss").onchange=draw;$("huOn").onchange=()=>cfg("on",[],$("huOn").checked);$("huMd").onchange=e=>{const b=e.target;if(!$("huMd").querySelector("input:checked"))b.checked=true;else cfg("mode",[b.dataset.md],b.checked)};$("huX").onclick=()=>{quit();if($("wtWin"))$("wtTabs").firstChild.click()}; // niezapisane znaki: wróć do nich
      $("huList").onclick=e=>{const b=e.target.closest("button");if(!b)return;if(b.dataset.done)cfg("done",[b.dataset.done],!done.has(b.dataset.done));else if(b.dataset.bell)cfg("bell",b.dataset.bell.split(" "),!b.classList.contains("on"))}}
    draw();load();$("huFind").focus()};
  const s=document.createElement("style");
  s.textContent=".hut{display:flex;gap:14px;align-items:center;flex-wrap:wrap}.hut label{display:flex;gap:6px;align-items:center}#huFind{flex:1 1 220px;min-width:0}#huList{overflow:auto;height:46vh;flex:1 1 auto;min-height:120px;border:1px solid var(--line);border-radius:6px;padding:4px 6px}"+
    ".hur{display:grid;grid-template-columns:30px minmax(0,1fr) auto 38px;gap:8px;align-items:center;padding:2px 0}.hur.hus{padding-inline-start:22px}.hur.hd{font-weight:bold;margin-top:4px}.hur .nm{overflow:hidden;text-overflow:ellipsis;white-space:nowrap}.hur .nm i{color:var(--dim);font-style:normal;font-weight:normal;margin-inline-start:4px}.hur .bd{color:var(--dim);font-size:12px}"+
    ".hur .btn{padding:2px 0;width:100%;min-height:24px}.hur .ck{color:#8fe38a;font-weight:bold}.hur .bl:not(.on){opacity:.35}.hur .bl:disabled{opacity:1;cursor:default}.hur.dn .nm{color:var(--dim)}";
  document.head.appendChild(s);
  const om=window.onMsg;window.onMsg=m=>{om&&om(m);if(m.type==="hunt"||m.type==="logAdded"||m.type==="logChanged"||m.type==="config")later()};
  langHooks.push(()=>{groups=null;if(window.WATCH)WATCH.show()});later();
  return {name,want,active,label}})();
