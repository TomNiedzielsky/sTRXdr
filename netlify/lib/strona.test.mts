// Spójność strony z plikami do pobrania (node --test netlify/lib/strona.test.mts):
// przyciski „Pobierz” i latest.json wskazują na GitHub Releases i na TE SAME nazwy plików.
import { test } from "node:test"
import assert from "node:assert/strict"
import { readFileSync, statSync } from "node:fs"

const root = new URL("../../strona/", import.meta.url)
const html = readFileSync(new URL("index.html", root), "utf8")
const latest = JSON.parse(readFileSync(new URL("latest.json", root), "utf8"))
const GH = "https://github.com/TomNiedzielsky/sTRXdr/releases/latest/download/"

test("wszystkie linki do plików prowadzą do GitHub Releases", () => {
  const hrefs = [...html.matchAll(/href="([^"#]+\.(?:exe|AppImage|zip|apk|pdf))"/g)].map((m) => m[1])
  assert.ok(hrefs.length >= 7, "za mało linków: " + hrefs.length)
  const FIX = "https://github.com/TomNiedzielsky/sTRXdr/releases/download/fixes/sTRXdr-fixes-"
  for (const h of hrefs) assert.ok(h.startsWith(GH) || h.startsWith(FIX), "link poza GitHub Releases: " + h)
})

test("latest.json = te same pliki co przyciski, numer wersji zgodny", () => {
  for (const u of [latest.url, latest.linux.url, latest.mac.url, latest.android.url]) {
    assert.ok(u.startsWith(GH), "latest.json poza GitHub Releases: " + u)
    assert.ok(html.includes(`href="${u}"`), "na stronie brak przycisku do " + u)
  }
  for (const u of [latest.url, latest.linux.url, latest.mac.url]) assert.ok(u.includes(`-${latest.version}-`), "zła wersja w " + u)
  assert.ok(latest.android.url.includes(`-${latest.android.version}.apk`))
  // na stronie numer krótki dla X.Y.0 („3.1”), pełny dla X.Y.Z (decyzja Tomka 18.12.2026)
  const krotki = latest.version.replace(/\.0$/, "")
  assert.ok(html.includes(`Pobierz sTRXdr ${krotki}<`), "nagłówek strony ma inną wersję niż latest.json")
})

// Od 3.0.5 program uruchamia instalator tylko z poprawną sumą SHA-256 z latest.json (Windows, Linux, macOS).
test("latest.json od 3.0.5 ma sumy SHA-256", () => {
  const [a, b, c] = latest.version.split(".").map(Number)
  if (a * 10000 + b * 100 + c < 30005) return // 3.0.4 i starsze nie sprawdzają sum
  for (const s of [latest.sha256, latest.linux.sha256, latest.mac.sha256])
    assert.match(String(s), /^[0-9a-f]{64}$/, "brak lub zła suma SHA-256 w latest.json: " + s)
})

// Wyszukiwarki (18.12.2026): mapa strony, robots.txt i opis programu (JSON-LD) z tym samym numerem co latest.json.
test("dla wyszukiwarek: sitemap, robots.txt, JSON-LD", () => {
  const robots = readFileSync(new URL("robots.txt", root), "utf8")
  assert.ok(robots.includes("Sitemap: https://strxdr.netlify.app/sitemap.xml"), "robots.txt bez Sitemap")
  assert.ok(robots.includes("Disallow: /staty/"), "statystyki muszą być ukryte przed wyszukiwarkami")
  const map = readFileSync(new URL("sitemap.xml", root), "utf8")
  assert.ok(map.includes("<loc>https://strxdr.netlify.app/</loc>") && !map.includes("/staty/"))
  const m = html.match(/<script type="application\/ld\+json">([\s\S]*?)<\/script>/)
  assert.ok(m, "brak opisu JSON-LD")
  const ld = JSON.parse(m![1])
  assert.equal(ld["@type"], "SoftwareApplication")
  assert.equal(ld.softwareVersion, latest.version, "JSON-LD: inna wersja niż latest.json")
  assert.ok(!/@[a-z0-9-]+\.[a-z]/i.test(m![1]), "JSON-LD nie może zawierać adresu e-mail")
})

// Google Search Console (18.12.2026): tag weryfikacji musi zostać, inaczej Google straci potwierdzenie właściciela.
test("tag weryfikacji Google Search Console", () => {
  assert.ok(html.includes('<meta name="google-site-verification" content="eKkHGC536nGFlRtUZMQ-NSKuUDtZxKqSv7HXc9YHFIA">'))
})

// Decyzja Tomka 19.12: kawa po polsku = buycoffee.to (BLIK), po angielsku = buymeacoffee.com (karta)
test("kubki kawy: polski → buycoffee.to, angielski → buymeacoffee.com", () => {
  const cups = [...html.matchAll(/<a [^>]*href="https:\/\/(?:buymeacoffee\.com|buycoffee\.to)[^"]*"[^>]*>/g)].map((m) => m[0])
  assert.ok(cups.length >= 3, "za mało kubków: " + cups.length)
  for (const a of cups) assert.ok(a.includes("data-coffee"), "kubek bez data-coffee (nie zmieni się z językiem): " + a)
  assert.match(html, /a\.href = l==='en' \? 'https:\/\/buymeacoffee\.com\/strxdr' : 'https:\/\/buycoffee\.to\/sq9tn'/)
})

// Licznik kliknięć w kawę (prośba Tomka 22.12.2026): każdy kubek na stronie wysyła „coffee:strona”, „Pobierz” działa jak dotąd
test("klik w kawę i „Pobierz” wysyła zgłoszenie do licznika", () => {
  const js = [...html.matchAll(/<script>([\s\S]*?)<\/script>/g)].map((m) => m[1]).find((s) => s.includes("/api/hit"))!
  const sent: string[] = []
  let click: any
  const doc = { referrer: "", addEventListener: (_: string, f: any) => { click = f } }
  new Function("location", "navigator", "document", js)({ hostname: "strxdr.netlify.app" }, { sendBeacon: (_: string, k: string) => sent.push(k) }, doc)
  const a = (href: string, kawa: boolean) => ({ target: { closest: () => ({ getAttribute: () => href, hasAttribute: () => kawa }) } })
  click(a("https://buymeacoffee.com/strxdr", true))
  click(a("https://x/sTRXdr-3.3.5-setup.exe", false))
  click(a("https://x/releases/download/fixes/sTRXdr-fixes-macOS.zip", false))
  assert.deepEqual(sent, ["visit:", "coffee:strona", "dl:win", "fix:strona:mac"])
})

// Sekcja „Inne narzędzia” (prośba Tomka 22.12.2026): wszystkie krótkofalarskie strony SQ9TN z Netlify + link w menu
test("inne narzędzia: link w menu i cztery strony SQ9TN", () => {
  assert.ok(html.includes('<a href="#narzedzia">'), "brak linku w menu")
  const sek = html.match(/<section id="narzedzia"[\s\S]*?<\/section>/)?.[0] ?? ""
  for (const s of ["cw-sq9tn", "sq9tn-cluster", "feeder-trace-sq9tn", "anteny"])
    assert.ok(sek.includes(`href="https://${s}.netlify.app/"`), "brak narzędzia: " + s)
})

// Sekcja „Media” (prośba Tomka 30.12.2026): artykuły o programie, każdy z linkiem w obu językach
test("media: link w menu, każda karta ma link po polsku i po angielsku", () => {
  assert.ok(html.includes('<a href="#media">'), "brak linku w menu")
  const sek = html.match(/<section id="media"[\s\S]*?<\/section>/)?.[0] ?? ""
  const karty = sek.split('<div class="dlc">').slice(1)
  assert.ok(karty.length >= 2, "za mało artykułów: " + karty.length)
  for (const k of karty)
    for (const l of ["pl", "en"]) assert.match(k, new RegExp(`<a class="btn sec" data-${l} href="https://[^"]+" target="_blank" rel="noopener">`))
})

// Karta „Dla sponsora” (22.12.2026): „użytkownicy w N krajach” = kraje instalacji, bez krajów samych wejść na stronę
test("karta dla sponsora: kraje tylko z instalacji", () => {
  const js = readFileSync(new URL("../../strona/staty/wzrost.js", import.meta.url), "utf8")
  const facts = new Function(js + ";return sponsorFacts")()
  const f = facts({
    days: ["2026-12-22"], github: [],
    app: { active: { d7: 3, d30: 3 }, country: [["PL", 2], ["US", 1], ["-", 1]] },
    web: { visitsDaily: [9], dlDaily: [1], visitCountry: [["PL", 4], ["DE", 3], ["IN", 2]] },
    growth: { totalEver: 3, newDaily: [3], brand: [], crashFree: { ok: 3, active: 3 }, newest: { v: "3.2.0", on: 3, of: 3 }, retention: { base: 0, kept: 0 } },
  })
  assert.equal(f.countries, 2)
})

// Zimowy śnieg na belce (prośba Tomka 23.12.2026): sam się włącza 1 grudnia i znika po 15 stycznia
test("śnieg na belce tylko od 1 grudnia do 15 stycznia", () => {
  const js = [...html.matchAll(/<script>([\s\S]*?)<\/script>/g)].map((m) => m[1]).find((s) => s.includes("'snow'"))!
  const pada = (dzien: string) => {
    let n = 0
    const el = () => ({ style: {}, setAttribute() {}, appendChild() {} })
    const D = class extends Date { constructor() { super(dzien + "T12:00:00") } }
    new Function("document", "innerWidth", "Date", js)({ createElement: el, querySelector: () => ({ appendChild: () => n++ }) }, 1200, D)
    return n
  }
  assert.deepEqual(["2026-11-30", "2026-12-01", "2027-01-15", "2027-01-16", "2027-07-01"].map(pada), [0, 1, 1, 0, 0])
})

// Wersja z poprawkami (30.12.2026): stały link do wydania „fixes”, a zwykłe pobieranie i latest.json nigdy na nie nie wskazują.
test("link do wersji z poprawkami jest osobny od zwykłego pobierania", () => {
  assert.ok(html.includes('href="https://github.com/TomNiedzielsky/sTRXdr/releases/tag/fixes"'))
  // stałe nazwy bez numeru: kolejna wersja z poprawkami nie wymaga wgrywania strony
  for (const f of ["sTRXdr-fixes-setup.exe", "sTRXdr-fixes-x86_64.AppImage", "sTRXdr-fixes-macOS.zip"])
    assert.ok(html.includes(`href="https://github.com/TomNiedzielsky/sTRXdr/releases/download/fixes/${f}"`), "brak przycisku " + f)
  assert.ok(!JSON.stringify(latest).includes("/fixes/"), "latest.json wskazuje na wersję z poprawkami")
})

// Miniatura linku (30.12.2026): robot Facebooka pobierał ją ponad 2000 razy na dobę = ok. 80% transferu Netlify.
// Dlatego podajemy adres na GitHubie, a plik pod starym adresem (dawne posty) ma być lekki.
test("miniatura linku idzie z GitHuba i jest lekka", () => {
  const url = "https://raw.githubusercontent.com/TomNiedzielsky/sTRXdr/main/strona/assets/og-3.0.4.png"
  assert.ok(html.includes(`property="og:image" content="${url}"`) && html.includes(`name="twitter:image" content="${url}"`))
  assert.ok(statSync(new URL("assets/og-3.0.4.png", root)).size < 130_000, "miniatura za ciężka")
})
