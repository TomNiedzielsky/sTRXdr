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
// drugi monitor (zgłoszenie IS0FVE 23.12): bez zgody Chrome okno po starcie wraca na główny ekran – S-metr prosi o nią jak widmo
const { modAskScreens } = require("../web/modwin.js");
let n = 0; const ask = () => { n++; return Promise.reject(new Error("odmowa")); };
modAskScreens({ screen: { isExtended: false }, getScreenDetails: ask }); assert.strictEqual(n, 0, "jeden monitor – bez pytania");
modAskScreens({ screen: { isExtended: true } }); // Firefox: brak funkcji, bez błędu
modAskScreens({ screen: { isExtended: true }, getScreenDetails: ask }); assert.strictEqual(n, 1);
const sm = R("smwin.js");
assert.ok(/else\{modAskScreens\(window\);open\(P\.smWin\|\|P\.smAt\|\|null\)\}/.test(sm), "zgoda przy otwieraniu S-metra");
assert.ok(/if\(P\.smWin\)\{.*"click",\(\)=>modAskScreens\(window\),\{once:true\}/.test(sm), "zgoda także, gdy okno wróciło samo po starcie");
assert.ok(/if\(P\.smWin\)P\.smAt=P\.smWin;delete P\.smWin/.test(sm), "zamknięcie okna nie gubi jego miejsca (IS0FVE 28.12)");
console.log("smwin OK");
