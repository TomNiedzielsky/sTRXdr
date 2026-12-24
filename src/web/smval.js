// SPDX-License-Identifier: GPL-3.0-only
// 3.0.3 (t1039u, t1040u, t1042u): jeden S-metr dla okna PC (lokalnie i zdalnie w przeglądarce) i telefonu (m/, aplikacja
// Android – m/ w WebView). Odczyty z serwera co 100 ms (wiadomość „m”, bez dodatkowych komend CAT) i płynne wskazanie
// w requestAnimationFrame: szybki wzrost (~50 ms), wolniejszy spadek (~300 ms) jak w klasycznym wskaźniku,
// kropka szczytu trzymana 2 s. Każde okno wybiera wartość (pick) i rysuje (draw).
(function(){
  let raw={sm:0,po:0,tx:false},t0=0;const L=[];
  function feed(sm,po,tx){raw={sm:sm>0?sm:0,po:po>0?po:0,tx:!!tx}}
  function meter(pick,draw){L.push({pick,draw,a:0,pk:0,pkT:0,da:-1,dp:-1})}
  function frame(t){if(window.cpuSkip&&window.cpuSkip(t)){requestAnimationFrame(frame);return}
    const dt=Math.min(.1,t0?(t-t0)/1000:.016);t0=t;const now=Date.now();
    for(const m of L){const v=m.pick(raw)||0;m.a+=(v-m.a)*(1-Math.exp(-dt/(v>m.a?.05:.3)));
      if(m.a>=m.pk){m.pk=m.a;m.pkT=now}else if(now-m.pkT>2000)m.pk=Math.max(m.a,m.pk-40*dt);
      if(Math.abs(m.a-m.da)>.1||Math.abs(m.pk-m.dp)>.1){m.da=m.a;m.dp=m.pk;m.draw(m.a,m.pk,raw.tx)}}
    requestAnimationFrame(frame)}
  requestAnimationFrame(frame);
  window.SMV={feed,meter};
  if(typeof module!=="undefined")module.exports=window.SMV;
})();
