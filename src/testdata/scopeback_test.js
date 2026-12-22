// Powrót z minimalizacji (web/scopeback.js): kiedy program sam otwiera widmo od nowa.
"use strict";
const assert=require("assert"),fs=require("fs"),{sbNeed}=require("../web/scopeback.js");
const ok={source:"radio",state:"ok",rig:{tx:0}};
assert.strictEqual(sbNeed(300000,ok),true,"po 5 minutach w tle");
assert.strictEqual(sbNeed(5000,ok),false,"krótkie schowanie – bez przerwy w obrazie");
assert.strictEqual(sbNeed(300000,{...ok,rig:{tx:1}}),false,"nie przy nadawaniu");
assert.strictEqual(sbNeed(300000,{...ok,rig:{radioTx:true}}),false,"nie przy nadawaniu z radia");
for(const s of ["replay","rtl","sweep","none"])assert.strictEqual(sbNeed(300000,{...ok,source:s}),false,s);
assert.strictEqual(sbNeed(300000,{...ok,state:"error"}),false,"widmo i tak się otwiera");
assert.strictEqual(sbNeed(300000,null),false);
assert.ok(/scopeback\.js/.test(fs.readFileSync(__dirname+"/../web/index.html","utf8")),"skrypt dołączony do okna");
console.log("scopeback OK");
