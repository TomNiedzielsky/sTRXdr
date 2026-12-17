// stats.mts: przyjmuje anonimowe zgłoszenie z programu sTRXdr (src/stats.go, raz na dobę) i zapisuje je jako
// osobny klucz w Netlify Blobs. Nie zapisuje IP; kraj tylko jako kod (np. PL). Nic poza polami z appKey (lib/staty.mts).
import type { Config, Context } from "@netlify/functions"
import { getStore } from "@netlify/blobs"
import { STORE, appKey } from "../lib/staty.mts"

export default async (req: Request, context: Context) => {
  let body: unknown
  try {
    body = await req.json()
  } catch {
    return new Response("zle dane", { status: 400 })
  }
  const key = appKey(body, context.geo?.country?.code, new Date())
  if (!key) return new Response("zle dane", { status: 400 })
  await getStore(STORE).set(key, "")
  return new Response(null, { status: 204 })
}

export const config: Config = {
  path: "/api/stats",
  method: "POST",
  rateLimit: { windowLimit: 10, windowSize: 60, aggregateBy: ["ip", "domain"] },
}
