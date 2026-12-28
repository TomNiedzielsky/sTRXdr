// SPDX-License-Identifier: GPL-3.0-only
// Pogoda (CW QSO) sama z lokatora (3.6): ptaszek w Ustawienia → Stacja i QRZ. Dane: weather.go. Test: testdata/wxauto_test.js.
"use strict";
const wxUse=(st,now)=>st.wxAuto?now||"":st.wx||""; // co asystent CW poda jako WX; brak świeżej pogody = nic
const wxKeep=(auto,field,st)=>auto?st.wx||"":field.trim().toUpperCase(); // przy automacie ręczny wpis zostaje w ustawieniach
if(typeof module!=="undefined")module.exports={wxUse,wxKeep};
else{
Object.assign(T.pl,{waOn:"automatycznie z mojego lokatora",waOnT:"Program sam wpisuje pogodę i odświeża ją co godzinę. Serwis Open-Meteo.com dostaje przybliżone położenie z lokatora, bez znaku.",waLoad:"pobieram…"});
Object.assign(T.en,{waOn:"automatically from my locator",waOnT:"The program fills in the weather and refreshes it every hour. Open-Meteo.com receives an approximate position from the locator, without the call sign.",waLoad:"loading…"});
window.wxNow="";
window.wxFill=()=>{const a=$("stWxA").checked,st=(serverCfg&&serverCfg.station)||{},f=$("stWx");
  if(f.disabled||a||document.activeElement!==f)f.value=a?wxNow:st.wx||"";f.disabled=a;f.placeholder=a?lx("waLoad"):"SUNNY 5C"};
$("stWxA").onchange=wxFill;
const om=window.onMsg;window.onMsg=m=>{om&&om(m);
  if(m.type==="config"&&m.config){wxNow=m.config.wxNow||"";$("stWxA").checked=!!(m.config.station&&m.config.station.wxAuto);setTimeout(wxFill,0)}
  else if(m.type==="wx"){wxNow=m.wx||"";wxFill();if(window.cwQsoRender)cwQsoRender()}};
}
