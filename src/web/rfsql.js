// RF GAIN i SQL radia (3.2.0) – suwaki w zakładce AUDIO, w procentach 0–100.
// Do radia kanon FT-710: RG0 000–255, SQ0 000–100 (sterownik przelicza na zakres radia).
// Wiersz pojawia się dopiero, gdy radio odpowie na odczyt – radio bez tej funkcji go nie pokazuje.
// Pokrętło w radiu: wygrywa ostatnia zmiana; odpytywanie (pollSlow) przesuwa suwak za pokrętłem.
"use strict";
const rfPct=rg=>Math.round(rg*100/255);
const rfRaw=p=>Math.round(Math.min(Math.max(p,0),100)*255/100);
const lvl3=v=>String(v).padStart(3,"0");
const rfVis=(id,on)=>{const e=document.getElementById(id);if(e)e.style.display=on?"":"none"};
if(typeof slider==="function"){
  slider("xRfg",v=>"RG0"+lvl3(rfRaw(v))+";","xRfgV");
  slider("xSql",v=>"SQ0"+lvl3(Math.min(Math.max(v,0),100))+";","xSqlV");
}
// rfsqlUpd: odpowiedzi radia (x.RG0 = "RG0nnn", x.SQ0 = "SQ0nnn") → suwaki i widoczność wierszy.
function rfsqlUpd(x,setR){
  const rg=parseInt((x.RG0||"").slice(3),10),sq=parseInt((x.SQ0||"").slice(3),10);
  rfVis("l-rfg",!isNaN(rg));rfVis("l-sql",!isNaN(sq));rfVis("d-rfsql",!isNaN(rg)||!isNaN(sq));
  if(!isNaN(rg))setR("xRfg",rfPct(rg),"xRfgV");
  if(!isNaN(sq))setR("xSql",sq,"xSqlV");
}
if(typeof module!=="undefined")module.exports={rfPct,rfRaw,rfsqlUpd};
