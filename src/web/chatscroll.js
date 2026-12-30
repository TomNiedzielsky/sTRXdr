// SPDX-License-Identifier: GPL-3.0-only
// Przewijanie czatów i list (CW, PSK, RTTY, FT8/FT4, tłumacz, dziennik Winlink), prośba Tomka 30.12: nowy tekst przewija na dół,
// dopóki użytkownik sam nie przewinie w górę; wtedy widok stoi, a tekst dalej się dopisuje. Powrót na sam dół włącza przewijanie znowu.
"use strict";
{const NEAR=24; // tyle pikseli od końca = „na dole”
  const gap=el=>el.scrollHeight-el.clientHeight-el.scrollTop,st=new WeakMap();
  // chatEnd: wołać po dopisaniu tekstu (zamiast scrollTop=scrollHeight); force = zawsze na dół
  const chatEnd=(el,force)=>{let s=st.get(el);
    if(!s){st.set(el,s={up:false,last:0,inp:-1e9});const mark=()=>{s.inp=Date.now()};
      for(const ev of ["wheel","touchmove","keydown","pointerdown"])el.addEventListener(ev,mark,{passive:true});
      // pasek przewijania można trzymać długo: w górę liczy się każdy ruch od naciśnięcia do puszczenia
      el.addEventListener("pointerdown",()=>{s.held=true});for(const ev of ["pointerup","pointercancel","mouseup"])addEventListener(ev,()=>{if(s.held)mark();s.held=false},true);
      el.addEventListener("scroll",()=>{const t=el.scrollTop,d=t-s.last;s.last=t;if(!el.clientHeight)return;
        if(d<0&&gap(el)>2){if(s.held||Date.now()-s.inp<1500)s.up=true} // tylko ruch użytkownika, nie przeniesienie panelu ani ukrycie zakładki
        else if(gap(el)<=NEAR)s.up=false})}
    if(force||el.scrollHeight<=el.clientHeight+NEAR)s.up=false; // po wyczyszczeniu czatu znowu od dołu
    if(!s.up){el.scrollTop=el.scrollHeight;s.last=el.scrollTop}};
  const chatUp=el=>!!(st.get(el)||{}).up; // użytkownik czyta starsze
  if(typeof module!=="undefined")module.exports={chatEnd,chatUp};else{window.chatEnd=chatEnd;window.chatUp=chatUp}}
