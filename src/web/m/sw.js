// sTRXdr – service worker: instalacja PWA; zawsze najpierw sieć (dane na żywo), pamięć tylko gdy brak sieci.
const C="sTRXdr-v18";const SHELL=["/m/","/m/m.css","/m/i18n.js","/m/m.js","/m/freqin.js","/smval.js","/updask.js","/sweepui.js","/supporters.js","/supporters.css","/audio.js","/dsp-worklet.js","/m/icon-192.png","/login.html"];
self.addEventListener("install",e=>{e.waitUntil(caches.open(C).then(c=>c.addAll(SHELL).catch(()=>{})));self.skipWaiting()});
self.addEventListener("activate",e=>{e.waitUntil(caches.keys().then(k=>Promise.all(k.filter(x=>x!==C).map(x=>caches.delete(x)))));self.clients.claim()});
self.addEventListener("fetch",e=>{const u=new URL(e.request.url);if(e.request.method!=="GET"||u.pathname.startsWith("/api/")||u.pathname==="/ws")return;
  e.respondWith(fetch(e.request).then(r=>{if(r.ok&&SHELL.includes(u.pathname)){const cp=r.clone();caches.open(C).then(c=>c.put(e.request,cp))}return r}).catch(()=>caches.match(e.request)))});
