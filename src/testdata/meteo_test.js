// SPDX-License-Identifier: GPL-3.0-only
// Zakładka METEO: lista stacji, przeliczenie na częstotliwość radia, godziny nadawania.
const a=require("assert"),{MT_ST,mtDial,mtOnAir,mtHM,mtFind}=require("../web/meteo.js");
a.equal(mtDial("fax",7880),7878100);a.equal(mtDial("rtty",10100.8),10099300);a.equal(mtDial("fax",13882.5),13880600);
a(mtOnAir([3855],3)&&mtOnAir([2618.5,22,5],23)&&mtOnAir([2618.5,22,5],2)&&!mtOnAir([2618.5,22,5],12)&&mtOnAir([147.3,5,22],5)&&!mtOnAir([147.3,5,22],22));
a.equal(mtHM(20.75),"20:45");a.equal(mtHM(5),"05:00");
const seen=new Set();for(const s of MT_ST)for(const f of s.f){const d=mtDial(s.k,f[0]);a(!seen.has(d));seen.add(d);const r=mtFind(d);a(r[0]===s&&r[1]===f);a(d>=30000&&d<30e6)}
a.equal(mtFind(14074000),null);
console.log("meteo OK: "+seen.size+" częstotliwości");
