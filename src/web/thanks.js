// SPDX-License-Identifier: GPL-3.0-only
// Okno powitalne wersji: na górze nowości i kontakt (treść: news.js), niżej słowo od autora z pytaniem o kawę. Po instalacji
// i po każdej aktualizacji (decyzja Tomka 28.12.2026; kiedy – thanks.go), w języku programu.
// Tak = strona z kawą (coffeeURL z supporters.js: Polska / reszta świata) i Nie = spokój do następnej wersji (Config.Thanks, thanksCfg);
// Później = znów przy następnym uruchomieniu. Tylko główne okno na komputerze; czeka, aż zamkną się inne okna i skończy nadawanie.
// Test: testdata/thanks_test.js.
"use strict";
(()=>{
Object.assign(T.pl,{thText:"sTRXdr jest i pozostanie darmowy: bez abonamentu i bez płatnej wersji „Pro”. Serwery, narzędzia i testy opłacam z własnej kieszeni, dlatego każda kawa naprawdę pomaga rozwijać program.\n\nDziękuję i do usłyszenia na pasmach! 73, Tomek SQ9TN",thAsk:"Postawisz mi kawę?",thYes:"Tak",thNo:"Nie",thLater:"Później"});
Object.assign(T.en,{thText:"sTRXdr is and will stay free: no subscription and no paid “Pro” version. I pay for the servers, tools and testing out of my own pocket, so every coffee really helps the program grow.\n\nThank you, and see you on the bands! 73, Tom SQ9TN",thAsk:"Will you buy me a coffee?",thYes:"Yes",thNo:"No",thLater:"Later"});
const KEY="sTRXdr-thanks"; // sessionStorage: w tym uruchomieniu już pokazane (strona bywa przeładowana)
let timer=0,calm=0,ver="";
function show(){sessionStorage.setItem(KEY,"1");
  const w=document.createElement("div");w.id="thanks";w.className="modal on";w.style.zIndex="85";
  w.innerHTML=`<div class="mbox" tabindex="-1" style="width:min(50em,96%);height:auto;max-width:none;max-height:none;overflow:visible;min-width:0;min-height:0;resize:none;display:block;padding:1.4em 1.7em;outline:none">`+
    `<div data-n="h" style="font-size:1.45em;font-weight:700"></div><ul data-n="n" style="margin:.6em 0 .9em;padding-inline-start:1.3em;line-height:1.5"></ul>`+
    `<div style="line-height:1.5"><span data-n="c"></span> <a href="#" data-a="mail" dir="ltr" style="color:var(--amber);font-weight:700;user-select:text"></a></div>`+
    `<div style="margin-top:1.1em;padding:1em 1.2em 1.1em;border:2px solid var(--amber);border-radius:12px;background:color-mix(in srgb,var(--amber) 12%,transparent)">`+ // prośba o kawę dobrze widoczna (Tomek 30.12.2026)
    `<div style="font-size:1.6em;font-weight:700;color:var(--amber);margin-bottom:.45em">☕ <span data-k="thAsk"></span></div><div data-k="thText" style="white-space:pre-line;line-height:1.5"></div>`+
    `<div style="display:flex;flex-wrap:wrap;gap:10px;margin-top:1em">`+
    `<button class="btn on" data-a="yes" data-k="thYes" style="font-size:1.25em;padding:.45em 2.2em"></button><button class="btn" data-a="no" data-k="thNo" style="font-size:1em"></button><span style="flex:1"></span><button class="btn" data-a="later" data-k="thLater" style="font-size:1em"></button></div></div></div>`;
  const text=()=>{w.querySelectorAll("[data-k]").forEach(e=>{e.textContent=lx(e.dataset.k)});
    const n=NEWS.t[P.lang]||NEWS.t.en;w.querySelectorAll("[data-n]").forEach(e=>{const k=e.dataset.n;
      if(k==="n")e.replaceChildren(...n.n.map(x=>{const l=document.createElement("li");l.textContent=x;return l}));else e.textContent=n[k].replace("{v}",ver)});
    w.querySelectorAll("a").forEach(e=>{e.textContent=NEWS.mail})};
  // cały tekst z przyciskami zawsze widoczny, bez przewijania (prośba Tomka): na małym oknie maleje czcionka
  const fit=()=>{const b=w.firstChild;for(let f=16;f>=7;f-=.5){b.style.fontSize=f+"px";const q=b.getBoundingClientRect();if(q.height<=innerHeight*.97)break}};
  langHooks.push(()=>{text();fit()});addEventListener("resize",fit);
  const end=a=>{if(a!=="later")send({cmd:"thanksCfg",value:a});if(a==="yes"){coffeeHit("okno");send({cmd:"openUrl",value:coffeeURL(P.lang)})}w.remove();removeEventListener("resize",fit)};
  w.onclick=e=>{const a=e.target.dataset.a;if(a==="mail"){e.preventDefault();location.href="mailto:"+NEWS.mail+"?subject="+encodeURIComponent("sTRXdr "+ver)}else if(a)end(a)}; // kliknięcie obok okienka nic nie robi
  w.onkeydown=e=>{e.stopPropagation();if(e.key==="Escape")end("later")};
  document.body.appendChild(w);text();fit();w.firstChild.focus()} // fokus na okienku, nie na „Tak” – spacja (PTT) niczego nie wybierze
// pokaż, gdy przez 3 s nic innego nie jest otwarte (kreator, Ustawienia, „Co nowego”) i radio nie nadaje
function wait(){clearInterval(timer);timer=setInterval(()=>{calm=document.querySelector(".modal.on")||rig&&rig.tx>0?0:calm+1;if(calm>=3){clearInterval(timer);show()}},1000)}
const om=window.onMsg;window.onMsg=m=>{om&&om(m);if(m.type!=="config"||!m.config||m.config.thanks!==true||MODV||timer||sessionStorage.getItem(KEY))return;ver=m.config.version||"";wait()};
})();
