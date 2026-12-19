// SPDX-License-Identifier: GPL-3.0-only
// 3.2.0: przycisk „Otwórz folder programu” w pomocy FTDI (web/opendir.js, użycie w app.js).
const assert = require("assert"), fs = require("fs");
const { openDirBtn } = require("../web/opendir.js");
assert.ok(openDirBtn(true).includes("data-open-exe") && openDirBtn(true).includes("Otwórz folder programu"));
assert.ok(openDirBtn(false).includes("Open program folder"));
const app = fs.readFileSync(__dirname + "/../web/app.js", "utf8");
// przy każdym kroku „skopiuj do folderu programu” (PL i ENG, LibFT4222 i ftd2xx) jest przycisk
assert.strictEqual((app.match(/\$\{openDirBtn\(pl\)\}/g) || []).length, 4);
// okno pomocy nie jest przerysowywane co 0,5 s (inaczej przycisku nie da się kliknąć)
assert.ok(/if\(hh!==helpLast\)/.test(app));
const html = fs.readFileSync(__dirname + "/../web/index.html", "utf8");
assert.ok(html.indexOf('src="opendir.js"') < html.indexOf('src="app.js"'));
assert.ok(/id="ftdiPick"[\s\S]{0,300}data-open-exe/.test(html));
console.log("opendir OK");
