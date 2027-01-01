// SPDX-License-Identifier: GPL-3.0-only
// Log w zawodach (Jerzy SP7ISV, 1.01.2027): „Wyczyść” zostawia kursor w polu ZNAK; pola logu na środku (web/logmid.js).
const assert=require("assert"),fs=require("fs"),path=require("path"),vm=require("vm");
const web=f=>fs.readFileSync(path.join(__dirname,"../web",f),"utf8");
// „Wyczyść”: prawdziwa linia z panel.js
const line=web("panel.js").split("\n").find(l=>l.startsWith('$("lgClr").onclick='));assert(line);
const els={};let focus="",dupe=0;const $=id=>els[id]=els[id]||{value:"X",focus(){focus=id}};
vm.runInNewContext(line,{$,dupeCheck(){dupe++}});els.lgClr.onclick();
assert.strictEqual(focus,"lgCall");assert.strictEqual(dupe,1);
for(const id of ["lgCall","lgNote","lgEr","lgName","lgQth"])assert.strictEqual(els[id].value,"",id);
// układ: udawane drzewo strony z prawdziwych id; włączenie przenosi pola, wyłączenie odkłada każde na dawne miejsce
class El{constructor(id="",kids=[]){this.id=id;this.childNodes=[];this.className="";kids.forEach(k=>this.append(k));this.on={}}
  detach(){if(this.parentNode){const a=this.parentNode.childNodes;a.splice(a.indexOf(this),1)}this.parentNode=null}
  insertBefore(e,n){e.detach();const a=this.childNodes;a.splice(n?a.indexOf(n):a.length,0,e);e.parentNode=this}
  append(...es){es.forEach(e=>this.insertBefore(e,null))} prepend(e){this.insertBefore(e,this.childNodes[0]||null)}
  after(...es){for(const e of es.reverse())this.parentNode.insertBefore(e,this.nextSibling)} remove(){this.detach()}
  get nextSibling(){const a=this.parentNode.childNodes;return a[a.indexOf(this)+1]||null}
  closest(){return this.parentNode&&this.parentNode.label?this.parentNode:null}
  addEventListener(k,f){this.on[k]=f} focus(){focus=this.id} select(){}
  tree(){return (this.id||this.className||"label")+(this.childNodes.length?"("+this.childNodes.map(c=>c.tree()).join(",")+")":"")}}
const lab=id=>{const l=new El("",[new El(id)]);l.label=true;return l};
const btns=new El("btns",["lgAdd","lgExp","lgClr","lgQrz","lgSpot","rotBox"].map(i=>new El(i)));
const row=new El("row",[lab("lgCall"),new El("lkInfo"),...["lgRs","lgRr","lgName","lgQth","lgEs","lgEr","lgNote","ctSel"].map(lab),btns]);
const dup=new El("dup",[new El("lgDupSeg"),new El("lgDupe")]),bar=new El("logbar",[new El("main",[row,dup,new El("logMini")]),new El("dock")]);
const find=(e,id)=>e.id===id?e:e.childNodes.map(k=>find(k,id)).find(Boolean);
const box=new El("optLogMid"),cls=new Set(),P={},win={applyThemeMix(){}},before=bar.tree();let saved=0;
vm.runInNewContext(web("logmid.js"),{T:{pl:{},en:{}},P,save(){saved++},window:win,renderMiniLog(){},applyLayout(){},
  $:id=>id==="optLogMid"?box:find(bar,id),
  document:{createElement:()=>new El(),querySelector:s=>s===".lgrow"?row:dup,body:{classList:{toggle:(c,on)=>on?cls.add(c):cls.delete(c)}}}});
const key=find(bar,"lgCall").on.keydown,space=()=>{let stop=false;focus="";key({key:" ",preventDefault(){stop=true}});return stop+"|"+focus};
assert.strictEqual(bar.tree(),before);assert(!box.checked&&!cls.has("logmid"));assert.strictEqual(space(),"false|");
for(let i=0;i<2;i++){
  box.checked=true;box.onchange();assert(P.logMid&&cls.has("logmid"));
  assert.strictEqual(bar.tree(),"logbar(logMini,main(row(btns),lgA(lkInfo,label(lgCall),label(lgRs),label(lgRr),label(lgEs),label(lgEr),lgAdd,lgClr),"+
    "lgB(label(lgName),label(lgQth),label(lgNote),label(ctSel),lgQrz,lgSpot,lgExp),dup(lgDupSeg,lgDupe,rotBox)),dock)");
  assert.strictEqual(space(),"true|lgEr");
  win.applyThemeMix(); // ponowne wczytanie ustawień nic nie przestawia
  P.logMid=false;win.applyThemeMix();assert.strictEqual(bar.tree(),before);assert(!box.checked&&!cls.has("logmid"));
}
assert.strictEqual(saved,2);
assert(/[,{]logMid:true,/.test(web("app.js")),"domyślnie włączone"); // decyzja Tomka 1.01.2027
console.log("logmid OK");
