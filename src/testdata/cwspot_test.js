// Podpowiedź znaku w czacie CW (web/cwspot.js): prawdziwe teksty z odbioru Tomka 30.12.2026 (FT-710, 20 m)
const {cwSpotFit:fit,cwSpotPick:pick}=require("../web/cwspot.js");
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
// szybkość: długi dymek i dużo stacji na częstotliwości
const t0=Date.now();for(let i=0;i<20;i++)pick("TNX FER CALL _RT2 ".repeat(40),Array(20).fill(S[0]),14015000,"");
const ms=(Date.now()-t0)/20;if(ms>60){fails++;console.log("FAIL za wolno",ms,"ms")}
if(fails)process.exit(1);console.log("cwspot OK",ms.toFixed(1)+" ms");
