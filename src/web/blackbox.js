// SPDX-License-Identifier: GPL-3.0-only
// Czarna skrzynka: obliczenia i teksty (okno odtwarzacza: web/bbplayer.js). Ostatnie 60 s odbioru albo zabezpieczone nagranie.
// Serwer: blackbox.go (/api/bb/…) i audio.go (/api/blackbox.wav). Test: testdata/blackbox_test.js.
"use strict";
const BB_SEC=60,BB_SR=16000,BB_ENV=1200;

// Wykres ma szerokość span s (skrzynka: zawsze 60 s, prawa krawędź = koniec; nagranie: jego długość), materiał trwa d s.
const bbF2S=(f,d,span=BB_SEC)=>Math.max(0,Math.min(d,f*span-(span-d))); // ułamek szerokości → sekunda materiału
const bbS2F=(t,d,span=BB_SEC)=>(t+span-d)/span;                          // sekunda materiału → ułamek szerokości
// uchwyty fragmentu: przesuwa bliższy uchwyt do sekundy t; fragment ma co najmniej 0,3 s i mieści się w materiale
function bbGrip(a,b,t){return Math.abs(t-a)<=Math.abs(t-b)?"a":"b"}
function bbTrim(a,b,w,t,d){const m=Math.min(0.3,d);return w==="a"?{a:Math.max(0,Math.min(t,b-m)),b}:{a,b:Math.min(d,Math.max(t,a+m))}}
// opis z automatu: „2026-12-18 19:42:05 UTC · 14.205 MHz USB”
function bbDescAuto(d,fa,md){const p=n=>String(n).padStart(2,"0");
  let s=`${d.getUTCFullYear()}-${p(d.getUTCMonth()+1)}-${p(d.getUTCDate())} ${p(d.getUTCHours())}:${p(d.getUTCMinutes())}:${p(d.getUTCSeconds())} UTC`;
  if(fa>0)s+=` · ${(fa/1e6).toFixed(3)} MHz${md?" "+md:""}`;return s}
// krok odtwarzania: "stop" (koniec fragmentu / PTT / odbiór audio właśnie wyłączony), "loop" (od początku fragmentu) albo "" (gra dalej)
function bbStep(s){if(s.ptt||s.rxLost)return "stop";if(s.ended||s.pos>=s.b-0.02)return s.loop?"loop":"stop";return ""}
// kształt dźwięku jak w blackbox.go (bbEnvelope): szczyt w dB −60…0 → 0…255, krótszy bufor dosunięty do prawej
function bbEnv(pcm,total,n){const out=new Uint8Array(n),off=total-pcm.length;
  for(let i=0;i<n;i++){let a=Math.floor(i*total/n)-off,b=Math.floor((i+1)*total/n)-off;if(b<=0)continue;if(a<0)a=0;if(b>pcm.length)b=pcm.length;
    let pk=0;for(let j=a;j<b;j++){const x=Math.abs(pcm[j]);if(x>pk)pk=x}
    if(pk)out[i]=Math.max(0,Math.min(255,Math.round((20*Math.log10(pk/32768)+60)/60*255)))}
  return out}
// WAV 16 kHz mono ↔ próbki
function bbWav(pcm){const n=pcm.length,b=new Uint8Array(44+2*n),v=new DataView(b.buffer);const s=(o,t)=>{for(let i=0;i<t.length;i++)b[o+i]=t.charCodeAt(i)};
  s(0,"RIFF");v.setUint32(4,36+2*n,true);s(8,"WAVEfmt ");v.setUint32(16,16,true);v.setUint16(20,1,true);v.setUint16(22,1,true);
  v.setUint32(24,BB_SR,true);v.setUint32(28,2*BB_SR,true);v.setUint16(32,2,true);v.setUint16(34,16,true);s(36,"data");v.setUint32(40,2*n,true);
  for(let i=0;i<n;i++)v.setInt16(44+2*i,pcm[i],true);return b}
function bbPcm(buf){const v=new DataView(buf);if(buf.byteLength<44)return new Int16Array(0);const n=Math.min(v.getUint32(40,true),buf.byteLength-44)>>1,o=new Int16Array(n);
  for(let i=0;i<n;i++)o[i]=v.getInt16(44+2*i,true);return o}
const bbFmtT=s=>{s=Math.max(0,s);const t=Math.floor(s*10+1e-6);return Math.floor(t/600)+":"+String(Math.floor(t/10)%60).padStart(2,"0")+"."+t%10};

if(typeof module!=="undefined")module.exports={bbF2S,bbS2F,bbGrip,bbTrim,bbDescAuto,bbStep,bbEnv,bbWav,bbPcm,bbFmtT,BB_SEC};
else{
  Object.assign(T.pl,{bbL:"Czarna skrzynka",bbLive:"■ LIVE",bbLiveT:"Wróć do odbioru na żywo",
    bbKeep:"🔒 Zabezpiecz",bbKeepT:"Zachowaj zaznaczony fragment na liście nagrań z opisem",bbOpenT:"Czarna skrzynka: odtwarzacz ostatnich 60 s odbioru i zabezpieczone nagrania",
    bbLoopT:"Odtwarzaj w pętli",bbHow:"Kliknij wykres albo przeciągnij po nim kreskę – gra od tego miejsca. Uchwyty pod wykresem wybierają fragment.",
    bbPauseT:"Pauza (wraca dźwięk radia na żywo)",bbRewT:"10 s wstecz",bbFwdT:"10 s do przodu",bbSpeedT:"Szybkość odtwarzania (wysokość głosu bez zmian)",
    bbNow:"na żywo",bbFrozen:"zatrzymane",bbPlaying:"odtwarzam",
    bbList:"Zabezpieczone nagrania",bbNone:"Brak zabezpieczonych nagrań.",bbDescPh:"opis – np. znak, co powiedział",bbDl:"Pobierz plik WAV",
    bbDel:"Usuń nagranie",bbDelQ:"Usunąć to nagranie na stałe?",bbKept:"Nagranie zabezpieczone – dopisz opis",bbEmpty:"Czarna skrzynka jest pusta – włącz odbiór audio",
    bbStopPtt:"Czarna skrzynka: nadawanie – powrót na żywo",bbPlayT:"Odtwórz"});
  Object.assign(T.en,{bbL:"Black box",bbLive:"■ LIVE",bbLiveT:"Back to live receive",
    bbKeep:"🔒 Keep",bbKeepT:"Keep the selected part on the list of recordings with a description",bbOpenT:"Black box: player of the last 60 s of receive and kept recordings",
    bbLoopT:"Play in a loop",bbHow:"Click the graph or drag the line across it – it plays from that point. The handles below the graph select a part.",
    bbPauseT:"Pause (live radio sound returns)",bbRewT:"Back 10 s",bbFwdT:"Forward 10 s",bbSpeedT:"Playback speed (voice pitch unchanged)",
    bbNow:"live",bbFrozen:"frozen",bbPlaying:"playing",
    bbList:"Kept recordings",bbNone:"No kept recordings.",bbDescPh:"description – e.g. callsign, what was said",bbDl:"Download WAV file",
    bbDel:"Delete recording",bbDelQ:"Delete this recording permanently?",bbKept:"Recording kept – add a description",bbEmpty:"The black box is empty – start audio receive",
    bbStopPtt:"Black box: transmitting – back to live",bbPlayT:"Play"});
}
