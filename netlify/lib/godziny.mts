// godziny.mts: wykres godzinowy na prywatnej stronie statystyk – o której godzinie (czasu polskiego) są wejścia
// na stronę i kliknięcia „Pobierz”. Wejście: klucze „web/…” z godziną UTC (lib/staty.mts, od 19.12.2026).
// Wyjście: po 24 liczby (godzina polska 0–23) dla: dziś, wczoraj i całego wybranego okresu.
import { parseHitKey } from "./staty.mts"

const TZ = "Europe/Warsaw"
const fDay = new Intl.DateTimeFormat("sv-SE", { timeZone: TZ, year: "numeric", month: "2-digit", day: "2-digit" })
const fHour = new Intl.DateTimeFormat("en-GB", { timeZone: TZ, hour: "2-digit", hourCycle: "h23" })

// dzień i godzina UTC → dzień i godzina w Polsce (z czasem letnim/zimowym)
export function plTime(dayUTC: string, hourUTC: number) {
  const t = new Date(`${dayUTC}T${String(hourUTC).padStart(2, "0")}:00:00Z`)
  return { day: fDay.format(t), hour: Number(fHour.format(t)) % 24 }
}

const zero = () => ({ visits: Array(24).fill(0), dl: Array(24).fill(0) })

export function hourly(webKeys: string[], days: string[], now: Date) {
  const today = fDay.format(now), yday = fDay.format(new Date(now.getTime() - 864e5))
  const out = { all: zero(), today: zero(), yday: zero(), counted: 0 }
  for (const h of webKeys.map(parseHitKey)) {
    if (h.hour < 0 || !days.includes(h.day) || (h.kind !== "visit" && h.kind !== "dl")) continue
    const p = plTime(h.day, h.hour), f = h.kind === "visit" ? "visits" : "dl"
    out.all[f][p.hour]++
    if (p.day === today) out.today[f][p.hour]++
    if (p.day === yday) out.yday[f][p.hour]++
    out.counted++
  }
  return out
}
