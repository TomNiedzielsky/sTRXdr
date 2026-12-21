// 3.3.0: asystent fonii – kolory podpisów, lista znaków, wybór modelu
const {spotCol,fnWatched,fnList,fnModel,fnPhone}=require("../web/fonia.js");let fails=0;const ok=(c,m)=>{if(!c){fails++;console.log("FAIL",m)}};
ok(fnWatched(["SQ9TN"],"SQ9TN/P")&&fnWatched(["SQ9TN"],"DL/SQ9TN")&&!fnWatched(["SQ9TN"],"SQ9TNA"),"znak i /P");
ok(fnWatched(["3Y*"],"3Y0K")&&!fnWatched(["3Y*"],"LA3YA")&&!fnWatched(undefined,"X"),"gwiazdka");
ok(spotCol({c:"SQ9TN",srcs:["telnet"]},[])==="#ffd27a","zwykły spot jak w 3.2");
ok(spotCol({c:"SQ9TN",srcs:["telnet","fonia"]},[])==="#7dff9a","z fonii");
ok(spotCol({c:"SQ9TN",src:"fonia"},["SQ9TN"])==="#ff8f7a","z listy znaków");
ok(fnList(" sq9tn, 3y*;dl1abc\n").join()==="SQ9TN,3Y*,DL1ABC"&&fnList("").length===0,"wpisana lista");
ok(fnModel({bin:true,models:{base:true,small:true}},"base")==="base"&&fnModel({bin:true,models:{small:true}},"base")==="small"&&fnModel({bin:false,models:{base:true}},"base")===""&&fnModel(null,"base")==="","model");
ok(fnPhone("2")&&fnPhone("4")&&!fnPhone("3")&&!fnPhone("C"),"tylko fonia");
console.log(fails?fails+" błędów":"OK");process.exit(fails?1:0);
