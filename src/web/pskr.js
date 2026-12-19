// SPDX-License-Identifier: GPL-3.0-only
// pskr.js (3.2.0, prośba Tomka): zakładka PSKR obok DX – „kto mnie słyszy”: raporty odbioru mojego znaku z PSK Reporter
// (FT8/FT4/PSK/RTTY, co 5 min) i z RBN (CW, skimmery na żywo). Serwer: pskr.go. Domyślnie wyłączone.
if(typeof T!=="undefined"){Object.assign(T.pl,{pkrOn:"Włącz",pkrOff:"Wyłącz",pkrHint:"Kto na świecie odbiera Twój sygnał: PSK Reporter (FT8, FT4, PSK, RTTY – odświeżane co 5 min) i RBN (CW – skimmery na żywo). Po włączeniu program wysyła do tych serwisów tylko Twój znak. Zawołaj CQ i patrz, gdzie Cię słychać.",
  pkrCur:"bieżące pasmo",pkrAll:"wszystkie",pkrRx:"Odbiorca",pkrBandL:"Pasmo",pkrCty:"Kraj",pkrNone:"Na razie brak raportów (ostatnie 60 min).",pkrSum:"{n} stacji · najdalej {c} ({k} km)",
  pkrNoCall:"Najpierw wpisz swój znak w ⚙ Ustawienia → Stacja.",pkrConn:"łączę…",pkrErr:"błąd:",pkrMapT:"Mapa stacji, które Cię słyszą (z lokatorem)",pkrTab:"PSK Reporter + RBN – kto słyszy Twój sygnał"});
Object.assign(T.en,{pkrOn:"Enable",pkrOff:"Disable",pkrHint:"Who around the world receives your signal: PSK Reporter (FT8, FT4, PSK, RTTY – refreshed every 5 min) and RBN (CW – live skimmers). When enabled, the program sends only your callsign to these services. Call CQ and see where you are heard.",
  pkrCur:"current band",pkrAll:"all",pkrRx:"Receiver",pkrBandL:"Band",pkrCty:"Country",pkrNone:"No reports yet (last 60 min).",pkrSum:"{n} stations · farthest {c} ({k} km)",
  pkrNoCall:"First enter your callsign in ⚙ Settings → Station.",pkrConn:"connecting…",pkrErr:"error:",pkrMapT:"Map of stations hearing you (with locator)",pkrTab:"PSK Reporter + RBN – who hears your signal"})}
// pkrView: wiersze do pokazania (filtr pasma) i podsumowanie
function pkrView(reps,band){const l=(reps||[]).filter(r=>!band||r.b===band);let far=null;for(const r of l)if(r.km&&(!far||r.km>far.km))far=r;return {rows:l,far}}
if(typeof module!=="undefined")module.exports={pkrView};
else window.addEventListener("DOMContentLoaded",()=>{
  if(typeof MODV!=="undefined"&&MODV&&MODV!=="pskr")return;
  let S={on:false,reps:[],st:{}};
  const band=()=>P.pkrBand==="all"?"":(typeof curBand==="function"?curBand():"");
  const stTxt=(nm,s)=>!s?"":`${nm}: `+(s.st==="ok"?`✓${s.n?" "+s.n:""}${s.at?" · "+fmtHM(s.at,{compact:true}):""}`:s.st==="connecting"?lx("pkrConn"):`<span class="bad">${lx("pkrErr")} ${esc(s.err||"")}</span>`);
  function draw(){const on=!!S.on,b=$("pkrOn");if(!b)return;b.classList.toggle("on",on);b.textContent=lx(on?"pkrOff":"pkrOn");
    segOn("pkrBand",P.pkrBand==="all"?"all":"cur");
    $("pkrSt").innerHTML=on?[stTxt("PSK Reporter",S.st.pskr),stTxt("RBN",S.st.rbn)].filter(Boolean).join(" &nbsp; "):"";
    $("pkrHintP").style.display=on&&S.reps.length?"none":"";
    const v=pkrView(S.reps,band());
    $("pkrSum").textContent=v.rows.length?lx("pkrSum").replace("{n}",v.rows.length).replace("{c}",v.far?v.far.rx:"—").replace("{k}",v.far?v.far.km:"—"):"";
    $("pkrList").innerHTML=!on?"":v.rows.length?v.rows.map(r=>`<div class="pkrrow ${r.src}"><span>${fmtHM(r.t,{compact:true})}</span><span class="c">${esc(r.rx)}</span><span>${r.snr>0?"+":""}${r.snr}</span><span>${r.km||""}</span><span>${esc(r.b)} ${esc(r.md)}</span><span class="cty">${esc(r.cty||"")}</span></div>`).join("")
      :`<div class="mini" style="padding:6px 8px">${lx(!S.call?"pkrNoCall":"pkrNone")}</div>`;
    $("pkrMapN").textContent=v.rows.filter(r=>r.grid).length?"("+v.rows.filter(r=>r.grid).length+")":""}
  const om=window.onMsg;window.onMsg=m=>{om&&om(m);if(m.type==="pskr"){S=m;S.reps=S.reps||[];S.st=S.st||{};draw()}};
  $("pkrOn").onclick=()=>send({cmd:"pskrCfg",pskr:{on:!S.on}});
  $("pkrBand").addEventListener("click",e=>{const x=e.target.closest("button");if(!x)return;P.pkrBand=x.dataset.v;save();draw()});
  $("pkrMap").onclick=()=>typeof dmShow==="function"&&dmShow(()=>pkrView(S.reps,band()).rows.filter(r=>r.grid).map(r=>({call:r.rx,grid:r.grid,snr:r.snr,f:r.f,t:r.t})));
  const ow=window.onWsOpen;window.onWsOpen=()=>{ow&&ow();send({cmd:"pskrGet"})};
  $("sideTabs").addEventListener("click",()=>setTimeout(()=>{if(P.side==="pskr"){send({cmd:"pskrGet"});draw()}},0));
  setInterval(()=>{if(S.on&&typeof paneVis==="function"&&paneVis("pskr"))draw()},30000); // zmiana pasma, starzenie wpisów
  draw()});
