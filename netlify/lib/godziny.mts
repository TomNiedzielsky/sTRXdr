// godziny.mts: wykres godzinowy na prywatnej stronie statystyk – o której godzinie (czasu polskiego) są wejścia
// na stronę i kliknięcia „Pobierz” (programy, bez PDF). Wejście: klucze „web/…” z godziną (lib/staty.mts, od 19.12.2026).
// Wyjście: po 24 liczby (godzina polska 0–23) dla: dziś, wczoraj i całego wybranego okresu, oraz noHour = ile zdarzeń
// z okresu nie ma zapisanej godziny (starsze), żeby suma wykresu zgadzała się z licznikami.
import { PDF, dayPL, parseHitKey } from "./staty.mts"

const zero = () => ({ visits: Array(24).fill(0), dl: Array(24).fill(0) })

export function hourly(webKeys: string[], days: string[], now: Date) {
  const today = dayPL(now), yday = dayPL(new Date(now.getTime() - 864e5))
  const out = { all: zero(), today: zero(), yday: zero(), noHour: { visits: 0, dl: 0 } }
  for (const h of webKeys.map(parseHitKey)) {
    if (!days.includes(h.day) || !(h.kind === "visit" || (h.kind === "dl" && h.file !== PDF))) continue
    const f = h.kind === "visit" ? "visits" : "dl"
    if (h.hour < 0) { out.noHour[f]++; continue }
    out.all[f][h.hour]++
    if (h.day === today) out.today[f][h.hour]++
    if (h.day === yday) out.yday[f][h.hour]++
  }
  return out
}
