// SPDX-License-Identifier: GPL-3.0-only
// Kula LOG (web/globelog-core.js): wybór łączności, kolejność stacji, plan odtwarzania historii; okno i główny program.
const g0=require('fs').readFileSync(__dirname+'/../web/globelog.js','utf8');const assert=require("assert"),fs=require("fs"),path=require("path");Object.assign(global,require("../web/globe-core.js"));const L=require("../web/globelog-core.js");
const t=(y,m=1)=>Date.UTC(y,m-1,5)/1000,now=t(2027),b=x=>L.LG_BANDS.findIndex(q=>q[0]===x);
const j={me:{c:"SQ9TN",la:50.3,lo:19},bad:2,st:[{c:"DL1AA",la:51,lo:10,d:"DL"},{c:"DL2BB",la:51.5,lo:10.5,d:"DL"},{c:"ZL1CC",la:-37,lo:175,d:"ZL"},{c:"SP9X/MM",la:10,lo:-30}],
  q:[[2,"20m","CW","CW",t(2026,6)],[0,"40m","DIGI","FT8",t(2025)],[1,"40m","PHONE","SSB",t(2026,12)],[0,"11m","PHONE","FM",t(2027)-86400],[3,"13cm","","XYZ",t(2024)]]};
const d=L.lgParse(j),all=new Set(),o={mode:"all",per:"all"};
assert.deepStrictEqual(d.rows.map(r=>r.s.c),["SP9X/MM","DL1AA","ZL1CC","DL2BB","DL1AA"],"od najstarszej");
assert.strictEqual(L.LG_BANDS[d.rows[0].b][0],"?","nieznane pasmo nie ginie");assert.ok(b("11m")>b("12m")&&b("11m")<b("10m"));
let v=L.lgView(d.rows,o,all,now);assert.strictEqual(v.rows.length,5);assert.strictEqual(v.dxcc,2,"statek nie jest krajem");assert.strictEqual(v.far.c,"ZL1CC");
assert.deepStrictEqual(v.st.map(s=>[s.p.c,s.n]),[["DL1AA",2],["ZL1CC",1],["SP9X/MM",1],["DL2BB",1]],"najpierw po jednej stacji z okolicy");
v=L.lgView(d.rows,o,new Set([b("40m"),b("20m")]),now);assert.strictEqual(v.rows.length,3,"kilka pasm naraz");assert.strictEqual(v.n[b("11m")],1,"słupki liczą też niewybrane pasma");
assert.strictEqual(L.lgView(d.rows,{mode:"2",per:"all"},all,now).rows.length,1);assert.strictEqual(L.lgView(d.rows,{mode:"all",per:"y2026"},all,now).rows.length,2);assert.strictEqual(L.lgView(d.rows,{mode:"all",per:"d40"},all,now).rows.length,2);
assert.strictEqual(L.lgView([],o,all,now).far,null);
// zakres od – do w UTC, z końcem włącznie; zła data nie przechodzi
{const T=(...a)=>Date.UTC(...a)/1000,q=(from,to)=>L.lgView(d.rows,{mode:"all",per:"r",from,to},all,now).rows.length;assert.strictEqual(L.lgTime("2026-12-30 18:30"),T(2026,11,30,18,30));assert.strictEqual(L.lgTime("2026-12-30 1830",true),T(2026,11,30,18,30)+59);
  assert.strictEqual(L.lgTime("2026-12-30"),T(2026,11,30));assert.strictEqual(L.lgTime("2026-12-30",true),T(2026,11,31)-1);for(const s of ["","2026-02-30","2026-12-30 25:00","30.12.2026","2026-12-30 12:77"])assert.strictEqual(L.lgTime(s),null,s);
  assert.strictEqual(q("2025-01-05","2026-06-05"),2);assert.strictEqual(q("2025-01-05 00:01","2026-06-05 00:00"),1);assert.strictEqual(q("",""),5)}
// bez lokatora: bez domu, bez błędu
assert.strictEqual(L.lgParse({...j,me:undefined}).me,null);
// plan: każda łączność pokazana raz i po kolei, film nie dłuższy niż wybrany, krótki log krótszy
for(const [n,dur] of [[1,30],[5,30],[13676,30],[13676,15],[400,120],[1,0],[50,0],[469,0],[2000,0],[13676,0]]){const r=Array.from({length:n},(_,i)=>({...d.rows[i%5],t:i})),p=L.lgPlan(r,dur);
  assert.ok(p.total<=(dur||240)+1e-9&&p.total>L.LG_END,`długość ${n} ${dur}: ${p.total}`);assert.strictEqual(p.steps[0].a,0);assert.strictEqual(p.steps.at(-1).b,n);p.steps.forEach((s,i)=>{assert.ok(s.b>s.a&&s.f>=s.a&&s.f<s.b);if(i)assert.strictEqual(s.a,p.steps[i-1].b)});
  let last=0;for(let x=0;x<p.play;x+=.01){const q=L.lgAt(p,x);assert.ok(q.n>=last&&q.n<=n,"liczba łączności tylko rośnie");last=q.n;assert.ok(!q.n||p.np[q.n-1]<=p.pts.length)}assert.strictEqual(last,n,"na końcu są wszystkie");
  assert.strictEqual(p.pts.length,Math.min(n,4)+0,"każda stacja raz")}
{const len=n=>L.lgPlan(Array.from({length:n},(_,i)=>({...d.rows[0],t:i})),0);assert.strictEqual(len(50).steps.length,50,"50 łączności: każda osobno");for(const n of [1,2,50,13676]){const p=len(n);assert.deepStrictEqual(p.steps[0],{a:0,b:1,f:0},"pierwsza łączność sama");assert.ok(Math.abs(p.one-L.LG_FIRST)<1e-9&&p.one>p.sl*1.5||n===1,"i dłużej niż inne");assert.strictEqual(L.lgAt(p,p.one-.01).n,1)}assert.ok(len(50).total>55&&len(50).total<70);assert.ok(len(2000).total>140&&len(2000).total<160&&len(13676).total>200&&len(13676).total<220&&len(2000).sl>=2.2);assert.ok(len(3).total<18)}
{const p=L.lgPlan(d.rows,30);assert.deepStrictEqual(p.nd,[0,1,2,2,2]);for(let k=0;k<5;k++)assert.ok(L.lgAt(p,L.lgBorn(p,k,k)+.001).n===k+1&&L.lgAt(p,L.lgBorn(p,k,k)-.01).n===k,"znak nie wyprzedza licznika")}
{const m=L.lgMid([1,0,0],gV(0,90),.5);assert.ok(Math.abs(m[0])<.01&&Math.abs(m[1]-45)<.01,"kamera między domem a stacją")}
// światło: w chwili pojawienia się znaku Słońce stoi tam, gdzie stało w czasie łączności; po drodze krótszą stroną
{const a=t(2026,6)+3600*3,z=t(2026,12)+3600*20,s=gSun(z*1000),e=L.lgSun(a,z,1);assert.ok(Math.abs(e[0]-s.la)<1e-6&&Math.abs(gMod(e[1]-s.lo+180,360)-180)<1e-6);assert.ok(Math.abs(L.lgSun(a,z,.5)[1]-gSun(a*1000).lo)<=90.001)}
assert.ok(g0.includes("ease(x.u/lgFrac(p.steps[x.k],p.steps[x.k].f))")&&g0.includes("seen?f:"),"Słońce i zegar z tej samej łączności, co podpis");
// plik MP4: pudełka złożone do końca, klatki zaczynają się tam, gdzie mówi stco
{const size=[900,40,50,800],h=Buffer.from(require("../web/vidfile.js").mp4Head({w:1920,h:1080,fps:30,type:"avc1",desc:[1,2,3],key:[1,0,0,1],size}));let i=0;const top=[];while(i<h.length){top.push(h.toString("latin1",i+4,i+8));const n=h.readUInt32BE(i);if(top.at(-1)==="mdat"){assert.strictEqual(n,8+1790);break}i+=n}
  assert.deepStrictEqual(top,["ftyp","moov","mdat"]);assert.strictEqual(i+8,h.length);assert.strictEqual(h.readUInt32BE(h.indexOf("stco")+12),h.length,"początek klatek")}
// mały film: koder, który stale daje więcej, niż się go prosi, i tak kończy poniżej 25 MB; zwykły ma stałe 10 Mb/s
{const {vidSmall:z}=require("../web/vidfile.js");assert.deepStrictEqual([z(1920,60),z(1080,60),z(1920,240)%2,z(1920,240)<1120],[1280,720,0,true])}
{const {vidRate}=require("../web/vidfile.js");assert.strictEqual(vidRate(Infinity,5e8,10,60),1e7);for(const over of [.8,1,1.25,1.8])for(const sec of [15,100,240]){const fps=30,n=sec*fps;let used=0,r=vidRate(24e6,0,n,fps),got=0;
  for(let i=0;i<n;i+=60){if(i)r=vidRate(24e6,used,n-i,fps,r,got);got=r*over*(i>n*.9?1.3:1);used+=got/8*Math.min(60,n-i)/fps}assert.ok(used<25e6,`${over} ${sec}: ${used}`);if(sec>30)assert.ok(used>20e6,`miejsce wykorzystane ${over} ${sec}: ${used}`)}}
// okna
const R=f=>fs.readFileSync(path.join(__dirname,"..","web",f),"utf8"),g=R("globelog.js"),w=R("globewin.js");
assert.ok(g.includes('"sTRXdr powered SQ9TN"')&&g.includes('" UTC"'),"podpis i czas UTC na filmie");
assert.ok(!/localStorage\.setItem/.test(g+R("globe-view.js"))&&!/cmd:|gtune/.test(g),"okno logu nie zapisuje ustawień samo i nie steruje radiem");
assert.ok(w.includes('opt:"globeLog"')&&w.includes('at:"glLogAt"')&&w.includes('win:"glWin",at:"glAt",opt:"globe"'),"obie kule pamiętają się osobno, Kula DX pod starymi nazwami");
console.log("globelog OK");
