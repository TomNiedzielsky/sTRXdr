// SPDX-License-Identifier: GPL-3.0-only
// Makra CW: Shift+klik zmienia nazwę przycisku i tekst (Tomek 2.01.2027; życzenie Jerzego SP7ISV), zwykły klik nadaje.
const assert = require("assert"), fs = require("fs");
const html = fs.readFileSync(__dirname + "/../web/index.html", "utf8");
assert.ok(html.indexOf('src="cwmac.js"') > html.indexOf('src="v1.js"'), "cwmac.js po v1.js");
let click, saved = 0, sent = [];
const box = { innerHTML: "", addEventListener(t, f) { click = f } };
Object.assign(global, { T: { pl: {}, en: {} }, P: { cwMacros: null }, $: () => box, lx: k => k, esc: s => s, save() { saved++ }, cwSend: t => sent.push(t),
  document: { createElement: () => ({ style: {} }) } });
let dlg;
global.askText = (q, def, cb) => { const inp = { value: def, cloneNode: () => ({ value: def, focus() {}, select() {} }), before(n) { dlg.name = n } };
  dlg = { text: inp, ok: () => cb(inp.value), no: () => cb(null) }; return { querySelector: () => inp } };
const { CWM_DEF } = require("../web/cwmac.js"), def0 = JSON.stringify(CWM_DEF);
const hit = (i, shiftKey) => click({ shiftKey, target: { closest: () => ({ dataset: { m: String(i) } }) } });

hit(0, false); assert.deepStrictEqual(sent, ["CQ CQ DE {MY} {MY} K"]);
hit(0, true); assert.strictEqual(dlg.name.value, "CQ"); assert.strictEqual(sent.length, 1, "Shift+klik niczego nie nadaje");
dlg.name.value = " CQ Test "; dlg.text.value = "cq test de {MY}"; dlg.ok();
assert.deepStrictEqual(P.cwMacros[0], ["CQ Test", "CQ TEST DE {MY}"]);
assert.ok(box.innerHTML.includes(">CQ Test</button>") && saved === 1);
hit(0, true); dlg.name.value = "  "; dlg.ok(); assert.strictEqual(P.cwMacros[0][0], "CQ Test", "pusta nazwa = bez zmian");
hit(1, true); dlg.name.value = "X"; dlg.no(); assert.strictEqual(P.cwMacros[1][0], "QRZ?", "✕ nic nie zmienia");
assert.strictEqual(JSON.stringify(CWM_DEF), def0, "domyślne nietknięte");
console.log("cwmac ok");
