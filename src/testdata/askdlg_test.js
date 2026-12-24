// SPDX-License-Identifier: GPL-3.0-only
// Zgłoszenie Tomka 19.12: „Zapisz” w zestawach widma 3D wyłączał program. Okienko prompt()/confirm() przeglądarki
// zatrzymuje całą stronę (widmo, audio, połączenie) – program uznawał okno za zamknięte. Teraz: web/askdlg.js.
const assert = require("assert"), fs = require("fs");
const web = f => fs.readFileSync(__dirname + "/../web/" + f, "utf8");

// 1. W plikach z polami „nazwa/opis/makro” i pytaniami nowych funkcji nie ma już okienek przeglądarki
for (const f of ["spec3dui.js", "zestawy.js", "rigprof.js", "rtty.js", "v1.js"])
  assert.ok(!/(^|[^.\w])(prompt|confirm)\(/.test(web(f)), f + ": prompt()/confirm() blokuje program");
assert.ok(/askText\(lx\("s3SetName"\)/.test(web("spec3dui.js")), "Zapisz zestaw 3D pyta nowym okienkiem");
const html = web("index.html");
assert.ok(html.includes('src="askdlg.js"') && html.indexOf('src="askdlg.js"') < html.indexOf('src="spec3dui.js"'));

// 2. Działanie okienka na prostym udawanym DOM
function el(tag) {
  const e = { tag, ls: {}, kids: [], dataset: {}, style: {}, value: "", textContent: "", focused: false,
    addEventListener(t, f) { (this.ls[t] = this.ls[t] || []).push(f) },
    fire(t, ev) { for (const f of this.ls[t] || []) f(Object.assign({ stopPropagation() { ev.stopped = true }, preventDefault() {} }, ev)) },
    remove() { body.kids = body.kids.filter(k => k !== this); delete byId[this.id] },
    focus() { this.focused = true }, select() {},
    set innerHTML(h) { this._h = h; this.parts = { ".mhead": el("div"), "input": /<input/.test(h) ? el("input") : null,
      '[data-a="ok"]': Object.assign(el("button"), { dataset: { a: "ok" } }), '[data-a="no"]': Object.assign(el("button"), { dataset: { a: "no" } }) } },
    querySelector(s) { return this.parts[s] || null } };
  return e;
}
const byId = {}, body = { kids: [], appendChild(e) { this.kids.push(e); byId[e.id] = e } };
global.document = { body, createElement: el, getElementById: id => byId[id] || null };
global.bgClick = require("../web/windrag.js").bgClick;
const { askText, askYes } = require("../web/askdlg.js");

let got = "x";
let w = askText("Nazwa zestawu:", "2026-12-19 18:00 UTC", v => { got = v });
assert.strictEqual(w.parts[".mhead"].textContent, "Nazwa zestawu:");
assert.strictEqual(w.parts.input.value, "2026-12-19 18:00 UTC");
assert.ok(w.parts.input.focused, "pole od razu gotowe do pisania");
assert.strictEqual(got, "x", "nic nie czeka – program działa dalej, wynik przychodzi później");
w.parts.input.value = "Moje SSB";
const ev = { key: "Enter" }; w.fire("keydown", ev);
assert.strictEqual(got, "Moje SSB"); assert.ok(ev.stopped, "klawisze nie trafiają do PTT/strojenia");
assert.strictEqual(body.kids.length, 0, "okienko znika");

w = askText("?", "a", v => { got = v }); w.fire("keydown", { key: "Escape" }); assert.strictEqual(got, null);
w = askText("?", "a", v => { got = v }); w.fire("click", { target: w.parts['[data-a="no"]'] }); assert.strictEqual(got, null);
const sp = { key: " ", code: "Space" }; w = askYes("Usunąć?", () => {}); w.fire("keydown", sp); assert.ok(sp.stopped, "spacja nie nadaje");
// zaznaczanie tekstu z puszczeniem myszy obok okienka go nie zamyka; prawdziwe kliknięcie w tło – tak
got = "x"; w = askText("?", "a", v => { got = v }); w.fire("pointerdown", { target: w.parts.input }); w.fire("click", { target: w }); assert.strictEqual(got, "x");
w.fire("pointerdown", { target: w }); w.fire("click", { target: w }); assert.strictEqual(got, null);

let yes = 0, no = 0;
w = askYes("Usunąć?", () => yes++, () => no++); w.fire("click", { target: w.parts['[data-a="ok"]'] });
w = askYes("Usunąć?", () => yes++, () => no++); w.fire("keydown", { key: "Escape" });
w.fire("click", { target: w.parts['[data-a="ok"]'] }); // po zamknięciu nic się nie dzieje
assert.deepStrictEqual([yes, no], [1, 1]);
askText("a", "", () => {}); askText("b", "", () => {}); assert.strictEqual(body.kids.length, 1, "jedno okienko naraz");
console.log("askdlg OK");
