// SPDX-License-Identifier: GPL-3.0-only
// Tarcza rotora: miejsce na mapie = kierunek anteny, granice obrotu, prawdziwe lądy, ląd z antypodami.
"use strict";
const assert = require("assert");
const { rdProj, rdAz, rdOff, rdIn } = require("../web/rotdial.js");
const me = { lat: 50, lon: 20 };
// klik w stację na mapie daje ten sam azymut co program (wzór jak bearing w dxmap.go)
const D = Math.PI / 180, brg = (a, b) => { const d = (b.lon - a.lon) * D;
  return (Math.round(Math.atan2(Math.sin(d) * Math.cos(b.lat * D), Math.cos(a.lat * D) * Math.sin(b.lat * D) - Math.sin(a.lat * D) * Math.cos(b.lat * D) * Math.cos(d)) / D) + 360) % 360; };
for (const p of [{ lat: 41, lon: -74 }, { lat: 35.7, lon: 139.7 }, { lat: -33.9, lon: 151.2 }, { lat: -34, lon: 18.5 }])
  assert.strictEqual(rdAz(...rdProj(me, p.lat, p.lon)), brg(me, p), JSON.stringify(p));
for (const [x, y, w] of [[0, -.5, 0], [.5, 0, 90], [0, .5, 180], [-.5, 0, 270], [0, 0, null], [.8, .8, null]]) assert.strictEqual(rdAz(x, y), w);
const eq = rdProj({ lat: 0, lon: 0 }, 0, 90); assert.ok(Math.abs(eq[0] - .5) < 1e-9 && Math.abs(eq[1]) < 1e-9, "90° = połowa promienia");
// granice: pełny obrót i zakładka = nic; 10–350 = 20° wokół północy; -90–90 = południowa połowa
assert.strictEqual(rdOff(0, 360), null); assert.strictEqual(rdOff(0, 450), null); assert.strictEqual(rdOff(-180, 180), null);
assert.deepStrictEqual(rdOff(10, 350), [350, 20]); assert.deepStrictEqual(rdOff(-90, 90), [90, 180]);
// obrysy z programu: Polska i środek Australii to ląd, środek Pacyfiku nie
const land = JSON.parse(require("fs").readFileSync(__dirname + "/../web/land.json", "utf8")), on = (a, o) => land.some(r => rdIn(r, a, o));
assert.ok(on(52, 19)); assert.ok(on(-25, 134)); assert.ok(!on(0, -150));
console.log("rotdial OK");
