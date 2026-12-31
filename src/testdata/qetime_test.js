// SPDX-License-Identifier: GPL-3.0-only
// Edycja łączności (web/v210.js): godzina w zapisie 24 h UTC na każdym systemie (zgłoszenie Jeffa, Windows po amerykańsku).
const assert = require("assert"), fs = require("fs"), path = require("path");
const rd = f => fs.readFileSync(path.join(__dirname, "../web/", f), "utf8");
assert.ok(!/type="time"/.test(rd("index.html"))); // pole systemowe pokazuje AM/PM według ustawień Windows
const qeHM = new Function(rd("v210.js").match(/function qeHM\(.*/)[0] + "\nreturn qeHM")();
for (const [a, b] of [["18:30", "18:30"], ["1830", "18:30"], ["9:05", "09:05"], ["905", "09:05"], [" 00:00 ", "00:00"], ["23.59", "23:59"], ["24:00", ""], ["12:60", ""], ["6:30 PM", ""], ["", ""], ["7", ""]]) assert.strictEqual(qeHM(a), b, a);
console.log("qetime OK");
