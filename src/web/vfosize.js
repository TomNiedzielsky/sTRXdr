// SPDX-License-Identifier: GPL-3.0-only
// 3.2.0: Ustawienia → Wygląd – suwak proporcji wyświetlaczy częstotliwości VFO-A / VFO-B (prośba Tomka 19.12).
// Środek (50) = obie cyfry równe; w lewo – VFO-A większy, VFO-B mniejszy; w prawo – odwrotnie. Suma wielkości stała.
// Domyślnie 36 = wygląd sprzed zmiany (VFO-A 32 px, VFO-B 24 px). Szerokość kolumn rośnie razem z cyframi.
// Test: testdata/vfosize_test.js.
"use strict";
const VFO_SZ_DEF = 36;
// vfoSizes: położenie suwaka 0–100 → wielkości cyfr (px) i szerokości kolumn (fr, min px) obu VFO.
function vfoSizes(v) {
  v = Math.min(100, Math.max(0, v != null && Number.isFinite(+v) ? +v : VFO_SZ_DEF));
  const fA = Math.round(56 * (0.75 - v / 200)), fB = 56 - fA;
  return { fA, fB, cA: +(1.25 * fA / 32).toFixed(3), cB: +(1.1 * fB / 24).toFixed(3), mA: Math.round(210 * fA / 32), mB: Math.round(190 * fB / 24) };
}
if (typeof module !== "undefined") module.exports = { vfoSizes, VFO_SZ_DEF };
if (typeof document !== "undefined") {
  Object.assign(T.pl,{vfoSz:"Wielkość VFO-A ↔ VFO-B"});
  Object.assign(T.en,{vfoSz:"VFO-A ↔ VFO-B size"});
  const vfoSzApply = () => {
    const s = vfoSizes(P.vfoSz), st = document.documentElement.style;
    st.setProperty("--fA", s.fA + "px"); st.setProperty("--fB", s.fB + "px");
    st.setProperty("--cA", s.cA + "fr"); st.setProperty("--cB", s.cB + "fr");
    st.setProperty("--mA", s.mA + "px"); st.setProperty("--mB", s.mB + "px");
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
