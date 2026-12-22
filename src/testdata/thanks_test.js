// SPDX-License-Identifier: GPL-3.0-only
// Słowo od autora (web/thanks.js): pokazuje się tylko, gdy nie ma jeszcze odpowiedzi; „Tak” i „Nie” zapisują ją (thanks.go: do następnej nieparzystej wersji),
// „Później” nie zapisuje nic (wraca przy następnym uruchomieniu); „Tak” otwiera stronę zgodną z językiem.
const assert=require("assert"),fs=require("fs"),path=require("path"),vm=require("vm");
const R=f=>fs.readFileSync(path.join(__dirname,"..","web",f),"utf8");
function run(o={}){const sent=[],ses=o.ses||{},added=[];let tick=null;
  const el=()=>{const box={style:{},focus(){},getBoundingClientRect:()=>({height:500})};return {style:{},firstChild:box,querySelectorAll:()=>[],remove(){this.gone=true}}};
  const c={T:{pl:{},en:{}},P:{lang:o.lang||"pl"},MODV:o.mod||"",rig:{tx:0},innerHeight:900,langHooks:[],lx:k=>k,send:m=>sent.push(m),coffeeURL:l=>l==="pl"?"PL":"INT",coffeeHit:v=>sent.push({cmd:"coffeeHit",value:v}),
    addEventListener(){},removeEventListener(){},clearInterval(){tick=null},setInterval:f=>{tick=f;return 1},
    sessionStorage:{getItem:k=>ses[k]||null,setItem:(k,v)=>{ses[k]=v}},
    document:{modal:null,querySelector(){return this.modal},createElement:el,body:{appendChild:e=>added.push(e)}}};c.window=c;
  vm.createContext(c);vm.runInContext(R("thanks.js"),c);
  return {c,sent,ses,added,cfg:t=>c.onMsg({type:"config",config:t===undefined?{}:{thanks:t}}),sec:n=>{for(let i=0;i<n;i++)tick&&tick()},click:a=>added[0].onclick({target:{dataset:{a}}})}}
for(const [a,lang,want] of [["yes","pl",[["thanksCfg","yes"],["coffeeHit","okno"],["openUrl","PL"]]],["yes","de",[["thanksCfg","yes"],["coffeeHit","okno"],["openUrl","INT"]]],["no","en",[["thanksCfg","no"]]],["later","en",[]]]){
  const r=run({lang});r.cfg(true);r.sec(10);assert.strictEqual(r.added.length,1);r.click(a);
  assert.deepStrictEqual(r.sent.map(m=>[m.cmd,m.value]),want,a+" "+lang);assert.ok(r.added[0].gone)}
for(const t of [false,undefined]){const r=run();r.cfg(t);r.sec(10);assert.strictEqual(r.added.length,0,"nie pokazuj: "+t)} // undefined = telefon / zdalnie
{const r=run({mod:"spec"});r.cfg(true);r.sec(10);assert.strictEqual(r.added.length,0,"osobne okna bez pytania")}
{const r=run();r.c.document.modal={};r.cfg(true);r.sec(20);assert.strictEqual(r.added.length,0,"czeka na zamknięcie kreatora");r.c.document.modal=null;r.c.rig.tx=1;r.sec(20);assert.strictEqual(r.added.length,0,"nie przy nadawaniu");r.c.rig.tx=0;r.sec(3);assert.strictEqual(r.added.length,1)}
{const r=run();r.cfg(true);r.sec(5);const q=run({ses:r.ses});q.cfg(true);q.sec(9);assert.strictEqual(q.added.length,0,"raz na uruchomienie");const n=run();n.cfg(true);n.sec(9);assert.strictEqual(n.added.length,1,"następne uruchomienie")}
console.log("thanks OK");
