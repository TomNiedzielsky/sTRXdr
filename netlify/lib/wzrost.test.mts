// Testy liczb wzrostu (node --test netlify/lib/wzrost.test.mts).
import { test } from "node:test"
import assert from "node:assert/strict"
import { growth, brand, verCmp } from "./wzrost.mts"
import { lastDays } from "./zestawienie.mts"

const A = "a".repeat(32), B = "b".repeat(32), C = "c".repeat(32)

test("marka radia i porównanie wersji", () => {
  assert.equal(brand("ft710"), "Yaesu")
  assert.equal(brand("ftdx101d"), "Yaesu")
  assert.equal(brand("ic7300mk2"), "Icom")
  assert.equal(brand("hamlib:3085"), "Hamlib")
  assert.equal(brand("-"), "-")
  assert.ok(verCmp("3.1.0", "3.0.5") > 0)
  assert.ok(verCmp("3.0.10", "3.0.9") > 0)
  assert.equal(verCmp("3.1.0", "3.1.0"), 0)
})

test("wzrost: narastająco, nowe, powroty, awarie, najnowsza wersja", () => {
  const days = lastDays("2026-12-30", 14)
  const app = [
    `app/2026-12-10/${A}~3.0.5~windows_amd64~ft710~-~PL`, // przed okresem – liczy się do „narastająco”
    `app/2026-12-28/${A}~3.1.0~windows_amd64~ft710~-~PL`, // wróciła po 18 dniach
    `app/2026-12-17/${B}~3.0.5~darwin_arm64~ic7300~crash~DE`, // nie wróciła
    `app/2026-12-29/${C}~3.1.0~linux_amd64~hamlib:3085~-~US`, // nowa
  ]
  const g = growth(app, days)
  assert.equal(g.totalEver, 3)
  assert.equal(days[0], "2026-12-17")
  assert.deepEqual([g.totalDaily.at(0), g.totalDaily.at(-1)], [2, 3]) // 17.12: A (z 10.12) + B; 30.12: + C
  assert.equal(g.newDaily.reduce((x, y) => x + y), 1 + 1) // B (17.12) i C (29.12); A była wcześniej
  assert.deepEqual(g.retention, { base: 2, kept: 1 }) // A i B starsze niż 7 dni, wróciła tylko A
  assert.deepEqual(g.brand, [["Hamlib", 1], ["Icom", 1], ["Yaesu", 1]])
  assert.deepEqual(g.crashFree, { active: 3, ok: 2 })
  assert.deepEqual(g.newest, { v: "3.1.0", on: 2, of: 2 })
})

test("wzrost: brak danych", () => {
  const g = growth([], lastDays("2026-12-30", 7))
  assert.equal(g.totalEver, 0)
  assert.deepEqual(g.retention, { base: 0, kept: 0 })
  assert.deepEqual(g.newest, { v: "", on: 0, of: 0 })
})
