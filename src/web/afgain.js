// SPDX-License-Identifier: GPL-3.0-only
// Głośność radia (3.2.0) – suwaki AF w panelu „Odbiornik (radio)”, w procentach 0–100.
// Do radia kanon AG P1 P2: P1 0 MAIN / 1 SUB, P2 000–255 (FT-710, FTDX101, FT-891; Icom 14 01; Hamlib AF).
// Suwak SUB (AG1) tylko w radiu z odbiornikiem SUB (FTDX101D); MAIN/SUB niezależne od przycisku MAIN/SUB.
// Pokrętło w radiu: odpytywanie (pollSlow) przesuwa suwak za pokrętłem; ruch suwaka ustawia radio.
// Przeliczanie % ↔ 000–255: rfPct/rfRaw (19.12: przeniesione z usuniętego rfsql.js – suwaki RF/SQL wyrzucone, decyzja Tomka).
// Grupa pokazuje się dopiero, gdy radio odpowie na odczyt.
// 19.12 (prośba Tomka): guzik przed suwakiem jak NB/DNR – wciśnięcie wycisza (AF = 0, ta sama komenda AG),
// ponowne przywraca zapamiętaną głośność. Guzik świeci, gdy głośność = 0 (też gdy skręcono pokrętło do zera).
// Jedno VFO: guzik „AF” + suwak na szerokość NB+DNR; dwa: „AF M” | „AF S” w kolumnach NB | DNR.
"use strict";
if(typeof T!=="undefined"){
  Object.assign(T.pl,{afT:"Głośność radia (AF GAIN), M = MAIN, S = SUB. Pokrętło w radiu przesuwa suwak, suwak ustawia radio.",
    afMuteT:"Wycisz odbiornik (głośność radia na 0). Ponowne kliknięcie przywraca poprzednią głośność."});
  Object.assign(T.en,{afT:"Radio volume (AF GAIN), M = MAIN, S = SUB. The radio knob moves the slider, the slider sets the radio.",
    afMuteT:"Mute the receiver (radio volume to 0). Click again to restore the previous volume."});
}
const rfPct=rg=>Math.round(rg*100/255);
const rfRaw=p=>Math.round(Math.min(Math.max(p,0),100)*255/100);
const lvl3=v=>String(v).padStart(3,"0");
const rfVis=(id,on)=>{const e=document.getElementById(id);if(e)e.style.display=on?"":"none"};
const AF_DEF=30; // głośność po „odcisz”, gdy nic nie zapamiętano (%), ostrożnie – nie za głośno
// afMuteNext: stan suwaka (%) i zapamiętana głośność → nowa głośność i co zapamiętać.
function afMuteNext(cur,mem){
  if(cur>0)return {set:0,mem:cur};
  return {set:mem>0?mem:AF_DEF,mem:mem};
}
function afLit(){for(const i of[0,1]){const r=document.getElementById("xAg"+i),b=document.getElementById("afMute"+i);if(r&&b&&b.classList)b.classList.toggle("on",+r.value===0)}}
if(typeof slider==="function"){
  slider("xAg0",v=>"AG0"+lvl3(rfRaw(v))+";");
  slider("xAg1",v=>"AG1"+lvl3(rfRaw(v))+";");
  for(const i of[0,1]){
    const r=$("xAg"+i);r.addEventListener("input",afLit);
    $("afMute"+i).onclick=()=>{
      const k="strxAfMem"+i,n=afMuteNext(+r.value,+(localStorage.getItem(k)||0));
      localStorage.setItem(k,n.mem);r.value=n.set;r.dispatchEvent(new Event("change")); // change → slider wysyła AG od razu
      afLit()};
  }
}
// afUpd: odpowiedzi radia (x.AG0 = "AG0nnn", x.AG1 = "AG1nnn") → suwaki, widoczność i układ (jedno / dwa VFO).
function afUpd(x,setR){
  const m=parseInt((x.AG0||"").slice(3),10),s=parseInt((x.AG1||"").slice(3),10),two=!isNaN(s);
  rfVis("afBox",!isNaN(m)||two);rfVis("afS",two);
  const box=document.getElementById("afBox"),b0=document.getElementById("afMute0");
  if(box&&box.classList)box.classList.toggle("one",!two);
  if(b0)b0.textContent=two?"AF M":"AF";
  if(!isNaN(m))setR("xAg0",rfPct(m));
  if(two)setR("xAg1",rfPct(s));
  afLit();
}
if(typeof module!=="undefined")module.exports={afUpd,afMuteNext,AF_DEF,rfPct,rfRaw};
