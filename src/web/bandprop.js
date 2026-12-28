// SPDX-License-Identifier: GPL-3.0-only
// Kolorowe kreski pod pasmami VFO-A i VFO-B (prośba Tomka 28.12): propagacja z naszego lokatora. Liczy je ten sam doradca co w kuli DX
// (gLevels w globe-core.js): zgłoszenia z okolicy z 30 min + prognoza ze Słońca (NOAA). Bez lokatora albo danych kreski nie ma.
Object.assign(T.pl,{bpL:["zamknięte","słabo","średnio","dobrze"],bpT:"Propagacja {b} m: {l}. Zgłoszenia z okolicy w ostatnich 30 min: {n}, w tym dalekie: {d}.",bp11:"Ocena według pasma 10 m."});
Object.assign(T.en,{bpL:["closed","poor","fair","good"],bpT:"Propagation on {b} m: {l}. Reports from your area in the last 30 min: {n}, long distance: {d}.",bp11:"Rated by the 10 m band."});
if(!MODV){const WIN=30,SEL="#bandSeg button,#bandSegB button";
  const draw=j=>{const c=j&&gLevels(j,WIN);
    for(const b of document.querySelectorAll(SEL)){const v=b.dataset.v,x=c&&c[G_BANDS.findIndex(g=>g[0]===(v==="11"?"10":v)+"m")]; // na 11 m nie ma zgłoszeń – zachowuje się jak 10 m
      if(!x||x.l==null){delete b.dataset.prop;delete b.dataset.tip;continue}
      b.dataset.prop=x.l;b.dataset.tip=lx("bpT").replace("{b}",v).replace("{l}",lx("bpL")[x.l]).replace("{n}",x.n).replace("{d}",x.far)+(v==="11"?" "+lx("bp11"):"")}};
  let last=0;
  const load=async()=>{let next=60e3;try{const r=await fetch("/api/globe?w="+WIN,{cache:"no-store"});if(!r.ok)throw 0;const j=await r.json();last=Date.now();draw(j);if(!j.wx.t&&!j.wx.err&&!j.offline)next=4e3}
    catch(_){if(Date.now()-last>10*60e3)draw(null)} // dłużej bez danych – kreski nie udają bieżących
    setTimeout(load,next)};
  setTimeout(load,2500)}
