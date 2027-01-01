// SPDX-License-Identifier: GPL-3.0-only
// Treść ostrzeżenia o burzy: godzina lokalna albo „teraz”; ptaszek zapisuje się razem ze Stacją.
const assert=require("assert"),fs=require("fs"),{stormText}=require("../web/storm.js");
const t={st:"ok. {t}",stNow:"teraz"},at=new Date(2027,6,1,16,5).getTime();
assert.strictEqual(stormText(t,at,at-3600000),"ok. 16:05");
assert.strictEqual(stormText(t,at,at-300000),"teraz");
assert.strictEqual(stormText(t,at,at+3600000),"teraz");
const w=f=>fs.readFileSync(__dirname+"/../web/"+f,"utf8");
assert.match(w("index.html"),/id="stStorm"/);assert.match(w("v1.js"),/StormOff:!\$\("stStorm"\)\.checked/);assert.match(w("setkeep.js"),/"stStorm"/);
for(const f of ["i18n.js","m/i18n.js"])assert.strictEqual(w(f).split('"stormN":').length-1,7,f+": 7 języków");
console.log("storm OK");
