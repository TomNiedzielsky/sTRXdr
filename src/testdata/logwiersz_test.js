// SPDX-License-Identifier: GPL-3.0-only
// Lista logu: wiersz mieści się w panelu (domyślnie 340 px, na listę zostaje 318), a na znak zostaje co najmniej 66 px (SP9XYZ/P).
"use strict";
const assert = require("assert"), fs = require("fs"), R = f => fs.readFileSync(__dirname + "/../web/" + f, "utf8");
const css = R("app.css"), row = R("panel.js").match(/<div class="lrow">.*?<button class="btn sm ldel"/)[0];
const gap = +css.match(/\n\.lrow\{[^}]*gap:(\d+)px/)[1];
const cells = (row.match(/<span class="mono|<span>|<a class="c"|<button/g) || []).length;
for (const sel of ["\n.lrow{", "body.t12 .lrow{"]) {
  const i = css.indexOf(sel); assert.ok(i >= 0, sel);
  const cols = css.slice(i).match(/grid-template-columns:([^;}]+)/)[1].trim().split(/\s+(?![^(]*\))/);
  assert.strictEqual(cols.length, cells, sel + " kolumn tyle, ile pól w wierszu");
  const px = cols.filter(c => /^\d+px$/.test(c)).reduce((s, c) => s + parseInt(c), 0);
  assert.ok(318 - px - gap * (cols.length - 1) >= 66, sel + " na znak zostaje " + (318 - px - gap * (cols.length - 1)) + " px");
}
console.log("logwiersz OK");
