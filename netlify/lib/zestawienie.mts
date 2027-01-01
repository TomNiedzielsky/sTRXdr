// zestawienie.mts: liczenie statystyk dla prywatnej strony (strona/staty/) z listy kluczy Netlify Blobs.
// Wejście: klucze „app/…” i „web/…” z ostatnich dni (lib/staty.mts). Wyjście: gotowe liczby do tabel i wykresów.
import { FIX, PDF, parseAppKey, parseHitKey } from "./staty.mts"

type Count = [string, number][]

// zliczenie wartości malejąco, np. [["3.0.5", 12], ["3.0.4", 3]]
const tally = (vals: string[]): Count => {
  const m = new Map<string, number>()
  for (const v of vals) m.set(v, (m.get(v) || 0) + 1)
  return [...m].sort((a, b) => b[1] - a[1] || a[0].localeCompare(b[0]))
}

// lista dni od najstarszego do „today” włącznie
export function lastDays(today: string, n: number): string[] {
  const t = Date.parse(today + "T00:00:00Z")
  return Array.from({ length: n }, (_, i) => new Date(t - (n - 1 - i) * 864e5).toISOString().slice(0, 10))
}

export function summarize(appKeys: string[], webKeys: string[], days: string[]) {
  const recs = appKeys.map(parseAppKey).filter((r) => days.includes(r.day)).sort((a, b) => a.day.localeCompare(b.day))
  const last = new Map<string, ReturnType<typeof parseAppKey>>() // najnowszy wpis każdej instalacji
  for (const r of recs) last.set(r.id, r)
  const since = (n: number) => new Set(recs.filter((r) => days.slice(-n).includes(r.day)).map((r) => r.id)).size
  const latest = [...last.values()]

  const hits = webKeys.map(parseHitKey).filter((h) => days.includes(h.day))
  const visits = hits.filter((h) => h.kind === "visit")
  const dls = hits.filter((h) => h.kind === "dl" && h.file !== PDF) // programy
  const pdfs = hits.filter((h) => h.kind === "dl" && h.file === PDF) // instrukcje
  const coffee = hits.filter((h) => h.kind === "coffee")
  const bye = hits.filter((h) => h.kind === "bye").map((h) => h.file.split("~")) // [powód, wersja]
  const fix = hits.filter((h) => h.kind === "fix").map((h) => h.file.split("~")) // [krok, wersja albo plik]
  const fixOf = (step: string) => fix.filter((f) => f[0] === step)

  return {
    days,
    app: {
      active: { d1: since(1), d7: since(7), d30: since(days.length) },
      daily: days.map((d) => new Set(recs.filter((r) => r.day === d).map((r) => r.id)).size),
      version: tally(latest.map((r) => r.v)),
      os: tally(latest.map((r) => r.os)),
      radio: tally(latest.map((r) => r.radio)),
      country: tally(latest.map((r) => r.country)),
      crashes: tally(recs.filter((r) => r.crash).map((r) => r.crashV)),
    },
    web: {
      visitsDaily: days.map((d) => visits.filter((h) => h.day === d).length),
      dlDaily: days.map((d) => dls.filter((h) => h.day === d).length),
      pdfDaily: days.map((d) => pdfs.filter((h) => h.day === d).length),
      dlFile: tally(dls.map((h) => h.file)),
      visitCountry: tally(visits.map((h) => h.country)),
      visitSrc: tally(visits.map((h) => h.file).filter((f) => f !== "-")),
      noSrc: visits.filter((h) => h.file === "-").length, // wejścia sprzed 19.12.2026, bez zapisanego źródła
      dlCountry: tally(dls.map((h) => h.country)),
      coffeeDaily: days.map((d) => coffee.filter((h) => h.day === d).length),
      coffeePlace: tally(coffee.map((h) => h.file)),
      coffeeCountry: tally(coffee.map((h) => h.country)),
      byeWhy: tally(bye.map((b) => b[0])),
      byeVer: tally(bye.map((b) => b[1])),
      fixSteps: fix.length ? FIX.slice(0, 4).map((k) => [k, fixOf(k).length] as [string, number]) : [], // zawsze w kolejności kroków
      fixVer: tally(fixOf("ok").map((f) => f[1])),
      fixSite: tally(fixOf("strona").map((f) => f[1])),
    },
  }
}

// GitHub Releases API → [{ tag, data, pliki: [[nazwa, pobrania]] , razem }]
export function releasesSummary(rel: any[]) {
  return (Array.isArray(rel) ? rel : []).map((r) => {
    const files: Count = (r.assets || []).map((a: any) => [String(a.name), Number(a.download_count) || 0])
    return { tag: String(r.tag_name), date: String(r.published_at || "").slice(0, 10), files, total: files.reduce((s, f) => s + f[1], 0) }
  })
}

// licznik dzienny: wiersze od najnowszego dnia – wejścia, „Pobierz” (programy), instrukcje PDF, kliki w kawę, nowe instalacje (pierwszy raz w statystykach),
// działające instalacje. Wejście: wynik summarize() i growth().newDaily dla tych samych dni.
export function dailyRows(s: ReturnType<typeof summarize>, newDaily: number[]) {
  return s.days
    .map((day, i) => ({ day, visits: s.web.visitsDaily[i], dl: s.web.dlDaily[i], pdf: s.web.pdfDaily[i], coffee: s.web.coffeeDaily[i], newApp: newDaily[i] || 0, app: s.app.daily[i] }))
    .reverse()
}
