// SPDX-License-Identifier: GPL-3.0-only
// Kula LOG: obliczenia bez okna – odczyt /api/globe/log, wybór łączności (okres, emisja, pasma), kolejność stacji i plan odtwarzania historii.
// Test: testdata/globelog_test.js.
"use strict";
// pasma jak w Kuli DX i te, które bywają tylko w logu; ostatnie = wszystkie inne
const LG_BANDS=[...G_BANDS,["11m","#9fb4c4",27,1],["70cm","#b6f0e4",430,1]].sort((a,b)=>a[2]-b[2]).concat([["?","#aab4bc",1e9,1]]);

// → {me: mój dom albo null, rows: [{s: stacja, b, m, md, t}] od najstarszej, bad: łączności bez miejsca}
function lgParse(j){const bi={};LG_BANDS.forEach((b,i)=>bi[b[0]]=i);const pt=s=>({c:s.c,la:s.la,lo:s.lo,k:s.k||"",n:s.n||"",x:!!s.x,dx:s.d||"",v:gV(s.la,s.lo),ph:gHash(s.c)}),
  me=j.me?{...pt(j.me),me:true}:null,st=(j.st||[]).map(pt);for(const s of st)s.d=me?gKm(me.v,s.v):0;
  return {me,bad:j.bad||0,rows:(j.q||[]).map(([i,b,m,md,t])=>({s:st[i],b:bi[b]??LG_BANDS.length-1,m:G_MODES.indexOf(m),md,t})).sort((a,b)=>a.t-b.t)}}

// o: {mode:"all"|"0".."2", per:"all"|"d30" (ostatnie dni)|"y2026" (rok UTC)|"r" (od from do to, napisy jak w lgTime)}, on: wybrane pasma (puste = wszystkie), now: s.
// n = liczba łączności na pasmach (bez wyboru pasm); st = stacje [{p,n,r: ostatnia łączność}], najpierw po jednej z każdej okolicy (10°), żeby łuki i znaki objęły cały świat
// data i godzina UTC wpisana ręcznie: „2026-12-30”, „2026-12-30 18:30”, „2026-12-30 1830” → s albo null, gdy zła; bez godziny: początek dnia, a dla końca zakresu (end) cały dzień
function lgTime(s,end){const m=/^\s*(\d{4})-(\d\d?)-(\d\d?)(?:[ T]+(\d\d?):?(\d\d))?\s*$/.exec(s||"");if(!m)return null;const [y,o,d,h,i]=m.slice(1).map(x=>x===undefined?null:+x),t=new Date(Date.UTC(y,o-1,d,h??(end?23:0),i??(end?59:0)));
  return t.getUTCMonth()!==o-1||t.getUTCDate()!==d||h>23||i>59?null:t/1000+(end?59:0)}
function lgView(rows,o,on,now){const from=o.per[0]==="d"?now-o.per.slice(1)*86400:o.per==="r"?lgTime(o.from)??-1e12:-1e12,to=o.per==="r"?lgTime(o.to,true)??1e12:1e12,y=o.per[0]==="y"?+o.per.slice(1):0,n=LG_BANDS.map(()=>0),l=[],m=new Map(),dx=new Set();let far=null;
  for(const r of rows){if(r.t<from||r.t>to||y&&new Date(r.t*1000).getUTCFullYear()!==y||o.mode!=="all"&&r.m!==+o.mode)continue;n[r.b]++;if(on.size&&!on.has(r.b))continue;
    l.push(r);const s=m.get(r.s);if(s){s.n++;s.r=r}else m.set(r.s,{p:r.s,n:1,r});if(r.s.dx)dx.add(r.s.dx);if(!far||r.s.d>far.d)far=r.s}
  const cell={},st=[...m.values()].sort((a,b)=>b.r.t-a.r.t);for(const s of st){const k=Math.round(s.p.la/10)+","+Math.round(s.p.lo/10);s.o=cell[k]=(cell[k]||0)+1}
  return {n,rows:l,st:st.sort((a,b)=>a.o-b.o||b.r.t-a.r.t),dxcc:dx.size,far}}

// plan odtwarzania: łączności po kolei w krokach; w każdym kamera jedzie do jednej stacji: nowy kraj, a gdy go brak, najdalsza. Krótki log = każda łączność osobno.
// dur: s, 0 = dobierz do liczby łączności (Tomek: 50 ma się ładnie rozłożyć, 2000 nie może trwać pół godziny): 50 → ok. 1 min, 500 → ok. 1 min 45 s, 2000 → 2,5 min, 13 600 → 3,5 min, najwyżej 4 min
const LG_STEP=2.2,LG_ONE=1.15,LG_END=7,LG_FIRST=5; // s: krok z grupą łączności, krok z jedną łącznością najkrócej, widok całości na końcu, pierwsza łączność z logu (symbolicznie dłużej, Tomek)
const lgDur=n=>n<=20?LG_END+LG_FIRST+(n-1)*2.2:Math.min(240,54+16*Math.log(n/20)+16*Math.log(Math.max(1,n/500)));
function lgPlan(rows,dur){const N=rows.length-1,all=(dur||lgDur(N+1))-LG_END,one=Math.min(LG_FIRST,N&&dur?all*.3:all),T=all-one,K=!N?0:T/N>=LG_ONE?N:Math.max(1,Math.floor(T/LG_STEP)),sl=K?Math.min(3,T/K):one,steps=[{a:0,b:1,f:0}],was=new Set([rows[0].s.dx]),seen=new Set(),dx=new Set(),pts=[],nd=[],np=[];
  for(let k=0;k<K;k++){const a=1+Math.floor(k*N/K),b=1+Math.floor((k+1)*N/K);let f=a,top=-1;for(let i=a;i<b;i++){const q=rows[i].s,v=q.d+(q.dx&&!was.has(q.dx)?1e5:0);was.add(q.dx);if(v>top){top=v;f=i}}steps.push({a,b,f})}
  for(const r of rows){if(!seen.has(r.s)){seen.add(r.s);pts.push(r)}if(r.s.dx)dx.add(r.s.dx);nd.push(dx.size);np.push(pts.length)} // ile krajów i stacji było po każdej łączności
  return {one,sl,steps,pts,nd,np,play:one+K*sl,total:one+K*sl+LG_END}}
// kiedy w kroku k pojawia się łączność i (część kroku: najpierw rusza kamera i Słońce) i ile łączności widać w chwili t
const lgFrac=(s,i)=>.2+.4*(i-s.a+.5)/(s.b-s.a),lgBorn=(p,k,i)=>k?p.one+(k-1+lgFrac(p.steps[k],i))*p.sl:lgFrac(p.steps[0],i)*p.one;
function lgAt(p,t){const z=t<p.one?t/p.one:1+(t-p.one)/p.sl,k=Math.min(p.steps.length-1,Math.floor(z)),s=p.steps[k],u=z-k;return {k,u,n:s.a+gClamp(Math.floor((u-.2)/.4*(s.b-s.a)+.5),0,s.b-s.a)}}
// oświetlenie Ziemi: [szer., dł.] punktu pod Słońcem w drodze od chwili t0 do t1 (s), x 0–1, krótszą stroną; x=1 to prawdziwe Słońce z chwili t1
function lgSun(t0,t1,x){const a=gSun(t0*1000),b=gSun(t1*1000);return [a.la+(b.la-a.la)*x,a.lo+(gMod(b.lo-a.lo+180,360)-180)*x]}
// punkt na łuku między moim domem a stacją (x: 0 dom, 1 stacja) – tam patrzy kamera
function lgMid(a,b,x){const v=gNorm(a.map((q,i)=>q*(1-x)+b[i]*x+1e-6));return [Math.asin(v[1])/GR,Math.atan2(-v[2],v[0])/GR]}
if(typeof module!=="undefined")module.exports={LG_BANDS,lgParse,lgView,lgTime,lgPlan,lgDur,lgAt,lgBorn,lgFrac,lgSun,lgMid,LG_END,LG_FIRST};
