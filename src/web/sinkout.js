// SPDX-License-Identifier: GPL-3.0-only
// sTRXdr — wyjście kontekstu audio na wybraną kartę dźwiękową (odsłuch RX i modulacja TX osobno).
// Chrome/Edge: AudioContext.setSinkId – jak dotąd, bez zmian.
// Firefox nie ma AudioContext.setSinkId i gra zawsze na domyślną kartę systemu (zgłoszenie SP2CHA 20.12, Arch + PipeWire:
// modulacja szła do głośników laptopa zamiast do FT-710, do tego sprzężenie) → zapas: strumień z kontekstu
// (MediaStreamDestination) odtwarzany w elemencie <audio> z setSinkId (Firefox 116+).
"use strict";
function sinkOut(ctx, dev, toast) {
  const err = e => { toast && toast("Audio: " + ((e && e.message) || e)); };
  const elOk = typeof Audio !== "undefined" && Audio.prototype && "setSinkId" in Audio.prototype;
  if (ctx.setSinkId || !elOk) {
    const s = { dest: ctx.destination, el: null, set: d => ctx.setSinkId ? ctx.setSinkId(d || "").catch(err) : Promise.resolve(), play() { }, close() { } };
    return (dev && ctx.setSinkId ? s.set(dev) : Promise.resolve()).then(() => s);
  }
  const md = ctx.createMediaStreamDestination(), el = new Audio(); el.srcObject = md.stream;
  const s = { dest: md, el, set: d => el.setSinkId(d || "").catch(err), play: () => Promise.resolve(el.play()).catch(() => { }),
    close() { try { el.pause(); el.srcObject = null; } catch (e) { } } };
  return s.set(dev).then(() => { s.play(); return s; });
}
if (typeof module !== "undefined") module.exports = { sinkOut };
