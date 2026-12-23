// godziny.js: część prywatnej strony statystyk (strona/staty/) – wykres „O której godzinie” (czas polski 0–23):
// słupki wejść na stronę i kliknięć „Pobierz”, do wyboru dziś / wczoraj / cały okres.
// Dane: pole hours z /api/panel (netlify/lib/godziny.mts). Korzysta z $, esc, niceStep, fmt.
// Wywołanie: renderHours(d) po każdym wczytaniu danych.
let hoursSel = "all";

function hourChart(el, h) {
  const W = 1100, H = 210, L = 40, R = 10, B = 24, T = 10, cw = (W - L - R) / 24;
  const max = Math.max(1, ...h.visits, ...h.dl), nice = 4 * niceStep(max / 4), y = (v) => T + (H - T - B) * (1 - v / nice);
  let s = `<svg viewBox="0 0 ${W} ${H}" role="img" aria-label="wejścia i pobrania wg godziny">`;
  for (let k = 0; k <= 4; k++) { const v = (nice * k) / 4; s += `<line class="grid-l" x1="${L}" x2="${W - R}" y1="${y(v)}" y2="${y(v)}"/><text class="axis" x="${L - 6}" y="${y(v) + 4}" text-anchor="end">${fmt(v)}</text>`; }
  const bw = cw * 0.36;
  for (let i = 0; i < 24; i++) {
    const x0 = L + i * cw, v = h.visits[i], d = h.dl[i];
    s += `<rect x="${x0 + cw * 0.12}" y="${y(v)}" width="${bw}" height="${y(0) - y(v)}" fill="var(--web)" rx="2"/>`;
    s += `<rect x="${x0 + cw * 0.12 + bw + 2}" y="${y(d)}" width="${bw}" height="${y(0) - y(d)}" fill="var(--dl)" rx="2"/>`;
    s += `<rect x="${x0}" y="${T}" width="${cw}" height="${H - T - B}" fill="transparent" data-t="${esc(`${i}:00–${i}:59 – wejścia: ${v}, „Pobierz”: ${d}`)}"/>`;
    s += `<text class="axis" x="${x0 + cw / 2}" y="${H - 7}" text-anchor="middle">${i}</text>`;
  }
  s += "</svg>";
  s += `<details><summary>Tabela</summary><table><tr class="mut small"><td>godzina</td><td class="v">wejścia</td><td class="v">„Pobierz”</td></tr>` +
    h.visits.map((v, i) => `<tr><td>${i}:00</td><td class="v">${v}</td><td class="v">${h.dl[i]}</td></tr>`).join("") + "</table></details>";
  $(el).innerHTML = s;
}

function renderHours(d) {
  const hs = d.hours;
  if (!hs) { $("hChart").innerHTML = '<span class="mut small">brak danych</span>'; return; }
  const show = () => {
    document.querySelectorAll("#hSel button").forEach((b) => b.classList.toggle("on", b.dataset.h === hoursSel));
    const h = hs[hoursSel], sum = (v) => v.reduce((a, b) => a + b, 0);
    const no = hoursSel === "all" && hs.noHour || { visits: 0, dl: 0 };
    $("hSum").textContent = `na wykresie: wejścia ${sum(h.visits)}, „Pobierz” ${sum(h.dl)}` +
      (no.visits || no.dl ? ` · bez godziny (sprzed 19.12): wejścia ${no.visits}, „Pobierz” ${no.dl} · razem: ${sum(h.visits) + no.visits} i ${sum(h.dl) + no.dl}` : "");
    hourChart("hChart", h);
  };
  document.querySelectorAll("#hSel button").forEach((b) => (b.onclick = () => { hoursSel = b.dataset.h; show(); }));
  show();
}
