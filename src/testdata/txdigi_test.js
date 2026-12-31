// SPDX-License-Identifier: GPL-3.0-only
// Tor nadawania (web/audio.js): emisje cyfrowe (FT8/PSK31/RTTY/SSTV, ramka 'T' → ft8Play) idą do radia BEZ filtra pasma TX
// i kompresora TX; mikrofon i komunikaty głosowe F1–F4 (keyerPlay) nadal przez filtr i kompresor. Bramka cyfrowa otwiera się
// tylko przy PTT „keyer” (ta sama zasada co dotąd), bez PTT – cisza.
// Uruchom z src: node testdata/txdigi_test.js
"use strict";
const fs = require("fs"), vm = require("vm");
const assert = (c, m) => { if (!c) { console.error("FAIL:", m); process.exit(1); } };

// sztuczny Web Audio: węzły zapamiętują, do czego są podłączone
let nodes = [];
const param = v => ({ value: v, v, setTargetAtTime(x) { this.v = x; this.value = x; } });
function node(kind) { const n = { kind, outs: [], connect(t) { this.outs.push(t); return t; }, disconnect() { this.outs = []; } }; nodes.push(n); return n; }
class FakeCtx {
  constructor() { this.state = "running"; this.currentTime = 0; this.destination = node("destination"); this.audioWorklet = { addModule: async () => { } }; }
  createGain() { const n = node("gain"); n.gain = param(1); return n; }
  createBiquadFilter() { const n = node("biquad"); n.frequency = param(0); n.Q = param(0); return n; }
  createDynamicsCompressor() { const n = node("comp"); for (const k of ["threshold", "ratio", "attack", "release"]) n[k] = param(0); return n; }
  createBuffer(ch, n) { return { getChannelData: () => new Float32Array(n), duration: n / 16000 }; }
  createBufferSource() { const n = node("src"); n.start = () => { }; n.stop = () => { }; return n; }
  async decodeAudioData() { return { duration: 1 }; }
  async close() { }
}
class FakeWorklet { constructor() { const n = node("worklet"); n.port = { postMessage() { } }; return n; } }
const ctx = { window: {}, navigator: {}, console, setTimeout, clearTimeout, setInterval: () => 0, clearInterval() { }, lx: k => k,
  AudioContext: FakeCtx, AudioWorkletNode: FakeWorklet, fetch: async () => ({ ok: true, arrayBuffer: async () => new ArrayBuffer(8) }) };
vm.createContext(ctx);
vm.runInContext(fs.readFileSync("web/sinkout.js", "utf8"), ctx); // jak w index.html: sinkout.js przed audio.js
vm.runInContext(fs.readFileSync("web/audio.js", "utf8") + "\n;this.S710Host=S710Host;", ctx);

// czy z węzła a da się dojść do b; przez = rodzaje węzłów po drodze
function paths(a, b, seen = new Set(), via = []) {
  if (a === b) return [via];
  if (seen.has(a)) return []; seen.add(a);
  let out = []; for (const n of a.outs) out = out.concat(paths(n, b, new Set(seen), via.concat(a.kind)));
  return out;
}

(async () => {
  const h = new ctx.S710Host({ toast(m) { console.log("toast", m); }, onState() { } });
  await h.startTX({ outDev: "", micDev: "none", micGain: 0, txHP: 120, txLP: 2900, txComp: true });
  const t = h.tx;
  assert(t && t.digGate, "tor TX ma bramkę cyfrową");
  // FT8: sygnał z serwera
  const buf = new ArrayBuffer(9 + 3200), dv = new DataView(buf); dv.setUint8(0, 0x54); dv.setBigInt64(1, 0n, true);
  const sent = []; h.ft8Play(buf, m => sent.push(m));
  const ft8 = nodes.filter(n => n.kind === "src").pop();
  assert(ft8.outs[0] === t.digGate, "FT8 podłączony do bramki cyfrowej");
  const pd = paths(ft8, t.out);
  assert(pd.length === 1 && !pd[0].includes("biquad") && !pd[0].includes("comp"), "FT8 → wyjście bez filtra i kompresora: " + JSON.stringify(pd));
  // komunikat głosowy F1: nadal przez filtr pasma i kompresor
  await h.keyerPlay(1, () => { });
  const voice = nodes.filter(n => n.kind === "src").pop();
  assert(voice !== ft8 && voice.outs[0] === t.keyGate, "F1 podłączony do bramki keyera");
  const pv = paths(voice, t.out);
  assert(pv.length === 1 && pv[0].filter(k => k === "biquad").length === 2 && pv[0].includes("comp"), "F1 → filtr HP+LP i kompresor: " + JSON.stringify(pv));
  // bramki: cyfra tylko przy PTT „keyer”
  h.applyPTT({ on: false }, "me");
  assert(t.digGate.gain.v === 0, "bez PTT bramka cyfrowa zamknięta");
  h.applyPTT({ on: true, owner: "me", kind: "local" }, "me");
  assert(t.digGate.gain.v === 0, "PTT mikrofonu: bramka cyfrowa zamknięta");
  h.applyPTT({ on: true, owner: "keyer", kind: "keyer" }, "me");
  assert(t.digGate.gain.v === 1 && t.out.gain.v === 1, "PTT keyer: bramka cyfrowa i wyjście otwarte");
  h.applyPTT({ on: false }, "me");
  assert(t.digGate.gain.v === 0 && t.out.gain.v === 0, "po PTT: cisza");
  // suwak „Poziom nadawania” (web/diglevel.js): tylko emisje cyfrowe, bez niego pełny poziom jak dotąd
  assert(t.digVol.gain.v === 1, "bez ustawienia: 100%");
  assert(ft8.outs[0].outs[0] === t.digVol && t.keyGate.outs[0] !== t.digVol, "poziom tylko na torze cyfrowym");
  h.setTxParams({ digLvl: 30 });
  assert(t.digVol.gain.v === 0.3 && t.micGain.gain.v === 1 && t.digGate.gain.v === 0, "30%: ciszej tylko cyfra, bramka PTT nietknięta");
  h.applyPTT({ on: true, owner: "keyer", kind: "keyer" }, "me");
  assert(t.digGate.gain.v === 1 && t.digVol.gain.v === 0.3, "nadawanie zachowuje poziom");
  h.applyPTT({ on: false }, "me");
  await h.startTX({ outDev: "", micDev: "none", digLvl: 45 });
  assert(h.tx.digVol.gain.value === 0.45, "poziom po ponownym otwarciu toru");
  await h.startTX({ outDev: "", micDev: "none", digLvl: 500 });
  assert(h.tx.digVol.gain.value === 1, "zła wartość = 100%, nigdy głośniej");
  console.log("txdigi OK");
})().catch(e => { console.error("FAIL", e); process.exit(1); });
