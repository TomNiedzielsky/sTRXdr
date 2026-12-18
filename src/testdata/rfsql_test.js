// RF GAIN / SQL (web/rfsql.js): procenty suwaka ↔ kanon RG0 000–255 – w obie strony bez dryfu.
"use strict";
const assert = require("assert");
const { rfPct, rfRaw, rfsqlUpd } = require("../web/rfsql.js");
assert.strictEqual(rfRaw(0), 0);
assert.strictEqual(rfRaw(100), 255);
assert.strictEqual(rfRaw(150), 255);
assert.strictEqual(rfRaw(-5), 0);
assert.strictEqual(rfPct(255), 100);
assert.strictEqual(rfPct(0), 0);
for (let p = 0; p <= 100; p++) assert.strictEqual(rfPct(rfRaw(p)), p, "suwak " + p + "% ma wrócić z radia jako " + p + "%");
// rfsqlUpd działa sam (bez funkcji z plików wczytywanych później, np. show() z radio.js) – wyjątek zatrzymałby
// resztę odświeżania okna w v1.js
const el = {}, ids = ["d-rfsql", "l-rfg", "l-sql"];
global.document = { getElementById: id => (el[id] = el[id] || { style: { display: "none" } }) };
const setR = (id, v) => { el[id + "=v"] = v; };
rfsqlUpd({}, setR);
assert.strictEqual(el["d-rfsql"].style.display, "none", "radio bez RG/SQ – wiersz ukryty");
rfsqlUpd({ RG0: "RG0128", SQ0: "SQ0030" }, setR);
for (const id of ids) assert.strictEqual(el[id].style.display, "", id + " widoczny");
assert.strictEqual(el["xRfg=v"], 50);
assert.strictEqual(el["xSql=v"], 30);
rfsqlUpd({ SQ0: "SQ0030" }, setR);
assert.strictEqual(el["l-rfg"].style.display, "none", "radio bez RF GAIN – sam SQL");
console.log("rfsql OK");
