// SPDX-License-Identifier: GPL-3.0-only
// S-metr w osobnym oknie (web/smwin.js): scena zawsze mieści się w oknie; okno S-metra bez audio/PTT i nie rusza układu programu.
const assert = require("assert"), fs = require("fs"), path = require("path");
const { smFit, smSnap, SMW, SMH } = require("../web/smwin.js");
for (const [w, h] of [[1920, 1080], [3840, 2160], [1080, 1920], [600, 300], [400, 800]]) {
  const k = smFit(w, h); assert.ok(k * SMW <= w && k * SMH <= h, w + "×" + h);
  assert.ok(k * SMW > w * 0.96 || k * SMH > h * 0.96, "wypełnia okno " + w + "×" + h);
}
// okno trzyma proporcje miernika: rozciągnięte w bok rośnie też w górę i odwrotnie, nigdy większe niż ekran
for (const [w, h, pw, ph] of [[1200, 609, 1100, 609], [1100, 800, 1100, 609], [3000, 609, 1100, 609], [500, 609, 1100, 609]]) {
  const [a, b] = smSnap(w, h, pw, ph, 1920, 1040);
  assert.ok(Math.abs(a / b - SMW / SMH) < 0.01 && a <= 1920 && b <= 1040, [w, h, a, b].join());
}
assert.deepStrictEqual(smSnap(1200, 609, 1100, 609, 1920, 1040)[0], 1200);
const R = f => fs.readFileSync(path.join(__dirname, "..", "web", f), "utf8");
assert.ok(/MODV==="smeter"\?"sm"/.test(R("modwin.js")) && /MODV!=="smeter"\)modChild/.test(R("modwin.js")), "okno S-metra ma własny układ");
for (const f of ["v1.js", "smeter.js"]) assert.ok(/devicePixelRatio\|\|1\)\*\(window\.smScale\|\|1\)/.test(R(f)), f + ": ostra tarcza po powiększeniu");
console.log("smwin OK");
