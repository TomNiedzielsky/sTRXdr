// 3.2.0: zakładka PSKR – filtr pasma i najdalsza stacja
const {pkrView}=require("../web/pskr.js");let fails=0;const ok=(c,m)=>{if(!c){fails++;console.log("FAIL",m)}};
const R=[{rx:"DL1ABC",b:"20m",km:450},{rx:"K1ABC",b:"20m",km:6800},{rx:"OK1X",b:"40m",km:300},{rx:"SKIM",b:"20m"}];
let v=pkrView(R,"20m");ok(v.rows.length===3&&v.far.rx==="K1ABC","pasmo 20m: 3 stacje, najdalej K1ABC");
v=pkrView(R,"");ok(v.rows.length===4,"wszystkie pasma");
v=pkrView(R,"10m");ok(v.rows.length===0&&v.far===null,"puste pasmo");
ok(pkrView(null,"").rows.length===0,"brak danych");
const h=require("fs").readFileSync(__dirname+"/../web/index.html","utf8");
ok(/<button data-v="dx">DX<\/button><button data-v="pskr"[^>]*>PSKR<\/button><button data-v="audio">/.test(h),"PSKR obok DX");
console.log(fails?fails+" błędów":"OK");process.exit(fails?1:0);
