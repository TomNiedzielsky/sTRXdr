// SPDX-License-Identifier: GPL-3.0-only
// Zgłoszenie SP2CHA 20.12 (Arch Linux + PipeWire, Firefox, FT-710): PTT działa, ale modulacja nie dochodzi do radia –
// Firefox nie ma AudioContext.setSinkId, więc odsłuch i modulacja szły na domyślną kartę (głośniki laptopa, sprzężenie).
// web/sinkout.js: Chrome jak dotąd (ctx.setSinkId), Firefox przez <audio>.setSinkId. Uruchom z src: node testdata/sinkout_test.js
"use strict";
const assert = require("assert"), fs = require("fs");
const web = f => fs.readFileSync(__dirname + "/../web/" + f, "utf8");
const { sinkOut } = require("../web/sinkout.js");

function fakeCtx(withSink) {
  const c = { destination: { name: "dest" }, sinks: [],
    createMediaStreamDestination() { return { name: "msd", stream: { id: "strumien" } }; } };
  if (withSink) c.setSinkId = d => { c.sinks.push(d); return Promise.resolve(); };
  return c;
}
let els = [];
class FakeAudio { constructor() { this.sinks = []; this.playing = false; els.push(this); }
  setSinkId(d) { this.sinks.push(d); return Promise.resolve(); } play() { this.playing = true; return Promise.resolve(); } pause() { this.playing = false; } }

(async () => {
  // 1. Chrome (AudioContext.setSinkId) – bez zmian: wyjście kontekstu, karta przez ctx.setSinkId, bez <audio>
  global.Audio = FakeAudio; els = [];
  let c = fakeCtx(true), s = await sinkOut(c, "kodek-710");
  assert.strictEqual(s.dest, c.destination); assert.deepStrictEqual(c.sinks, ["kodek-710"]); assert.strictEqual(els.length, 0);
  await s.set("glosniki"); assert.deepStrictEqual(c.sinks, ["kodek-710", "glosniki"], "zmiana wyjścia w locie (Chrome)");
  c = fakeCtx(true); await sinkOut(c, ""); assert.deepStrictEqual(c.sinks, [], "brak wyboru = domyślna karta, jak dotąd");

  // 2. Firefox (brak ctx.setSinkId) – BEZ poprawki dźwięk szedł na domyślną kartę; teraz strumień → <audio> na wybraną kartę
  c = fakeCtx(false); els = []; s = await sinkOut(c, "kodek-710");
  assert.strictEqual(s.dest.name, "msd", "Firefox: wyjście przez MediaStreamDestination");
  assert.strictEqual(els.length, 1); assert.strictEqual(els[0].srcObject.id, "strumien");
  assert.deepStrictEqual(els[0].sinks, ["kodek-710"], "Firefox: modulacja na kodek radia"); assert.ok(els[0].playing);
  await s.set("glosniki"); assert.deepStrictEqual(els[0].sinks, ["kodek-710", "glosniki"], "zmiana wyjścia w locie (Firefox)");
  s.close(); assert.ok(!els[0].playing && els[0].srcObject === null, "zamknięcie toru zwalnia <audio>");

  // 3. Błąd karty → komunikat, tor działa dalej
  c = fakeCtx(false); let msg = ""; FakeAudio.prototype.setSinkId = () => Promise.reject(new Error("NotFoundError"));
  s = await sinkOut(c, "zla", m => { msg = m; }); assert.ok(/NotFoundError/.test(msg) && s.dest.name === "msd");

  // 4. Przeglądarka bez żadnego setSinkId – jak dotąd ctx.destination
  delete FakeAudio.prototype.setSinkId; c = fakeCtx(false); s = await sinkOut(c, "kodek-710"); assert.strictEqual(s.dest, c.destination);

  // 5. Wpięcie w program: RX i TX przez sinkOut, wyjście TX do sink.dest, zmiana odsłuchu przez sink.set
  const a = web("audio.js");
  assert.ok(!/ctx\.setSinkId/.test(a), "audio.js nie woła już ctx.setSinkId bezpośrednio");
  assert.strictEqual((a.match(/sink = await sinkOut\(ctx, opts\.outDev/g) || []).length, 2, "RX i TX");
  assert.ok(/node\.connect\(sink\.dest\)/.test(a) && /t\.out\.connect\(t\.sink \? t\.sink\.dest/.test(a));
  assert.ok(/host\.rx\.sink\.set\(el\.value/.test(web("panel.js")));
  const h = web("index.html"); assert.ok(h.indexOf('src="sinkout.js"') > 0 && h.indexOf('src="sinkout.js"') < h.indexOf('src="audio.js"'));
  console.log("ok sinkout");
})().catch(e => { console.error(e); process.exit(1); });
