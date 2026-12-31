// SPDX-License-Identifier: GPL-3.0-only
// Suwak „Poziom nadawania” emisji cyfrowych (31.12, zgłoszenie Leszka: ALC na czerwonym przy FT8). Jeden wspólny poziom P.digLvl
// (1–100%, domyślnie 100 = jak dotąd) pod przyciskami FT8/FT4, PSK31, RTTY i SSTV. Działa od razu, także w trakcie nadawania.
// Dźwięk: digVol w web/audio.js (za bramką PTT); mikrofon i komunikaty F1–F4 bez zmian. Winlink ma własny dźwięk (ardopcf).
// Pilnowanie ALC (prośba Tomka 31.12): gdy przy nadawaniu emisji cyfrowej ALC stoi powyżej połowy (alcWatch), komunikat mówi,
// gdzie zmniejszyć poziom; potem cisza 5 minut, a po ruszeniu suwaka 10 s.
// AUTO (prośba Tomka 31.12, P.digAuto, domyślnie wył.): zamiast komunikatu program sam ścisza co ok. 1,5 s, aż ALC zejdzie do połowy.
// Tylko w dół: sam nigdy nie podgłaśnia, żeby moc nie wzrosła bez wiedzy użytkownika.
// Zamknięcie albo zmiana modułu (i start programu) przywraca 100% (prośba Tomka 31.12); samo AUTO zostaje włączone.
// Test: testdata/diglevel_test.js.
"use strict";
// alcWatch: s = {n, quiet}; true = pokaż komunikat. Trzy odczyty z rzędu (ok. 1,5 s), żeby nie reagować na samo włączenie nadajnika.
function alcWatch(s,tx,alc,now){
  s.n=tx&&alc>127?s.n+1:0;
  if(s.n<3||now<s.quiet)return false;
  s.n=0;s.quiet=now+300000;return true;
}
// digDown: następny niższy poziom (przy ALC blisko końca skali większy krok); 1% = niżej się nie da
function digDown(l,alc){return Math.max(1,Math.floor(l*(alc>=230?.7:.85)))}
Object.assign(T.pl,{digLv:"Poziom nadawania",digLvT:"Głośność sygnału wysyłanego do radia w FT8, FT4, PSK31, RTTY i SSTV (wspólna). Ustaw tak, żeby ALC przy nadawaniu nie przekraczało połowy. Mikrofonu nie zmienia.",digAutoT:"Program sam zmniejsza ten poziom przy nadawaniu, aż ALC nie przekracza połowy. Nigdy sam nie podgłaśnia: po zmianie radia, pasma lub mocy podnieś suwak ręcznie.",digAlc:"ALC za wysokie ({a}%) – sygnał może być zniekształcony. Zmniejsz suwak „{p}”: zakładka {e} → {m}, pod przyciskiem {h}."});
Object.assign(T.en,{digLv:"TX level",digLvT:"Level of the signal sent to the radio in FT8, FT4, PSK31, RTTY and SSTV (shared). Set it so that ALC stays at or below half while transmitting. Does not change the microphone.",digAutoT:"The program lowers this level by itself while transmitting until ALC stays at or below half. It never raises it: after changing the radio, band or power, move the slider up yourself.",digAlc:"ALC too high ({a}%) – the signal may be distorted. Turn down the “{p}” slider: {e} tab → {m}, below the {h} button."});
{
  const rows=[],W={n:0,quiet:0},DIG=/^(ft8|ft4|psk31|rtty|sstv)$/;let last="";P.digLvl=100;
  const show=()=>{for(const r of rows){r.in.value=P.digLvl;r.v.textContent=P.digLvl+"%";r.a.classList.toggle("on",!!P.digAuto)}};
  const setLv=v=>{P.digLvl=v;show();save();host.setTxParams({digLvl:v})};
  for(const id of ["ft8Halt","pskStop","rttyStop","sstvStop"]){ // zawsze pod rzędem z przyciskiem Stop TX
    const d=document.createElement("div");d.className="arow mini digLv";
    d.innerHTML='<span data-i="digLv" data-ti="digLvT"></span><input type="range" min="1" max="100" step="1" data-ti="digLvT"><b class="mono"></b><button class="btn sm tog" data-ti="digAutoT">AUTO</button>';
    $(id).closest(".arow").after(d);
    const r={in:d.querySelector("input"),v:d.querySelector("b"),a:d.querySelector("button")};rows.push(r);
    r.in.oninput=()=>{W.quiet=Date.now()+(P.digAuto?0:10000);W.n=0;setLv(+r.in.value)};
    r.a.onclick=()=>{P.digAuto=!P.digAuto;W.quiet=0;W.n=0;show();save()};
  }
  show();
  const prev=window.onStatus;
  window.onStatus=s=>{prev&&prev(s);const m=typeof v1!=="undefined"&&v1.active||"",r=s.rig||{},p=s.ptt||{};
    if(m!==last){if(DIG.test(last)){W.quiet=0;setLv(100)}last=m}
    if(!alcWatch(W,!!host.tx&&DIG.test(m)&&r.tx>0&&p.on&&p.kind==="keyer",r.alc,Date.now()))return;
    if(P.digAuto&&P.digLvl>1){W.quiet=0;setLv(digDown(P.digLvl,r.alc));return}
    const f={a:Math.round(r.alc/255*100),m:m.toUpperCase(),p:lx("digLv"),e:lx("emTab"),h:lx("halt")};
    const d=document.createElement("div");d.className="err";d.textContent=lx("digAlc").replace(/\{(\w)\}/g,(_,k)=>f[k]);
    d.onclick=()=>d.remove();$("toast").appendChild(d);setTimeout(()=>d.remove(),10000)}; // dłużej niż zwykły dymek; kliknięcie zamyka (dymek leży nad PTT)
}
