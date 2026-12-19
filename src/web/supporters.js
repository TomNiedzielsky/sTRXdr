// Wspierający projekt – JEDYNE miejsce listy (okno PC i telefon /m/). Kolejne znaki dopisuj tutaj.
window.SUPPORTERS=["SP7GRV","SP9AQF","SP9AGB","SQ9IKM","161ML5442","Michał Siarkiewicz","SQ7OTH"];
// Link „Kup kawę” – jedyna stała w interfejsie (kubki: stopka, Wersja, menu telefonu, „Chcesz być na tej liście?”).
window.COFFEE_URL="https://buymeacoffee.com/strxdr";
document.querySelectorAll("a[data-coffee]").forEach(a=>{a.href=window.COFFEE_URL});
document.querySelectorAll(".supList").forEach(el=>el.replaceChildren(...window.SUPPORTERS.map(c=>{const d=document.createElement("div");d.textContent=c;return d})));
