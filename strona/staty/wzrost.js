// wzrost.js: część prywatnej strony statystyk (strona/staty/) – wykresy w czasie i karta „Dla sponsora”.
// Dane z /api/panel (pola web, app, growth, github – netlify/lib/zestawienie.mts i wzrost.mts).
// Korzysta z $, esc, table i kraj z index.html. Wywołanie: renderGrowth(d) po każdym wczytaniu danych.

// średnia z 7 dni (dla dni na początku – z tylu, ile jest)
const avg7 = (v) => v.map((_, i) => { const s = v.slice(Math.max(0, i - 6), i + 1); return s.reduce((a, b) => a + b, 0) / s.length });
// „ładny” krok osi: 1, 2 albo 5 × 10^k (np. 196 → krok 50, oś do 200)
const niceStep = (x) => { const p = 10 ** Math.floor(Math.log10(x)), m = x / p; return (m <= 1 ? 1 : m <= 2 ? 2 : m <= 5 ? 5 : 10) * p; };
const pct = (a, b) => (b ? Math.round((a / b) * 100) + "%" : "–");
const fmt = (n) => Number(n).toLocaleString("pl-PL");

// wykres liniowy w czasie (SVG): linia 2px, delikatne wypełnienie, opcjonalnie przerywana średnia 7 dni,
// pionowa kreska i dymek po najechaniu (dymek obsługuje index.html przez data-t), tabela pod spodem
function lineChart(el, days, vals, color, withAvg) {
  const W = 1100, H = 190, L = 40, R = 70, B = 22, T = 10, n = vals.length;
  const max = Math.max(1, ...vals), nice = 4 * niceStep(max / 4);
  const x = (i) => L + (n < 2 ? (W - L - R) / 2 : (i * (W - L - R)) / (n - 1)), y = (v) => T + (H - T - B) * (1 - v / nice);
  const pts = vals.map((v, i) => `${x(i).toFixed(1)},${y(v).toFixed(1)}`);
  let s = `<svg viewBox="0 0 ${W} ${H}" role="img" aria-label="wykres w czasie">`;
  for (let k = 0; k <= 4; k++) { const v = (nice * k) / 4; s += `<line class="grid-l" x1="${L}" x2="${W - R}" y1="${y(v)}" y2="${y(v)}"/><text class="axis" x="${L - 6}" y="${y(v) + 4}" text-anchor="end">${fmt(v)}</text>`; }
  if (n > 1) s += `<path d="M${x(0)},${y(0)}L${pts.join("L")}L${x(n - 1)},${y(0)}Z" fill="${color}" opacity=".12"/>`;
  s += n > 1 ? `<polyline points="${pts.join(" ")}" fill="none" stroke="${color}" stroke-width="2" stroke-linejoin="round"/>`
    : `<circle cx="${x(0)}" cy="${y(vals[0])}" r="4" fill="${color}"/>`;
  const a = withAvg ? avg7(vals) : null;
  if (a && n > 1) {
    s += `<polyline points="${a.map((v, i) => `${x(i).toFixed(1)},${y(v).toFixed(1)}`).join(" ")}" fill="none" stroke="var(--mut)" stroke-width="1.5" stroke-dasharray="5 4"/>`;
    s += `<text class="axis" x="${x(n - 1) + 6}" y="${y(a[n - 1]) + 4}">śr. 7 dni</text>`;
  }
  // kreska po najechaniu + szerokie pola do najeżdżania (większe niż sam punkt)
  s += `<line class="hov" x1="0" x2="0" y1="${T}" y2="${H - B}" stroke="var(--mut)" stroke-width="1" visibility="hidden"/>`;
  const step = n > 1 ? (W - L - R) / (n - 1) : W - L - R;
  vals.forEach((v, i) => {
    const t = `${days[i]}: ${fmt(v)}` + (a ? ` (śr. 7 dni ${a[i].toFixed(1)})` : "");
    s += `<rect x="${x(i) - step / 2}" y="${T}" width="${step}" height="${H - T - B}" fill="transparent" data-t="${esc(t)}" data-x="${x(i)}"/>`;
  });
  [0, Math.floor((n - 1) / 2), n - 1].filter((v, i, z) => z.indexOf(v) === i)
    .forEach((i) => (s += `<text class="axis" x="${x(i)}" y="${H - 6}" text-anchor="middle">${days[i].slice(5)}</text>`));
  s += "</svg>";
  s += `<details><summary>Tabela</summary><table>${days.map((d, i) => `<tr><td>${d}</td><td class="v">${vals[i]}</td></tr>`).join("")}</table></details>`;
  $(el).innerHTML = s;
  const svg = $(el).querySelector("svg"), hov = svg.querySelector(".hov");
  svg.addEventListener("mousemove", (e) => { const r = e.target.closest("[data-x]"); if (r) { hov.setAttribute("x1", r.dataset.x); hov.setAttribute("x2", r.dataset.x); hov.setAttribute("visibility", "visible"); } });
  svg.addEventListener("mouseleave", () => hov.setAttribute("visibility", "hidden"));
}

// liczby dla sponsora – jedno źródło dla kafelków i tekstu do skopiowania
function sponsorFacts(d) {
  const g = d.growth, sum = (v) => v.reduce((a, b) => a + b, 0);
  const ghAll = d.github.reduce((s, r) => s + r.total, 0);
  const countries = d.app.country.filter((r) => r[0] !== "-").length; // tylko instalacje, bez samych wejść na stronę
  const br = g.brand.filter((r) => r[0] !== "-"), brSum = br.reduce((s, r) => s + r[1], 0);
  return {
    totalEver: g.totalEver, active30: d.app.active.d30, active7: d.app.active.d7, countries,
    ghAll, visits: sum(d.web.visitsDaily), dl: sum(d.web.dlDaily), newIn: sum(g.newDaily),
    conv: pct(sum(d.web.dlDaily), sum(d.web.visitsDaily)),
    crashFree: pct(g.crashFree.ok, g.crashFree.active), newest: g.newest, onNewest: pct(g.newest.on, g.newest.of),
    kept: pct(g.retention.kept, g.retention.base), keptBase: g.retention.base,
    brands: br.map(([k, v]) => `${k} ${pct(v, brSum)}`).join(", "),
    topC: d.app.country.filter((r) => r[0] !== "-").slice(0, 5).map((r) => r[0]).join(", "),
    period: d.days.length,
  };
}

function sponsorText(f, en) {
  return en
    ? `sTRXdr – a free console for amateur radio transceivers (Yaesu, Icom and others via Hamlib), by SQ9TN.
• ${fmt(f.totalEver)} installations since statistics started, ${fmt(f.active30)} active in the last ${f.period} days
• users in ${f.countries} countries (top: ${f.topC || "–"})
• ${fmt(f.ghAll)} downloads from GitHub Releases, ${fmt(f.visits)} website visits in ${f.period} days
• radios: ${f.brands || "–"}
• ${f.crashFree} of installations without a crash, ${f.onNewest} already on the newest version ${f.newest.v}
Anonymous statistics: no IP, no callsign, no cookies.`
    : `sTRXdr – darmowa konsola do transceiverów krótkofalarskich (Yaesu, Icom i inne przez Hamlib), autor SQ9TN.
• ${fmt(f.totalEver)} instalacji od początku statystyk, ${fmt(f.active30)} aktywnych w ostatnich ${f.period} dniach
• użytkownicy w ${f.countries} krajach (najwięcej: ${f.topC || "–"})
• ${fmt(f.ghAll)} pobrań z GitHub Releases, ${fmt(f.visits)} wejść na stronę w ${f.period} dni
• radia: ${f.brands || "–"}
• ${f.crashFree} instalacji bez awarii, ${f.onNewest} ma już najnowszą wersję ${f.newest.v}
Statystyki anonimowe: bez IP, znaku i ciasteczek.`;
}

function renderGrowth(d) {
  const f = sponsorFacts(d), g = d.growth;
  $("spTiles").innerHTML = [
    [fmt(f.totalEver), "instalacji od początku"], [fmt(f.active30), `aktywnych w ${f.period} dni`], [f.countries, "krajów (instalacje)"],
    [fmt(f.ghAll), "pobrań z GitHuba (razem)"], [f.crashFree, "instalacji bez awarii"],
    [f.onNewest, `na najnowszej wersji${f.newest.v ? " " + esc(f.newest.v) : ""}`],
    [f.keptBase ? f.kept : "–", "wraca po tygodniu" + (f.keptBase ? ` (z ${f.keptBase})` : " (za mało danych)")],
    [f.conv, "kliknięć „Pobierz” program w stosunku do wejść"],
  ].map(([n, l]) => `<div class="card tile"><div class="n">${n}</div><div class="l">${l}</div></div>`).join("");
  let en = false;
  const show = () => ($("spText").textContent = sponsorText(f, en));
  show();
  $("spLang").onclick = () => { en = !en; $("spLang").textContent = en ? "PL" : "EN"; show(); };
  $("spCopy").onclick = () => navigator.clipboard.writeText($("spText").textContent).then(() => ($("spCopy").textContent = "Skopiowane ✓"));
  $("spCopy").textContent = "Kopiuj";

  lineChart("lnVisit", d.days, d.web.visitsDaily, "var(--web)", true);
  lineChart("lnDl", d.days, d.web.dlDaily, "var(--dl)", true);
  lineChart("lnApp", d.days, d.app.daily, "var(--app)", true);
  lineChart("lnTotal", d.days, g.totalDaily, "var(--app)", false);
  table("tBrand", g.brand, (b) => (b === "-" ? "nie wybrano" : b));
}
