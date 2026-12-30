// SPDX-License-Identifier: GPL-3.0-only
// Słowo od autora (web/thanks.js): pokazuje się tylko, gdy nie ma jeszcze odpowiedzi; „Tak” i „Nie” zapisują ją (thanks.go: do następnej wersji),
// w każdej nowej wersji; nowości i kontakt (web/news.js) mają komplet języków i dotyczą wersji z main.go,
// „Później” nie zapisuje nic (wraca przy następnym uruchomieniu); „Tak” otwiera stronę zgodną z językiem.
const assert=require("assert"),fs=require("fs"),path=require("path"),vm=require("vm");
const R=f=>fs.readFileSync(path.join(__dirname,"..","web",f),"utf8");
function run(o={}){const sent=[],ses=o.ses||{},added=[];let tick=null;
  const el=()=>{const box={style:{},focus(){},getBoundingClientRect:()=>({height:500})};return {style:{},firstChild:box,querySelectorAll:()=>[],remove(){this.gone=true}}};
  const c={T:{pl:{},en:{}},P:{lang:o.lang||"pl"},MODV:o.mod||"",rig:{tx:0},innerHeight:900,langHooks:[],lx:k=>k,send:m=>sent.push(m),coffeeURL:l=>l==="pl"?"PL":"INT",coffeeHit:v=>sent.push({cmd:"coffeeHit",value:v}),
    addEventListener(){},removeEventListener(){},clearInterval(){tick=null},setInterval:f=>{tick=f;return 1},
    sessionStorage:{getItem:k=>ses[k]||null,setItem:(k,v)=>{ses[k]=v}},
    location:{href:""},document:{modal:null,querySelector(){return this.modal},createElement:el,body:{appendChild:e=>added.push(e)}}};c.window=c;
  vm.createContext(c);vm.runInContext(R("news.js"),c);vm.runInContext(R("thanks.js"),c);
  return {c,sent,ses,added,cfg:t=>c.onMsg({type:"config",config:t===undefined?{}:{thanks:t,version:"3.6.0"}}),sec:n=>{for(let i=0;i<n;i++)tick&&tick()},click:a=>added[0].onclick({target:{dataset:{a}}})}}
for(const [a,lang,want] of [["yes","pl",[["thanksCfg","yes"],["coffeeHit","okno"],["openUrl","PL"]]],["yes","de",[["thanksCfg","yes"],["coffeeHit","okno"],["openUrl","INT"]]],["no","en",[["thanksCfg","no"]]],["later","en",[]]]){
  const r=run({lang});r.cfg(true);r.sec(10);assert.strictEqual(r.added.length,1);r.click(a);
  assert.deepStrictEqual(r.sent.map(m=>[m.cmd,m.value]),want,a+" "+lang);assert.ok(r.added[0].gone)}
for(const t of [false,undefined]){const r=run();r.cfg(t);r.sec(10);assert.strictEqual(r.added.length,0,"nie pokazuj: "+t)} // undefined = telefon / zdalnie
{const r=run({mod:"spec"});r.cfg(true);r.sec(10);assert.strictEqual(r.added.length,0,"osobne okna bez pytania")}
{const r=run();r.c.document.modal={};r.cfg(true);r.sec(20);assert.strictEqual(r.added.length,0,"czeka na zamknięcie kreatora");r.c.document.modal=null;r.c.rig.tx=1;r.sec(20);assert.strictEqual(r.added.length,0,"nie przy nadawaniu");r.c.rig.tx=0;r.sec(3);assert.strictEqual(r.added.length,1)}
{const r=run();r.cfg(true);r.sec(5);const q=run({ses:r.ses});q.cfg(true);q.sec(9);assert.strictEqual(q.added.length,0,"raz na uruchomienie");const n=run();n.cfg(true);n.sec(9);assert.strictEqual(n.added.length,1,"następne uruchomienie")}
{const r=run();r.cfg(true);r.sec(5);r.added[0].onclick({target:{dataset:{a:"mail"}},preventDefault(){}});assert.ok(r.c.location.href.startsWith("mailto:sq9tn.cq@gmail.com?"));assert.ok(!r.added[0].gone&&!r.sent.length,"e-mail nie zamyka okna")}
{const N=run().c.NEWS,L=["pl","en","de","ar","ru","it","fr","es","pt"];assert.deepStrictEqual(Object.keys(N.t).sort(),[...L].sort());
  for(const l of L){const t=N.t[l];assert.ok(t.h.includes("{v}")&&t.c,l);assert.strictEqual(t.n.length,N.t.pl.n.length,"liczba punktów "+l);assert.ok(t.n.every(x=>x&&x.length<=125),"punkty mają być krótkie: "+l)}
  // przed wydaniem trzeba wpisać nowe punkty: X.Y.0 = nowości X.Y, wersja testowa X.Y.Z = X.Y albo już następna X.(Y+1)
  const [x,y,z]=fs.readFileSync(path.join(__dirname,"..","main.go"),"utf8").match(/Version\s*=\s*"(\d+)\.(\d+)\.(\d+)"/).slice(1).map(Number);
  assert.ok(N.v===(z?[x,y,z].join("."):x+"."+y)||z>0&&N.v===x+"."+y||z>0&&N.v===x+"."+(y+1),"nowości w web/news.js są dla "+N.v+", a program ma "+[x,y,z].join("."))}
console.log("thanks OK");
