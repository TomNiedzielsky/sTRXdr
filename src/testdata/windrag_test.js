// SPDX-License-Identifier: GPL-3.0-only
// Wyskakujące okna (web/windrag.js, zgłoszenie Tomka 24.12): okno idzie równo z kursorem także przy pomniejszonym programie,
// a puszczenie myszy obok po rozciąganiu go nie zamyka.
const assert = require("assert"), fs = require("fs"), path = require("path");
const { wdClamp, winDrag, bgClick } = require("../web/windrag.js");
const R = f => fs.readFileSync(path.join(__dirname, "..", "web", f), "utf8");
const el = () => ({ ls: {}, style: {}, addEventListener(t, f) { (this.ls[t] = this.ls[t] || []).push(f) }, fire(t, e) { for (const f of this.ls[t] || []) f(e) } });
// 1. przycinanie do ekranu
assert.deepStrictEqual(wdClamp(-50, -9, 300, 200, 1000, 700), [0, 0]);
assert.deepStrictEqual(wdClamp(5000, 5000, 300, 200, 1000, 700), [880, 660], "zostaje kawałek paska tytułu");
assert.deepStrictEqual(wdClamp(5000, 5000, 300, 200, 1000, 700, true), [700, 500], "full = całe okno");
assert.deepStrictEqual(wdClamp(50, 50, 1200, 900, 1000, 700, true), [0, 0], "okno większe niż ekran: pasek zostaje widoczny");
// 2. przesunięcie na ekranie = przesunięcie kursora przy każdym pomniejszeniu
global.innerWidth = 1366; global.innerHeight = 768; global.addEventListener = () => {};
for (const z of [0.7, 0.854, 1, 1.25]) {
  global.uiZoom = () => z;
  const w = Object.assign(el(), { offsetWidth: 300, offsetHeight: 200, setPointerCapture() {} }); let x = 400, y = 100, end = null;
  w.getBoundingClientRect = () => ({ left: x, top: y });
  winDrag(w, ".hd", { end: (a, b) => { end = [a, b] } });
  const hd = { closest: s => s === ".hd" }, btn = { closest: () => ({}) };
  w.fire("pointerdown", { button: 0, target: btn, clientX: 1, clientY: 1 }); w.fire("pointermove", { clientX: 9, clientY: 9 }); assert.ok(!w.style.left, "przycisk na pasku nie przesuwa");
  w.fire("pointerdown", { button: 0, target: hd, clientX: 450, clientY: 110, pointerId: 1 });
  w.fire("pointermove", { clientX: 650, clientY: 210 }); w.fire("pointerup", {});
  assert.ok(Math.abs(parseFloat(w.style.left) * z - 600) < 1 && Math.abs(parseFloat(w.style.top) * z - 200) < 1, "zoom " + z);
  assert.deepStrictEqual(end.map(v => v + "px"), [w.style.left, w.style.top]);
}
// 3. kliknięcie obok
let n = 0; const bg = el(), box = {}; bgClick(bg, () => n++);
bg.fire("pointerdown", { target: box }); bg.fire("click", { target: bg }); assert.strictEqual(n, 0, "rozciąganie okna");
bg.fire("pointerdown", { target: bg }); bg.fire("click", { target: bg }); assert.strictEqual(n, 1);
bg.fire("click", { target: bg }); assert.strictEqual(n, 1, "bez naciśnięcia na tle – nic");
// 4. wszystkie okna korzystają ze wspólnego kodu; rozmiar Ustawień ze stylu, nie z pomniejszonego obrazu
for (const f of ["spec3dui.js", "bbplayer.js", "rotdial.js", "cb11.js", "tlumacz.js"]) assert.ok(/winDrag\(/.test(R(f)), f);
for (const f of ["app.js", "panel.js", "askdlg.js"]) assert.ok(/bgClick\(/.test(R(f)), f);
assert.ok(!/setWH=\[Math\.round\(b\./.test(R("look.js")) && /parseFloat\(mb\.style\.width\)/.test(R("look.js")));
const h = R("index.html"); assert.ok(h.indexOf('src="windrag.js"') > 0 && h.indexOf('src="windrag.js"') < h.indexOf('src="askdlg.js"'));
console.log("windrag OK");
