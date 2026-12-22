// SPDX-License-Identifier: GPL-3.0-only
// 3.0.5: anonimowe statystyki (stats.go) – przełącznik w zakładce Wersja i jednorazowa informacja z przyciskiem „Wyłącz”.
(function(){
Object.assign(T.pl,{stOpt:"Anonimowe statystyki użycia",stHint:"Raz na dobę: losowy numer instalacji, wersja programu, system, model radia, kraj i informacja o awarii. Do tego kliknięcie w kawę (samo kliknięcie, miejsce i kraj). Bez znaku, lokatora i adresu IP. Pomaga zdecydować, co rozwijać.",
  stNote:"sTRXdr raz na dobę wysyła anonimowe statystyki (wersja, system, model radia, kraj, awarie) – bez znaku i danych osobowych. Pomaga to rozwijać program. Zmienisz to w Ustawienia → Wersja.",stOff:"Wyłącz",stOk:"OK",stOffDone:"Statystyki wyłączone."});
Object.assign(T.en,{stOpt:"Anonymous usage statistics",stHint:"Once a day: a random installation number, program version, system, radio model, country and a crash flag. Also a click on the coffee link (just the click, its place and the country). No call sign, locator or IP address. It helps decide what to develop.",
  stNote:"Once a day sTRXdr sends anonymous statistics (version, system, radio model, country, crashes) – no call sign and no personal data. It helps develop the program. You can change it in Settings → Version.",stOff:"Turn off",stOk:"OK",stOffDone:"Statistics turned off."});
let shown=false;
const set=v=>send({cmd:"statsCfg",stats:v});
$("stOpt").onchange=()=>set({off:!$("stOpt").checked,seen:true});
function notice(){shown=true;const d=document.createElement("div");d.id="stNote";
  d.innerHTML=`<span>${esc(lx("stNote"))}</span><div class="row"><button class="btn sm" data-a="ok">${esc(lx("stOk"))}</button><button class="btn sm" data-a="off">${esc(lx("stOff"))}</button></div>`;
  d.onclick=e=>{const a=e.target.dataset.a;if(!a)return;set(a==="off"?{off:true,seen:true}:{seen:true});if(a==="off")showToast(lx("stOffDone"));d.remove()};
  $("toast").appendChild(d)}
const om=window.onMsg;window.onMsg=m=>{om&&om(m);if(m.type!=="config"||!m.config||!m.config.stats)return;const s=m.config.stats;
  $("stOpt").checked=!s.off;if(!s.seen&&!s.off&&!shown&&!MODV)notice()};
})();
