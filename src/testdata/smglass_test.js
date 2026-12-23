// SPDX-License-Identifier: GPL-3.0-only
// S-metry ze szkłem (web/smglass.js, style 11–20): każdy rysuje się dla całego zakresu wskazań i różnych rozmiarów bez błędu
// i bez NaN, a style 1–10 zostają na swoich numerach (wybór zapisany w starszej wersji się nie zmienia).
const assert=require("assert"),fs=require("fs"),path=require("path"),vm=require("vm");
const R=f=>fs.readFileSync(path.join(__dirname,"..","web",f),"utf8");
let calls=0;const NEG={arc:2,ellipse:2,roundRect:2}; // promień / szerokość nie może być ujemna
const ctx=()=>new Proxy({},{get:(t,k)=>k in t?t[k]:k==="getTransform"?()=>({a:1,b:0,c:0,d:1}):(...a)=>{calls++;
  for(const v of a)if(typeof v==="number")assert.ok(Number.isFinite(v),k+" "+a);if(NEG[k])assert.ok(a[NEG[k]]>=0,k+" "+a);
  return /Gradient/.test(k)?{addColorStop:(o,c)=>{assert.ok(o>=0&&o<=1,"gradient "+o);assert.ok(!/NaN|undefined/.test(c),c)}}:undefined},set:(t,k,v)=>{t[k]=v;return true}});
const mk=(w,h)=>({clientWidth:w,clientHeight:h,width:0,height:0,getContext:ctx});
const box={T:{pl:{},en:{}},document:{createElement:()=>mk(0,0)},Math,performance,self:{}};vm.createContext(box);
vm.runInContext(R("smglass.js")+";this.SMG=SMG",box);const {SMG,T}=box;
assert.strictEqual(SMG.M.length,10);
for(let i=0;i<10;i++){assert.ok(T.pl["smS"+(i+11)]&&T.en["smS"+(i+11)],"nazwa "+(i+11));
  for(const [w,h,d] of [[330,112,1],[291,112,1.25],[200,77,1],[330,112,5]])for(const raw of [0,1,65,130,131,200,255])for(const p of [-.05,raw/255,1.05])SMG.draw(mk(w,h),i,p,Math.min(1,raw/255+.05),raw,d)}
assert.ok(calls>5000);
const s=R("smeter.js");assert.ok(/const N=10\+SMG\.M\.length,/.test(s)&&/st>10&&st<=N/.test(s),"style 11–20 podłączone");
assert.ok(/smS1:"Bazowy \(protoplasta\)"/.test(s)&&/smS10:"OLED minimalny"/.test(s),"style 1–10 bez zmian");
const h=R("index.html");assert.ok(h.indexOf("smglass.js")>0&&h.indexOf("smglass.js")<h.indexOf('"smeter.js"'),"kolejność skryptów");
console.log("smglass OK");
