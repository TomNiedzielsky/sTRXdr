// Testy liczenia statystyk (node --test netlify/lib/zestawienie.test.mts).
import { test } from "node:test"
import assert from "node:assert/strict"
import { lastDays, summarize, releasesSummary, dailyRows } from "./zestawienie.mts"

const A = "a".repeat(32), B = "b".repeat(32)

test("dni", () => {
  assert.deepEqual(lastDays("2026-03-01", 3), ["2026-02-27", "2026-02-28", "2026-03-01"])
})

test("instalacje: aktywne, najnowszy wpis, awarie", () => {
  const days = lastDays("2026-12-17", 30)
  const app = [
    `app/2026-12-10/${A}~3.0.4~windows_amd64~ft710~-~PL`,
    `app/2026-12-17/${A}~3.0.5~windows_amd64~ft710~crash~PL`, // ta sama instalacja po aktualizacji
    `app/2026-12-16/${B}~3.0.5~darwin_arm64~ic7300~-~DE`,
    `app/2025-01-01/${B}~2.0.0~x~y~-~DE`, // poza zakresem
  ]
  const s = summarize(app, [], days)
  assert.deepEqual(s.app.active, { d1: 1, d7: 2, d30: 2 })
  assert.deepEqual(s.app.version, [["3.0.5", 2]])
  assert.deepEqual(s.app.country, [["DE", 1], ["PL", 1]])
  assert.deepEqual(s.app.crashes, [["3.0.5", 1]])
  assert.equal(s.app.daily.at(-1), 1)
  assert.equal(s.app.daily.reduce((x, y) => x + y), 3)
})

test("strona: wejścia i pobrania", () => {
  const days = lastDays("2026-12-17", 7)
  const web = ["web/2026-12-17/visit/-/PL/1", "web/2026-12-17/visit/-/PL/2", "web/2026-12-16/dl/win/US/3", "web/2026-12-17/dl/mac/PL/4"]
  const s = summarize([], web, days)
  assert.deepEqual(s.web.visitsDaily.slice(-2), [0, 2])
  assert.deepEqual(s.web.dlDaily.slice(-2), [1, 1])
  assert.deepEqual(s.web.dlFile, [["mac", 1], ["win", 1]])
  assert.deepEqual(s.web.visitCountry, [["PL", 2]])
})

test("strona: źródła wejść (stare wejścia bez źródła pomijane)", () => {
  const days = lastDays("2026-12-19", 7)
  const web = ["web/2026-12-19/visit/facebook/PL/1", "web/2026-12-19/visit/facebook/DE/2", "web/2026-12-19/visit/direct/PL/3", "web/2026-12-18/visit/-/PL/4"]
  assert.deepEqual(summarize([], web, days).web.visitSrc, [["facebook", 2], ["direct", 1]])
})

test("GitHub Releases", () => {
  const r = releasesSummary([{ tag_name: "v3.0.5", published_at: "2026-12-20T10:00:00Z", assets: [{ name: "a.exe", download_count: 5 }, { name: "b.apk", download_count: 2 }] }])
  assert.deepEqual(r, [{ tag: "v3.0.5", date: "2026-12-20", files: [["a.exe", 5], ["b.apk", 2]], total: 7 }])
  assert.deepEqual(releasesSummary({ message: "rate limit" } as any), [])
})

test("licznik dzienny: od najnowszego dnia", () => {
  const days = lastDays("2026-12-19", 7)
  const s = summarize([`app/2026-12-19/${A}~3.1.0~windows_amd64~ft710~-~PL`], ["web/2026-12-19/visit/direct/PL/1", "web/2026-12-18/dl/win/PL/2", "web/2026-12-18/coffee/okno/US/3", "web/2026-12-18/coffee/strona/US/4"], days)
  const r = dailyRows(s, [0, 0, 0, 0, 0, 0, 1])
  assert.equal(r.length, 7)
  assert.deepEqual(r[0], { day: "2026-12-19", visits: 1, dl: 0, coffee: 0, newApp: 1, app: 1 })
  assert.deepEqual(r[1], { day: "2026-12-18", visits: 0, dl: 1, coffee: 2, newApp: 0, app: 0 })
  assert.deepEqual(s.web.coffeePlace, [["okno", 1], ["strona", 1]])
  assert.deepEqual(s.web.coffeeCountry, [["US", 2]])
})
