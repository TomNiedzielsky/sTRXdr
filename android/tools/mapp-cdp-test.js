
const { spawn } = require("child_process");
const fs = require("fs");
const port = 9333;
const ch = spawn("google-chrome", ["--headless=new", "--remote-debugging-port=" + port, "--no-sandbox", "--user-data-dir=/tmp/strx-cdp", "--window-size=412,915", "about:blank"], { stdio: "ignore" });
const sleep = ms => new Promise(r => setTimeout(r, ms));
(async () => {
  let t; for (let i = 0; i < 50; i++) { try { const l = await (await fetch("http://127.0.0.1:" + port + "/json")).json(); t = l.find(x => x.type === "page"); if (t) break; } catch (e) {} await sleep(200); }
  const ws = new WebSocket(t.webSocketDebuggerUrl); await new Promise(r => ws.onopen = r);
  let id = 0; const pend = {};
  ws.onmessage = e => { const m = JSON.parse(e.data); if (m.id && pend[m.id]) { pend[m.id](m); delete pend[m.id]; } };
  const cmd = (method, params = {}) => new Promise(r => { const i = ++id; pend[i] = r; ws.send(JSON.stringify({ id: i, method, params })); });
  const ev = async x => (await cmd("Runtime.evaluate", { expression: x, returnByValue: true, awaitPromise: true })).result.result.value;
  await cmd("Emulation.setDeviceMetricsOverride", { width: 412, height: 915, deviceScaleFactor: 2, mobile: true });
  await cmd("Page.enable");
  await cmd("Page.addScriptToEvaluateOnNewDocument", { source: "window.__calls=[];const L=(n,v)=>{__calls.push(n+(v===undefined?'':':'+v));};window.STRXApp={version:()=>'2.3.0-test1',clientId:()=>'cX',isAudio:()=>false,audio:v=>L('audio',v),getVol:()=>250,vol:v=>L('vol',v),getU8:()=>true,codec:v=>L('codec',v),ptt:v=>{L('ptt',v);return true},getStep:()=>500,step:v=>L('step',v),steps:()=>'[10,50,100,500,1000,5000,10000,100000]',getKeepOn:()=>false,keepOn:v=>L('keepOn',v),getPttVol:()=>true,pttVol:v=>L('pttVol',v),lang:v=>L('lang',v),theme:v=>L('theme',v),disconnect:()=>L('disc'),profiles:()=>L('prof'),micPerm:()=>L('mic')};" });
  await cmd("Page.navigate", { url: "http://127.0.0.1:8712/m/?app=2.3.0-test1&lang=" + (process.argv[2]||"pl") + "&theme=" + (process.argv[3]||"dark") });
  await sleep(4000);
  const out = await ev(`(async()=>{const r={};r.app=document.documentElement.classList.contains("app");r.lang=S.lang;r.steps=[...document.querySelectorAll("#stepSeg button")].map(b=>b.textContent+(b.classList.contains("on")?"*":"")).join(",");
   r.kstep=$("kstep").textContent;r.vol=$("vol").value;r.errs=(window.__errs||[]).join("|");
   const rig0=rig;rig={connected:true,fa:14250000,md:"2"};cfg={tx:{enabled:true},remote:{allowTx:true}};status={audio:{host:true,hostTx:true}};
   r.txr=txReason();press();r.held=held;release("x");
   STRXAppEv({t:"step",d:"5000"});r.kstep2=$("kstep").textContent;
   $("stepSeg").querySelector('button[data-v="100"]').click();
   $("aBtn").click();r.aBtn=$("aBtn").textContent;
   r.pttVolL=$("pttVolL").textContent;r.disc=$("logoutL").textContent;r.prof=$("profB").textContent;r.ver=$("ver").textContent;
   __appVis(false);r.wsState=ws&&ws.readyState;await new Promise(z=>setTimeout(z,2200));r.wsAfter=ws&&ws.readyState;__appVis(true);await new Promise(z=>setTimeout(z,800));r.wsBack=ws&&ws.readyState;
   r.calls=__calls.join(" ");return r})()`);
  console.log(JSON.stringify(out, null, 1));
  $menu: { await ev("$('menu').classList.remove('on')"); }
  const shot = await cmd("Page.captureScreenshot", { format: "png" });
  fs.writeFileSync(process.argv[4] || "/tmp/strx-m.png", Buffer.from(shot.result.data, "base64"));
  await ev("$('menu').classList.add('on')"); await sleep(300);
  const shot2 = await cmd("Page.captureScreenshot", { format: "png" });
  fs.writeFileSync((process.argv[4] || "/tmp/strx-m.png").replace(".png", "-menu.png"), Buffer.from(shot2.result.data, "base64"));
  ch.kill(); process.exit(0);
})().catch(e => { console.error(e); ch.kill(); process.exit(1); });
