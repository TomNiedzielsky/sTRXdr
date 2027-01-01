// SPDX-License-Identifier: GPL-3.0-only
// Karta QSL (web/qslcard.js): podpisy z łączności, kamera widzi obie stacje, poprawny plik PDF.
const assert=require("assert");Object.assign(global,require("../web/globe-core.js"));const Q=require("../web/qslcard.js");
const q={t:Date.UTC(2026,11,30,7,5),f:14074000,band:"20m",mode:"FT8",rsts:"-12",rstr:"-08"};
assert.deepStrictEqual(Q.qslRows(q,1234.4,57,false),[["DATE","2026-12-30"],["UTC","07:05"],["BAND","20 m"],["MHz","14.074"],["MODE","FT8"],["RST","-12"],["DISTANCE","1234 km"],["AZIMUTH","57°"]]);
assert.deepStrictEqual(Q.qslRows({...q,rsts:"",f:0},1234,57,true).slice(4),[["DISTANCE","~ 1230 km"],["AZIMUTH","~ 57°"]],"miejsce przybliżone i puste pola");
assert.strictEqual(Q.qslRows(q,null,0).length,6,"bez miejsca nie ma odległości");
for(const [la,lo] of [[50.1,19.5],[51,10],[40,-74],[-37,175],[-50,-160],[-50.2,-161],[50.3,19]]){const a=gV(50.3,19),b=gV(la,lo),c=Q.qslCam(a,b);
  assert.ok(Math.abs(Math.hypot(...c.v)-1)<1e-9&&c.R>=500&&c.R<=1500,"kamera "+[la,lo]);
  if(gKm(a,b)<17500)assert.ok(gDot(a,c.v)>.084&&gDot(b,c.v)>.084,"obie stacje przed kulą "+[la,lo])}
const m=Q.qslMailto("a&b@x.org",{...q,call:"DL1ABC",name:"Hans M"},{call:"SQ9TN",name:"Tomasz"});assert.ok(m.startsWith("mailto:a%26b@x.org?subject=QSL%20DL1ABC%20de%20SQ9TN&body=Hello%20Hans%2C")&&m.includes("UTC%2007%3A05")&&m.endsWith("Tomasz%20SQ9TN"),m);
const jpg=Uint8Array.from({length:3000},(_,i)=>i%256),p=Buffer.from(Q.qslPdf(jpg,Q.QSL_W,Q.QSL_H)),s=p.toString("latin1");
assert.ok(s.startsWith("%PDF-1.4")&&s.endsWith("%%EOF\n")&&p.includes(Buffer.from(jpg)));
const x=+/startxref\n(\d+)/.exec(s)[1];assert.ok(s.slice(x).startsWith("xref"));
s.slice(x).match(/\d{10} 00000 n/g).forEach((l,i)=>assert.ok(s.slice(+l.slice(0,10)).startsWith(i+1+" 0 obj"),"obiekt "+(i+1)));
assert.ok(Math.abs(Q.QSL_W/Q.QSL_H-140/90)<.001,"proporcje karty");
console.log("qslcard OK");
