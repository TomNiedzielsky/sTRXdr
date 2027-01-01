// SPDX-License-Identifier: GPL-3.0-only
// Wysyłanie logu do LoTW, eQSL i Club Log (web/logsend.js): liczba niewysłanych, komunikaty, komplet kodów błędów z serwera.
const assert=require("assert"),fs=require("fs"),path=require("path"),{lsLeft,lsSay}=require("../web/logsend.js");
const R=f=>fs.readFileSync(path.join(__dirname,"..",f),"utf8");
const l=[{f:14e6},{f:14e6,out:1},{f:14e6,out:6},{f:27555000},{band:"11m"}];
assert.deepStrictEqual([1,2,4].map(b=>lsLeft(l,b)),[2,2,2]);assert.strictEqual(lsLeft(null,1),0);
const t=k=>({lsOk:"wysłano {n}",lsBad:"nie przyjęto {n}",lsNone:"nic",lsE_err:"nie wysłano",lsE_net:"brak sieci"})[k]||k;
assert.strictEqual(lsSay({svc:"lotw",ok:3},t),"LoTW: wysłano 3");
assert.strictEqual(lsSay({svc:"club",ok:0,bad:1,why:"DL1ABC: zły"},t),"Club Log: nie przyjęto 1 (DL1ABC: zły)");
assert.strictEqual(lsSay({svc:"eqsl",ok:2,code:"net"},t),"eQSL: wysłano 2 · brak sieci");
assert.strictEqual(lsSay({svc:"eqsl",code:"nowy",text:"x"},t),"eQSL: nie wysłano (x)");
assert.strictEqual(lsSay({svc:"eqsl",ok:0,bad:0},t),"eQSL: nic");
const js=R("web/logsend.js");for(const [,c] of (R("logsend.go")+R("lotw.go")).matchAll(/Code: "(\w+)"/g))assert.strictEqual(js.split("lsE_"+c+":").length,3,"tekst błędu "+c);
console.log("logsend OK");
