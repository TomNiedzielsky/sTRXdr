// SPDX-License-Identifier: GPL-3.0-only
// Niezapisane pola Ustawień przeżywają konfigurację z programu; po „Zapisz” i po zamknięciu okna rządzi program.
const assert = require("assert"), fs = require("fs"), path = require("path"), W = path.join(__dirname, "..", "web");
const L = {}, els = {}, el = (id, type = "text") => els[id] = els[id] || { id, type, value: "", checked: false, options: [], tagName: "INPUT", closest() { return this } };
let open = true;
global.window = global; global.setTimeout = f => f();
global.$ = id => id === "modal" ? { classList: { contains: () => open } } : el(id, /^(stWxA|stStorm|lkAuto|clTelnet|clSummit|clHamqth|clSpothole|catRts|txEn|remEn|remTx|remU8|remLan|secOff)$/.test(id) ? "checkbox" : "text");
global.document = { addEventListener: (t, f) => L[t] = f, createElement: () => ({}) };
new Function(fs.readFileSync(path.join(W, "setkeep.js"), "utf8"))();
const type = (id, v) => { $(id).value = v; L.input({ target: $(id) }) }, click = id => L.click({ target: el(id) });
const config = o => { const back = setKeep(); for (const [k, v] of Object.entries(o)) $(k)[typeof v === "boolean" ? "checked" : "value"] = v; back() };
type("stRig", "yaesu ft710"); type("stPwr", "100"); config({ stRig: "", stPwr: "", catBaud: "38400" });
assert.deepStrictEqual([$("stRig").value, $("stPwr").value, $("catBaud").value], ["yaesu ft710", "100", "38400"], "wpisane zostaje, inne zakładki się odświeżają");
click("lkSave"); config({ stRig: "YAESU FT710", stPwr: "100" }); assert.strictEqual($("stRig").value, "YAESU FT710", "po zapisie rządzi program");
$("lkAuto").checked = true; type("lkKey", "x"); config({ lkAuto: false }); assert.strictEqual($("lkAuto").checked, true, "ptaszek zaznaczony razem z kluczem");
open = false; config({ stRig: "A", lkAuto: false }); assert.deepStrictEqual([$("stRig").value, $("lkAuto").checked], ["A", false], "zamknięte bez zapisu"); open = true;
type("stRig", "B"); click("setBtn"); config({ stRig: "A" }); assert.strictEqual($("stRig").value, "A", "ponowne otwarcie");
// każde pole z listy naprawdę jest w Ustawieniach, a app.js woła ochronę
const src = fs.readFileSync(path.join(W, "setkeep.js"), "utf8"), html = fs.readFileSync(path.join(W, "index.html"), "utf8");
for (const [id] of src.slice(src.indexOf("KEEP={"), src.indexOf("const EXTRA")).matchAll(/(?<=")\w+(?=")|\b\w+(?=:\[)/g)) assert.ok(html.includes(`id="${id}"`), "brak pola " + id);
assert.ok(/setKeep\(\)/.test(fs.readFileSync(path.join(W, "app.js"), "utf8")) && html.includes('src="setkeep.js"'));
console.log("setkeep OK");
