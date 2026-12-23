// Testy wykresu godzinowego (node --test netlify/lib/godziny.test.mts).
import { test } from "node:test"
import assert from "node:assert/strict"
import { plTime } from "./staty.mts"
import { hourly } from "./godziny.mts"

test("czas polski: zima +1, lato +2, przejście przez północ", () => {
  assert.deepEqual(plTime("2026-12-19", 7), { day: "2026-12-19", hour: 8 })
  assert.deepEqual(plTime("2026-07-01", 7), { day: "2026-07-01", hour: 9 })
  assert.deepEqual(plTime("2026-12-19", 23), { day: "2026-12-20", hour: 0 })
})

test("zliczanie: dziś, wczoraj, cały okres; stare bez godziny policzone osobno, PDF pominięte", () => {
  const now = new Date("2026-12-19T20:00:00Z") // 21:00 w Polsce
  const days = ["2026-12-17", "2026-12-18", "2026-12-19"]
  const web = [
    "web/2026-12-19/visit/direct/PL/h07-a", // dziś 8:00
    "web/2026-12-19/visit/facebook/DE/h07-b",
    "web/2026-12-19/dl/win/PL/h19-c", // dziś 20:00
    "web/2026-12-18/visit/direct/PL/h23-d", // UTC 18.12 23:00 = w Polsce już 19.12 0:00
    "web/2026-12-18/visit/direct/PL/h12-e", // wczoraj 13:00
    "web/2026-12-17/visit/direct/PL/h12-f", // tylko w całym okresie
    "web/2026-12-17/visit/direct/PL/1234-stary", // bez godziny
    "web/2026-12-18/dl/win/PL/5678-stary", // bez godziny
    "web/2026-12-19/dl/pdf/PL/h19-p", // instrukcja – nie program
    "web/2026-12-01/visit/direct/PL/h12-g", // poza okresem
  ]
  const r = hourly(web, days, now)
  assert.deepEqual(r.noHour, { visits: 1, dl: 1 })
  assert.equal(r.today.visits[8], 2)
  assert.equal(r.today.visits[0], 1)
  assert.equal(r.today.dl[20], 1)
  assert.equal(r.yday.visits[13], 1)
  assert.equal(r.yday.visits.reduce((a, b) => a + b), 1)
  assert.equal(r.all.visits[13], 2)
  assert.equal(r.all.visits.reduce((a, b) => a + b), 5)
  assert.equal(r.all.dl.length, 24)
})
