// SPDX-License-Identifier: GPL-3.0-only
// RF GAIN / SQL radia (3.2.0) – 19.12 (decyzja Tomka): JEDEN suwak „RF/SQL” na całą szerokość w panelu Odbiornik.
// W wielu radiach to jedna gałka (FT-710: menu RF/SQL VR = RF / SQL / SQL tylko w FM), a programu nie obchodzi menu:
// suwak idzie za tym, co ostatnio zmieniło się w radiu (RG0 albo SQ0 z odpytywania), i ustawia to samo. Na start RF.
// Do radia kanon FT-710: RG0 000–255, SQ0 000–100 (sterownik przelicza na zakres radia). Pokazuje się, gdy radio poda wartość.
// Wspólne z afgain.js (ładowany wcześniej): rfPct, rfRaw, lvl3, rfVis.
"use strict";
if(typeof T!=="undefined"){
  Object.assign(T.pl,{rsqT:"Gałka RF/SQL radia: suwak idzie za tym, czym kręcisz w radiu (RF Gain albo SQL – zależnie od menu radia), i ustawia to samo."});
  Object.assign(T.en,{rsqT:"Radio RF/SQL knob: the slider follows what you turn on the radio (RF Gain or SQL – depending on the radio menu) and sets the same."});
}
// rsqPick: która gałka jest „w ręku” – poprzednie i obecne odczyty {rg, sq} (NaN = brak), last = "RG" | "SQ"
function rsqPick(prev,cur,last){
  const ch=k=>!isNaN(cur[k])&&!isNaN(prev[k])&&cur[k]!==prev[k];
  if(ch("sq")&&!ch("rg"))return "SQ";
  if(ch("rg"))return "RG";
  if(isNaN(cur.rg)&&!isNaN(cur.sq))return "SQ"; // radio bez RF GAIN
  return last||"RG";
}
let rsqLast="RG",rsqPrev={rg:NaN,sq:NaN};
if(typeof slider==="function")
  slider("xRsq",v=>rsqLast==="SQ"?"SQ0"+lvl3(Math.min(Math.max(v,0),100))+";":"RG0"+lvl3(rfRaw(v))+";");
// rfsqlUpd: odpowiedzi radia (x.RG0 = "RG0nnn", x.SQ0 = "SQ0nnn") → jeden suwak (%), podpis z tym, co steruje
function rfsqlUpd(x,setR){
  const cur={rg:parseInt((x.RG0||"").slice(3),10),sq:parseInt((x.SQ0||"").slice(3),10)};
  rsqLast=rsqPick(rsqPrev,cur,rsqLast);rsqPrev=cur;
  rfVis("rxRS",!isNaN(cur.rg)||!isNaN(cur.sq));
  const b=document.getElementById("rsqLbl");if(b)b.title=rsqLast==="SQ"?"SQL":"RF Gain";
  const v=rsqLast==="SQ"?cur.sq:(isNaN(cur.rg)?NaN:rfPct(cur.rg));
  if(!isNaN(v))setR("xRsq",v);
}
if(typeof module!=="undefined")module.exports={rsqPick,rfsqlUpd};
