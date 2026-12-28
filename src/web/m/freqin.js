// SPDX-License-Identifier: GPL-3.0-only
// Wpisywanie częstotliwości na telefonie (prośba 161OS222 28.12): dotknięcie częstotliwości → pole z klawiaturą numeryczną i OK.
// Pole stoi u góry w miejscu częstotliwości, więc klawiatura go nie zasłania. Strojenie jak pokrętłem (tuneTo w m.js).
// Test: testdata/freqin_test.js.
"use strict";
// tekst → Hz albo 0 (nie da się odczytać / poza zakresem). „14.250”, „14,25” i „7” = MHz; „14250” i „14250.5” = kHz; „14.250.500” = MHz.kHz.Hz.
function freqParse(s){s=String(s).trim().replace(/,/g,".").replace(/\s+/g,"");let hz=0;
  if(/^\d{1,3}(\.\d{3}){2}$/.test(s))hz=+s.replace(/\./g,"");
  else if(/^\d+(\.\d*)?$/.test(s)){const n=parseFloat(s);hz=n>=1e6?n:n>=200?n*1e3:n*1e6} // od 200 = kHz, od miliona = Hz
  hz=Math.round(hz);return hz>=30e3&&hz<=500e6?hz:0}
if(typeof module!=="undefined")module.exports={freqParse};
else{
  Object.assign(TT.pl,{fBad:"Wpisz częstotliwość, np. 14.250 (MHz) albo 14250 (kHz)."});
  Object.assign(TT.en,{fBad:"Enter a frequency, e.g. 14.250 (MHz) or 14250 (kHz)."});
  const v=$("vfo"),w=document.createElement("form");w.id="vfoForm";w.style.display="none";
  w.innerHTML='<input id="vfoIn" inputmode="decimal" enterkeyhint="go" autocomplete="off" placeholder="MHz / kHz"><button class="btn" type="submit">OK</button><button class="btn" type="button" id="vfoX">✕</button>';
  v.after(w);const inp=$("vfoIn"),show=on=>{w.style.display=on?"flex":"none";v.style.display=on?"none":""};
  v.onclick=()=>{if(!canTune()){toast(t("tuneNeed"),true);return}show(true);inp.value="";inp.focus()};
  w.addEventListener("submit",e=>{e.preventDefault();const hz=freqParse(inp.value);if(!hz){toast(t("fBad"),true);inp.focus();return}inp.blur();show(false);tuneTo(hz)});
  $("vfoX").onclick=()=>{inp.blur();show(false)};
}
