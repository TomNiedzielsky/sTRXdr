// SPDX-License-Identifier: GPL-3.0-only
// Telefon: ten sam komunikat pokazuje się raz (nie układa się w stos), różne komunikaty – obok siebie.
// Uruchom z src: node testdata/mtoast_test.js
"use strict";
const fs = require("fs"), vm = require("vm"), assert = require("assert");
const src = fs.readFileSync("web/m/m.js", "utf8"), i = src.indexOf("function toast("), k = src.indexOf("3500)}", i) + 6;
assert.ok(i > 0 && k > i, "brak funkcji toast");
const box = { children: [], appendChild(d) { d.remove = () => { box.children = box.children.filter(x => x !== d); }; box.children.push(d); } }, timers = [];
const ctx = { $: () => box, document: { createElement: () => ({ textContent: "", className: "" }) }, setTimeout: f => timers.push(f) };
vm.runInNewContext(src.slice(i, k) + ";this.toast=toast", ctx);
for (let n = 0; n < 4; n++) ctx.toast("Strojenie wymaga CAT", true);
assert.strictEqual(box.children.length, 1, "cztery dotknięcia = jeden komunikat");
timers.slice(0, 3).forEach(f => f());
assert.strictEqual(box.children.length, 1, "czas liczy się od ostatniego dotknięcia");
ctx.toast("Zapisano");
assert.deepStrictEqual(box.children.map(d => d.textContent), ["Strojenie wymaga CAT", "Zapisano"]);
timers.forEach(f => f());
assert.strictEqual(box.children.length, 0, "komunikaty znikają");
console.log("mtoast OK");
