// SPDX-License-Identifier: GPL-3.0-only
// Czaty: nowy tekst przewija na dół, dopóki użytkownik nie przewinie w górę; powrót na dół włącza przewijanie znowu.
const assert = require("assert"), fs = require("fs"), path = require("path");
global.addEventListener = () => {};
const { chatEnd, chatUp } = require("../web/chatscroll.js");
const h = {}, el = { scrollHeight: 1000, clientHeight: 200, _t: 0, addEventListener: (e, f) => (h[e] = h[e] || []).push(f),
  get scrollTop() { return this._t; }, set scrollTop(v) { this._t = Math.max(0, Math.min(v, this.scrollHeight - this.clientHeight)); } };
const fire = e => (h[e] || []).forEach(f => f({})), add = n => { el.scrollHeight += n; chatEnd(el); }, to = t => { fire("wheel"); el.scrollTop = t; fire("scroll"); };
chatEnd(el); assert.strictEqual(el.scrollTop, 800);
fire("scroll"); add(50); assert.strictEqual(el.scrollTop, 850, "na dole – idzie za tekstem");
to(845); add(50); assert.strictEqual(el.scrollTop, 845, "pierwszy mały ruch w górę już wystarcza");
to(300); add(50); add(50); assert.strictEqual(el.scrollTop, 300, "czytanie starszych: widok stoi"); assert.ok(chatUp(el));
to(500); add(50); assert.strictEqual(el.scrollTop, 500, "w dół, ale nie do końca – dalej stoi");
to(el.scrollHeight); add(50); assert.strictEqual(el.scrollTop, el.scrollHeight - 200, "wrócił na dół – znowu idzie"); assert.ok(!chatUp(el));
// przeniesienie panelu FT8/FT4 albo ukrycie zakładki zeruje przewinięcie – to nie jest ruch użytkownika
const now = Date.now; Date.now = () => now() + 6e4; el.scrollTop = 0; fire("scroll"); add(10); assert.strictEqual(el.scrollTop, el.scrollHeight - 200);
// pasek przewijania trzymany długo
fire("pointerdown"); Date.now = () => now() + 12e4; el.scrollTop = 100; fire("scroll"); add(10); assert.strictEqual(el.scrollTop, 100);
el.scrollHeight = 150; el.scrollTop = 0; chatEnd(el); assert.ok(!chatUp(el), "po wyczyszczeniu czatu od nowa");
// nikt nie przewija czatu na siłę obok chatEnd
for (const f of ["v1.js", "psk.js", "rtty.js", "tlumacz.js", "winlink.js"]) {
  const s = fs.readFileSync(path.join(__dirname, "../web", f), "utf8");
  assert.ok(!/scrollTop\s*=\s*(1e9|\w+\.scrollHeight)/.test(s), f); assert.ok(s.includes("chatEnd("), f); }
console.log("chatscroll OK");
