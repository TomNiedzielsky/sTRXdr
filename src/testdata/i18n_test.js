// SPDX-License-Identifier: GPL-3.0-only
// 1.1.0: statyczny test tłumaczeń PL/ENG (bez przeglądarki). Pełny test DOM w przeglądarce: narzedzia/i18n-audit.mjs.
// Sprawdza: (1) słowniki PL i ENG mają te same klucze, w ENG nie ma polskich liter; (2) każdy klucz data-i/data-ph/data-ti/data-tk
// z index.html istnieje w obu językach; (3) w HTML nie ma polskiego tekstu, placeholdera ani opisu bez klucza tłumaczenia;
// (4) w JS nie ma polskich napisów poza słownikami i gałęziami P.lang==="pl"/pl?; (5) to samo dla telefonu (m/).
const fs=require("fs"),path=require("path"),vm=require("vm");
const W=path.join(__dirname,"..","web");let bad=0;const fail=m=>{bad++;console.log("FAIL "+m)};
const PLCH=/[ąćęłńóśźżĄĆĘŁŃÓŚŹŻ]/;
// --- wycięcie bloków słownikowych z JS (licznik nawiasów, z pominięciem napisów)
function block(src,start){let i=src.indexOf("{",start),d=0,q=null;for(;i<src.length;i++){const c=src[i];
  if(q){if(c==="\\"){i++;continue}if(c===q)q=null;continue}if(c==='"'||c==="'"||c==="`"){q=c;continue}
  if(c==="{")d++;else if(c==="}"){d--;if(!d)return [src.indexOf("{",start),i+1]}}throw new Error("blok")}
// Klucze, które późniejszy plik celowo nadpisuje w tym samym miejscu ekranu. Nowych nie dopisywać: nowy tekst = nowa nazwa.
const OVR=["title","catHint","axisOff","tDiag","copied","tModes","anfD","peakcol","level","saved","reset"],from={};
const T={pl:{},en:{}},ranges={},EN2={TIPS:{},TT:{}};
function dicts(file){const s=fs.readFileSync(path.join(W,file),"utf8");ranges[file]=[];
  const re=/const T=\{|Object\.assign\(T\.(pl|en),\{|const TIPS=\{|const TT=\{/g;let m;
  while((m=re.exec(s))){const [a,b]=block(s,m.index);ranges[file].push([a,b]);const obj=vm.runInNewContext("("+s.slice(a,b)+")");
    // (8) ten sam klucz w dwóch plikach z innym tekstem = tekst z jednego miejsca wchodzi w drugie (3.5.1: „Spot” nadpisał dźwięk przestrzenny)
    for(const [l,o] of m[1]?[[m[1],obj]]:m[0]==="const T={"?[["pl",obj.pl],["en",obj.en]]:[])for(const k in o){const id=l+"."+k;
      if(from[id]&&from[id]!==file&&!OVR.includes(k)&&JSON.stringify(T[l][k])!==JSON.stringify(o[k]))fail(`${id}: ten sam klucz w ${from[id]} i ${file}`);from[id]=file}
    if(m[1])Object.assign(T[m[1]],obj);else if(m[0]==="const T={"){Object.assign(T.pl,obj.pl);Object.assign(T.en,obj.en)}
    else if(m[0]==="const TIPS={"){checkPair("TIPS",obj);Object.assign(EN2.TIPS,obj.en)}else{checkPair("telefon TT",obj);Object.assign(EN2.TT,obj.en)}re.lastIndex=b}
  return s}
function checkPair(nm,o){for(const k in o.pl)if(!(k in o.en))fail(`${nm}: brak ENG dla ${k}`);for(const k in o.en)if(!(k in o.pl))fail(`${nm}: brak PL dla ${k}`);
  for(const k in o.en)if(typeof o.en[k]==="string"&&PLCH.test(o.en[k]))fail(`${nm}: polskie litery w ENG ${k}: ${o.en[k]}`)}
const files=["app.js","panel.js","v1.js","sstv.js","psk.js","audio.js","cwqso.js","cwtip.js","cwspot.js","pskclean.js","radio.js","accui.js","v210.js","look.js","spechide.js","wfsmooth.js","logmid.js","cwmac.js","storm.js","qslcard.js","smeter.js","smglass.js","smxmas.js","prob.js","tlumacz.js","stats.js","autostart.js","cfgcopy.js","spotsend.js","logmail.js","diglevel.js","keymap.js","ftbig.js","globe-view.js","globe.js","globelog.js","globewin.js","bandprop.js", "cpusave.js","uiperf.js","winlink.js","rtty.js","meteo.js","update.js","updfix.js","spec3d.js","spec3dui.js","blackbox.js","bbplayer.js","smwin.js","zestawy.js","catsrv.js","vfosize.js","afgain.js","hold.js","spec3dvp.js","spec3dsets.js","rigprof.js","rfsql.js","pskr.js","ft4tab.js","watch.js","watchwin.js","huntwin.js","lognew.js","logsend.js","wxauto.js","tools.js","thanks.js","rotor.js","rotdial.js","cb11.js"],src={};
for(const f of files)src[f]=dicts(f);src["m/m.js"]=dicts("m/m.js");src["sdrwiz.js"]=dicts("sdrwiz.js"); // sdrwiz: tylko słownik (teksty kreatora w gałęziach p?…:…)
checkPair("T",T);
// --- (2)(3) HTML
function html(file,keyAttrs,dict){const h=fs.readFileSync(path.join(W,file),"utf8");
  for(const [attr,ka] of keyAttrs)for(const m of h.matchAll(new RegExp(ka+'="([^"]+)"',"g"))){const k=m[1];if(/^\d+$/.test(k))continue;
    if(typeof dict.pl[k]!=="string")fail(`${file}: ${ka}="${k}" brak w PL`);if(typeof dict.en[k]!=="string")fail(`${file}: ${ka}="${k}" brak w ENG`)}
  // polski tekst w elemencie bez data-i (data-t na telefonie)
  const body=h.replace(/<script[\s\S]*?<\/script>|<style[\s\S]*?<\/style>|<!--[\s\S]*?-->/g,"");
  for(const m of body.matchAll(/<([a-z0-9]+)([^>]*)>([^<]+)</gi)){const [,tag,attrs,txt]=m;
    if(PLCH.test(txt)&&!new RegExp(keyAttrs[0][1]+'=').test(attrs))fail(`${file}: tekst bez klucza: <${tag}${attrs.slice(0,60)}> „${txt.trim().slice(0,60)}”`)}
  for(const m of body.matchAll(/<[a-z]+[^>]*\s(placeholder|title)="([^"]*[A-Za-zĄ-ż][^"]*)"[^>]*>/gi)){const tagS=m[0],a=m[1];
    const need=a==="placeholder"?keyAttrs.find(x=>x[0]==="ph"):keyAttrs.find(x=>x[0]==="ti");if(!need)continue;
    if(!new RegExp(need[1]+'=').test(tagS)&&/[a-ząćęłńóśźż]{3}/i.test(m[2])&&!/^[A-Z0-9 .:#\/-]+$/.test(m[2]))fail(`${file}: ${a} bez klucza: ${tagS.slice(0,90)}`)}}
html("index.html",[["i","data-i"],["ph","data-ph"],["ti","data-ti"],["tk","data-tk"]],T);
const TT=vm.runInNewContext("("+src["m/m.js"].slice(...block(src["m/m.js"],src["m/m.js"].indexOf("const TT=")))+")");
html("m/index.html",[["i","data-t"],["ph","data-tp"]],TT);
// --- (4) polskie napisy w JS poza słownikami: dozwolone tylko w gałęzi językowej (… "pl" ? "…" : "…") lub komentarzu
for(const f of [...files,"m/m.js"]){const s=src[f],R=ranges[f];const inDict=i=>R.some(([a,b])=>i>=a&&i<b);
  const re=/"((?:[^"\\\n]|\\.)*)"|`((?:[^`\\]|\\.)*)`/g;let m;
  while((m=re.exec(s))){const v0=m[1]!=null?m[1]:m[2],v=v0.replace(/"pl"\s*\?\s*"[^"]*"/g,"");if(!PLCH.test(v)||inDict(m.index))continue;
    const ls=s.lastIndexOf("\n",m.index)+1,line=s.slice(ls,s.indexOf("\n",m.index));const col=m.index-ls;
    if(/\bne:"/.test(line))continue; // para nazw PL/ENG (np. palety)
    if(/^\s*\/\//.test(line)||line.slice(0,col).includes("//"))continue; // komentarz
    const before=s.slice(Math.max(0,m.index-260),m.index);
    if(/(P|S)\.lang\s*===?\s*"pl"\s*\?[^;]*$|\bpl\s*\?[^;]*$|lang\s*===?\s*"pl"\s*\?[^;]*$/.test(before))continue;
    if(/^[ĄĆĘŁŃÓŚŹŻąćęłńóśźż]+$/.test(v))continue; // zestaw znaków (np. filtr)
    fail(`${f}:${s.slice(0,m.index).split("\n").length}: polski napis poza słownikiem: "${v.slice(0,70)}"`)}}
// --- (6) kody komunikatów z serwera (toast("kod", …) w *.go) muszą mieć tekst PL i ENG
for(const f of fs.readdirSync(path.join(__dirname,".."))){if(!f.endsWith(".go")||f.endsWith("_test.go"))continue;
  for(const m of fs.readFileSync(path.join(__dirname,"..",f),"utf8").matchAll(/toast\("([a-zA-Z0-9_]+)"/g)){const k=m[1];
    if(typeof T.pl[k]!=="string")fail(`${f}: komunikat ${k} bez tekstu PL`);if(typeof T.en[k]!=="string")fail(`${f}: komunikat ${k} bez tekstu ENG`)}}
// --- (7) 2.2.2: 7 dodatkowych języków (i18n.js, m/i18n.js) – dokładnie te same klucze co ENG (także zagnieżdżone), bez pustych wartości
const NEW=["de","ar","ru","it","fr","es","pt"],ctx={window:{}};
vm.runInNewContext(fs.readFileSync(path.join(W,"i18n.js"),"utf8")+fs.readFileSync(path.join(W,"m/i18n.js"),"utf8"),ctx);
const flat=(o,p="",a={})=>{for(const [k,v] of Object.entries(o)){if(v&&typeof v==="object")flat(v,p+k+".",a);else a[p+k]=v}return a};
for(const [nm,en,X] of [["T",T.en,ctx.window.TX],["TIPS",EN2.TIPS,ctx.window.TIPSX],["telefon TT",EN2.TT,ctx.window.MTT]]){const fe=flat(en);
  for(const l of NEW){if(!X||!X[l]){fail(nm+": brak języka "+l);continue}const fl=flat(X[l]);
    for(const k in fe)if(!(k in fl))fail(nm+"."+l+": brak klucza "+k);for(const k in fl){if(!(k in fe))fail(nm+"."+l+": zbędny klucz "+k);
      else if(typeof fl[k]!==typeof fe[k]||(typeof fl[k]==="string"&&!fl[k].trim()))fail(nm+"."+l+": pusta/zła wartość "+k)}}}
for(const [f,re] of [["app.js",/const LANGS=(\[.*)/],["m/m.js",/const MLANGS=(\[.*)/]]){const m=src[f].match(re);
  for(const l of ["pl","en",...NEW])if(!m||!new RegExp('"'+l+'"').test(m[1]))fail(f+": brak języka "+l+" na liście")}
if(bad){console.log(bad+" błędów");process.exit(1)}console.log("i18n OK: "+Object.keys(T.pl).length+" kluczy × 9 języków");
