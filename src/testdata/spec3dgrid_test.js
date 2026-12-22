// 3.3.0: siatka głębi 3D – linie w głąb zbiegają się w punkcie zbiegu wstęg, stoją na częstotliwościach wykresu, bez zdwojonych linii
const {s3Proj}=require("../web/spec3d.js"),{s3GridSegs,s3GridTri}=require("../web/spec3dgrid.js");let fails=0;const ok=(c,m)=>{if(!c){fails++;console.log("FAIL",m)}};
const base={proj:s3Proj,padL:36,pw:1540,ph:440,cx:790,cy:0,kmax:.12,A:1,xs:[100,400,790,1200],row:26,nz:3,a:.6,v:.19,min:44};
for(const c of [{},{cy:-44,kmax:.425},{cx:300,cy:170},{kmax:.3,A:.7},{cy:440}]){const o={...base,...c},S=s3GridSegs(o),n=JSON.stringify(c),deep=S.filter(s=>s[2]!==s[6]);
  ok(deep.length===o.xs.length*((o.cy<o.ph?1:0)+(o.cy>0?1:0)),"linie w głąb: podłoga i sufit "+n);
  for(const s of deep){const cr=(s[4]-s[0])*(o.cy-s[1])-(s[5]-s[1])*(o.cx-s[0]);ok(Math.abs(cr)<1e-3,"linia celuje w punkt zbiegu "+n);
    ok(Math.abs(s[5]-(s[5]>o.cy?o.ph:0))<1e-6,"podłoga/sufit kończy się na krawędzi okna "+n);
    ok(o.xs.some(x=>Math.abs(s3Proj(x,0,0,o.cx,o.cy,o.A)[0]-s[0])<1e-6),"początek na linii częstotliwości "+n);ok(s[7]>s[3],"bliżej = wyraźniej")}
  const back=S.filter(s=>s[2]===0&&s[6]===0&&Math.abs(s[1]-s[5])<1e-9).map(s=>s[1]).sort((a,b)=>a-b);
  for(let i=1;i<back.length;i++)ok(back[i]-back[i-1]>12,"poprzeczki się nie zlewają "+n+" "+back[i-1]+" "+back[i])}
ok(!s3GridSegs({...base,kmax:0}).some(s=>s[2]||s[6]),"głębia 0: sama ściana");
ok(s3GridTri(s3GridSegs(base),1.2).length===s3GridSegs(base).length*30,"6 wierzchołków na odcinek");
{const fs=require("fs"),src=fs.readFileSync(__dirname+"/../web/spec3d.js","utf8"),h=fs.readFileSync(__dirname+"/../web/index.html","utf8");
  ok(h.indexOf('src="spec3dgrid.js"')>0&&h.indexOf('src="spec3dgrid.js"')<h.indexOf('src="spec3d.js"'),"wczytana przed spec3d.js");
  ok(src.indexOf("gridGL(s3GridSegs")>src.indexOf("gl.drawArrays(gl.POINTS"),"siatka po wstęgach – te bliższe ją zasłaniają")}
console.log(fails?fails+" błędów":"OK");process.exit(fails?1:0);
