// SPDX-License-Identifier: GPL-3.0-only
// 2.2.0 (t607): telemetria wątku UI do dziennika diagnostycznego (UI-PERF) co 60 s – opóźnienie pętli zdarzeń
// (kolejka wiadomości WS czeka na ten sam wątek), długie zadania (PerformanceObserver longtask), FPS, liczba węzłów DOM, pamięć JS.
(()=>{const S={lt:0,ltMax:0,fr:0,lagMax:0,lagSum:0,lagN:0,t0:performance.now()};
 try{new PerformanceObserver(l=>{for(const e of l.getEntries()){S.lt++;if(e.duration>S.ltMax)S.ltMax=e.duration}}).observe({type:"longtask"})}catch(e){}
 const raf=()=>{S.fr++;requestAnimationFrame(raf)};requestAnimationFrame(raf);
 // sygnał życia dla watchdoga zawieszenia (hang.go): co 2 s polecenie uihb z najdłuższą przerwą pętli zdarzeń okna [ms]; okno w tle nie zgłasza przerw
 let exp=performance.now()+500,hbLag=0,hbN=0;setInterval(()=>{const now=performance.now(),lag=Math.max(0,now-exp);exp=now+500;S.lagSum+=lag;S.lagN++;if(lag>S.lagMax)S.lagMax=lag;if(lag>hbLag)hbLag=lag;
  if(++hbN%4===0){const vis=document.visibilityState==="visible";try{send({cmd:"uihb",n:vis?Math.round(hbLag):0,on:vis})}catch(e){}hbLag=0}},500);
 setInterval(()=>{const dt=(performance.now()-S.t0)/1000,m=performance.memory;
  const v="fps="+(S.fr/dt).toFixed(1)+" lag="+(S.lagSum/Math.max(1,S.lagN)).toFixed(0)+"/"+S.lagMax.toFixed(0)+"ms longtask="+S.lt+"/"+S.ltMax.toFixed(0)+"ms dom="+document.getElementsByTagName("*").length+
   (m?" heap="+(m.usedJSHeapSize/1048576).toFixed(0)+"MB":"")+(typeof P!=="undefined"&&P.cpuSave?" oszczedzaj=1":"")+" vis="+document.visibilityState+(typeof ws!=="undefined"&&ws?" wsOut="+ws.bufferedAmount:"");
  try{send({cmd:"uiPerf",value:v})}catch(e){}
  Object.assign(S,{lt:0,ltMax:0,fr:0,lagMax:0,lagSum:0,lagN:0,t0:performance.now()})},60000)})();
