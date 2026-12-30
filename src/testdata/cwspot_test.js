// Podpowiedź znaku w czacie CW (web/cwspot.js): prawdziwe teksty z odbioru Tomka 30.12.2026 (FT-710, 20 m)
const {cwSpotFit:fit,cwSpotPick:pick,cwFix,cwFixHtml}=require("../web/cwspot.js");
let fails=0;const eq=(a,b,m)=>{if(JSON.stringify(a)!==JSON.stringify(b)){fails++;console.log("FAIL",m,"jest",JSON.stringify(a),"ma być",JSON.stringify(b))}};
// złe odstępy: te same kropki i kreski
eq(fit("CQ RTUM7NY","RT27NY"),0,"2 odebrane jako UM");
eq(fit("DE IU 5 SHS","U5SHS"),0,"znak rozbity na słowa");
eq(fit("CQRT27NY","RT27NY"),0,"sklejone z CQ");
eq(fit("RK3QDE","RK3Q"),0,"sklejone z DE");
eq(fit("TTYU7DZ 5NN","YU7DZ"),0,"śmieci przed znakiem");
eq(fit("F6GLZ 5NN","E6GLZ"),9,"dwie różnice to inna stacja");
eq(fit("CQ RT2_NY","RT27NY"),2,"„_” w środku");
eq(fit("CQ RT_ ","RT27NY"),9,"za mało pewnych znaków");
eq(fit("__ _ _X","RT27NY"),9,"same kreski");
// bez podpowiedzi
eq(fit("CQ RT27NY K","RT27NY"),9,"odebrany dobrze");
eq(fit("SP9ABC SP9ABC K","SP9ADC"),9,"inny znak powtórzony dwa razy");
for(const c of ["RT27NY","RK3Q","SQ9TN","F6GLZ","R1IBG","EA5TT","IK5ESE"])
  eq(fit("R R TNX FER CALL UR RST 599 5NN NAME IS CRISTINEL HNY 73 QTH NR WARSAW HW? BEST DX OM GM ES GL TU EE",c),9,"zwykły tekst nie daje "+c);
// wybór: częstotliwość, własny znak, lepsze dopasowanie
const S=[{call:"RT27NY",f:14015000,src:"dx"},{call:"SP9ADC",f:14015100,src:"dx"}];
eq((pick("CQ RTUM7NY",S,14014980,"SQ9TN")||{}).call,"RT27NY","z klastra");
eq(pick("CQ RTUM7NY",S,14025000,"SQ9TN"),null,"inna częstotliwość");
eq(pick("CQ RTUM7NY",S,14014980,"RT27NY"),null,"własny znak");
eq(pick("",S,14014980,""),null,"pusto");
// zatwierdzony znak uzupełniany (Tomek 30.12): bez jednej litery / cyfry, z „_”, źle podzielony, rozbity
const F=(t,c,m)=>{const r=cwFix(t,c||"RK3Q",m||"SQ9TN");return [r.t.replace(/\u0001/g,"*"),...r.got]};
for(const [t,want,c] of [["RK3 DE U5SHS ",["*RK3Q DE U5SHS ","RK3"]],["K3Q K ",["*RK3Q K ","K3Q"]],["DE RKQ  R3Q ",["DE *RK3Q  *RK3Q ","RKQ","R3Q"]],["RK_Q ",["*RK3Q ","RK_Q"]],
  ["CQ RTUM7NY K ",["CQ *RT27NY K ","RTUM7NY"],"RT27NY"],["RT 27NY ",["*RT27NY ","RT 27NY"],"RT27NY"],["RT2NY ",["*RT27NY ","RT2NY"],"RT27NY"],
  ["TNX RK3",["TNX RK3"]],["TNX RK3Q RK3Q K ",["TNX RK3Q RK3Q K "]],["RK RK4Q UA3Q 5NN 73 TU ",["RK RK4Q UA3Q 5NN 73 TU "]],["__ _ RK__ ",["__ _ RK__ "]]])eq(F(t,c),want,"uzupełnianie: "+t);
eq(F("R R TNX FER CALL UR RST 599 5NN NAME IS CRISTINEL HNY 73 QTH NR WARSAW HW? BEST DX OM GM ES GL TU EE "),["R R TNX FER CALL UR RST 599 5NN NAME IS CRISTINEL HNY 73 QTH NR WARSAW HW? BEST DX OM GM ES GL TU EE "],"zwykły tekst bez zmian");
eq(F("SQ9T DE ","SQ9T","SQ9T"),["SQ9T DE "],"własny znak bez zmian");
eq(cwFix("RK3 K ","","SQ9TN").got,[],"bez zatwierdzonego znaku nic");
eq(cwFixHtml('\u0001<span class="call" data-c="RK3Q">RK3Q</span> K',["RK3"],"odebrano:",x=>x),'<span title=\'odebrano: RK3\' class="call fix" data-c="RK3Q">RK3Q</span> K',"zaznaczenie");
// szybkość: długi dymek i dużo stacji na częstotliwości
const t0=Date.now();for(let i=0;i<20;i++)pick("TNX FER CALL _RT2 ".repeat(40),Array(20).fill(S[0]),14015000,"");
const ms=(Date.now()-t0)/20;if(ms>60){fails++;console.log("FAIL za wolno",ms,"ms")}
if(fails)process.exit(1);console.log("cwspot OK",ms.toFixed(1)+" ms");
