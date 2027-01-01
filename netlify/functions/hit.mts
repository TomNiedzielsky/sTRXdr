// hit.mts: licznik strony strxdr.netlify.app – wejście („visit”), kliknięcie „Pobierz” („dl” + rodzaj pliku) albo
// kliknięcie w kawę („coffee” + miejsce: strona, okno, program, telefon – trzy ostatnie wysyła program, src/coffeehit.go).
// Odinstalowanie w Windows: „bye:<powód>:<wersja>”, tylko gdy użytkownik sam wybrał powód (instalator/powod.nsh).
// Wersja z poprawkami: „fix:<krok>:<wersja>” z programu (src/fixhit.go), „fix:strona:<plik>” ze strony.
// Wejście może nieść źródło: „visit:<host strony, z której ktoś przyszedł>” (bez adresu, sam host).
// Wywoływane przez navigator.sendBeacon ze strona/index.html. Bez ciasteczek, bez IP: tylko dzień, rodzaj i kod kraju (np. PL).
import type { Config, Context } from "@netlify/functions"
import { getStore } from "@netlify/blobs"
import { STORE, hitKey } from "../lib/staty.mts"

export default async (req: Request, context: Context) => {
  const [kind, file, ver] = (await req.text()).slice(0, 80).split(":")
  const key = hitKey(kind, file, context.geo?.country?.code, new Date(), crypto.randomUUID(), ver)
  if (!key) return new Response("zle dane", { status: 400 })
  await getStore(STORE).set(key, "")
  return new Response(null, { status: 204 })
}

export const config: Config = {
  path: "/api/hit",
  method: "POST",
  rateLimit: { windowLimit: 30, windowSize: 60, aggregateBy: ["ip", "domain"] },
}
