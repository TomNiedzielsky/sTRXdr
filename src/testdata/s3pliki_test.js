// SPDX-License-Identifier: GPL-3.0-only
// Zestawy widma z plików (zgłoszenie IS0FVE 23.12): plik wrzucony do folderu jest na liście przy „Wczytaj”, nowy zaznacza się sam,
// „Wczytaj” bierze wtedy plik, a „Usuń” go nie rusza. Uruchamia prawdziwe fragmenty web/spec3dui.js.
"use strict";
const assert = require("assert"), fs = require("fs"), W = __dirname + "/../web/";
const src = fs.readFileSync(W + "spec3dui.js", "utf8"), a = src.indexOf("let files=null;"), b = src.indexOf("function snap()");
assert.ok(a > 0 && b > a, "lista zestawów z plikami w spec3dui.js");
const S = require("../web/spec3dsets.js");
const list = { options: [], value: "", get selectedOptions() { return this.options.filter(o => o.value === this.value) },
  set innerHTML(h) { this.options = [...h.matchAll(/<option value="([^"]*)"(?: data-f="([^"]*)")?>/g)].map(m => ({ value: m[1], dataset: { f: m[2] } })); this.value = this.options[0].value } };
const sd = { textContent: "" }, win = { querySelector: q => q === ".sd" ? sd : list };
let disk = [{ plik: "stary.sTRXdr" }];
const api = new Function("win", "window", "fetch", "zerr", "esc", "lx", "pl", "P", "s3SetNames", "s3SetLabel", "s3SetDesc", "S3SETS0", src.slice(a, b) + ";return {readFiles,fsel}")(
  win, { addEventListener() {} }, async () => ({ json: async () => disk }), async () => {}, x => x, x => x, () => true, {}, S.s3SetNames, S.s3SetLabel, S.s3SetDesc, S.S3SETS0);
(async () => {
  await api.readFiles();
  assert.strictEqual(api.fsel(), undefined, "po otwarciu okna zaznaczony gotowy zestaw, nie plik");
  assert.ok(list.options.some(o => o.dataset.f === "stary.sTRXdr"), "plik na liście");
  disk = [{ plik: "od Tomka (1).sTRXdr" }, ...disk]; await api.readFiles();
  assert.strictEqual(api.fsel(), "od Tomka (1).sTRXdr", "nowy plik zaznacza się sam");
  await api.readFiles(); assert.strictEqual(api.fsel(), "od Tomka (1).sTRXdr", "wybór zostaje");
  assert.ok(/function loadSet\(\)\{if\(fsel\(\)\)\{fLoad\(fsel\(\)\);return\}/.test(src)); assert.ok(/function delSet\(\)\{if\(fsel\(\)\)/.test(src));
  console.log("s3pliki OK");
})().catch(e => { console.error(e); process.exit(1) });
