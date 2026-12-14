// 2.0.1: filtr śmieci PSK31 – dobre linie zostają, losowe znaki są wycinane
const {pskGarbage,pskSensible}=require("../web/pskclean.js");
let fails=0;const eq=(n,a,b)=>{if(a!==b){fails++;console.log("FAIL",n,"got",a,"want",b)}};
for(const s of ["CQ CQ CQ DE SQ9TN SQ9TN SQ9TN PSE K","SQ9TN DE DL1ABC UR RST 599 599 NAME HANS QTH BERLIN HW? SQ9TN DE DL1ABC K","tnx fer qso 73 gl","hello my name is tom and my qth is warsaw","DL1ABC DE SQ9TN/P K","73","CQ"])eq("ok:"+s,pskGarbage(s),false);
for(const s of ["xQ%7#k@p!^~","eee t e tt ee","~Zj^9 q#Pw$x","tTeEe aEt","qzxkv bcdfg hjklm","aBxQ kLmN zXcV","e","t "])eq("bad:"+s,pskGarbage(s),true);
eq("pusta",pskGarbage(""),false);
// 2.0.4: dymek tylko z sensownego tekstu
for(const s of ["CQ CQ DE SQ9TN K","SQ9TN DE DL1ABC","73 GL","UR RST 599"])eq("dymek:"+s,pskSensible(s),true);
for(const s of ["e","t e","?","??","eee t e","xQ%7#k@p!^~","A\u0001B C","  ","o !!"])eq("bez dymka:"+JSON.stringify(s),pskSensible(s),false);
if(fails){console.log(fails+" błędów");process.exit(1)}console.log("pskclean OK");
