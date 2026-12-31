// SPDX-License-Identifier: GPL-3.0-only
// Dwie rzeczy rysowane na wodospadzie (prośby SP7ISV 31.12, IC-7610):
// 1. Płynne opadanie przy wolnym widmie. IC-7610 przez USB wysyła obraz co 240 ms (dziennik), więc wodospad skakał o cały
//    wiersz 4 razy na sekundę. Nowy wiersz wsuwa się teraz od góry przez czas do następnego. Radia szybsze (FT-710) bez zmian.
// 2. Pasmo filtra także na wodospadzie (P.wfPass, domyślnie wył.; Ustawienia → Wygląd): ten sam przezroczysty pas co na widmie.
// Test: testdata/wfsmooth_test.js.
"use strict";
const WFS_SLOW=150; // ms między ramkami; szybciej = bez wsuwania
// wfSlide: o ile pikseli ekranu wiersze stoją jeszcze wyżej (0…rowPx); age = ms od ostatniego wiersza, iv = odstęp ramek
function wfSlide(age,iv,rowPx){return iv<WFS_SLOW||age>=iv?0:Math.round(rowPx*(1-Math.max(0,age)/iv))}
if(typeof module!=="undefined")module.exports={wfSlide};
if(typeof window!=="undefined"&&typeof document!=="undefined"){
  Object.assign(T.pl,{wfPass:"Pasmo filtra także na wodospadzie"});
  Object.assign(T.en,{wfPass:"Filter passband also on the waterfall"});
  window.wfSlideNow=()=>{const m=rowMeta[rTop];return m?wfSlide(Date.now()-m.t,frameIv,(+P.wf)*(window.devicePixelRatio||1)):0};
  const pass=()=>P.pass&&P.wfPass?passNow():null;
  window.wfxKey=()=>"|"+wfSlideNow()+"|"+(pass()||"");
  window.wfPassDraw=(c,x,ph,dpr)=>{const p=pass();if(!p)return;
    const a=x(view.cv+p[0]),b=x(view.cv+p[1]);c.fillStyle="rgba(120,200,255,.12)";c.fillRect(a,0,b-a,ph);
    c.strokeStyle="rgba(140,210,255,.45)";c.lineWidth=dpr;c.beginPath();for(const v of [a,b]){const r=Math.round(v)+.5;c.moveTo(r,0);c.lineTo(r,ph)}c.stroke()};
  const o=$("optWfPass");o.checked=!!P.wfPass;o.onchange=()=>{P.wfPass=o.checked;save()};
}
