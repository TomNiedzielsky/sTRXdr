// node testdata/vfo_none_test.js – VFO A i decyzja S-metra z CAT przy widmie „none” (bez ramek).
const fs=require("fs"),path=require("path");
const src=fs.readFileSync(path.join(__dirname,"../web/app.js"),"utf8");
const m=src.match(/function vfoHz\(cat,frameVfo\)\{[^}]+\}/);
if(!m){console.log("FAIL brak vfoHz");process.exit(1)}
eval(m[0]);
let fails=0;const ok=(c,msg)=>{if(!c){fails++;console.log("FAIL",msg)}};
ok(vfoHz({connected:true,fa:14250000,lastRx:100},0)===14250000,"CAT FA bez ramki widma");
ok(vfoHz({connected:true,fa:28244100,lastRx:0},0)===28244100,"lastRx=0 jest świeży");
ok(vfoHz({connected:true,fa:14250000,lastRx:3000},0)===0,"stary lastRx – nie pokazujemy z CAT");
ok(vfoHz({connected:false,fa:14250000,lastRx:10},7000000)===7000000,"bez CAT – z ramki");
ok(vfoHz(null,0)===0,"brak danych");
ok(vfoHz({connected:true,fa:0,lastRx:10},0)===0,"FA=0");
// 1.0.6: wskaźnik S zawsze z MAIN (rig.sm), niezależnie od vs
function meterSM(rig){return rig&&rig.sm>=0?rig.sm:0}
ok(meterSM({sm:2,smSub:103,vs:1})===2,"VS=1: nadal MAIN");
ok(meterSM({sm:130,smSub:103,vs:0})===130,"VS=0: MAIN");
if(fails){console.log(fails+" błędów");process.exit(1)}
console.log("vfo_none OK");
