// Okno importu logu (web/v210.js): plik z samymi duplikatami nic nie dopisuje, ale wysyła łączności do uzupełnienia numerów
// krajów DXCC (dxccnum.go); jako „już na QRZ” oznacza je tylko przy zaznaczonym ptaszku. Uruchamianie: node testdata/lidxcc_test.js
const fs=require("fs"),path=require("path"),assert=require("assert");
const src=fs.readFileSync(path.join(__dirname,"../web/v210.js"),"utf8");
const a=src.indexOf('$("liGo").onclick'),b=src.indexOf("// ---------- okno mapy DX",a);assert(a>0&&b>a);
let toast="";
async function run(items,qrz){
  const calls=[],els={liGo:{},liQrz:{checked:qrz},liList:{querySelectorAll:()=>[]}};
  const fetch=async(url,o)=>{calls.push([url,JSON.parse(o.body).length]);return {ok:true,text:async()=>'{"added":1,"dxcc":3,"none":2}'}};
  new Function("$","liItems","liClose","fetch","showToast","lx","loadLog",src.slice(a,b))(id=>els[id],items,()=>{},fetch,m=>{toast=m},x=>x+"{n}",()=>{});
  await els.liGo.onclick();return calls}
(async()=>{
  const dup={dup:true,qso:{call:"3Y0J",dxcc:24}},nw={dup:false,qso:{call:"SP9AGB",dxcc:269}};
  assert.deepStrictEqual(await run([dup],false),[["/api/logimport/qrz?mark=0",1]]);
  assert.deepStrictEqual(await run([dup],true),[["/api/logimport/qrz",1]]);
  assert.deepStrictEqual(await run([dup,nw],false),[["/api/logimport/commit",1],["/api/logimport/qrz?mark=0",2]]);
  assert.ok(toast.startsWith("liDone")&&toast.includes(" 1.")&&toast.includes("liFill3")&&toast.includes("liNone2"),"komunikat mówi o numerach krajów: "+toast);
  await run([dup],false);assert.ok(toast.includes(" 0.")&&toast.includes("liFill3"),toast);
  console.log("OK lidxcc")})().catch(e=>{console.error(e);process.exit(1)});
