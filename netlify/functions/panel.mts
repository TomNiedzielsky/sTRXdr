// panel.mts: dane dla prywatnej strony statystyk (strona/staty/). Wymaga hasła w nagłówku „x-haslo”.
// W repozytorium jest tylko odcisk SHA-256 hasła (20 losowych znaków – nie do odgadnięcia), samo hasło ma Tomek.
// Zmiana hasła: nowy odcisk w HASLO_SHA256 i ponowne wgranie strony.
// Zwraca zestawienie z ostatnich dni (lib/zestawienie.mts), godziny wejść (lib/godziny.mts) i liczby pobrań z GitHub Releases (pamiętane 30 min).
import type { Config } from "@netlify/functions"
import { getStore } from "@netlify/blobs"
import { createHash, timingSafeEqual } from "node:crypto"
import { STORE, dayPL } from "../lib/staty.mts"
import { lastDays, summarize, releasesSummary, dailyRows } from "../lib/zestawienie.mts"
import { growth } from "../lib/wzrost.mts"
import { hourly } from "../lib/godziny.mts"

const REPO = "TomNiedzielsky/sTRXdr"
const START = "2026-12-17" // pierwszy dzień zbierania statystyk (wydanie 3.0.5)
const HASLO_SHA256 = "d4ba3985ed7b19e8c1f86174d4beae2cfbb4050460a1337c9c35a8a928846324"
const sha = (s: string) => createHash("sha256").update(s).digest()

export const passwordOK = (given: string | null) => !!given && timingSafeEqual(sha(given), Buffer.from(HASLO_SHA256, "hex"))

async function github(store: ReturnType<typeof getStore>) {
  const cached = await store.get("cache/github", { type: "json" })
  if (cached && Date.now() - cached.t < 30 * 60e3) return cached.data
  try {
    const r = await fetch(`https://api.github.com/repos/${REPO}/releases?per_page=30`, {
      headers: { accept: "application/vnd.github+json", "user-agent": "strxdr-staty" },
    })
    const data = releasesSummary(await r.json())
    if (r.ok) await store.setJSON("cache/github", { t: Date.now(), data })
    return data
  } catch {
    return cached ? cached.data : []
  }
}

export default async (req: Request) => {
  if (!passwordOK(req.headers.get("x-haslo"))) return new Response("złe hasło", { status: 401 })

  // okres: 7–365 dni albo „all” = od początku zbierania
  const today = dayPL(new Date())
  const q = new URL(req.url).searchParams.get("dni")
  const sinceStart = Math.round((Date.parse(today) - Date.parse(START)) / 864e5) + 1
  const n = q === "all" ? Math.max(7, Math.min(365, sinceStart)) : Math.min(365, Math.max(7, Number(q) || 30))
  const days = lastDays(today, n)
  const store = getStore(STORE)
  // całe listy naraz (jedno zapytanie na rodzaj); „wzrost” potrzebuje historii od początku
  const keys = async (p: string) => (await store.list({ prefix: p })).blobs.map((b) => b.key)
  const [app, web, gh] = await Promise.all([keys("app/"), keys("web/"), github(store)])
  const sum = summarize(app, web, days), gr = growth(app, days)
  return Response.json(
    { ...sum, growth: gr, daily: dailyRows(sum, gr.newDaily), hours: hourly(web, days, new Date()), github: gh },
    { headers: { "cache-control": "no-store" } },
  )
}

export const config: Config = {
  path: "/api/panel",
  method: "GET",
  rateLimit: { windowLimit: 10, windowSize: 60, aggregateBy: ["ip", "domain"] },
}
