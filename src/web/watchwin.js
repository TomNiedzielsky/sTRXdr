// SPDX-License-Identifier: GPL-3.0-only
// Okno „Polowanie” 🎯, zakładka Znaki (kraje: huntwin.js) (3.6, pomysł Tomka 28.12.2026): wiersze znak + komentarz i pole do wklejenia całej listy naraz.
// watchWin(lista, komentarze, zapisz) – zapisz(lista, komentarze) po „Zapisz”. Powtórzony znak zostaje raz.
// Powiadomienia: watch.js, serwer: watch.go. Test: testdata/watch_test.js.
"use strict";
const WT_MAX=200, // tyle samo w watch.go
  WT_OK=/^(?=.*[A-Z0-9])[A-Z0-9/]{2,14}\*?$/, // co przyjmuje serwer
  WT_PART=/^(?:\d?[A-Z]{1,3}|[A-Z]\d|\d{1,3}[A-Z]{2})\d{1,4}[A-Z]{1,5}$|^\d{1,3}[A-Z]{2}\d{2,4}$/;
// czy słowo wygląda na znak (SQ9TN, 3Y0J, SN100PZK, SQ9TN/P, 161AT101) albo początek z gwiazdką (3Y*)
const wtIsCall=w=>WT_OK.test(w)&&(w.endsWith("*")||w.split("/").some(p=>WT_PART.test(p)));
// wklejony tekst → {rows:[[znak,komentarz]],skip:[pominięte]}. W wierszu: same znaki albo „znak komentarz”.
function wtParse(text){
  const rows=[],skip=[],up=s=>s.toUpperCase();
  for(const line of String(text||"").split(/\r?\n/)){
    const parts=line.split(/[,;\t]+/).map(s=>s.trim()).filter(Boolean);if(!parts.length)continue;
    const one=s=>{const w=s.split(/\s+/);if(w.every(x=>wtIsCall(up(x)))){for(const x of w)rows.push([up(x),""]);return}
      if(wtIsCall(up(w[0])))rows.push([up(w[0]),s.slice(w[0].length).replace(/^[\s\-–—:=]+/,"").trim()]);else skip.push(s)};
    // przecinki rozdzielają znaki tylko wtedy, gdy za każdym stoi znak; inaczej należą do komentarza
    if(parts.length>1&&!parts.every(p=>wtIsCall(up(p.split(/\s+/)[0])))&&wtIsCall(up(parts[0].split(/\s+/)[0]))){
      const w=parts[0].split(/\s+/);rows.push([up(w[0]),[w.slice(1).join(" "),...parts.slice(1)].filter(Boolean).join(", ")])}
    else parts.forEach(one)}
  return {rows,skip}}
// każdy znak raz; pierwszy niepusty komentarz zostaje
function wtMerge(rows){const m=new Map();
  for(const [c0,n0] of rows){const c=String(c0).trim().toUpperCase(),n=String(n0||"").trim();if(!c&&!n)continue;if(!m.get(c))m.set(c,n)}
  return [...m]}
const wtSort=rows=>rows.slice().sort((a,b)=>a[0]<b[0]?-1:a[0]>b[0]?1:0);
if(typeof module!=="undefined")module.exports={WT_MAX,wtIsCall,wtParse,wtMerge,wtSort};
else{
Object.assign(T.pl,{wtH:"Powiadom, gdy znak pojawi się w Clusterze. Gwiazdka = początek znaku, np. 3Y*. Pusta lista = wyłączone.",wtCall:"Znak",wtNote:"Komentarz (pokaże się w powiadomieniu)",wtAdd:"+ Dodaj wiersz",wtBulk:"Wklej całą listę",wtBulkP:"Znaki po przecinku, spacji albo każdy w osobnym wierszu. Komentarz wpisz za znakiem, np.:\n3Y0J Bouvet, wyprawa\nSP9AGB Arek",wtBulkB:"Rozłóż na wiersze",wtSkip:"Pominięte (to nie są znaki): {x}",wtMax:"Na liście może być najwyżej {n} znaków.",wtBad:"Popraw zaznaczone znaki.",wtSave:"Zapisz",wtCancel:"Anuluj",wtDel:"Usuń"});
Object.assign(T.en,{wtH:"Notify when a call appears in the Cluster. Asterisk = start of a call, e.g. 3Y*. Empty list = off.",wtCall:"Call",wtNote:"Comment (shown in the notification)",wtAdd:"+ Add row",wtBulk:"Paste a whole list",wtBulkP:"Calls separated by commas, spaces or one per line. Put a comment after the call, e.g.:\n3Y0J Bouvet, expedition\nSP9AGB Arek",wtBulkB:"Split into rows",wtSkip:"Skipped (not calls): {x}",wtMax:"The list can hold at most {n} calls.",wtBad:"Correct the marked calls.",wtSave:"Save",wtCancel:"Cancel",wtDel:"Delete"});
{const st=document.createElement("style");
st.textContent="#wtWin .mbox{width:min(620px,94vw);max-height:88vh;display:flex;flex-direction:column;gap:8px;overflow:hidden}#wtWin .mhead{font-weight:bold}#wtTabs{align-self:flex-start;flex:none}#wtP1,#wtP2{display:flex;flex-direction:column;gap:8px;min-height:0;flex:1 1 auto}#wtWin .hint{margin:0}"+
  "#wtRows{overflow:auto;min-height:60px;flex:1 1 auto}.wtr{display:grid;grid-template-columns:150px 1fr 30px;gap:6px;margin-bottom:5px}.wtr input,#wtBulk{box-sizing:border-box;width:100%;min-width:0}.wtr .c{text-transform:uppercase}.wtr input.bad{border-color:#ff5a4d}"+
  "#wtBulk{height:84px;resize:none;font:inherit;background:var(--panel2);color:var(--txt);border:1px solid var(--line);border-radius:5px;padding:6px 8px}#wtWin .foot{display:flex;gap:8px;align-items:center}#wtMsg{flex:1;color:#ff8f7a;overflow-wrap:anywhere}";
document.head.appendChild(st)}
window.watchWin=(list,notes,save)=>{
  const old=$("wtWin");if(old)old.remove();notes=notes||{};
  const w=document.createElement("div");w.id="wtWin";w.className="modal on";w.style.zIndex="90";
  w.innerHTML=`<div class="mbox"><div class="mhead">${esc(lx("wtBtn"))}</div><div class="seg sm" id="wtTabs"><button data-t="1" class="on">${esc(lx("huCalls"))}</button><button data-t="2">${esc(lx("huDx"))}</button></div><div id="wtP1"><p class="hint">${esc(lx("wtH"))}</p><div id="wtRows"></div>`+
    `<div><button class="btn sm" id="wtAddB">${esc(lx("wtAdd"))}</button></div><b>${esc(lx("wtBulk"))}</b><textarea id="wtBulk" spellcheck="false"></textarea>`+
    `<div class="foot"><button class="btn sm" id="wtBulkB">${esc(lx("wtBulkB"))}</button><span id="wtMsg"></span><button class="btn sm" id="wtNo">${esc(lx("wtCancel"))}</button><button class="btn sm on" id="wtOk">${esc(lx("wtSave"))}</button></div></div><div id="wtP2" style="display:none"></div></div>`;
  document.body.appendChild(w);const box=$("wtRows"),bulk=$("wtBulk"),msg=t=>{$("wtMsg").textContent=t||""};bulk.placeholder=lx("wtBulkP");
  const add=(c,n)=>{const r=document.createElement("div");r.className="wtr";
    r.innerHTML=`<input type="text" class="c" maxlength="15" spellcheck="false"><input type="text" class="n" maxlength="60"><button class="btn sm">✕</button>`;
    const [a,b,x]=r.children;a.value=c||"";b.value=n||"";a.placeholder=lx("wtCall");b.placeholder=lx("wtNote");x.title=lx("wtDel");x.onclick=()=>r.remove();a.oninput=()=>a.classList.remove("bad");box.appendChild(r);return a};
  const read=()=>[...box.children].map(r=>[r.children[0].value,r.children[1].value]);
  const show=rows=>{box.innerHTML="";for(const [c,n] of rows)add(c,n);if(!rows.length)add()};
  // wklejone znaki → wiersze (po kolei alfabetycznie); zwraca false, gdy coś trzeba poprawić
  const take=()=>{if(!bulk.value.trim())return true;const p=wtParse(bulk.value);if(p.rows.length)show(wtSort(wtMerge([...read(),...p.rows])));
    bulk.value=p.skip.join("\n");msg(p.skip.length?lx("wtSkip").replace("{x}",p.skip.slice(0,3).join(", ")+(p.skip.length>3?" …":"")):"");return !p.skip.length};
  const state=()=>JSON.stringify([read(),bulk.value]);
  show(list.map(c=>[c,notes[c]]));const first=state(),end=()=>w.remove();
  $("wtTabs").onclick=e=>{const t=e.target.dataset.t;if(!t)return;for(const b of $("wtTabs").children)b.classList.toggle("on",b.dataset.t===t);
    $("wtP1").style.display=t==="1"?"":"none";$("wtP2").style.display=t==="2"?"":"none";if(t==="2")huntPane($("wtP2"),quit)}; // kraje: huntwin.js
  $("wtAddB").onclick=()=>{const a=add();a.scrollIntoView({block:"nearest"});a.focus()};
  $("wtBulkB").onclick=take;$("wtNo").onclick=end;
  $("wtOk").onclick=()=>{msg();if(!take())return;const m=wtMerge(read());
    let bad=0;for(const r of box.children){const a=r.children[0],b=(a.value.trim()||r.children[1].value.trim())&&!WT_OK.test(a.value.trim().toUpperCase());a.classList.toggle("bad",!!b);if(b)bad++}
    if(bad){msg(lx("wtBad"));return}
    if(m.length>WT_MAX){msg(lx("wtMax").replace("{n}",WT_MAX));return}
    save(m.map(r=>r[0]),Object.fromEntries(m.filter(r=>r[1])));end()};
  // klik obok i Esc zamykają tylko okno bez zmian – wklejona lista nie zginie przez przypadek
  const quit=()=>{if(state()===first)end()};bgClick(w,quit);winDrag(w.querySelector(".mbox"),".mhead");
  w.addEventListener("keyup",e=>e.stopPropagation()); // spacja w polu to nie PTT
  w.addEventListener("keydown",e=>{e.stopPropagation();if(e.key==="Escape"){e.preventDefault();quit()}else if(e.key==="Enter"&&e.target.matches(".wtr input")){e.preventDefault();$("wtAddB").click()}});
  const l=box.lastElementChild;if(l&&!l.children[0].value)l.children[0].focus();return w};
}
