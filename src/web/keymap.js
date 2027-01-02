// SPDX-License-Identifier: GPL-3.0-only
// Własne skróty klawiszowe (Tomek 1.01.2027): Ustawienia → PTT i skróty, tabela „funkcja – klawisz”.
// Skrót naciska ten sam przycisk, który widać w oknie, więc obowiązują te same blokady (brak CAT, funkcja, której radio nie ma).
// Celowo nie ma tu niczego, co zaczyna nadawanie (TUNE, CQ, Auto TX, NADAJ): nadaje tylko klawisz PTT i F1–F4 (web/panel.js).
// P.keys = tylko zmiany względem KM_DEF: {funkcja:"Shift+K"}, "" = klawisz usunięty. Dawne stałe skróty M N A B R L P to ustawienia domyślne.
// Klawisz: litera wg układu klawiatury albo nazwa miejsca (Digit1, Numpad5, F8), także z Shift albo Alt. Bez Ctrl (skróty przeglądarki).
// Stałe i nie do zmiany: strzałki, Esc, Enter, Spacja, F1–F4, „?”. Test: testdata/keymap_test.js.
"use strict";
const KM_DEF={mute:"M",rnn:"N",anf:"A",nb:"B",rec:"R",log:"L",peak:"P"};
const KM_OK=/^(Digit\d|Numpad(\d|Add|Subtract|Multiply|Divide|Decimal)|F([5-9]|1\d|2[0-4])|Minus|Equal|Bracket(Left|Right)|Semicolon|Quote|Backquote|Backslash|IntlBackslash|Comma|Period|Slash|Insert|Delete|Home|End|PageUp|PageDown)$/;
// kmId: nazwa klawisza do zapisania; "" = tego klawisza nie można przypisać
function kmId(e){
  if(e.ctrlKey||e.metaKey||e.key==="?"||(e.getModifierState&&e.getModifierState("AltGraph")))return "";
  const k=/^[a-z]$/i.test(e.key||"")?e.key.toUpperCase():/^Key[A-Z]$/.test(e.code)?e.code[3]:KM_OK.test(e.code)?e.code:"";
  return k&&(e.altKey?"Alt+":"")+(e.shiftKey?"Shift+":"")+k}
function kmName(id){const s={Add:"+",Subtract:"−",Multiply:"×",Divide:"/",Decimal:"."},
    c={Minus:"-",Equal:"=",BracketLeft:"[",BracketRight:"]",Semicolon:";",Quote:"'",Backquote:"`",Backslash:"\\",IntlBackslash:"\\ (2)",Comma:",",Period:".",Slash:"/"};
  return id.replace(/[^+]+$/,k=>k.startsWith("Digit")?k[5]:k.startsWith("Numpad")?"Num "+(s[k.slice(6)]||k.slice(6)):c[k]||k)}
const kmGet=(keys,a)=>keys&&a in keys?keys[a]:KM_DEF[a]||"";
// kmSet: nowa mapa zmian; id "" = bez klawisza
function kmSet(keys,a,id){const n={...keys};if(id===(KM_DEF[a]||""))delete n[a];else n[a]=id;return n}
// kmFind: która funkcja ma ten klawisz; Shift bez własnego przypisania działa jak sam klawisz (tak było zawsze: Shift+M = M)
function kmFind(keys,acts,id){const f=i=>i&&acts.find(a=>kmGet(keys,a)===i);return f(id)||f(id.replace("Shift+",""))||""}
if(typeof module!=="undefined")module.exports={kmId,kmName,kmGet,kmSet,kmFind,KM_DEF};
else{
  Object.assign(T.pl,{kmT:"Skróty do zmiany",kmHint:"Kliknij pole przy funkcji i naciśnij klawisz (może być z Shift albo Alt); Esc = anuluj, ✕ = bez klawisza. Skróty działają, gdy okno programu jest na wierzchu, a kursor nie stoi w polu tekstowym. Nadawanie uruchamia tylko klawisz PTT i F1–F4.",
    kmFixed:"Skróty stałe",kmDef:"Przywróć domyślne",kmDefQ:"Przywrócić domyślne skróty? Twoje klawisze znikną.",kmPress:"Naciśnij klawisz…",kmNone:"—",kmBad:"Tego klawisza nie można przypisać. Wybierz inny.",kmUsed:"Klawisz {k} jest już zajęty: {f}. Wybierz inny albo najpierw usuń go tam.",
    kmNo:"{f}: teraz niedostępne.",kmOn:"wł.",kmOff:"wył.",kmGB:"Pasma (VFO-A)",kmGM:"Emisja",kmGR:"Radio",kmGS:"Widmo",kmGA:"Program i dźwięk",kmGE:"Emisje cyfrowe: poziom i ALC",kmGO:"Moduły: włącz / wyłącz",kmGT:"Zakładki",
    kmBd:"Pasmo {b} m",kmNx:"{b}: następne",kmMore:"{b}: więcej",kmLess:"{b}: mniej",kmAfM:"Wyciszenie radia (AF)",kmVol:"Głośność radia (AF)",kmPgm:"{b} (program)",kmTab:"Zakładka {b}",kmMod:"Moduł {b}",kmAuto:"AUTO (pilnowanie ALC)",kmTR:"Tłumacz",kmRec:"Nagrywanie odbioru",kmLog:"Szybki log (pole znaku)"});
  Object.assign(T.en,{kmT:"Shortcuts you can change",kmHint:"Click the field next to a function and press a key (Shift or Alt may be added); Esc = cancel, ✕ = no key. Shortcuts work when the program window is in front and the cursor is not in a text field. Only the PTT key and F1–F4 start transmitting.",
    kmFixed:"Fixed shortcuts",kmDef:"Restore defaults",kmDefQ:"Restore the default shortcuts? Your own keys will be removed.",kmPress:"Press a key…",kmNone:"—",kmBad:"This key cannot be assigned. Choose another one.",kmUsed:"Key {k} is already used: {f}. Choose another one or remove it there first.",
    kmNo:"{f}: not available now.",kmOn:"on",kmOff:"off",kmGB:"Bands (VFO-A)",kmGM:"Mode",kmGR:"Radio",kmGS:"Spectrum",kmGA:"Program and sound",kmGE:"Digital modes: level and ALC",kmGO:"Modules: on / off",kmGT:"Tabs",
    kmBd:"{b} m band",kmNx:"{b}: next",kmMore:"{b}: more",kmLess:"{b}: less",kmAfM:"Radio mute (AF)",kmVol:"Radio volume (AF)",kmPgm:"{b} (program)",kmTab:"{b} tab",kmMod:"{b} module",kmAuto:"AUTO (ALC guard)",kmTR:"Translator",kmRec:"Record RX",kmLog:"Quick log (call field)"});
  const f1=(k,b)=>lx(k).replace("{b}",b);
  // dostępny = radio go nie chowa (styl w elemencie lub wyżej) i nie jest wyszarzony; schowana zakładka nie przeszkadza
  const ok=e=>{if(!e||e.disabled)return false;for(let x=e;x;x=x.parentElement)if(x.style.display==="none")return false;return true};
  const click=q=>()=>{const e=document.querySelector(q);if(!ok(e))return false;e.click()};
  const next=(id,d,wrap)=>()=>{const b=[...$(id).children].filter(ok);if(!b.length)return false;
    const i=b.findIndex(x=>x.classList.contains("on"))+d;if(wrap||i>=0&&i<b.length)b[(i+b.length)%b.length].click()};
  const slide=(id,d)=>()=>{const e=$(id);if(!ok(e))return false;e.value=+e.value+d;e.dispatchEvent(new Event("input"));e.dispatchEvent(new Event("change"))};
  const width=d=>()=>{const e=$("widthSel"),i=e.selectedIndex+d;if(!ok(e)||!canTune()||!e.options.length)return false;if(i>=0&&i<e.options.length){e.selectedIndex=i;e.dispatchEvent(new Event("change"))}};
  // moduł: najpierw jego zakładka (z pytaniem o wyjście z innego modułu), potem ten sam przycisk „Włącz / Wyłącz moduł”
  const mod=(m,b)=>()=>{const go=()=>{if(paneVis(m))$(b).click()};if(paneVis(m))return go();
    const t=document.querySelector(`#emTabs [data-v="${m}"]`);if(!ok(t))return false;t.click();setTimeout(go,60)};
  const dig=(k,d)=>()=>window.digKey?digKey(k,d):false;
  // [id, nazwa, działanie, r = powtarzaj przy trzymaniu]
  const GROUPS=[
    ["kmGB",BANDS.map(b=>["b"+b[0],()=>f1("kmBd",b[0]),click(`#bandSeg [data-v="${b[0]}"]`)])],
    ["kmGM",[...$("modeSeg").children].map(b=>["m"+b.dataset.v,()=>b.textContent,click(`#modeSeg [data-v="${b.dataset.v}"]`)])],
    ["kmGR",[["swap",()=>"A⇄B",click("#xSV")],["atob",()=>"A→B",click("#xAB")],["split",()=>"SPLIT",click("#xST")],
      ["amp",()=>f1("kmNx","IPO / AMP"),next("paSeg",1,true)],["att",()=>f1("kmNx","ATT"),next("raSeg",1,true)],["agc",()=>f1("kmNx","AGC"),next("gtSeg",1,true)],
      ["rnb",()=>"NB",click("#xNB")],["rnr",()=>"DNR",click("#xNR")],["rbc",()=>"DNF",click("#xBC")],["nar",()=>"NAR",click("#xNA")],
      ["wd+",()=>f1("kmMore","WIDTH"),width(1),1],["wd-",()=>f1("kmLess","WIDTH"),width(-1),1],
      ["af+",()=>f1("kmMore",lx("kmVol")),slide("xAg0",3),1],["af-",()=>f1("kmLess",lx("kmVol")),slide("xAg0",-3),1],["afm",()=>lx("kmAfM"),click("#afMute0")]]],
    ["kmGS",[["center",()=>"CENTER",click('#scopeSeg [data-v="4"]')],["fix",()=>"FIX",click('#scopeSeg [data-v="A"]')],["hold",()=>"HOLD",click("#holdBtn")],["s3d",()=>"3D",click("#s3dBtn")],
      ["sp+",()=>f1("kmMore","SPAN"),next("spanSeg",1)],["sp-",()=>f1("kmLess","SPAN"),next("spanSeg",-1)],
      ["zm+",()=>f1("kmMore","Zoom"),click('#zoomSeg [data-v="in"]'),1],["zm-",()=>f1("kmLess","Zoom"),click('#zoomSeg [data-v="out"]'),1],
      ["peak",()=>"Peak Hold",()=>$("peakSeg").querySelector('[data-v="'+(P.peak==="off"?"10":"off")+'"]').click()]]],
    ["kmGA",[["mute",()=>f1("kmPgm",lx("mute")),click("#dMute")],["rnn",()=>f1("kmPgm","NR AI"),()=>toggleDsp("rnn")],["anf",()=>f1("kmPgm","ANF"),()=>toggleDsp("anf")],["nb",()=>f1("kmPgm","NB"),()=>toggleDsp("nb")],
      ["rec",()=>lx("kmRec"),click("#recBtn")],["trans",()=>lx("kmTR"),click("#trOpen")],["log",()=>lx("kmLog"),()=>$("lgCall").focus()]]],
    ["kmGE",[["lv+",()=>f1("kmMore",lx("digLv")),dig("lv",5),1],["lv-",()=>f1("kmLess",lx("digLv")),dig("lv",-5),1],["alcA",()=>lx("kmAuto"),dig("auto")],["alc+",()=>f1("kmMore",lx("digMax")),dig("max",5),1],["alc-",()=>f1("kmLess",lx("digMax")),dig("max",-5),1]]],
    ["kmGO",[["cw","cwOn"],["ft8","ft8On"],["ft4","ft8On"],["psk31","pskOn"],["rtty","rttyOn"],["sstv","sstvOn"],["fm","fmOn"],["wx","mtOn"]].map(([m,b])=>["o"+m,()=>f1("kmMod",m==="fm"?"FM 10 m":m==="wx"?"METEO":m.toUpperCase()),mod(m,b)])],
    ["kmGT",["dx","pskr","audio","tx","qmb","log"].map(t=>["t"+t,()=>f1("kmTab",t.toUpperCase()),click(`#sideTabs>[data-v="${t}"]`)])]];
  if(MODV)GROUPS.splice(5); // odczepione okno: bez zakładek, modułów i poziomu emisji cyfrowych (są w głównym)
  const ALL=GROUPS.flatMap(g=>g[1]),IDS=ALL.map(a=>a[0]),act=id=>ALL.find(a=>a[0]===id);let want="";
  const draw=()=>{const box=$("kmBox");if(!box)return;
    box.innerHTML=GROUPS.map(([g,l])=>`<tr><th colspan="3">${esc(lx(g))}</th></tr>`+l.map(a=>{const k=kmGet(P.keys,a[0]),w=want===a[0];
      return `<tr><td>${esc(a[1]())}</td><td><button class="btn sm${w?" warn":""}" data-a="${a[0]}">${esc(w?lx("kmPress"):k?kmName(k):lx("kmNone"))}</button></td><td>${k?`<button class="btn sm" data-x="${a[0]}">✕</button>`:""}</td></tr>`}).join("")).join("")};
  const set=(a,id)=>{P.keys=kmSet(P.keys,a,id);save();draw()};
  // kmGrab: trwa przypisywanie – klawisz idzie do tabeli, nie do programu (woła panel.js przed PTT)
  window.kmGrab=e=>{if(!want)return false;e.preventDefault();e.stopImmediatePropagation();
    if(e.key==="Escape"){want="";draw();return true}
    if(/^(Shift|Alt|AltGraph|Control|Meta|CapsLock)$/.test(e.key)||e.repeat)return true;
    const id=kmId(e),k=P.pttKey;if(!id){showToast(lx("kmBad"),true);return true}
    const used=k&&k.t==="key"&&k.code===e.code?lx("pttKey"):IDS.filter(a=>a!==want&&kmGet(P.keys,a)===id).map(a=>act(a)[1]())[0];
    if(used){showToast(lx("kmUsed").replace("{k}",()=>kmName(id)).replace("{f}",()=>used),true);return true}
    const a=want;want="";set(a,id);return true};
  // kmRun: skrót z tabeli; true = obsłużone
  window.kmRun=e=>{const id=kmId(e),a=id&&!document.getElementById("askDlg")&&act(kmFind(P.keys,IDS,id));if(!a)return false;
    e.preventDefault();if(e.repeat&&!a[3])return true;
    if(a[2]()===false)showToast(lx("kmNo").replace("{f}",()=>a[1]()),true);return true};
  // kmFree: klawisz właśnie został klawiszem PTT – znika ze skrótów
  window.kmFree=k=>{if(!k||k.t!=="key")return;const b=/^[A-Z]$/.test(k.name)?k.name:k.code;
    for(const a of IDS)if(kmGet(P.keys,a).replace(/Alt\+|Shift\+/g,"")===b)P.keys=kmSet(P.keys,a,"");save();draw()};
  window.kmList=()=>ALL.map(a=>[kmGet(P.keys,a[0]),a[1]()]).filter(x=>x[0]).map(x=>[kmName(x[0]),x[1]]); // do okna „?”
  window.kmDraw=()=>{want="";draw()};
  $("kmBox").addEventListener("click",e=>{const b=e.target.closest("button");if(!b)return;
    if(b.dataset.x){want="";set(b.dataset.x,"");return}
    want=want===b.dataset.a?"":b.dataset.a;draw();document.activeElement&&document.activeElement.blur()});
  document.addEventListener("pointerdown",e=>{if(want&&!e.target.closest("#kmBox")){want="";draw()}},true);
  window.addEventListener("blur",()=>{if(want){want="";draw()}});
  $("kmDef").onclick=()=>askYes(lx("kmDefQ"),()=>{P.keys={};save();kmDraw()});
  langHooks.push(()=>kmDraw());
}
