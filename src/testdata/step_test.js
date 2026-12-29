// Kroki strojenia na komputerze: jest 5 kHz (kanały CB na 11 m), strzałki ↑↓ biorą listę z przycisków,
// a pierwszy ruch z częstotliwości „pomiędzy” trafia w wielokrotność kroku.
const fs=require("fs"),path=require("path"),web=n=>fs.readFileSync(path.join(__dirname,"../web",n),"utf8");
let fails=0;const ok=(c,m)=>{if(!c){console.log("FAIL",m);fails++}};
const seg=web("index.html").match(/id="stepSeg">(.*?)<\/span>/)[1];
const steps=[...seg.matchAll(/data-v="(\d+)"/g)].map(m=>m[1]);
ok(steps.join()==="10,50,100,500,1000,5000","kroki: "+steps);

const src=web("panel.js").match(/case "ArrowUp":case "ArrowDown":(\{.*?break\})/)[1];
const btn=steps.map(v=>({dataset:{v},classList:{toggle(){}}}));
const press=new Function("e","P","save","document","for(;;)"+src);
const P={step:"1000"},key=k=>press({key:k,preventDefault(){}},P,()=>{},{querySelectorAll:()=>btn});
key("ArrowUp");ok(P.step==="5000","↑ z 1k: "+P.step);
key("ArrowUp");ok(P.step==="5000","↑ na końcu: "+P.step);
key("ArrowDown");ok(P.step==="1000","↓ z 5k: "+P.step);

const sf=web("app.js").match(/function stepFrom\(st,n\)\{.*\}/)[0];
const from=(v,n)=>new Function("curVfo","n",sf+";return stepFrom(5000,n)")(()=>v,n);
ok(from(27205000,1)===27210000,"27,205 w górę");
ok(from(27203400,1)===27205000,"27,2034 w górę");
ok(from(27203400,-1)===27200000,"27,2034 w dół");
if(fails)process.exit(1);
console.log("ok");
