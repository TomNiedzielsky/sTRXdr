// SPDX-License-Identifier: GPL-3.0-only
// S-metr w osobnym oknie (web/smwin.js): scena zawsze mieści się w oknie; okno S-metra bez audio/PTT i nie rusza układu programu.
const assert = require("assert"), fs = require("fs"), path = require("path");
const { smFit, SMW, SMH } = require("../web/smwin.js");
for (const [w, h] of [[1920, 1080], [3840, 2160], [1080, 1920], [600, 300], [400, 800]]) {
  const k = smFit(w, h); assert.ok(k * SMW <= w && k * SMH <= h, w + "×" + h);
  assert.ok(k * SMW > w * 0.96 || k * SMH > h * 0.96, "wypełnia okno " + w + "×" + h);
}
const R = f => fs.readFileSync(path.join(__dirname, "..", "web", f), "utf8");
assert.ok(/MODV==="smeter"\?"sm"/.test(R("modwin.js")) && /MODV!=="smeter"\)modChild/.test(R("modwin.js")), "okno S-metra ma własny układ");
for (const f of ["v1.js", "smeter.js"]) assert.ok(/devicePixelRatio\|\|1\)\*\(window\.smScale\|\|1\)/.test(R(f)), f + ": ostra tarcza po powiększeniu");
console.log("smwin OK");
