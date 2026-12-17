// node testdata/pkdots_test.js – kropki Peak Hold (3.0.4): zwykłe widmo jak 2.2.0, sweep (schodki) = kropka na schodek
const {pkDots}=require("../web/viewwin.js");let fails=0;const ok=(c,m)=>{if(!c){console.log("FAIL",m);fails++}};
const N=850,v=new Float32Array(N);for(let i=0;i<N;i++)v[i]=100+((i*37)%11);
const a=pkDots(v,3,"radio");ok(a.length===Math.ceil(N/3)&&a[0][0]===0&&a[1][0]===3&&a[a.length-1][0]===849&&a.every(([i,y])=>y===v[i]),"FT-710: co sk binów jak 2.2.0");
// 3.0.5 (t1102u): SDR i inne źródła jak radio (co ~3 px), bez grupowania
const g=new Float32Array(N);for(let i=0;i<N;i++)g[i]=80+10*Math.sin(i/7);
for(const src of ["sdr","icscope"])ok(JSON.stringify(pkDots(g,3,src))===JSON.stringify(pkDots(g,3,"radio")),src+": jak radio");
// sweep: 75 pomiarów rozciągniętych na 850 binów (najbliższy punkt) – kropka na pomiar + kropka pośrednia (średnia) między sąsiednimi
const P=75,s=new Float32Array(N);for(let i=0;i<N;i++)s[i]=50+(Math.round(i*(P-1)/(N-1))%7)*10+Math.round(i*(P-1)/(N-1))*0.01;
const b=pkDots(s,3,"sweep");ok(b.length===2*P-1,"sweep: 75 pomiarów + 74 pośrednie ("+b.length+")");
ok(b.every((d,k)=>k===0||d[0]>b[k-1][0]),"sweep: rosnące pozycje");
for(let k=0;k<b.length;k+=2){ok(Number.isInteger(b[k][0])&&b[k][1]===s[b[k][0]],"sweep: pomiar "+k);if(k)ok(s[b[k][0]]!==s[b[k-2][0]],"sweep: inny schodek "+k)}
for(let k=1;k<b.length;k+=2){const p=b[k-1],q=b[k+1];ok(Math.abs(b[k][0]-(p[0]+q[0])/2)<1e-9&&Math.abs(b[k][1]-(p[1]+q[1])/2)<1e-4,"sweep: pośrednia "+k)}
// 3.0.5 (t1089u): kolory i linia/kropki Peak Hold w pasku widma tuż za Wodospadem; bez legendy widmo/szczyty/VFO
const fs=require("fs"),html=fs.readFileSync(__dirname+"/../web/index.html","utf8"),look=fs.readFileSync(__dirname+"/../web/look.js","utf8");
ok(!/class="legend"|lgPeak/.test(html)&&!look.includes("lgPeak"),"bez legendy i lgPeak");
ok(/id="wfSeg">.*?<\/span><\/span>\s*<span class="grp pkpick">.*?id="pkSw".*?id="pkStyleSeg"/.test(html),"Szczyty (kolory + linia/kropki) tuż za Wodospadem");
if(fails){console.log(fails+" błędów");process.exit(1)}console.log("pkdots OK");
