// SPDX-License-Identifier: GPL-3.0-only
// Przycisk „i” w METEO: plany stacji dają się odczytać, każdy rodzaj ma opis PL i EN, „teraz” i „następna” liczone dobrze.
const a=require("assert"),{MP_ST,MP_PL,MP_EN,mpList,mpText,mpNow}=require("../web/meteoplan.js"),{MT_ST}=require("../web/meteo.js");
let n=0;
for(const s of MP_ST){const l=mpList(s.p),st=MT_ST.find(x=>x.id===s.id);a(st&&(st.k==="rtty")===!!s.tty,s.n);
  l.forEach((e,i)=>{n++;a(e[0]>=0&&e[0]<1440,s.n);a(!i||e[0]>l[i-1][0],s.n+": dwa razy ta sama godzina "+e);
    for(const D of [MP_PL,MP_EN]){const t=mpText(D,e);a(t&&!/undefined/.test(t),s.n+" "+e)}})}
for(const s of MT_ST)for(const f of s.f)a(MP_ST.some(p=>p.id===s.id&&(!p.f||p.f.includes(f[0]))),"brak planu "+f[0]); // każda częstotliwość ma plan
const h=mpList(MP_ST[0].p),at=(H,M)=>{const r=mpNow(h,H*60+M);return [r.on<0?null:h[r.on][1]+h[r.on][2],h[r.next][0]]};
a.deepEqual(at(11,12),["u36,48",11*60+23]);a.deepEqual(at(12,20),["V",12*60+36]);a.deepEqual(at(17,0),[null,18*60]);a.deepEqual(at(23,0),[null,4*60+30]);a.deepEqual(at(2,0),[null,4*60+30]);
const t=mpList(MP_ST[6].p);a.equal(t[mpNow(t,23*60+59,1).on][1],"d");a.equal(mpText(MP_PL,[0,"e","1"]),"Prognoza na 5 dni: Bałtyk");a.equal(mpText(MP_EN,[0,"p","48,72"]),"Surface forecast (+48, +72 h)");
console.log("meteoplan OK: "+n+" pozycji");
