// wzrost.mts: liczby „na rozwój i dla sponsora” do prywatnej strony statystyk (strona/staty/).
// Wejście: WSZYSTKIE klucze „app/…” od początku (lib/staty.mts) i dni wybranego okresu. Liczy wzrost liczby
// instalacji (narastająco, nowe dziennie), powroty po tygodniu, udział marek radia, odsetek bez awarii
// i ile instalacji ma już najnowszą wersję. Te same anonimowe dane co zawsze – nic nowego nie zbieramy.
import { parseAppKey } from "./staty.mts"

type Count = [string, number][]

// marka radia z identyfikatora profilu (config.go: Radio.Model)
export const brand = (r: string) =>
  /^hamlib/.test(r) ? "Hamlib" : /^ft/.test(r) ? "Yaesu" : /^ic/.test(r) ? "Icom" : "-"

// porównanie wersji „3.1.0” > „3.0.5” (część liczbowa)
export const verCmp = (a: string, b: string) => {
  const x = a.split(".").map(Number), y = b.split(".").map(Number)
  for (let i = 0; i < Math.max(x.length, y.length); i++) if ((x[i] || 0) !== (y[i] || 0)) return (x[i] || 0) - (y[i] || 0)
  return 0
}

const addDays = (d: string, n: number) => new Date(Date.parse(d + "T00:00:00Z") + n * 864e5).toISOString().slice(0, 10)

export function growth(appKeys: string[], days: string[]) {
  const recs = appKeys.map(parseAppKey).filter((r) => r.id && r.day).sort((a, b) => a.day.localeCompare(b.day))
  const first = new Map<string, string>(), lastDay = new Map<string, string>()
  for (const r of recs) {
    if (!first.has(r.id)) first.set(r.id, r.day)
    lastDay.set(r.id, r.day)
  }
  const firsts = [...first.values()]
  const end = days.at(-1) || ""

  // instalacje narastająco (od początku do danego dnia) i nowe w danym dniu
  const totalDaily = days.map((d) => firsts.filter((f) => f <= d).length)
  const newDaily = days.map((d) => firsts.filter((f) => f === d).length)

  // powroty: instalacje starsze niż 7 dni – ile pokazało się znowu co najmniej 7 dni po pierwszym razie
  const old = [...first].filter(([, f]) => f <= addDays(end, -7))
  const kept = old.filter(([id, f]) => (lastDay.get(id) || "") >= addDays(f, 7)).length

  // stan instalacji w okresie: najnowszy wpis każdej
  const inRange = recs.filter((r) => days.includes(r.day))
  const latest = new Map<string, (typeof recs)[number]>()
  for (const r of inRange) latest.set(r.id, r)
  const crashed = new Set(inRange.filter((r) => r.crash).map((r) => r.id))

  const m = new Map<string, number>()
  for (const r of latest.values()) m.set(brand(r.radio), (m.get(brand(r.radio)) || 0) + 1)
  const brands: Count = [...m].sort((a, b) => b[1] - a[1] || a[0].localeCompare(b[0]))

  // najnowsza wersja wśród instalacji z ostatnich 7 dni okresu
  const week = days.slice(-7)
  const recent = [...latest.values()].filter((r) => week.includes(r.day))
  const newest = recent.map((r) => r.v).sort(verCmp).at(-1) || ""

  return {
    totalEver: first.size,
    totalDaily,
    newDaily,
    retention: { base: old.length, kept },
    brand: brands,
    crashFree: { active: latest.size, ok: latest.size - crashed.size },
    newest: { v: newest, on: recent.filter((r) => r.v === newest).length, of: recent.length },
  }
}
