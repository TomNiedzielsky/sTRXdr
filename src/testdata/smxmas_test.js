// SPDX-License-Identifier: GPL-3.0-only
// Świąteczne S-metry (web/smxmas.js, style 21–24): same pojawiają się 1 grudnia i znikają po 15 stycznia,
// rysują się dla całego zakresu wskazań bez NaN i ujemnych promieni, a poza sezonem zostaje 20 stylów.
const assert=require("assert"),fs=require("fs"),path=require("path"),vm=require("vm");
const R=f=>fs.readFileSync(path.join(__dirname,"..","web",f),"utf8");
const NEG={arc:2,ellipse:2,roundRect:2};let calls=0;
const ctx=()=>new Proxy({},{get:(t,k)=>k in t?t[k]:k==="getTransform"?()=>({a:1,b:0,c:0,d:1}):(...a)=>{calls++;
  for(const v of a)if(typeof v==="number")assert.ok(Number.isFinite(v),k+" "+a);if(NEG[k])assert.ok(a[NEG[k]]>=0,k+" "+a);
  return /Gradient/.test(k)?{addColorStop:(o,c)=>{assert.ok(o>=0&&o<=1);assert.ok(!/NaN|undefined/.test(c),c)}}:undefined},set:(t,k,v)=>{assert.ok(!/NaN|undefined/.test(String(v)),k+"="+v);t[k]=v;return true}});
const mk=(w,h)=>({clientWidth:w,clientHeight:h,width:0,height:0,getContext:ctx});
function load(iso){class D extends Date{constructor(...a){a.length?super(...a):super(iso)}}
  const box={T:{pl:{},en:{}},document:{createElement:()=>mk(0,0)},Math,Date:D};vm.createContext(box);
  vm.runInContext(R("smglass.js")+R("smxmas.js")+";this.SMG=SMG",box);return box}
for(const [d,n] of [["2026-11-30T12:00",10],["2026-12-01T12:00",14],["2026-12-31T23:59",14],["2027-01-15T12:00",14],["2027-01-16T12:00",10],["2027-07-01T12:00",10]])
  assert.strictEqual(load(d).SMG.M.length,n,d);
const {SMG,T}=load("2026-12-24T18:00");
for(let i=10;i<14;i++){assert.ok(T.pl["smS"+(i+11)]&&T.en["smS"+(i+11)]);
  for(const [w,h,d] of [[330,112,1],[291,112,1.25],[200,77,1],[330,112,5]])for(let raw=0;raw<=255;raw+=5)SMG.draw(mk(w,h),i,raw?raw/255:-.05,Math.min(1,raw/255+.05),raw,d)}
assert.ok(calls>5000);
const h=R("index.html"),p=n=>h.indexOf('"'+n+'"');assert.ok(p("smglass.js")<p("smxmas.js")&&p("smxmas.js")<p("smeter.js"),"kolejność skryptów");
assert.ok(/P\.smStyle<=N\)\)P\.smStyle=1/.test(R("smeter.js")),"po sezonie świąteczny styl wraca do 1");
// choinka sama raz w sezonie; wybór użytkownika zostaje; po świętach styl sprzed choinki
{const {xmasStart}=load("2026-12-24T18:00"),X=(P,d)=>xmasStart(P,new Date(d+"T12:00")),P={smStyle:7};
  assert.ok(!X(P,"2026-11-20")&&P.smStyle===7);assert.ok(X(P,"2026-12-23")&&P.smStyle===21,"pierwszy start: choinka");
  assert.ok(!X(P,"2026-12-24"));P.smStyle=3;assert.ok(!X(P,"2026-12-27")&&P.smStyle===3,"własny wybór zostaje");
  P.smStyle=22;assert.ok(X(P,"2027-01-16")&&P.smStyle===7,"po świętach wraca styl sprzed choinki");
  assert.ok(X(P,"2027-12-01")&&P.smStyle===21,"następny sezon");const Q={smStyle:24};X(Q,"2026-12-23");X(Q,"2027-02-01");assert.strictEqual(Q.smStyle,1)}
// od 28 grudnia (prośba Tomka 28.12): raz w sezonie sylwester – świeża instalacja, po choince i po własnym stylu
{const {xmasStart}=load("2026-12-30T18:00"),X=(P,d)=>xmasStart(P,new Date(d+"T12:00")),N={};
  assert.ok(X(N,"2026-12-30")&&N.smStyle===24,"nowa instalacja: sylwester");assert.ok(!X(N,"2027-01-10"));assert.ok(X(N,"2027-01-16")&&N.smStyle===1);
  const P={smStyle:7};X(P,"2026-12-24");assert.ok(!X(P,"2026-12-27")&&P.smStyle===21);assert.ok(X(P,"2026-12-28")&&P.smStyle===24&&P.smPrev===7,"choinka → sylwester");
  P.smStyle=3;assert.ok(!X(P,"2027-01-02")&&P.smStyle===3,"własny wybór zostaje");
  const Q={smStyle:5,smX:2026,smPrev:7};assert.ok(X(Q,"2026-12-29")&&Q.smStyle===24);assert.ok(X(Q,"2027-01-20")&&Q.smStyle===5,"wraca styl sprzed sylwestra");
  assert.ok(X(Q,"2027-12-01")&&Q.smStyle===21&&X(Q,"2027-12-31")&&Q.smStyle===24,"następny sezon")}
assert.ok(/^xmasStart\(P,new Date\(\)\);(?!save)/m.test(R("smeter.js")),"smeter.js włącza choinkę, bez zapisu (świeża instalacja wczytuje ustawienia z programu)");
assert.ok(/P\.smStyle=1;\nsmDial=null;/.test(R("smeter.js")),"wybrany styl od razu po starcie, nie dopiero po ruchu wskazówki");
console.log("smxmas OK");
