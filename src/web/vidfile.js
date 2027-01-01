// SPDX-License-Identifier: GPL-3.0-only
// Zapis filmu MP4 klatka po klatce (Kula LOG): koder przeglądarki (WebCodecs) i własny, mały zapis pliku. Film jest równy niezależnie od
// szybkości komputera, bo nie nagrywa ekranu na żywo. H.264, a gdy przeglądarka go nie ma – VP9. Test: testdata/globelog_test.js.
"use strict";
// s: {w, h, fps, type:"avc1"|"vp09", desc: Uint8Array z kodera (avc1), key: [czy klatka kluczowa], size: [bajty klatek]} → początek pliku; klatki idą zaraz za nim
function mp4Head(s){const u32=(...a)=>a.flatMap(x=>[x>>>24&255,x>>>16&255,x>>>8&255,x&255]),u16=(...a)=>a.flatMap(x=>[x>>8&255,x&255]),str=x=>[...x].map(c=>c.charCodeAt(0)),z=n=>Array(n).fill(0),
  box=(t,...p)=>{const b=p.flat();return [...u32(b.length+8),...str(t),...b]},full=(t,v,f,...p)=>box(t,u32(v<<24|f),...p),n=s.size.length,mx=u32(65536,0,0,0,65536,0,0,0,0x40000000),
  conf=s.type==="avc1"?box("avcC",[...s.desc]):full("vpcC",1,0,[0,41,8<<4|1<<1,1,1,1],u16(0)),
  entry=box(s.type,z(6),u16(1),z(16),u16(s.w,s.h),u32(0x480000,0x480000,0),u16(1),z(32),u16(24,0xffff),conf),
  stbl=off=>box("stbl",full("stsd",0,0,u32(1),entry),full("stts",0,0,u32(1,n,1)),full("stss",0,0,u32(s.key.filter(Boolean).length,...s.key.flatMap((k,i)=>k?[i+1]:[]))),
    full("stsc",0,0,u32(1,1,n,1)),full("stsz",0,0,u32(0,n,...s.size)),full("stco",0,0,u32(1,off))),
  moov=off=>box("moov",full("mvhd",0,0,u32(0,0,s.fps,n,65536),u16(256),z(10),mx,z(24),u32(2)),
    box("trak",full("tkhd",0,3,u32(0,0,1,0,n),z(8),u16(0,0,0,0),mx,u32(s.w<<16,s.h<<16)),box("mdia",full("mdhd",0,0,u32(0,0,s.fps,n),u16(0x55c4,0)),full("hdlr",0,0,u32(0),str("vide"),z(12),str("sTRXdr\0")),
      box("minf",full("vmhd",0,1,z(8)),box("dinf",full("dref",0,0,u32(1),full("url ",0,1))),stbl(off))))),
  ftyp=box("ftyp",str("isom"),u32(512),str("isomiso2avc1mp41")),off=ftyp.length+moov(0).length+8;
  return new Uint8Array([...ftyp,...moov(off),...u32(s.size.reduce((a,b)=>a+b,0)+8),...str("mdat")])}

// vidRate: ile bitów na sekundę dać dalej, żeby plik zmieścił się w max bajtach: reszta miejsca na resztę klatek, poprawiona o to, o ile koder
// ostatnio przekroczył zamówienie (asked → got). Najwyżej 10 Mb/s = ok. 150 MB za 2 minuty (Tomek 1.01.2027: dobra jakość, ale nie przesadnie duży plik)
const vidRate=(max,used,left,fps,asked,got)=>Math.round(Math.max(1e5,Math.min(1e7,(max-used)*8*fps/Math.max(1,left)*(asked&&got?Math.max(.4,Math.min(1.5,asked/got)):1))));
// vidSmall: bok obrazu w małym filmie – 720p, a powyżej 3 minut trochę mniej, bo koder ma najniższą jakość, poniżej której już nie zejdzie (3,5 min w 720p = 25,7 MB)
const vidSmall=(x,sec)=>Math.round(x/3*Math.min(1,Math.sqrt(180/sec)))*2;
// max: bajty albo Infinity, n: liczba klatek filmu
// → null, gdy przeglądarka nie umie; add(płótno) dokłada klatkę, end() daje gotowy plik, stop() porzuca
async function vidFile(w,h,fps,max,n){if(!window.VideoEncoder)return null;let cfg=null;
  for(const codec of ["avc1.64002a","avc1.4d002a","avc1.42e02a","vp09.00.41.08"]){const c={codec,width:w,height:h,framerate:fps,bitrate:vidRate(max,0,n,fps)};try{if((await VideoEncoder.isConfigSupported(c)).supported){cfg=c;break}}catch(_){}}
  if(!cfg)return null;const s={w,h,fps,type:cfg.codec.slice(0,4),desc:[],key:[],size:[]},data=[];let err=null,i=0,used=0,was=0,seen=0;
  const e=new VideoEncoder({error:x=>{err=x},output:(c,m)=>{const b=new Uint8Array(c.byteLength);c.copyTo(b);data.push(b);s.key.push(c.type==="key");s.size.push(b.length);used+=b.length;const d=m&&m.decoderConfig&&m.decoderConfig.description;
    if(d)s.desc=new Uint8Array(ArrayBuffer.isView(d)?d.buffer.slice(d.byteOffset,d.byteOffset+d.byteLength):d)}});e.configure(cfg);
  const pause=()=>new Promise(y=>{const c=new MessageChannel();c.port1.onmessage=()=>{c.port1.close();y()};c.port2.postMessage(0)}); // nie setTimeout: w schowanym oknie czekałby sekundę na klatkę
  // klatki kluczowe zajmują dużo: w małym pliku co 10 s. Co 2 s nowa prędkość, żeby mały plik nie urósł ponad max
  const trim=()=>{const k=s.size.length;if(max===Infinity||k-seen<fps)return;const r=vidRate(max,used,n-k,fps,cfg.bitrate,(used-was)*8*fps/(k-seen));was=used;seen=k;if(Math.abs(r/cfg.bitrate-1)>.03)e.configure(cfg={...cfg,bitrate:r})};
  return {async add(cv){if(i%(fps*2)===0)trim();const f=new VideoFrame(cv,{timestamp:Math.round(i*1e6/fps),duration:Math.round(1e6/fps)});e.encode(f,{keyFrame:i++%(fps*(max===Infinity?2:10))===0});f.close();do{await pause();if(err)throw err}while(e.encodeQueueSize>3)},
    async end(){await e.flush();if(err)throw err;e.close();return new Blob([mp4Head(s),...data],{type:"video/mp4"})},stop(){if(e.state!=="closed")e.close()}}}
if(typeof module!=="undefined")module.exports={mp4Head,vidRate,vidSmall};
