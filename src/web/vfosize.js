// SPDX-License-Identifier: GPL-3.0-only
// 3.2.0: Ustawienia → Wygląd – suwak proporcji wyświetlaczy częstotliwości VFO-A / VFO-B (prośba Tomka 19.12).
// Środek (50) = obie cyfry po 32 px (dawny VFO-A) – to maksimum. W lewo VFO-A zostaje 32 px, VFO-B maleje (do 14 px);
// w prawo odwrotnie. Domyślnie 28 = wygląd sprzed zmiany (VFO-A 32 px, VFO-B 24 px). Kolumny i belki zostają na miejscu – zmienia się tylko wielkość cyfr (prośba Tomka).
// Test: testdata/vfosize_test.js.
"use strict";
const VFO_SZ_DEF = 28;
// vfoSizes: położenie suwaka 0–100 → wielkości cyfr obu VFO (px).
function vfoSizes(v) {
  v = Math.min(100, Math.max(0, v != null && Number.isFinite(+v) ? +v : VFO_SZ_DEF));
  const small = (d) => Math.round(32 - 0.36 * d); // 0,36 px na krok suwaka: 50 kroków = 32 → 14 px
  const fA = v > 50 ? small(v - 50) : 32, fB = v < 50 ? small(50 - v) : 32;
  return { fA, fB };
}
if (typeof module !== "undefined") module.exports = { vfoSizes, VFO_SZ_DEF };
if (typeof document !== "undefined") {
  Object.assign(T.pl,{vfoSz:"Wielkość VFO-A ↔ VFO-B"});
  Object.assign(T.en,{vfoSz:"VFO-A ↔ VFO-B size"});
  const vfoSzApply = () => {
    const s = vfoSizes(P.vfoSz), st = document.documentElement.style;
    st.setProperty("--fA", s.fA + "px"); st.setProperty("--fB", s.fB + "px");
    const r = $("vfoSz"); if (r) r.value = P.vfoSz ?? VFO_SZ_DEF;
  };
  const r = $("vfoSz");
  if (r) {
    r.addEventListener("input", () => { P.vfoSz = +r.value; vfoSzApply() });
    r.addEventListener("change", () => save());
    r.addEventListener("dblclick", () => { P.vfoSz = VFO_SZ_DEF; save(); vfoSzApply() }); // podwójny klik = domyślne
  }
  { const orig = window.applyThemeMix; window.applyThemeMix = function () { orig(); vfoSzApply() } } // „Zeruj wygląd” → też tutaj
  vfoSzApply();
}
