// SPDX-License-Identifier: GPL-3.0-only
// Lista łączności przy polach logu (Tomek 2.01.2027): przewija się przez cały log, dokładając wpisy; bez zmian nie rysuje się od nowa.
const a=require("assert"),fs=require("fs"),vm=require("vm"),s=fs.readFileSync(__dirname+"/../web/v1.js","utf8");
const code=s.slice(s.indexOf("let lmN=40"),s.indexOf("setInterval(renderMiniLog"));
let draws=0,html="",scroll;const el={scrollTop:0,clientHeight:190,clientWidth:580,get scrollHeight(){return (html.match(/<b>/g)||[]).length*18},set innerHTML(v){html=v;draws++},addEventListener(k,f){scroll=f}};
const logList=Array.from({length:500},(_,i)=>({t:1e12-i*1e6,call:"SP"+i,f:7e6,mode:"SSB"})),P={logMid:true};
const c=vm.createContext({$:()=>el,P,logList,esc:x=>String(x==null?"":x),fmtDHM:()=>"2027-01-02 12:00"});vm.runInContext(code,c);
const n=()=>(html.match(/<b>/g)||[]).length,go=y=>{el.scrollTop=y;scroll({target:el})};
c.renderMiniLog();c.renderMiniLog();a.equal(n(),40);a.equal(draws,1);
for(let i=0;i<9;i++)go(el.scrollHeight-190);
a.equal(n(),500);a(html.includes("SP499<"));
a(html.includes(">2027-01-02 12:00</span>"),"data przed godziną (Tomek 2.01.2027)");
el.clientWidth=260;c.renderMiniLog();a(html.includes(">01-02 12:00</span>"),"mały ekran: bez roku");
go(0);c.renderMiniLog();a.equal(n(),40);
P.logMid=false;c.renderMiniLog();a.equal(n(),3);
const css=fs.readFileSync(__dirname+"/../web/v1.css","utf8");a(/body\.logmid \.logmini\{[^}]*overflow:hidden auto/.test(css));
console.log("minilog OK");
