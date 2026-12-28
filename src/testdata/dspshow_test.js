// SPDX-License-Identifier: GPL-3.0-only
// AUDIO w dwóch oknach (zgłoszenie Tomka 26.12.2026): po zmianie w jednym drugie ma pokazać to samo. node testdata/dspshow_test.js
"use strict";
const assert=require("assert"),fs=require("fs"),path=require("path"),{dspShow}=require("../web/dspshow.js");
const el=(type,ds,act)=>({type,dataset:ds,checked:false,value:"0",matches:()=>!!act});
const btn=v=>{const b={dataset:{v},on:false};b.classList={toggle:(_,x)=>{b.on=x}};return b};
const rnn=el("checkbox",{k:"rnn"}),nb=el("checkbox",{k:"nb"}),mix=el("range",{k:"rnnMix"}),held=el("range",{k:"lo"},true),obcy=el("range",{k:"s3H"}),eq=el("range",{eq:"1"}),vol=el("range",{}),dvol=el("range",{});
nb.checked=true;held.value=333;const b1=btn("1"),b2=btn("2"),seg={dataset:{seg:"rnnPasses"},querySelectorAll:()=>[b1,b2]};
const doc={querySelectorAll:q=>q==="[data-k]"?[rnn,nb,mix,held,obcy]:q==="[data-seg]"?[seg]:[eq],getElementById:id=>({aVol:vol,dVol:dvol})[id]};
dspShow(doc,{aVol:70,dsp:{rnn:true,nb:false,rnnMix:55,lo:200,rnnPasses:2,eqG:[0,6]}});
assert.ok(rnn.checked===true&&nb.checked===false,"ptaszki");
assert.ok(mix.value===55&&eq.value===6&&vol.value===70&&dvol.value===70,"suwaki, korektor, głośność");
assert.ok(b2.on&&!b1.on,"przyciski");
assert.strictEqual(held.value,333,"suwak trzymany myszą zostaje");assert.strictEqual(obcy.value,"0","cudzy suwak (3D) zostaje");
const R=f=>fs.readFileSync(path.join(__dirname,"../web",f),"utf8"),st=R("modwin.js").match(/addEventListener\("storage"[\s\S]*?\n.*?\n.*?\n.*?\}\);/)[0];
assert.ok(/dspShow\(document,P\)/.test(st),"zmiana w drugim oknie odświeża AUDIO");
assert.ok(!/save\(/.test(st),"bez zapisu – inaczej okna odbijałyby zmiany w kółko");
assert.ok(/dspShow\(document, P\)/.test(R("zestawy.js"))&&R("index.html").indexOf("dspshow.js")<R("index.html").indexOf("modwin.js"),"jeden kod dla obu miejsc");
console.log("dspshow OK");
