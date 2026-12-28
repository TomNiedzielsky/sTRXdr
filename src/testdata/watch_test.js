// 3.3.0: lista znaków 🔔 – kolory podpisów, dopasowanie znaku, wpisywanie listy
const {spotCol,watchHit,alertText}=require("../web/watch.js");let fails=0;const ok=(c,m)=>{if(!c){fails++;console.log("FAIL",m)}};
ok(watchHit(["SQ9TN"],"SQ9TN/P")&&watchHit(["SQ9TN"],"DL/SQ9TN")&&!watchHit(["SQ9TN"],"SQ9TNA"),"znak i /P");
ok(watchHit(["3Y*"],"3Y0K")&&!watchHit(["3Y*"],"LA3YA")&&!watchHit(undefined,"X"),"gwiazdka");
ok(spotCol({c:"SQ9TN",srcs:["telnet"]},[])==="#ffd27a","zwykły spot jak w 3.2");
ok(spotCol({c:"SQ9TN",srcs:["telnet"]},["SQ9TN"])==="#ff8f7a","z listy znaków");
const m={c:"3Y0J",f:14195000,b:"20m",md:"SSB"},A="🔔 {c} · {b}{f} MHz {m}";
ok(alertText(A,m)==="🔔 3Y0J · 20 m · 14.195 MHz SSB"&&alertText(A,{...m,b:"20"}).includes("· 20 m ·")&&alertText(A,{...m,b:"70cm"}).includes("· 70 cm ·")&&alertText(A,{...m,b:""})==="🔔 3Y0J · 14.195 MHz SSB","pasmo w powiadomieniu");
// okno listy (web/watchwin.js)
const {wtIsCall,wtParse,wtMerge,wtSort}=require("../web/watchwin.js"),J=JSON.stringify,P=t=>J(wtParse(t).rows);
for(const c of ["SQ9TN","3Y0J","K1A","SN100PZK","SQ9TN/P","VP8/SQ9TN","3DA0RS","S57DX","4X1AB","E51WL","9A1A","161AT101","161OS222","3Y*"])ok(wtIsCall(c),"to znak: "+c);
for(const c of ["FT8","20M","CW","AREK","2027","ZNAK","14195","*",""])ok(!wtIsCall(c),"to nie znak: "+c);
ok(P(" sq9tn, 3y*;dl1abc\r\nSP9AGB K1A\n\n")===J([["SQ9TN",""],["3Y*",""],["DL1ABC",""],["SP9AGB",""],["K1A",""]]),"same znaki: "+P(" sq9tn, 3y*;dl1abc\r\nSP9AGB K1A\n\n"));
ok(P("3Y0J Bouvet, wyprawa 2027\nSP9AGB\tArek\nDL1ABC - Hans\nK1A FT8")===J([["3Y0J","Bouvet, wyprawa 2027"],["SP9AGB","Arek"],["DL1ABC","Hans"],["K1A","FT8"]]),"z komentarzem: "+P("3Y0J Bouvet, wyprawa 2027\nSP9AGB\tArek\nDL1ABC - Hans\nK1A FT8"));
ok(P("SP9AGB Arek, SQ9TN Tomek")===J([["SP9AGB","Arek"],["SQ9TN","Tomek"]]),"kilka z komentarzem w wierszu");
ok(J(wtParse("Moja lista\nSQ9TN").skip)===J(["Moja lista"]),"pominięte");
ok(J(wtSort(wtMerge([["SQ9TN",""],["sq9tn ","Tomek"],["DL1ABC","x"],["SQ9TN","inny"],["",""]])))===J([["DL1ABC","x"],["SQ9TN","Tomek"]]),"powtórki raz, komentarz zostaje");
console.log(fails?fails+" błędów":"OK");process.exit(fails?1:0);
