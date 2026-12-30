// 3.6: kraje DXCC w oknie „Polowanie” – komplet nazw, grupy i szukanie (web/huntdx.js)
const fs=require("fs"),assert=require("assert"),{HUNT_DX,hdMissing,hdLit,hdEntry,hdGroups,hdFind}=require("../web/huntdx.js");
const names={};for(const l of fs.readFileSync(__dirname+"/../cty.dat","utf8").split("\n")){const f=l.split(":");if(/^\S/.test(l)&&f.length>7&&!f[7].trim().startsWith("*"))names[f[7].trim()]=f[0]}
const reg=l=>{const d=new Intl.DisplayNames([l],{type:"region",fallback:"none"});return c=>d.of(c)};
assert.deepStrictEqual(Object.keys(HUNT_DX).sort(),Object.keys(names).sort(),"te same kraje co w cty.dat");assert.strictEqual(Object.keys(names).length,340);
const EN=reg("en"),used={};
for(const p in HUNT_DX){for(const c of HUNT_DX[p].split(/[:>]/).filter(x=>/^[A-Z]{2}$/.test(x)))assert(EN(c),p+": nieznany kod "+c);
  const e=hdEntry(p,names[p],"pl",reg("pl"));assert(e.name,p);assert(!used[e.name],"dwa razy "+e.name+": "+p+" "+used[e.name]);used[e.name]=p}
// kod kraju pasuje do nazwy z cty.dat (pierwsze słowo), poza świadomymi różnicami pisowni
const word=s=>s.toLowerCase().normalize("NFD").replace(/[^a-z ]/g,"").split(" ").filter(w=>w.length>3&&!["republic","islands","island","saint","north","south","united","democratic"].includes(w));
const odd=Object.keys(HUNT_DX).filter(p=>!HUNT_DX[p].includes(":")).filter(p=>{const a=word(names[p]),b=word(EN(HUNT_DX[p].split(">")[0]));return !a.some(x=>b.some(y=>y.startsWith(x.slice(0,4))))}).map(p=>p+"="+names[p]+"/"+EN(HUNT_DX[p].split(">")[0]));
assert.deepStrictEqual(odd,[],"kod kraju nie pasuje do nazwy");
const G=hdGroups(names,"pl",reg("pl")),f=(t,k)=>hdFind(G,t,k||(()=>true)).map(g=>g.rows.map(e=>e.p).join("+")).join(" ");
assert.strictEqual(f("hiszpania"),"EA+EA6+EA9+EA8");assert.strictEqual(f("Włochy"),"I+IS");assert.strictEqual(f("wlochy"),"I+IS");
assert.strictEqual(f("sardynia"),"IS");assert.strictEqual(f("canary"),"EA8");assert.strictEqual(f("ea8"),"EA8");assert.strictEqual(f("rosja").split("+").length,4);
assert.strictEqual(f("hiszpania",e=>e.p!=="EA"),"EA6+EA9+EA8","tylko brakujące");assert.strictEqual(f("").split(/[ +]/).length,340);
for(const l of ["de","ar","ru","it","fr","es","pt","en"])assert.strictEqual(hdGroups(names,l,reg(l)).reduce((n,g)=>n+g.rows.length,0),340);
// klik w kwadrat przy kraju bez łączności: kraj zostaje na liście „tylko brakujące” (z ✓), znika dopiero zrobiony w logu
{const done=new Set(["ZA","SP"]),wk={SP:{n:3,b:["40m"]}},m=p=>hdMissing(p,done,wk);assert(m("ZA"),"ręczny ✓ nie chowa kraju");assert(!m("SP"),"zrobiony w logu schowany");assert(m("YA"),"brakujący widać");
assert.strictEqual(f("albania",e=>m(e.p)),"ZA");assert(fs.readFileSync(__dirname+"/../web/huntwin.js","utf8").includes("hdMissing(e.p,done,st.wk)"),"okno używa hdMissing")}
// „wszystkie brakujące” zapala dzwonki przy krajach niezrobionych; po odznaczeniu zostają włączone ręcznie
{const d=new Set(["SP"]),b=new Set(["YA"]),l=(p,on)=>hdLit(p,d,b,on);assert(l("ZA",true)&&l("YA",true)&&!l("SP",true));assert(!l("ZA",false)&&l("YA",false));assert(!hdLit("ZA",new Set(),b,true),"bez logu cisza")}
const {lnNew}=require("../web/lognew.js"),{spotCol}=require("../web/watch.js");assert.strictEqual(lnNew([{},{up:true},{exp:true}]),1);
assert.strictEqual(spotCol({c:"EA8AA",x:"EA8"},[],p=>p==="EA8"),"#8fe38a");assert.strictEqual(spotCol({c:"EA8AA",x:"EA8"},["EA8AA"],()=>true),"#ff8f7a");
// wybór emisji: kolor na widmie i liście pyta też o emisję spotu
assert.strictEqual(spotCol({c:"EA8AA",x:"EA8",md:"CW"},[],(p,m)=>m!=="CW"),"#ffd27a");assert.strictEqual(spotCol({c:"EA8AA",x:"EA8",md:"PHONE"},[],(p,m)=>m!=="CW"),"#8fe38a");
console.log("hunt OK");
