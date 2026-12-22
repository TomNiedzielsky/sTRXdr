// 3.3.0: lista znaków 🔔 – kolory podpisów, dopasowanie znaku, wpisywanie listy
const {spotCol,watchHit,watchList}=require("../web/watch.js");let fails=0;const ok=(c,m)=>{if(!c){fails++;console.log("FAIL",m)}};
ok(watchHit(["SQ9TN"],"SQ9TN/P")&&watchHit(["SQ9TN"],"DL/SQ9TN")&&!watchHit(["SQ9TN"],"SQ9TNA"),"znak i /P");
ok(watchHit(["3Y*"],"3Y0K")&&!watchHit(["3Y*"],"LA3YA")&&!watchHit(undefined,"X"),"gwiazdka");
ok(spotCol({c:"SQ9TN",srcs:["telnet"]},[])==="#ffd27a","zwykły spot jak w 3.2");
ok(spotCol({c:"SQ9TN",srcs:["telnet"]},["SQ9TN"])==="#ff8f7a","z listy znaków");
ok(watchList(" sq9tn, 3y*;dl1abc\n").join()==="SQ9TN,3Y*,DL1ABC"&&watchList("").length===0,"wpisana lista");
console.log(fails?fails+" błędów":"OK");process.exit(fails?1:0);
