// SPDX-License-Identifier: GPL-3.0-only
// Decyzja Tomka 19.12: link „Kup kawę” po polsku → buycoffee.to (BLIK, przelew), inne języki → buymeacoffee.com (karta).
// Jedno źródło: web/supporters.js (coffeeURL). Test na prostym udawanym DOM.
const assert = require("assert"), fs = require("fs"), vm = require("vm");
const web = f => fs.readFileSync(__dirname + "/../web/" + f, "utf8");
const PL = "https://buycoffee.to/sq9tn", INT = "https://buymeacoffee.com/strxdr";

function run(lang, pathname = "/", noSend) {
  const links = [{ dataset: {}, href: "", closest() { return this } }], ev = {}, sent = [];
  const document = {
    documentElement: { lang },
    querySelectorAll: s => (s === "a[data-coffee]" ? links : []),
    addEventListener: (n, f) => { const o = ev[n]; ev[n] = e => { o && o(e); f(e) } },
  };
  const ctx = { document, window: {}, location: { pathname } };
  if (!noSend) ctx.send = m => sent.push([m.cmd, m.value]);
  vm.runInNewContext(web("supporters.js"), ctx);
  return { w: ctx.window, links, ev, sent, document };
}

// 1. Wybór adresu wg języka
const r = run("pl");
assert.strictEqual(r.w.coffeeURL("pl"), PL);
assert.strictEqual(r.w.coffeeURL("pl-PL"), PL);
for (const l of ["en", "de", "fr", "es", "it", "pt", "ru", "ar", ""]) assert.strictEqual(r.w.coffeeURL(l), INT, l);
assert.strictEqual(r.links[0].href, PL, "po polsku kubek prowadzi do buycoffee.to");
assert.strictEqual(run("en").links[0].href, INT, "po angielsku kubek prowadzi do buymeacoffee.com");

// 2. Zmiana języka bez przeładowania: href poprawiany przy kliknięciu
r.document.documentElement.lang = "de";
r.ev.click({ target: r.links[0] });
assert.strictEqual(r.links[0].href, INT);

// 3. Przycisk „Kup kawę autorowi” i ekran PIN używają tego samego źródła
assert.ok(web("v1.js").includes('value:window.coffeeURL()'), "przycisk w Ustawieniach → Kup kawę");
assert.ok(!/COFFEE_URL/.test(web("v1.js") + web("m/m.js")), "stara stała COFFEE_URL");
const login = web("login.html");
assert.ok(login.includes("data-coffee") && login.includes('src="/supporters.js"'), "ekran PIN telefonu");

// 4. Licznik kliknięć (3.3.0): jeden klik = jedno zgłoszenie z miejscem; ekran PIN (bez „send”) nic nie wysyła i działa
for (const [p, w] of [["/", "program"], ["/m/", "telefon"]]) {
  const q = run("en", p); q.ev.pointerdown({ target: q.links[0] }); q.ev.click({ target: q.links[0] });
  assert.strictEqual(JSON.stringify(q.sent), JSON.stringify([["coffeeHit", w]]));
  q.ev.click({ target: { closest: () => null } }); assert.strictEqual(q.sent.length, 1, "inny klik nie liczy");
}
const pin = run("en", "/login.html", true); pin.ev.click({ target: pin.links[0] });
assert.strictEqual(pin.links[0].href, INT);
assert.ok(web("v1.js").includes('$("coffeeBtn").onclick=()=>{coffeeHit();'), "przycisk w Ustawieniach też liczy");
console.log("coffee_test OK");
