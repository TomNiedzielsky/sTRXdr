// SPDX-License-Identifier: GPL-3.0-only
// Pola logu na środku ekranu (P.logMid, Ustawienia → Wygląd, domyślnie wł. – decyzja Tomka 1.01.2027; życzenie Jerzego SP7ISV do zawodów).
// Dwa wiersze: A = to, co potrzebne przy każdej łączności (znak, raporty, numery, Zapisz, Wyczyść), B = reszta; rotor i dane stacji obok
// duplikatów; lista ostatnich łączności po lewej na całą wysokość paska. Pola są naprawdę przenoszone (nie sam CSS), żeby klawisz Tab szedł w tej samej kolejności, co na ekranie.
// Znak stoi przy lewej krawędzi, równo nad Imieniem (Tomek 2.01.2027); dane stacji (lkInfo) obok duplikatów, gdzie jest wolne miejsce, a na końcu tego wiersza Eksport (pod QRZ i Spot; węższe pola = szersza lista łączności).
// Spacja w polu ZNAK = od razu „Nr R” (jak w programach do zawodów). Po wyłączeniu wszystko wraca na dawne miejsce.
// Układ: body.logmid w v1.css. Test: testdata/logmid_test.js.
"use strict";
const LM_A=["lgCall","lgRs","lgRr","lgEs","lgEr","lgAdd","lgClr"],LM_B=["lgName","lgQth","lgNote","ctSel","lgQrz","lgSpot"];
if(typeof module!=="undefined")module.exports={LM_A,LM_B};
if(typeof document!=="undefined"){
  Object.assign(T.pl,{logMid:"Pokaż pola logu na środku",logMidD:"(znak, raporty, numery i „Zapisz QSO” razem na środku ekranu, wygodne w zawodach; spacja w polu Znak = Nr R)"});
  Object.assign(T.en,{logMid:"Show log fields in the centre",logMidD:"(call, reports, serials and “Log QSO” together in the middle of the screen, handy in contests; space in the Call field = Nr R)"});
  const c=$("optLogMid"),rows=["lgA","lgB"].map(k=>{const d=document.createElement("div");d.className=k;return d});
  let back=null; // dawny układ: [rodzic, jego zawartość po kolei]
  const own=id=>{const e=$(id);return e&&(e.closest("label")||e)}; // pole razem ze swoim podpisem
  const move=()=>{
    const old=document.querySelector(".lgrow"),dup=document.querySelector(".lgdupw");
    const plan=[[LM_A,rows[0]],[LM_B,rows[1]],[["lkInfo","rotBox","lgExp"],dup]].map(([ids,to])=>[ids.map(own).filter(Boolean),to]);
    const m=$("logMini");back=[...new Set([...plan.flatMap(([es])=>es),m].map(e=>e.parentNode))].map(p=>[p,[...p.childNodes]]);
    old.after(...rows);for(const [es,to] of plan)to.append(...es);$("logbar").prepend(m);
  };
  const undo=()=>{rows.forEach(r=>r.remove());for(const [p,kids] of back)p.append(...kids);back=null};
  const put=()=>{const on=!!P.logMid;c.checked=on;document.body.classList.toggle("logmid",on);if(on!==!!back)on?move():undo()};
  c.onchange=()=>{P.logMid=c.checked;save();put();renderMiniLog();window.applyLayout&&applyLayout()};
  $("lgCall").addEventListener("keydown",e=>{if(back&&e.key===" "){e.preventDefault();if(!e.repeat){$("lgEr").focus();$("lgEr").select()}}});
  {const o=window.applyThemeMix;window.applyThemeMix=function(){o();put()}} // ustawienia wczytane z programu
  put();
}
