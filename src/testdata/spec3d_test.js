// SPDX-License-Identifier: GPL-3.0-only
// node testdata/spec3d_test.js – 3.1.0: widmo 3D (web/spec3d.js): rzut zgodny z osią wykresu, płaskie wstęgi (jedna głębokość na wstęgę).
const {s3Proj,s3Bands}=require("../web/spec3d.js");const {hzToX}=require("../web/viewwin.js");let fails=0;
const ok=(c,m)=>{if(!c){console.log("FAIL",m);fails++}};const near=(a,b,t)=>Math.abs(a-b)<=(t||1e-6);
const W=1600,padL=36,cx=padL+(W-padL)/2,vs=14000000,sp=100000;
// płaszczyzna odniesienia (k=0) = ta sama kreska co na wykresie i w wodospadzie
for(const hz of [vs+1000,vs+sp/2,vs+sp-1000]){const x=hzToX(hz,vs,sp,padL,W);ok(near(s3Proj(x,300,0,cx,0)[0],x),"oś "+hz)}
// środek (VFO w CENTER) zostaje kreską przy każdej głębi; bliżej = dalej od środka, symetrycznie
for(const k of [0,0.2,0.35])ok(near(s3Proj(cx,500,k,cx,0)[0],cx),"środek k="+k);
const l=s3Proj(cx-300,200,0.3,cx,0),r=s3Proj(cx+300,200,0.3,cx,0);ok(l[0]<cx-300&&r[0]>cx+300&&near(cx-l[0],r[0]-cx),"perspektywa");
// wstęgi: szum = 0, każda wstęga jedna głębokość na całej szerokości, mocniejsza bliżej
const N=100,bins=new Uint8Array(N).fill(80),lvl=new Float32Array(N),out=new Uint8Array(N);
for(let i=20;i<30;i++)bins[i]=150+(i%3)*20;bins[24]=120; // SSB z dołkiem w środku
for(let i=60;i<63;i++)bins[i]=120;                        // słaby CW
s3Bands(bins,lvl,100,210,out);
ok(out[5]===0&&out[45]===0&&out[90]===0,"szum = tło");
ok(out.slice(19,31).every(v=>v===out[20])&&out[20]>0,"SSB jedna głębokość (z dołkiem) "+Array.from(out.slice(18,32)));
ok(out.slice(59,64).every(v=>v===out[60])&&out[60]>0,"CW jedna głębokość");
ok(out[20]>out[60],"mocniejsza bliżej");
// stacja przestaje na chwilę nadawać (CW) – w kolejnym wierszu głębokość tej samej wstęgi prawie bez zmian
const prev=out[60];bins.fill(80);for(let i=60;i<63;i++)bins[i]=106;s3Bands(bins,lvl,100,210,out);ok(Math.abs(out[60]-prev)<=3,"głębokość stabilna "+prev+"→"+out[60]);
if(fails){console.log(fails+" błędów");process.exit(1)}console.log("spec3d OK");
