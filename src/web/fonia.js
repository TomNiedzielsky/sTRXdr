// SPDX-License-Identifier: GPL-3.0-only
// Asystent fonii (3.3.0): guzik 🗣 na dole włącza słuchanie odbioru i listę usłyszanych znaków, ⚙ = ustawienia; „📝 Napisy”
// w czarnej skrzynce; lista znaków 🔔. Wyłączony nic nie robi w tle (po starcie programu zawsze wyłączony).
// Dźwięk bierze tą samą drogą co Tłumacz (tlumacz.js: trListen/trSend). Serwer: fonia.go, phonetic.go, watch.go.
// Test: testdata/fonia_test.js.
"use strict";
// kolor podpisu na widmie i w 3D: z listy znaków – czerwony, z fonii – zielony, zwykły spot – jak dotąd
function spotCol(s,watch){return fnWatched(watch,s.c)?"#ff8f7a":s.src==="fonia"||(s.srcs||[]).includes("fonia")?"#7dff9a":"#ffd27a"}
// jak watchMatch w watch.go: „SQ9TN” pasuje też do SQ9TN/P, „3Y*” = początek znaku
function fnWatched(l,c){return (l||[]).some(w=>w.endsWith("*")?c.startsWith(w.slice(0,-1)):c.split("/").includes(w)||c===w)}
const fnList=t=>String(t||"").toUpperCase().split(/[\s,;]+/).filter(Boolean);
// model: wybrany w ustawieniach asystenta, a gdy go nie ma – najlepszy pobrany
function fnModel(st,want){const m=st&&st.bin&&st.models||{};return m[want]?want:["small","base","tiny"].find(k=>m[k])||""}
const fnPhone=md=>["1","2","4","5","B","D"].includes(md); // LSB USB FM AM FM-N AM-N
if(typeof module!=="undefined")module.exports={spotCol,fnWatched,fnList,fnModel,fnPhone};
else{
Object.assign(T.pl,{fnL:"Asystent fonii",fnOnT:"Włącz lub wyłącz asystenta: słucha odbioru SSB/AM/FM i wypisuje usłyszane znaki",fnCfgT:"Ustawienia asystenta fonii",
  fnMarkL:"Podpisuj stacje na widmie (tylko pewne znaki)",fnLogL:"Wpisuj pewny znak do logu, gdy pole znaku jest puste",fnMayL:"Pokazuj też znaki do sprawdzenia",
  fnHint:"Asystent rozpoznaje mowę na tym komputerze, bez wysyłania dźwięku do Internetu. Program i model pobiera się raz – te same co w Tłumaczu. Do SSB najlepszy jest model small. Rozpoznawanie się myli: znak zawsze sprawdź uchem przed zapisem QSO.",
  fnListen:"słucha",fnWait:"czeka na fonię (SSB, AM, FM)",fnOffS:"wyłączony",fnEmpty:"Tu pojawią się usłyszane znaki.",fnHeard:"Usłyszany znak: {c}",
  fnBtn:"📝 Napisy",fnBtnT:"Zamień zaznaczony fragment na tekst i znajdź znaki (bez Internetu)",fnBusy:"Rozpoznaję mowę… (może potrwać do minuty)",
  fnNone:"Nie rozpoznano mowy w tym fragmencie.",fnCalls:"Znaki:",fnNoCall:"Nie znaleziono znaku.",fnSegT:"Kliknij – odtwórz od tego zdania",
  fnPickT:"Kliknij – wpisz znak do logu i podpisz stację na widmie",fnDelT:"Usuń podpis z widma",fnSure:"pewny",fnMaybe:"do sprawdzenia",
  fnW_cluster:"jest w Clusterze na tej częstotliwości",fnW_repeat:"usłyszany kilka razy",fnW_spelled:"przeliterowany w całości",
  wtBtn:"🔔 Lista znaków",wtBtnT:"Powiadom, gdy stacja z listy pojawi się w Clusterze (komputer, telefon, zegarek)",
  wtQ:"Powiadom o tych znakach (po przecinku; gwiazdka = początek znaku, np. 3Y*). Puste = wyłączone.",wtOff:"wyłączona",wtAl:"🔔 {c} · {f} MHz {m} – kliknij, aby przestroić"});
Object.assign(T.en,{fnL:"Phone assistant",fnOnT:"Turn the assistant on or off: it listens to SSB/AM/FM receive and lists the calls it hears",fnCfgT:"Phone assistant settings",
  fnMarkL:"Label stations on the spectrum (certain calls only)",fnLogL:"Put a certain call in the log when the call field is empty",fnMayL:"Also show calls to be checked",
  fnHint:"The assistant recognises speech on this computer, no audio is sent to the Internet. The program and model are downloaded once – the same as in the Translator. The small model is best for SSB. Recognition makes mistakes: always check the call by ear before logging a QSO.",
  fnListen:"listening",fnWait:"waiting for phone (SSB, AM, FM)",fnOffS:"off",fnEmpty:"Calls heard will appear here.",fnHeard:"Call heard: {c}",
  fnBtn:"📝 Captions",fnBtnT:"Turn the selected part into text and find callsigns (no Internet)",fnBusy:"Recognising speech… (may take up to a minute)",
  fnNone:"No speech recognised in this part.",fnCalls:"Calls:",fnNoCall:"No callsign found.",fnSegT:"Click – play from this sentence",
  fnPickT:"Click – put the call in the log and label the station on the spectrum",fnDelT:"Remove the label from the spectrum",fnSure:"certain",fnMaybe:"to be checked",
  fnW_cluster:"in the Cluster on this frequency",fnW_repeat:"heard several times",fnW_spelled:"fully spelled",
  wtBtn:"🔔 Call list",wtBtnT:"Notify when a station from the list appears in the Cluster (computer, phone, watch)",
  wtQ:"Notify about these calls (comma separated; asterisk = start of a call, e.g. 3Y*). Empty = off.",wtOff:"off",wtAl:"🔔 {c} · {f} MHz {m} – click to tune"});
window.FONIA=(()=>{
  const st=document.createElement("style");
  st.textContent=".fncalls{display:flex;flex-wrap:wrap;gap:6px;align-items:center;margin:4px 0}.fncall{display:inline-flex}.fncall button{font-weight:bold;font-family:Consolas,'DejaVu Sans Mono',monospace}"+
    ".fncall.s2 button{color:#7dff9a;border-color:#7dff9a}.fncall.s1 button{color:var(--amber);border-style:dashed}.fntext{max-height:130px;overflow-y:auto;line-height:1.5;font-size:13px;user-select:text}"+
    ".fntext span{cursor:pointer;border-radius:3px;padding:0 2px}.fntext span:hover{background:var(--line)}#fnAlerts{position:fixed;top:70px;left:50%;transform:translateX(-50%);z-index:70;display:flex;flex-direction:column;gap:6px}.fnalert{cursor:pointer;font-weight:bold;background:var(--panel2);border:1px solid #ff8f7a;color:var(--txt);padding:9px 14px;border-radius:6px;box-shadow:0 6px 20px #0008}#fnWin{min-height:160px}#fnCfg .chk{display:block;margin:4px 0}.fnlist{overflow-y:auto;flex:1}.fnlist .it{padding:4px 0;border-bottom:1px solid var(--line)}.fnlist .it small{color:var(--dim)}";
  document.head.appendChild(st);
  const al=document.createElement("div");al.id="fnAlerts";document.body.appendChild(al); // u góry, z dala od PTT i TUNE (klik przestraja radio)
  const watch=()=>typeof serverCfg!=="undefined"&&serverCfg&&serverCfg.watch||[];
  const mark=(c,f)=>{if(f>0)send({cmd:"foniaMark",value:c,hz:Math.round(f)})};
  // przyciski znaków; pewne od razu podpisują stację (f = częstotliwość, na której słuchano; 0 = nieznana)
  function chips(calls,f){const b=document.createElement("div");b.className="fncalls";
    b.innerHTML=calls.map(g=>`<span class="fncall s${g.sure>1?2:1}"><button class="btn sm" data-fc="${esc(g.call)}" title="${esc([lx(g.sure>1?"fnSure":"fnMaybe")+(g.why?" – "+lx("fnW_"+g.why):""),g.country,lx("fnPickT")].filter(Boolean).join(" · "))}">${esc(g.call)}${g.sure>1?"":" ?"}</button>`+
      (f>0?`<button class="btn sm" data-fx="${esc(g.call)}" title="${esc(lx("fnDelT"))}">✕</button>`:"")+"</span>").join("");
    b.addEventListener("click",e=>{const t=e.target.closest("button");if(!t)return;t.blur();
      if(t.dataset.fc){mark(t.dataset.fc,f);window.onSpotPicked&&onSpotPicked({c:t.dataset.fc,f,md:"PHONE"})}
      else{send({cmd:"foniaDel",value:t.dataset.fx});t.parentNode.remove()}});
    return b}
  const auto=(calls,f)=>{const s=calls.filter(g=>g.sure>1);if(P.fnMark!==false)s.forEach(g=>mark(g.call,f));
    if(P.fnLog&&s.length===1&&!$("lgCall").value.trim()&&window.onSpotPicked)onSpotPicked({c:s[0].call,f,md:"PHONE"})};
  const pick=calls=>P.fnMay===false?calls.filter(g=>g.sure>1):calls;
  // napisy do fragmentu: wynik {off,segs,calls,f} albo {err}
  async function run(wav,off,f){
    let s=null;try{s=await (await fetch("/api/translator/status")).json()}catch(e){}
    const m=fnModel(s,model());
    if(!m){cfg(true);return {err:lx("trNeedDl")}}
    try{const r=await fetch("/api/fonia?"+new URLSearchParams({model:m,lang:P.fnLang||"auto",f:Math.round(f||0)}),{method:"POST",body:wav});
      if(!r.ok)return {err:await r.text()};const j=await r.json();if(j.err)return {err:j.err};
      if(f>0)auto(j.calls,f);return {off,f,segs:j.segs,calls:pick(j.calls)}}
    catch(e){return {err:lx("trOffline")}}}
  // rysuje wynik w el; seek(sekunda) – odtwórz od zdania
  function show(el,r,seek){el.innerHTML="";if(!r)return;
    if(r.busy||r.err){const d=document.createElement("div");d.className="mini";d.textContent=r.busy?lx("fnBusy"):r.err;el.appendChild(d);return}
    const h=document.createElement("div");h.className="mini";h.textContent=r.calls.length?lx("fnCalls"):r.segs.length?lx("fnNoCall"):lx("fnNone");el.appendChild(h);
    if(r.calls.length)el.appendChild(chips(r.calls,r.f));
    const t=document.createElement("div");t.className="fntext";
    for(const s of r.segs){const x=document.createElement("span");x.textContent=s.t+" ";x.title=lx("fnSegT");x.onclick=()=>{if(!String(getSelection()))seek(r.off+s.a)};t.appendChild(x)}
    el.appendChild(t)}
  // ---- słuchanie na żywo ----
  const A={on:false,run,show,watch,model:()=>A.use||model(),want:()=>A.on&&!(typeof lastPTT!=="undefined"&&lastPTT&&lastPTT.on)&&!!rig&&fnPhone(rig.md),heard};
  let stT=0,last=null; // stan programu whisper (pobieranie)
  const fw=$("fnWin")?floatWin($("fnWin"),"fnWin"):null;
  async function status(){try{last=await (await fetch("/api/translator/status")).json()}catch(e){last=null}
    clearTimeout(stT);if(last&&last.busy)stT=setTimeout(status,1000);draw()}
  function draw(){if(!fw)return;$("fnOn").classList.toggle("on",A.on);$("fnState").textContent=lx(!A.on?"fnOffS":A.want()?"fnListen":"fnWait");
    if(!$("fnList").children.length)$("fnList").innerHTML=`<div class="mini fne">${esc(lx("fnEmpty"))}</div>`;else{const e=$("fnList").querySelector(".fne");if(e)e.textContent=lx("fnEmpty")}
    const s=last,m=s&&s.models||{};$("fnDl").disabled=!!(s&&s.busy);
    $("fnSt").textContent=!s?"":s.busy?lx("trDling")+" "+(s.what||"")+" "+(s.total>0?Math.round(100*s.done/s.total):0)+"%":s.err?s.err:lx("trBin")+": "+lx(s.bin?"trReady":"trMissing")+" · "+model()+": "+lx(m[model()]?"trReady":"trMissing")}
  function cfg(open){if(!fw)return;const vis=fw.on&&!$("fnCfg").hidden;$("fnCfg").hidden=open===undefined?vis:!open;
    if(!fw.on)fw.open();status()}
  async function toggle(){if(A.on){A.on=false;trListen();fw.close();draw();return}
    await status();A.use=fnModel(last,model());if(!A.use){showToast(lx("trNeedDl"),true);cfg(true);return}
    A.on=true;if(!trListen()){A.on=false;trListen();showToast(lx("trNoRx"),true);draw();return}
    $("fnErr").textContent="";$("fnCfg").hidden=true;fw.open();draw()}
  // fragment rozpoznany: znaki na listę (najnowsze u góry), podpis na widmie i – gdy włączone – pole logu
  function heard(j){$("fnErr").textContent=j.err||"";const calls=pick(j.calls||[]);if(!calls.length||!A.on)return;const f=rig&&rig.fa||0;auto(calls,f);
    const l=$("fnList"),e=l.querySelector(".fne"),d=document.createElement("div");if(e)e.remove();d.className="it";
    d.innerHTML=`<small>${fmtHM(new Date())} UTC · ${(f/1e6).toFixed(3)} MHz</small>`;d.appendChild(chips(calls,f));
    const t=document.createElement("small");t.textContent=j.orig||j.text;d.appendChild(t);l.prepend(d);while(l.children.length>50)l.lastChild.remove();
    if(!fw.on)for(const g of calls)if(g.sure>1)showToast(lx("fnHeard").replace("{c}",g.call))}
  function model(){return P.fnModel||"small"}
  if(fw){$("fnMark").checked=P.fnMark!==false;$("fnLog").checked=!!P.fnLog;$("fnMay").checked=P.fnMay!==false;$("fnLang").value=P.fnLang||"auto";$("fnModel").value=model();
    for(const [id,k] of [["fnMark","fnMark"],["fnLog","fnLog"],["fnMay","fnMay"]])$(id).onchange=e=>{P[k]=e.target.checked;save()};
    $("fnLang").onchange=e=>{P.fnLang=e.target.value;save()};$("fnModel").onchange=e=>{P.fnModel=e.target.value;save();A.use=fnModel(last,model());draw()};
    $("fnDl").onclick=async()=>{try{const j=await (await fetch("/api/translator/download?model="+model(),{method:"POST"})).json();if(j.err)showToast(j.err,true)}catch(e){showToast(lx("trOffline"),true)}status()};
    $("fnOn").onclick=e=>{e.currentTarget.blur();toggle()};$("fnCfgB").onclick=e=>{e.currentTarget.blur();cfg()};$("fnSetB").onclick=()=>cfg();
    $("fnX").onclick=()=>{fw.close();draw()}; // ✕ chowa okno, asystent słucha dalej (guzik świeci); wyłącza guzik 🗣
    $("fnWt").onclick=()=>$("wtBtn").click();setInterval(()=>{if(A.on)draw()},1000)}
  // ---- lista znaków ----
  function wtShow(){const n=$("wtN"),l=watch();if(n)n.textContent=l.length?l.join(", "):lx("wtOff")}
  if($("wtBtn"))$("wtBtn").onclick=()=>askText(lx("wtQ"),watch().join(", "),v=>{if(v!=null)send({cmd:"watchCfg",watch:fnList(v)})});
  langHooks.push(()=>{wtShow();draw()});
  const om=window.onMsg;window.onMsg=m=>{om&&om(m);if(m.type==="config")setTimeout(wtShow,0);
    if(m.type!=="alert"||typeof MODV!=="undefined"&&MODV)return; // okna modułów nie powtarzają powiadomienia
    const d=document.createElement("div");d.className="fnalert";d.textContent=lx("wtAl").replace("{c}",m.c).replace("{f}",(m.f/1e6).toFixed(3)).replace("{m}",m.md||"");
    d.onclick=()=>{d.remove();if(!canTune()){showToast(L().cat_needed,true);return}spotClick({c:m.c,f:m.f,md:m.md})};al.appendChild(d);while(al.children.length>4)al.firstChild.remove();setTimeout(()=>d.remove(),20000)};
  draw();return A})();
}
