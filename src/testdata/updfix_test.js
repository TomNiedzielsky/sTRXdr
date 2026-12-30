// SPDX-License-Identifier: GPL-3.0-only
// Wersja z poprawkami (web/updfix.js): pytanie przed instalacją, bez OK nic się nie pobiera, brak takiej wersji to nie błąd, komplet języków.
const assert=require("assert"),fs=require("fs"),path=require("path"),vm=require("vm");
const R=f=>fs.readFileSync(path.join(__dirname,"..","web",f),"utf8"),btn={},said=[],runs=[],asked=[];let reply={},urls=[];
const c={T:{pl:{},en:{}},$:()=>btn,fetch:async u=>{urls.push(u);return {status:200,json:async()=>reply}},askYes:(m,y)=>asked.push([m,y]),
  Upd:{say:(t,b)=>said.push([t,!!b]),errText:s=>"E:"+s.code,run:q=>runs.push(q)}};
c.window=c;c.lx=k=>c.T.pl[k]||k;vm.createContext(c);for(const f of ["i18n.js","updfix.js"])vm.runInContext(R(f),c);
(async()=>{
  reply={newer:true,latest:"9.9.9",current:"3.7.0",notes:"Nowość $& x"};await btn.onclick();
  assert.deepStrictEqual(urls,["/api/update/check?fix=1"]);assert.strictEqual(runs.length,0,"bez zgody nic nie instalujemy");
  assert.ok(asked[0][0].includes("9.9.9")&&asked[0][0].includes("Nowość $& x"));
  asked[0][1]();assert.deepStrictEqual(runs,["?fix=1"]);
  reply={newer:false,code:"nofix",err:"x"};await btn.onclick();assert.deepStrictEqual(said.at(-1),[c.T.pl.ufNone,false]);
  reply={newer:false,current:"3.7.0",latest:"3.6.4"};await btn.onclick();assert.ok(said.at(-1)[0].includes("3.7.0"));
  reply={newer:false,code:"netf",err:"x"};await btn.onclick();assert.deepStrictEqual(said.at(-1),["E:netf",true]);
  assert.strictEqual(asked.length,1);
  for(const t of [c.T.en,...["de","ar","ru","it","fr","es","pt"].map(l=>c.TX[l])])for(const k of Object.keys(c.T.pl)){assert.ok(t[k],k);for(const z of ["{v}","{n}"])assert.strictEqual(t[k].includes(z),c.T.pl[k].includes(z),k+z)}
  console.log("updfix OK")})().catch(e=>{console.error(e);process.exit(1)});
