// panel.mts: dane dla prywatnej strony statystyk (strona/staty/). Wymaga hasła w nagłówku „x-haslo”,
// porównywanego ze zmienną środowiskową STATY_HASLO ustawioną w panelu Netlify (hasła nie ma w repozytorium).
// Zwraca zestawienie z ostatnich dni (lib/zestawienie.mts) i liczby pobrań z GitHub Releases (pamiętane 30 min).
import type { Config } from "@netlify/functions"
import { getStore } from "@netlify/blobs"
import { createHash, timingSafeEqual } from "node:crypto"
import { STORE, day } from "../lib/staty.mts"
import { lastDays, summarize, releasesSummary } from "../lib/zestawienie.mts"

const REPO = "TomNiedzielsky/sTRXdr"
const sha = (s: string) => createHash("sha256").update(s).digest()

function passwordOK(given: string | null): boolean {
  const want = Netlify.env.get("STATY_HASLO")
  return !!want && !!given && timingSafeEqual(sha(given), sha(want))
}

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
  if (!Netlify.env.get("STATY_HASLO")) return new Response("hasło nieustawione w Netlify (STATY_HASLO)", { status: 503 })
  if (!passwordOK(req.headers.get("x-haslo"))) return new Response("złe hasło", { status: 401 })

  const n = Math.min(90, Math.max(7, Number(new URL(req.url).searchParams.get("dni")) || 30))
  const days = lastDays(day(new Date()), n)
  const store = getStore(STORE)
  const keys = async (p: string) => (await store.list({ prefix: p })).blobs.map((b) => b.key)
  const [app, web, gh] = await Promise.all([
    Promise.all(days.map((d) => keys(`app/${d}/`))),
    Promise.all(days.map((d) => keys(`web/${d}/`))),
    github(store),
  ])
  return Response.json({ ...summarize(app.flat(), web.flat(), days), github: gh }, { headers: { "cache-control": "no-store" } })
}

export const config: Config = {
  path: "/api/panel",
  method: "GET",
  rateLimit: { windowLimit: 10, windowSize: 60, aggregateBy: ["ip", "domain"] },
}
