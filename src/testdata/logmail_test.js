// SPDX-License-Identifier: GPL-3.0-only
// Mail z dziennikiem (web/logmail.js): adres, temat, treść z nazwą pliku; okienko z nazwą pliku; komplet języków.
const assert=require("assert"),fs=require("fs"),path=require("path"),vm=require("vm");
const R=f=>fs.readFileSync(path.join(__dirname,"..","web",f),"utf8"),added=[],copied=[];
const c={T:{pl:{},en:{}},esc:s=>String(s).replace(/&/g,"&amp;").replace(/</g,"&lt;"),location:{href:""},navigator:{clipboard:{writeText:t=>{copied.push(t);return Promise.resolve()}}},
  document:{getElementById:()=>null,createElement:()=>({style:{},addEventListener(t,f){this.click=f},remove(){this.gone=true}}),body:{appendChild:e=>added.push(e)}}};
c.window=c;c.lx=k=>c.T.pl[k]||k;vm.createContext(c);for(const f of ["i18n.js","news.js","logmail.js"])vm.runInContext(R(f),c);
const m={path:"C:\\Users\\Jan Kowalski\\AppData\\Roaming\\sTRXdr\\logi\\sTRXdr-logi-20261230-101500.zip",info:"sTRXdr 3.6.0 · Icom IC-7300 · windows"};
c.logMail(m);const u=new URL(c.location.href);
assert.strictEqual(u.protocol+u.pathname,"mailto:sq9tn.cq@gmail.com");
assert.ok(u.searchParams.get("subject").startsWith(m.info));const b=u.searchParams.get("body");
assert.ok(b.includes("sTRXdr-logi-20261230-101500.zip")&&b.includes("\r\n"));assert.ok(!b.includes("Kowalski"),"bez ścieżki z nazwą użytkownika");
assert.ok(added[0].innerHTML.includes("sTRXdr-logi-20261230-101500.zip")&&!added[0].innerHTML.includes("Kowalski"));
c.location.href="";added[0].click({target:{dataset:{a:"mail"}}});assert.ok(c.location.href.startsWith("mailto:"));
added[0].click({target:{dataset:{a:"copy"}}});assert.deepStrictEqual(copied,["sq9tn.cq@gmail.com"]);assert.ok(!added[0].gone);
added[0].click({target:{dataset:{a:"ok"}}});assert.ok(added[0].gone);
for(const t of [c.T.en,...["de","ar","ru","it","fr","es","pt"].map(l=>c.TX[l])])for(const k of Object.keys(c.T.pl))assert.ok(t[k]&&(k!=="lmT"||t[k].includes("{f}")),k);
console.log("logmail OK");
