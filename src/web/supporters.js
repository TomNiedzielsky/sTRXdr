// Wspierający projekt – JEDYNE miejsce listy (okno PC i telefon /m/). Kolejne znaki dopisuj tutaj.
window.SUPPORTERS=["SP7GRV","SP9AQF","SP9AGB","SQ9IKM","161ML5442","Michał Siarkiewicz","SQ7OTH","SQ5MGD","SQ9PQK","Ari Sepänmäki","Mirek Przybylski","SP2CHA","SP9PG","IS0FVE","bozzman33","M0KVC","SQ2LG","fultonfarmslc","Andrzej Rusilowicz","OM8GT","Bartłomiej Sztachański","Andrzej Bendkowski","SP7ISV","Grzegorz Jarząbczyk"];
// Link „Kup kawę” – jedyne miejsce w interfejsie (kubki: stopka, Wersja, menu telefonu, „Chcesz być na tej liście?”, PIN).
// Po polsku buycoffee.to (BLIK, przelew), w innych językach buymeacoffee.com (karta) – decyzja Tomka 19.12.
window.COFFEE_PL="https://buycoffee.to/sq9tn";
window.COFFEE_INT="https://buymeacoffee.com/strxdr";
window.coffeeURL=lang=>String(lang==null?document.documentElement.lang:lang).toLowerCase().startsWith("pl")?window.COFFEE_PL:window.COFFEE_INT;
// href ustawiany przy kliknięciu – zawsze zgodny z bieżącym językiem (zmiana języka bez przeładowania)
const coffeeHref=e=>{const a=e.target.closest&&e.target.closest("a[data-coffee]");if(a)a.href=window.coffeeURL()};
document.querySelectorAll("a[data-coffee]").forEach(a=>{a.href=window.coffeeURL()});
["pointerdown","focusin","click"].forEach(ev=>document.addEventListener(ev,coffeeHref,true));
// 3.3.0: licznik kliknięć w kawę (coffeehit.go; szanuje wyłącznik statystyk). Ekran PIN nie ma połączenia „send”, więc nie liczy.
window.coffeeHit=place=>{if(typeof send==="function")send({cmd:"coffeeHit",value:place||(location.pathname.startsWith("/m")?"telefon":"program")})};
document.addEventListener("click",e=>{if(e.target.closest&&e.target.closest("a[data-coffee]"))window.coffeeHit()});
document.querySelectorAll(".supList").forEach(el=>el.replaceChildren(...window.SUPPORTERS.map(c=>{const d=document.createElement("div");d.textContent=c;return d})));
