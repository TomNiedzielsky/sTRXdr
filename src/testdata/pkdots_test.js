// node testdata/pkdots_test.js – kropki Peak Hold (3.0.4): zwykłe widmo jak 2.2.0, sweep (schodki) = kropka na schodek
const {pkDotIdx}=require("../web/viewwin.js");let fails=0;const ok=(c,m)=>{if(!c){console.log("FAIL",m);fails++}};
const N=850,v=new Float32Array(N);for(let i=0;i<N;i++)v[i]=100+((i*37)%11);
const a=pkDotIdx(v,3,false);ok(a.length===Math.ceil(N/3)&&a[0]===0&&a[1]===3&&a[a.length-1]===849,"FT-710: co sk binów jak 2.2.0");
// sweep: 75 pomiarów rozciągniętych na 850 binów (najbliższy punkt) – kropek tyle co pomiarów, nie ~280
const P=75,s=new Float32Array(N);for(let i=0;i<N;i++)s[i]=50+(Math.round(i*(P-1)/(N-1))%7)*10+Math.round(i*(P-1)/(N-1))*0.01;
const b=pkDotIdx(s,3,true);ok(b.length===P,"sweep: kropka na pomiar ("+b.length+")");
ok(b.every((i,k)=>k===0||i>b[k-1]),"sweep: rosnące indeksy");
for(let k=1;k<b.length;k++)ok(s[b[k]]!==s[b[k-1]],"sweep: każda kropka na innym schodku "+k);
if(fails){console.log(fails+" błędów");process.exit(1)}console.log("pkdots OK");
