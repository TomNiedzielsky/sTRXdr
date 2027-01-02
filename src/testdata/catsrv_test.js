// SPDX-License-Identifier: GPL-3.0-only
// Serwer CAT i port HRD: gdy radio nie jest połączone, stan pod przełącznikiem mówi to wprost (zgłoszenie Scotta 2.01.2027).
const a=require("assert"),vm=require("vm"),fs=require("fs"),els={},T={pl:{},en:{}};
const el=id=>els[id]||(els[id]={id,textContent:"",checked:false,value:"",bad:false,classList:{toggle(c,v){els[id].bad=v}},insertAdjacentHTML(){},appendChild(){},append(){},after(){}});
const g={T,$:el,send(){},lx:k=>T.en[k]||k,S:{},document:{getElementById:el,createElement:()=>el("x"),querySelector:()=>el("q")},console};g.window=g;
vm.runInNewContext(fs.readFileSync(__dirname+"/../web/catsrv.js","utf8"),g);
const st=(con,x)=>{g.onStatus({cat:{connected:con},hrd:{on:true,port:7809,clients:1,...x}});return els.hrdSt};
let s=st(false);a(/Running.*connected programs: 1.*NOT connected.*Connect CAT/.test(s.textContent),s.textContent);a(s.bad);
s=st(true);a(!/NOT connected/.test(s.textContent)&&!s.bad,s.textContent);
s=st(true,{err:"busy"});a(/Cannot open/.test(s.textContent)&&s.bad);
g.onStatus({});a.equal(els.hrdSt.textContent,"");
console.log("catsrv OK");
