// SPDX-License-Identifier: GPL-3.0-only
// 3.6 (pomysł Tomka 29.12): strojenie przytrzymaniem na widmie i wodospadzie – lewy przycisk wciśnięty, mysz w bok:
// im dalej od miejsca kliknięcia, tym szybciej; powrót do tego miejsca albo puszczenie = stop.
// Samo kliknięcie działa jak dotąd (app.js). Przy włączonym „Przesuwaniu widma myszą” (P.drag) gest milczy.
// Test: testdata/specjog_test.js.
"use strict";
const JOG_DEAD = 10; // px: tyle może drgnąć ręka przy zwykłym kliknięciu
// jogRate: Hz na sekundę dla wychylenia dx (px); w = szerokość widma (px), span = widoczny zakres (Hz).
// Proporcjonalnie: wychylenie na całą szerokość = pół widocznego zakresu na sekundę.
function jogRate(dx, w, span) {
  const d = Math.max(0, Math.abs(dx) - JOG_DEAD);
  return w > 0 ? Math.sign(dx) * d / w * span / 2 : 0;
}
const jogClamp = (hz, top) => Math.min(top, Math.max(30000, hz));
if (typeof module !== "undefined") module.exports = { jogRate, jogClamp, JOG_DEAD };
if (typeof document !== "undefined") {
  let j = null;
  const css = document.createElement("style");
  css.textContent = ".jogL,.jogL *{cursor:w-resize!important}.jogR,.jogR *{cursor:e-resize!important}";
  document.head.appendChild(css);
  const look = d => { const c = document.documentElement.classList; c.toggle("jogL", d < 0); c.toggle("jogR", d > 0) };
  const stop = () => { if (!j) return; cancelAnimationFrame(j.raf); j = null; look(0) };
  function step(t) {
    if (!j) return;
    if (!canTune() || catState.tx > 0 || catState.radioTx) return stop(); // radio odłączone albo nadaje
    const v = jogRate(j.dx, j.w, view.span), dt = Math.min(0.05, Math.max(0, (t - j.t) / 1000)), st = +P.step || 10;
    j.t = t; look(v);
    if (v) {
      j.hz = jogClamp(j.hz + v * dt, vfoTop(window.RADIO && RADIO.caps.id));
      const hz = Math.round(j.hz / st) * st;
      if (hz !== j.sent) { j.sent = hz; tuneTo(hz) }
    }
    j.raf = requestAnimationFrame(step);
  }
  for (const el of [spec, wf]) el.addEventListener("mousedown", e => {
    stop();
    if (e.button !== 0 || P.drag || e.ctrlKey || e.altKey || !F || !canTune() || evX(e, el) < SPEC_PADL) return;
    const hz = curVfo(); if (!hz) return;
    j = { el, x: evX(e, el), dx: 0, w: el.clientWidth - SPEC_PADL, hz, sent: hz, on: false, t: 0, raf: 0 };
  });
  window.addEventListener("mousemove", e => {
    if (!j) return;
    if (!(e.buttons & 1)) return stop(); // puszczony poza oknem
    j.dx = evX(e, j.el) - j.x;
    if (j.on || Math.abs(j.dx) <= JOG_DEAD) return;
    j.on = true; dragS.moved = true; // puszczenie po strojeniu to już nie kliknięcie (app.js)
    if (window.swUI) swUI.specTap(); // jak przy kliknięciu: sweep staje
    j.t = performance.now(); j.raf = requestAnimationFrame(step);
  });
  window.addEventListener("mouseup", stop, true);
  window.addEventListener("blur", stop);
  document.addEventListener("visibilitychange", stop);
}
