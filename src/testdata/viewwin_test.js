// node testdata/viewwin_test.js – test mapowania częstotliwości (uruchamiany z go test, gdy jest node)
const {viewWin,CROP_HZ,hzToX,xToHzV}=require("../web/viewwin.js");const K=0.93;let fails=0;
const ok=(c,m)=>{if(!c){console.log("FAIL",m);fails++}};
const fr=(fam,start,nom,vfo)=>{const span=nom/K,c=start+nom/2;return {fam,start:c-span/2,end:c+span/2,vfoA:vfo}};
const near=(a,b,t)=>Math.abs(a-b)<=(t||1);
// bez przycięcia: jak 1.0.2
for(const fam of [0,1,2]){const f=fr(fam,7000000,50000,7020000),w=viewWin(f,K,false,{});ok(near(w.s,f.start+(f.end-f.start)*(1-K)/2,1e-6)&&near(w.sp,(f.end-f.start)*K,1e-6),"1.0.2 fam "+fam)}
// FIX 80 m: 3,5–3,8 MHz na całej szerokości
let w=viewWin(fr(2,3500000,500000,3700000),K,true,{});ok(near(w.s,3500000)&&near(w.sp,300000),"FIX 80m "+JSON.stringify(w));
const x2hz=(x,W)=>w.s+x/W*w.sp, hz2x=(hz,W)=>(hz-w.s)/w.sp*W;
ok(near(x2hz(0,1000),3500000)&&near(x2hz(1000,1000),3800000)&&near(hz2x(3650000,1000),500,0.01),"klik/oś FIX");
// CENTER: środek okna = VFO
w=viewWin(fr(0,14100000,500000,14350000),K,true,{});ok(near(w.s+w.sp/2,14350000)&&near(w.sp,CROP_HZ),"CENTER");
// 1.0.4: znacznik VFO, krzyżyk, etykieta osi i kliknięcie – to samo mapowanie (FIX/CENTER, wszystkie spany, z przycięciem i bez)
const SPANS=[10e3,20e3,50e3,100e3,200e3,500e3,1e6];
for(const W of [1000-340,1280-340,1920-340])for(const fam of [0,2])for(const sp of SPANS)for(const crop of [false,true]){
  const f=fr(fam,3500000,sp,3500000+sp*0.37),v=viewWin(f,K,crop,{}),padL=38;
  for(const hz of [v.s+v.sp*0.1,v.s+v.sp*0.5,v.s+v.sp*0.93]){
    const xMarker=hzToX(hz,v.s,v.sp,padL,W);           // pionowa kreska VFO na częstotliwości hz
    const xLabel=hzToX(hz,v.s,v.sp,padL,W);            // etykieta osi hz
    const hzClick=xToHzV(xMarker,v.s,v.sp,padL,W);     // kliknięcie / krzyżyk w tym miejscu
    ok(near(xMarker,xLabel,1e-9)&&near(hzClick,hz,1e-6),`W${W} fam${fam} span${sp} crop${crop} hz${hz}`)}
  // wodospad: piksele urządzenia (dpr 1,25) – ta sama częstotliwość w tym samym miejscu (po przeliczeniu dpr)
  const d=1.25,hz=v.s+v.sp*0.42;ok(near(hzToX(hz,v.s,v.sp,padL*d,W*d)/d,hzToX(hz,v.s,v.sp,padL,W),1e-6),"wodospad dpr")}
if(fails){console.log(fails+" błędów");process.exit(1)}console.log("viewwin OK");
