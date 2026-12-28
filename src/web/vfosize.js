// SPDX-License-Identifier: GPL-3.0-only
// 3.2.0: Ustawienia → Wygląd – suwak proporcji wyświetlaczy częstotliwości VFO-A / VFO-B (prośba Tomka 19.12).
// Środek (50) = obie cyfry po 32 px (dawny VFO-A) – to maksimum. W lewo VFO-A zostaje 32 px, VFO-B maleje (do 14 px);
// w prawo odwrotnie. Domyślnie 28 = wygląd sprzed zmiany (VFO-A 32 px, VFO-B 24 px). 
// Od 3.6 (prośba Tomka 28.12) razem z cyframi zmienia się szerokość okienek: jedno rośnie kosztem drugiego. Pasma, przyciski i S-metr stoją w miejscu.
// Oba okienka mają tę samą wysokość, bo szersze wchodzi nad pasma sąsiada.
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
const VFO_BOX_MIN = 200, VFO_BOX_MIN2 = 260; // px: najwęższe okienko; drugie, gdy w VFO-A jest przełącznik MAIN | SUB
// vfoShift: o ile px granica między okienkami idzie w prawo (ujemne = w lewo); a, b = szerokości kolumn.
// Domyślnie 0, na środku okienka są równe, na brzegach mniejsze ma VFO_BOX_MIN (VFO-A: min).
function vfoShift(v, a, b, min = VFO_BOX_MIN) {
  v = Math.min(100, Math.max(0, v != null && Number.isFinite(+v) ? +v : VFO_SZ_DEF));
  const left = Math.max(0, b - VFO_BOX_MIN), eq = (b - a) / 2, right = Math.min(eq, min - a);
  return Math.round(v <= VFO_SZ_DEF ? left * (1 - v / VFO_SZ_DEF)
    : v <= 50 ? eq * (v - VFO_SZ_DEF) / (50 - VFO_SZ_DEF) : eq + (right - eq) * (v - 50) / 50);
}
if (typeof module !== "undefined") module.exports = { vfoSizes, vfoShift, VFO_SZ_DEF, VFO_BOX_MIN };
if (typeof document !== "undefined") {
  Object.assign(T.pl,{vfoSz:"Wielkość VFO-A ↔ VFO-B"});
  Object.assign(T.en,{vfoSz:"VFO-A ↔ VFO-B size"});
  const colA = $("lcd").parentElement, colB = $("lcdB").parentElement;
  const vfoBox = () => {
    const x = vfoShift(P.vfoSz, colA.clientWidth, colB.clientWidth, $("rxSelSeg").offsetWidth ? VFO_BOX_MIN2 : VFO_BOX_MIN);
    $("lcd").style.marginRight = -x + "px"; $("lcdB").style.marginLeft = x + "px";
    $("lcdB").style.minHeight = $("lcd").offsetHeight + "px";
  };
  { const o = new ResizeObserver(vfoBox); for (const e of [colA, $("lcd"), $("rxSelSeg")]) o.observe(e) }
  const vfoSzApply = () => {
    const s = vfoSizes(P.vfoSz), st = document.documentElement.style;
    st.setProperty("--fA", s.fA + "px"); st.setProperty("--fB", s.fB + "px"); vfoBox();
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
