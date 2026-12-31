// SPDX-License-Identifier: GPL-3.0-only
// Trzy rzeczy rysowane na wodospadzie (prośby SP7ISV 31.12, IC-7610):
// 1. Płynne opadanie przy wolnym widmie. IC-7610 przez USB wysyła obraz co 240 ms (dziennik), więc wodospad skakał o cały
//    wiersz 4 razy na sekundę. Nowy wiersz wsuwa się teraz od góry przez czas do następnego. Radia szybsze (FT-710) bez zmian.
// 2. Pasmo filtra także na wodospadzie (P.wfPass, domyślnie wył.; Ustawienia → Wygląd): ten sam przezroczysty pas co na widmie.
// 3. „Ostry wodospad” (P.wfSharp, domyślnie wył.; pomysł Tomka 31.12): punkty z radia bez wygładzania przy rozciąganiu na okno.
// Test: testdata/wfsmooth_test.js.
"use strict";
const WFS_SLOW=150; // ms między ramkami; szybciej = bez wsuwania
// wfSlide: o ile pikseli ekranu wiersze stoją jeszcze wyżej (0…rowPx); age = ms od ostatniego wiersza, iv = odstęp ramek
function wfSlide(age,iv,rowPx){return iv<WFS_SLOW||age>=iv?0:Math.round(rowPx*(1-Math.max(0,age)/iv))}
// wfSharp: czy rysować bez wygładzania; w = szerokość wierszy na ekranie, n = liczba punktów. Przy zmniejszaniu (w<n) zawsze
// wygładzamy, bo inaczej wąskie sygnały (CW) wypadałyby między pikselami.
function wfSharp(on,w,n){return !!on&&w>=n}
if(typeof module!=="undefined")module.exports={wfSlide,wfSharp};
if(typeof window!=="undefined"&&typeof document!=="undefined"){
  Object.assign(T.pl,{wfPass:"Pasmo filtra także na wodospadzie",wfSharp:"Ostry wodospad (bez wygładzania)"});
  Object.assign(T.en,{wfPass:"Filter passband also on the waterfall",wfSharp:"Sharp waterfall (no smoothing)"});
  window.wfSlideNow=()=>{const m=rowMeta[rTop];return m?wfSlide(Date.now()-m.t,frameIv,(+P.wf)*(window.devicePixelRatio||1)):0};
  const pass=()=>P.pass&&P.wfPass?passNow():null;
  window.wfxKey=()=>"|"+!!P.wfSharp+"|"+wfSlideNow()+"|"+(pass()||"");
  window.wfPassDraw=(c,x,ph,dpr)=>{const p=pass();if(!p)return;
    const a=x(view.cv+p[0]),b=x(view.cv+p[1]);c.fillStyle="rgba(120,200,255,.12)";c.fillRect(a,0,b-a,ph);
    c.strokeStyle="rgba(140,210,255,.45)";c.lineWidth=dpr;c.beginPath();for(const v of [a,b]){const r=Math.round(v)+.5;c.moveTo(r,0);c.lineTo(r,ph)}c.stroke()};
  for(const [id,k] of [["optWfPass","wfPass"],["optWfSharp","wfSharp"]]){const o=$(id);o.checked=!!P[k];o.onchange=()=>{P[k]=o.checked;save()}}
}
