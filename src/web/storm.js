// SPDX-License-Identifier: GPL-3.0-only
// Ostrzeżenie o możliwej burzy z prognozy (Tomek 1.01.2027): okienko u góry razem z powiadomieniami Polowania (watch.js), stoi do zamknięcia ✕.
// Ptaszek: Ustawienia → Stacja i QRZ, domyślnie włączony. Serwer: storm.go. Test: testdata/storm_test.js.
"use strict";
// stormText: t = teksty {st, stNow}; godzina lokalna komputera; burza trwająca albo za mniej niż 10 minut = „teraz”
const stormText=(t,at,now)=>{const d=new Date(at),p=n=>String(n).padStart(2,"0");return at-now<600000?t.stNow:t.st.replace("{t}",p(d.getHours())+":"+p(d.getMinutes()))};
if(typeof module!=="undefined")module.exports={stormText};
else{
Object.assign(T.pl,{stormT:"⚡ Możliwa burza w okolicy ok. {t} (prognoza). Pomyśl o odłączeniu anteny.",stormN:"⚡ Możliwa burza w okolicy teraz (prognoza). Pomyśl o odłączeniu anteny.",
  stOn:"ostrzegaj, gdy zbliża się burza",stOnT:"Co 15 minut program sprawdza prognozę na 2 godziny dla Twojego lokatora i okolicy. To tylko prognoza: burza może przyjść bez ostrzeżenia. Serwis Open-Meteo.com dostaje przybliżone położenie z lokatora, bez znaku."});
Object.assign(T.en,{stormT:"⚡ Possible thunderstorm nearby around {t} (forecast). Consider disconnecting the antenna.",stormN:"⚡ Possible thunderstorm nearby now (forecast). Consider disconnecting the antenna.",
  stOn:"warn me when a thunderstorm is coming",stOnT:"Every 15 minutes the program checks the 2-hour forecast for your locator and its surroundings. It is only a forecast: a storm may come without a warning. Open-Meteo.com receives an approximate position from the locator, without the call sign."});
let seen=0;
const show=at=>{if(!at||at===seen||typeof MODV!=="undefined"&&MODV)return;seen=at;
  WATCH.box(stormText({st:lx("stormT"),stNow:lx("stormN")},at,Date.now())).classList.add("storm")};
const om=window.onMsg;window.onMsg=m=>{om&&om(m);
  if(m.type==="storm")show(m.at);
  else if(m.type==="config"&&m.config){$("stStorm").checked=!(m.config.station&&m.config.station.stormOff);show(m.config.stormAt)}};
}
