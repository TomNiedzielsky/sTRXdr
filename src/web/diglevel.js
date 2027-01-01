// SPDX-License-Identifier: GPL-3.0-only
// Suwak „Poziom nadawania” emisji cyfrowych (31.12, zgłoszenie Leszka: ALC na czerwonym przy FT8). Jeden wspólny poziom P.digLvl
// (1–100%, domyślnie 100 = jak dotąd) pod przyciskami FT8/FT4, PSK31, RTTY i SSTV. Działa od razu, także w trakcie nadawania.
// Dźwięk: digVol w web/audio.js (za bramką PTT); mikrofon i komunikaty F1–F4 bez zmian. Winlink ma własny dźwięk (ardopcf).
// Pilnowanie ALC (prośba Tomka 31.12): gdy przy nadawaniu emisji cyfrowej ALC stoi powyżej połowy (alcWatch), komunikat mówi,
// gdzie zmniejszyć poziom; potem cisza 5 minut, a po ruszeniu suwaka 10 s.
// AUTO (prośba Tomka 31.12, P.digAuto, domyślnie wył.): zamiast komunikatu program sam ścisza, aż ALC zejdzie do granicy.
// Płynnie (Tomek 1.01.2027): pierwszy krok po ok. 1,5 s, następne co ok. 1 s (świeży odczyt ALC), małe, z łagodnym przejściem dźwięku (digSoft).
// Tylko w dół: sam nigdy nie podgłaśnia, żeby moc nie wzrosła bez wiedzy użytkownika.
// Pole „max ALC” (Tomek 1.01.2027, P.digAlcMax w %, domyślnie 50): od jakiego ALC działa AUTO i komunikat. Pełna skala ALC = 100%.
// Zamknięcie albo zmiana modułu (i start programu) przywraca 100% (prośba Tomka 31.12); samo AUTO zostaje włączone.
// Test: testdata/diglevel_test.js.
"use strict";
// alcWatch: s = {n, quiet}, max = granica w %; true = pokaż komunikat. Trzy odczyty z rzędu (ok. 1,5 s), żeby nie reagować na samo włączenie nadajnika.
// seq = numer odczytu ALC z radia: ten sam odczyt pokazany w kilku stanach (Hamlib pyta wolniej) liczy się raz, bo AUTO ściszało
// ponad potrzebę, na starym odczycie (Leszek 1.01.2027, FT-991A: ALC prawie zero, a moc 4–5 W z 20).
function alcWatch(s,tx,alc,now,max,seq){
  if(tx&&seq!==undefined&&seq===s.seq)return false;
  s.seq=seq;
  s.n=tx&&alc>max/100*255?s.n+1:0;
  if(s.n<3||now<s.quiet)return false;
  s.n=0;s.quiet=now+300000;return true;
}
// digDown: następny niższy poziom (przy ALC blisko końca skali większy krok); 1% = niżej się nie da
function digDown(l,alc){return Math.max(1,Math.floor(l*(alc>=230?.85:.93)))}
Object.assign(T.pl,{digLv:"Poziom nadawania",digLvT:"Głośność sygnału wysyłanego do radia w FT8, FT4, PSK31, RTTY i SSTV (wspólna). Ustaw tak, żeby ALC przy nadawaniu nie przekraczało połowy. Mikrofonu nie zmienia.",digAutoT:"Program sam zmniejsza ten poziom przy nadawaniu, aż ALC nie przekracza wartości „max ALC”. Nigdy sam nie podgłaśnia: po zmianie radia, pasma lub mocy podnieś suwak ręcznie.",digMax:"max ALC",digMaxT:"Do ilu procent skali ALC może dojść przy nadawaniu (10–95, zwykle 50). Powyżej AUTO ścisza, a bez AUTO pojawia się komunikat. Za duże ALC zniekształca sygnał.",digAlc:"ALC za wysokie ({a}%) – sygnał może być zniekształcony. Zmniejsz suwak „{p}”: zakładka {e} → {m}, pod przyciskiem {h}."});
Object.assign(T.en,{digLv:"TX level",digLvT:"Level of the signal sent to the radio in FT8, FT4, PSK31, RTTY and SSTV (shared). Set it so that ALC stays at or below half while transmitting. Does not change the microphone.",digAutoT:"The program lowers this level by itself while transmitting until ALC stays at or below “max ALC”. It never raises it: after changing the radio, band or power, move the slider up yourself.",digMax:"max ALC",digMaxT:"How far up the ALC scale transmitting may go (10–95 percent, usually 50). Above it AUTO turns the level down, and without AUTO a message appears. Too much ALC distorts the signal.",digAlc:"ALC too high ({a}%) – the signal may be distorted. Turn down the “{p}” slider: {e} tab → {m}, below the {h} button."});
{
  const rows=[],W={n:0,quiet:0},DIG=/^(ft8|ft4|psk31|rtty|sstv)$/;let last="";P.digLvl=100;
  const alcMax=()=>Math.max(10,Math.min(95,Math.round(+P.digAlcMax)||50));
  const show=()=>{for(const r of rows){r.in.value=P.digLvl;r.v.textContent=P.digLvl+"%";r.a.classList.toggle("on",!!P.digAuto);r.m.value=alcMax()}};
  const setLv=(v,soft)=>{P.digLvl=v;show();save();host.setTxParams(soft?{digLvl:v,digSoft:true}:{digLvl:v})};
  for(const id of ["ft8Halt","pskStop","rttyStop","sstvStop"]){ // zawsze pod rzędem z przyciskiem Stop TX
    const d=document.createElement("div");d.className="arow mini digLv";
    d.innerHTML='<span data-i="digLv" data-ti="digLvT"></span><input type="range" min="1" max="100" step="1" data-ti="digLvT"><b class="mono"></b><button class="btn sm tog" data-ti="digAutoT">AUTO</button><span data-i="digMax" data-ti="digMaxT"></span><input type="number" class="mono" min="10" max="95" step="5" style="width:52px" data-ti="digMaxT"><span>%</span>';
    $(id).closest(".arow").after(d);
    const r={in:d.querySelector("input"),m:d.querySelector("input[type=number]"),v:d.querySelector("b"),a:d.querySelector("button")};rows.push(r);
    r.in.oninput=()=>{W.quiet=Date.now()+(P.digAuto?0:10000);W.n=0;setLv(+r.in.value)};
    r.m.onchange=()=>{P.digAlcMax=+r.m.value;P.digAlcMax=alcMax();W.quiet=0;W.n=0;show();save()};
    r.a.onclick=()=>{P.digAuto=!P.digAuto;W.quiet=0;W.n=0;show();save()};
  }
  show();
  // digKey: to samo skrótami klawiszowymi (web/keymap.js); poziom tylko przy włączonym module, bo bez niego i tak jest 100%
  window.digKey=(k,d)=>{
    if(k==="lv"){if(!DIG.test(v1.active||""))return false;W.quiet=Date.now()+(P.digAuto?0:10000);W.n=0;setLv(Math.max(1,Math.min(100,P.digLvl+d)));showToast(lx("digLv")+": "+P.digLvl+"%");return}
    if(k==="auto"){rows[0].a.onclick();showToast(lx("kmAuto")+": "+lx(P.digAuto?"kmOn":"kmOff"));return}
    rows[0].m.value=alcMax()+d;rows[0].m.onchange();showToast(lx("digMax")+": "+P.digAlcMax+"%")};
  const prev=window.onStatus;
  window.onStatus=s=>{prev&&prev(s);const m=typeof v1!=="undefined"&&v1.active||"",r=s.rig||{},p=s.ptt||{};
    if(m!==last){if(DIG.test(last)){W.quiet=0;setLv(100)}last=m}
    if(!alcWatch(W,!!host.tx&&DIG.test(m)&&r.tx>0&&p.on&&p.kind==="keyer",r.alc,Date.now(),alcMax(),r.alcN))return;
    if(P.digAuto&&P.digLvl>1){W.quiet=0;W.n=1;setLv(digDown(P.digLvl,r.alc),true);return}
    const f={a:Math.round(r.alc/255*100),m:m.toUpperCase(),p:lx("digLv"),e:lx("emTab"),h:lx("halt")};
    const d=document.createElement("div");d.className="err";d.textContent=lx("digAlc").replace(/\{(\w)\}/g,(_,k)=>f[k]);
    d.onclick=()=>d.remove();$("toast").appendChild(d);setTimeout(()=>d.remove(),10000)}; // dłużej niż zwykły dymek; kliknięcie zamyka (dymek leży nad PTT)
}
