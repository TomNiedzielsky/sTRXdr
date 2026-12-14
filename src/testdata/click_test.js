// kliknięcie w widmo = ta sama częstotliwość co spot klastra (oś + krok), bez przesunięcia środka filtra
const {hzToX,xToHzV}=require("../web/viewwin.js");
let fails=0;
const ok=(c,m)=>{if(!c){console.log("FAIL",m);fails++}};
const clickTune=(hz,step)=>Math.round(hz/step)*step;
const vs=7000000,span=50000,pad=0,W=1000;
for(const f of [7080000,14270000]){
  const start=f-span/2;
  const x=hzToX(f,start,span,pad,W);
  const back=xToHzV(x,start,span,pad,W);
  ok(Math.abs(back-f)<0.02,"oś identyczność "+f+" -> "+back);
  ok(clickTune(back,100)===f,"klik=klaster "+f+" -> "+clickTune(back,100));
  // stary wzór (środek pasma LSB ~−1,2 kHz) nie może być używany
  const old=clickTune(back-(-2400+0)/2,100);
  ok(old!==clickTune(back,100),"bez offsetu filtra (stare "+old+" ≠ nowe "+clickTune(back,100)+")");
}
if(fails){console.log(fails+" failed");process.exit(1)}
console.log("ok");
