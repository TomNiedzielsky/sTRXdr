// SPDX-License-Identifier: GPL-3.0-only
// node testdata/spec3d_test.js – 3.1.0: rzut widma 3D (web/spec3d.js) zgadza się z osią wykresu i wodospadu.
const {s3K,s3Proj,S3_RAMP}=require("../web/spec3d.js");const {hzToX}=require("../web/viewwin.js");let fails=0;
const ok=(c,m)=>{if(!c){console.log("FAIL",m);fails++}};const near=(a,b,t)=>Math.abs(a-b)<=(t||1e-6);
const W=1600,padL=36,cx=padL+(W-padL)/2,vs=14000000,sp=100000;
// szum (poniżej progu) i najnowszy wiersz leżą na płaszczyźnie odniesienia: ta sama kreska co na wykresie
for(const hz of [vs+1000,vs+sp/2,vs+sp-1000]){const x=hzToX(hz,vs,sp,padL,W);
  ok(near(s3Proj(x,300,s3K(50,60,200,0.45,0.5),cx,0)[0],x),"szum na osi "+hz);
  ok(near(s3Proj(x,0,s3K(200,60,200,0.45,0),cx,0)[0],x),"najnowszy wiersz na osi "+hz)}
// środek (VFO w CENTER) zostaje kreską przy każdej głębi
for(const k of [0,0.2,0.45])ok(near(s3Proj(cx,500,k,cx,0)[0],cx),"środek k="+k);
// mocniejszy sygnał = bliżej (większe k), bez przekroczenia kmax; głębia rośnie z wiekiem do RAMP
ok(s3K(150,60,200,0.45,1)<s3K(200,60,200,0.45,1),"mocniejszy bliżej");ok(near(s3K(400,60,200,0.45,1),0.45),"kmax");
ok(s3K(200,60,200,0.45,S3_RAMP/2)<s3K(200,60,200,0.45,S3_RAMP),"rampa wieku");ok(s3K(200,60,200,0,1)===0,"głębia 0 = płasko");
// bliżej = dalej od środka (perspektywa), po obu stronach symetrycznie
const l=s3Proj(cx-300,200,0.3,cx,0),r=s3Proj(cx+300,200,0.3,cx,0);ok(l[0]<cx-300&&r[0]>cx+300&&near(cx-l[0],r[0]-cx),"perspektywa");
if(fails){console.log(fails+" błędów");process.exit(1)}console.log("spec3d OK");
