import { appendFileSync, mkdirSync, readFileSync, rmSync, writeFileSync } from "node:fs"
import { mkdtemp } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { DatabaseSync } from "node:sqlite"
import { afterEach, expect, it } from "vitest"
import { UsageService } from "../src/domains/usage/index.js"

const dirs: string[] = []
const services: UsageService[] = []

afterEach(() => {
  for (const service of services.splice(0)) service.close()
  for (const dir of dirs.splice(0)) rmSync(dir, { recursive: true, force: true, maxRetries: 5 })
})

async function setup() {
  const root = await mkdtemp(join(tmpdir(), "piggy-ledger-"))
  const sessionDir = join(root, "sessions")
  const agentDir = join(root, "agent")

  mkdirSync(sessionDir)
  mkdirSync(agentDir)
  dirs.push(root)
  const open = (home = "home") => {
    const service = new UsageService({ sessionDir, agentDir, piggyHome: join(root, home) })
    services.push(service)
    return service
  }
  return { root, sessionDir, agentDir, open }
}

const start = new Date().setHours(9, 0, 0, 0)
const header = (id: string, parentSession?: string) => ({
  type: "session",
  id,
  cwd: "C:\\work\\Alpha",
  ...(parentSession ? { parentSession } : {}),
})
const reply = (id: string, minute: number, model = "gpt-5") => ({
  type: "message",
  id,
  message: {
    role: "assistant",
    provider: "openai",
    model,
    timestamp: start + minute * 60_000,
    usage: { input: 1_000, output: 100, cacheRead: 10, cacheWrite: 0 },
  },
})
const lines = (entries: readonly object[]) =>
  entries.map((entry) => `${JSON.stringify(entry)}\n`).join("")

const LEGACY_INDEXES = [
  "CREATE INDEX idx_usage_events_date ON usage_events(date_local)",
  "CREATE INDEX idx_usage_events_date_ts ON usage_events(date_local, ts_ms)",
  "CREATE INDEX idx_usage_events_root ON usage_events(root_session_id)",
  "CREATE INDEX idx_session_activity_date ON session_activity(date_local)",
  "CREATE INDEX idx_session_activity_root ON session_activity(root_session_id)",
  "CREATE INDEX idx_session_activity_root_ts ON session_activity(root_session_id, ts_ms)",
]

it("drops redundant indexes from an existing ledger without losing its rows", async () => {
  const { root, sessionDir, open } = await setup()
  const dbPath = join(root, "home", "usage.sqlite")

  writeFileSync(join(sessionDir, "a.jsonl"), lines([header("a"), reply("a1", 0), reply("a2", 1)]))
  const first = open()
  const before = await first.query({ range: "all" })
  first.close()

  const legacy = new DatabaseSync(dbPath)
  for (const sql of LEGACY_INDEXES) legacy.exec(sql)
  legacy.exec("DELETE FROM usage_meta WHERE key = 'pricing_rates'")
  legacy.exec("UPDATE usage_events SET entry_kind = 'kept'")
  legacy.close()

  const upgraded = open()
  expect(await upgraded.query({ range: "all", now: new Date() })).toEqual(before)
  upgraded.close()

  const db = new DatabaseSync(dbPath)
  const names = db
    .prepare("SELECT name FROM sqlite_schema WHERE type = 'index' AND name LIKE 'idx_%'")
    .all()
    .map((row) => row.name)
  expect(names.sort()).toEqual(["idx_session_activity_file", "idx_usage_events_file"])
  expect(db.prepare("SELECT DISTINCT entry_kind FROM usage_events").all()).toEqual([
    { entry_kind: "kept" },
  ])
  db.close()
})

it("keeps the live ledger identical to a rebuilt one through appends, forks and rewrites", async () => {
  const { sessionDir, open } = await setup()
  const parent = join(sessionDir, "a.jsonl")
  const fork = join(sessionDir, "b.jsonl")
  const live = open()
  let rebuilt = 0
  const matches = async () => {
    const now = new Date()
    const fresh = open(`fresh-${rebuilt++}`)
    for (const range of ["today", "all"])
      expect(await live.query({ range, now })).toEqual(await fresh.query({ range, now }))
    fresh.close()
  }

  writeFileSync(parent, lines([header("a"), reply("a1", 0), reply("a2", 1)]))
  await matches()
  writeFileSync(fork, lines([header("b", parent), reply("a1", 0), reply("b1", 3, "o3")]))
  await matches()
  appendFileSync(parent, lines([reply("a0", -30), reply("a3", 2)]))
  await matches()
  writeFileSync(fork, lines([header("b"), reply("b2", 4)]))
  expect((await live.query({ range: "all" })).totals.requests).toBe(4)
  rmSync(parent)
  await matches()
})

it("reprices only what a price change affects", async () => {
  const { root, sessionDir, open } = await setup()
  writeFileSync(
    join(sessionDir, "a.jsonl"),
    lines([header("a"), reply("a1", 0), reply("a2", 1, "o3"), reply("a3", 2)]),
  )
  const service = open()
  const costs = async () =>
    Object.fromEntries(
      (await service.query({ range: "all" })).byModel.map((row) => [row.label, row.billedMicroUsd]),
    )

  const original = await costs()
  const modelsJson = join(root, "agent", "models.json")
  const cost = { input: 100, output: 0, cacheRead: 0, cacheWrite: 0 }
  writeFileSync(
    modelsJson,
    JSON.stringify({ providers: { openai: { models: [{ id: "gpt-5", cost }] } } }),
  )
  expect(await costs()).toEqual({ ...original, "gpt-5": 200_000 })
  rmSync(modelsJson)
  expect(await costs()).toEqual(original)
  service.close()

  const db = new DatabaseSync(join(root, "home", "usage.sqlite"))
  const stored = db
    .prepare("SELECT model, SUM(billed_micro_usd) AS billed FROM usage_events GROUP BY model")
    .all()
  expect(Object.fromEntries(stored.map((row) => [row.model, row.billed]))).toMatchObject({
    "gpt-5": original["gpt-5"],
  })
  db.close()
})

it("lets other work run during a scan and recovers after being closed midway", async () => {
  const { sessionDir, open } = await setup()
  const bulk = Array.from({ length: 5_000 }, (_, i) => reply(`m${i}`, i / 100))

  writeFileSync(join(sessionDir, "a.jsonl"), lines([header("a"), ...bulk]))
  writeFileSync(join(sessionDir, "b.jsonl"), lines([header("b"), reply("b1", 0)]))
  const interrupted = open()
  let turns = 0
  const ticking = setInterval(() => (turns += 1), 0)
  const query = interrupted.query({ range: "all" })
  const failure = expect(query).rejects.toThrow()

  while (turns === 0) await new Promise((resolve) => setImmediate(resolve))
  interrupted.close()
  await failure
  clearInterval(ticking)

  const [first, second] = await (async () => {
    const service = open()
    return Promise.all([service.query({ range: "all" }), service.query({ range: "today" })])
  })()
  expect(first.totals.requests).toBe(5_001)
  expect(second.stamp.split("|").slice(0, 2)).toEqual(first.stamp.split("|").slice(0, 2))
})

it("remembers a rewritten settings file even when its size is unchanged", async () => {
  const { root, open } = await setup()
  const service = open()
  await service.patchSettings({ cnyRate: 1 })
  const path = join(root, "home", "usage-pricing.json")
  expect(service.getSettings().cnyRate).toBe(1)

  for (const next of [2, 3, 4, 5, 6, 7, 8, 9]) {
    const raw = readFileSync(path, "utf8").replace(/"cnyRate": \d/, `"cnyRate": ${next}`)
    writeFileSync(path, raw)
    expect(service.getSettings().cnyRate).toBe(next)
  }
})

it("turns rows an older version left unpriced into free ones without rescanning", async () => {
  const { root, sessionDir, open } = await setup()
  writeFileSync(join(sessionDir, "a.jsonl"), lines([header("a"), reply("a1", 0, "no-such-model")]))
  const first = open()
  await first.query({ range: "all" })
  first.close()

  const db = new DatabaseSync(join(root, "home", "usage.sqlite"))
  db.exec(
    "UPDATE usage_events SET cost_source = 'unpriced', billed_micro_usd = NULL, equiv_micro_usd = NULL",
  )
  const saved = db.prepare("SELECT value FROM usage_meta WHERE key = 'pricing_rates'").get()
  const older = String(saved?.value)
    .replaceAll("v3|", "v2|")
    .replaceAll('\\"free\\":false', '\\"free\\":false,\\"fixed\\":false')
  db.prepare("UPDATE usage_meta SET value = ? WHERE key = 'pricing_rates'").run(older)
  db.prepare("UPDATE usage_meta SET value = ? WHERE key = 'pricing_stamp'").run(
    JSON.parse(older).stamp,
  )
  db.close()

  const { totals, byModel } = await open().query({ range: "all" })
  expect(totals).toMatchObject({ requests: 1, billedMicroUsd: 0 })
  expect(byModel[0]?.costSource).toBe("local_free")
})

it("无项目会话的用量合成一项，不按各自的目录拆成很多项目", async () => {
  const { root, sessionDir, open } = await setup()

  for (const id of ["a", "b"])
    writeFileSync(
      join(sessionDir, `${id}.jsonl`),
      lines([{ ...header(id), cwd: join(root, "home", "scratch", id) }, reply(`${id}1`, 0)]),
    )
  const { byProject, topSessions } = await open().query({ range: "all" })

  expect(byProject.map(({ key, requests }) => [key, requests])).toEqual([["unknown", 2]])
  expect(topSessions.map(({ projectCwd }) => projectCwd)).toEqual(["", ""])
})
