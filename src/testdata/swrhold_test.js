// SPDX-License-Identifier: GPL-3.0-only
// Przycisk SWR sweepu (Tomek 2.01.2027: „włączało się i wyłączało”): zjechanie kursorem nie przerywa, puszczenie zawsze kończy.
const a=require("assert"),fs=require("fs"),vm=require("vm"),s=fs.readFileSync(__dirname+"/../web/v1.js","utf8");
const code=s.slice(s.indexOf("let swrPts=[]"),s.indexOf("const swrLim=")),h={},out=[];let cap=0;
const btn={addEventListener:(k,f)=>h[k]=f,setPointerCapture:()=>cap++,classList:{add(){},remove(){}}};
vm.runInNewContext(code+"swrOk=true;drawSwr=()=>{}",{$:()=>btn,send:m=>out.push(m.cmd),serverCfg:{tx:{enabled:true}},curBand:()=>"20",setInterval:()=>7,clearInterval(){},drawSwr(){},lx:x=>x});
(async()=>{await h.pointerdown({pointerId:1,preventDefault(){}});a.equal(cap,1);a(!h.pointerleave);a.deepEqual(out,["swrStart"]);
h.pointerup({type:"pointerup"});h.lostpointercapture({type:"lostpointercapture"});a.deepEqual(out,["swrStart","swrStop"]);console.log("swrhold OK")})();
