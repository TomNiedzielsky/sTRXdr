// SPDX-License-Identifier: GPL-3.0-only
// Kolorowe kreski pod pasmami VFO-A i VFO-B (prośba Tomka 28.12): propagacja z naszego lokatora. Ocena jak na stronie Super Cluster SQ9TN
// (gLevels w globe-core.js): SFI, Kp (NOAA) i pora dnia; zgłoszenia na fonii z okolicy tylko w podpowiedzi. Bez lokatora albo danych kreski nie ma.
// Wyłącznik: Ustawienia → Wygląd (P.bandProp, domyślnie wł.); wyłączone = nic nie pobiera, a wybrane pasmo ma z powrotem pomarańczowy pasek (v1.css).
Object.assign(T.pl,{bpOpt:"Propagacja na przyciskach pasm (kolorowe kreski)",bpL:["słaba","umiarkowana","dobra","bardzo dobra"],bpT:"Propagacja {b} m: {l}. Zgłoszenia na fonii z okolicy w ostatnich 30 min: {n}, w tym dalekie: {d}.",bp11:"Ocena według pasma 10 m."});
Object.assign(T.en,{bpOpt:"Propagation on the band buttons (coloured bars)",bpL:["poor","fair","good","very good"],bpT:"Propagation on {b} m: {l}. Phone reports from your area in the last 30 min: {n}, long distance: {d}.",bp11:"Rated by the 10 m band."});
if(!MODV){const WIN=30,SEL="#bandSeg button,#bandSegB button";
  const draw=j=>{const c=j&&gLevels(j,WIN);
    for(const b of document.querySelectorAll(SEL)){const v=b.dataset.v,x=c&&c[G_BANDS.findIndex(g=>g[0]===(v==="11"?"10":v)+"m")]; // na 11 m nie ma zgłoszeń – zachowuje się jak 10 m
      if(!x||x.l==null){delete b.dataset.prop;delete b.dataset.tip;continue}
      b.dataset.prop=x.l;b.dataset.tip=lx("bpT").replace("{b}",v).replace("{l}",lx("bpL")[x.l]).replace("{n}",x.n).replace("{d}",x.far)+(v==="11"?" "+lx("bp11"):"")}};
  let last=0,tm=0;const box=$("bandProp"),show=()=>{box.checked=P.bandProp!==false};
  const load=async()=>{let next=60e3;clearTimeout(tm);show();if(!box.checked){draw(null);return}
    try{const r=await fetch("/api/globe?w="+WIN,{cache:"no-store"});if(!r.ok)throw 0;const j=await r.json();last=Date.now();draw(box.checked?j:null);if(!j.wx.t&&!j.wx.err&&!j.offline)next=4e3}
    catch(_){if(Date.now()-last>10*60e3)draw(null)} // dłużej bez danych – kreski nie udają bieżących
    clearTimeout(tm);tm=setTimeout(load,next)};
  show();box.onchange=()=>{P.bandProp=box.checked;save();load()};tm=setTimeout(load,2500);
  {const o=window.applyThemeMix;window.applyThemeMix=function(){o();if(box.checked!==(P.bandProp!==false))load()}}} // ustawienia wczytane z programu
