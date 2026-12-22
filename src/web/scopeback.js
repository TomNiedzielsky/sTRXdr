// SPDX-License-Identifier: GPL-3.0-only
// Powrót z minimalizacji (prośba Tomka 22.12): gdy okno było schowane dłużej, widmo FT-710 potrafi iść 1–2 s za radiem –
// program sam robi to samo co przycisk RADIO (otwiera widmo od nowa). Drugie zabezpieczenie po stronie serwera: scopelag.go.
// Test: testdata/scopeback_test.js.
"use strict";
const SB_MIN=30000; // krótkie schowanie okna nie szkodzi – bez przerwy w obrazie
// sbNeed: czy po powrocie otworzyć widmo od nowa (st = status z serwera). Tylko wbudowane widmo radia, nie przy nadawaniu.
function sbNeed(hiddenMs,st){const r=st&&st.rig||{};
  return hiddenMs>=SB_MIN&&!!st&&st.source==="radio"&&st.state==="ok"&&!(r.tx>0||r.radioTx)}
if(typeof module!=="undefined")module.exports={sbNeed,SB_MIN};
else if(typeof MODV==="undefined"||!MODV){let t=0;
  document.addEventListener("visibilitychange",()=>{if(document.hidden){t=Date.now();return}
    if(t&&sbNeed(Date.now()-t,status))send({cmd:"source",value:"radio"});t=0})}
