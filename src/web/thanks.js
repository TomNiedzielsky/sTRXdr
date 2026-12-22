// SPDX-License-Identifier: GPL-3.0-only
// 3.3.0 (prośba Tomka 21.12): słowo od autora z pytaniem o kawę – po instalacji i po aktualizacji do nieparzystej wersji
// (3.3, 3.5… – decyduje thanks.go), w języku programu.
// Tak = strona z kawą (coffeeURL z supporters.js: Polska / reszta świata) i Nie = spokój do następnej nieparzystej wersji (Config.Thanks, thanksCfg);
// Później = znów przy następnym uruchomieniu. Tylko główne okno na komputerze; czeka, aż zamkną się inne okna i skończy nadawanie.
// Test: testdata/thanks_test.js.
"use strict";
(()=>{
Object.assign(T.pl,{thHi:"Cześć!",thText:"sTRXdr tworzę i rozwijam jako całkowicie darmowy program: bez abonamentu, bez płatnej wersji „Pro” i bez zablokowanych funkcji. Chcę, żeby każdy krótkofalowiec mógł podłączyć swoje radio i wygodnie pracować na pasmach.\n\nZa programem stoi jednak mnóstwo czasu i prawdziwe koszty: serwery, narzędzia, testy i aktualizacje. Wszystko to opłacam z własnej kieszeni.\n\nJeśli sTRXdr przydaje się przy Twoim radiu, każda kawa naprawdę pomaga i przyspiesza pracę nad nowymi funkcjami. Program i tak zostaje darmowy dla wszystkich.\n\nDziękuję i do usłyszenia na pasmach!\n73, Tomek SQ9TN",thAsk:"Postawisz mi kawę?",thYes:"Tak",thNo:"Nie",thLater:"Później"});
Object.assign(T.en,{thHi:"Hi!",thText:"I build and maintain sTRXdr as a completely free program: no subscriptions, no paid “Pro” version and no locked features. I want any ham to be able to plug in their transceiver and enjoy the bands.\n\nBehind the scenes it takes a huge amount of time and real money: servers, development tools, testing and updates. I cover all of that out of my own pocket.\n\nIf sTRXdr has earned a spot in your shack, every coffee genuinely helps and speeds up work on new features. Either way, the program stays free for everyone.\n\nHuge thanks, and see you on the bands!\n73, Tom SQ9TN",thAsk:"Will you buy me a coffee?",thYes:"Yes",thNo:"No",thLater:"Later"});
const KEY="sTRXdr-thanks"; // sessionStorage: w tym uruchomieniu już pokazane (strona bywa przeładowana)
let timer=0,calm=0;
function show(){sessionStorage.setItem(KEY,"1");
  const w=document.createElement("div");w.id="thanks";w.className="modal on";w.style.zIndex="85";
  w.innerHTML=`<div class="mbox" tabindex="-1" style="width:min(44em,96%);height:auto;max-width:none;max-height:none;overflow:visible;min-width:0;min-height:0;resize:none;display:block;padding:1.4em 1.7em;outline:none">`+
    `<div style="font-size:1.45em;font-weight:700;margin-bottom:.4em">☕ <span data-k="thHi"></span></div><div data-k="thText" style="white-space:pre-line;line-height:1.5"></div>`+
    `<div data-k="thAsk" style="font-size:1.15em;font-weight:700;margin:1em 0 .7em"></div><div style="display:flex;flex-wrap:wrap;gap:10px">`+
    `<button class="btn on" data-a="yes" data-k="thYes" style="font-size:1em"></button><button class="btn" data-a="no" data-k="thNo" style="font-size:1em"></button><span style="flex:1"></span><button class="btn" data-a="later" data-k="thLater" style="font-size:1em"></button></div></div>`;
  const text=()=>w.querySelectorAll("[data-k]").forEach(e=>{e.textContent=lx(e.dataset.k)});
  // cały tekst z przyciskami zawsze widoczny, bez przewijania (prośba Tomka): na małym oknie maleje czcionka
  const fit=()=>{const b=w.firstChild;for(let f=16;f>=7;f-=.5){b.style.fontSize=f+"px";const q=b.getBoundingClientRect();if(q.height<=innerHeight*.97)break}};
  langHooks.push(()=>{text();fit()});addEventListener("resize",fit);
  const end=a=>{if(a!=="later")send({cmd:"thanksCfg",value:a});if(a==="yes"){coffeeHit("okno");send({cmd:"openUrl",value:coffeeURL(P.lang)})}w.remove();removeEventListener("resize",fit)};
  w.onclick=e=>{const a=e.target.dataset.a;if(a)end(a)}; // kliknięcie obok okienka nic nie robi
  w.onkeydown=e=>{e.stopPropagation();if(e.key==="Escape")end("later")};
  document.body.appendChild(w);text();fit();w.firstChild.focus()} // fokus na okienku, nie na „Tak” – spacja (PTT) niczego nie wybierze
// pokaż, gdy przez 3 s nic innego nie jest otwarte (kreator, Ustawienia, „Co nowego”) i radio nie nadaje
function wait(){clearInterval(timer);timer=setInterval(()=>{calm=document.querySelector(".modal.on")||rig&&rig.tx>0?0:calm+1;if(calm>=3){clearInterval(timer);show()}},1000)}
const om=window.onMsg;window.onMsg=m=>{om&&om(m);if(m.type!=="config"||!m.config||m.config.thanks!==true||MODV||timer||sessionStorage.getItem(KEY))return;wait()};
})();
