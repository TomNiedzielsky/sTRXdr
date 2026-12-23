// dzien.js: część prywatnej strony statystyk (strona/staty/) – karta „Licznik dzienny” na górze strony.
// Dane: pole daily z /api/panel (netlify/lib/zestawienie.mts → dailyRows), wiersze od najnowszego dnia (doba polska).
// Korzysta z $ i esc z index.html. Wywołanie: renderDaily(d) po każdym wczytaniu danych.
function renderDaily(d) {
  const rows = d.daily || [], t = rows[0] || {}, y = rows[1] || {};
  const tile = (n, l, w) => `<div class="card tile"><div class="n">${n ?? 0}</div><div class="l">${l}<br><span class="mut small">wczoraj: ${w ?? 0}</span></div></div>`;
  $("dTiles").innerHTML = tile(t.newApp, "nowe instalacje dziś", y.newApp) + tile(t.app, "działające instalacje dziś", y.app) +
    tile(t.visits, "wejścia na stronę dziś", y.visits) + tile(t.dl, "„Pobierz” program dziś", y.dl) + tile(t.pdf, "instrukcje PDF dziś", y.pdf) +
    tile(t.coffee, "kliknięcia w kawę dziś", y.coffee);
  const tr = (r) => `<tr><td>${esc(r.day)}</td><td class="v">${r.visits}</td><td class="v">${r.dl}</td><td class="v">${r.pdf ?? 0}</td><td class="v">${r.coffee ?? 0}</td><td class="v">${r.newApp}</td><td class="v">${r.app}</td></tr>`;
  const head = `<tr class="mut small"><td>dzień</td><td class="v">wejścia</td><td class="v">program</td><td class="v">PDF</td><td class="v">kawa</td><td class="v">nowe inst.</td><td class="v">działające</td></tr>`;
  $("dTable").innerHTML = `<table>${head}${rows.slice(0, 14).map(tr).join("")}</table>` +
    (rows.length > 14 ? `<details><summary>Starsze dni</summary><table>${rows.slice(14).map(tr).join("")}</table></details>` : "");
}
