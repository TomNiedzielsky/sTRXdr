// 3.0.5: telefon – znak, tryb i komentarz spotu DX Cluster wstawiane na stronę po oczyszczeniu (mEsc)
const src=require("fs").readFileSync(__dirname+"/../web/m/m.js","utf8");
let fails=0;const eq=(n,a,b)=>{if(a!==b){fails++;console.log("FAIL",n,"got",a,"want",b)}};
const m=src.match(/^function mEsc\(t\)\{.*$/m);
if(!m){console.log("FAIL brak mEsc w m.js");process.exit(1)}
const mEsc=new Function(m[0]+";return mEsc")();
eq("znaki",mEsc('<img src=x onerror="a">&'),"&lt;img src=x onerror=&quot;a&quot;&gt;&amp;");
eq("zwykły znak",mEsc("SQ9TN/P"),"SQ9TN/P");
const line=src.split("\n").find(l=>l.includes('$("spots").innerHTML'))||"";
for(const k of ["${mEsc(s.c)}","data-c=\"${mEsc(s.c)}\"","data-md=\"${mEsc(s.md)}\"","mEsc(s.m||\"\")"])eq("spot "+k,line.includes(k),true);
eq("bez surowego znaku",/\$\{s\.c\}/.test(line),false);
if(fails){console.log(fails+" błędów");process.exit(1)}console.log("mspots OK");
