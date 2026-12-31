// SPDX-License-Identifier: GPL-3.0-only
// Wodospad FT8/FT4 w osobnym oknie (web/ftwin.js): otwarcie, rysowanie po zgłoszeniu się okna, „na wierzchu”, zapamiętane miejsce,
// zamknięcie; do tego historia wodospadu po zmianie rozmiaru (audioWf w v1.js).
"use strict";
const assert = require("assert"), fs = require("fs"), path = require("path"), vm = require("vm");
const web = f => fs.readFileSync(path.join(__dirname, "../web", f), "utf8");
function start(P, blocked) {
  const cls = new Set(), btn = { dataset: {}, classList: { toggle: (k, v) => btn.on = v }, blur() { }, style: {} }, S = { opened: [], drawn: [], sent: [], toasts: [], timers: [], btn, cls, P, saves: 0 };
  const c = { MODV: "", T: { pl: {}, en: {} }, P, URLSearchParams, lx: k => k, save: () => S.saves++, send: m => S.sent.push(m), showToast: t => S.toasts.push(t), ftWfArgs: ["M", "K", "TX"], audioWf: (...a) => S.drawn.push(a),
    $: id => { assert.strictEqual(id, "ftWfOut"); return btn; }, document: { body: { classList: { toggle: (k, v) => v ? cls.add(k) : cls.delete(k) } } },
    screen: { availWidth: 1920, availHeight: 1040, isExtended: false }, screenX: 0, screenY: 0, addEventListener() { }, setInterval: f => S.tick = f, setTimeout: f => S.timers.push(f), BroadcastChannel: class { constructor() { S.bc = this; } } };
  c.window = c; c.open = (url, name) => { S.opened.push(url); return blocked ? null : S.win = { closed: false, close() { this.closed = true; }, document: { getElementById: () => "CV" } }; };
  vm.createContext(c); vm.runInContext(web("modwin.js").match(/function modWantMax[^\n]*\n/)[0] + web("modwin.js").match(/function modSavedOk[\s\S]*?\}\n/)[0] + "function modAskScreens(){}\n" + web("ftwin.js"), c);
  S.cfg = () => c.onMsg({ type: "config", config: { winTop: true } }); return S;
}
let s = start({}); s.cfg(); assert.ok(!s.opened.length && !s.sent.length, "samo nic się nie otwiera");
s.btn.onclick(); assert.strictEqual(s.opened.length, 1); assert.ok(s.cls.has("ftOut") && s.btn.on && s.P.ftWin);
s.bc.onmessage({ data: { t: "fwready" } }); assert.deepStrictEqual(s.drawn[0], ["CV", null, "M", "K", "TX"], "to samo co w zakładce: znaczniki i klik TX");
assert.deepStrictEqual(JSON.parse(JSON.stringify(s.sent)), [{ cmd: "winTop", value: "sTRXdr – FT8/FT4", on: true }], "zawsze na wierzchu");
s.bc.onmessage({ data: { t: "fwpos", g: { x: 5, y: 6, w: 700, h: 900 } } }); assert.strictEqual(s.P.ftWin.h, 900);
s.win.closed = true; s.tick(); assert.ok(!s.cls.has("ftOut") && !s.btn.on && !s.P.ftWin && s.P.ftAt.h === 900, "zamknięcie okna: wodospad wraca do zakładki");
s.btn.onclick(); assert.match(s.opened[1], /g=5,6,700,900/, "ponownie w tym samym miejscu"); s.btn.onclick(); assert.ok(s.win.closed && !s.cls.has("ftOut"), "drugi klik zamyka");
s = start({ ftWin: { x: 1, y: 2, w: 300, h: 400 } }); s.timers.forEach(f => f()); assert.match(s.opened[0], /g=1,2,300,400/, "wraca po starcie programu");
s = start({}, true); s.btn.onclick(); assert.ok(s.toasts[0] === "modBlocked" && !s.cls.has("ftOut"), "zablokowane okno: wodospad zostaje w zakładce");
assert.ok(web("ftwf.html").includes("<title>sTRXdr – FT8/FT4</title>"), "tytuł, po którym program znajduje okno");
assert.ok(web("v1.css").includes("body.ftOut #ft8Wf{display:none}"));
console.log("ftwin OK");
