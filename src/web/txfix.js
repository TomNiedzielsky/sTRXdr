// SPDX-License-Identifier: GPL-3.0-only
// FIX przy nadawaniu: obraz i kursor VFO stoją (Tomek 31.12, FT-710: „kursor wskakuje na środek i skacze ten obraz”).
// Przy nadawaniu radio może podać w ramkach widma inny zakres, wyśrodkowany na VFO. Taką ramkę pomijamy, zostaje obraz z odbioru.
// O nadawaniu z mikrofonu radia CAT mówi z opóźnieniem do ok. 1 s, dlatego nowy zakres przy stojącym VFO czeka TXFIX_WAIT.
// Zmiana częstotliwości (inne pasmo, strojenie) wchodzi od razu. Test: testdata/txfix_test.js.
const TXFIX_WAIT=1000; // ms
// st = stan {t}, old = ramka na ekranie, f = nowa ramka, tx = nadaje, now = ms. true = pomiń nową ramkę
function fixHold(st,old,f,tx,now){
  if(!old||old.fam!==2||f.fam===2&&f.start===old.start&&f.end===old.end){st.t=0;return false}
  if(tx){st.t=now;return true}
  if(f.vfoA!==old.vfoA){st.t=0;return false}
  if(!st.t)st.t=now;
  return now-st.t<TXFIX_WAIT;
}
if(typeof module!=="undefined")module.exports={fixHold,TXFIX_WAIT};
