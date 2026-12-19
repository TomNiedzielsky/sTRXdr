// SPDX-License-Identifier: GPL-3.0-only
// 3.2.0: samodzielne dopasowanie okna do mniejszych ekranów. Program układa się zawsze jak na dużym ekranie
// (bazowo 1600×860 punktów) i równo się pomniejsza (CSS zoom na <body>). Na Full HD nic się nie zmienia.
// Suwak „Skala interfejsu” (P.uiScale) mnoży wynik – ręczna poprawka zostaje.
// Reguły zależne od szerokości (dawniej @media max-width) idą przez klasy body.w1600/w1500/w1250/w1100,
// liczone z szerokości PO pomniejszeniu (media query nie widzą zoom).
const AS_W = 1600, AS_H = 860, AS_MIN = 0.6, AS_BRK = [1600, 1500, 1250, 1100];

// Współczynnik dopasowania dla okna w×h (1 = bez zmiany; okna modułów ?mod= nie pomniejszamy).
function autoFit(w, h, mod) {
  if (mod || !(w > 0) || !(h > 0)) return 1;
  return Math.max(AS_MIN, Math.min(1, w / AS_W, h / AS_H));
}
// Wynikowy zoom = ręczna skala × dopasowanie.
function uiZoomOf(scale, w, h, mod) {
  const s = Number.isFinite(+scale) && +scale > 0 ? +scale / 100 : 1;
  return Math.round(s * autoFit(w, h, mod) * 1000) / 1000;
}
// Klasy szerokości dla „wirtualnej” szerokości w/zoom.
function widthClasses(w, z) { const vw = w / (z || 1); return AS_BRK.filter(b => vw <= b).map(b => "w" + b); }

if (typeof module !== "undefined") module.exports = { autoFit, uiZoomOf, widthClasses, AS_W, AS_H, AS_MIN };
else {
  window.uiZoom = () => uiZoomOf(typeof P !== "undefined" ? P.uiScale : 100, innerWidth, innerHeight,
    new URLSearchParams(location.search).get("mod"));
  // Ustawia zoom i klasy szerokości; wołane z applyLayout() (v1.js) i przy zmianie rozmiaru okna.
  window.applyZoom = () => { const z = uiZoom(), b = document.body; b.style.zoom = z;
    const on = widthClasses(innerWidth, z); AS_BRK.forEach(x => b.classList.toggle("w" + x, on.includes("w" + x))); return z };
  let t = 0; addEventListener("resize", () => { clearTimeout(t); t = setTimeout(applyZoom, 100) });
}
