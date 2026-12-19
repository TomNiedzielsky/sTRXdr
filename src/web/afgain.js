// SPDX-License-Identifier: GPL-3.0-only
// Głośność radia (3.2.0) – suwaki AF w panelu „Odbiornik (radio)”, w procentach 0–100.
// Do radia kanon AG P1 P2: P1 0 MAIN / 1 SUB, P2 000–255 (FT-710, FTDX101, FT-891; Icom 14 01; Hamlib AF).
// Suwak SUB (AG1) tylko w radiu z odbiornikiem SUB (FTDX101D); MAIN/SUB niezależne od przycisku MAIN/SUB.
// Pokrętło w radiu: odpytywanie (pollSlow) przesuwa suwak za pokrętłem; ruch suwaka ustawia radio.
// Przeliczanie % ↔ 000–255: rfPct/rfRaw z rfsql.js. Grupa pokazuje się dopiero, gdy radio odpowie na odczyt.
"use strict";
if(typeof T!=="undefined"){
  Object.assign(T.pl,{afT:"Głośność radia (AF GAIN), M = MAIN, S = SUB. Pokrętło w radiu przesuwa suwak, suwak ustawia radio."});
  Object.assign(T.en,{afT:"Radio volume (AF GAIN), M = MAIN, S = SUB. The radio knob moves the slider, the slider sets the radio."});
}
if(typeof slider==="function"){
  slider("xAg0",v=>"AG0"+lvl3(rfRaw(v))+";");
  slider("xAg1",v=>"AG1"+lvl3(rfRaw(v))+";");
}
// afUpd: odpowiedzi radia (x.AG0 = "AG0nnn", x.AG1 = "AG1nnn") → suwaki i widoczność.
function afUpd(x,setR){
  const m=parseInt((x.AG0||"").slice(3),10),s=parseInt((x.AG1||"").slice(3),10);
  rfVis("afBox",!isNaN(m)||!isNaN(s));rfVis("afS",!isNaN(s));rfVis("afM",!isNaN(s));
  if(!isNaN(m))setR("xAg0",rfPct(m));
  if(!isNaN(s))setR("xAg1",rfPct(s));
}
if(typeof module!=="undefined")module.exports={afUpd};
