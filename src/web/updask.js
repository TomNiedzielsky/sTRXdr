// SPDX-License-Identifier: GPL-3.0-only
// 3.0.3 (t994u/t995u): okno „Jest wersja X – zainstalować?” (Tak / Później / Pomiń tę wersję) – wspólne dla okna PC
// i aplikacji Android (m/). Pominięta wersja pamiętana na urządzeniu; pytanie raz na uruchomienie okna.
(function(){
  const K="strxUpdSkip";
  function newer(a,b){const p=v=>String(v||"").replace(/^v/,"").split(".").map(Number);const x=p(a),y=p(b);
    if(x.length!==3||y.length!==3||x.concat(y).some(isNaN))return false;for(let i=0;i<3;i++)if(x[i]!==y[i])return x[i]>y[i];return false}
  function ask(v,txt,onYes){if(!v||localStorage.getItem(K)===v||sessionStorage.getItem("strxUpdAsked"))return;sessionStorage.setItem("strxUpdAsked","1");
    const d=document.createElement("div");
    d.style.cssText="position:fixed;inset:0;z-index:9999;display:flex;align-items:center;justify-content:center;background:rgba(0,0,0,.55)";
    d.innerHTML='<div style="background:var(--panel,#111214);color:var(--txt,#e9e2d4);border:1px solid var(--line,#2b2d31);border-radius:10px;padding:16px 18px;max-width:92vw;box-shadow:0 8px 30px rgba(0,0,0,.5)"><p style="margin:0 0 12px;font-weight:600"></p><div style="display:flex;gap:8px;flex-wrap:wrap;justify-content:flex-end"><button class="btn warn" data-a="y"></button><button class="btn" data-a="l"></button><button class="btn" data-a="s"></button></div></div>';
    d.querySelector("p").textContent=txt.ask.replace("{v}",v);
    for(const [a,t] of [["y",txt.yes],["l",txt.later],["s",txt.skip]])d.querySelector('[data-a="'+a+'"]').textContent=t;
    d.addEventListener("click",e=>{const a=e.target.dataset&&e.target.dataset.a;if(!a)return;d.remove();if(a==="s")localStorage.setItem(K,v);if(a==="y")onYes()});
    document.body.appendChild(d)}
  window.UpdAsk={ask,newer};
})();
