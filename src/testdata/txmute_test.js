// 2.0.0 (t544): „absolutna cisza” toru TX poza aktywnym PTT; odbiór wyciszany tylko przy PTT programu (jak beta/s710dr).
// Uruchom z src: node testdata/txmute_test.js
"use strict";
const fs = require("fs"), vm = require("vm");
const assert = (c, m) => { if (!c) { console.error("FAIL:", m); process.exit(1); } };
const ctx = { window: {}, navigator: {}, console, setTimeout, clearTimeout, lx: k => k };
vm.createContext(ctx);
vm.runInContext(fs.readFileSync("web/audio.js", "utf8") + "\n;this.S710A=S710A;this.S710Host=S710Host;", ctx);
const { S710A, S710Host } = ctx;

// --- bramki TX ---
let g = S710A.txGates(null, "me");
assert(!g.gate && !g.mic && !g.rem && !g.key && !g.out, "bez PTT wszystko zamknięte");
g = S710A.txGates({ on: false, owner: "me", kind: "local" }, "me");
assert(!g.gate && !g.mic && !g.out, "PTT off: zamknięte");
g = S710A.txGates({ on: true, owner: "other", kind: "local" }, "me");
assert(g.gate && !g.mic && !g.rem && !g.key && g.out, "cudze PTT lokalne: mikrofon PC zamknięty");
g = S710A.txGates({ on: true, owner: "me", kind: "local" }, "me");
assert(g.mic && !g.rem && !g.key && g.out, "moje PTT: mikrofon PC");
g = S710A.txGates({ on: true, owner: "x", kind: "remote" }, "me");
assert(g.rem && !g.mic && !g.key, "telefon: tylko remGate");
g = S710A.txGates({ on: true, owner: "keyer", kind: "keyer" }, "me");
assert(g.key && !g.mic && !g.rem, "keyer: tylko keyGate");

// --- host: fałszywy graf TX ---
const gain = () => ({ gain: { v: 0, setTargetAtTime(v) { this.v = v; } }, linked: false, connect() { this.linked = true; }, disconnect() { this.linked = false; } });
const posts = [];
const h = new S710Host({ toast() { }, onState() { } });
h.rx = { node: { port: { postMessage: m => posts.push(m) } } };
h.dsp = { muteOnTx: true };
const T = { ctx: { currentTime: 0, destination: {} }, gate: gain(), micGate: gain(), remGate: gain(), keyGate: gain(), out: gain(), player: { port: { postMessage() { } } } };
h.tx = T; h.stopKeyer = () => { };
const muted = () => posts.length && posts[posts.length - 1].p.txMute;
// start: wszystko zamknięte
assert(T.out.gain.v === 0, "out startuje na 0 (zestaw testowy)");
// gruszka (radio nadaje, PTT programu nieaktywne): tor TX do radia = absolutna cisza, odbiór NIE jest wyciszany (zachowanie bety i s710dr)
h.applyPTT({ on: false }, "me");
assert(T.gate.gain.v === 0 && T.micGate.gain.v === 0 && T.remGate.gain.v === 0 && T.keyGate.gain.v === 0 && T.out.gain.v === 0, "gruszka: tor TX do radia = cisza");
assert(muted() === false, "bez PTT programu odbiór gra");
assert(typeof h.setRadioTx === "undefined", "wyciszenie przez radioTx wycofane");
// PTT telefonu
h.applyPTT({ on: true, owner: "ph", kind: "remote" }, "me");
assert(T.remGate.gain.v === 1 && T.micGate.gain.v === 0 && T.out.gain.v === 1 && muted() === true, "PTT telefonu: remGate+out, RX wyciszony");
h.applyPTT({ on: false }, "me");
assert(T.remGate.gain.v === 0 && T.out.gain.v === 0 && T.gate.gain.v === 0 && muted() === false, "po puszczeniu PTT: cisza w torze TX, RX wraca od razu");
// wyciszenie wyłączone w ustawieniach – RX nie jest wyciszany
h.dsp.muteOnTx = false; h.applyPTT({ on: true, owner: "me", kind: "local" }, "me");
assert(muted() === false, "bez opcji „wycisz przy nadawaniu” RX gra");
h.applyPTT({ on: false }, "me"); h.dsp.muteOnTx = true;
// tryb sim (replay): out nigdy się nie otwiera
h.txSilent = true; h.applyPTT({ on: true, owner: "me", kind: "local" }, "me");
assert(T.out.gain.v === 0, "txSilent: out zostaje 0");

// --- RX nie na to samo urządzenie co wyjście do radia ---
const outs = [
  { deviceId: "default", groupId: "gA", label: "Default - USB Audio CODEC" },
  { deviceId: "codec", groupId: "gA", label: "USB Audio CODEC" },
  { deviceId: "spk", groupId: "gB", label: "Głośniki" },
];
let r = S710A.rxOutSafe(outs, "", "codec");
assert(r.warn === "loopMoved" && r.dev === "spk", "domyślne = kodek radia → inne wyjście");
r = S710A.rxOutSafe(outs, "codec", "codec");
assert(r.warn === "loopMoved" && r.dev === "spk", "RX wybrany na kodek radia → inne wyjście");
r = S710A.rxOutSafe(outs, "spk", "codec");
assert(r.warn === "" && r.dev === "spk", "RX na głośniki – bez zmian");
r = S710A.rxOutSafe(outs.slice(0, 2), "", "codec");
assert(r.warn === "loop", "brak innego wyjścia → ostrzeżenie");
r = S710A.rxOutSafe(outs, "", "");
assert(r.warn === "" && r.dev === "", "bez wyjścia TX – bez zmian");

// --- wyjście toru TX odpięte od urządzenia, gdy PTT nieaktywne ---
(async () => {
  const sleep = ms => new Promise(r => setTimeout(r, ms));
  const h2 = new S710Host({ toast() { }, onState() { } });
  const T2 = { ctx: { currentTime: 0, destination: {} }, gate: gain(), micGate: gain(), remGate: gain(), keyGate: gain(), out: gain(), player: { port: { postMessage() { } } } };
  h2.tx = T2; h2.stopKeyer = () => { };
  h2.applyPTT({ on: false }, "me"); await sleep(100);
  assert(!T2.out.linked, "bez PTT wyjście TX nie jest podłączone do urządzenia");
  h2.applyPTT({ on: true, owner: "x", kind: "remote" }, "me");
  assert(T2.out.linked, "PTT telefonu: wyjście podłączone");
  h2.applyPTT({ on: false }, "me"); await sleep(100);
  assert(!T2.out.linked, "po puszczeniu PTT wyjście odpięte");
  h2.applyPTT({ on: true, owner: "me", kind: "local" }, "me"); h2.applyPTT({ on: false }, "me"); h2.applyPTT({ on: true, owner: "me", kind: "local" }, "me"); await sleep(100);
  assert(T2.out.linked, "szybkie puść/wciśnij: wyjście zostaje podłączone");

  // --- starty toru TX są szeregowane (brak osieroconych kontekstów) ---
  const h3 = new S710Host({ toast() { }, onState() { } });
  let run = 0, maxRun = 0, n = 0;
  h3._startTX = async () => { run++; maxRun = Math.max(maxRun, run); n++; await sleep(20); run--; };
  await Promise.all([h3.startTX({}), h3.startTX({}), h3.startTX({})]);
  assert(n === 3 && maxRun === 1, "startTX szeregowany: max równoległych = " + maxRun);
  console.log("txmute OK");
})();
