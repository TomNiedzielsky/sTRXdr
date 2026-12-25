// SPDX-License-Identifier: GPL-3.0-only
// SSTV: wybór trybu odbioru wysyła polecenie i idzie za serwerem; nieobsługiwany tryb = komunikat z nazwą i kodem.
const fs=require("fs"),path=require("path"),vm=require("vm");let bad=0;const ok=(c,m)=>{if(!c){bad++;console.log("FAIL "+m)}};
const cx=new Proxy({},{get:()=>()=>({data:[]}),set:()=>true}),els={},sent=[],toasts=[];
const el=()=>({value:"",style:{},dataset:{},classList:{toggle(){},add(){}},getContext:()=>cx,addEventListener(){},querySelector:()=>null});
const T={pl:{},en:{}},g={T,$:id=>els[id]=els[id]||el(),lx:k=>T.pl[k]||k,esc:x=>x,tgl(){},v1:{active:"sstv"},myCall:()=>"",send:m=>sent.push(m),
  showToast:t=>toasts.push(t),canTune:()=>true,L:()=>({}),P:{},setInterval(){},setTimeout(){},document:{addEventListener(){}},fmtHM:()=>"",console};
g.window=g;vm.runInNewContext(fs.readFileSync(path.join(__dirname,"../web/sstv.js"),"utf8"),g);
const s=els.sstvRxMode;ok(/value=""/.test(s.innerHTML)&&/Scottie S1/.test(s.innerHTML)&&/PD180/.test(s.innerHTML),"lista trybów odbioru");
s.onchange({target:{value:"PD120"}});ok(sent.some(m=>m.cmd==="sstvRxMode"&&m.mode==="PD120"),"polecenie sstvRxMode");
s.value="PD120";g.onMsg({type:"sstvRxMode",mode:""});ok(s.value==="","powrót na Auto z serwera");
g.onMsg({type:"sstvUnk",vis:98,name:"PD160"});ok(toasts.length===1&&/PD160 \(VIS 98\)/.test(toasts[0]),"komunikat: "+toasts);
g.onMsg({type:"sstvUnk",vis:17,name:""});ok(/\? \(VIS 17\)/.test(toasts[1]),"kod bez nazwy");
if(bad)process.exit(1);console.log("sstvrx OK");
