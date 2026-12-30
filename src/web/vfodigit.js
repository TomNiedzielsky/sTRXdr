// SPDX-License-Identifier: GPL-3.0-only
// 3.6 (pomysł Tomka 29.12): strojenie po cyfrze – klik w cyfrę częstotliwości VFO-A albo VFO-B, cyfra miga,
// a kółko myszy i strzałki góra/dół zmieniają właśnie ją (lewo/prawo = sąsiednia cyfra).
// Koniec: Esc, klik obok, drugi klik w tę samą cyfrę albo 15 s bez ruchu.
// Test: testdata/vfodigit_test.js.
"use strict";
// Najwyższa częstotliwość radia (Hz). FTDX3000 i FT-891: instrukcje CAT; Icomy: Hamlib (rx_range_list); pozostałe: 75 MHz (cat.go FormatFA).
const VFO_MIN = 30000, VFO_TOP = { ftdx3000: 60e6, ft891: 56e6, ic7300: 74.8e6, ic7300mk2: 74.8e6, ic7610: 60e6, hamlib: 470e6 };
const vfoTop = id => VFO_TOP[id] || 75e6;
// digStep: n ząbków na cyfrze o wadze w; poza zakres radia nie wychodzi (staje na ostatniej dobrej wartości).
function digStep(hz, w, n, top) {
  const d = Math.sign(n) * w;
  for (n = Math.abs(n); n > 0; n--) { const v = hz + d; if (v < VFO_MIN || v > top) break; hz = v }
  return hz;
}
// digHtml: częstotliwość z wyróżnioną cyfrą; brakujące zera z przodu dopisane, żeby wybrana cyfra nie znikła (14 → 04 MHz).
function digHtml(hz, w) {
  const s = String(Math.round(hz)).padStart(Math.max(7, String(w).length), "0");
  let out = "";
  for (let i = 0; i < s.length; i++) {
    const k = s.length - 1 - i;
    out += 10 ** k === w ? `<b class="vdig">${s[i]}</b>` : s[i];
    if (k === 6 || k === 3) out += ".";
  }
  return out;
}
// wheelTicks: ząbki kółka z ruchu w pikselach; gładzik daje dużo małych ruchów, zwykłe kółko ok. 100 naraz.
function wheelTicks(st, e) {
  let d = (e.deltaY || e.deltaX || 0) * (e.deltaMode ? 33 : 1);
  if (d * st.acc < 0) st.acc = 0;
  st.acc += d;
  if (Math.abs(st.acc) < 40) return 0;
  st.acc = 0;
  return d < 0 ? 1 : -1;
}
if (typeof module !== "undefined") module.exports = { vfoTop, digStep, digHtml, wheelTicks, VFO_MIN };
if (typeof document !== "undefined") {
  const OFF_MS = 15000, HOLD_MS = 800; // HOLD_MS: tak długo pokazujemy własną wartość, zanim radio ją potwierdzi
  let sel = null, offT = 0, bT = 0, down = null;
  const wh = { acc: 0 }, fresh = () => sel && performance.now() - sel.at < HOLD_MS;
  const now = () => fresh() ? sel.hz : sel.id === "vfo" ? curVfo() : (rig && rig.fb) || 0;
  // vfoText: napis obu wyświetlaczy (woła app.js i v1.js)
  window.vfoText = (id, hz) => sel && sel.id === id && hz ? digHtml(fresh() ? sel.hz : hz, sel.w) : fmtVFO(hz);
  const paint = (id, hz) => { if (hz) setHtml($(id), vfoText(id, hz) + (id === "vfo" ? "<small>MHz</small>" : "")) };
  const live = () => { clearTimeout(offT); offT = setTimeout(off, OFF_MS) };
  function off() { if (!sel) return; const id = sel.id, hz = now(); sel = null; clearTimeout(offT); paint(id, hz) }
  function pick(id, w) {
    if (sel && sel.id === id && sel.w === w) return off();
    off(); sel = { id, w, hz: 0, at: -1e9 }; wh.acc = 0; live(); paint(id, now());
  }
  function turn(n) {
    live(); const cur = now(); if (!n || !cur || !canTune()) return;
    const hz = digStep(cur, sel.w, n, vfoTop(window.RADIO && RADIO.caps.id)); if (hz === cur) return;
    sel.hz = hz; sel.at = performance.now(); paint(sel.id, hz);
    if (sel.id === "vfo") tuneTo(hz);
    else if (!bT) bT = setTimeout(() => { bT = 0; if (sel && sel.id === "vfob") send({ cmd: "tuneB", hz: sel.hz }) }, 35);
  }
  // digitAt: waga cyfry pod myszą (0 = obok cyfr)
  function digitAt(el, x) {
    const r = document.createRange(), tw = document.createTreeWalker(el, NodeFilter.SHOW_TEXT), a = [];
    for (let n; (n = tw.nextNode());) for (let i = 0; i < n.data.length; i++) if (/\d/.test(n.data[i])) {
      r.setStart(n, i); r.setEnd(n, i + 1); a.push(r.getBoundingClientRect());
    }
    const i = a.findIndex(b => x >= b.left && x < b.right);
    return i < 0 ? 0 : 10 ** (a.length - 1 - i);
  }
  const vfoOf = t => t.closest && t.closest("#vfo,#vfob");
  document.addEventListener("pointerdown", e => {
    const el = vfoOf(e.target); down = el && e.button === 0 ? { el, x: e.clientX, far: false } : null; if (!el) off();
  }, true);
  document.addEventListener("pointermove", e => { if (down && Math.abs(e.clientX - down.x) >= 5) down.far = true }, true);
  document.addEventListener("pointerup", e => {
    const d = down; down = null; if (!d || d.far || !canTune()) return; // przeciąganie = strojenie z bezwładnością (v1.js)
    const w = digitAt(d.el, e.clientX); if (w) pick(d.el.id, w); else off();
  }, true);
  for (const [box, id] of [["lcd", "vfo"], ["lcdB", "vfob"]]) $(box).addEventListener("wheel", e => {
    if (!sel || sel.id !== id) return; e.preventDefault(); e.stopImmediatePropagation(); turn(wheelTicks(wh, e));
  }, { passive: false, capture: true });
  // vfoDigKey: klawisze przy wybranej cyfrze (woła panel.js); true = obsłużone
  window.vfoDigKey = e => {
    if (!sel) return false;
    if (e.key === "Escape") { off(); return true }
    const v = { ArrowUp: 1, ArrowDown: -1 }[e.key], h = { ArrowLeft: 10, ArrowRight: 0.1 }[e.key];
    if (v) turn(v); else if (h) { const w = Math.round(sel.w * h); if (w >= 1 && w <= 1e7) pick(sel.id, w) } else return false;
    e.preventDefault(); return true;
  };
}
