// t584: wybór audio zapisany w sTRXdr.json (ui) ma wrócić do okna, gdy localStorage okna jest puste / bez wyboru audio
// (inny port = nowy origin, wyczyszczone dane okna), ale nigdy nie nadpisuje wyboru zrobionego w oknie.
"use strict";
const fs = require("fs"), assert = require("assert");
const app = fs.readFileSync("web/app.js", "utf8");
const i = app.indexOf("const AUDIO_KEYS="), j = app.indexOf("\n}\n", i);
const code = app.slice(i, j + 2);
let P = {}; const save = () => {};
const restore = new Function("getP", code + "\nreturn (ui)=>{P=getP();return audioRestoreFromServer(ui)};")(() => P);
const srv = { aIn: "cin", aOut: "hout", txOut: "cout", aInDev: { label: "Mikrofon (2 — USB Audio Device) (0d8c:0013)" } };
// 1) okno puste, serwer ma wybór -> przejmuje
P = {}; assert.strictEqual(restore(srv), true); assert.strictEqual(P.aIn, "cin"); assert.strictEqual(P.txOut, "cout"); assert.strictEqual(P.aInDev.label.includes("USB Audio Device"), true);
// 2) drugi raz (po przeładowaniu) -> nic, brak pętli
assert.strictEqual(restore(srv), false);
// 3) okno ma własny wybór -> nie ruszamy
P = { aOut: "moje" }; assert.strictEqual(restore(srv), false); assert.strictEqual(P.aOut, "moje"); assert.strictEqual(P.aIn, undefined);
// 4) serwer nic nie ma
P = {}; assert.strictEqual(restore({}), false); assert.strictEqual(restore({ aIn: "" }), false);
// 5) puste "" w oknie nie blokuje
P = { aIn: "", txOut: "" }; assert.strictEqual(restore(srv), true); assert.strictEqual(P.aIn, "cin");
// 6) import z s710dr: puste "" nie może skasować wyboru z pliku
assert(/if\(P\[k\]!=null&&P\[k\]!==""\)keep\[k\]=P\[k\]/.test(app), "uiImport keep bez pustych");
console.log("audiorestore OK");
