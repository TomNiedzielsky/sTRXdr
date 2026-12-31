// SPDX-License-Identifier: GPL-3.0-only
// updInfo (web/app.js): te same dane w kolejnej ramce widma nie zapisują niczego w oknie (zbędne malowanie = procesor).
const assert = require("assert"), fs = require("fs"), path = require("path");
const src = fs.readFileSync(path.join(__dirname, "../web/app.js"), "utf8");
const i = src.indexOf("function updInfo("), j = src.indexOf("function renderStatus(", i), k = src.indexOf("const setTxt=");
let writes = 0; const els = {};
const el = () => { let t = "", h = "", n; return { classList: { toggle() {} }, dataset: { get note() { return n }, set note(v) { writes++; n = v } },
  get textContent() { return t }, set textContent(v) { writes++; t = String(v) }, get innerHTML() { return h }, set innerHTML(v) { writes++; h = v } } };
const $ = (id) => els[id] = els[id] || el();
let cat = { connected: true, fa: 14200000, md: "2" };
const upd = new Function("$", "getCat", `const P={zoom:1},KAX=.93,CATMD={2:"USB"},OPN=["LSB","USB"],vfoHz=(c,v)=>c&&c.fa||v,fmtVFO=h=>String(h),vfoText=(id,h)=>fmtVFO(h),fmtMHz=(h,d)=>(h/1e6).toFixed(d),L=()=>({approx:"ok",diag:"d"});
  return (f,tx)=>{const catState=getCat();${k > 0 && k < i ? src.slice(k, i) : ""}${src.slice(i, j)};updInfo(f,tx)}`)($, () => cat);
const f = { vfoA: 14200000, op: 1, start: 14150000, end: 14250000, code: "4", r27: 0, fam: 0 };
upd(f, false); assert.ok(writes > 5);
assert.strictEqual(els.vfo.innerHTML, "14200000<small>MHz</small>"); assert.strictEqual(els.opmode.textContent, "USB"); assert.strictEqual(els.span.textContent, "100 kHz");
writes = 0; upd(f, false); assert.strictEqual(writes, 0, "te same dane – zapisów: " + writes);
cat = { connected: true, fa: 14200100, md: "2" }; upd(f, true); // zmiana częstotliwości i nadawanie widoczne od razu
assert.strictEqual(els.vfo.innerHTML, "14200100<small>MHz</small>"); assert.strictEqual(els.banner.dataset.note, ""); // przy nadawaniu bez komunikatu
els.vfo.innerHTML = "cudzy wpis"; upd(f, true); assert.strictEqual(els.vfo.innerHTML, "14200100<small>MHz</small>"); // inny kod nadpisał – wraca
console.log("updinfo OK");
